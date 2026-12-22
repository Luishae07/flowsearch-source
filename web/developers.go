package main

// /developers: the documentation of the Flowsearch API (apiv1.go). Every endpoint has its parameters, examples in several languages (tabs), a sample
// answer and a "Try it" box that really calls the API; then recipes (autocomplete, paging, rate limits, the daily dump ...), the errors and limits.

import (
	"fmt"
	"html"
	"net/http"
	"strings"
)

type devEx struct{ lang, code string }

func devTabs(exs ...devEx) string {
	var b strings.Builder
	b.WriteString(`<div class=tabset>`)
	for _, e := range exs {
		fmt.Fprintf(&b, `<pre data-lang="%s">%s</pre>`, html.EscapeString(e.lang), html.EscapeString(strings.Trim(e.code, "\n")))
	}
	b.WriteString(`</div>`)
	return b.String()
}

func devCode(code string) string {
	return `<div class=tabset><pre data-lang="">` + html.EscapeString(strings.Trim(code, "\n")) + `</pre></div>`
}

func devParams(rows ...[3]string) string {
	var b strings.Builder
	b.WriteString(`<table><tr><th>Parameter</th><th>Type</th><th>Meaning</th></tr>`)
	for _, r := range rows {
		fmt.Fprintf(&b, `<tr><td>%s</td><td>%s</td><td>%s</td></tr>`, r[0], r[1], r[2])
	}
	b.WriteString(`</table>`)
	return b.String()
}

