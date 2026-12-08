package main

// The English home page, like a real search engine: the big logo, one wide search box, a few links. Nothing else.
// Self-contained (class names "fx-*", own <style>).

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
)

const homeFxCSS = `<style>
.fx{min-height:calc(100vh - 120px);display:flex;flex-direction:column;align-items:center;box-sizing:border-box;padding:0 20px}
.fx *{box-sizing:border-box}
.fx a{text-decoration:none}
.fx-bar{width:100%;max-width:1200px;display:flex;justify-content:flex-end;gap:2px;flex-wrap:wrap;padding:16px 0}
.fx-bar a{padding:8px 12px;border-radius:12px;color:#9aa3cc;font-size:14.5px}
.fx-bar a:hover{color:#fff;background:rgba(70,80,150,.35)}
.fx-mid{flex:none;width:100%;max-width:680px;min-height:66vh;display:flex;flex-direction:column;align-items:center;justify-content:center;padding-bottom:4vh}
.fx-more{width:100%;max-width:1200px;padding:10px 0 20px}
.fx-nums{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px}
.fx-nums div{padding:22px 24px;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78))}
.fx-nums b{display:block;font-size:clamp(34px,4.6vw,54px);letter-spacing:-.04em;line-height:1.05;color:#fff}
.fx-nums span{color:#8d94ad;font-size:14px}
.fx-h{margin:40px 0 14px;font-size:13px;letter-spacing:.08em;text-transform:uppercase;color:#8d94ad;font-weight:600}
.fx-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(250px,1fr));gap:14px}
.fx-card{display:block;padding:22px;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));color:#eceff8;transition:background .15s,transform .15s}
.fx-card:hover{background:linear-gradient(145deg,rgba(38,46,98,.85),rgba(16,20,48,.88));transform:translateY(-2px);text-decoration:none}
.fx-ico{font-size:26px;margin-bottom:10px}
.fx-card h3{margin:0 0 4px;font-size:18px}
.fx-card p{margin:0;color:#9aa3cc;font-size:14.5px;line-height:1.45}
.fx-sites{display:flex;flex-wrap:wrap;gap:8px}
.fx-sites a{padding:8px 14px;border-radius:999px;background:rgba(30,35,76,.6);color:#c9cfee;font-size:14px}
.fx-sites a:hover{background:rgba(70,82,170,.65);color:#fff;text-decoration:none}
.fx-sites small{opacity:.6;margin-left:6px}
.fx-logo{display:flex;justify-content:center;margin:0 0 30px;font-size:clamp(46px,9vw,84px);letter-spacing:-.04em}
.fx-logo .logo{font-size:inherit;gap:.18em}
.fx-logo .lm{width:.8em;height:.8em}
.fx-mid .sbox{width:100%;max-width:none;margin:0;position:relative}
.fx-mid .sbox input{width:100%;height:58px;padding:0 120px 0 26px;border:0;border-radius:29px;background:rgba(40,46,92,.55);color:#f2f4ff;font-size:18px;box-shadow:none}
.fx-mid .sbox input::placeholder{color:#8b93bd}
.fx-mid .sbox input:hover{background:rgba(48,55,108,.62)}
.fx-mid .sbox input:focus{outline:none;background:rgba(52,60,118,.72);box-shadow:0 0 0 2px rgba(150,170,255,.5)}
html body .fx-mid .sbox{display:block !important;height:58px}
html body .fx-mid .sbox button{position:absolute !important;right:6px !important;left:auto !important;top:6px !important;bottom:6px !important;height:46px !important;width:auto !important;margin:0 !important;border:0 !important;border-radius:23px !important;padding:0 26px !important;background:#dfe5ff !important;color:#06081a !important;font-weight:700;font-size:16px;line-height:1;cursor:pointer;box-shadow:none !important;transform:none !important}
html body .fx-mid .sbox button:hover{background:#fff !important}
.fx-links{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:26px}
.fx-links a{padding:9px 16px;border-radius:999px;background:rgba(30,35,76,.6);color:#c9cfee;font-size:14.5px}
.fx-links a:hover{background:rgba(60,70,140,.6);color:#fff}
.fx-recent{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:18px;min-height:0}
.fx-recent:empty{display:none}
.fx-recent a{padding:6px 14px;border-radius:999px;background:rgba(20,24,52,.7);color:#9aa3cc;font-size:13.5px}
.fx-recent a:hover{color:#fff;background:rgba(60,70,140,.6)}
.fx-recent .fx-x{background:none;color:#6f789f;font-size:12.5px;cursor:pointer;border:0}
.fx-hint{margin-top:14px;color:#6f789f;font-size:13px}
.fx-hint kbd{padding:1px 8px;border-radius:7px;background:rgba(70,80,160,.4);color:#c9cfee;font:600 12px ui-monospace,Menlo,monospace}
.fx-count{margin-top:22px;color:#6f789f;font-size:13.5px;text-align:center}
@media (max-width:560px){.fx-mid{padding-bottom:6vh}.fx-mid .sbox input{height:52px;font-size:16.5px}.fx-bar a{padding:6px 9px;font-size:14px}}
</style>`

