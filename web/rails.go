package main

// The three columns of the search page: a left rail (kinds of results, the websites in this result list), the results in the middle,
// and a right rail (related searches, search tips, a few numbers). They fill the page, so there is no empty space beside the results.

import (
	"fmt"
	"html"
	"net/url"
	"strings"
)

// leftRail: the kinds of results as a vertical list, then the websites that appear in this result list.
func leftRail(q string, narrow []string, link func(string, int) string) string {
	var b strings.Builder
	b.WriteString(`<aside class=sx-rail aria-label="Filters"><h4>Search in</h4><nav class=sx-kinds>`)
	one := func(icon, label, tab string) {
		href := "/search?q=" + url.QueryEscape(q)
		cls := ""
		if tab != "" {
			href += "&tab=" + tab
		} else {
			cls = ` class=on`
		}
		b.WriteString(`<a` + cls + ` href="` + href + `"><span>` + icon + `</span>` + label + `</a>`)
	}
	one("🌐", "Web", "")
	one("▶", "Videos", "videos")
	one("🛒", "Shopping", "shopping")
	one("💬", "Forums", "forums")
	one("📚", "Stack Overflow", "stack")
	one("🎮", "Roblox", "roblox")
	one("📦", "Packages", "packages")
	one("📷", "Public cameras", "webcams")
	b.WriteString(`</nav>`)
	if len(narrow) > 1 {
		b.WriteString(`<h4>Websites in these results</h4><nav class=sx-hosts>`)
		for i, h := range narrow {
			if i >= 8 {
				break
			}
			b.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, link(q+" site:"+h, 1), html.EscapeString(h)))
		}
		b.WriteString(`</nav>`)
	}
	b.WriteString(`<h4>More</h4><nav class=sx-kinds><a href=/screenshots><span>🖼️</span>Screenshots</a><a href=/tools><span>🧮</span>Tools</a><a href="/surprise?pick=page"><span>🎲</span>Surprise me</a></nav></aside>`)
	return b.String()
}

// rightRail: related searches, search tips and a few numbers. The Wikipedia card (script) is added at the top of this column.
func rightRail(q string, related []string, link func(string, int) string) string {
	var b strings.Builder
	b.WriteString(`<div class=sx-box><h4>Related searches</h4>`)
	if len(related) == 0 {
		related = []string{q + " tutorial", q + " guide", q + " examples", q + " vs"}
	}
	b.WriteString(`<nav class=sx-rel>`)
	for i, rq := range related {
		if i >= 8 {
			break
		}
		b.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, link(rq, 1), html.EscapeString(rq)))
	}
	b.WriteString(`</nav></div>`)
	b.WriteString(`<div class=sx-box><h4>Search smarter</h4><ul class=sx-tips>` +
		`<li><code>site:man7.org mmap</code><span>only one website</span></li>` +
		`<li><code>"exact phrase"</code><span>words in this order</span></li>` +
		`<li><code>rust -game</code><span>leave a word out</span></li>` +
		`<li><code>12 km in miles</code><span>instant answers</span></li></ul></div>`)
	st := statsJSON()
	if p, ok := st["pages"].(int); ok {
		b.WriteString(fmt.Sprintf(`<div class=sx-box><h4>Flowsearch</h4><p class=sx-big>%s</p><p class=sx-small>pages in the index. No ads, no tracking, no profile of you.</p><a class=chip href=/about>About</a> <a class=chip href=/developers>API</a></div>`, humanN(p)))
	}
	return b.String()
}

const railCSS = `
html body .sx-wrap .layout.sx-3{grid-template-columns:210px minmax(0,1fr) 330px;gap:28px;justify-content:stretch;max-width:none}
html body .sx-wrap{max-width:1360px}
html body .sx-rail{position:sticky;top:84px;align-self:start}
html body .sx-rail h4,html body .sx-box h4{margin:20px 0 8px;font-size:12px;letter-spacing:.09em;text-transform:uppercase;color:#7f88b0;font-weight:600}
html body .sx-rail h4:first-child{margin-top:4px}
html body .sx-kinds,html body .sx-hosts,html body .sx-rel{display:flex;flex-direction:column;gap:2px}
html body .sx-kinds a,html body .sx-hosts a,html body .sx-rel a{display:flex;align-items:center;gap:10px;padding:9px 12px;border-radius:12px;color:#b4bce0;font-size:14.5px;text-decoration:none;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
html body .sx-kinds a span{width:20px;text-align:center}
html body .sx-kinds a:hover,html body .sx-hosts a:hover,html body .sx-rel a:hover{background:rgba(60,70,140,.35);color:#fff}
html body .sx-kinds a.on{background:rgba(223,229,255,.14);color:#fff;font-weight:600}
html body .sx-box{margin:0 0 14px;padding:18px 20px;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78))}
html body .sx-box h4{margin-top:0}
html body .sx-rel a{white-space:normal}
html body .sx-tips{list-style:none;margin:0;padding:0;display:flex;flex-direction:column;gap:11px}
html body .sx-tips code{display:inline-block;padding:3px 9px;border-radius:8px;background:rgba(8,10,26,.8);color:#cfd8ff;font-size:13px}
html body .sx-tips span{display:block;margin-top:3px;color:#8d94ad;font-size:13px}
html body .sx-big{margin:0;font-size:40px;font-weight:800;letter-spacing:-.04em;color:#fff;line-height:1.1}
html body .sx-small{margin:4px 0 12px;color:#8d94ad;font-size:13.5px}
html body .sx-3 .sx-tabs{display:none}
html body .sx-3 .sx-related{display:none}
@media (max-width:1100px){html body .sx-wrap .layout.sx-3{grid-template-columns:minmax(0,1fr) 300px}html body .sx-rail{display:none}html body .sx-3 .sx-tabs{display:flex}}
@media (max-width:900px){html body .sx-wrap .layout.sx-3{display:flex;flex-direction:column}html body .sx-3 .side{order:2}}
`
