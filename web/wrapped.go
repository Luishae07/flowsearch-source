package main

// "Wrapped" for website owners (/webmaster/wrapped): the sites in their account as full-screen story slides, made only
// from what Flowsearch already holds. No visitor or click numbers: there are none. No sound. The share picture is drawn
// in the browser. The look: calm and cinematic (deep space, one soft colour per slide).

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
)

const wrappedHead = `<!doctype html><html lang=en><head><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1,viewport-fit=cover"><meta name=robots content=noindex><title>Your Flowsearch Wrapped</title><style>
*{box-sizing:border-box}html,body{margin:0;height:100%;background:#000;font-family:system-ui,sans-serif;overflow:hidden;-webkit-user-select:none;user-select:none}
@property --c{syntax:"<color>";inherits:true;initial-value:#6d5cff}
#st{position:relative;margin:0 auto;width:min(100vw,56.25vh);min-width:min(100vw,360px);height:100%;overflow:hidden;cursor:pointer;color:#fff;perspective:1100px;transition:--c 1.6s ease;
background:radial-gradient(120% 70% at 50% 108%,color-mix(in srgb,var(--c) 65%,transparent),transparent 62%),radial-gradient(90% 50% at 85% -5%,color-mix(in srgb,var(--c) 35%,transparent),transparent 70%),#05060d}
#sky{position:absolute;inset:0;width:100%;height:100%}
.s{position:absolute;inset:0;z-index:1;display:flex;flex-direction:column;justify-content:center;align-items:center;text-align:center;padding:70px 28px;opacity:0;visibility:hidden;transform:scale(1.12);filter:blur(10px);transition:opacity .9s ease,transform 1.2s cubic-bezier(.2,.8,.2,1),filter .9s ease,visibility 0s .9s}
.s.on{opacity:1;visibility:visible;filter:none;transform:rotateY(var(--ry,0deg)) rotateX(var(--rx,0deg));transition:opacity .9s .15s ease,transform .9s cubic-bezier(.2,.8,.2,1),filter .9s .15s ease}
.s>*{margin:0 0 22px;max-width:100%}
.s p{font-size:20px;font-weight:300;line-height:1.5;letter-spacing:.02em;color:#ffffffd0}
.s b{display:block;font-size:clamp(52px,16vw,108px);font-weight:800;line-height:1.02;letter-spacing:-.045em;overflow-wrap:anywhere;padding:0 .05em .06em;
background:linear-gradient(180deg,#fff 35%,color-mix(in srgb,var(--c) 55%,#fff));-webkit-background-clip:text;background-clip:text;color:transparent;filter:drop-shadow(0 6px 34px color-mix(in srgb,var(--c) 75%,transparent))}
.s b.long{font-size:clamp(34px,9.5vw,58px)}
.s.on>*{animation:rise 1.2s cubic-bezier(.16,1,.3,1) both}.s.on>:nth-child(2){animation-delay:.25s}.s.on>:nth-child(3){animation-delay:.6s}.s.on>:nth-child(n+4){animation-delay:.9s}
@keyframes rise{from{opacity:0;transform:translateY(34px)}}
.s img{display:block;max-width:100%;border-radius:16px;box-shadow:0 30px 80px -20px color-mix(in srgb,var(--c) 80%,#000),0 0 0 1px #ffffff30}
.s a,.s button{display:inline-block;color:#fff;background:#ffffff14;border:1px solid #ffffff40;border-radius:40px;padding:13px 28px;font:600 16px system-ui,sans-serif;text-decoration:none;cursor:pointer;backdrop-filter:blur(10px);-webkit-backdrop-filter:blur(10px);transition:background .25s,transform .25s}
.s a:hover,.s button:hover{background:#ffffff2e;transform:translateY(-2px)}
.s ol{list-style:none;padding:0;width:100%;counter-reset:t;text-align:left}
.s li{counter-increment:t;display:flex;gap:16px;align-items:center;margin:0 0 10px;padding:12px 18px;border:1px solid #ffffff22;border-radius:16px;background:#ffffff0d;font:500 16px/1.35 system-ui,sans-serif;overflow-wrap:anywhere}
.s li::before{content:counter(t);font:800 30px/1 system-ui,sans-serif;min-width:26px;color:color-mix(in srgb,var(--c) 45%,#fff)}
.quiz{display:flex;flex-direction:column;gap:12px;width:100%}.s .quiz button{font-size:26px;font-weight:700;border-radius:18px;padding:16px}
.s .quiz button.yes{background:color-mix(in srgb,var(--c) 55%,#fff);border-color:#fff;color:#05060d;box-shadow:0 0 44px color-mix(in srgb,var(--c) 90%,transparent)}.s .quiz button.no{opacity:.28}
.s .card{width:100%;display:grid;grid-template-columns:1fr 1fr;gap:18px;text-align:left;padding:24px;border-radius:22px;border:1px solid #ffffff2e;background:linear-gradient(160deg,#ffffff1c,#ffffff08);backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px);box-shadow:0 40px 90px -30px var(--c)}
.card small{display:block;font-size:12px;letter-spacing:.14em;text-transform:uppercase;opacity:.6}.card strong{display:block;font:700 27px/1.15 system-ui,sans-serif;overflow-wrap:anywhere}.card .wide{grid-column:1/-1}
#bars{position:absolute;z-index:3;left:12px;right:12px;top:12px;display:flex;gap:4px}
#bars span{flex:1;height:3px;border-radius:3px;background:#ffffff30;overflow:hidden}
#bars span::after{content:"";display:block;height:100%;width:0;background:#fff}
#bars span.done::after{width:100%}#bars span.now::after{animation:fill 7s linear forwards}#st.held span.now::after{animation-play-state:paused}
@keyframes fill{to{width:100%}}
#x{position:absolute;z-index:3;right:12px;top:26px;color:#ffffffb0;text-decoration:none;font-size:20px;padding:6px 10px}
#w{position:absolute;inset:0;z-index:5;display:flex;flex-direction:column;justify-content:center;gap:14px;padding:30px;background:#05060df2;cursor:default;text-align:center}
#w h1{margin:0;font-size:24px}#w p{margin:0 0 10px;font-size:15px;line-height:1.6;color:#ffffffb0}
#w button,#w a.m{border-radius:40px;padding:15px;font:600 16px system-ui,sans-serif;cursor:pointer;text-decoration:none;border:1px solid #ffffff40;background:transparent;color:#fff}#w #go{background:#fff;color:#05060d}#w a.m{border-color:#f87171;color:#fca5a5}
#st.calm{transition:none}#st.calm .s,#st.calm .s *{animation:none!important;transition:none!important;filter:none;transform:none!important}#st.calm .s b{filter:none}
/* the Wrapped look: flat loud colours, heavy type, two big shapes a slide */
#st{background:#000;perspective:none}#sky{display:none}
.s{--bg:#1ed760;--ink:#000;--shape:#2e1a9e;background:var(--bg);color:var(--ink);align-items:flex-start;text-align:left;overflow:hidden;filter:none;opacity:1;transform:translateY(101%);transition:transform .55s cubic-bezier(.75,0,.2,1),visibility 0s .55s}
.s.on{transform:none;transition:transform .55s cubic-bezier(.75,0,.2,1);z-index:2}
section.s:nth-of-type(7n+2){--bg:#2e1a9e;--ink:#cdf564;--shape:#ff4632}section.s:nth-of-type(7n+3){--bg:#ffc864;--ink:#27034a;--shape:#f037a5}section.s:nth-of-type(7n+4){--bg:#f037a5;--ink:#190014;--shape:#cdf564}
section.s:nth-of-type(7n+5){--bg:#cdf564;--ink:#14210a;--shape:#4100f5}section.s:nth-of-type(7n+6){--bg:#4100f5;--ink:#fff;--shape:#1ed760}section.s:nth-of-type(7n){--bg:#ff4632;--ink:#fff;--shape:#27034a}
.s>*{position:relative;z-index:1}
.s::before,.s::after{content:"";position:absolute;z-index:0;background:var(--shape);pointer-events:none}
.s::before{width:130%;aspect-ratio:1;right:-75%;top:-38%;border-radius:50%;background:repeating-radial-gradient(circle closest-side,var(--shape) 0 9%,transparent 9% 18%)}
.s::after{left:-5%;right:-5%;bottom:-2%;height:17%;clip-path:polygon(0 60%,10% 20%,20% 60%,30% 20%,40% 60%,50% 20%,60% 60%,70% 20%,80% 60%,90% 20%,100% 60%,100% 100%,0 100%)}
.s.on::before{animation:orbit 14s ease-in-out infinite alternate}.s.on::after{animation:grow .9s .2s cubic-bezier(.2,.9,.2,1) both}
@keyframes orbit{to{transform:translate(-10%,8%) scale(1.15)}}@keyframes grow{from{transform:translateY(100%)}}
.s p{font-size:25px;font-weight:700;letter-spacing:-.01em;line-height:1.25;color:var(--ink)}
.s b{background:none;color:var(--ink);-webkit-background-clip:border-box;background-clip:border-box;filter:none;font-weight:900;font-size:clamp(56px,19vw,120px);letter-spacing:-.06em;line-height:.92}
.s b.long{font-size:clamp(40px,11.5vw,68px)}
.s.on>b{animation:wide .9s .3s cubic-bezier(.16,1,.3,1) both}@keyframes wide{from{opacity:0;letter-spacing:.25em;transform:scaleY(2.2)}}
.s a,.s button{color:var(--bg);background:var(--ink);border:0;font-weight:800;backdrop-filter:none;-webkit-backdrop-filter:none}.s a:hover,.s button:hover{background:var(--ink);transform:scale(1.04)}
.s li{border:0;background:none;padding:6px 0;font-weight:800;font-size:19px}.s li::before{color:var(--ink);font-size:50px;font-weight:900;min-width:40px}
.s .quiz button{background:var(--ink);color:var(--bg);border-radius:50px}.s .quiz button.yes{background:#fff;color:#000;box-shadow:none}
.s .card{background:var(--ink);color:var(--bg);border:0;border-radius:10px;box-shadow:0 24px 50px -24px #000;backdrop-filter:none}.card small{opacity:.75}.card strong{font-weight:900}
.s img{border-radius:4px;box-shadow:18px 18px 0 var(--shape)}
.s>.ic{font-size:clamp(54px,15vw,84px);line-height:1;margin-bottom:14px;filter:drop-shadow(6px 8px 0 var(--shape))}
.s.on>.ic{animation:pop .8s .15s cubic-bezier(.2,1.7,.4,1) both,bob 2.6s 1s ease-in-out infinite alternate}@keyframes pop{from{opacity:0;transform:scale(0) rotate(-40deg)}}@keyframes bob{to{transform:translateY(-10px) rotate(6deg)}}
.card small::before{margin-right:5px}.card div:nth-child(1) small::before{content:"🌐"}.card div:nth-child(2) small::before{content:"📄"}.card div:nth-child(3) small::before{content:"🔒"}.card div:nth-child(4) small::before{content:"🎭"}
#st.calm .s>.ic{animation:none!important}
#x{color:#fff;mix-blend-mode:difference}#bars{mix-blend-mode:difference}
#st.calm .s{transform:translateY(101%)!important}#st.calm .s.on{transform:none!important}#st.calm .s::before,#st.calm .s::after{animation:none!important}
@media (prefers-reduced-motion:reduce){.s,.s.on>*,.s::before,.s::after{animation:none!important;transition:none!important}}
</style></head><body>`

