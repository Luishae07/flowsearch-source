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
	"sort"
	"strings"
	"time"
)

const botsHTML = `<style>
.bx{max-width:820px}.bx .hero{text-align:center;padding:26px 0 6px}.bx .hero h1{font-size:clamp(34px,8vw,56px);margin:0;letter-spacing:-.03em;background:linear-gradient(90deg,#8ab4f8,#c58af8,#f28bc5);-webkit-background-clip:text;background-clip:text;color:transparent}
.bx .trio{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px;margin:20px 0}
.bx .trio a{display:block;padding:20px;border:1px solid var(--line);border-radius:18px;text-decoration:none;color:inherit;text-align:center;transition:transform .2s,border-color .2s}.bx .trio a:hover{transform:translateY(-4px);border-color:var(--acc)}
.bx .trio span{display:block;font-size:46px;line-height:1.2}.bx td,.bx th{padding:4px 10px 4px 0;vertical-align:top}.bx tr+tr td{border-top:1px solid var(--line)}
.bx .ids{display:flex;gap:14px;overflow-x:auto;padding:14px 2px 18px;scroll-snap-type:x mandatory}
.bx .id{flex:0 0 210px;scroll-snap-align:center;border-radius:20px;padding:22px 18px;text-align:center;border:1px solid color-mix(in srgb,var(--c) 45%,transparent);background:linear-gradient(165deg,color-mix(in srgb,var(--c) 28%,transparent),transparent 70%);transition:transform .25s,box-shadow .25s;animation:idin .7s cubic-bezier(.2,.9,.2,1) both}
.bx .id:nth-child(2){animation-delay:.1s}.bx .id:nth-child(3){animation-delay:.2s}.bx .id:nth-child(4){animation-delay:.3s}.bx .id:nth-child(5){animation-delay:.4s}
.bx .id:hover{transform:translateY(-8px) rotate(-1.5deg);box-shadow:0 20px 40px -18px var(--c)}
.bx .id .face{display:block;font-size:58px;line-height:1.1;animation:bob 2.8s ease-in-out infinite alternate}.bx .id:hover .face{animation-duration:.5s}
.bx .id b{display:block;font-size:20px;margin-top:6px}.bx .id i{display:block;font-style:normal;font-size:12px;letter-spacing:.12em;text-transform:uppercase;opacity:.65}
.bx .id strong{display:block;font-size:40px;line-height:1.15;margin-top:12px;color:var(--c)}.bx .id small{display:block;opacity:.7}.bx .id q{display:block;margin-top:12px;font-size:13px;font-style:italic;opacity:.85}
@keyframes idin{from{opacity:0;transform:translateY(30px)}}@keyframes bob{to{transform:translateY(-7px) rotate(5deg)}}
@media (prefers-reduced-motion:reduce){.bx .id,.bx .id .face{animation:none}}
.bx .news{overflow:hidden;white-space:nowrap;border-block:1px solid var(--line);margin:18px 0 4px;padding:10px 0;mask-image:linear-gradient(90deg,transparent,#000 8%,#000 92%,transparent)}
.bx .news>div{display:inline-block;animation:run 45s linear infinite}.bx .news:hover>div{animation-play-state:paused}.bx .news a{margin-right:28px;text-decoration:none;color:inherit}@keyframes run{to{transform:translateX(-50%)}}
.bx .eom{display:flex;gap:18px;align-items:center;border-radius:20px;padding:20px 24px;margin:6px 0 16px;border:2px solid #ffd166;background:linear-gradient(110deg,#ffd16630,transparent 55%,#ffd16618);background-size:200% 100%;animation:shine 5s linear infinite alternate}
.bx .eom span{font-size:56px;animation:bob 2s ease-in-out infinite alternate}.bx .eom small{display:block;letter-spacing:.16em;text-transform:uppercase;opacity:.7}.bx .eom b{font-size:24px}.bx .eom p{margin:4px 0 0}@keyframes shine{to{background-position:100% 0}}
@media (prefers-reduced-motion:reduce){.bx .news>div,.bx .eom,.bx .eom span{animation:none}}
html{scroll-behavior:smooth}.bx section:target{border-color:var(--acc);box-shadow:0 0 0 3px color-mix(in srgb,var(--acc) 30%,transparent)}.bx .trio b{display:block;overflow-wrap:anywhere}.bx .trio small{opacity:.7}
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
<a href="#whisperer"><span>🤫</span><b>RobotsWhisperer</b><small>reads your robots.txt</small></a>
<a href="#scout"><span>🔭</span><b>SitemapScout</b><small>reads your sitemaps</small></a>
</div>
{live}
<section style="overflow-x:auto"><h2>At a glance</h2><table style="width:100%;border-collapse:collapse;font-size:14px;line-height:1.9;text-align:left">
<tr style="border-bottom:1px solid var(--line)"><th>Robot</th><th>When it comes</th><th>From</th><th>robots.txt name to block</th></tr>
<tr><td>🕷️ MySearchBot</td><td>crawling for the search</td><td>Scrapy Cloud</td><td><code>MySearchBot</code></td></tr>
<tr><td>📸 FlowsearchShot</td><td>a preview picture is wanted</td><td>🇺🇸 / 🇨🇭 VPN</td><td><code>FlowsearchShot</code></td></tr>
<tr><td>🐽 TrackerSniffer</td><td>a privacy score is measured</td><td>🇺🇸 + 🇳🇱 + 🇯🇵 VPN</td><td><code>FlowsearchTrackerSniffer</code></td></tr>
<tr><td>🗂️ CardCollector</td><td>your site showed up in search results</td><td>🇨🇭 VPN</td><td>reads robots.txt itself</td></tr>
<tr><td>🤫 RobotsWhisperer</td><td>only when an owner presses "Scan now"</td><td>🇨🇭 VPN</td><td>reads robots.txt itself</td></tr>
<tr><td>🔭 SitemapScout</td><td>only when an owner presses "Scan now"</td><td>🇨🇭 VPN</td><td>asked for by the owner</td></tr>
</table></section>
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
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchShot/1.0 (+https://flowsearch.org/bots)</pre>
<p>For our German pages it calls itself <code>FlowsearchShot-CH</code>.</p></section>

<section id=sniffer><h2>🐽 FlowsearchTrackerSniffer</h2>
<p>Opens a website's front page and notes which other servers it loads things from, to give the site a <a href="/privacy">privacy grade</a>. It reads no personal data, fills in nothing and keeps no copy of the page.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchTrackerSniffer/1.0 (+https://flowsearch.org/bots)</pre>
<p>Its Dutch cousin, who looks at the page as a visitor from the EU:</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchTrackerSniffer-NL/1.0 (Snuffelaar; Aangedreven door koekjes; +https://flowsearch.org/bots)</pre>
<p>And its Japanese cousin:</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchTrackerSniffer-JP/1.0 (Kunkun; Onigiri-powered; +https://flowsearch.org/bots)</pre></section>

<section id=whisperer><h2>🤫 FlowsearchRobotsWhisperer</h2><p>Reads a website's <code>robots.txt</code>, only when its owner presses "Scan now" in our <a href="/webmaster">webmaster tools</a>, through the Swiss exit of Proton VPN.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (compatible; FlowsearchRobotsWhisperer/1.0; +https://flowsearch.org/bots)</pre></section>

<section id=cards><h2>🗂️ FlowsearchCardCollector</h2><p>When a website shows up in our search results (and once for a list of popular websites), it reads the site's <code>/robots.txt</code> and nothing else, to show it as a <a href="/robots">card</a>, at most once a week. It comes through the Swiss exit of Proton VPN.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (compatible; FlowsearchCardCollector/1.0; +https://flowsearch.org/bots)</pre></section>

<section id=scout><h2>🔭 FlowsearchSitemapScout</h2><p>Reads a website's sitemaps, and only when its owner presses "Scan now" in our <a href="/webmaster">webmaster tools</a>. It comes through the Swiss exit of Proton VPN.</p>
<pre style="white-space:pre-wrap;overflow-wrap:anywhere">Mozilla/5.0 (compatible; FlowsearchSitemapScout/1.0; +https://flowsearch.org/bots)</pre></section>

<section><h2>How the two browsers behave</h2>
<ul>
<li>Both are a real Firefox on our own server, and come through Proton VPN, so the address in your log is the VPN's.</li>
<li>Both obey <code>robots.txt</code>. They solve no captchas. FlowsearchShot never accepts cookie banners; FlowsearchTrackerSniffer presses "accept", to see what a visitor who agrees gets, and forgets the cookies right after.</li>
</ul></section>

<section><h2>🌍 Which address they come from</h2>
%s
<p>These are addresses of Proton VPN. Other people's traffic uses them too, so it is us when the <b>name and the address</b> fit together. The address can change.</p></section>

<section id=visiting><h2>🚪 Your robot visiting us</h2>
<ul>
<li>Pages show a Cloudflare captcha to visitors it has not checked yet. Verified bots, search engines among them, are not asked.</li>
<li>Programs need a free <a href="/developers#keys">API key</a>. Without one the API answers with the captcha.</li>
<li>Some AI bots and hosting networks are blocked. <a href="/robots.txt">/robots.txt</a> says what may be crawled.</li>
</ul></section>

<section><h2>✋ How to say no</h2>
<p>Put this in your <code>robots.txt</code>:</p>
<pre>User-agent: FlowsearchShot
Disallow: /</pre>
<p>That stops <b>both</b>. To stop only the privacy grade, use <code>User-agent: FlowsearchTrackerSniffer</code> instead.</p>
<p>No pictures at all can also be said on the page itself, with <code>noimageindex</code> or <code>nosnippet</code> in a robots meta tag. Pictures already taken can be removed in the <a href="/webmaster">webmaster tools</a>, or write to the address in the <a href="/impressum.txt">Impressum</a>.</p></section>
</main><script>document.querySelectorAll('.bx pre').forEach(p=>{const t=p.textContent,b=document.createElement('button');b.type='button';b.textContent='Copy';b.onclick=()=>navigator.clipboard.writeText(t).then(()=>{b.textContent='Copied'});p.append(b)});document.querySelectorAll('.bx strong[data-n]').forEach(e=>{const to=+e.dataset.n,t0=performance.now();(function f(t){const k=Math.min(1,(t-t0)/1400);e.textContent=Math.round(to*(1-Math.pow(1-k,3))).toLocaleString('en-US');if(k<1)requestAnimationFrame(f)})(t0)})</script>`

