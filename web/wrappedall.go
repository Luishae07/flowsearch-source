package main

// /wrapped: the year of Flowsearch itself, as story slides (the same look as the website owners' Wrapped, wrapped.go).
// Only totals the server already has; nothing about any visitor.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// pictures: random screenshots from the collection, a front page or a single page
func wallShots(n int) (out []string) {
	for _, i := range scrollSites(n) {
		src := "/shot/" + url.PathEscape(i.Title)
		if i.Key != "" {
			src = "/pshot/" + url.PathEscape(i.Key)
		}
		out = append(out, `<picture><source type="image/jxl" srcset="`+src+`.jxl"><img src="`+src+`.webp" alt="" loading=lazy></picture>`)
	}
	return out
}

// a wall of screenshots: three columns that drift past each other (each column twice over, so the loop has no seam)
func wall(shots []string, class string) string {
	var b strings.Builder
	b.WriteString(`<div class="wall ` + class + `" aria-hidden=true>`)
	for c := 0; c < 3; c++ {
		var col strings.Builder
		for i := c; i < len(shots); i += 3 {
			col.WriteString(shots[i])
		}
		b.WriteString(`<div>` + col.String() + col.String() + `</div>`)
	}
	return b.String() + `</div>`
}

const wallCSS = `<style>
.wall{position:absolute!important;inset:-12% -22%;display:flex;gap:10px;transform:rotate(-9deg);margin:0!important;max-width:none!important;pointer-events:none;overflow:hidden;z-index:0!important}
.s>.wall{animation:none!important}.wall>div{flex:1;display:flex;flex-direction:column;gap:10px;height:max-content}
.s .wall img{width:100%;aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:8px;box-shadow:0 8px 24px -10px #000;display:block;background:#0003}
.wall.back{opacity:.3}
.s.on .wall>div{animation:drift 26s linear infinite}.s.on .wall>div:nth-child(2){animation-direction:reverse}@keyframes drift{to{transform:translateY(-50%)}}
.s>.sign{background:var(--ink);color:var(--bg);padding:18px 22px;border-radius:14px;box-shadow:0 20px 50px -10px #000a}.s>.sign p,.s>.sign b{color:var(--bg);margin:0}
.s li .th{width:74px;flex:none}.s li .th img{width:74px;aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:6px;box-shadow:none;display:block}
#st.calm .wall>div{animation:none!important}
.s li.bar{position:relative;padding-bottom:18px}.s li.bar::after{content:"";position:absolute;left:0;bottom:3px;height:9px;width:var(--w);border-radius:9px;background:var(--ink)}
.s.on li.bar::after{animation:bar 1.4s .8s cubic-bezier(.2,.9,.2,1) both}@keyframes bar{from{width:0}}
.waffle{display:grid;grid-template-columns:repeat(10,1fr);gap:6px;width:min(100%,300px)}.waffle span{aspect-ratio:1;border-radius:50%;background:var(--ink);opacity:.2}.waffle span.y{opacity:1}
.s.on .waffle span.y{animation:dot .5s both;animation-delay:calc(var(--i)*22ms + .5s)}@keyframes dot{from{opacity:.2;transform:scale(.3)}}
.s>.chap{font-size:15px;letter-spacing:.35em;text-transform:uppercase;border:3px solid var(--ink);border-radius:40px;padding:8px 18px}
#st.calm li.bar::after,#st.calm .waffle span{animation:none!important}
</style>`

// chart: a list whose entries have a bar as long as their share of the biggest
func chart(names []string, values []int) string {
	most := 1
	for _, v := range values {
		most = max(most, v)
	}
	var b strings.Builder
	b.WriteString(`<ol>`)
	for i, name := range names {
		fmt.Fprintf(&b, `<li class=bar style="--w:%d%%">%s</li>`, max(3, values[i]*100/most), name)
	}
	return b.String() + `</ol>`
}

// waffle: a hundred dots, as many lit as the part is of the whole
func waffle(part, whole int) string {
	n := (part*100 + whole/2) / max(1, whole)
	var b strings.Builder
	b.WriteString(`<div class=waffle role=img aria-label="` + fmt.Sprint(n) + ` of 100">`)
	for i := 0; i < 100; i++ {
		class := ""
		if i < n {
			class = fmt.Sprintf(` class=y style="--i:%d"`, i)
		}
		b.WriteString(`<span` + class + `></span>`)
	}
	return b.String() + `</div>`
}