const wrappedScript = `<script>
const st=document.getElementById('st'),slides=[...document.querySelectorAll('.s')],bars=document.getElementById('bars'),warn=document.getElementById('w');
slides.forEach(()=>bars.append(document.createElement('span')));
const bar=[...bars.children];let n=0,down=0,since=0;
function show(k){n=Math.max(0,Math.min(slides.length-1,k));slides.forEach((s,i)=>s.classList.toggle('on',i===n));st.style.setProperty('--c',slides[n].style.getPropertyValue('--pop'));
bar.forEach((b,i)=>{b.className=i<n?'done':''});void bars.offsetWidth;bar[n].className=slides[n].querySelector('[data-stay]')?'':n<slides.length-1?'now':'done';since=performance.now();count(slides[n])}
function count(s){const e=s.querySelector('[data-n]');if(!e)return;const to=+e.dataset.n,t0=performance.now();(function step(t){const k=Math.max(0,Math.min(1,(t-t0-300)/2200)),v=Math.round(to*(1-Math.pow(1-k,4)));e.textContent=v.toLocaleString('en-US');if(k<1&&s.classList.contains('on'))requestAnimationFrame(step)})(t0)}
bars.addEventListener('animationend',()=>show(n+1));
st.addEventListener('pointerdown',()=>{down=Date.now();st.classList.add('held')});
addEventListener('pointerup',()=>st.classList.remove('held'));
st.addEventListener('click',e=>{if(e.target.closest('a,button,#w')||Date.now()-down>350)return;const r=st.getBoundingClientRect();show(e.clientX-r.left<r.width/3?n-1:n+1)});
addEventListener('keydown',e=>{if(warn.isConnected)return;if(e.key==='ArrowRight'||e.key===' ')show(n+1);if(e.key==='ArrowLeft')show(n-1)});
document.querySelectorAll('.quiz button').forEach(q=>q.onclick=()=>{const right=q.hasAttribute('data-right');q.parentNode.querySelectorAll('button').forEach(o=>{o.disabled=true;o.classList.add(o.hasAttribute('data-right')?'yes':'no')});document.getElementById('verdict').textContent=right?'Exactly right. You know your website.':'Not quite. It is the white one.';setTimeout(()=>show(n+1),2800)});
st.addEventListener('pointermove',e=>{const r=st.getBoundingClientRect(),s=slides[n];s.style.setProperty('--ry',((e.clientX-r.left)/r.width-.5)*8+'deg');s.style.setProperty('--rx',(.5-(e.clientY-r.top)/r.height)*6+'deg')});
// the sky: stars drifting towards you (a gentle push forward on each new slide), a slowly turning world of websites
// with yours lit up on the second slide, and quiet rising light at the end
const cv=document.getElementById('sky'),g=cv.getContext('2d');let W=0,H=0,speed=1,last=-1;
const stars=Array.from({length:260},()=>[Math.random()*2-1,Math.random()*2-1,Math.random()]);
const dots=Array.from({length:520},(_,i)=>{const y=1-2*(i+.5)/520,r=Math.sqrt(1-y*y),a=i*2.39996;return[Math.cos(a)*r,y,Math.sin(a)*r]});
const embers=Array.from({length:70},()=>[Math.random(),Math.random(),.2+Math.random()]);
(function draw(t){const calm=st.classList.contains('calm');if(!calm)requestAnimationFrame(draw);else setTimeout(()=>draw(0),500);
const d=Math.min(2,devicePixelRatio||1);W=st.clientWidth;H=st.clientHeight;if(cv.width!==Math.round(W*d)||cv.height!==Math.round(H*d)){cv.width=Math.round(W*d);cv.height=Math.round(H*d)}
g.setTransform(d,0,0,d,0,0);g.clearRect(0,0,W,H);if(n!==last){last=n;speed=14}speed+=(1-speed)*.035;g.fillStyle='#fff';
stars.forEach(s=>{if(!calm){s[2]-=.00055*speed;if(s[2]<=.02){s[0]=Math.random()*2-1;s[1]=Math.random()*2-1;s[2]=1}}const x=W/2+s[0]/s[2]*W*.35,y=H/2+s[1]/s[2]*H*.35;g.globalAlpha=Math.min(1,(1-s[2])*1.3)*.8;const r=(1-s[2])*1.8+.3;g.beginPath();g.arc(x,y,r,0,7);g.fill()});
if(n===1&&!warn.isConnected){const grow=Math.min(1,(t-since)/1600||1),R=W*.62*(.7+.3*grow),cx=W/2,cy=H+R*.28,a=t/9000,c=Math.cos(a),s=Math.sin(a);
dots.forEach(([x,y,z])=>{const X=x*c+z*s,Z=z*c-x*s;if(Z<0)return;g.globalAlpha=(.15+Z*.65)*grow;g.fillRect(cx+X*R,cy+y*R,2.2,2.2)});
const px=cx+R*.12,py=cy-R*.82,q=1+Math.sin(t/600)*.18,glow=g.createRadialGradient(px,py,0,px,py,34*q);glow.addColorStop(0,'#fff');glow.addColorStop(.25,'#ffffff90');glow.addColorStop(1,'#ffffff00');g.globalAlpha=grow;g.fillStyle=glow;g.beginPath();g.arc(px,py,34*q,0,7);g.fill();g.fillStyle='#fff'}
if(n===slides.length-1){g.fillStyle='#ffe9b0';embers.forEach(e=>{if(!calm)e[1]-=.0009*e[2];if(e[1]<0){e[1]=1;e[0]=Math.random()}g.globalAlpha=Math.sin(Math.PI*e[1])*.7;g.beginPath();g.arc(e[0]*W+Math.sin(t/1400+e[2]*9)*9,e[1]*H,e[2]*1.8,0,7);g.fill()})}
g.globalAlpha=1})(0);
const sh=document.getElementById('sh');
if(sh)sh.onclick=()=>{const d=sh.dataset,c=document.createElement('canvas');c.width=1080;c.height=1920;const x=c.getContext('2d');x.fillStyle='#1ed760';x.fillRect(0,0,1080,1920);
x.fillStyle='#2e1a9e';for(let r=720;r>80;r-=160){x.beginPath();x.arc(1080,0,r,0,7);x.arc(1080,0,r-80,0,7,true);x.fill()}
x.beginPath();x.moveTo(0,1920);for(let i=0;i<=12;i++)x.lineTo(i*90,i%2?1650:1720);x.lineTo(1080,1920);x.fill();x.fillStyle='#000';x.textAlign='center';
const t=(s,y,px,w,a)=>{x.globalAlpha=a||1;x.font=w+' '+px+'px system-ui,sans-serif';x.fillText(s,540,y,960);x.globalAlpha=1};
t('FLOWSEARCH WRAPPED 2026',260,38,'600',.6);t(d.site,640,104,'800');t(d.pages,1010,240,'900');t('pages in the index',1100,52,'700');t('privacy score '+d.score,1380,72,'900');x.fillStyle='#fff';t('flowsearch.org',1850,44,'700');
const a=document.createElement('a');a.href=c.toDataURL('image/png');a.download='flowsearch-wrapped-'+d.site+'.png';a.click()};
st.style.setProperty('--c',slides[0].style.getPropertyValue('--pop'));
warn.addEventListener('click',e=>{e.stopPropagation();const b=e.target.closest('button');if(!b)return;if(b.id==='calm')st.classList.add('calm');warn.remove();show(0)});
</script></body></html>`