// botsLive: what the robots have really been doing, as ID cards with one number each.
func botsLive() string {
	st := statsJSON()
	shots := 0
	for _, e := range shotList() {
		if time.Since(e.At) < 24*time.Hour {
			shots++
		}
	}
	sniffed := 0
	trLoad()
	grdMu.RLock()
	for _, r := range trRatings {
		if time.Since(time.Unix(r.At, 0)) < 24*time.Hour {
			sniffed++
		}
	}
	grdMu.RUnlock()
	scans := 0
	if list, err := os.ReadDir(scanDir); err == nil {
		for _, f := range list {
			if i, err := f.Info(); err == nil && time.Since(i.ModTime()) < 24*time.Hour {
				scans++
			}
		}
	}
	var b strings.Builder
	// the pig's latest finds, as a running line
	var latest []*trackRating
	grdMu.RLock()
	for _, r := range trRatings {
		if time.Since(time.Unix(r.At, 0)) < time.Hour && !adultHost(r.Site) {
			latest = append(latest, r)
		}
	}
	grdMu.RUnlock()
	sort.Slice(latest, func(i, j int) bool { return latest[i].At > latest[j].At })
	if len(latest) > 14 {
		latest = latest[:14]
	}
	if len(latest) > 0 {
		var line strings.Builder
		for _, r := range latest {
			n := trOut10(r.Score)
			fmt.Fprintf(&line, `<a href="/site/%s#privacy">🐽 %s <b style="color:%s">%d/10</b></a>`, html.EscapeString(r.Site), html.EscapeString(r.Site), trColor10(n), n)
		}
		b.WriteString(`<div class=news aria-label="Latest sniffed websites"><div>` + line.String() + line.String() + `</div></div>`)
	}
	b.WriteString(`<div class=ids>`)
	card := func(colour, icon, name, job, quote, label string, n int) {
		fmt.Fprintf(&b, `<div class=id style="--c:%s"><span class=face>%s</span><b>%s</b><i>%s</i><strong data-n="%d">%s</strong><small>%s</small><q>%s</q></div>`, colour, icon, name, job, n, commas(n), label, quote)
	}
	pages, _ := st["pages"].(int)
	card("#8ab4f8", "🕷️", "Spider", "Head of Reading", "I have read things you would not believe.", "pages in the index", pages)
	card("#c58af8", "📸", "Shot", "Staff Photographer", "Hold still. Dark mode on.", "pictures in 24 hours", shots)
	card("#f28bc5", "🐽", "Sniffer", "Chief Nose", "I smell… eleven trackers.", "websites sniffed in 24 hours", sniffed)
	card("#ffd166", "🤫", "Whisperer", "Rule Listener", "Tell me your rules. Quietly.", "websites scanned in 24 hours", scans)
	card("#5eead4", "🔭", "Scout", "Map Explorer", "There is a page over that hill.", "websites scanned in 24 hours", scans)
	b.WriteString(`</div>`)
	b.WriteString(`<div class=eom><span>🏆</span><div><small>Employee of the month</small><b>The Sniffer 🐽</b><p>For sniffing ` + commas(sniffed) + ` websites in one day without a single complaint about the smell.</p></div></div>`)
	return b.String()
}

