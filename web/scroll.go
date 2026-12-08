package main

// /scroll: an endless feed to swipe through, one thing per screen: a website (its screenshot) or a forum post. Pure
// chance, no ranking for anybody, nothing stored about the reader, no sound.

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type scrollItem struct {
	Kind  string `json:"k"` // "site" or "post"
	Title string `json:"t"`
	Text  string `json:"x,omitempty"`
	From  string `json:"f"`
	URL   string `json:"u"`
	Key   string `json:"s,omitempty"` // set for the screenshot of a single page
}

func scrollSites(n int) (out []scrollItem) {
	list := shotList()
	front := rand.Intn(2) == 0 // single pages are far more: a coin decides first which kind comes
	for tries := 0; len(out) < n && tries < 3000 && len(list) > 0; tries++ {
		e := list[rand.Intn(len(list))]
		if (e.Key == "") != front {
			continue
		}
		if e.Key != "" { // one page of a website
			host := hostOf(e.URL)
			if adultHost(host) || adultText(e.URL) || isPageRemoved(e.URL, "") || pageShotFile(e.Key) == "" {
				continue
			}
			out = append(out, scrollItem{Kind: "site", Title: clip(e.Host, 90), From: "Page on " + host, URL: e.URL, Key: e.Key})
			front = rand.Intn(2) == 0
			continue
		}
		if adultHost(e.Host) || shotFile(e.Host) == "" {
			continue
		}
		front = rand.Intn(2) == 0
		out = append(out, scrollItem{Kind: "site", Title: e.Host, Text: scrollAbout(e.Host), From: "Website", URL: "https://" + e.Host})
	}
	return out
}

// scrollAbout: the website's own words about itself, from its front page in the index if it is among the first pages.
func scrollAbout(host string) string {
	ids, _ := ix.HostDocPage(host, 0, 6)
	best := ""
	for _, id := range ids {
		d, ok := ix.Doc(id)
		if !ok {
			continue
		}
		rec := load(d)
		desc := strings.Join(strings.Fields(rec.Description), " ")
		if len(desc) < 30 || adultPage(d.Host, rec.Title, rec.Description) || isPageRemoved(rec.URL, rec.Title) {
			continue
		}
		if u, err := url.Parse(rec.URL); err == nil && strings.Trim(u.Path, "/") == "" {
			return clip(desc, 220)
		}
		if best == "" {
			best = clip(desc, 220)
		}
	}
	return best
}

