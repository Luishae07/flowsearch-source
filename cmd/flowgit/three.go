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
if(matchMedia('(prefers-reduced-motion: reduce)').matches)return;
addEventListener('pointermove',e=>{
 const x=e.clientX/innerWidth-.5,y=e.clientY/innerHeight-.5;
 card.style.transform='rotateX('+(7-y*16).toFixed(1)+'deg) rotateY('+(x*18).toFixed(1)+'deg)';
 stars.forEach((s,n)=>{s.style.translate=(-x*20*(n+1))+'px '+(-y*20*(n+1))+'px'});
});
})();
</script>`
