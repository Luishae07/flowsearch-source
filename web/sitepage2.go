package main

// /site/<host>: a big picture with the site's own words, numbers, a search inside the site, a new screenshot with a
// progress bar, the privacy rating, its pages as cards, and websites that look alike. (The older sitePage in
// features.go is not used any more.)

import (
	"cmp"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

const siteCSS = `<style>
.s2-hero{display:grid;grid-template-columns:minmax(0,1.5fr) minmax(0,1fr);gap:24px;align-items:center;margin:0 0 18px}
.s2-shot img{display:block;width:100%;aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:18px;border:1px solid var(--line);background:var(--card)}
.s2-name{display:flex;align-items:center;gap:12px}.s2-name img{width:34px;height:34px;border-radius:9px}.s2-name h1{margin:0;overflow-wrap:anywhere}
.s2-own{color:var(--dim);line-height:1.6;overflow-wrap:anywhere}
.s2-btns{display:flex;gap:8px;flex-wrap:wrap}.s2-btns a,.s2-btns button{border:1px solid var(--line);background:var(--card);color:inherit;border-radius:99px;padding:10px 17px;font:inherit;font-size:14.5px;text-decoration:none;cursor:pointer}.s2-btns a:first-child{background:var(--acc);color:var(--acc-ink);border-color:var(--acc);font-weight:700}
.s2-facts{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:10px;margin:0 0 18px}.s2-facts div{border:1px solid var(--line);border-radius:14px;background:var(--card);padding:12px 16px}.s2-facts b{display:block;font-size:24px;font-variant-numeric:tabular-nums}.s2-facts small{color:var(--dim)}
.s2-find{display:flex;gap:8px;flex-wrap:wrap;margin:0 0 24px}.s2-find input{flex:1;min-width:200px;height:46px;border-radius:99px;border:1px solid var(--line);background:var(--card);color:inherit;font:inherit;font-size:16px;padding:0 20px}.s2-find button{height:46px;padding:0 22px;border:0;border-radius:99px;background:var(--acc);color:var(--acc-ink);font:inherit;font-weight:700;cursor:pointer}
.s2-cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(250px,1fr));gap:12px;margin:0 0 24px}.s2-cards a{display:block;border:1px solid var(--line);border-radius:14px;overflow:hidden;background:var(--card);color:inherit;text-decoration:none}.s2-cards a:hover{border-color:var(--acc)}.s2-cards img{display:block;width:100%;aspect-ratio:16/9;object-fit:cover;object-position:top}.s2-cards div{padding:11px 14px}.s2-cards b{display:block;overflow-wrap:anywhere;line-height:1.35}.s2-cards span{display:block;color:var(--dim);font-size:13.5px;margin-top:5px;overflow-wrap:anywhere}.s2-cards small{display:block;color:var(--dim);font-size:12px;margin-top:6px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
@media(max-width:800px){.s2-hero{grid-template-columns:1fr;gap:12px}.s2-facts{grid-template-columns:1fr 1fr}.s2-cards{grid-template-columns:1fr}.s2-find button{width:100%}}
/* the calmer look: the picture in a window, one strip of numbers, soft cards */
.s2-hero{gap:30px;margin:8px 0 22px}
.s2-win{border:1px solid var(--line);border-radius:18px;overflow:hidden;background:var(--card);box-shadow:0 26px 60px -34px #000}
.s2-url{display:flex;align-items:center;gap:10px;padding:9px 12px;border-bottom:1px solid var(--line);color:var(--dim);font-size:13px}
.s2-url span{flex:1;min-width:0;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;background:color-mix(in srgb,var(--line) 45%,transparent);border-radius:99px;padding:4px 14px}
.s2-win .s2-shot img{border:0;border-radius:0}.s2-win .s2-shot .ft-box{aspect-ratio:16/10;display:flex;align-items:center;justify-content:center;margin:0;border:0}
.s2-name img{width:44px;height:44px;border-radius:12px}.s2-name h1{font-size:clamp(28px,4vw,44px);letter-spacing:-.035em;line-height:1.05}
.s2-own{font-size:15.5px}
.s2-btns a,.s2-btns button{transition:transform .15s,border-color .15s}.s2-btns a:hover,.s2-btns button:hover{transform:translateY(-1px);border-color:var(--acc)}
.s2-facts{gap:0;border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;grid-template-columns:repeat(3,1fr)}
.s2-facts div{border:0;border-radius:0;background:none;padding:16px 20px;text-align:center}.s2-facts div+div{border-left:1px solid var(--line)}.s2-facts b{font-size:28px;letter-spacing:-.02em}
.s2-find input,.s2-find button{height:50px}
.s2-cards{gap:16px}.s2-cards a{border-radius:18px;transition:transform .18s,box-shadow .18s,border-color .18s}.s2-cards a:hover{transform:translateY(-3px);box-shadow:0 18px 36px -24px #000}
.s2-cards + h2,.s2-find + h2{margin-top:30px}
/* second pass: more room for the picture, a glow, the score in its colour, jump buttons */
.wrap:has(.s2-hero){max-width:1180px}
.s2-hero{position:relative;grid-template-columns:minmax(0,1.7fr) minmax(0,1fr)}
.s2-hero::before{content:"";position:absolute;inset:-40px -20px;z-index:-1;pointer-events:none;background:radial-gradient(520px 260px at 20% 30%,color-mix(in srgb,var(--acc) 20%,transparent),transparent 70%)}
.s2-facts .good b{color:#1fa463}.s2-facts .mid b{color:#c98a00}.s2-facts .bad b{color:#d9434e}
.s2-facts .good{box-shadow:inset 0 -4px 0 #1fa463}.s2-facts .mid{box-shadow:inset 0 -4px 0 #c98a00}.s2-facts .bad{box-shadow:inset 0 -4px 0 #d9434e}
.s2-jump{display:flex;gap:8px;flex-wrap:wrap;margin:0 0 18px}.s2-jump a{border:1px solid var(--line);border-radius:99px;padding:7px 16px;font-size:14px;color:inherit;text-decoration:none;background:var(--card)}.s2-jump a:hover{border-color:var(--acc)}
html{scroll-behavior:smooth}[id^=s2-],#privacy{scroll-margin-top:20px}
/* third pass: big. The name and buttons on top, the picture across the whole page */
.wrap:has(.s2-hero){max-width:1500px}
.s2-hero{display:flex;flex-direction:column-reverse;gap:26px;text-align:center}
.s2-hero>div:last-child{display:flex;flex-direction:column;align-items:center}
.s2-hero>.s2-win{width:100%}
.s2-win .s2-shot img{aspect-ratio:16/9}
.s2-name{justify-content:center;gap:18px}.s2-name img{width:72px;height:72px;border-radius:18px}.s2-name h1{font-size:clamp(40px,8vw,96px);letter-spacing:-.05em}
.s2-own{font-size:clamp(17px,1.6vw,22px);max-width:820px}
.s2-btns{justify-content:center}.s2-btns a,.s2-btns button{font-size:17px;padding:15px 28px}
.s2-url{font-size:15px;padding:12px 16px}
.s2-facts div{padding:26px 20px}.s2-facts b{font-size:clamp(30px,4.5vw,56px)}.s2-facts small{font-size:15px}
.s2-jump{justify-content:center}.s2-jump a{font-size:16px;padding:11px 24px}
.s2-find input,.s2-find button{height:62px;font-size:18px}
.s2-cards{grid-template-columns:repeat(auto-fill,minmax(360px,1fr));gap:20px}.s2-cards b{font-size:18px}
h2[id^=s2-]{font-size:clamp(26px,3vw,38px);letter-spacing:-.03em}
@media(max-width:800px){.s2-cards{grid-template-columns:1fr}.s2-name img{width:48px;height:48px}.s2-btns a,.s2-btns button{font-size:15px;padding:11px 17px}.s2-facts b{font-size:24px}.s2-facts div{padding:12px 6px}.s2-btns a,.s2-btns button{padding:9px 14px}}
</style>`

const siteJS = shotJS + `<script>(function(){const bt=document.getElementById('rt'),h=bt.dataset.h,old=bt.textContent;let t0=0;
const secs=()=>Math.round((Date.now()-t0)/1000);
const end=m=>{bt.style.background='';bt.textContent=m;bt.disabled=false;setTimeout(()=>{bt.textContent=old},10000)};
const bar=(m,p)=>{bt.textContent=m;bt.style.background='linear-gradient(90deg,var(--acc) '+p+'%,var(--card) '+p+'%)'};
const done=()=>{const box=document.querySelector('.s2-shot');box.textContent='';const i=new Image();i.src='/shot/'+encodeURIComponent(h)+'.jxl?t='+Date.now();i.onerror=()=>{i.onerror=null;i.src='/shot/'+encodeURIComponent(h)+'.webp?t='+Date.now()};box.append(i);end('✅ Done in '+secs()+' s')};
const poll=()=>fetch('/api/retake?site='+encodeURIComponent(h)+'&t='+Date.now()).then(r=>r.json()).then(d=>{if(d.state==='done')done();else if(d.state==='failed')end('🚫 '+d.message.slice(0,90));else if(secs()<300){bar('📸 Taking the picture… '+secs()+' s',Math.min(95,8+secs()*4));setTimeout(poll,1000)}else end('No news. Reload later.')}).catch(()=>end('Lost contact. Reload later.'));
bt.onclick=()=>{bt.disabled=true;t0=Date.now();bar('⏳ In line…',5);fetch('/api/retake?site='+encodeURIComponent(h),{method:'POST'}).then(r=>r.json()).then(d=>{if(d.state==='done')done();else if(d.state==='running')poll();else end('🚫 '+d.message.slice(0,90))}).catch(()=>end('Could not ask.'))};
const f=document.querySelector('.s2-find');f.onsubmit=()=>{const q=f.querySelector('input');q.value='site:'+h+' '+q.value.replace('site:'+h,'').trim()}})();</script>`

// sitesAlike: websites whose front-page picture looks most like this one's, from the numbers kept for "search by looks".
func sitesAlike(host string) []string {
	names := sitesRanked(host)
	return names[:min(len(names), 6)]
}

// sitesRanked: every website with such numbers, the most alike first.
func sitesRanked(host string) []string {
	all := shotVectors()
	var mine []float32
	for _, s := range all {
		if strings.TrimPrefix(hostOf(s.U), "www.") == host {
			mine = s.V
			break
		}
	}
	if mine == nil {
		return nil
	}
	best := map[string]float32{}
	for _, s := range all {
		other := strings.TrimPrefix(hostOf(s.U), "www.")
		if other == host || len(s.V) != len(mine) || !hostArgRe.MatchString(other) || adultHost(other) || adultText(s.Cap) || optHostIs(other) {
			continue
		}
		var dot, size float32
		for i, x := range s.V {
			dot += x * mine[i]
			size += x * x
		}
		if size > 0 {
			if score := dot * dot / size; dot > 0 && score > best[other] {
				best[other] = score
			}
		}
	}
	names := make([]string, 0, len(best))
	for n := range best {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return best[names[i]] > best[names[j]] })
	return names
}

