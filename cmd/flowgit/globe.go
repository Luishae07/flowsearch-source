package main

import (
	"flag"
	"net/http"
	"path/filepath"
)

var assetRoot = flag.String("assets", "/srv/uploads/flowsites/earthmesh", "folder with three.js and the Earth pictures for the homepage globe")

// the only files the globe may ask for, and where they are below assetRoot
var assets = map[string]struct{ file, kind string }{
	"globe/three.js":   {"vendor/three.module.js", "text/javascript"},
	"globe/earth.jxl":  {"app/bluemarble.jxl", "image/jxl"},
	"globe/height.jxl": {"app/height.jxl", "image/jxl"},
}

func serveAsset(w http.ResponseWriter, r *http.Request, name string) {
	asset, ok := assets[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", asset.kind)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, filepath.Join(*assetRoot, filepath.FromSlash(asset.file)))
}

// globe is the Earth on the homepage: NASA's Blue Marble (2002) with its height map (SRTM), drawn with three.js (MIT).
const globe = `<style>
#globe{position:relative;height:min(600px,92vw);margin:-10px -60px 0;cursor:grab;touch-action:pan-y;user-select:none;transform:translateZ(80px)}
#globe:active{cursor:grabbing}#globe canvas{display:block;width:100%;height:100%}
#globecredit{font-size:11px;color:#6b7686;text-align:center;margin:0}
@media(max-width:760px){#globe{margin:0 -17px}}
</style>
<script type="module">
import * as THREE from '/globe/three.js';
const still=matchMedia('(prefers-reduced-motion: reduce)').matches;
function start(){
 const box=document.createElement('div');box.id='globe';
 const credit=document.createElement('p');credit.id='globecredit';credit.textContent='Earth: NASA Blue Marble 2002 and SRTM heights, via Wikimedia Commons. Drag to spin, double-click or pinch to zoom.';
 const after=document.querySelector('.ring')||document.querySelector('main').firstChild;after.after(box,credit);
 const renderer=new THREE.WebGLRenderer({antialias:true,alpha:true});
 renderer.setPixelRatio(Math.min(devicePixelRatio,2));box.append(renderer.domElement);
 const scene=new THREE.Scene(),camera=new THREE.PerspectiveCamera(42,1,.1,60);camera.position.z=8.6;
 scene.add(new THREE.AmbientLight(0x93a8ff,.8));
 const sun=new THREE.DirectionalLight(0xfff0dd,3);sun.position.set(-4,2,3);scene.add(sun);
 const world=new THREE.Group(),earth=new THREE.Group();world.add(earth);scene.add(world);
 const skin=new THREE.MeshPhongMaterial({color:0x1b3a7a,shininess:14,specular:0x223355});
 const ball=new THREE.Mesh(new THREE.SphereGeometry(2,512,256),skin);ball.rotation.y=-Math.PI/2;earth.add(ball);
 const load=new THREE.TextureLoader();
 load.load('/globe/earth.jxl',t=>{t.colorSpace=THREE.SRGBColorSpace;t.anisotropy=8;skin.map=t;skin.color.set(0xffffff);skin.needsUpdate=true});
 load.load('/globe/height.jxl',t=>{skin.displacementMap=skin.bumpMap=t;skin.displacementScale=.24;skin.bumpScale=10;skin.needsUpdate=true});
 // a wire cage and the air
 const cage=new THREE.Mesh(new THREE.SphereGeometry(2.36,30,18),new THREE.MeshBasicMaterial({color:0x60a5fa,wireframe:true,transparent:true,opacity:.09}));world.add(cage);
 world.add(new THREE.Mesh(new THREE.SphereGeometry(2.42,64,48),new THREE.ShaderMaterial({side:THREE.BackSide,transparent:true,depthWrite:false,blending:THREE.AdditiveBlending,
  vertexShader:'varying vec3 n;void main(){n=normalize(normalMatrix*normal);gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}',
  fragmentShader:'varying vec3 n;void main(){float a=pow(clamp(-n.z*1.8,0.,1.),2.);gl_FragColor=vec4(.25,.55,1.,a);}'})));
 // rings with satellites
 const moving=[];
 for(const [r,tx,tz,colour,speed] of [[2.75,.35,.2,0x22d3ee,.9],[3.05,-.6,-.35,0xa78bfa,-.6],[3.35,1.25,.5,0xf472b6,.45]]){
  const ring=new THREE.Group();ring.rotation.set(tx,0,tz);
  const hoop=new THREE.Mesh(new THREE.TorusGeometry(r,.012,8,180),new THREE.MeshBasicMaterial({color:colour,transparent:true,opacity:.7}));hoop.rotation.x=Math.PI/2;ring.add(hoop);
  const sat=new THREE.Group();sat.add(new THREE.Mesh(new THREE.BoxGeometry(.13,.13,.18),new THREE.MeshPhongMaterial({color:0xd8b25a,shininess:80})));
  for(const s of [-1,1]){const wing=new THREE.Mesh(new THREE.BoxGeometry(.28,.014,.13),new THREE.MeshPhongMaterial({color:0x2b55c8,specular:0x88aaff}));wing.position.x=s*.22;sat.add(wing)}
  ring.add(sat);world.add(ring);moving.push({sat,r,speed});
 }
 const moon=new THREE.Mesh(new THREE.SphereGeometry(.26,32,24),new THREE.MeshPhongMaterial({color:0x9aa0aa,flatShading:true}));world.add(moon);
 let zoom=1,near=1,turn=-.2,tip=.45,fling=0,mx=0,my=0,spin=0,last=0,apart=0;
 const fingers=new Map();
 box.addEventListener('pointerdown',e=>{box.setPointerCapture(e.pointerId);fingers.set(e.pointerId,{x:e.clientX,y:e.clientY});fling=0;apart=0});
 box.addEventListener('pointermove',e=>{const was=fingers.get(e.pointerId);if(!was)return;fingers.set(e.pointerId,{x:e.clientX,y:e.clientY});
  if(fingers.size===2){const [a,b]=[...fingers.values()],d=Math.hypot(a.x-b.x,a.y-b.y);if(apart)zoom=Math.min(2.4,Math.max(1,zoom*d/apart));apart=d;return}
  fling=(e.clientX-was.x)*.007;turn+=fling;tip=Math.min(1.3,Math.max(-1.3,tip+(e.clientY-was.y)*.006))});
 for(const end of ['pointerup','pointercancel'])box.addEventListener(end,e=>{fingers.delete(e.pointerId);apart=0});
 box.addEventListener('dblclick',()=>{zoom=zoom>1.9?1:zoom*1.5});
 addEventListener('pointermove',e=>{mx=e.clientX/innerWidth-.5;my=e.clientY/innerHeight-.5},{passive:true});
 const size=()=>{const w=box.clientWidth,h=box.clientHeight;renderer.setSize(w,h,false);camera.aspect=w/h;camera.updateProjectionMatrix()};
 addEventListener('resize',size);size();
 renderer.setAnimationLoop(now=>{const t=still?0:now/1000;
  near+=(zoom-near)*.12;camera.zoom=near*Math.min(1,camera.aspect*1.05);camera.updateProjectionMatrix();
  if(!fingers.size){turn+=fling;fling*=.95;if(!still)spin+=Math.min(.1,t-last)*.18}last=t;
  earth.rotation.y=turn+spin;cage.rotation.y=-spin*.6;
  world.rotation.x+=(tip+my*.5-world.rotation.x)*.08;world.rotation.z+=(-mx*.3-world.rotation.z)*.08;
  camera.position.x+=(mx*2.2-camera.position.x)*.05;camera.position.y+=(-my*1.4-camera.position.y)*.05;camera.lookAt(0,0,0);
  for(const m of moving)m.sat.position.set(m.r*Math.cos(t*m.speed),0,m.r*Math.sin(t*m.speed));
  moon.position.set(3.5*Math.cos(t*.3),.9*Math.sin(t*.3),3*Math.sin(t*.3));moon.rotation.y=t*.4;
  renderer.render(scene,camera);window.globeDrawn=true});
}
try{start()}catch(error){window.globeError=String(error);console.warn(error)}
</script>`