// homeFxJS: the last searches of this browser as chips (kept only in the browser), a placeholder that cycles through example searches,
// and the number of pages counting up when the page opens.
const homeFxJS = `<script>(function(){
  var box=document.getElementById('fxrecent'),inp=document.querySelector('.fx-mid .sbox input');
  function draw(){
    var l=[];try{l=JSON.parse(localStorage.getItem('fs_recent')||'[]')}catch(e){}
    box.textContent='';
    l.slice(0,6).forEach(function(q){var a=document.createElement('a');a.href='/search?q='+encodeURIComponent(q);a.textContent=q;box.appendChild(a)});
    if(l.length){var x=document.createElement('button');x.type='button';x.className='fx-x';x.textContent='clear';x.onclick=function(){try{localStorage.removeItem('fs_recent')}catch(e){}draw()};box.appendChild(x)}
  }
  if(box)draw();
  if(inp&&!matchMedia('(prefers-reduced-motion: reduce)').matches){
    var ex=['linux kernel scheduler','python asyncio tutorial','site:man7.org mmap','rust borrow checker','how does tcp work','docker permission denied'],i=0,base=inp.placeholder;
    setInterval(function(){if(document.hidden||document.activeElement===inp||inp.value)return;i=(i+1)%ex.length;inp.placeholder=ex[i]},3000);
    inp.addEventListener('blur',function(){if(!inp.value)inp.placeholder=base});
  }
  var c=document.querySelector('.fx-count');
  if(c&&!matchMedia('(prefers-reduced-motion: reduce)').matches){c.style.opacity=0;c.style.transition='opacity .8s';setTimeout(function(){c.style.opacity=1},200)}
})();</script>`