func wrappedAll(w http.ResponseWriter, r *http.Request) {
	st := statsJSON()
	pages, sites := st["pages"].(int), st["sites"].(int)
	var b strings.Builder
	b.WriteString(strings.Replace(wrappedHead, "<title>Your Flowsearch Wrapped</title>", "<title>Flowsearch Wrapped 2026</title>", 1))
	b.WriteString(wallCSS + `<div id=st><canvas id=sky></canvas><div id=bars></div><a id=x href="/">✕</a>` +
		`<div id=w role=alertdialog aria-labelledby=wt><h1 id=wt>⚠️ Seizure warning</h1><p>This show has changing colours and animations. People with photosensitive epilepsy may prefer calm mode.</p>` +
		`<button type=button id=go>Start the show</button><button type=button id=calm>Calm mode (no animations)</button></div>`)
	slide := func(icon, inner string) {
		fmt.Fprintf(&b, `<section class=s style="--pop:#7c5cff"><span class=ic aria-hidden=true>%s</span>%s</section>`, icon, inner)
	}
	count := func(n int) string { return `<b class=long data-n="` + fmt.Sprint(n) + `">0</b>` }

	slide("🎁", wall(wallShots(15), "back")+`<p>One search engine. One year.</p><b>Wrapped</b><p>Tap to begin</p>`)
	chapter := func(n, title, line string) {
		slide("🎬", `<p class=chap>Chapter `+n+`</p><b class=long>`+title+`</b><p>`+line+`</p>`)
	}
	chapter("one", "The Library", "Where all the pages sleep.")
	slide("🤔", `<p data-stay>Guess first: how many pages does Flowsearch hold?</p><div class=quiz><button type=button>`+humanN(pages/8)+`</button><button type=button data-right>`+humanN(pages)+
		`</button><button type=button>`+humanN(pages*6)+`</button></div><p id=verdict>Take a guess</p>`)
	slide("📄", `<p>Flowsearch now holds</p>`+count(pages)+`<p>pages. It read every one so you do not have to.</p>`)
	// 300 pages to a book, 2 cm to a spine
	slide("📚", `<p>Printed as books of 300 pages, that is a shelf about</p><b class=long>`+commas(max(1, (pages/300*2+50000)/100000))+` km</b><p>long. Please do not print it.</p>`)
	if rate, err := strconv.ParseFloat(fmt.Sprint(st["pages_per_minute"]), 64); err == nil && rate >= 1 {
		slide("⚡", `<p>And right now the crawlers add about</p>`+count(int(rate))+`<p>pages every minute.</p>`)
	}
	if hosts, dePages, _ := ix.HostsWhere("de", 1); hosts > 0 {
		slide("🥨", `<p>Greetings from the German corner (.de .at .ch .li)</p>`+count(dePages)+`<p>pages on `+commas(hosts)+` websites.</p>`)
		slide("🇩🇪", `<p>Out of every 100 pages,</p>`+waffle(dePages, pages)+`<p>`+fmt.Sprint((dePages*100+pages/2)/max(1, pages))+` speak from the German corner.</p>`)
	}
	chapter("two", "The Neighbourhood", "Who lives in the index, and where.")
	slide("🌍", `<p>They come from</p>`+count(sites)+`<p>different websites.</p>`)
	var top, places []string
	var topN []int
	if list, ok := st["top_sites"].([]hostCount); ok {
		for _, h := range list {
			if len(top) < 5 && !adultHost(h.Host) {
				line := html.EscapeString(h.Host) + ` · ` + humanN(h.Pages)
				v := whereIs(h.Host)
				places = append(places, v.Code)
				if v.IP != "" {
					line += `<br><small>` + html.EscapeString(v.IP+" · "+cmp.Or(v.Country, "country unknown")) + `</small>`
				}
				name := strings.TrimPrefix(h.Host, "www.")
				pic := ""
				if shotFile(name) != "" {
					p := url.PathEscape(name)
					pic = `<span class=th><picture><source type="image/jxl" srcset="/shot/` + p + `.jxl"><img src="/shot/` + p + `.webp" alt="" loading=lazy></picture></span>`
				}
				top = append(top, pic+`<span>`+line+`</span>`)
				topN = append(topN, h.Pages)
			}
		}
	}
	if len(top) > 0 {
		slide("🏆", `<p>Top 5 websites by pages</p>`+chart(top, topN)+`<p style="font-size:13px">Country = where the address is registered. Big sites often use delivery networks.</p>`)
	}
	if svg := worldMap(places); svg != "" && len(top) > 0 {
		slide("🗺️", `<p>And this is where they live</p><div style="width:100%">`+svg+`</div><p style="font-size:13px">The numbers are the places in the Top 5. Country = where the address is registered. Made with Natural Earth.</p>`)
	}
	if fs := foSummary(); fs != nil && fs["total"] > 0 {
		slide("💬", `<p>People had things to say.</p>`+count(fs["total"])+`<p>forum posts, from `+commas(fs["communities"])+` communities.</p>`)
	}
	shots := len(shotList())
	slide("📸", wall(wallShots(18), "")+`<div class=sign><p>Say cheese. We took and kept</p>`+count(shots)+`<p>screenshots, in dark mode, of course.</p></div>`)

	var bots struct {
		Good []struct {
			W string `json:"w"`
			N int    `json:"n"`
		} `json:"good"`
		Days map[string]struct {
			B int `json:"b"`
		} `json:"days"`
	}
	if raw, err := os.ReadFile(fsData + "/botchart/data.json"); err == nil && json.Unmarshal(raw, &bots) == nil {
		blocked, since := 0, ""
		for day, v := range bots.Days {
			blocked += v.B
			if since == "" || day < since {
				since = day
			}
		}
		chapter("three", "The Robots", "Not every visitor has a pulse.")
		if blocked > 0 {
			slide("🧱", `<p>Some visitors were not people.</p>`+count(blocked)+`<p>bot searches refused since `+html.EscapeString(since)+`. 🌱</p>`)
		}
		if len(bots.Good) > 0 {
			var l []string
			var ln []int
			for i, g := range bots.Good {
				if i < 5 {
					l = append(l, `<span>`+html.EscapeString(g.W)+` · `+commas(g.N)+`</span>`)
					ln = append(ln, g.N)
				}
			}
			slide("🤖", `<p>Flowsearch's top good bots, last 24 hours</p>`+chart(l, ln))
		}
	}
	trLoad()
	graded, sum, clean := 0, 0, 0
	grdMu.RLock()
	for _, rated := range trRatings {
		n := trOut10(rated.Score)
		graded, sum = graded+1, sum+n
		if n == 10 {
			clean++
		}
	}
	grdMu.RUnlock()
	if graded > 0 {
		slide("🕵️", `<p>We checked websites for trackers.</p>`+count(graded)+`<p>graded. Average privacy score: `+fmt.Sprintf("%.1f", float64(sum)/float64(graded))+`/10.</p>`)
		slide("🧘", `<p>The monks of the internet:</p>`+count(clean)+`<p>websites with a perfect 10/10, no trackers seen.</p>`)
		slide("📊", `<p>Of every 100 websites we graded,</p>`+waffle(clean, graded)+`<p>`+fmt.Sprint((clean*100+graded/2)/graded)+` are completely clean.</p>`)
	}
	if len(bots.Good) > 0 {
		slide("👑", `<p>Today's bot champion is</p><b class=long>`+html.EscapeString(bots.Good[0].W)+`</b><p>`+commas(bots.Good[0].N)+` visits in 24 hours. Somebody likes Flowsearch.</p>`)
	}
	shortMu.Lock()
	shortLoad()
	links := len(shortMap)
	shortMu.Unlock()
	if links > 0 {
		slide("🔗", `<p>Short links living on flowsearch.org</p>`+count(links)+`<p>and counting.</p>`)
	}
	slide("💾", `<p>And, for no reason at all, a search engine got</p><b class=long>MS-DOS 4</b><p>on its front page. It runs Doom.</p><a href="/">Try it</a>`)
	news := readNews()
	new2026, latest := 0, []string{}
	for _, e := range news {
		if strings.HasPrefix(e.Date, "2026") {
			new2026++
			if len(latest) < 5 {
				latest = append(latest, `<li>`+html.EscapeString(e.Text)+`</li>`)
			}
		}
	}
	if new2026 > 0 {
		slide("🛠️", `<p>Things that were built or changed</p>`+count(new2026)+`<p>entries in the news this year.</p>`)
		slide("✨", `<p>Fresh off the keyboard</p><ol>`+strings.Join(latest, "")+`</ol>`)
	}
	slide("🦁", `<p>That was Flowsearch in 2026.</p><div class=card><div><small>Pages</small><strong>`+humanN(pages)+`</strong></div><div><small>Websites</small><strong>`+humanN(sites)+
		`</strong></div><div class=wide><small>Motto</small><strong>No ads. No profiles.</strong></div></div><button type=button id=share data-p="`+humanN(pages)+`" data-s="`+humanN(sites)+`">Share picture</button><a href="/">Search something</a>`)
	b.WriteString(`</div>` + wrappedScript + `<script>
const sb=document.getElementById('share');if(sb)sb.onclick=()=>{const c=document.createElement('canvas');c.width=1080;c.height=1920;const x=c.getContext('2d');x.fillStyle='#ff4632';x.fillRect(0,0,1080,1920);
x.fillStyle='#27034a';for(let r=720;r>80;r-=160){x.beginPath();x.arc(1080,0,r,0,7);x.arc(1080,0,r-80,0,7,true);x.fill()}
x.beginPath();x.moveTo(0,1920);for(let i=0;i<=12;i++)x.lineTo(i*90,i%2?1650:1720);x.lineTo(1080,1920);x.fill();x.fillStyle='#fff';x.textAlign='center';
const t=(s,y,px)=>{x.font='900 '+px+'px system-ui,sans-serif';x.fillText(s,540,y,960)};t('FLOWSEARCH',780,110);t('WRAPPED 2026',880,80);t(sb.dataset.p,1150,220);t('pages',1230,60);t(sb.dataset.s,1430,150);t('websites',1500,60);t('flowsearch.org/wrapped',1850,44);
const a=document.createElement('a');a.href=c.toDataURL('image/png');a.download='flowsearch-wrapped-2026.png';a.click()};
</script>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	fmt.Fprint(w, b.String())
}

func init() { http.HandleFunc("/wrapped", wrappedAll) }