// botsAddresses:the VPN exits as the screenshot workers last saw them (darkshot/worker.py writes the files).
func botsAddresses() string {
	var b strings.Builder
	for _, e := range []struct{ file, who string }{{"us", "FlowsearchShot and FlowsearchTrackerSniffer"}, {"ch", "FlowsearchShot-CH (German pages), FlowsearchRobotsWhisperer and FlowsearchSitemapScout"}, {"eu", "FlowsearchTrackerSniffer (the grade seen from the EU)"}, {"jp", "FlowsearchTrackerSniffer (the grade seen from Japan)"}} {
		path := fsData + "/darkshots/exit-" + e.file + ".txt"
		raw, err := os.ReadFile(path)
		info, err2 := os.Stat(path)
		f := strings.Fields(string(raw))
		if err != nil || err2 != nil || len(f) == 0 || net.ParseIP(f[0]) == nil {
			continue
		}
		country := map[string]string{"US": "United States", "CH": "Switzerland", "NL": "Netherlands", "JP": "Japan","PL": "Poland"}[f[len(f)-1]]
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
	browser := strings.Contains(low, "flowsearchshot") || strings.Contains(low, "flowsearchtrackersniffer") || strings.Contains(low, "flowsearchsitemapscout") || strings.Contains(low, "flowsearchrobotswhisperer")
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
		fmt.Fprint(w, page("Was that us? - Flowsearch", "", strings.Replace(strings.Replace(out, "{live}", botsLive(), 1), "{answer}", answer, 1)))
	}
	http.HandleFunc("/bots", show)
	http.HandleFunc("/bot", show)
}