func scrollPosts(n int) (out []scrollItem) {
	x := forumIdx
	if x == nil { // still starting up: websites only for a moment
		return nil
	}
	f, err := os.Open(lemmyPostsFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	x.mu.RLock()
	defer x.mu.RUnlock()
	for tries := 0; len(out) < n && tries < n*400 && len(x.offs) > 0; tries++ {
		id := rand.Intn(len(x.offs))
		if !x.alive[id] || x.score[id]+2*x.comments[id] < 12 { // something people reacted to
			continue
		}
		buf := make([]byte, x.lens[id])
		if _, err := f.ReadAt(buf, x.offs[id]); err != nil {
			continue
		}
		var p lemmyPost
		if json.Unmarshal(buf, &p) != nil || strings.TrimSpace(p.T) == "" {
			continue
		}
		u, err := url.Parse(p.U)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || adultPage(u.Hostname(), p.T, p.Body) || isPageRemoved(p.U, p.T) {
			continue
		}
		out = append(out, scrollItem{Kind: "post", Title: p.T, Text: clip(strings.Join(strings.Fields(p.Body), " "), 420), From: p.Community + " · " + p.Instance, URL: p.U})
	}
	return out
}

func scrollFeed(w http.ResponseWriter, r *http.Request) {
	var items []scrollItem
	switch r.URL.Query().Get("only") {
	case "site":
		items = scrollSites(10)
	case "post":
		items = scrollPosts(10)
	default:
		n := 0 // a coin for every place: how many are posts is chance too
		for i := 0; i < 10; i++ {
			n += rand.Intn(2)
		}
		items = scrollPosts(n)
		items = append(items, scrollSites(10-len(items))...)
	}
	rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
	if items == nil {
		items = []scrollItem{}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(items)
}

const scrollHTML = `<!doctype html><html lang=en><head><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1,viewport-fit=cover"><title>Scroll - Flowsearch</title><meta name=description content="Swipe through random websites and forum posts from the Flowsearch index."><style>
*{box-sizing:border-box}html,body{margin:0;height:100%;background:#000;color:#fff;font-family:system-ui,sans-serif}
#f{height:100%;overflow-y:scroll;scroll-snap-type:y mandatory;overscroll-behavior:contain;outline:none}
article{height:100%;scroll-snap-align:start;scroll-snap-stop:always;display:flex;flex-direction:column;justify-content:center;gap:16px;width:min(100%,520px);margin:0 auto;padding:60px 22px 30px}
.from{font-size:13px;letter-spacing:.08em;text-transform:uppercase;opacity:.65}
h2{margin:0;font-size:27px;line-height:1.2;overflow-wrap:anywhere}
p{margin:0;font-size:17px;line-height:1.55;opacity:.85;overflow-wrap:anywhere}
img{width:100%;border-radius:14px;border:1px solid #ffffff2a;display:block;background:#111}
.b{display:flex;gap:10px;flex-wrap:wrap}a.btn{color:#000;background:#fff;border-radius:30px;padding:11px 22px;font-weight:700;text-decoration:none}a.btn.q{color:#fff;background:#ffffff1f}
article.post{background:linear-gradient(160deg,hsl(var(--h) 60% 22%),#000 85%);width:100%;padding-left:max(22px,calc(50% - 238px));padding-right:max(22px,calc(50% - 238px))}
article{position:relative;overflow:hidden}article>*{position:relative;z-index:1}
article.site{width:100%;padding-left:max(22px,calc(50% - 238px));padding-right:max(22px,calc(50% - 238px))}
.bg{position:absolute;z-index:0;inset:-60px;background-size:cover;background-position:center;filter:blur(48px) brightness(.38) saturate(1.5)}
.top{display:flex;gap:12px;align-items:center}.top img{width:34px;height:34px;border-radius:8px;border:0;background:none}
article img{box-shadow:0 30px 60px -30px #000}
article.on h2,article.on p,article.on picture,article.on .b{animation:up .5s cubic-bezier(.2,.9,.2,1) both}article.on p,article.on picture{animation-delay:.08s}article.on .b{animation-delay:.16s}@keyframes up{from{opacity:0;transform:translateY(28px)}}
button.btn{border:0;cursor:pointer;font:700 16px system-ui,sans-serif;color:#fff;background:#ffffff1f;border-radius:30px;padding:11px 22px}
nav{position:fixed;left:0;right:0;bottom:14px;z-index:3;display:flex;justify-content:center;gap:6px;pointer-events:none}nav button{pointer-events:auto;border:0;border-radius:20px;padding:8px 16px;font:700 14px system-ui,sans-serif;color:#fff;background:#000a;cursor:pointer;backdrop-filter:blur(8px)}nav button.sel{background:#fff;color:#000}
article{padding-bottom:76px}
@media (prefers-reduced-motion:reduce){article.on *{animation:none!important}}
header{position:fixed;left:0;right:0;top:0;display:flex;justify-content:space-between;padding:14px 18px;z-index:2;pointer-events:none}header a{pointer-events:auto;color:#fff;text-decoration:none;font-weight:700;text-shadow:0 1px 6px #000}
</style></head><body><header><a href="/">← Flowsearch</a><a id=count href="#">0</a></header><main id=f tabindex=0></main><nav id=tabs><button type=button class=sel data-o="">All</button><button type=button data-o=site>Websites</button><button type=button data-o=post>Posts</button></nav><script>
const f=document.getElementById('f'),count=document.getElementById('count');let busy=false,made=0;
const el=(tag,cls,text)=>{const e=document.createElement(tag);if(cls)e.className=cls;if(text)e.textContent=text;return e};
const seen=new IntersectionObserver(list=>list.forEach(x=>{x.target.classList.toggle('on',x.isIntersecting);if(!x.isIntersecting)return;const n=+x.target.dataset.n;count.textContent=n;if(made-n<5)more()}),{root:f,threshold:.6});
function link(text,href,cls){const a=el('a','btn'+(cls||''),text);a.href=href;a.target='_blank';a.rel='noopener noreferrer';return a}
function card(i){const a=el('article',i.k);a.dataset.n=++made;a.append(el('div','from',i.f));const b=el('div','b');
if(i.k==='site'){const host=new URL(i.u).hostname.replace(/^www\./,''),h=encodeURIComponent(i.s?host:i.t),src=i.s?'/pshot/'+encodeURIComponent(i.s):'/shot/'+h,pic=el('picture'),s=el('source'),img=el('img');s.type='image/jxl';s.srcset=src+'.jxl';img.loading='lazy';img.width=720;img.height=450;img.style.height='auto';img.src=src+'.webp';img.alt='Screenshot of '+i.t;pic.append(s,img);const bg=el('div','bg'),top=el('div','top'),ico=el('img');bg.style.backgroundImage='url("'+src+'.webp")';ico.src='/flowcdn/fav/'+h+'.jxl';ico.alt='';ico.loading='lazy';ico.onerror=()=>ico.remove();top.append(ico,el('h2',null,i.t));a.prepend(bg);a.append(top,pic);if(i.x)a.append(el('p',null,i.x));b.append(link('Visit',i.u),link('About this site','/site/'+h,' q'))}
else{a.style.setProperty('--h',Math.floor(Math.random()*360));a.append(el('h2',null,i.t));if(i.x)a.append(el('p',null,i.x));b.append(link('Read the discussion',i.u))}
const copy=el('button','btn','Copy link');copy.type='button';copy.onclick=()=>navigator.clipboard.writeText(i.u).then(()=>{copy.textContent='Copied ✓'});b.append(copy);a.append(b);f.append(a);seen.observe(a)}
let only='',turn=0;const had=new Set();
async function more(){if(busy)return;busy=true;const mine=turn;try{const r=await fetch('/scroll/feed?only='+only,{cache:'no-store'}),list=await r.json();if(mine===turn){list.filter(i=>!had.has(i.u)&&had.add(i.u)).forEach(card);if(!list.length&&!made)f.append(el('article',null,'The forum posts are still loading. Try again in a minute.'))}}catch(e){}if(mine===turn)busy=false}
document.getElementById('tabs').onclick=e=>{const t=e.target.closest('button');if(!t)return;document.querySelectorAll('#tabs button').forEach(x=>x.classList.toggle('sel',x===t));only=t.dataset.o;turn++;busy=false;made=0;had.clear();count.textContent=0;f.replaceChildren();more();f.focus()};
addEventListener('keydown',e=>{const d=e.key==='ArrowDown'||e.key===' '||e.key==='j'?1:e.key==='ArrowUp'||e.key==='k'?-1:0;if(d){e.preventDefault();f.scrollBy({top:d*f.clientHeight,behavior:'smooth'})}});
more();f.focus();
</script></body></html>`

func init() {
	http.HandleFunc("/scroll", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, scrollHTML)
	})
	http.HandleFunc("/scroll/feed", scrollFeed)
}
