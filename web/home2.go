package main

// The new English home page: a navigation bar, a headline with the big search box, and a "bento" grid of cards of different sizes (styles in ui2.go).
// The German home page (homeBody in main.go) stays as it was.

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
)

func homeNewOld(r *http.Request, withDVD bool) string {
	st := statsJSON()
	pages, sites := st["pages"].(int), st["sites"].(int)
	dvd := ""
	if withDVD { // the bouncing banner of the settings page
		dvd = `<div id=dvd class=dvd>OVER ` + pagesBanner(pages) + ` PAGES INDEXED</div>`
	}
	posts := 0
	if s := foSummary(); s != nil {
		posts = s["total"]
	}
	top, _ := st["top_sites"].([]hostCount)

	// pictures for the Screenshots card: popular sites that have a screenshot
	var thumbs strings.Builder
	n := 0
	for _, h := range top {
		host := strings.TrimPrefix(strings.ToLower(h.Host), "www.")
		if n >= 4 || shotFile(host) == "" || isBlocked(host) || adultHost(host) {
			continue
		}
		fmt.Fprintf(&thumbs, `<img src="/shot/%s.jxl" alt="" loading=lazy onerror="this.remove()">`, url.PathEscape(host))
		n++
	}
	var tries, chips strings.Builder
	for _, q := range []string{"linux kernel", "python asyncio", "site:man7.org mmap", "rust borrow checker", "firefox"} {
		tries.WriteString(fmt.Sprintf(`<a class=chip href="/search?q=%s">%s</a>`, url.QueryEscape(q), html.EscapeString(q)))
	}
	for i, h := range top {
		if i >= 12 {
			break
		}
		chips.WriteString(fmt.Sprintf(`<a class=chip href="/search?q=%s">%s<small style="margin-left:6px;opacity:.65">%s</small></a>`, url.QueryEscape("site:"+h.Host), html.EscapeString(h.Host), humanN(h.Pages)))
	}
	card := func(cls, href, title, text, art string) string {
		return fmt.Sprintf(`<a class="nx-b nx-%s" href="%s">%s<h3>%s</h3><p>%s</p></a>`, cls, href, art, title, text)
	}
	perMin := fmt.Sprint(st["pages_per_minute"])
	var b strings.Builder
	b.WriteString(dvd + `<main class=nx><div class=nx-nav>` + logoHTML() + `<nav><a href=/screenshots>Screenshots</a><a href=/live>Live</a><a href=/developers>API</a><a href=/about>About</a><a href=/webmaster>Site owners</a><a href=/settings>Settings</a></nav></div>`)
	b.WriteString(`<section class=nx-hero><p class=nx-badge><i></i>Independent · open source · no tracking</p>` +
		`<h1>Search the web <em>without being watched.</em></h1>` +
		`<p class=nx-sub>Its own crawler, its own index, forum posts, website screenshots and a free API. No ads and no profiles.</p>` +
		searchForm("", "Search the web", true) +
		`<div class=nx-try><span>Try</span>` + tries.String() + `</div></section>`)
	b.WriteString(`<section class=nx-bento>`)
	b.WriteString(`<a class="nx-b nx-shots" href=/screenshots><div class=nx-thumbs>` + thumbs.String() + `</div><h3>Screenshots</h3><p>A gallery of websites as Flowsearch saw them. Save favourites, play a slideshow.</p></a>`)
	b.WriteString(card("ask", "/ask", "Ask real people", "Find answers in forum discussions, where people helped each other.",
		`<div class=nx-art><span class=nx-q>“docker permission denied”</span><span class=nx-q>“best way to learn rust”</span><span class=nx-q>`+humanN(posts)+` forum posts</span></div>`))
	b.WriteString(card("looks", "/looks", "Search by looks", "Describe how a website looks, or drop a picture, and find similar sites.",
		`<div class=nx-art><span class=nx-q>“a dark blog with a big photo”</span><span class=nx-q>or drop a picture</span></div>`))
	b.WriteString(card("live", "/live", "Live", "What Flowsearch is reading right now, as it happens.",
		`<div class=nx-art><span class=nx-live-n><i class=nx-pulse></i><b id=nx-pm data-n="`+html.EscapeString(perMin)+`">`+html.EscapeString(perMin)+`</b> pages a minute</span></div>`))
	b.WriteString(card("surprise", "/surprise?pick=page", "Surprise me", "Open a random page from the web.", `<div class="nx-art nx-big">🎲</div>`))
	b.WriteString(card("tools", "/tools", "Tools", "Calculator, units, time in a city and more.", `<div class=nx-art><code class=nx-code>12 km in miles → 7.46</code></div>`))
	b.WriteString(card("compare", "/compare", "Compare", "Put two websites next to each other.", `<div class=nx-art><span class=nx-q>site A</span><span class=nx-q>⇄</span><span class=nx-q>site B</span></div>`))
	b.WriteString(card("api", "/developers", "API", "A free JSON API, a daily data dump and an MCP server.", `<div class=nx-art><code class=nx-code>GET /api/v1/search?q=rust</code></div>`))
	b.WriteString(card("quiz", "/quiz", "Guess the website", "A screenshot, four choices.", `<div class="nx-art nx-big">?</div>`))
	b.WriteString(`</section>`)
	b.WriteString(fmt.Sprintf(`<p class=nx-livetag><i class=nx-pulse></i>These numbers are live</p><section class=nx-stats><div><b id=nx-pages data-n="%d" title="%s">%s</b><span>pages</span></div><div><b id=nx-sites data-n="%d" title="%s">%s</b><span>websites</span></div><div><b id=nx-posts data-n="%d" title="%s">%s</b><span>forum posts</span></div><div><b>0</b><span>trackers</span></div></section>`,
		pages, commas(pages), humanN(pages), sites, commas(sites), humanN(sites), posts, commas(posts), humanN(posts)))
	if chips.Len() > 0 {
		b.WriteString(`<section class=nx-sites><h4>Popular websites</h4><div class=chips>` + chips.String() + `</div></section>`)
	}
	b.WriteString(`</main>` + homeLiveJS)
	return b.String()
}

