package main

// The fourth home page: a full dashboard, no empty space. Top: the search (left) next to a live "just crawled" feed (right).
// Then four number tiles, then three columns (popular websites, newest pages, screenshots), then the feature cards.

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
)

const home4CSS = `<style>
.hx{max-width:1280px;margin:0 auto;padding:0 20px 30px}
.hx *{box-sizing:border-box}
.hx a{text-decoration:none}
.hx-bar{display:flex;align-items:center;gap:6px;flex-wrap:wrap;padding:16px 0}
.hx-bar nav{margin-left:auto;display:flex;gap:2px;flex-wrap:wrap}
.hx-bar nav a{padding:8px 13px;border-radius:12px;color:#9aa3cc;font-size:14.5px}
.hx-bar nav a:hover{color:#fff;background:rgba(70,80,150,.35)}
.hx-hero{display:grid;grid-template-columns:minmax(0,1.25fr) minmax(0,1fr);gap:22px;align-items:stretch;margin-top:8px}
.hx-search{padding:44px 40px;border-radius:28px;background:linear-gradient(145deg,rgba(30,36,84,.8),rgba(12,15,36,.85));display:flex;flex-direction:column;justify-content:center}
.hx-search h1{margin:0 0 8px;font-size:clamp(34px,4.6vw,60px);line-height:1.04;letter-spacing:-.045em;font-weight:800;color:#fff}
.hx-search h1 span{color:#a9c1ff}
.hx-search p.hx-lead{margin:0 0 24px;color:#9aa3cc;font-size:17px;line-height:1.5;max-width:30em}
.hx-search .sbox{position:relative;display:block;margin:0;max-width:none;width:100%}
.hx-search .sbox input{width:100%;height:60px;padding:0 128px 0 26px;border:0;border-radius:30px;background:rgba(5,7,22,.7);color:#f2f4ff;font-size:18px;box-shadow:none}
.hx-search .sbox input::placeholder{color:#7f88b0}
.hx-search .sbox input:focus{outline:none;box-shadow:0 0 0 2px rgba(150,170,255,.55)}
html body .hx-search .sbox button{position:absolute !important;right:6px !important;top:6px !important;bottom:6px !important;height:48px !important;margin:0 !important;border:0 !important;border-radius:24px !important;padding:0 26px !important;background:#dfe5ff !important;color:#06081a !important;font-weight:700;font-size:16px;cursor:pointer}
.hx-chips{display:flex;flex-wrap:wrap;gap:8px;margin-top:18px}
.hx-chips a{padding:8px 15px;border-radius:999px;background:rgba(40,46,100,.55);color:#c9cfee;font-size:14px}
.hx-chips a:hover{background:rgba(80,95,190,.6);color:#fff}
.hx-hint{margin:14px 0 0;color:#6f789f;font-size:13px}
.hx-hint kbd{padding:1px 8px;border-radius:7px;background:rgba(70,80,160,.4);color:#c9cfee;font:600 12px ui-monospace,Menlo,monospace}
.hx-box{padding:22px 24px;border-radius:24px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));min-width:0}
.hx-box h2{margin:0 0 14px;display:flex;align-items:center;gap:9px;font-size:12.5px;letter-spacing:.09em;text-transform:uppercase;color:#8d94ad;font-weight:600}
.hx-dot{width:9px;height:9px;border-radius:50%;background:#3ecf8e;display:inline-block;animation:hxp 1.8s infinite}
@keyframes hxp{70%{box-shadow:0 0 0 9px rgba(62,207,142,0)}100%{box-shadow:0 0 0 0 rgba(62,207,142,0)}}
.hx-feed{display:flex;flex-direction:column;gap:4px}
.hx-feed a{display:block;padding:9px 12px;border-radius:12px;color:#d6dbf5;font-size:14.5px;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.hx-feed a small{display:block;color:#7f88b0;font-size:12.5px;overflow:hidden;text-overflow:ellipsis}
.hx-feed a:hover{background:rgba(60,70,140,.35);color:#fff}
.hx-nums{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px;margin-top:14px}
.hx-nums div{padding:22px 24px;border-radius:22px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78))}
.hx-nums b{display:block;font-size:clamp(32px,4vw,52px);letter-spacing:-.04em;line-height:1.05;color:#fff}
.hx-nums span{color:#8d94ad;font-size:14px}
.hx{display:flex;flex-direction:column}
.hx-sur{order:4;display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.4fr);gap:22px;margin-top:14px;padding:30px;border-radius:26px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78))}
.hx-sl h2{margin:0 0 6px;font-size:26px;letter-spacing:-.03em;color:#fff}
.hx-sl p{margin:0 0 16px;color:#9aa3cc}
.hx-sl form{display:flex;flex-direction:column;gap:8px}
.hx-sl input{height:48px;padding:0 18px;border:0;border-radius:24px;background:rgba(5,7,22,.7);color:#f2f4ff;font-size:16px}
.hx-sl input:focus{outline:none;box-shadow:0 0 0 2px rgba(150,170,255,.55)}
.hx-sl button{height:46px;border:0;border-radius:23px;background:#dfe5ff;color:#06081a;font-weight:700;font-size:15px;cursor:pointer}
.hx-sf{display:flex;gap:12px;flex-wrap:wrap;align-items:center}
.hx-sf select{flex:1 1 260px;height:54px;padding:0 20px;border:0;border-radius:27px;background:rgba(5,7,22,.7);color:#f2f4ff;font-size:16.5px;cursor:pointer}
.hx-sf select option{background:#0d1030;color:#f2f4ff}
.hx-sf input{flex:1 1 240px;height:54px;padding:0 20px;border:0;border-radius:27px;background:rgba(5,7,22,.7);color:#f2f4ff;font-size:16px}
.hx-sf input[hidden]{display:none}
.hx-sf button{height:54px;padding:0 32px;border:0;border-radius:27px;background:#dfe5ff;color:#06081a;font-weight:800;font-size:16px;cursor:pointer}
.hx-sf button:hover{background:#fff}
.hx-sur{align-items:center}
.hx-so{display:grid;grid-template-columns:repeat(auto-fill,minmax(190px,1fr));gap:10px;align-content:start}
.hx-so a{display:flex;align-items:center;gap:10px;padding:14px 16px;border-radius:16px;background:rgba(5,7,22,.55);color:#e4e8fb;font-size:15px}
.hx-so a:hover{background:rgba(80,95,190,.55);color:#fff}
.hx-so a span{font-size:20px}
@media (max-width:980px){.hx-sur{grid-template-columns:1fr}}
.hx-bar{order:-1}.hx-hero{order:0}.hx-forums{order:1}.hx-fposts{order:2}.hx-nums{order:3}.hx-cols{order:4}.hx-grid{order:5}
.hx-fposts{margin-top:14px}
.hx-fh{margin:0 0 14px;display:flex;justify-content:space-between;align-items:baseline;font-size:13px;letter-spacing:.09em;text-transform:uppercase;color:#8d94ad;font-weight:600}
.hx-fh a{color:#ffc878;letter-spacing:0;text-transform:none;font-size:14px}
.hx-pgrid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px}
.hx-post{display:block;padding:20px 22px;border-radius:22px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));color:#eceff8;min-width:0;transition:background .15s,transform .15s}
.hx-post:hover{background:linear-gradient(145deg,rgba(38,46,98,.85),rgba(16,20,48,.88));transform:translateY(-2px)}
.hx-pm{display:flex;justify-content:space-between;gap:10px;color:#ffc878;font-size:12.5px;font-weight:600;margin-bottom:8px}
.hx-pm span:first-child{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.hx-post h3{margin:0 0 8px;font-size:17px;line-height:1.3;color:#fff}
.hx-post p{margin:0;color:#aab2d6;font-size:14px;line-height:1.5;display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.hx-ans{margin-top:12px;padding:10px 12px;border-radius:12px;background:rgba(5,7,22,.6);color:#c9cfee;font-size:13.5px;line-height:1.45}
.hx-ans b{display:block;color:#8be9b0;font-size:11.5px;letter-spacing:.07em;text-transform:uppercase;margin-bottom:3px}
@media (max-width:980px){.hx-pgrid{grid-template-columns:1fr}}
.hx-forums{display:grid;grid-template-columns:minmax(0,1.5fr) minmax(0,1fr);gap:26px;margin-top:14px;padding:40px;border-radius:28px;background:radial-gradient(600px 300px at 0% 0%,rgba(90,110,255,.28),transparent 70%),radial-gradient(500px 300px at 100% 100%,rgba(255,160,90,.16),transparent 70%),linear-gradient(145deg,rgba(26,31,68,.85),rgba(10,12,32,.9))}
.hx-tag{display:inline-block;padding:5px 12px;border-radius:999px;background:#dfe5ff;color:#06081a;font-size:12px;font-weight:800;letter-spacing:.08em}
.hx-fl h2{margin:14px 0 10px;font-size:clamp(30px,4vw,50px);line-height:1.05;letter-spacing:-.04em;color:#fff}
.hx-fl h2 em{font-style:normal;color:#ffc878}
.hx-fl p{margin:0 0 20px;color:#b4bce0;font-size:16.5px;line-height:1.6;max-width:38em}
.hx-fsearch{display:flex;gap:8px;max-width:560px}
.hx-fsearch input{flex:1;min-width:0;height:52px;padding:0 20px;border:0;border-radius:26px;background:rgba(5,7,22,.7);color:#f2f4ff;font-size:16.5px}
.hx-fsearch input:focus{outline:none;box-shadow:0 0 0 2px rgba(150,170,255,.55)}
.hx-fsearch button{height:52px;padding:0 24px;border:0;border-radius:26px;background:#ffc878;color:#1a1204;font-weight:800;font-size:15.5px;cursor:pointer}
.hx-fsearch button:hover{background:#ffd89a}
.hx-fex{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}
.hx-fex a{padding:7px 14px;border-radius:999px;background:rgba(40,46,100,.55);color:#c9cfee;font-size:13.5px}
.hx-fex a:hover{background:rgba(80,95,190,.6);color:#fff}
.hx-fr{display:grid;grid-template-columns:1fr 1fr;gap:12px;align-content:center}
.hx-fr div{padding:18px 20px;border-radius:20px;background:rgba(5,7,22,.55)}
.hx-fr b{display:block;font-size:clamp(28px,3.4vw,42px);letter-spacing:-.04em;line-height:1.05;color:#fff}
.hx-fr span{color:#8d94ad;font-size:13.5px}
.hx-go{grid-column:1 / -1;text-align:center;padding:14px;border-radius:20px;background:#dfe5ff;color:#06081a;font-weight:800}
.hx-go:hover{background:#fff}
@media (max-width:980px){.hx-forums{grid-template-columns:1fr;padding:26px 22px}.hx-fsearch{flex-wrap:wrap}.hx-fsearch button{width:100%}}
.hx-cols{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px;margin-top:14px}
.hx-list{display:flex;flex-direction:column;gap:2px}
.hx-list a{display:flex;justify-content:space-between;gap:10px;padding:9px 12px;border-radius:12px;color:#d6dbf5;font-size:14.5px}
.hx-list a span{color:#7f88b0;font-size:13px}
.hx-list a:hover{background:rgba(60,70,140,.35);color:#fff}
.hx-thumbs{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.hx-thumbs a{display:block;position:relative;border-radius:14px;overflow:hidden;background:#0b0e24;aspect-ratio:16/10}
.hx-thumbs img{width:100%;height:100%;object-fit:cover;object-position:top;display:block}
.hx-thumbs span{position:absolute;left:0;right:0;bottom:0;padding:16px 10px 6px;background:linear-gradient(transparent,rgba(0,0,0,.8));color:#fff;font-size:12.5px;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.hx-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(230px,1fr));gap:14px;margin-top:14px}
.hx-card{display:block;padding:22px;border-radius:22px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));color:#eceff8;transition:background .15s,transform .15s}
.hx-card:hover{background:linear-gradient(145deg,rgba(38,46,98,.85),rgba(16,20,48,.88));transform:translateY(-2px)}
.hx-card i{display:block;font-style:normal;font-size:26px;margin-bottom:8px}
.hx-card h3{margin:0 0 4px;font-size:17.5px}
.hx-card p{margin:0;color:#9aa3cc;font-size:14.5px;line-height:1.45}
@media (max-width:980px){.hx-hero{grid-template-columns:1fr}.hx-nums{grid-template-columns:repeat(2,minmax(0,1fr))}.hx-cols{grid-template-columns:1fr}.hx-search{padding:30px 22px}}
/* fix for "cramped": blocks wrap onto new rows instead of squeezing side by side, padding is moderate again */
.hx{max-width:1180px;padding:0 24px 60px}
.hx-hero{grid-template-columns:1fr}
.hx-forums{grid-template-columns:1fr;padding:44px 40px;gap:32px}
.hx-fr{grid-template-columns:repeat(4,minmax(0,1fr))}
.hx-fr .hx-go{grid-column:1 / -1}
.hx-nums{grid-template-columns:repeat(auto-fit,minmax(230px,1fr))}
.hx-cols{grid-template-columns:repeat(auto-fit,minmax(340px,1fr))}
.hx-pgrid{grid-template-columns:repeat(auto-fit,minmax(340px,1fr))}
.hx-sur{grid-template-columns:1fr;padding:34px 34px}
.hx-search{padding:48px 44px}
.hx-box{padding:28px 28px}
.hx-post{padding:24px 26px}
.hx-card{padding:26px}
.hx-nums div{padding:26px 28px}
/* phones: much shorter page, only the main things stay */
@media (max-width:700px){
 .hx{padding:0 14px 30px}
 .hx-bar{padding:14px 0 8px}.hx-bar nav{display:none}
 .hx-search{padding:24px 18px}
 .hx-search h1{font-size:30px}
 .hx-lead,.hx-hint{display:none}
 .hx-chips{margin-top:14px;gap:8px}
 .hx-box{padding:18px}
 .hx-feed a:nth-child(n+4){display:none}
 .hx-forums{padding:22px 18px;gap:16px}
 .hx-fl p,.hx-fex{display:none}
 .hx-fl h2{font-size:26px;margin:12px 0 12px}
 .hx-fr div{padding:14px}.hx-fr b{font-size:26px}
 .hx-pgrid .hx-post:nth-child(n+3){display:none}
 .hx-post p{-webkit-line-clamp:2}.hx-ans{display:none}
 .hx-forums,.hx-fposts,.hx-nums,.hx-cols,.hx-sur,.hx-grid{margin-top:16px}
 .hx-nums,.hx-cols,.hx-grid{display:none}
 .hx-sur{padding:20px 18px}.hx-so{grid-template-columns:1fr 1fr;gap:8px}.hx-so a{padding:12px}.hx-so a:nth-child(n+5){display:none}
}
@media (max-width:700px){.hx-fr{grid-template-columns:1fr 1fr}.hx-cols,.hx-pgrid{grid-template-columns:1fr}}
/* room to breathe: wider gaps between the blocks, more padding inside them, calmer type */
.hx{max-width:1240px;padding:0 28px 60px}
.hx-bar{padding:26px 0 18px}
.hx-hero,.hx-nums,.hx-cols,.hx-grid,.hx-pgrid{gap:28px}
.hx-forums,.hx-fposts,.hx-nums,.hx-cols,.hx-sur,.hx-grid{margin-top:48px}
.hx-hero{margin-top:18px}
.hx-search{padding:64px 56px}
.hx-search h1{margin-bottom:16px}
.hx-search p.hx-lead{margin-bottom:34px;line-height:1.65}
.hx-chips{gap:12px;margin-top:28px}
.hx-chips a,.hx-fex a{padding:10px 18px}
.hx-hint{margin-top:22px}
.hx-box{padding:34px 34px}
.hx-box h2{margin-bottom:22px}
.hx-feed{gap:10px}.hx-feed a{padding:14px 16px;line-height:1.45}
.hx-forums{padding:60px 56px;gap:48px}
.hx-fl h2{margin:22px 0 16px}
.hx-fl p{margin-bottom:30px;line-height:1.7}
.hx-fex{gap:12px;margin-top:26px}
.hx-fr{gap:18px}.hx-fr div{padding:26px 26px}
.hx-nums div{padding:34px 32px}
.hx-list{gap:8px}.hx-list a{padding:13px 16px}
.hx-thumbs{gap:16px}
.hx-post{padding:30px 30px}
.hx-pm{margin-bottom:14px}
.hx-post h3{margin-bottom:14px;line-height:1.4}
.hx-post p{line-height:1.65}
.hx-ans{margin-top:18px;padding:14px 16px}
.hx-fh{margin-bottom:24px}
.hx-sur{padding:44px 44px;gap:40px}
.hx-sl p{margin-bottom:24px}
.hx-sl form{gap:14px}
.hx-so{gap:16px}.hx-so a{padding:20px 20px}
.hx-card{padding:32px}
.hx-card i{margin-bottom:16px}
.hx-card h3{margin-bottom:8px}
@media (max-width:980px){.hx{padding:0 16px 40px}.hx-search,.hx-forums,.hx-box,.hx-sur{padding:30px 24px}.hx-hero,.hx-nums,.hx-cols,.hx-grid,.hx-pgrid{gap:18px}.hx-forums,.hx-fposts,.hx-nums,.hx-cols,.hx-sur,.hx-grid{margin-top:30px}}
@media (prefers-reduced-motion:reduce){.hx-dot{animation:none}.hx-card{transition:none}.hx-card:hover{transform:none}}
</style>`

