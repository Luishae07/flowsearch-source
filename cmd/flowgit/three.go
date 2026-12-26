package main

// threeD gives the mirror's homepage its depth: stars, a floor running to the horizon, a turning cube and a card that
// leans towards the mouse. Only CSS and a few lines of script, nothing loaded from elsewhere.
const threeD = `<style>
html{background:#07090f}body{background:transparent;min-height:100vh;overflow-x:hidden}
.shell{position:relative;z-index:1;perspective:1100px}
.stars,.floor{position:fixed;pointer-events:none}
.stars{inset:-60px;z-index:-1;background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(1px 1px at 130px 90px,#9cc4ff,transparent),radial-gradient(1.5px 1.5px at 240px 170px,#fff,transparent);background-size:280px 220px;opacity:.55;transition:translate .2s linear}
.stars.near{background-size:470px 390px;opacity:.9}
.floor{left:-60%;right:-60%;bottom:0;height:52vh;z-index:-1;transform-origin:bottom;transform:perspective(340px) rotateX(62deg);
 background:repeating-linear-gradient(90deg,#3b82f6 0 1px,transparent 1px 80px),repeating-linear-gradient(0deg,#3b82f6 0 1px,transparent 1px 60px);
 -webkit-mask-image:linear-gradient(transparent,#000 70%);mask-image:linear-gradient(transparent,#000 70%);opacity:.45}
.intro{position:relative}
.intro h1{text-shadow:0 1px 0 #7d8fb0,0 2px 0 #596a8c,0 3px 0 #3d4a68,0 4px 0 #27314a,0 5px 0 #171e30,0 16px 28px #000}
.cube{position:absolute;right:30px;top:96px;width:130px;height:130px;transform-style:preserve-3d;transform:rotateX(-24deg) rotateY(38deg)}
.cube i{position:absolute;inset:0;display:grid;place-items:center;font:700 26px ui-monospace,monospace;font-style:normal;color:#dbeafe;border:1px solid #60a5fa;background:#1d4ed833;box-shadow:inset 0 0 30px #3b82f680;border-radius:8px}
.cube i:nth-child(1){transform:translateZ(65px)}.cube i:nth-child(2){transform:rotateY(180deg) translateZ(65px)}
.cube i:nth-child(3){transform:rotateY(90deg) translateZ(65px)}.cube i:nth-child(4){transform:rotateY(-90deg) translateZ(65px)}
.cube i:nth-child(5){transform:rotateX(90deg) translateZ(65px)}.cube i:nth-child(6){transform:rotateX(-90deg) translateZ(65px)}
.repo{transform-style:preserve-3d;transform:rotateX(7deg);transition:transform .15s ease-out;background:linear-gradient(160deg,#232a3a,#151923);box-shadow:0 2px 0 #3a4357,0 5px 0 #262d3d,0 9px 0 #181d29,0 40px 70px #000c}
.repohead,.actions,.clone{transform:translateZ(26px)}
.button{box-shadow:0 5px 0 #0b0e15;transition:transform .12s,box-shadow .12s}
.button:hover{transform:translateY(-2px) translateZ(14px);box-shadow:0 8px 0 #0b0e15}
.button:active{transform:translateY(4px);box-shadow:0 1px 0 #0b0e15}
@media(prefers-reduced-motion:no-preference){.cube{animation:turn 14s linear infinite}.floor{animation:run 2s linear infinite}}
@keyframes turn{to{transform:rotateX(336deg) rotateY(398deg)}}
/* more: a ceiling to make a tunnel, the whole page tipping, flying cubes, orbits and a ring of letters */
.floor.roof{bottom:auto;top:0;height:38vh;transform-origin:top;transform:perspective(340px) rotateX(-62deg);-webkit-mask-image:linear-gradient(#000 20%,transparent);mask-image:linear-gradient(#000 20%,transparent);opacity:.28}
.shell{transform-style:preserve-3d;transition:transform .15s ease-out}
main,.intro,.top{transform-style:preserve-3d}
.kicker{transform:translateZ(60px)}.intro h1{transform:translateZ(110px)}.intro p{transform:translateZ(45px)}
.cube{top:80px;width:150px;height:150px;right:10px}
.cube i:nth-child(1){transform:translateZ(75px)}.cube i:nth-child(2){transform:rotateY(180deg) translateZ(75px)}
.cube i:nth-child(3){transform:rotateY(90deg) translateZ(75px)}.cube i:nth-child(4){transform:rotateY(-90deg) translateZ(75px)}
.cube i:nth-child(5){transform:rotateX(90deg) translateZ(75px)}.cube i:nth-child(6){transform:rotateX(-90deg) translateZ(75px)}
.sky{position:fixed;inset:0;z-index:0;pointer-events:none;perspective:700px;overflow:hidden}
.fly{position:absolute;width:var(--s);height:var(--s);transform-style:preserve-3d;left:var(--x);top:var(--y);opacity:0}
.fly b{position:absolute;inset:0;border:1px solid var(--c);box-shadow:inset 0 0 18px var(--c);border-radius:4px}
.fly b:nth-child(1){transform:translateZ(calc(var(--s)/2))}.fly b:nth-child(2){transform:translateZ(calc(var(--s)/-2))}
.fly b:nth-child(3){transform:rotateY(90deg) translateZ(calc(var(--s)/2))}.fly b:nth-child(4){transform:rotateY(-90deg) translateZ(calc(var(--s)/2))}
.fly b:nth-child(5){transform:rotateX(90deg) translateZ(calc(var(--s)/2))}.fly b:nth-child(6){transform:rotateX(-90deg) translateZ(calc(var(--s)/2))}
.orbit{position:absolute;left:50%;top:50%;width:250px;height:250px;margin:-125px;border:2px solid #60a5fa88;border-radius:50%;transform-style:preserve-3d}
.orbit:after{content:"";position:absolute;left:50%;top:-7px;width:13px;height:13px;margin-left:-7px;border-radius:50%;background:#7dd3fc;box-shadow:0 0 18px 5px #38bdf8}
.ring{position:relative;height:96px;margin:6px 0 34px;transform-style:preserve-3d;transform:rotateX(-14deg)}
.ring div{position:absolute;left:50%;top:22px;transform-style:preserve-3d}
.ring span{position:absolute;width:30px;margin-left:-15px;text-align:center;font:800 34px ui-monospace,monospace;color:#bfdbfe;text-shadow:0 0 14px #3b82f6;transform:rotateY(var(--a)) translateZ(190px)}
@media(prefers-reduced-motion:no-preference){
.fly{animation:fly var(--t) linear var(--d) infinite}
.orbit{animation:orbit var(--t) linear infinite}
.ring div{animation:spin 12s linear infinite}
.floor.roof{animation:run 2s linear infinite reverse}}
@keyframes fly{0%{transform:translateZ(-1600px) rotateX(0) rotateY(0);opacity:0}15%{opacity:.8}85%{opacity:.8}100%{transform:translateZ(520px) rotateX(320deg) rotateY(420deg);opacity:0}}
@keyframes orbit{from{transform:rotateX(var(--rx)) rotateY(var(--ry)) rotate(0)}to{transform:rotateX(var(--rx)) rotateY(var(--ry)) rotate(360deg)}}
@keyframes spin{to{transform:rotateY(-360deg)}}
@keyframes run{to{background-position:0 0,0 60px}}
@media(max-width:760px){.cube{position:relative;right:auto;top:auto;margin:48px auto 0;width:96px;height:96px}
.cube i:nth-child(1){transform:translateZ(48px)}.cube i:nth-child(2){transform:rotateY(180deg) translateZ(48px)}
.cube i:nth-child(3){transform:rotateY(90deg) translateZ(48px)}.cube i:nth-child(4){transform:rotateY(-90deg) translateZ(48px)}
.cube i:nth-child(5){transform:rotateX(90deg) translateZ(48px)}.cube i:nth-child(6){transform:rotateX(-90deg) translateZ(48px)}}
</style><div class="stars" aria-hidden="true"></div><div class="stars near" aria-hidden="true"></div><div class="floor" aria-hidden="true"></div>
<script>
(()=>{
const card=document.querySelector('.repo'),stars=document.querySelectorAll('.stars');
const cube=document.createElement('div');cube.className='cube';cube.setAttribute('aria-hidden','true');
for(const face of ['git','{ }','main','</>','AGPL','3D']){const i=document.createElement('i');i.textContent=face;cube.append(i)}
document.querySelector('.intro').append(cube);
const make=(tag,cls,parent)=>{const e=document.createElement(tag);if(cls)e.className=cls;e.setAttribute('aria-hidden','true');parent.append(e);return e};
make('div','floor roof',document.body);
// two orbits around the big cube
const holder=make('div','',document.querySelector('.intro'));holder.style.cssText='position:absolute;right:10px;top:80px;width:150px;height:150px;transform-style:preserve-3d;pointer-events:none';
if(innerWidth>760)for(const [rx,ry,t] of [['72deg','12deg','5s'],['66deg','-42deg','8s']]){const o=make('div','orbit',holder);o.style.setProperty('--rx',rx);o.style.setProperty('--ry',ry);o.style.setProperty('--t',t)}
// a ring of letters turning above the title
const ring=make('div','ring',document.querySelector('main'));document.querySelector('main').prepend(ring);
const spinner=make('div','',ring),word='FLOWSEARCH • 3D • ';
[...word].forEach((c,n)=>{const s=make('span','',spinner);s.textContent=c;s.style.setProperty('--a',(n*360/word.length)+'deg')});
// cubes flying out of the deep
const sky=make('div','sky',document.body),colours=['#60a5fa','#22d3ee','#a78bfa','#34d399','#f472b6'];
for(let n=0;n<(innerWidth>760?22:9);n++){
 const c=make('div','fly',sky),t=7+Math.random()*9;
 // they keep to the sides, so that the text stays readable
 const x=n%2?Math.random()*22:76+Math.random()*22;
 for(const [k,v] of [['--s',(18+Math.random()*44)+'px'],['--x',x+'%'],['--y',(Math.random()*92)+'%'],['--c',colours[n%colours.length]],['--t',t+'s'],['--d',(-Math.random()*t)+'s']])c.style.setProperty(k,v);
 for(let f=0;f<6;f++)make('b','',c);
}
if(matchMedia('(prefers-reduced-motion: reduce)').matches)return;
const shell=document.querySelector('.shell');
addEventListener('pointermove',e=>{
 const x=e.clientX/innerWidth-.5,y=e.clientY/innerHeight-.5;
 shell.style.transform='rotateX('+(-y*12).toFixed(1)+'deg) rotateY('+(x*16).toFixed(1)+'deg)';
 card.style.transform='rotateX('+(7-y*14).toFixed(1)+'deg) rotateY('+(x*14).toFixed(1)+'deg) translateZ(40px)';
 stars.forEach((s,n)=>{s.style.translate=(-x*20*(n+1))+'px '+(-y*20*(n+1))+'px'});
});
})();
</script>`