func wrappedPage(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == "" {
		http.Redirect(w, r, "/webmaster", http.StatusSeeOther)
		return
	}
	sites := userSites(user)
	if len(sites) == 0 {
		http.Redirect(w, r, "/webmaster?msg="+url.QueryEscape("Add a website first, then your Wrapped appears."), http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	site := sites[0].S
	if q, ok := normalizeSite(r.URL.Query().Get("site")); ok && hasSite(user, q) {
		site = q
	}
	pages := ix.HostPagesAny(site)
	if pages == 0 {
		_, pages = ix.HostsWithSuffix(site)
	}
	st := statsJSON()
	allSites, allPages := st["sites"].(int), st["pages"].(int)
	h, p := html.EscapeString(site), url.PathEscape(site)
	long := ""
	if len(site) > 12 {
		long = " class=long"
	}
	var b strings.Builder
	b.WriteString(wrappedHead + `<div id=st><canvas id=sky></canvas><div id=bars></div><a id=x href="/webmaster">✕</a>` +
		`<div id=w role=alertdialog aria-labelledby=wt><h1 id=wt>⚠️ Seizure warning</h1><p>This show has moving stars, changing colours and animations. People with photosensitive epilepsy may prefer calm mode.</p>` +
		`<button type=button id=go>Start the show</button><button type=button id=calm>Calm mode (no animations)</button></div>`)
	slide := func(colour, inner string) {
		// each kind of slide has its own colour, so the colour also picks its big icon
		icon := map[string]string{"#6d5cff": "🎁", "#2563eb": "🌍", "#0891b2": "🤔", "#7c3aed": "📄", "#ea580c": "🏅", "#059669": "🔥", "#db2777": "🎭",
			"#0d9488": "🕵️", "#4f46e5": "📸", "#ca8a04": "🔗", "#7c5cff": "🏆", "#be185d": "👯"}[colour]
		fmt.Fprintf(&b, `<section class=s style="--pop:%s"><span class=ic aria-hidden=true>%s</span>%s</section>`, colour, icon, inner)
	}
	slide("#6d5cff", `<p>Your 2026 at Flowsearch</p><b>Wrapped</b><p>Tap to begin</p>`)
	slide("#2563eb", `<p>Out of `+commas(allSites)+` websites, we need to talk about one.</p><b`+long+`>`+h+`</b><p>Yours.</p>`)
	if pages > 3 { // the guessing game before the number is told
		guesses := []int{pages/3 + 1, pages, pages*3 + 7}
		turn := len(site) % 3
		opts := ""
		for i := range guesses {
			g := guesses[(i+turn)%3]
			right := ""
			if g == pages {
				right = " data-right"
			}
			opts += `<button type=button` + right + `>` + commas(g) + `</button>`
		}
		slide("#0891b2", `<p data-stay>How many of your pages does Flowsearch have?</p><div class=quiz>`+opts+`</div><p id=verdict>Take a guess</p>`)
	}
	slide("#7c3aed", `<p>The internet is big. But Flowsearch kept</p><b data-n="`+fmt.Sprint(pages)+`">0</b><p>of your pages.</p>`)
	if pages > 0 {
		slide("#ea580c", `<p>That makes you</p><b class=long>1 in `+commas(max(1, allPages/pages))+`</b><p>pages in the whole index. Every one counts.</p>`)
	}
	var top []string
	ids, _ := ix.HostDocPage(site, 0, 60)
	seen := map[string]bool{}
	for _, id := range ids {
		if d, ok := ix.Doc(id); ok && len(top) < 5 {
			rec := load(d)
			title := strings.TrimSpace(rec.Title)
			if title != "" && !seen[title] && !adultPage(d.Host, rec.Title, rec.Description) && !isPageRemoved(rec.URL, rec.Title) {
				seen[title] = true
				top = append(top, `<li>`+html.EscapeString(clip(title, 60))+`</li>`)
			}
		}
	}
	if len(top) > 0 {
		slide("#059669", `<p>Some of your greatest hits</p><ol>`+strings.Join(top, "")+`</ol>`)
	}
	who, why := "The Hidden Gem 💎", "Small, quiet, and only the cool people know you."
	switch {
	case pages >= 100000:
		who, why = "The Skyscraper 🏙️", "So many pages that the crawler packed lunch."
	case pages >= 1000:
		who, why = "The Library 📚", "There is always one more shelf."
	case pages >= 50:
		who, why = "The Cosy Café ☕", "Enough to stay a while, small enough to feel like home."
	}
	slide("#db2777", `<p>Your website personality is</p><b class=long>`+who+`</b><p>`+why+`</p>`)
	score, mood := "?", "Nobody has graded you yet. Mysterious."
	trLoad()
	if rated := trGet(trackSite(site)); rated != nil {
		n := trOut10(rated.Score)
		score = fmt.Sprintf("%d/10", n)
		switch {
		case n >= 9:
			mood = "Practically a monk. Trackers fear you. 🧘"
		case n >= 6:
			mood = "A few little spies, nothing wild. 🕵️"
		default:
			mood = "That is a LOT of trackers. We should talk. 😬"
		}
	}
	slide("#0d9488", `<p>Your privacy score</p><b>`+score+`</b><p>`+mood+`</p><a href="/site/`+p+`#privacy">See why</a>`)
	if shotFile(site) != "" {
		slide("#4f46e5", `<p>Your look of the year</p><picture><source type="image/jxl" srcset="/shot/`+p+`.jxl"><img src="/shot/`+p+`.webp" alt="Screenshot of `+h+`"></picture><p>Iconic. ✨</p>`)
	}
	var link string
	shortMu.Lock()
	shortLoad()
	for _, l := range shortMap {
		if u, err := url.Parse(l.URL); err == nil && l.User == user && hostIs(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), site) {
			link = "flowsearch.org/" + l.Name
			break
		}
	}
	shortMu.Unlock()
	if link != "" {
		slide("#ca8a04", `<p>Your catchphrase</p><b class=long>`+html.EscapeString(link)+`</b><p>Say it out loud. Nice.</p>`)
	} else {
		slide("#ca8a04", `<p>You still have no short link.</p><b>🔗</b><a href="/webmaster/link">Make one</a>`)
	}
	// the website twin: the site whose front page looks most like this one (the same numbers as on the /site pages)
	for _, twin := range sitesRanked(site) {
		if shotFile(twin) == "" {
			continue
		}
		t, tp := html.EscapeString(twin), url.PathEscape(twin)
		grade := ""
		if rated := trGet(trackSite(twin)); rated != nil {
			grade = fmt.Sprintf(" · privacy %d/10", trOut10(rated.Score))
		}
		twinLong := ""
		if len(twin) > 12 {
			twinLong = " class=long"
		}
		slide("#be185d", `<p>Somewhere out there is your Website Twin.</p><b`+twinLong+`>`+t+`</b><picture><source type="image/jxl" srcset="/shot/`+tp+`.jxl"><img src="/shot/`+tp+`.webp" alt="Screenshot of `+t+`"></picture><p>It looks the most like you`+grade+`.</p><a href="/site/`+tp+`">Meet your twin</a>`)
		break
	}
	more := ""
	for _, o := range sites {
		if o.S != site {
			more += `<a href="/webmaster/wrapped?site=` + url.QueryEscape(o.S) + `">` + html.EscapeString(o.S) + ` →</a>`
		}
	}
	slide("#7c5cff", `<p>That was your year.</p><div class=card><div class=wide><small>Website</small><strong>`+h+`</strong></div><div><small>Pages</small><strong>`+commas(pages)+`</strong></div><div><small>Privacy</small><strong>`+score+`</strong></div><div class=wide><small>Personality</small><strong>`+who+`</strong></div></div><button type=button id=sh data-site="`+h+`" data-pages="`+commas(pages)+`" data-score="`+score+`">Share picture</button>`+more)
	b.WriteString(`</div>` + wrappedScript)
	out := b.String()
	link2 := `/webmaster/wrapped?site=` + url.QueryEscape(site)
	if r.URL.Query().Get("shame") == "1" {
		out = wrappedShame.Replace(out)
		out = strings.Replace(out, `Calm mode (no animations)</button>`, `Calm mode (no animations)</button><a class=m href="`+link2+`">Take me back, be nice</a>`, 1)
	} else {
		out = strings.Replace(out, `Calm mode (no animations)</button>`, `Calm mode (no animations)</button><a class=m href="`+link2+`&shame=1">🔥 Shame mode</a>`, 1)
	}
	fmt.Fprint(w, out)
}

// shame mode: the same numbers, said without mercy (it only ever roasts the owner's own website, on their own screen)
var wrappedShame = strings.NewReplacer(
	"<b>Wrapped</b>", "<b>Shamed</b>",
	"<p>Tap to begin</p>", "<p>You asked for this.</p>",
	"websites, we need to talk about one.", "websites, one has some explaining to do.",
	"<p>Yours.</p>", "<p>Yes. You. Sit down. 🪑</p>",
	"The internet is big. But Flowsearch kept", "After a whole year of work you managed",
	"<p>of your pages.</p>", "<p>pages. We counted twice, hoping.</p>",
	"pages in the whole index. Every one counts.", "pages in the index. Nobody would notice. We checked.",
	"Some of your greatest hits", "Titles you actually published",
	"Your website personality is", "Your website's diagnosis is",
	"Small, quiet, and only the cool people know you.", "'Hidden' is doing all the work. Nobody is looking for the gem.",
	"So many pages that the crawler packed lunch.", "Quantity! We did not say anything about quality.",
	"There is always one more shelf.", "Thousands of pages, and the visitor still cannot find the contact page.",
	"Enough to stay a while, small enough to feel like home.", "One table, no customers, and the coffee went cold in March.",
	"Practically a monk. Trackers fear you. 🧘", "No trackers. Of course. Who would you even be tracking? 🦗",
	"A few little spies, nothing wild. 🕵️", "'Just a few spies', says every website with spies. 🕵️",
	"That is a LOT of trackers. We should talk. 😬", "This is not a website. It is a surveillance van with a homepage. 🚐",
	"Nobody has graded you yet. Mysterious.", "Not even graded. The privacy checker forgot you exist.",
	"Somewhere out there is your Website Twin.", "Bad news: there are TWO of you.",
	"It looks the most like you", "It looks just like you. One of you copied",
	"Your look of the year", "You let people SEE this",
	"Iconic. ✨", "Brave. Very brave. 🫣",
	"Your catchphrase", "The short link, because the long one was embarrassing",
	"Say it out loud. Nice.", "Now nobody has an excuse not to visit. They will find one.",
	"You still have no short link.", "No short link. Not even that.",
	"That was your year.", "That was your year. We are so sorry.",
	"Flowsearch Wrapped", "Flowsearch Shamed",
)

func init() { http.HandleFunc("/webmaster/wrapped", wrappedPage) }
