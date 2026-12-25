package main

// /worldmap: the websites we have screenshots of, on a globe at their headquarters (atlas.json, made by cmd/atlaspins from
// Wikidata, CC0). The globe is CesiumJS (the Mesh Atlas's copy, /meshlib/cesium/) with satellites, day and night, clouds,
// and the Atlas's photo-real city scans when zoomed in.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

var atlasFile = fsData + "/atlas.json"

// worldmapData is atlas.json without the sites that are blocked or adult by now.
func worldmapData(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(atlasFile)
	var pins []map[string]any
	if err == nil {
		err = json.Unmarshal(b, &pins)
	}
	if err != nil {
		http.Error(w, "the map is not made yet", 503)
		return
	}
	out := pins[:0]
	for _, p := range pins {
		h, _ := p["host"].(string)
		if h != "" && !adultHost(h) && !isBlocked(h) {
			out = append(out, p)
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	json.NewEncoder(w).Encode(out)
}

func worldmapPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page("World map - Flowsearch", "", worldmapBody))
}

const worldmapBody = `<link rel=stylesheet href=/meshlib/cesium/Widgets/widgets.css>
<style>
.wm{max-width:1500px;margin:0 auto;padding:8px 12px}
.wm h1{margin:4px 0;font-size:18px}
.wm .note{color:var(--dim);font-size:13px}
.wm summary{cursor:pointer;font-size:11px;opacity:.6}
.wmbox .cesium-widget-credits{display:none!important}
.wmbox{position:relative;height:84vh;min-height:480px;overflow:hidden;background:#000;color:#eee;font:14px system-ui,sans-serif}
.wmbox [hidden]{display:none!important}
#wmap{position:absolute;inset:0}
#wmfind{position:absolute;z-index:2;top:12px;left:12px;width:250px;max-width:calc(100% - 24px);box-sizing:border-box;padding:9px 12px;border:0;border-radius:6px;background:rgba(0,0,0,.6);color:#eee;font:14px system-ui,sans-serif}
#wminfo{position:absolute;z-index:2;top:12px;right:12px;width:270px;max-height:calc(100% - 70px);overflow:auto;padding:12px;box-sizing:border-box;border-radius:6px;background:rgba(0,0,0,.72)}
#wminfo h3{margin:0 24px 4px 0;font-size:17px}
#wminfo p{margin:2px 0;color:#bbb;font-size:13px}
#wminfo img{display:block;width:100%;margin-top:8px}
#wminfo a{color:#9cc3ff}
#wminfo button{position:absolute;top:8px;right:8px;background:none;border:0;color:#bbb;cursor:pointer}
#wmscan{position:absolute;z-index:2;left:8px;bottom:6px;max-width:55%;padding:2px 7px;border-radius:4px;background:rgba(0,0,0,.5);font-size:10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;pointer-events:none}
#wmctl{position:absolute;z-index:2;right:8px;bottom:46px;display:flex;flex-direction:column;gap:4px}
#wmctl button{width:38px;height:38px;border:0;border-radius:8px;background:rgba(0,0,0,.6);color:#fff;font:600 17px system-ui,sans-serif;cursor:pointer}
#wmctl button:hover{background:rgba(60,110,220,.85)}
.wmbox #wminfo{top:52px}
@media(pointer:coarse){.wm{padding:0}.wmbox{height:86vh;height:86dvh}#wmctl button{width:46px;height:46px}#wmctl button[data-a=in],#wmctl button[data-a=out],#wmctl button[data-a=left],#wmctl button[data-a=right]{display:none}
#wmfind{width:calc(100% - 70px);font-size:16px;padding:12px}}
@media(max-width:700px){#wminfo{top:auto;bottom:40px;left:12px;width:auto;max-height:42%}}
</style>
<div class=wm><h1>World map of websites</h1><p id=wmn class=note>Loading…</p><div class=wmbox id=wmbox><div id=wmap></div>
<input id=wmfind list=wmlist placeholder="Search a website or a city…" autocomplete=off><datalist id=wmlist></datalist>
<div id=wmscan hidden></div><div id=wmctl><button data-a=in title="Zoom in">+</button><button data-a=out title="Zoom out">−</button><button data-a=left title="Turn left">⟲</button><button data-a=right title="Turn right">⟳</button><button data-a=tilt title="Tilt: 3D or from above">3D</button><button data-a=north title="North up">N</button></div><div id=wminfo hidden></div></div>
<details class=note><summary>Credits · Powered by Esri</summary><p>Each site sits at the headquarters of the organisation behind it, as <a href="https://www.wikidata.org">Wikidata</a> (CC0) has it. Sites Wikidata does not know are not shown. Pictures of the Earth: Powered by <a href="https://www.esri.com">Esri</a> | Esri, Maxar, Earthstar Geographics, and the GIS User Community. Aerial photos: © GeoBasis-DE (survey offices of the German states), © IGN France, © swisstopo, PNOA © IGN España (CC BY 4.0), basemap.at (CC BY 4.0), USDA NAIP. Satellite orbits from <a href="https://celestrak.org">CelesTrak</a>, satellite models from <a href="https://github.com/nasa/NASA-3D-Resources">NASA 3D Resources</a>; Heights: <a href="https://mapterhorn.com/attribution">Mapterhorn</a>. Photo-real 3D: city scans, each named with its owner while shown. Engine: <a href="https://cesium.com/cesiumjs/">CesiumJS</a>.</p></details></div>
<script>window.CESIUM_BASE_URL='/meshlib/cesium/';</script>
<script src=/meshlib/cesium/Cesium.js></script>
<script type=module>
const note=document.getElementById('wmn');
try{
const C=Cesium,rad=Math.PI/180;
C.Ion.defaultAccessToken='';
const pins=await (await fetch('/worldmap.json')).json();
note.textContent=pins.length.toLocaleString('en')+' websites with pictures. Zoom into a city for 3D.';
const el=(tag,text)=>{const e=document.createElement(tag);if(text)e.textContent=text;return e};
// mountains: Mapterhorn's height pictures turned into Cesium terrain
class Heights{
  constructor(){this.tilingScheme=new C.WebMercatorTilingScheme();this.errorEvent=new C.Event();this.credit=new C.Credit('Heights: Mapterhorn');
    this.hasWaterMask=false;this.hasVertexNormals=false;this.availability=undefined;this.ready=true;
    this.err=C.TerrainProvider.getEstimatedLevelZeroGeometricErrorForAHeightmap(this.tilingScheme.ellipsoid,256,1);
    this.cv=document.createElement('canvas');this.cv.width=this.cv.height=256;this.cx=this.cv.getContext('2d',{willReadFrequently:true})}
  getLevelMaximumGeometricError(l){return this.err/(1<<l)}
  getTileDataAvailable(x,y,l){return l<=12}
  loadTileDataAvailability(){return undefined}
  requestTileGeometry(x,y,l){if(l>12)return undefined;
    return C.Resource.fetchImage({url:'https://tiles.mapterhorn.com/'+l+'/'+x+'/'+y+'.webp',preferImageBitmap:true}).then(img=>{
      this.cx.clearRect(0,0,256,256);this.cx.drawImage(img,0,0,256,256);
      const px=this.cx.getImageData(0,0,256,256).data,h=new Float32Array(65536);
      for(let i=0;i<65536;i++)h[i]=Math.max(px[i*4]*256+px[i*4+1]+px[i*4+2]/256-32768,-50);
      return new C.HeightmapTerrainData({buffer:h,width:256,height:256,childTileMask:15,structure:{heightScale:1,heightOffset:0,elementsPerHeight:1,stride:1,elementMultiplier:256,isBigEndian:false}})})}
}
// phones and tablets have little memory for a web page (iOS closes it), so they get a lighter globe
const lite=matchMedia('(pointer:coarse)').matches;
const viewer=new C.Viewer('wmap',{baseLayer:false,terrainProvider:new Heights(),animation:false,timeline:false,geocoder:false,baseLayerPicker:false,
  sceneModePicker:false,navigationHelpButton:false,homeButton:true,fullscreenButton:true,fullscreenElement:'wmbox',infoBox:false,selectionIndicator:false,
  requestRenderMode:true,maximumRenderTimeChange:Infinity,msaaSamples:1,orderIndependentTranslucency:false,showRenderLoopErrors:false});
const scene=viewer.scene,camera=viewer.camera,globe=scene.globe;
// a drawing error would stop the globe: name it, and start drawing again (a few times at most)
let restarts=0;
scene.renderError.addEventListener((s,e)=>{console.warn(e);
  note.textContent='Drawing problem: '+((e&&(e.message||e.stack))||e||'no details from the browser').toString().slice(0,600);
  if(restarts++<3)setTimeout(()=>{viewer.useDefaultRenderLoop=true},500)});
// against lag: draw only when something changes, a little less detail, no extra effects
scene.postProcessStages.fxaa.enabled=false;scene.fog.density=4e-4;
viewer.clock.currentTime=C.JulianDate.now();viewer.clock.shouldAnimate=true;
globe.baseColor=C.Color.BLACK;
// sharp while still, lighter while moving
viewer.useBrowserRecommendedResolution=false;
const sharp=Math.min(devicePixelRatio||1,lite?1.5:1.75);
if(lite)globe.tileCacheSize=30;viewer.resolutionScale=sharp;
camera.moveStart.addEventListener(()=>{viewer.resolutionScale=1});
camera.moveEnd.addEventListener(()=>{viewer.resolutionScale=sharp;scene.requestRender()});
const add=(opt,layer)=>{const l=new C.ImageryLayer(new C.UrlTemplateImageryProvider(opt),layer);viewer.imageryLayers.add(l);return l};
globe.maximumScreenSpaceError=lite?1.7:1.33;
// real aerial photos (taken from planes) where survey offices give them away: [address, west, south, east, north, from level]
const aerial=[];
for(const [s,w,so,e,n] of [['berlin2024',13.09,52.34,13.76,52.68],['bavaria',8.97,47.27,13.84,50.57],['lower-saxony',6.65,51.29,11.6,53.9],['mecklenburg',10.59,53.11,14.42,54.69],['hesse',7.77,49.39,10.24,51.66],
  ['rhineland',6.11,48.97,8.51,50.94],['saarland-nrw',5.87,50.32,9.46,52.53],['saxony-anhalt',10.56,50.94,13.19,53.04],['thuringia',9.87,50.2,12.65,51.65],
  ['saxony',11.87,50.17,15.04,51.69],['brandenburg',11.27,51.36,14.77,53.56]])
  aerial.push(['https://mesh.flowsearch.org/dop/'+s+'/{z}/{x}/{y}.png',w,so,e,n,13]);
aerial.push(['/api/aerial?src=ch&z={z}&y={y}&x={x}',5.9,45.8,10.5,47.8,11],['/api/aerial?src=at&z={z}&y={y}&x={x}',9.5,46.4,17.2,49.0,11],
  ['/api/aerial?src=fr&z={z}&y={y}&x={x}',-5.2,41.3,9.6,51.1,11],['/api/aerial?src=es&z={z}&y={y}&x={x}',-9.4,35.9,3.4,43.8,11],['/api/naip.bin?z={z}&y={y}&x={x}',-125,24.4,-66.9,49.4,11]);
const ESRI='https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}';
const world=new C.UrlTemplateImageryProvider({url:ESRI,maximumLevel:19,credit:'Powered by Esri | Esri, Maxar, Earthstar Geographics, and the GIS User Community'});
const earth=new C.UrlTemplateImageryProvider({url:ESRI,maximumLevel:19});
// aerial photos come as JPEG XL where this browser can open it (tried with one pixel), else as JPEG or PNG
const dot=Uint8Array.from(atob('/woAkAEAE4gCALQAtZ8gAAAVKqOMG7yc6/nyQ4fFtI3rDG21bWEJY7O9MEhIOGuY2s2BYYiRShIA'),c=>c.charCodeAt(0));
const jxl=await createImageBitmap(new Blob([dot],{type:'image/jxl'})).then(()=>true,()=>false);
const fill=(url,x,y,z)=>url.replace('{z}',z).replace('{x}',x).replace('{y}',y)+(url.startsWith('/')?'&f='+(jxl?'jxl':'jpg'):url.includes('/dop/')&&jxl?'?f=jxl':'');
const picture=async url=>{const r=await fetch(url);if(!r.ok)throw new Error(r.status);return createImageBitmap(await r.blob())};
// a tile with aerial photos is made of them alone; Esri only fills what they leave empty (outside a border)
async function photograph(x,y,z,list){
  const c=el('canvas');c.width=c.height=256;const g=c.getContext('2d',{willReadFrequently:true}),part=el('canvas');part.width=part.height=256;
  const p=part.getContext('2d',{willReadFrequently:true});let empty=65536;
  for(const a of list.slice(0,3)){
    try{p.clearRect(0,0,256,256);p.drawImage(await picture(fill(a[0],x,y,z)),0,0,256,256)}catch(e){continue}
    const d=p.getImageData(0,0,256,256),q=d.data;
    for(let i=0;i<q.length;i+=4)if(q[i]>253&&q[i+1]>253&&q[i+2]>253)q[i+3]=0; // white means: no photo here
    p.putImageData(d,0,0);g.globalCompositeOperation='destination-over';g.drawImage(part,0,0);
    const all=g.getImageData(0,0,256,256).data;empty=0;for(let i=3;i<all.length;i+=4)if(all[i]<250)empty++;
    if(!empty)break}
  if(empty){g.globalCompositeOperation='destination-over';g.drawImage(await picture(fill(ESRI,x,y,z)),0,0,256,256)}
  return c}
earth.requestImage=(x,y,z,request)=>{
  const n=2**z,lon=(x+.5)/n*360-180,lat=Math.atan(Math.sinh(Math.PI*(1-2*(y+.5)/n)))/rad;
  const list=aerial.filter(([,w,so,e,no,from])=>z>=from&&lon>=w&&lon<=e&&lat>=so&&lat<=no);
  return list.length?photograph(x,y,z,list):world.requestImage(x,y,z,request)};
viewer.imageryLayers.add(new C.ImageryLayer(earth));
camera.setView({destination:C.Cartesian3.fromDegrees(10,35,2e7)});

// the website dots
const info=document.getElementById('wminfo');
function panel(...kids){info.hidden=false;const x=el('button','✕');x.type='button';x.onclick=()=>{info.hidden=true};info.replaceChildren(x,...kids)}
function open(p){
  const a=el('a',p.host);a.href='/site/'+encodeURIComponent(p.host);
  const shots=p.shots.slice(0,3).map(s=>{const i=el('img');i.src=s;i.alt='';i.loading='lazy';return i});
  panel(el('h3',p.name),a,el('p',[p.place,p.pages+(p.pages===1?' picture':' pictures')].filter(Boolean).join(' · ')),...shots)}
const siteDots=scene.primitives.add(new C.PointPrimitiveCollection()),warm=C.Color.fromCssColorString('#ffd9a0');
for(const p of pins)siteDots.add({position:C.Cartesian3.fromDegrees(p.lon,p.lat,30),id:{site:p},pixelSize:5,color:warm,disableDepthTestDistance:5e4});

// satellites at their real height, orbits from CelesTrak (worked out simply, good to some km)
const days=t=>t/864e5+2440587.5-2451545,gmst=t=>(280.46061837+360.98564736629*days(t))%360;
function where(s,t){const [name,epoch,inc,node,peri,anom,turns,ecc]=s,n=turns*2*Math.PI/86400,a=Math.cbrt(398600.4418/(n*n)),dt=(t-epoch)/1000,i=inc*rad;
  const M=anom*rad+n*dt,u=peri*rad+M+2*ecc*Math.sin(M),O=node*rad-1.5*n*.00108263*(6378.14/a)**2*Math.cos(i)*dt;
  const X=Math.cos(O)*Math.cos(u)-Math.sin(O)*Math.sin(u)*Math.cos(i),Y=Math.sin(O)*Math.cos(u)+Math.cos(O)*Math.sin(u)*Math.cos(i),Z=Math.sin(u)*Math.sin(i);
  const lon=((Math.atan2(Y,X)/rad-gmst(t)+540)%360+360)%360-180;
  return {name,lon,lat:Math.asin(Z)/rad,h:a*(1-ecc*Math.cos(M))-6378}}
let follow=null,followed=null;
fetch('/api/satellites').then(r=>r.json()).then(list=>{
  const dots=scene.primitives.add(new C.PointPrimitiveCollection());
  // only the satellites we have a real 3D model of
  const all=list.filter(s=>s[8]).map(s=>({s,dot:dots.add({pixelSize:5,color:C.Color.WHITE,id:{sat:s}})}));
  const move=()=>{const t=Date.now();for(const x of all){const q=where(x.s,t);x.dot.position=C.Cartesian3.fromDegrees(q.lon,q.lat,q.h*1000)}scene.requestRender()};
  move();setInterval(()=>{if(!document.hidden&&camera.positionCartographic.height>3e5)move()},2000);
  // shown as NASA's 3D models, made big enough to be seen (a dot only until the model has arrived)
  const at=x=>{const q=where(x.s,Date.now());return C.Cartesian3.fromDegrees(q.lon,q.lat,q.h*1000)};
  const place=x=>{if(x.model){x.model.modelMatrix=C.Transforms.eastNorthUpToFixedFrame(at(x));x.dot.show=false}};
  for(const x of lite?[]:all){const file=x.s[8]; // phones keep dots: the models cost too much memory
    C.Model.fromGltfAsync({url:'/satmodels/'+file+'.glb?v=2',id:{sat:x.s,x}}).then(m=>{scene.primitives.add(m);
      m.readyEvent.addEventListener(()=>{m.scale=40/m.boundingSphere.radius;m.minimumPixelSize=20;x.model=m;place(x);scene.requestRender()});
      scene.requestRender()}).catch(console.warn)}
  setInterval(()=>{if(!document.hidden&&!followed){all.forEach(place);scene.requestRender()}},2000);
  // "Look closer": the camera rides along with the satellite
  const rider=viewer.entities.add({position:C.Cartesian3.ZERO,show:false,point:{pixelSize:1,color:C.Color.TRANSPARENT},viewFrom:new C.Cartesian3(-110,-110,60)});
  follow=x=>{followed=x;rider.position=at(x);rider.show=true;scene.requestRenderMode=false;viewer.trackedEntity=rider};
  viewer.clock.onTick.addEventListener(()=>{if(followed){place(followed);rider.position=at(followed)}});
  viewer.trackedEntityChanged.addEventListener(e=>{if(!e){followed=null;rider.show=false;scene.requestRenderMode=true}})}).catch(console.warn);

// photo-real 3D: the city scans of the Mesh Atlas, loaded when the camera comes low over one
const scanNote=document.getElementById('wmscan');
let sayTimer;
const say=t=>{clearTimeout(sayTimer);scanNote.textContent=t;scanNote.hidden=!t;if(t)sayTimer=setTimeout(()=>{scanNote.hidden=true},4000)};
// controls: right drag (or Ctrl + drag) tilts and turns, the wheel zooms, the buttons and keys turn around the middle of the view
const ssc=scene.screenSpaceCameraController,E=C.CameraEventType,K=C.KeyboardEventModifier;
ssc.tiltEventTypes=[E.RIGHT_DRAG,E.MIDDLE_DRAG,E.PINCH,{eventType:E.LEFT_DRAG,modifier:K.CTRL},{eventType:E.LEFT_DRAG,modifier:K.SHIFT}];
ssc.zoomEventTypes=[E.WHEEL,E.PINCH];ssc.minimumZoomDistance=25;ssc.inertiaSpin=.8;ssc.inertiaZoom=.6;
function move(turn,tilt,scale){
  const mid=new C.Cartesian2(scene.canvas.clientWidth/2,scene.canvas.clientHeight/2),ray=camera.getPickRay(mid);
  const p=(ray&&globe.pick(ray,scene))||camera.pickEllipsoid(mid);if(!p)return;
  const range=Math.max(40,Math.min(4e7,C.Cartesian3.distance(camera.positionWC,p)*scale)),pitch=Math.max(-90*rad,Math.min(-12*rad,camera.pitch+tilt));
  camera.lookAt(p,new C.HeadingPitchRange(camera.heading+turn,pitch,range));camera.lookAtTransform(C.Matrix4.IDENTITY);scene.requestRender()}
const acts={in:()=>move(0,0,.5),out:()=>move(0,0,2),left:()=>move(-22.5*rad,0,1),right:()=>move(22.5*rad,0,1),
  tilt:()=>move(0,camera.pitch<-60*rad?-35*rad-camera.pitch:-90*rad-camera.pitch,1),north:()=>move(-camera.heading,0,1)};
for(const b of document.querySelectorAll('#wmctl button'))b.onclick=()=>acts[b.dataset.a]();
// phones: our own gestures. One finger drags the ground, two pinch to zoom and twist to turn, two sliding up or down tilt.
if(matchMedia('(pointer:coarse)').matches){
  ssc.enableInputs=false;
  const cv=scene.canvas,now=new Map();let before=new Map(),mode='',start=null,queued=false,lastTap=0,moved=0;
  cv.style.touchAction='none';
  const at=e=>{const r=cv.getBoundingClientRect();return {x:e.clientX-r.left,y:e.clientY-r.top}};
  const shape=m=>{const [a,b]=[...m.values()];return {d:Math.hypot(b.x-a.x,b.y-a.y),a:Math.atan2(b.y-a.y,b.x-a.x),x:(a.x+b.x)/2,y:(a.y+b.y)/2}};
  const turned=(a,b)=>Math.atan2(Math.sin(b-a),Math.cos(b-a));
  const drag=(from,to)=>{const a=camera.pickEllipsoid(new C.Cartesian2(from.x,from.y)),b=camera.pickEllipsoid(new C.Cartesian2(to.x,to.y));if(!a||!b)return;
    const axis=C.Cartesian3.cross(a,b,new C.Cartesian3()),len=C.Cartesian3.magnitude(axis);if(!len)return;
    const angle=Math.atan2(len,C.Cartesian3.dot(a,b));
    if(angle>Math.max(2e-4,camera.positionCartographic.height/3e6))return; // near the horizon a small slide would throw the map far
    camera.rotate(C.Cartesian3.divideByScalar(axis,len,axis),angle)};
  const step=()=>{queued=false;
    if(now.size!==before.size||[...now.keys()].some(k=>!before.has(k))){before=new Map(now);return}
    if(now.size===1)drag([...before.values()][0],[...now.values()][0]);
    else if(now.size===2){const p=shape(before),q=shape(now);
      if(!mode){const s=start||(start=p),dy=Math.abs(q.y-s.y),pinch=Math.abs(q.d-s.d),twist=Math.abs(turned(s.a,q.a))*q.d;
        if(Math.max(dy,pinch,twist)<12)return; // not clear yet what is meant
        mode=dy>pinch*1.5&&dy>twist*1.5?'tilt':'zoom'}
      if(mode==='tilt')move(0,(p.y-q.y)*.006,1);
      else if(q.d>10){drag(p,q);move(-turned(p.a,q.a),0,p.d/q.d)}}
    before=new Map(now);scene.requestRender()};
  const later=()=>{if(!queued){queued=true;requestAnimationFrame(step)}};
  cv.addEventListener('pointerdown',e=>{cv.setPointerCapture(e.pointerId);if(!now.size)moved=0;else moved=99;now.set(e.pointerId,at(e));before=new Map(now);mode='';start=null});
  cv.addEventListener('pointermove',e=>{const o=now.get(e.pointerId);if(!o)return;const n=at(e);moved+=Math.abs(n.x-o.x)+Math.abs(n.y-o.y);now.set(e.pointerId,n);later()});
  const up=e=>{if(!now.delete(e.pointerId))return;before=new Map(now);mode='';start=null;
    if(!now.size&&moved<10&&e.type==='pointerup'){const t=Date.now();if(t-lastTap<300){const q=at(e),p=camera.pickEllipsoid(new C.Cartesian2(q.x,q.y));
        if(p){const c=C.Cartographic.fromCartesian(p),h=camera.positionCartographic.height;
          camera.flyTo({destination:C.Cartesian3.fromRadians(c.longitude,c.latitude,Math.max(120,h*.4)),duration:.6})}}lastTap=t}};
  cv.addEventListener('pointerup',up);cv.addEventListener('pointercancel',up);
}
addEventListener('keydown',e=>{if(e.target.tagName==='INPUT'||e.ctrlKey||e.metaKey)return;
  const a={'+':'in','=':'in','-':'out',q:'left',e:'right',t:'tilt',n:'north'}[e.key];if(a)acts[a]()});
let scans,current=null,token=0;
const loadScans=()=>scans||(scans=Promise.all(['sources','scans'].map(n=>fetch('/meshlib/'+n+'.json').then(r=>r.json()))).then(([a,b])=>
  [...a.map(s=>({...s,rank:1e12,u:(s.u||'').replace('https://mesh.flowsearch.org/',location.origin+'/meshlib/')})),...b.map(s=>({...s,rank:s.v||0}))]
  .filter(s=>(!s.type||s.type==='3dt'||s.type==='i3s')&&s.u.startsWith('https://')&&s.e&&s.e[0]&&s.e[1][0]-s.e[0][0]<=5&&s.e[1][1]-s.e[0][1]<=5)));
const big=s=>s.e[1][0]-s.e[0][0]>.04||s.e[1][1]-s.e[0][1]>.04;
const inside=(s,lon,lat)=>lon>=s.e[0][0]&&lon<=s.e[1][0]&&lat>=s.e[0][1]&&lat<=s.e[1][1];
function look(){const cv=scene.canvas,ray=camera.getPickRay(new C.Cartesian2(cv.clientWidth/2,cv.clientHeight/2)),p=ray&&globe.pick(ray,scene);
  const c=C.Cartographic.fromCartesian(p||camera.positionWC);
  return {lon:c.longitude/rad,lat:c.latitude/rad,far:p?C.Cartesian3.distance(camera.positionWC,p):camera.positionCartographic.height}}
const tilesets=prim=>prim.layers?prim.layers.map(l=>l.tileset).filter(Boolean):[prim];
function unload(){token++;if(current){scene.primitives.remove(current.prim);current=null}globe.depthTestAgainstTerrain=false;say('')}
// the scan and the terrain count height from different zeroes: measure the difference at 49 points and take it away
async function stand(cur,t){
  for(let k=0;k<10;k++){
    await new Promise(r=>setTimeout(r,k?2000:1200));
    if(t!==token)return;
    const c=look(),dLon=80/(111320*Math.cos(c.lat*rad)),dLat=80/110574,d=[];
    for(let i=-3;i<=3;i++)for(let j=-3;j<=3;j++){const p=C.Cartographic.fromDegrees(c.lon+i*dLon,c.lat+j*dLat),g=globe.getHeight(p);
      if(!Number.isFinite(g))continue;let m=-Infinity;
      for(const ts of tilesets(cur.prim)){let h;try{h=ts.getHeight(p,scene)}catch(e){}if(Number.isFinite(h)&&h>m)m=h}
      if(m>-Infinity)d.push(m-g)}
    if(d.length<8)continue;
    d.sort((a,b)=>a-b);
    const off=d[Math.floor(d.length*.05)],up=C.Ellipsoid.WGS84.geodeticSurfaceNormalCartographic(C.Cartographic.fromDegrees(c.lon,c.lat));
    const m=C.Matrix4.fromTranslation(C.Cartesian3.multiplyByScalar(up,1.5-off,new C.Cartesian3()));
    for(const ts of tilesets(cur.prim))ts.modelMatrix=m;
    scene.requestRender();return}
}
async function sync(){
  const c=look();
  if(c.far>2e4){if(current||!scanNote.hidden)unload();return}
  const all=await loadScans();
  if(current&&inside(current.s,c.lon,c.lat))return;
  let best=null;
  for(const s of all)if(c.far<(big(s)?2e4:3e3)&&inside(s,c.lon,c.lat)&&(!best||s.rank>best.rank))best=s;
  if(!best){if(current)unload();return}
  if(current&&current.s===best)return;
  unload();const t=token;say(best.t+' · loading…');
  try{
    const opt={maximumScreenSpaceError:lite?48:24,cacheBytes:(lite?64:256)*1024*1024,maximumCacheOverflowBytes:(lite?32:512)*1024*1024,dynamicScreenSpaceError:true,skipLevelOfDetail:true,cullRequestsWhileMoving:true};
    let prim;
    if(best.type==='3dt')prim=await C.Cesium3DTileset.fromUrl(best.u,opt);
    else{const u=best.u.replace(/\/+$/,'');
      try{prim=await C.I3SDataProvider.fromUrl(u,{cesium3dTilesetOptions:opt})}catch(e){prim=await C.I3SDataProvider.fromUrl(u+'/layers/0')}}
    if(t!==token)return;
    scene.primitives.add(prim);current={s:best,prim};globe.depthTestAgainstTerrain=false;
    say(best.t+' · 3D scan by '+best.o);stand(current,t)
  }catch(e){if(t===token){say('Could not load '+best.t+': '+((e&&e.message)||'its host did not answer'));console.warn(e)}}
}
camera.moveEnd.addEventListener(()=>sync().catch(console.warn));

viewer.screenSpaceEventHandler.setInputAction(m=>{
  const hit=scene.pick(m.position);if(!hit)return;
  if(hit.id&&hit.id.site)open(hit.id.site);
  else if(hit.id&&hit.id.sat){const q=where(hit.id.sat,Date.now());panel(el('h3',q.name),el('p','Satellite, '+Math.round(q.h).toLocaleString('en')+' km up'),el('p','over '+q.lat.toFixed(2)+', '+q.lon.toFixed(2)));
    const x=hit.id.x;if(x&&x.model){const look=el('button','Look closer'),back=el('button','Back to the Earth');
      for(const b of [look,back]){b.type='button';b.style.cssText='position:static;display:block;margin-top:8px;padding:7px 10px;border-radius:6px;background:#2f62c9;color:#fff';info.append(b)}
      look.onclick=()=>follow(x);back.onclick=()=>{viewer.trackedEntity=undefined;camera.flyTo({destination:C.Cartesian3.fromDegrees(q.lon,q.lat,2e7)})}}}
},C.ScreenSpaceEventType.LEFT_CLICK);

// search: a website, or one of the cities with a scan
const flyTo=(lon,lat,range)=>{camera.flyToBoundingSphere(new C.BoundingSphere(C.Cartesian3.fromDegrees(lon,lat,50),0),{offset:new C.HeadingPitchRange(0,-35*rad,range),duration:3})};
const cities={Berlin:[13.3777,52.5163],Hamburg:[9.9937,53.5511],Essen:[7.0131,51.4566],Dortmund:[7.4653,51.5136],Bochum:[7.2162,51.4818]};
const find=document.getElementById('wmfind'),list=document.getElementById('wmlist');
for(const [value,label] of [...Object.keys(cities).map(c=>[c,'3D city']),...pins.map(p=>[p.host,p.name])]){const o=el('option');o.value=value;o.label=label;list.append(o)}
find.addEventListener('change',()=>{const v=find.value.trim().toLowerCase();if(!v)return;
  const city=Object.keys(cities).find(c=>c.toLowerCase()===v);
  if(city){flyTo(...cities[city],900);return}
  const p=pins.find(x=>x.host===v)||pins.find(x=>x.host.includes(v)||x.name.toLowerCase().includes(v));
  if(!p){note.textContent='No website like that on the map.';return}
  open(p);flyTo(p.lon,p.lat,1200)});
}catch(e){note.textContent='The map could not be loaded: '+((e&&e.message)||e||'no details from the browser');console.warn(e)}
</script>`

func init() {
	http.HandleFunc("/worldmap", worldmapPage)
	http.HandleFunc("/worldmap.json", worldmapData)
}
