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

// siteNovaCSS carries the window's look through the whole page.
const siteNovaCSS = `<style>
.wrap:has(.s2-hero){--acc:#764edd;--acc-ink:#fff;--card:#fff;--line:#e3e2e7;--soft:#f7f5ff}
@media(prefers-color-scheme:dark){.wrap:has(.s2-hero){--acc:#b89cff;--acc-ink:#161423;--card:#1d1b22;--line:#34313d;--soft:#1a1722}}
.wrap:has(.s2-hero){max-width:1220px}
.s2-hero>div:last-child{background:var(--soft);border:1px solid var(--line);border-radius:24px;padding:26px 28px;align-self:stretch;display:flex;flex-direction:column;justify-content:center}
.s2-name h1{letter-spacing:-.04em}.s2-own{margin:14px 0 20px}
.s2-btns{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.s2-btns a,.s2-btns button{border-radius:14px;text-align:center;padding:12px 14px;background:var(--card)}
.s2-btns a:first-child{grid-column:1/-1;background:var(--acc)}
.s2-facts{border-radius:24px;background:var(--soft)}.s2-facts b{color:var(--acc)}
.s2-jump{position:sticky;top:8px;z-index:5;justify-content:center;width:max-content;max-width:100%;margin:0 auto 20px;padding:6px;border:1px solid var(--line);border-radius:99px;background:color-mix(in srgb,var(--card) 85%,transparent);backdrop-filter:blur(12px)}
.s2-jump a{border:0;background:none}.s2-jump a:hover{background:var(--acc);color:var(--acc-ink)}
.s2-find{padding:8px;border:1px solid var(--line);border-radius:99px;background:var(--card)}.s2-find input{border:0;background:none}
.wrap:has(.s2-hero) h2{display:flex;align-items:center;gap:12px;margin:34px 0 16px;letter-spacing:-.025em}
.wrap:has(.s2-hero) h2::after{content:"";flex:1;height:1px;background:var(--line)}
.s2-cards a{border-radius:20px}.s2-cards div{padding:14px 18px}.s2-cards b{font-size:16px}
.wrap:has(.s2-hero) .ft-box{border:1px solid var(--line);border-radius:24px;background:var(--card)}
@media(max-width:800px){.s2-hero>div:last-child{padding:18px}.s2-find{border-radius:20px}.s2-jump{border-radius:18px}}
</style>`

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