func sitePage2(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/site/"), "www."))
	if !hostArgRe.MatchString(host) {
		http.Redirect(w, r, "/more", http.StatusFound)
		return
	}
	pages := ix.HostPagesAny(host)
	if pages == 0 {
		_, pages = ix.HostsWithSuffix(host)
	}
	shotAt := ""
	for _, e := range siteShots() {
		if e.Host == host {
			shotAt = shotAgo(e.At)
			break
		}
	}
	// a website we have nothing about has no page: 404, so that made-up names do not look real to robots and search engines
	trLoad()
	if adultHost(host) || pages == 0 && shotAt == "" && trGet(trackSite(host)) == nil {
		notFound(w, r)
		return
	}
	ids, _ := ix.HostDocPage(host, 0, 24)
	var listed []record
	own, front := "", ""
	for _, id := range ids {
		d, ok := ix.Doc(id)
		if !ok {
			continue
		}
		rec := load(d)
		if rec.URL == "" || adultPage(d.Host, rec.Title, rec.Description) || isPageRemoved(rec.URL, rec.Title) {
			continue
		}
		listed = append(listed, rec)
		desc := strings.Join(strings.Fields(rec.Description), " ")
		if u, err := url.Parse(rec.URL); err == nil && strings.Trim(u.Path, "/") == "" && u.RawQuery == "" && len(desc) > 30 {
			front = desc
		} else if own == "" && len(desc) > 60 {
			own = desc
		}
	}
	h, p := html.EscapeString(host), url.PathEscape(host)
	var b strings.Builder
	b.WriteString(siteCSS + `<div class=s2-hero><div class=s2-win><div class=s2-url><span>` + h + `</span></div><div class=s2-shot>`)
	if shotAt != "" { // JPEG XL for browsers that can show it, WebP for the rest and for Google
		fmt.Fprintf(&b, `<picture><source type="image/jxl" srcset="/shot/%s.jxl"><img src="/shot/%s.webp" alt="Screenshot of the front page of %s"></picture>`, p, p, h)
	} else {
		b.WriteString(`<div class=ft-box>There is no screenshot of this website yet.</div>`)
	}
	fmt.Fprintf(&b, `</div></div><div><div class=s2-name><img src="/flowcdn/fav/%s.jxl" alt="" onerror="this.remove()"><h1>%s</h1></div>`, p, h)
	if about := cmp.Or(front, own); about != "" {
		fmt.Fprintf(&b, `<p class=s2-own>%s</p>`, html.EscapeString(clip(about, 300)))
	}
	fmt.Fprintf(&b, `<div class=s2-btns><a href="https://%s" target=_blank rel="noopener noreferrer">↗ Open it</a><button type=button id=rt data-h="%s">⟳ New screenshot</button><a href="https://web.archive.org/web/*/%s" target=_blank rel="noopener noreferrer">🕰 Old versions</a><a href="/compare?a=%s">⇆ Compare</a>%s</div></div></div>`, h, h, h, url.QueryEscape(host), sniffButton(h))
	rating, tone := "–", ""
	trLoad()
	if site := trackSite(host); site != "" {
		if rated := trGet(site); rated != nil {
			rating = fmt.Sprintf("%v/10", trOut10(rated.Score))
			switch n := trOut10(rated.Score); { // the same borders as the pigs on the Wall
			case n >= 9:
				tone = "good"
			case n >= 6:
				tone = "mid"
			default:
				tone = "bad"
			}
			if rated.EU != nil { // both views side by side, neither replaces the other
				rating = fmt.Sprintf("🇺🇸 %d · 🇪🇺 %d", trOut10(rated.Score), trOut10(rated.EU.Score))
			}
		}
	}
	fmt.Fprintf(&b, `<div class=s2-facts><div><b>%s</b><small>pages in the index</small></div><div class="%s"><b>%s</b><small><a href="#privacy">privacy score</a></small></div><div><b>%s</b><small>screenshot taken</small></div></div>`, commas(pages), tone, rating, cmp.Or(shotAt, "not yet"))
	alike := sitesAlike(host)
	b.WriteString(`<nav class=s2-jump aria-label="Sections of this page">`)
	if len(listed) > 0 {
		b.WriteString(`<a href="#s2-pages">📄 Pages</a>`)
	}
	b.WriteString(`<a href="#privacy">🐽 Privacy</a>`)
	if len(alike) > 0 {
		b.WriteString(`<a href="#s2-alike">👀 Look-alikes</a>`)
	}
	b.WriteString(`</nav>`)
	fmt.Fprintf(&b, `<form class=s2-find method=get action=/search><input name=q required placeholder="Search inside %s" aria-label="Search inside this website"><button>Search</button></form>`, h)
	if len(listed) > 0 {
		fmt.Fprintf(&b, `<h2 id=s2-pages>Pages on %s</h2><div class=s2-cards>`, h)
		for i, rec := range listed {
			if i >= 12 {
				break
			}
			title := cmp.Or(strings.TrimSpace(rec.Title), rec.URL)
			pic := ""
			if key := pageShotKey(rec.URL); pageShotFile(key) != "" {
				pic = `<img src="/pshot/` + key + `.jxl" alt="" loading=lazy onerror="this.remove()">`
			}
			about := ""
			if desc := strings.Join(strings.Fields(rec.Description), " "); desc != "" {
				about = `<span>` + html.EscapeString(clip(desc, 140)) + `</span>`
			}
			fmt.Fprintf(&b, `<a href="%s" rel="noopener noreferrer">%s<div><b>%s</b>%s<small>%s</small></div></a>`, html.EscapeString(rec.URL), pic, html.EscapeString(clip(title, 90)), about, html.EscapeString(clip(rec.URL, 100)))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(trackBlock(host))
	if len(alike) > 0 {
		b.WriteString(`<h2 id=s2-alike>Websites that look alike</h2><div class=s2-cards>`)
		for _, other := range alike {
			fmt.Fprintf(&b, `<a href="/site/%s"><img src="/shot/%s.jxl" alt="" loading=lazy onerror="this.remove()"><div><b>%s</b></div></a>`, url.PathEscape(other), url.PathEscape(other), html.EscapeString(other))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(siteJS + sniffJS) // sniffJS: resniff.go
	// what search engines and link previews show: its own title, description, address and picture
	desc := fmt.Sprintf("%s: %s pages known, with a privacy score and links.", host, commas(pages))
	if about := cmp.Or(front, own); about != "" {
		desc = clip(host+": "+about, 155)
	}
	out := featPage(host+": screenshot, privacy score and pages", b.String())
	out = strings.ReplaceAll(out, html.EscapeString(defaultDescription), html.EscapeString(desc))
	head := `<link rel=canonical href="https://flowsearch.org/site/` + p + `">`
	if len(listed) == 0 {
		head += `<meta name=robots content=noindex>`
	}
	if shotAt != "" {
		out = strings.ReplaceAll(out, "https://flowsearch.org/og.png", "https://flowsearch.org/shot/"+p+".webp")
		out = strings.Replace(out, "<meta property=og:image:width content=1200><meta property=og:image:height content=630>", "", 1)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, strings.Replace(out, "</head>", head+"</head>", 1))
}