func devEndpoint(id, path, desc, params string, try string, exs []devEx, resp string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<section class=ep id="%s"><h2><span class=verb>GET</span><span class=path>%s</span></h2><p>%s</p>%s`, id, path, desc, params)
	fmt.Fprintf(&b, `<div class=try data-path="%s"><b>Try it</b><div class=row><span class=pre>%s?</span><input value="%s" aria-label="Query string" spellcheck=false><button type=button>Send</button></div><pre class=out>Press Send to call the API.</pre></div>`, path, path, html.EscapeString(try))
	b.WriteString(`<h3>Examples</h3>` + devTabs(exs...))
	if resp != "" {
		b.WriteString(`<h3>Sample answer</h3>` + devCode(resp))
	}
	b.WriteString(`</section>`)
	return b.String()
}

const devCSS = `<style>
.dv{display:grid;grid-template-columns:210px minmax(0,1fr);gap:34px;max-width:1120px;margin:0 auto;padding:10px 6px 70px}
.dv nav{position:sticky;top:78px;align-self:start;max-height:calc(100vh - 100px);overflow:auto;font-size:14px}
.dv nav b{display:block;margin:14px 0 4px;color:var(--dim);font-size:11.5px;letter-spacing:.08em;text-transform:uppercase}.dv nav b:first-child{margin-top:0}
.dv nav a{display:block;padding:4px 10px;border-left:2px solid var(--line);color:var(--ink);text-decoration:none;opacity:.8}.dv nav a:hover{opacity:1;border-color:var(--acc)}
.dv main{min-width:0}
.dv h1{margin:0 0 8px;font-size:clamp(32px,4.6vw,48px);letter-spacing:-.04em}
.dv .lead{color:var(--dim);font-size:18px;max-width:40em;margin:0 0 16px}
.dv .chips{display:flex;flex-wrap:wrap;gap:8px;margin:0 0 6px}.dv .chips span{border:1px solid var(--line);background:var(--card);border-radius:99px;padding:5px 14px;font-size:13.5px;color:var(--dim)}.dv .chips b{color:var(--ink)}
.dv h2{font-size:25px;letter-spacing:-.025em;margin:46px 0 8px;scroll-margin-top:84px}
.dv h3{font-size:14px;letter-spacing:.07em;text-transform:uppercase;color:var(--dim);margin:20px 0 6px}
.dv p,.dv li{color:var(--dim);line-height:1.65}
.dv code{font:13px ui-monospace,Menlo,monospace;background:color-mix(in srgb,var(--line) 55%,transparent);border-radius:5px;padding:1px 6px;color:var(--ink)}
.dv table{width:100%;border-collapse:collapse;margin:8px 0 10px;font-size:14.5px}
.dv th{text-align:left;font-size:11.5px;letter-spacing:.07em;text-transform:uppercase;color:var(--dim);padding:0 10px 6px 0}
.dv td{padding:8px 10px 8px 0;border-top:1px solid var(--line);vertical-align:top;color:var(--dim)}
.dv td:first-child{font:600 13.5px ui-monospace,Menlo,monospace;white-space:nowrap;color:var(--ink)}
.dv td:nth-child(2){font:12.5px ui-monospace,Menlo,monospace;white-space:nowrap}
.ep{background:var(--card);border:1px solid var(--line);border-radius:22px;padding:22px 24px;margin:20px 0;scroll-margin-top:84px}
.ep h2{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin:0 0 6px;font-size:21px}
.verb{font:700 12px ui-monospace,Menlo,monospace;letter-spacing:.05em;background:var(--acc);color:var(--acc-ink);border-radius:7px;padding:3px 9px}
.path{font:600 18px ui-monospace,SFMono-Regular,Menlo,monospace}
.tabset{position:relative;margin:6px 0 12px}
.tabbtns{display:flex;gap:2px;flex-wrap:wrap;margin-bottom:-1px;position:relative;z-index:1}
.tabbtns button{background:none;border:1px solid transparent;border-bottom:0;color:var(--dim);font:600 12.5px ui-monospace,Menlo,monospace;padding:6px 12px;border-radius:9px 9px 0 0;cursor:pointer}
.tabbtns button.on{background:var(--bg);border-color:var(--line);color:var(--ink)}
.tabset pre{margin:0;padding:14px 16px;background:var(--bg);border:1px solid var(--line);border-radius:0 12px 12px 12px;overflow-x:auto;font:13.5px/1.55 ui-monospace,SFMono-Regular,Menlo,monospace;color:var(--ink);white-space:pre}
.tabset.js pre{display:none}.tabset.js pre.on{display:block}
.tabset pre[data-lang=""]{border-radius:12px}
.copy{position:absolute;right:8px;top:36px;z-index:2;background:var(--card);color:var(--dim);border:1px solid var(--line);border-radius:8px;padding:2px 10px;font:12px system-ui;cursor:pointer}.copy:hover{color:var(--ink);border-color:var(--acc)}
.tabset:not(.js) .copy{top:8px}
.try{background:color-mix(in srgb,var(--acc) 7%,var(--bg));border:1px solid var(--line);border-radius:14px;padding:12px 14px;margin:10px 0}
.try .row{display:flex;gap:8px;align-items:center;margin:8px 0}.try .pre{font:13px ui-monospace,Menlo,monospace;color:var(--dim);white-space:nowrap}
.try input{flex:1;min-width:0;background:var(--bg);border:1px solid var(--line);color:var(--ink);border-radius:10px;padding:8px 12px;font:13.5px ui-monospace,Menlo,monospace}.try input:focus{outline:none;border-color:var(--acc)}
.try button{background:var(--acc);color:var(--acc-ink);border:0;border-radius:10px;padding:8px 18px;font:inherit;font-weight:700;cursor:pointer}
.try .out{margin:0;max-height:300px;overflow:auto;background:var(--bg);border:1px solid var(--line);border-radius:10px;padding:10px 12px;font:12.5px/1.5 ui-monospace,Menlo,monospace;color:var(--ink);white-space:pre-wrap;word-break:break-word}
@media(max-width:860px){.dv{grid-template-columns:1fr}.dv nav{position:static;max-height:none;display:flex;flex-wrap:wrap;gap:4px 14px}.dv nav b{width:100%}.dv nav a{border:0;padding:2px 0}.ep{padding:16px}.try .row{flex-wrap:wrap}.try .pre{width:100%}}
</style>`

const devJS = `<script>
(function(){
  document.querySelectorAll('.tabset').forEach(function(ts){
    var pres=[].slice.call(ts.querySelectorAll('pre'));
    var named=pres.filter(function(p){return p.dataset.lang});
    if(named.length>1){
      ts.classList.add('js');
      var bar=document.createElement('div');bar.className='tabbtns';
      pres.forEach(function(p,i){var b=document.createElement('button');b.type='button';b.textContent=p.dataset.lang;
        b.onclick=function(){ts.querySelectorAll('.tabbtns button').forEach(function(x){x.classList.remove('on')});pres.forEach(function(x){x.classList.remove('on')});b.classList.add('on');p.classList.add('on');try{localStorage.setItem('devlang',p.dataset.lang)}catch(e){}};
        bar.appendChild(b);if(i===0){b.classList.add('on');p.classList.add('on')}});
      ts.insertBefore(bar,ts.firstChild);
    }
    var c=document.createElement('button');c.type='button';c.className='copy';c.textContent='Copy';
    c.onclick=function(){var p=ts.querySelector('pre.on')||ts.querySelector('pre');navigator.clipboard.writeText(p.textContent).then(function(){c.textContent='Copied';setTimeout(function(){c.textContent='Copy'},1200)},function(){c.textContent='Not allowed';setTimeout(function(){c.textContent='Copy'},1500)})};
    ts.appendChild(c);
  });
  var want='';try{want=localStorage.getItem('devlang')||''}catch(e){}
  if(want)document.querySelectorAll('.tabset.js').forEach(function(ts){var b=[].slice.call(ts.querySelectorAll('.tabbtns button')).filter(function(x){return x.textContent===want})[0];if(b)b.click()});
  document.querySelectorAll('.try').forEach(function(t){
    var inp=t.querySelector('input'),out=t.querySelector('.out'),go=t.querySelector('button');
    function run(){out.textContent='Loading ...';var t0=performance.now();
      fetch(t.dataset.path+'?'+inp.value.replace(/^\?/,'')+'&pretty=1').then(function(r){var rl=r.headers.get('X-RateLimit-Remaining');return r.text().then(function(x){out.textContent='HTTP '+r.status+(rl?'   requests left this minute: '+rl:'')+'   '+Math.round(performance.now()-t0)+' ms\n\n'+x})}).catch(function(){out.textContent='The request failed.'})}
    go.onclick=run;inp.addEventListener('keydown',function(e){if(e.key==='Enter')run()});
  });
  document.querySelectorAll('[data-origin]').forEach(function(e){e.textContent=location.origin});
})();
</script>`

func devPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var b strings.Builder
	b.WriteString(devCSS)
	b.WriteString(`<div class=dv><nav aria-label="On this page">
<b>Start</b><a href="#quick">Quick start</a><a href="#conventions">Conventions</a>
<b>Endpoints</b><a href="#search">search</a><a href="#suggest">suggest</a><a href="#spell">spell</a><a href="#site">site</a><a href="#recent">recent</a><a href="#stats">stats</a><a href="#forums">forums</a><a href="#forums-search">forums/search</a><a href="#ip">ip</a><a href="#dumps">dumps</a>
<b>Recipes</b><a href="#r-autocomplete">Autocomplete box</a><a href="#r-paging">Read all pages</a><a href="#r-limits">Handle the limit</a><a href="#r-spell">Spelling hints</a><a href="#r-search-page">A search page</a><a href="#r-cli">Command line</a><a href="#r-feed">New pages feed</a>
<b>Data</b><a href="#dump">Daily data dump</a><a href="#mcp">MCP server</a>
<b>Everything else</b><a href="#glance">At a glance</a><a href="#searchurl">Search address</a><a href="#other">Other JSON endpoints</a><a href="#live">Live feeds</a><a href="#pictures">Pictures</a><a href="#files">Files for machines</a><a href="#owners">Website owners</a><a href="#shortcuts">Keyboard shortcuts</a>
<b>Reference</b><a href="#errors">Errors</a><a href="#limits">Limits and headers</a><a href="#keys">API keys</a><a href="#openapi">OpenAPI</a><a href="#changes">Changes</a>
</nav><main>`)
	b.WriteString(`<h1>Flowsearch API</h1><p class=lead>Search, suggestions, spelling, site facts, statistics and a daily data dump, as plain JSON. Free, with an API key.</p>
<p><b>A key is required.</b> Requests without one are asked to pass a captcha, which a program cannot do. <a href="#keys">Get a free key</a> and send it with every request in the <code>X-API-Key</code> header.</p>
<div class=chips><span><b>JSON</b> over HTTPS</span><span><b>CORS</b> open to every site</span><span><b>Key required</b>, <b>10,000</b> a minute</span><span>Version <b>1</b></span><span><a href="/api/v1/openapi.json">OpenAPI</a></span></div>
<p>Base address: <code data-origin>https://flowsearch.org</code>. All paths on this page start with <code>/api/v1</code>.</p>`)

	b.WriteString(`<h2 id="quick">Quick start</h2><p>One request is enough. This one finds five pages about the Rust borrow checker:</p>` + devTabs(
		devEx{"curl", `curl -H "X-API-Key: $FLOWSEARCH_KEY" "https://flowsearch.org/api/v1/search?q=rust+borrow+checker&per_page=5&pretty=1"`},
		devEx{"JavaScript", `// on a server: never put a key into a public web page
const r = await fetch("https://flowsearch.org/api/v1/search?q=" + encodeURIComponent("rust borrow checker") + "&per_page=5",
  { headers: { "X-API-Key": process.env.FLOWSEARCH_KEY } });
const data = await r.json();
console.log(data.total + " pages");
for (const hit of data.results) console.log(hit.title, hit.url);`},
		devEx{"Python", `import os, requests

data = requests.get("https://flowsearch.org/api/v1/search",
                    headers={"X-API-Key": os.environ["FLOWSEARCH_KEY"]},
                    params={"q": "rust borrow checker", "per_page": 5}, timeout=20).json()
print(data["total"], "pages")
for hit in data["results"]:
    print(hit["title"], hit["url"])`},
		devEx{"Go", `package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func main() {
	u := "https://flowsearch.org/api/v1/search?" + url.Values{"q": {"rust borrow checker"}, "per_page": {"5"}}.Encode()
	resp, err := http.Get(u)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var out struct {
		Total   int `+"`json:\"total\"`"+`
		Results []struct{ Title, URL string }
	}
	json.NewDecoder(resp.Body).Decode(&out)
	fmt.Println(out.Total, "pages")
	for _, r := range out.Results {
		fmt.Println(r.Title, r.URL)
	}
}`},
		devEx{"PHP", `<?php
$url = "https://flowsearch.org/api/v1/search?q=" . urlencode("rust borrow checker") . "&per_page=5";
$data = json_decode(file_get_contents($url), true);
echo $data["total"], " pages\n";
foreach ($data["results"] as $hit) {
    echo $hit["title"], " ", $hit["url"], "\n";
}`},
		devEx{"Ruby", `require "net/http"
require "json"

uri = URI("https://flowsearch.org/api/v1/search?q=rust+borrow+checker&per_page=5")
data = JSON.parse(Net::HTTP.get(uri))
puts "#{data['total']} pages"
data["results"].each { |hit| puts "#{hit['title']} #{hit['url']}" }`},
		devEx{"jq", `curl -s "https://flowsearch.org/api/v1/search?q=rust+borrow+checker&per_page=5" \
  | jq -r '.results[] | "\(.title)\n  \(.url)\n"'`},
	))

	b.WriteString(`<h2 id="conventions">Conventions</h2><ul>
<li>Every endpoint is a <code>GET</code>. Every answer is JSON in UTF-8, and a request from a web page works from any site (CORS is open).</li>
<li>Add <code>pretty=1</code> to any request for indented JSON.</li>
<li>Pictures are JPEG XL files. Each search result has a <code>screenshot</code> path on this server, for example <code>/shot/example.com.jxl</code>.</li>
<li>Version 1 only gets new fields; existing fields keep their meaning. A change that breaks that would be version 2 under <code>/api/v2</code>.</li>
<li>Answers can be cached for a short time (see the <code>Cache-Control</code> header). Searches are kept for 30 seconds, statistics for 30 seconds, suggestions for a minute.</li>
<li>Using the API is covered by the <a href="/terms">terms of use</a>.</li>
</ul>`)

	b.WriteString(devEndpoint("search", "/api/v1/search",
		`Search the pages. Results are ranked best first. Operators work inside <code>q</code>: <code>"exact phrase"</code>, <code>-word</code> to leave a word out, and <code>site:example.com</code> for one site.`,
		devParams(
			[3]string{"q", "string", "Required. The search, at most 200 characters."},
			[3]string{"page", "integer", "Page of results, 1 to 10. Default 1."},
			[3]string{"per_page", "integer", "Results on a page, 1 to 20. Default 10."},
			[3]string{"lang", "string", "<code>de</code> searches the German pages. Default is English."},
			[3]string{"site", "string", "Only this site, for example <code>example.com</code>. Same as <code>site:</code> in <code>q</code>."},
			[3]string{"kind", "string", "Only pages of one kind (Jev's label of a page). An unknown kind finds nothing."},
			[3]string{"correct", "string", "<code>0</code> turns off the automatic spelling fix. Without it, a search with an obvious typo is run again with the fix and the answer has <code>corrected_from</code>."},
		), "q=rust borrow checker&per_page=3",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/search?q=python+tutorial&site=docs.python.org&per_page=3"`},
			{"JavaScript", `const url = new URL("https://flowsearch.org/api/v1/search");
url.search = new URLSearchParams({ q: "python tutorial", site: "docs.python.org", per_page: 3 });
const data = await (await fetch(url)).json();
data.results.forEach(r => console.log(r.title, "-", r.url));`},
			{"Python", `import requests

r = requests.get("https://flowsearch.org/api/v1/search",
                 params={"q": "python tutorial", "site": "docs.python.org", "per_page": 3}, timeout=20)
for hit in r.json()["results"]:
    print(hit["title"], "-", hit["url"])`},
			{"German", `curl "https://flowsearch.org/api/v1/search?q=wetter+berlin&lang=de&per_page=3"`},
			{"No fix", `curl "https://flowsearch.org/api/v1/search?q=pythn+tutorial&correct=0"`},
		},
		`{
  "query": "rust borrow checker",
  "total": 9421,
  "page": 1,
  "per_page": 3,
  "pages": 10,
  "next_page": 2,
  "took_ms": 112,
  "results": [
    {
      "url": "https://doc.rust-lang.org/book/ch04-02-references-and-borrowing.html",
      "title": "References and Borrowing - The Rust Programming Language",
      "host": "doc.rust-lang.org",
      "description": "…",
      "snippet": "… the borrow checker …",
      "screenshot": "/shot/doc.rust-lang.org.jxl"
    }
  ],
  "related": ["rust borrow checker explained"],
  "narrow_to_sites": ["doc.rust-lang.org", "users.rust-lang.org"]
}`) + `<p>Fields that can also appear: <code>corrected_from</code> (the search as typed, when a spelling fix was applied and <code>query</code> shows the fixed one), <code>did_you_mean</code> (a suggestion that was not applied) and <code>filtered</code> (the search was left empty on purpose).</p>`)

	b.WriteString(devEndpoint("suggest", "/api/v1/suggest",
		`Completions of the last word of <code>q</code>, the commonest words that start with it. Meant for a search box as the visitor types.`,
		devParams(
			[3]string{"q", "string", "The words typed so far. Only the last word is completed."},
			[3]string{"limit", "integer", "How many suggestions, 1 to 20. Default 8."},
		), "q=how to install pyth",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/suggest?q=kern&pretty=1"`},
			{"JavaScript", `const d = await (await fetch("https://flowsearch.org/api/v1/suggest?q=" + encodeURIComponent("how to install pyth"))).json();
console.log(d.suggestions);`},
			{"Python", `import requests
print(requests.get("https://flowsearch.org/api/v1/suggest", params={"q": "kern"}).json()["suggestions"])`},
		},
		`{ "query": "kern", "suggestions": ["kernel", "kernels", "kern", "kernelspec"] }`))

	b.WriteString(devEndpoint("spell", "/api/v1/spell",
		`Spelling fixes for the words of <code>q</code>, from a dictionary of common words and the commonest words in the index. Words that are spelled right are left alone.`,
		devParams([3]string{"q", "string", "Required. The words to check, at most 200 characters."}),
		"q=pythn tutorail",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/spell?q=pythn+tutorail&pretty=1"`},
			{"JavaScript", `const d = await (await fetch("https://flowsearch.org/api/v1/spell?q=" + encodeURIComponent("pythn tutorail"))).json();
if (d.changed) console.log("Did you mean:", d.corrected);`},
			{"Python", `import requests
d = requests.get("https://flowsearch.org/api/v1/spell", params={"q": "pythn tutorail"}).json()
print(d["corrected"] if d["changed"] else "no fix needed")`},
		},
		`{
  "query": "pythn tutorail",
  "changed": true,
  "corrected": "python tutorial",
  "words": [
    { "word": "pythn", "suggestion": "python" },
    { "word": "tutorail", "suggestion": "tutorial" }
  ]
}`))

	b.WriteString(devEndpoint("site", "/api/v1/site",
		`What is known about one site: how many of its pages are in the index, how many addresses it has, and where its screenshot and its search live.`,
		devParams([3]string{"host", "string", "Required. A host name such as <code>example.com</code> (a leading <code>www.</code> is ignored)."}),
		"host=github.com",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/site?host=github.com&pretty=1"`},
			{"JavaScript", `const s = await (await fetch("https://flowsearch.org/api/v1/site?host=github.com")).json();
console.log(s.found ? s.pages + " pages known" : "not in the index");`},
			{"Python", `import requests
s = requests.get("https://flowsearch.org/api/v1/site", params={"host": "github.com"}).json()
print(s["pages"] if s["found"] else "not in the index")`},
		},
		`{
  "host": "github.com",
  "found": true,
  "pages": 18432,
  "addresses": 3,
  "pages_in_all_addresses": 20110,
  "screenshot": "/shot/github.com.jxl",
  "search": "/search?q=site:github.com"
}`))

	b.WriteString(devEndpoint("recent", "/api/v1/recent",
		`The newest pages that were added to the index.`,
		devParams([3]string{"limit", "integer", "How many, 1 to 50. Default 20."}),
		"limit=5",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/recent?limit=5&pretty=1"`},
			{"JavaScript", `const d = await (await fetch("https://flowsearch.org/api/v1/recent?limit=5")).json();
d.results.forEach(p => console.log(p.host, p.title));`},
		},
		`{ "results": [ { "title": "…", "host": "example.com", "url": "https://example.com/…" } ] }`))

	b.WriteString(devEndpoint("stats", "/api/v1/stats",
		`How big the index is and how fast it grows: pages, sites, words, pages per minute and per hour, pages in this crawl run, and the biggest sites.`,
		"", "pretty=1",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/stats?pretty=1"`},
			{"JavaScript", `const s = await (await fetch("https://flowsearch.org/api/v1/stats")).json();
console.log(s.pages.toLocaleString() + " pages on " + s.sites.toLocaleString() + " sites");`},
			{"Python", `import requests
s = requests.get("https://flowsearch.org/api/v1/stats").json()
print(f'{s["pages"]:,} pages, {s["pages_per_hour"]:,} new each hour')`},
			{"jq", `curl -s https://flowsearch.org/api/v1/stats | jq '{pages, sites, terms, pages_per_hour}'`},
		},
		`{ "pages": 60529484, "sites": 412710, "terms": 46212352, "pages_per_hour": 52568, "pages_per_minute": 208, "top_sites": [ { "host": "…", "pages": 1194124 } ] }`))

	b.WriteString(devEndpoint("forums", "/api/v1/forums",
		`How many forum posts the Forums tab holds, by platform.`,
		"", "pretty=1",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/forums?pretty=1"`},
			{"Python", `import requests
f = requests.get("https://flowsearch.org/api/v1/forums").json()
print(f["posts"], "posts in", f["communities"], "communities")`},
		},
		`{ "posts": 1524598, "communities": 5962, "servers": 666, "language_forum_posts": 446559, "platforms": { "lemmy": 222893, "discourse": 1301702, "flowforum": 3 } }`))

	b.WriteString(devEndpoint("forums-search", "/api/v1/forums/search",
		`Search the forum posts that the Forums tab searches: discussions on Lemmy and Discourse forums, with the community, the score, the number of comments and the best comment. Every word must be in the post (a long search needs half of the words). The order is by match; no AI is used, so answers are fast.`,
		devParams(
			[3]string{"q", "string", "The search, 1 to 200 characters. Required."},
			[3]string{"sort", "string", "<code>best</code> (default, by match), <code>new</code>, <code>top</code> (best score) or <code>comments</code> (most comments)."},
			[3]string{"community", "string", "Only posts of one community, by its name as shown in the <code>community</code> field."},
			[3]string{"page", "integer", "Page of results, 1 to 10. Default 1."},
			[3]string{"per_page", "integer", "Results on a page, 1 to 20. Default 10."},
		),
		"q=docker+permission+denied&per_page=5&pretty=1",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/forums/search?q=docker+permission+denied&per_page=5&pretty=1"`},
			{"JavaScript", `const r = await fetch("https://flowsearch.org/api/v1/forums/search?" + new URLSearchParams({ q: "docker permission denied", sort: "top", per_page: 5 }));
const data = await r.json();
console.log(data.total + " posts");
for (const p of data.results) console.log(p.title, p.community, p.comments + " comments", p.url);`},
			{"Python", `import requests

data = requests.get("https://flowsearch.org/api/v1/forums/search",
                    params={"q": "docker permission denied", "sort": "top", "per_page": 5}, timeout=20).json()
for p in data["results"]:
    print(p["title"], "-", p["community"], "-", p["comments"], "comments")
    if p.get("top_comment"):
        print("   best answer:", p["top_comment"]["text"][:120])`},
			{"jq", `curl -s "https://flowsearch.org/api/v1/forums/search?q=rust+borrow+checker&sort=new&per_page=5" \
  | jq -r '.results[] | "\(.published[:10])  \(.community)  \(.title)\n  \(.url)\n"'`},
		},
		`{
  "query": "docker permission denied", "sort": "top", "total": 1843, "page": 1, "per_page": 5, "pages": 10, "next_page": 2,
  "results": [
    { "url": "https://…/post/123", "title": "Got permission denied while trying to connect to the Docker daemon socket",
      "snippet": "When I run docker ps I get …", "community": "linux4noobs", "server": "lemmy.ml", "platform": "lemmy",
      "score": 214, "comments": 38, "published": "2026-03-02T09:14:00Z",
      "top_comment": { "author": "someone", "text": "Add your user to the docker group …", "score": 96 } }
  ]
}`))

	b.WriteString(devEndpoint("ip", "/api/v1/ip",
		`Where an IP address is: country, region, city, coordinates and the network (ASN and organisation). It is Flowsearch's own "ipinfo": the answer comes from files on the server (the free IP geolocation database of <a href="https://db-ip.com">DB-IP</a>, CC BY 4.0), not from an outside service. Only IPv4 for now. A host name works too. Without <code>ip</code> it describes the caller; that address is not stored. <code>cdn</code> is true when the network is a CDN such as Cloudflare, where the place is the CDN's, not the machine's.`,
		devParams(
			[3]string{"ip", "string", "An IPv4 address or a host name. Optional: without it, the address of the caller."},
		),
		"ip=8.8.8.8&pretty=1",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/ip?ip=8.8.8.8&pretty=1"`},
			{"JavaScript", `const r = await fetch("https://flowsearch.org/api/v1/ip");   // the visitor's own address
const me = await r.json();
console.log(me.city + ", " + me.country, me.org);`},
			{"Python", `import requests
print(requests.get("https://flowsearch.org/api/v1/ip", params={"ip": "lemmy.ml"}).json())`},
		},
		`{
  "ip": "8.8.8.8", "continent": "NA", "country": "US", "region": "California", "city": "Mountain View",
  "loc": "37.4219,-122.0850", "latitude": 37.4219, "longitude": -122.085,
  "asn": "AS15169", "org": "AS15169 Google LLC", "cdn": false, "source": "DB-IP 2026-11"
}`))

	b.WriteString(devEndpoint("dumps", "/api/v1/dumps",
		`The daily data dumps (see <a href="#dump">Daily data dump</a>): file names, sizes, checksums and download addresses, newest first.`,
		"", "pretty=1",
		[]devEx{
			{"curl", `curl "https://flowsearch.org/api/v1/dumps?pretty=1"`},
			{"jq", `curl -s https://flowsearch.org/api/v1/dumps | jq -r '.dumps[] | "\(.created)  \(.pages) pages  \(.url)"'`},
		},
		`{
  "latest": "/data/latest.jsonl.gz",
  "dumps": [
    { "file": "pages-2026-11-06.jsonl.gz", "pages": 1479106, "bytes": 109376462,
      "sha256": "6e838dede9f6…", "created": "2026-11-06T13:52:25Z", "url": "/data/files/pages-2026-11-06.jsonl.gz" }
  ]
}`))

	b.WriteString(`<h2 id="r-autocomplete">Recipe: a search box with suggestions</h2><p>A text field that suggests words as someone types. It waits 150 ms after the last key, so a fast typist does not use up the limit.</p>` + devTabs(devEx{"HTML", `<input id="q" list="s" placeholder="Search Flowsearch" autocomplete="off">
<datalist id="s"></datalist>
<script>
const q = document.getElementById("q"), list = document.getElementById("s");
let timer;
q.addEventListener("input", () => {
  clearTimeout(timer);
  timer = setTimeout(async () => {
    const r = await fetch("https://flowsearch.org/api/v1/suggest?q=" + encodeURIComponent(q.value));
    const d = await r.json();
    list.innerHTML = d.suggestions.map(s => "<option value='" + s.replace(/'/g, "&#39;") + "'>").join("");
  }, 150);
});
</script>`}))

	b.WriteString(`<h2 id="r-paging">Recipe: read every page of results</h2><p>The answer holds <code>next_page</code>, which is <code>null</code> on the last page. At most 10 pages of 20 results (200 results) are available for one search.</p>` + devTabs(
		devEx{"Python", `import requests

def search_all(q):
    page = 1
    while page:
        r = requests.get("https://flowsearch.org/api/v1/search",
                         params={"q": q, "page": page, "per_page": 20}, timeout=20)
        r.raise_for_status()
        data = r.json()
        yield from data["results"]
        page = data["next_page"]

for hit in search_all("open source search engine"):
    print(hit["title"], hit["url"])`},
		devEx{"JavaScript", `async function* searchAll(q) {
  for (let page = 1; page; ) {
    const r = await fetch("https://flowsearch.org/api/v1/search?" + new URLSearchParams({ q, page, per_page: 20 }));
    const data = await r.json();
    yield* data.results;
    page = data.next_page;
  }
}

for await (const hit of searchAll("open source search engine")) console.log(hit.title, hit.url);`},
	))

	b.WriteString(`<h2 id="r-limits">Recipe: keep within the limit</h2><p>There are 60 requests a minute for each address. A request over the limit gets status 429 with a <code>Retry-After</code> header (seconds). This helper waits and tries again:</p>` + devTabs(
		devEx{"Python", `import time, requests

def get(path, **params):
    while True:
        r = requests.get("https://flowsearch.org/api/v1" + path, params=params, timeout=20)
        if r.status_code == 429:
            time.sleep(int(r.headers.get("Retry-After", "10")))
            continue
        r.raise_for_status()
        return r.json()

print(get("/stats")["pages"])`},
		devEx{"JavaScript", `async function getJSON(url) {
  for (;;) {
    const r = await fetch(url);
    if (r.status === 429) {
      const wait = Number(r.headers.get("Retry-After") || 10);
      await new Promise(done => setTimeout(done, wait * 1000));
      continue;
    }
    if (!r.ok) throw new Error((await r.json()).error.message);
    return r.json();
  }
}`},
		devEx{"Bash", `until out=$(curl -sf -D /tmp/h "https://flowsearch.org/api/v1/stats"); do
  sleep "$(awk -F': ' 'tolower($1)=="retry-after"{print $2+0}' /tmp/h)"
done
echo "$out" | jq .pages`},
	))

	b.WriteString(`<h2 id="r-spell">Recipe: "Did you mean" without searching twice</h2><p>The search endpoint already fixes obvious typos by itself. To show the correction first and let the visitor choose, turn the automatic fix off and ask <code>/spell</code>:</p>` + devTabs(devEx{"JavaScript", `async function smartSearch(text) {
  const spell = await (await fetch("https://flowsearch.org/api/v1/spell?q=" + encodeURIComponent(text))).json();
  const data = await (await fetch("https://flowsearch.org/api/v1/search?correct=0&q=" + encodeURIComponent(text))).json();
  return { data, didYouMean: spell.changed ? spell.corrected : null };
}`}))

	b.WriteString(`<h2 id="r-search-page">Recipe: a complete search page in one file</h2><p>Save as <code>search.html</code> and open it. It works from a file on disk, because the API allows requests from any page.</p>` + devTabs(devEx{"HTML", `<!doctype html>
<meta charset="utf-8">
<title>Search</title>
<style>body{font:16px system-ui;max-width:640px;margin:40px auto;padding:0 16px}li{margin:14px 0;list-style:none}small{color:#777}</style>
<form id="f"><input id="q" size="40" autofocus> <button>Search</button></form>
<p id="info"></p><ul id="out"></ul>
<script>
f.onsubmit = async e => {
  e.preventDefault();
  const r = await fetch("https://flowsearch.org/api/v1/search?per_page=10&q=" + encodeURIComponent(q.value));
  const d = await r.json();
  info.textContent = d.corrected_from ? "Showing results for " + d.query : d.total + " results";
  out.innerHTML = "";
  for (const x of d.results) {
    const li = document.createElement("li");
    const a = document.createElement("a");
    a.href = x.url; a.textContent = x.title || x.url;
    const s = document.createElement("small");
    s.textContent = " " + x.host;
    li.append(a, s, document.createElement("br"), x.snippet || x.description || "");
    out.append(li);
  }
};
</script>`}))

	b.WriteString(`<h2 id="r-cli">Recipe: search from the command line</h2>` + devTabs(devEx{"Bash", `# add to ~/.bashrc, then:  fs rust borrow checker
fs() {
  curl -s -G "https://flowsearch.org/api/v1/search" \
    --data-urlencode "q=$*" --data-urlencode "per_page=10" \
    | jq -r '.results[] | "\(.title)\n  \(.url)\n"'
}`}, devEx{"Fish", `function fs
  curl -s -G "https://flowsearch.org/api/v1/search" --data-urlencode "q=$argv" | jq -r '.results[] | "\(.title)\n  \(.url)\n"'
end`}))

	b.WriteString(`<h2 id="r-feed">Recipe: a feed of new pages</h2><p>Poll <code>/recent</code> every 30 seconds (two requests a minute) and print what is new:</p>` + devTabs(devEx{"Python", `import time, requests

seen = set()
while True:
    for p in requests.get("https://flowsearch.org/api/v1/recent", params={"limit": 50}, timeout=20).json()["results"]:
        if p["url"] not in seen:
            seen.add(p["url"])
            print(p["host"], "-", p["title"])
    time.sleep(30)`}))

	b.WriteString(`<h2 id="dump">Daily data dump</h2><p>For more data than 60 requests a minute allow, a dump of the pages added in the last 24 hours is made once a day: one gzip file of JSON lines with <code>url</code>, <code>host</code>, <code>title</code> and <code>description</code>. It holds no page text. The list and the download links are on <a href="/data">/data</a> and in <code>/api/v1/dumps</code>.</p>` + devTabs(
		devEx{"Bash", `# download the newest dump and look at it
curl -L -o latest.jsonl.gz https://flowsearch.org/data/latest.jsonl.gz
zcat latest.jsonl.gz | head -3

# the ten sites with the most new pages
zcat latest.jsonl.gz | jq -r .host | sort | uniq -c | sort -rn | head

# download a named file and check its checksum
F=$(curl -s https://flowsearch.org/api/v1/dumps | jq -r '.dumps[0].file')
S=$(curl -s https://flowsearch.org/api/v1/dumps | jq -r '.dumps[0].sha256')
curl -s -O "https://flowsearch.org/data/files/$F"
echo "$S  $F" | sha256sum -c`},
		devEx{"Python", `import gzip, json, sqlite3

db = sqlite3.connect("pages.db")
db.execute("create table if not exists pages(url text primary key, host text, title text, description text)")
with gzip.open("latest.jsonl.gz", "rt", encoding="utf-8") as f:
    rows = (json.loads(line) for line in f)
    db.executemany("insert or replace into pages values (?,?,?,?)",
                   ((r["url"], r["host"], r["title"], r["description"]) for r in rows))
db.commit()
print(db.execute("select host, count(*) from pages group by host order by 2 desc limit 5").fetchall())`},
		devEx{"pandas", `import pandas as pd

df = pd.read_json("latest.jsonl.gz", lines=True)
print(df.groupby("host").size().sort_values(ascending=False).head(10))`},
		devEx{"cron", `# every day at 06:30: fetch the newest dump
30 6 * * *  curl -s -L -o /data/flowsearch/$(date +\%F).jsonl.gz https://flowsearch.org/data/latest.jsonl.gz`},
	) + `<p>Each dump starts where the one before stopped, so dumps can be joined without gaps or repeats. The newest seven are kept. At most four downloads run at once, one for each address, and a download can be resumed (<code>curl -C -</code>).</p>`)

	b.WriteString(`<h2 id="mcp">MCP server</h2><p>For AI assistants that speak the Model Context Protocol, Flowsearch has an MCP server with tools for search, forum search, statistics and screenshots. Use this address as the server URL:</p>` + devCode(`https://mcp.flowsearch.org/mcp`) + `<p>It uses the streamable HTTP transport. Clients that take a JSON configuration usually want something like:</p>` + devCode(`{
  "mcpServers": {
    "flowsearch": { "type": "http", "url": "https://mcp.flowsearch.org/mcp" }
  }
}`))

	// ---- everything else: the search page's own address, operators, the other JSON endpoints, live feeds, pictures, files for machines ----
	b.WriteString(`<h2 id="glance">Everything at a glance</h2><p>The versioned API above is the part with a promise. This page also lists the rest of what Flowsearch offers to programs, so nothing is hidden.</p><table><tr><th>What</th><th>Where</th><th>Promise</th></tr>
<tr><td>Versioned JSON API</td><td><code>/api/v1/…</code></td><td>Stable (version 1)</td></tr>
<tr><td>Search page address</td><td><code>/search?q=…</code></td><td>Stable</td></tr>
<tr><td>Other JSON endpoints</td><td><code>/api/card</code>, <code>/api/kinds</code> …</td><td>Used by this website, may change</td></tr>
<tr><td>Live feeds</td><td><code>/ws/stats</code>, <code>/ws/forums</code>, <code>/ws/hosts</code></td><td>WebSocket, may change</td></tr>
<tr><td>Pictures</td><td><code>/shot/…</code>, <code>/pshot/…</code></td><td>JPEG XL files</td></tr>
<tr><td>Daily data dump</td><td><code>/data</code></td><td>Stable</td></tr>
<tr><td>MCP server</td><td><code>mcp.flowsearch.org/mcp</code></td><td>Stable</td></tr>
<tr><td>Files for machines</td><td><code>/llms.txt</code>, <code>/sitemap.xml</code> …</td><td>Stable</td></tr>
<tr><td>Tools for site owners</td><td><code>/webmaster</code></td><td>Web pages</td></tr></table>`)

	b.WriteString(`<h2 id="searchurl">The search page address</h2><p>Every search on the website is a plain address, so you can link to it, bookmark it or open it from a program:</p>` + devCode(`https://flowsearch.org/search?q=rust+borrow+checker`) + `<table><tr><th>Parameter</th><th>Values</th><th>Meaning</th></tr>
<tr><td>q</td><td>text</td><td>The search. Required.</td></tr>
<tr><td>page</td><td>1, 2, 3 …</td><td>The page of results.</td></tr>
<tr><td>tab</td><td>forums, videos, shopping, roblox, stack</td><td>Search one kind of thing instead of web pages. <code>forums</code> searches forum posts, <code>videos</code> the YouTube videos Flowsearch holds, <code>shopping</code> Amazon products, <code>roblox</code> Roblox games, <code>stack</code> Stack Overflow questions.</td></tr>
<tr><td>kind</td><td>tutorial, reference, news, forum, product, opinion</td><td>Only pages of that kind (web search).</td></tr>
<tr><td>exact</td><td>1</td><td>Search for exactly what was typed, without the automatic spelling fix.</td></tr>
<tr><td>c</td><td>community name</td><td>Forums tab: only one community.</td></tr>
<tr><td>s</td><td>new, top, comments</td><td>Forums tab: sort by newest, best score or most comments. Without it posts are sorted by how well they match.</td></tr></table>
<h3>Search operators</h3><table><tr><th>Write</th><th>Meaning</th></tr><tr><td>site:example.com word</td><td>Only pages of one website. <code>site:example.com</code> alone browses every page of that site.</td></tr></table>
<h3>Add Flowsearch to a browser</h3><p>The site publishes an OpenSearch description at <a href="/opensearch.xml"><code>/opensearch.xml</code></a>, so Firefox, Chrome and others can offer "Add Flowsearch" as a search engine. By hand, use this address with the search term in place of <code>%s</code>:</p>` + devCode(`https://flowsearch.org/search?q=%s`))

	b.WriteString(`<h2 id="other">Other JSON endpoints</h2><p>These are the endpoints the website itself uses for its cards and tabs. They answer JSON and work from any site, but they are <b>not versioned</b>: fields can change without notice. Use the versioned API for anything that must keep working.</p><table><tr><th>Endpoint</th><th>Parameters</th><th>Returns</th></tr>
<tr><td>/api/suggest</td><td>q</td><td>Completions for the last word typed (the older form of <code>/api/v1/suggest</code>).</td></tr>
<tr><td>/api/card</td><td>q</td><td>An encyclopedia card for the search (title, summary, picture) when the search is about one thing; <code>{"found":false}</code> otherwise.</td></tr>
<tr><td>/api/kinds</td><td>q</td><td>The kind of each result of a search (tutorial, news, forum …) and how many of each kind there are.</td></tr>
<tr><td>/api/geocode</td><td>q</td><td>A place on the map when the search is about a place; <code>{"found":false}</code> otherwise.</td></tr>
<tr><td>/api/looks</td><td>q, or a picture sent with POST</td><td>Websites that look like a description or like a picture.</td></tr>
<tr><td>/api/videos</td><td>q, page</td><td>YouTube videos Flowsearch holds, 10 a page.</td></tr>
<tr><td>/api/shopping</td><td>q, store (com or de)</td><td>Amazon products with price and rating.</td></tr>
<tr><td>/api/roblox</td><td>see the page <a href="/search?q=roblox&amp;tab=roblox">Roblox tab</a></td><td>Roblox games with player counts.</td></tr>
<tr><td>/api/youtube</td><td>none</td><td>How many videos Flowsearch holds.</td></tr>
<tr><td>/api/stats</td><td>none</td><td>Size of the index and crawler speed (the data behind the <a href="/live">Live</a> page).</td></tr>
<tr><td>/api/news</td><td>none</td><td>The news items of <a href="/news">/news</a>.</td></tr></table><p>These endpoints share the same per-address limit as the API, and some refuse searches that are too long or are not allowed.</p>`)

	b.WriteString(`<h2 id="live">Live feeds (WebSocket)</h2><p>Three WebSocket addresses push updates as JSON, so a page can show numbers that change without asking again and again.</p><table><tr><th>Address</th><th>Pushes</th></tr>
<tr><td>/ws/stats</td><td>The index size and crawler speed: <code>p</code> pages, <code>s</code> websites, <code>pm</code> pages a minute.</td></tr>
<tr><td>/ws/forums</td><td>Forum posts as they are saved (at most 20 connections at a time).</td></tr>
<tr><td>/ws/hosts</td><td>A live list of websites and their page counts, as used by the <a href="/live">Live</a> page.</td></tr></table>` + devTabs(devEx{"JavaScript", `const ws = new WebSocket("wss://flowsearch.org/ws/stats");
ws.onmessage = e => {
  const m = JSON.parse(e.data);
  if (m.p !== undefined) console.log(m.p.toLocaleString() + " pages, " + m.pm + " a minute");
};`}, devEx{"Python", `# pip install websockets
import asyncio, json, websockets

async def main():
    async with websockets.connect("wss://flowsearch.org/ws/stats") as ws:
        async for message in ws:
            m = json.loads(message)
            print(m)

asyncio.run(main())`}))

	b.WriteString(`<h2 id="pictures">Pictures</h2><p>Website screenshots are JPEG XL files (<code>.jxl</code>). Most current browsers show them; for other programs convert with <code>djxl</code> or ImageMagick.</p><table><tr><th>Address</th><th>Picture</th></tr>
<tr><td>/shot/&lt;host&gt;.jxl</td><td>The front page of a website, for example <code>/shot/example.com.jxl</code>.</td></tr>
<tr><td>/pshot/&lt;key&gt;.jxl</td><td>The screenshot of one page (the <code>screenshot</code> field of a search result gives the address).</td></tr>
<tr><td>/og.png</td><td>The picture used when a link to Flowsearch is shared.</td></tr></table><p>The gallery is at <a href="/screenshots">/screenshots</a>. Website owners can switch screenshots of their site off in the <a href="/webmaster">webmaster tools</a>.</p>`)

	b.WriteString(`<h2 id="files">Files for machines</h2><table><tr><th>Address</th><th>What it is</th></tr>
<tr><td><a href="/api/v1/openapi.json">/api/v1/openapi.json</a></td><td>OpenAPI 3 description of the API.</td></tr>
<tr><td><a href="/llms.txt">/llms.txt</a></td><td>A short description of Flowsearch for AI assistants.</td></tr>
<tr><td><a href="/sitemap.xml">/sitemap.xml</a></td><td>The public pages of the site.</td></tr>
<tr><td><a href="/robots.txt">/robots.txt</a></td><td>Rules for crawlers, with a content signal about AI use.</td></tr>
<tr><td><a href="/security.txt">/security.txt</a></td><td>How to report a security problem.</td></tr>
<tr><td><a href="/opensearch.xml">/opensearch.xml</a></td><td>Lets a browser add Flowsearch as a search engine.</td></tr>
<tr><td><a href="/manifest.webmanifest">/manifest.webmanifest</a></td><td>Web app manifest.</td></tr>
<tr><td><a href="/terms.txt">/terms.txt</a></td><td>The terms of use as plain text.</td></tr>
<tr><td><a href="/impressum.txt">/impressum.txt</a></td><td>The legal notice as plain text.</td></tr>
<tr><td><a href="/healthz">/healthz</a> and <a href="/status">/status</a></td><td>Is the server up, and a status page.</td></tr></table>`)

	b.WriteString(`<h2 id="owners">For website owners</h2><p>These are web pages, not an API, but they are part of what Flowsearch offers a site:</p><ul>
<li><a href="/webmaster">/webmaster</a>: sign in, then see how Flowsearch sees a site, send a page or a whole sitemap, ask for a new crawl, take a new screenshot, and see messages.</li>
<li><a href="/webmaster/remove">/webmaster/remove</a>: remove personal information from the index without signing in.</li>
<li><a href="/site/example.com">/site/&lt;host&gt;</a>: the public page about one website (its screenshot, its pages, its facts).</li></ul>`)

	b.WriteString(`<h2 id="shortcuts">Keyboard shortcuts</h2><table><tr><th>Key</th><th>Does</th></tr>
<tr><td>/</td><td>Go to the search box.</td></tr>
<tr><td>Ctrl K</td><td>Quick menu: a list of pages to jump to.</td></tr>
<tr><td>j and k</td><td>Next and previous result.</td></tr>
<tr><td>g</td><td>Switch between list and grid (when available).</td></tr>
<tr><td>t</td><td>Switch light, dark and system theme.</td></tr>
<tr><td>?</td><td>Show this list on the site.</td></tr>
<tr><td>Esc</td><td>Close a window or leave a field.</td></tr></table>`)

	b.WriteString(`<h2 id="errors">Errors</h2><p>An error has the status code of the problem and always this body:</p>` + devCode(`{ "error": { "code": "missing_parameter", "message": "The parameter q (the search) is required." } }`) + `<table><tr><th>Status</th><th>code</th><th>When</th></tr>
<tr><td>400</td><td>missing_parameter</td><td>A required parameter is missing.</td></tr>
<tr><td>400</td><td>bad_parameter</td><td>A parameter is too long or not valid, for example a <code>site</code> that is not a host name.</td></tr>
<tr><td>401</td><td>invalid_key</td><td>An API key was sent that is not valid or was revoked.</td></tr>
<tr><td>403</td><td>(captcha page, not JSON)</td><td>No API key was sent.</td></tr>
<tr><td>404</td><td>not_found</td><td>There is no such endpoint.</td></tr>
<tr><td>405</td><td>method_not_allowed</td><td>Only <code>GET</code> and <code>OPTIONS</code> are accepted.</td></tr>
<tr><td>429</td><td>rate_limited</td><td>More requests in a minute than your key allows. Wait <code>Retry-After</code> seconds.</td></tr></table>`)

	b.WriteString(`<h2 id="limits">Limits and headers</h2><p>At most 10,000 requests a minute for each key. Every answer carries:</p><table><tr><th>Header</th><th>Meaning</th></tr>
<tr><td>X-RateLimit-Limit</td><td>The limit of your key.</td></tr>
<tr><td>X-RateLimit-Remaining</td><td>Requests left in the current minute.</td></tr>
<tr><td>X-RateLimit-Reset</td><td>Seconds until the oldest request in the minute drops out of the count.</td></tr>
<tr><td>Retry-After</td><td>Only on a 429: seconds to wait.</td></tr>
<tr><td>Cache-Control</td><td>How long the answer may be reused.</td></tr></table><p>Please send a descriptive <code>User-Agent</code> (the name of the program) and keep to the limit. For bulk work use the daily dump.</p>
<h3 id="blocks">Blocked requests and busy times</h3><p><b>Send an API key with every request.</b> Because of waves of automated traffic, requests <b>without a key</b> are answered with status <b>403</b> and a captcha before they reach Flowsearch. A request with a key (<code>X-API-Key</code>, <code>Authorization: Bearer</code> or <code>key=</code>) is let through. Keys are free, see <a href="#keys">API keys</a>.</p><p>A search that takes longer than 10 seconds, or that arrives while too many are running, gets status <b>503</b>: wait a moment and try again.</p>`)

	b.WriteString(`<h2 id="keys">API keys</h2><p>A key is required. It allows <b>10,000 requests a minute</b>, whatever the address. Keys are free and belong to an account.</p>
<h3>Get a key</h3><ol><li><b>Make an account</b> on <a href="/account">/account</a> (a name and a password). One address can make 1 account a day and 3 in all.</li>
<li>Press <b>Make a key</b>. The key is shown once, so copy it and keep it secret.</li>
<li>An account can hold up to 10 keys, and can revoke any of them on the same page.</li></ol>
<p>A key looks like <code>fsk_</code> followed by letters and digits, and is sent in a header.</p><h3>Use a key</h3>` + devTabs(
		devEx{"curl", `curl -H "X-API-Key: fsk_your_key_here" "https://flowsearch.org/api/v1/search?q=rust&per_page=20"`},
		devEx{"JavaScript", `const r = await fetch("https://flowsearch.org/api/v1/search?q=rust", {
  headers: { "X-API-Key": process.env.FLOWSEARCH_KEY },   // or: Authorization: "Bearer " + key
});
console.log(r.headers.get("X-RateLimit-Limit"), "requests a minute");`},
		devEx{"Python", `import os, requests

r = requests.get("https://flowsearch.org/api/v1/search",
                 params={"q": "rust"}, headers={"X-API-Key": os.environ["FLOWSEARCH_KEY"]}, timeout=20)
print(r.headers["X-RateLimit-Limit"], "requests a minute")`},
		devEx{"Go", `req, _ := http.NewRequest("GET", "https://flowsearch.org/api/v1/search?q=rust", nil)
req.Header.Set("X-API-Key", os.Getenv("FLOWSEARCH_KEY"))
resp, err := http.DefaultClient.Do(req)`},
	) + `<ul><li>Send the key from a server or a script, not from JavaScript on a public web page: anybody could read it there.</li>
<li>The header <code>Authorization: Bearer fsk_…</code> works as well. The query parameter <code>key=</code> works too, but addresses end up in logs, so the headers are better.</li>
<li>A key that is not valid, or was revoked, gets status 401 with the code <code>invalid_key</code>.</li>
<li>A key has its own count: <code>X-RateLimit-Limit</code> shows its limit (10,000 unless it was made with another one) and <code>X-RateLimit-Remaining</code> what is left in the minute. Over the limit, the answer is 429 with <code>Retry-After</code>, as without a key.</li>
<li>Only a hash of a key is stored. A lost key cannot be shown again; a new one is made and the old one revoked.</li></ul>`)

	b.WriteString(`<h2 id="openapi">OpenAPI</h2><p>The whole API is described at <a href="/api/v1/openapi.json"><code>/api/v1/openapi.json</code></a> (OpenAPI 3). Import it into Postman, Insomnia or Bruno, or generate a client:</p>` + devCode(`npx @openapitools/openapi-generator-cli generate \
  -i https://flowsearch.org/api/v1/openapi.json -g python -o flowsearch-client`) + `<p>The endpoint list as JSON is at <a href="/api/v1"><code>/api/v1</code></a>.</p>`)

	b.WriteString(`<h2 id="changes">Changes</h2><ul>
<li><b>2026-11-08</b>: this page now lists everything else too: the search address and its parameters, the other JSON endpoints, live feeds, pictures, files for machines, tools for website owners and keyboard shortcuts.</li>
<li><b>2026-11-06</b>: version 1 published: search, suggest, spell, site, recent, stats, forums and dumps; OpenAPI description; rate-limit headers.</li></ul>`)
	b.WriteString(`</main></div>` + devJS)
	fmt.Fprint(w, page("Flowsearch API - developers", "", b.String()))
}

func init() { http.HandleFunc("/developers", devPage) }
