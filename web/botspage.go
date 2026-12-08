package main

// /bots: for website owners who find our two browsers in their logs. The screenshot taker and the tracker sniffer say
// this address in their names.

import (
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

const botsHTML = `<style>
.bx{max-width:820px}.bx .hero{text-align:center;padding:26px 0 6px}.bx .hero h1{font-size:clamp(34px,8vw,56px);margin:0;letter-spacing:-.03em;background:linear-gradient(90deg,#8ab4f8,#c58af8,#f28bc5);-webkit-background-clip:text;background-clip:text;color:transparent}
.bx .trio{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px;margin:20px 0}
.bx .trio a{display:block;padding:20px;border:1px solid var(--line);border-radius:18px;text-decoration:none;color:inherit;text-align:center;transition:transform .2s,border-color .2s}.bx .trio a:hover{transform:translateY(-4px);border-color:var(--acc)}
.bx .trio span{display:block;font-size:46px;line-height:1.2}.bx .trio b{display:block;overflow-wrap:anywhere}.bx .trio small{opacity:.7}
.bx section{border:1px solid var(--line);border-radius:18px;padding:6px 22px 14px;margin:16px 0;scroll-margin-top:14px}
.bx #check{border:2px solid var(--acc);padding-top:12px}
.bx pre{position:relative;white-space:pre-wrap;overflow-wrap:anywhere;background:#0d1117;color:#d7e3f4;border-radius:12px;padding:14px 74px 14px 14px;font-size:13px;line-height:1.55}
.bx pre button{position:absolute;right:8px;top:8px;border:1px solid #ffffff40;background:#ffffff14;color:#fff;border-radius:14px;padding:4px 12px;cursor:pointer;font-size:12px}
.bx textarea{width:100%;box-sizing:border-box;padding:12px;border-radius:12px;font:14px monospace}.bx form button{margin-top:8px;padding:11px 28px;border-radius:24px;border:0;background:var(--acc);color:var(--bg);font-weight:700;cursor:pointer}
.bx .tags{display:flex;gap:8px;flex-wrap:wrap}.bx .tags i{font-style:normal;font-size:13px;border:1px solid var(--line);border-radius:20px;padding:4px 12px}
</style><main class="wrap bx">
<div class=hero><h1>Was that us?</h1><p>Flowsearch is a small independent search engine. If one of our robots is in your logs, here is what it did.</p></div>
<div class=trio>
<a href="#crawler"><span>🕷️</span><b>MySearchBot</b><small>reads pages for the search</small></a>
<a href="#shot"><span>📸</span><b>FlowsearchShot</b><small>takes a small preview picture</small></a>
<a href="#sniffer"><span>🐽</span><b>TrackerSniffer</b><small>counts a site's trackers</small></a>
</div>
<div class=tags style="justify-content:center"><i>✅ obeys robots.txt</i><i>🚫 solves no captchas</i><i>🧼 forgets cookies after each page</i><i>📖 open source</i></div>

<section id=check>
<h2 style="margin-top:0">🔎 Was it us?</h2>
<p>Paste a line from your server log (or just the address and the user agent).</p>
<form method=post action="/bots#check"><textarea name=line rows=3 maxlength=2000 required style="width:100%;box-sizing:border-box;padding:10px;border-radius:10px;font:14px monospace" aria-label="Log line"></textarea><button style="margin-top:8px;padding:10px 20px;border-radius:20px">Check</button></form>
{answer}
<p style="font-size:13px;opacity:.7">What you paste is only compared, not stored. Our list of past addresses starts on 8 December 2026.</p>
</section>

<section id=crawler><h2>🕷️ MySearchBot</h2>
<p>Our crawler. It reads web pages so that they can be found in the search, and new posts of Discourse and Lemmy forums.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (compatible; MySearchBot/1.0; +https://flowsearch.org)
MySearchBot/1.0</pre>
<p>It runs on Scrapy Cloud (Zyte), so its address changes; the box above knows the ones it used lately. It obeys <code>robots.txt</code>. To stop it:</p>
<pre>User-agent: MySearchBot
Disallow: /</pre></section>

<section id=shot><h2>📸 FlowsearchShot</h2>
<p>Takes one small preview picture of a page (at most 720 pixels wide), shown in our search results and on <a href="/screenshots">/screenshots</a>.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0 FlowsearchShot/1.0 (+https://flowsearch.org/bots)</pre>
<p>For our German pages it calls itself <code>FlowsearchShot-CH</code>.</p></section>

<section id=sniffer><h2>🐽 FlowsearchTrackerSniffer</h2>
<p>Opens a website's front page and notes which other servers it loads things from, to give the site a <a href="/privacy">privacy grade</a>. It reads no personal data, fills in nothing and keeps no copy of the page.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0 FlowsearchTrackerSniffer/1.0 (+https://flowsearch.org/bots)</pre>
<p>Its Polish cousin, who looks at the page as a visitor from the EU:</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0 FlowsearchTrackerSniffer-PL/1.0 (Weszyciel; Pierogi-powered; +https://flowsearch.org/bots)</pre></section>

<section><h2>How the two browsers behave</h2>
<ul>
<li>Both are a real Firefox on our own server, and come through Proton VPN, so the address in your log is the VPN's.</li>
<li>Both obey <code>robots.txt</code>. They solve no captchas. FlowsearchShot never accepts cookie banners; FlowsearchTrackerSniffer presses "accept", to see what a visitor who agrees gets, and forgets the cookies right after.</li>
</ul></section>

<section><h2>🌍 Which address they come from</h2>
%s
<p>These are addresses of Proton VPN. Other people's traffic uses them too, so it is us when the <b>name and the address</b> fit together. The address can change.</p></section>

<section><h2>✋ How to say no</h2>
<p>Put this in your <code>robots.txt</code>:</p>
<pre>User-agent: FlowsearchShot
Disallow: /</pre>
<p>That stops <b>both</b>. To stop only the privacy grade, use <code>User-agent: FlowsearchTrackerSniffer</code> instead.</p>
<p>No pictures at all can also be said on the page itself, with <code>noimageindex</code> or <code>noarchive</code> in a robots meta tag. Pictures already taken can be removed in the <a href="/webmaster">webmaster tools</a>, or write to the address in the <a href="/impressum.txt">Impressum</a>.</p></section>
</main><script>document.querySelectorAll('.bx pre').forEach(p=>{const t=p.textContent,b=document.createElement('button');b.type='button';b.textContent='Copy';b.onclick=()=>navigator.clipboard.writeText(t).then(()=>{b.textContent='Copied'});p.append(b)})</script>`

// botsAddresses: the VPN exits as the screenshot workers last saw them (darkshot/worker.py writes the files).
func botsAddresses() string {
	var b strings.Builder
	for _, e := range []struct{ file, who string }{{"us", "FlowsearchShot and FlowsearchTrackerSniffer"}, {"ch", "FlowsearchShot-CH (German pages)"}, {"eu", "FlowsearchTrackerSniffer (the grade seen from the EU)"}} {
		path := fsData + "/darkshots/exit-" + e.file + ".txt"
		raw, err := os.ReadFile(path)
		info, err2 := os.Stat(path)
		f := strings.Fields(string(raw))
		if err != nil || err2 != nil || len(f) == 0 || net.ParseIP(f[0]) == nil {
			continue
		}
		country := map[string]string{"US": "United States", "CH": "Switzerland", "PL": "Poland"}[f[len(f)-1]]
		fmt.Fprintf(&b, `<li><code>%s</code> %s: %s <small>(seen %s)</small></li>`, f[0], country, e.who, info.ModTime().UTC().Format("2 January 2006, 15:04 UTC"))
	}
	if b.Len() == 0 {
		return `<p>Not known at the moment.</p>`
	}
	return `<ul>` + b.String() + `</ul>`
}

// botsCheck: the answer for a pasted log line, from the name in it and the addresses that were ours.
func botsCheck(line string) string {
	low := strings.ToLower(line)
	browser := strings.Contains(low, "flowsearchshot") || strings.Contains(low, "flowsearchtrackersniffer")
	crawler := strings.Contains(low, "mysearchbot")
	var past map[string]struct {
		First int64 `json:"first"`
		Last  int64 `json:"last"`
	}
	if raw, err := os.ReadFile(fsData + "/darkshots/exits.json"); err == nil {
		json.Unmarshal(raw, &past)
	}
	ours, hasIP := "", false
	for _, f := range strings.FieldsFunc(line, func(c rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF.:", c) }) {
		ip := net.ParseIP(strings.Trim(f, ":."))
		if ip == nil {
			continue
		}
		hasIP = true
		if v, ok := past[ip.String()]; ok {
			day := func(t int64) string { return time.Unix(t, 0).UTC().Format("2 January 2006") }
			ours = ip.String() + " has been our address (seen " + day(v.First) + " to " + day(v.Last) + ")."
			break
		}
	}
	// the crawler's addresses, from the deliveries it made to us (botchart.py)
	var crawled map[string]struct {
		First int64 `json:"first"`
		Last  int64 `json:"last"`
	}
	if raw, err := os.ReadFile(fsData + "/botchart/crawler.json"); err == nil {
		json.Unmarshal(raw, &crawled)
	}
	crawlIP := ""
	for _, f := range strings.FieldsFunc(line, func(c rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF.:", c) }) {
		if ip := net.ParseIP(strings.Trim(f, ":.")); ip != nil {
			if v, ok := crawled[ip.String()]; ok {
				crawlIP = ip.String() + " delivered pages to us (seen " + time.Unix(v.First, 0).UTC().Format("2 January 2006") + " to " + time.Unix(v.Last, 0).UTC().Format("2 January 2006") + ")."
				break
			}
		}
	}
	var yes, text string
	switch {
	case crawler && crawlIP != "":
		yes, text = "✅ Yes, that was us.", "The name is our crawler's, and "+crawlIP
	case crawlIP != "":
		yes, text = "🕷️ Possibly us.", crawlIP+" It is a shared address of Scrapy Cloud, and our name is not in the line."
	case browser && ours != "":
		yes, text = "✅ Yes, that was us.", "The name is one of our browsers and "+ours
	case browser && hasIP:
		yes, text = "❓ Probably not.", "It uses our name, but the address is not one we know. Someone may be pretending, or it was before our list began."
	case browser:
		yes, text = "❓ Maybe.", "That is our browser's name. Add the address to be sure."
	case crawler:
		yes, text = "🕷️ Likely us.", "MySearchBot is our crawler, but this address is not among those we have seen it use. Its addresses change often, and a name can be copied."
	case ours != "":
		yes, text = "🤷 Not under this name.", ours+" But none of our names is in the line, and Proton VPN addresses are shared with other people."
	default:
		yes, text = "❌ Not us.", "Neither one of our names nor one of our addresses is in that line."
	}
	return `<p role=status style="font-size:20px;margin-bottom:4px"><b>` + yes + `</b></p><p>` + html.EscapeString(text) + `</p>`
}

func init() {
	show := func(w http.ResponseWriter, r *http.Request) {
		answer := ""
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
			answer = botsCheck(r.PostFormValue("line"))
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		out := strings.Replace(botsHTML, "%s", botsAddresses(), 1)
		fmt.Fprint(w, page("Was that us? - Flowsearch", "", strings.Replace(out, "{answer}", answer, 1)))
	}
	http.HandleFunc("/bots", show)
	http.HandleFunc("/bot", show)
}
