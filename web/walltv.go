package main

// /screenshots/tv: the Wall as an endless silent channel, one screenshot after another. JPEG XL pictures only.

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
)

const wallTVPage = `<!doctype html><html lang=en><head><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1,viewport-fit=cover"><meta name=robots content=noindex><title>Wall TV - Flowsearch</title><style>
html,body{margin:0;height:100%;overflow:hidden;background:#05060d;color:#fff;font-family:system-ui,sans-serif;cursor:pointer}
.f{position:absolute;inset:0;opacity:0;transition:opacity .6s}.f.on{opacity:1}
.f i{position:absolute;inset:-8%;background-size:cover;filter:blur(50px) brightness(.45) saturate(1.5)}
.f img{position:absolute;left:50%;top:50%;transform:translate(-50%,-50%);width:min(92vw,128vh);aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:18px;box-shadow:0 40px 100px -30px #000}
.f.on img{animation:pan 4s linear forwards}@keyframes pan{from{object-position:50% 0;scale:1}to{object-position:50% 100%;scale:1.05}}
.g{position:absolute;z-index:3;padding:10px 18px;border-radius:99px;background:#ffffff17;border:1px solid #ffffff33;backdrop-filter:blur(16px) saturate(1.6);-webkit-backdrop-filter:blur(16px) saturate(1.6);font-weight:600;font-size:15px;color:#fff;text-decoration:none;white-space:nowrap;max-width:80vw;overflow:hidden;text-overflow:ellipsis}
#name{left:50%;translate:-50%;bottom:22px}#time{right:18px;top:18px;font-variant-numeric:tabular-nums}#back{left:18px;top:18px}
@media(prefers-reduced-motion:reduce){.f.on img{animation:none}.f{transition:none}}
</style></head><body><div class=f><i></i><img alt=""></div><div class=f><i></i><img alt=""></div><a class=g id=back href="/screenshots">✕ Wall</a><span class=g id=time></span><a class=g id=name target=_blank rel="noopener noreferrer"></a>
<script>
let list=LIST,at=0,top_=0,paused=false,watched=0,next=0;const f=[...document.querySelectorAll('.f')],$=id=>document.getElementById(id);
function show(){if(at>=list.length){at=0;list.sort(()=>Math.random()-.5);fetch(location.pathname+'?list=1&t='+Date.now()).then(r=>r.json()).then(l=>{if(l.length)list=l}).catch(()=>{})}
  const s=list[at++],p=new Image();p.src=s.i;p.decode().then(()=>{top_^=1;const n=f[top_];n.querySelector('img').src=s.i;n.querySelector('i').style.backgroundImage='url("'+s.i+'")';n.classList.add('on');f[top_^1].classList.remove('on');$('name').textContent=s.n+' ↗';$('name').href=s.u;next=0}).catch(()=>{next=3})}
setInterval(()=>{if(paused||document.hidden)return;watched++;if(++next>=4){next=0;show()}
  const h=Math.floor(watched/3600),m=Math.floor(watched/60)%60,s=watched%60,two=v=>String(v).padStart(2,'0');
  $('time').textContent=(watched>=36000?'🏆 ':'📺 ')+h+':'+two(m)+':'+two(s)+' of 10:00:00'},1000);
// a tap pauses; the screen is kept on while watching
function awake(){if(navigator.wakeLock)navigator.wakeLock.request('screen').catch(()=>{})}
document.addEventListener('visibilitychange',()=>{if(!document.hidden)awake()});
addEventListener('click',e=>{awake();if(!e.target.closest('a'))paused=!paused});
addEventListener('keydown',e=>{if(e.key==='ArrowRight'){next=0;show()}else if(e.key===' ')paused=!paused;else if(e.key==='f')document.documentElement.requestFullscreen()});
awake();show();
</script></body></html>`

func wallTV(w http.ResponseWriter, r *http.Request) {
	all := shotList()
	type item struct {
		I string `json:"i"`
		N string `json:"n"`
		U string `json:"u"`
	}
	list := []item{}
	for _, i := range rand.Perm(len(all))[:min(400, len(all))] {
		list = append(list, item{shotImg(all[i]), clip(all[i].Host, 60), shotOpen(all[i])})
	}
	b, _ := json.Marshal(list) // json.Marshal escapes < and >, so this is safe inside <script>
	if r.URL.Query().Get("list") == "1" {
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, strings.Replace(wallTVPage, "LIST", string(b), 1))
}

func init() { http.HandleFunc("/screenshots/tv", wallTV) }