// homeLiveJS makes the numbers of the home page live: pages, websites and pages a minute come over the WebSocket /ws/stats (the same feed as the Live page),
// the forum posts are asked for every 20 seconds. A number glides to its new value. Nothing runs while the tab is hidden.
const homeLiveJS = `<script>(function(){
var $=function(i){return document.getElementById(i)},cur={};
function fmt(n){if(n>=1e6)return(n/1e6).toFixed(1)+'M';if(n>=1e4)return Math.round(n/1e3)+'k';if(n>=1e3)return(n/1e3).toFixed(1)+'k';return String(n)}
function show(id,n,small){var e=$(id);if(!e||typeof n!=='number')return;
  e.title=n.toLocaleString('en-GB');
  var from=cur[id]!=null?cur[id]:(+e.dataset.n||n),t0=performance.now();cur[id]=n;
  if(from===n)return;
  (function step(t){var k=Math.min(1,(t-t0)/800),v=Math.round(from+(n-from)*k);e.textContent=small?String(v):fmt(v);if(k<1&&!document.hidden)requestAnimationFrame(step)})(t0);
}
var ws;
function connect(){
  if(document.hidden)return;
  try{ws=new WebSocket((location.protocol==='https:'?'wss':'ws')+'://'+location.host+'/ws/stats')}catch(e){return}
  ws.onmessage=function(e){var m;try{m=JSON.parse(e.data)}catch(x){return}
    if(m.p!==undefined)show('nx-pages',m.p);
    if(m.s!==undefined)show('nx-sites',m.s);
    if(m.pm!==undefined)show('nx-pm',m.pm,true)};
  ws.onclose=function(){if(!document.hidden)setTimeout(connect,2500)};
}
function posts(){if(document.hidden)return;fetch('/api/v1/forums').then(function(r){return r.json()}).then(function(d){show('nx-posts',d.posts)}).catch(function(){})}
document.addEventListener('visibilitychange',function(){if(!document.hidden){if(!ws||ws.readyState>1)connect();posts()}});
connect();setInterval(posts,20000);
})();</script>`
