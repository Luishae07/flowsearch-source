package main

// The Firefox (Nova) window around the screenshot on /site pages. Colours and icons are Firefox's (MPL 2.0); the icons
// are the ones the screenshot Wall uses.

import (
	"regexp"
	"strings"
)

var winIconRules = regexp.MustCompile(`(?m)^\.wl-t \.[a-z]+\{--i:.*$`)

const siteWinCSS = `.s2-ff{--frame:#fcfbff;--bar:#fff;--url:#efedf2;--ink2:#3e315f;--violet:#764edd;color:var(--ink2)}
@media(prefers-color-scheme:dark){.s2-ff{--frame:#121114;--bar:#252428;--url:#121114;--ink2:#e7e1f8;--violet:#b89cff}}
.s2-win.s2-ff{border-radius:20px;background:var(--bar)}
.s2-ff i{flex:none;display:block;width:15px;height:15px;background:currentColor;-webkit-mask:var(--i) center/contain no-repeat;mask:var(--i) center/contain no-repeat}
.s2-ff .tabs{display:flex;align-items:center;gap:14px;padding:6px 14px 0 8px;background:var(--frame);height:42px}
.s2-ff .tab{display:flex;align-items:center;gap:9px;align-self:flex-end;height:36px;padding:0 14px;min-width:0;width:min(55%,260px);box-sizing:border-box;border-radius:13px 13px 0 0;background:var(--bar)}
.s2-ff .tab img{width:16px;height:16px;border-radius:3px}.s2-ff .tab b{flex:1;font-size:13px;font-weight:400;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.s2-ff .tab i{width:11px;height:11px}.s2-ff .sp{flex:1}
.s2-ff .mi{-webkit-mask:none;mask:none;width:12px;height:1.5px}.s2-ff .mx{-webkit-mask:none;mask:none;background:none;border:1.5px solid currentColor;border-radius:2px;width:11px;height:11px;box-sizing:border-box}
.s2-ff .bar{display:flex;align-items:center;gap:14px;padding:8px 14px;background:var(--bar);border-bottom:1px solid var(--line)}
.s2-ff .url{flex:1;min-width:0;display:flex;align-items:center;gap:9px;padding:7px 16px;border-radius:99px;background:var(--url);font-size:14px}
.s2-ff .url span{flex:1;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}.s2-ff .url i{width:13px;height:13px}.s2-ff .url .lk{background:var(--violet)}
.s2-ff .fw{opacity:.4}
`

// siteWinJS makes the window's buttons do something. The click area is bigger than the little icon.
const siteWinJS = `<style>.s2-ff i{cursor:pointer;position:relative}.s2-ff.min .s2-shot{display:none}.s2-ff.max .s2-shot img{aspect-ratio:auto}
.s2-ff .bm.on{background:var(--violet)}.s2-ff .rl.spin{animation:s2spin .8s linear infinite}@keyframes s2spin{to{transform:rotate(360deg)}}</style><script>(()=>{
const w=document.querySelector('.s2-ff'),rt=document.getElementById('rt');if(!w)return;const h=rt?rt.dataset.h:'';
const to=id=>{const e=document.getElementById(id);if(e)e.scrollIntoView({behavior:'smooth'})};
const acts={bk:()=>history.back(),fw:()=>history.forward(),rl:()=>{if(rt&&!rt.disabled){rt.click();rt.scrollIntoView({block:'center',behavior:'smooth'})}},
nt:()=>open('https://'+h,'_blank','noopener,noreferrer'),dn:()=>to('s2-alike'),ex:()=>to('privacy'),mn:()=>to('s2-pages'),
mi:()=>{w.classList.remove('max');w.classList.toggle('min')},mx:()=>{w.classList.remove('min');w.classList.toggle('max')},
xx:()=>w.classList.add('min'),bm:i=>navigator.clipboard.writeText(location.href).then(()=>{i.classList.add('on');i.title='Link copied'})};
const tips={bk:'Back',fw:'Forward',rl:'Take a new screenshot',nt:'Open the website',dn:'Look-alikes',ex:'Privacy grade (uBlock Origin)',mn:'Pages on this website',mi:'Hide the picture',mx:'Show the whole picture',xx:'Hide the picture',bm:'Copy the link to this page'};
for(const i of w.querySelectorAll('i'))if(tips[i.className])i.title=tips[i.className];
w.addEventListener('click',e=>{let best=null,near=17;for(const i of w.querySelectorAll('i')){const r=i.getBoundingClientRect(),d=Math.hypot(e.clientX-r.left-r.width/2,e.clientY-r.top-r.height/2);if(d<near){near=d;best=i}}
if(best&&acts[best.classList[0]])acts[best.classList[0]](best);else if(e.target.closest('.tab'))w.classList.remove('min')});
if(rt)new MutationObserver(()=>w.querySelector('.rl').classList.toggle('spin',rt.disabled)).observe(rt,{attributes:true});
})()</script>`

// siteWindow opens the window (the screenshot and its closing tag follow). h and fav are already escaped.
func siteWindow(h, fav string) string {
	icons := strings.ReplaceAll(strings.Join(winIconRules.FindAllString(shotUICSS, -1), "\n"), ".wl-t ", ".s2-ff ")
	return `<style>` + siteWinCSS + icons + `</style><div class="s2-win s2-ff"><div class=tabs aria-hidden=true><span class=tab><img src="/flowcdn/fav/` + fav +
		`.jxl" alt="" onerror="this.remove()"><b>` + h + `</b><i class=xx></i></span><i class=nt></i><span class=sp></span><i class=dn></i><i class=mi></i><i class=mx></i><i class=xx></i></div>` +
		`<div class=bar><i class=bk aria-hidden=true></i><i class=fw aria-hidden=true></i><i class=rl aria-hidden=true></i><span class=url><i class=lk aria-hidden=true></i><span>https://` + h +
		`</span><i class=bm aria-hidden=true></i></span><i class=ex aria-hidden=true></i><i class=mn aria-hidden=true></i></div>`
}
