package main

// The working buttons of the Firefox windows on the screenshot Wall. Everything happens in the visitor's browser; the
// settings are kept there (local storage "wlset").

const shotFoxUI = `<style>
.wl-t .in{cursor:pointer}
.wl-t.fx-closed{display:none}
.wl-t.fx-min{aspect-ratio:auto;height:68px;align-self:start}.wl-t.fx-min img.pic,.wl-t.fx-min .wl-pig,.wl-t.fx-min .nw,.wl-t.fx-min .wl-h{display:none}
.wl-grid .wl-t.fx-max{grid-column:span 2;grid-row:span 2;aspect-ratio:auto;min-height:420px}
.wl-t.fx-flash{box-shadow:0 0 0 4px var(--nova-violet)}
.wl-t:has(.wl-h.on) .in .bm{background:var(--nova-violet)}
.wl-t .in .rl.fx-spin{animation:fxspin .7s linear infinite}@keyframes fxspin{to{transform:rotate(360deg)}}
.wl.fx-light .wl-t{--fx-frame:#fcfbff;--fx-bar:#fff;--fx-url:#efedf2;--fx-ink:#3e315f}
.wl.fx-dark .wl-t{--fx-frame:#121114;--fx-bar:#252428;--fx-url:#121114;--fx-ink:#e7e1f8}
.wl.fx-plain .wl-t .in{display:none}.wl.fx-plain .wl-t img.pic{top:0;height:100%}.wl.fx-plain .wl-t .wl-pig,.wl.fx-plain .wl-t .nw,.wl.fx-plain .wl-h{top:8px}
.fx-pop{position:fixed;z-index:400;width:300px;max-width:calc(100vw - 16px);max-height:60vh;overflow:auto;padding:10px;border-radius:16px;background:var(--card);color:var(--ink);border:1px solid var(--line);box-shadow:0 24px 60px -18px #000;font-size:13.5px}
.fx-pop h4{margin:4px 8px 8px;font-size:13px}.fx-pop p{margin:6px 8px;color:var(--dim)}.fx-pop b{color:var(--ink)}
.fx-pop button,.fx-pop a.it{display:block;width:100%;box-sizing:border-box;text-align:left;border:0;background:none;color:inherit;font:inherit;padding:7px 8px;border-radius:8px;cursor:pointer;text-decoration:none;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.fx-pop button:hover,.fx-pop a.it:hover{background:color-mix(in srgb,var(--line) 60%,transparent)}
.fx-pop button.on::before{content:"✓ "}
.fx-pop hr{border:0;border-top:1px solid var(--line);margin:6px 0}
</style><script>(()=>{
const wl=document.querySelector('.wl'),grid=document.querySelector('.wl-grid');if(!wl||!grid)return;
let set={theme:'system',frames:true};try{Object.assign(set,JSON.parse(localStorage.getItem('wlset')||'{}'))}catch(e){}
const apply=()=>{wl.classList.toggle('fx-light',set.theme==='light');wl.classList.toggle('fx-dark',set.theme==='dark');wl.classList.toggle('fx-plain',!set.frames)};
const keep=()=>{try{localStorage.setItem('wlset',JSON.stringify(set))}catch(e){}apply()};apply();
let pop=null;const shut=()=>{if(pop){pop.remove();pop=null}};
const el=(tag,text,parent,fn)=>{const e=document.createElement(tag);if(text)e.textContent=text;if(fn)e.onclick=fn;parent.append(e);return e};
function open(at,fill){shut();pop=document.createElement('div');pop.className='fx-pop';fill(pop);document.body.append(pop);const r=at.getBoundingClientRect(),w=pop.offsetWidth,h=pop.offsetHeight;
  pop.style.left=Math.max(8,Math.min(innerWidth-w-8,r.right-w))+'px';pop.style.top=(r.bottom+h+8<innerHeight?r.bottom+6:Math.max(8,r.top-h-6))+'px'}
const shown=()=>[...grid.querySelectorAll('.wl-t')].filter(t=>t.offsetParent!==null);
const flash=t=>{t.scrollIntoView({behavior:'smooth',block:'center'});t.classList.add('fx-flash');setTimeout(()=>t.classList.remove('fx-flash'),1200)};
const name=t=>t.querySelector('.tab b').textContent;
function extensions(t,p){el('h4','Extensions of our screenshot robot',p);
  const u=el('p','',p);el('b','uBlock Origin',u);u.append(' — blocks ads and trackers while the picture is taken.');
  const c=el('p','',p);el('b','Consent-O-Matic',c);c.append(' — says no to cookie banners (pictures since 19 December 2026).');
  const score=t.querySelector('.wl-pig');el('p',score?'Privacy score of this site: '+score.textContent:'This site has no privacy score yet.',p);
  const a=el('a','About '+t.dataset.h,p);a.className='it';a.href='/site/'+encodeURIComponent(t.dataset.h);
  el('p','These run on our server, not in your browser.',p)}
function settings(p){el('h4','Settings',p);
  for(const [k,label] of [['system','Windows follow your system'],['light','Light windows'],['dark','Dark windows']]){const b=el('button',label,p,()=>{set.theme=k;keep();shut()});if(set.theme===k)b.className='on'}
  el('hr','',p);const f=el('button','Show window frames',p,()=>{set.frames=!set.frames;keep();shut()});if(set.frames)f.className='on';
  el('button','Reopen closed windows',p,()=>{grid.querySelectorAll('.fx-closed,.fx-min,.fx-max').forEach(t=>t.classList.remove('fx-closed','fx-min','fx-max'));shut()});
  const z=document.getElementById('wlsize');if(z){for(const [px,label] of [[260,'Small windows'],[340,'Medium windows'],[520,'Large windows']])el('button',label,p,()=>{z.value=px;z.dispatchEvent(new Event('input'));shut()})}
  el('hr','',p);const a=el('a','Privacy policy',p);a.className='it';a.href='/privacy'}
function press(t,i){const c=i.classList,list=shown(),n=list.indexOf(t);
  if(c.contains('xx'))t.classList.add('fx-closed');
  else if(c.contains('mi')){t.classList.remove('fx-max');t.classList.toggle('fx-min')}
  else if(c.contains('mx')){t.classList.remove('fx-min');t.classList.toggle('fx-max')}
  else if(c.contains('nt'))window.open(t.dataset.href,'_blank','noopener,noreferrer');
  else if(c.contains('bk')||c.contains('fw')){const o=list[(n+(c.contains('bk')?-1:1)+list.length)%list.length];if(o)o.querySelector('img.pic').click()}
  else if(c.contains('rl')){const img=t.querySelector('img.pic'),src=img.getAttribute('src').split('#')[0];c.add('fx-spin');img.onload=img.onerror=()=>c.remove('fx-spin');img.src=src+(src.includes('?')?'&':'?')+'r='+Date.now()}
  else if(c.contains('bm'))t.querySelector('.wl-h').click();
  else if(c.contains('lk'))open(i,p=>{el('h4',name(t),p);el('p','The page was opened over an encrypted connection (https).',p)});
  else if(c.contains('dn'))open(i,p=>{el('h4',list.length+' windows',p);list.slice(0,80).forEach(o=>el('button',name(o),p,()=>{shut();flash(o)}))});
  else if(c.contains('ex'))open(i,p=>extensions(t,p));
  else if(c.contains('mn'))open(i,settings)}
document.addEventListener('click',e=>{
  if(pop&&pop.contains(e.target))return;
  const bar=e.target.closest&&e.target.closest('.wl-t .in');
  if(bar){let best=null,near=15;for(const i of bar.querySelectorAll('i')){const r=i.getBoundingClientRect(),d=Math.hypot(e.clientX-r.left-r.width/2,e.clientY-r.top-r.height/2);if(d<near){near=d;best=i}}
    if(best){e.preventDefault();e.stopPropagation();shut();press(bar.closest('.wl-t'),best);return}}
  shut()},true);
document.addEventListener('keydown',e=>{if(e.key==='Escape')shut()});
addEventListener('scroll',shut,{passive:true});
})()</script>`