func homeNew(r *http.Request, withDVD bool) string {
	st := statsJSON()
	pages, sites := st["pages"].(int), st["sites"].(int)
	dvd := ""
	if withDVD {
		dvd = `<div id=dvd class=dvd>OVER ` + pagesBanner(pages) + ` PAGES INDEXED</div>`
	}
	var links strings.Builder
	de := isDE(r)
	tr := func(en, g string) string {
		if de {
			return g
		}
		return en
	}
	for _, l := range [][2]string{{"/screenshots", "Screenshots"}, {"/ask", tr("Ask real people", "Echte Menschen fragen")}, {"/looks", tr("Search by looks", "Nach Aussehen suchen")}, {"/tools", tr("Tools", "Werkzeuge")}, {"/surprise?pick=page", tr("Surprise me", "Überrasch mich")}, {"/developers", "API"}} {
		links.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, l[0], html.EscapeString(l[1])))
	}
	_ = url.QueryEscape
	posts := 0
	if s := foSummary(); s != nil {
		posts = s["total"]
	}
	perMin := fmt.Sprint(st["pages_per_minute"])
	card := func(href, ico, title, text string) string {
		return fmt.Sprintf(`<a class=fx-card href="%s"><div class=fx-ico>%s</div><h3>%s</h3><p>%s</p></a>`, href, ico, title, text)
	}
	var more strings.Builder
	more.WriteString(`<section class=fx-more><div class=fx-nums>` + fmt.Sprintf(
		`<div><b id=nx-pages data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-sites data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-posts data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-pm data-n="%s">%s</b><span>%s</span></div>`,
		pages, commas(pages), humanN(pages), tr("pages", "Seiten"), sites, commas(sites), humanN(sites), tr("websites", "Websites"), posts, commas(posts), humanN(posts), tr("forum posts", "Forenbeiträge"), html.EscapeString(perMin), html.EscapeString(perMin), tr("pages a minute", "Seiten pro Minute")) + `</div>`)
	more.WriteString(`<h2 class=fx-h>` + tr("What you can do", "Was du tun kannst") + `</h2><div class=fx-grid>`)
	more.WriteString(card("/screenshots", "🖼️", "Screenshots", tr("A gallery of websites as Flowsearch saw them.", "Eine Galerie von Websites, wie Flowsearch sie sah.")))
	more.WriteString(card("/ask", "💬", tr("Ask real people", "Echte Menschen fragen"), tr("Answers from forum discussions where people helped each other.", "Antworten aus Forendiskussionen.")))
	more.WriteString(card("/looks", "🎨", tr("Search by looks", "Nach Aussehen suchen"), tr("Describe how a site looks, or drop a picture.", "Beschreibe, wie eine Seite aussieht, oder lege ein Bild ab.")))
	more.WriteString(card("/live", "⚡", "Live", tr("What Flowsearch is reading right now.", "Was Flowsearch gerade liest.")))
	more.WriteString(card("/tools", "🧮", tr("Tools", "Werkzeuge"), tr("Calculator, units, time in a city and more.", "Rechner, Einheiten, Uhrzeit in einer Stadt und mehr.")))
	more.WriteString(card("/compare", "⚖️", tr("Compare", "Vergleichen"), tr("Put two websites next to each other.", "Zwei Websites nebeneinander.")))
	more.WriteString(card("https://mesh.flowsearch.org/cesium.html", "🏙", tr("3D city scans", "3D-Stadtscans"), tr("Fly through real 3D scans of cities: Berlin, New York, Vienna and more.", "Fliege durch echte 3D-Scans von Städten: Berlin, New York, Wien und mehr.")))
	more.WriteString(card("/developers", "🔌", "API", tr("A free JSON API, a daily data dump and an MCP server.", "Eine freie JSON-API, ein täglicher Datendump und ein MCP-Server.")))
	more.WriteString(card("/quiz", "❓", tr("Guess the website", "Rate die Website"), tr("A screenshot, four choices.", "Ein Screenshot, vier Antworten.")))
	more.WriteString(card("/surprise?pick=page", "🎲", tr("Surprise me", "Überrasch mich"), tr("Open a random page from the web.", "Öffne eine zufällige Seite.")))
	more.WriteString(`</div>`)
	if top, _ := st["top_sites"].([]hostCount); len(top) > 0 {
		more.WriteString(`<h2 class=fx-h>` + tr("Popular websites", "Beliebte Websites") + `</h2><div class=fx-sites>`)
		for i, h := range top {
			if i >= 16 {
				break
			}
			more.WriteString(fmt.Sprintf(`<a href="/search?q=%s">%s<small>%s</small></a>`, url.QueryEscape("site:"+h.Host), html.EscapeString(h.Host), humanN(h.Pages)))
		}
		more.WriteString(`</div>`)
	}
	more.WriteString(`</section>`)
	moreHTML := more.String()
	return homeFxCSS + dvd + `<main class=fx><div class=fx-bar><a href=/live>Live</a><a href=/about>` + tr("About", "Über uns") + `</a><a href=/webmaster>` + tr("Site owners", "Webmaster") + `</a><a href=/settings>` + tr("Settings", "Einstellungen") + `</a></div>` +
		`<div class=fx-mid><div class=fx-logo>` + logoHTML() + `</div>` + searchForm("", tr("Search the web", "Im Web suchen"), true) +
		`<div class=fx-recent id=fxrecent></div><p class=fx-hint>` + tr("Press", "Drücke") + ` <kbd>/</kbd> ` + tr("to search from anywhere", "zum Suchen von überall") + `</p>` +
		`<div class=fx-links>` + links.String() + `</div>` + homeFxJS +
		fmt.Sprintf(`<p class=fx-count>`+tr("%s pages from %s websites · no ads · no tracking", "%s Seiten von %s Websites · keine Werbung · kein Tracking")+`</p>`, humanN(pages), humanN(sites)) +
		`</div>` + moreHTML + `</main>` + homeLiveJS
}