func homeNew4(r *http.Request, withDVD bool) string {
	st := statsJSON()
	pages, sites := st["pages"].(int), st["sites"].(int)
	de := isDE(r)
	tr := func(en, g string) string {
		if de {
			return g
		}
		return en
	}
	dvd := ""
	if withDVD {
		dvd = `<div id=dvd class=dvd>OVER ` + pagesBanner(pages) + ` PAGES INDEXED</div>`
	}
	posts := 0
	if s := foSummary(); s != nil {
		posts = s["total"]
	}
	top, _ := st["top_sites"].([]hostCount)
	perMin := fmt.Sprint(st["pages_per_minute"])

	// the newest pages the crawler saved (adult and removed pages left out)
	var feed strings.Builder
	n := 0
	for _, p := range justSaved(10) { // the forum posts that were saved last
		if n >= 7 {
			break
		}
		t, _ := p["t"].(string)
		u, _ := p["u"].(string)
		c, _ := p["c"].(string)
		i, _ := p["i"].(string)
		m, _ := p["m"].(int)
		if t == "" || u == "" {
			continue
		}
		feed.WriteString(fmt.Sprintf(`<a href="%s" rel="noopener noreferrer">%s<small>%s · %s · 💬 %d</small></a>`, html.EscapeString(u), html.EscapeString(t), html.EscapeString(c), html.EscapeString(i), m))
		n++
	}
	var topList, newList, thumbs strings.Builder
	for i, h := range top {
		if i >= 9 {
			break
		}
		topList.WriteString(fmt.Sprintf(`<a href="/search?q=%s">%s<span>%s</span></a>`, url.QueryEscape("site:"+h.Host), html.EscapeString(h.Host), humanN(h.Pages)))
	}
	t := 0
	for _, h := range top {
		host := strings.TrimPrefix(strings.ToLower(h.Host), "www.")
		if t >= 6 || shotFile(host) == "" || isBlocked(host) || adultHost(host) {
			continue
		}
		thumbs.WriteString(fmt.Sprintf(`<a href="/site/%s"><img src="/shot/%s.jxl" alt="" loading=lazy onerror="this.parentNode.remove()"><span>%s</span></a>`, url.PathEscape(host), url.PathEscape(host), html.EscapeString(host)))
		t++
	}
	for _, q := range []string{"linux kernel", "python asyncio", "site:man7.org mmap", "rust borrow checker", "docker permission denied", "how does tcp work", "firefox", "sqlite wal"} {
		newList.WriteString(fmt.Sprintf(`<a href="/search?q=%s">%s<span>→</span></a>`, url.QueryEscape(q), html.EscapeString(q)))
	}
	card := func(href, ico, title, text string) string {
		return fmt.Sprintf(`<a class=hx-card href="%s"><i>%s</i><h3>%s</h3><p>%s</p></a>`, href, ico, title, text)
	}
	var b strings.Builder
	b.WriteString(home4CSS + dvd + `<main class=hx><div class=hx-bar>` + logoHTML() + `<nav><a href=/ask style="background:#ffc878;color:#1a1204;font-weight:700">` + tr("Forums", "Foren") + `</a><a href=/screenshots>Screenshots</a><a href=/live>Live</a><a href=/developers>API</a><a href=/about>` + tr("About", "Über uns") + `</a><a href=/webmaster>` + tr("Site owners", "Webmaster") + `</a><a href=/settings>` + tr("Settings", "Einstellungen") + `</a></nav></div>`)
	b.WriteString(`<section class=hx-hero><div class=hx-search><h1>` + tr("Search the web <span>without being watched.</span>", "Im Web suchen, <span>ohne beobachtet zu werden.</span>") + `</h1>` +
		`<p class=hx-lead>` + tr("Its own crawler and index, forum posts, website screenshots and a free API. No ads, no profiles.", "Eigener Crawler und Index, Forenbeiträge, Website-Screenshots und eine freie API. Keine Werbung, keine Profile.") + `</p>` +
		searchForm("", tr("Search the web", "Im Web suchen"), true) +
		`<div class=hx-chips><a href="/search?q=docker&amp;tab=forums" style="background:#ffc878;color:#1a1204;font-weight:700">💬 ` + tr("Search forums", "Foren durchsuchen") + `</a><a href="/ask">` + tr("Ask real people", "Echte Menschen fragen") + `</a><a href="/looks">` + tr("Search by looks", "Nach Aussehen suchen") + `</a><a href="/tools">` + tr("Tools", "Werkzeuge") + `</a><a href="/surprise?pick=page">` + tr("Surprise me", "Überrasch mich") + `</a></div>` +
		`<p class=hx-hint>` + tr("Press", "Drücke") + ` <kbd>/</kbd> ` + tr("to search from anywhere", "zum Suchen von überall") + `</p></div>`)
	b.WriteString(`<aside class=hx-box><h2><i class=hx-dot></i>` + tr("Just posted in forums", "Gerade in den Foren") + `</h2><div class=hx-feed>` + feed.String() + `</div></aside></section>`)
	b.WriteString(fmt.Sprintf(`<section class=hx-nums><div><b id=nx-pages data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-sites data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-posts data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-pm data-n="%s">%s</b><span>%s</span></div></section>`,
		pages, commas(pages), humanN(pages), tr("pages", "Seiten"), sites, commas(sites), humanN(sites), tr("websites", "Websites"), posts, commas(posts), humanN(posts), tr("forum posts", "Forenbeiträge"), html.EscapeString(perMin), html.EscapeString(perMin), tr("pages a minute", "Seiten pro Minute")))
	fs := foSummary()
	if fs == nil {
		fs = map[string]int{}
	}
	var fex strings.Builder
	for _, q := range []string{"docker permission denied", "best way to learn rust", "linux wifi not working", "git merge conflict", "python vs go", "home server setup"} {
		fex.WriteString(fmt.Sprintf(`<a href="/search?q=%s&amp;tab=forums">%s</a>`, url.QueryEscape(q), html.EscapeString(q)))
	}
	b.WriteString(`<section class=hx-forums><div class=hx-fl><span class=hx-tag>` + tr("NEW · FORUMS", "NEU · FOREN") + `</span>` +
		`<h2>` + tr("Real answers from <em>real people.</em>", "Echte Antworten von <em>echten Menschen.</em>") + `</h2>` +
		`<p>` + tr("Flowsearch reads discussions on open forums, so you find the thread where somebody already solved your exact problem. Not ads, not SEO articles, just people helping each other.", "Flowsearch liest Diskussionen offener Foren, damit du den Thread findest, in dem jemand dein Problem schon gelöst hat. Keine Werbung, keine SEO-Artikel, nur Menschen, die sich helfen.") + `</p>` +
		`<form class=hx-fsearch action=/search method=get role=search><input type=hidden name=tab value=forums><input name=q placeholder="` + tr("Search forum posts", "Forenbeiträge durchsuchen") + `" aria-label="Search forum posts" autocomplete=off><button>` + tr("Search forums", "Foren durchsuchen") + `</button></form>` +
		`<div class=hx-fex>` + fex.String() + `</div></div>` +
		fmt.Sprintf(`<div class=hx-fr><div><b>%s</b><span>%s</span></div><div><b>%s</b><span>%s</span></div><div><b>%s</b><span>%s</span></div><div><b>%s</b><span>%s</span></div><a class=hx-go href=/ask>`+tr("Ask real people", "Echte Menschen fragen")+` →</a></div></section>`,
			humanN(fs["total"]), tr("forum posts", "Beiträge"), humanN(fs["communities"]), tr("communities", "Communities"), humanN(fs["instances"]), tr("servers", "Server"), humanN(fs["languages"]), tr("languages", "Sprachen")))
	// fresh forum posts: title, community, comments, the start of the text and the best answer
	var fp strings.Builder
	shown := 0
	for _, p := range justSaved(8) {
		if shown >= 6 {
			break
		}
		t, _ := p["t"].(string)
		u, _ := p["u"].(string)
		c, _ := p["c"].(string)
		body, _ := p["b"].(string)
		m, _ := p["m"].(int)
		if t == "" || u == "" {
			continue
		}
		ans := ""
		if tc, ok := p["tc"].(map[string]any); ok {
			if at, _ := tc["t"].(string); at != "" {
				ans = `<div class=hx-ans><b>` + tr("Top answer", "Beste Antwort") + `</b>` + html.EscapeString(clip(at, 150)) + `</div>`
			}
		}
		fp.WriteString(fmt.Sprintf(`<a class=hx-post href="%s" rel="noopener noreferrer"><div class=hx-pm><span>%s</span><span>💬 %d</span></div><h3>%s</h3><p>%s</p>%s</a>`,
			html.EscapeString(u), html.EscapeString(c), m, html.EscapeString(t), html.EscapeString(clip(body, 170)), ans))
		shown++
	}
	if shown > 0 {
		b.WriteString(`<section class=hx-fposts><h2 class=hx-fh>` + tr("Fresh from the forums", "Frisch aus den Foren") + `<a href="/ask">` + tr("see all →", "alle ansehen →") + `</a></h2><div class=hx-pgrid>` + fp.String() + `</div></section>`)
	}
	b.WriteString(`<section class=hx-cols><div class=hx-box><h2>` + tr("Biggest websites", "Größte Websites") + `</h2><div class=hx-list>` + topList.String() + `</div></div>` +
		`<div class=hx-box><h2>` + tr("Try a search", "Probier eine Suche") + `</h2><div class=hx-list>` + newList.String() + `</div></div>` +
		`<div class=hx-box><h2>Screenshots</h2><div class=hx-thumbs>` + thumbs.String() + `</div></div></section>`)
	var sp strings.Builder
	for _, o := range [][3]string{
		{"page", "🎲", tr("A random page", "Eine zufällige Seite")}, {"youtube", "▶️", tr("YouTube video", "YouTube-Video")}, {"music", "🎵", tr("Random music", "Zufällige Musik")},
		{"amazon", "🛒", "Amazon (amazon.com)"}, {"products", "📦", tr("Amazon Germany products", "Amazon-Produkte (DE)")}, {"minecraft", "⛏️", tr("Minecraft PvP", "Minecraft PvP")},
		{"mace", "🔨", tr("Minecraft mace PvP", "Minecraft Streitkolben-PvP")}, {"connector", "🔌", tr("Claude MCP connector", "Claude-MCP-Connector")},
	} {
		sp.WriteString(fmt.Sprintf(`<option value="%s">%s %s</option>`, o[0], o[1], html.EscapeString(o[2])))
	}
	sp.WriteString(`<option value=site>🌐 ` + tr("A site I type…", "Eine Website, die ich eintippe …") + `</option>`)
	b.WriteString(`<section class=hx-sur><div class=hx-sl><h2>🎲 ` + tr("Surprise me", "Überrasch mich") + `</h2><p>` + tr("Pick what you want to be surprised with.", "Wähle, womit du überrascht werden willst.") + `</p>` +
		`</div><form class=hx-sf action=/surprise method=get><select name=pick id=hxpick aria-label="` + tr("What to be surprised with", "Womit überrascht werden") + `">` + sp.String() + `</select>` +
		`<input name=site id=hxsite placeholder="` + tr("A site, like wikipedia.org", "Eine Website, z. B. wikipedia.org") + `" aria-label="Site" autocomplete=off hidden><button>` + tr("Surprise me", "Überrasch mich") + `</button></form>` +
		`<script>(function(){var s=document.getElementById('hxpick'),i=document.getElementById('hxsite');if(!s||!i)return;function f(){i.hidden=s.value!=='site';i.disabled=s.value!=='site';if(!i.hidden)i.focus()}s.addEventListener('change',f);try{var k=localStorage.getItem('surprise_pick');if(k&&s.querySelector('option[value="'+k+'"]'))s.value=k}catch(e){}f();s.form.addEventListener('submit',function(){try{localStorage.setItem('surprise_pick',s.value)}catch(e){}})})()</script></section>`)
	b.WriteString(`<section class=hx-grid>`)
	b.WriteString(card("/ask", "💬", tr("Ask real people", "Echte Menschen fragen"), tr("Answers from forum discussions.", "Antworten aus Forendiskussionen.")))
	b.WriteString(card("/looks", "🎨", tr("Search by looks", "Nach Aussehen suchen"), tr("Describe a site or drop a picture.", "Beschreibe eine Seite oder lege ein Bild ab.")))
	b.WriteString(card("/compare", "⚖️", tr("Compare", "Vergleichen"), tr("Two websites side by side.", "Zwei Websites nebeneinander.")))
	b.WriteString(card("/developers", "🔌", "API", tr("JSON API, daily dump, MCP server.", "JSON-API, täglicher Dump, MCP-Server.")))
	b.WriteString(card("/quiz", "❓", tr("Guess the website", "Rate die Website"), tr("A screenshot, four choices.", "Ein Screenshot, vier Antworten.")))
	b.WriteString(card("/live", "⚡", "Live", tr("What is being read right now.", "Was gerade gelesen wird.")))
	b.WriteString(`</section></main>` + homeLiveJS)
	return b.String()
}
