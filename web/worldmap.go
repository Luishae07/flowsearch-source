package main

// /worldmap: the websites we have screenshots of, on a map at their headquarters (atlas.json, made by cmd/atlaspins from
// Wikidata, CC0). The map tiles come from OpenFreeMap (OpenStreetMap data).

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

const worldmapBody = `<link rel=stylesheet href=/flowcdn/vendor/maplibre/maplibre-gl.css>
<style>
.wm{max-width:1500px;margin:0 auto;padding:8px 12px}
.wm h1{margin:4px 0;font-size:18px}
.wmbox{position:relative;height:84vh;min-height:460px;overflow:hidden;background:#05070d;color:#fff;font-family:"Barlow Condensed","Roboto Condensed","Arial Narrow",system-ui,sans-serif;letter-spacing:.06em}
#wmap{position:absolute;inset:0;background-color:#05070d;
  background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(1px 1px at 90px 160px,#cfd8ff,transparent),radial-gradient(1.5px 1.5px at 170px 60px,#fff,transparent),radial-gradient(1px 1px at 230px 200px,#aab6e8,transparent),radial-gradient(1px 1px at 130px 250px,#fff,transparent);
  background-size:260px 280px}
.wmbox [hidden]{display:none!important}
.wmglass{background:rgba(10,18,30,.82);backdrop-filter:blur(10px);border:1px solid rgba(255,255,255,.14)}
#wmtop{position:absolute;top:0;left:0;right:0;display:flex;align-items:center;gap:26px;padding:0 20px;height:48px;border-width:0 0 1px;z-index:2;font-size:15px;text-transform:uppercase}
#wmtop b{font-weight:700;font-size:18px}
#wmtop span{opacity:.55;line-height:46px}
#wmtop span.on{opacity:1;border-bottom:2px solid #00c2ff}
#wmdep{position:absolute;top:64px;left:16px;width:300px;max-width:calc(100% - 90px);z-index:2}
#wmdep h2{margin:0;padding:9px 14px;font-size:13px;font-weight:600;text-transform:uppercase;color:#00c2ff;border-bottom:1px solid rgba(255,255,255,.14)}
#wmdep h3{margin:10px 14px 0;font-size:22px;font-weight:600;text-transform:uppercase}
#wmdep p{margin:2px 14px 10px;font-size:14px;opacity:.7}
#wmfind{width:calc(100% - 28px);box-sizing:border-box;margin:0 14px 14px;padding:9px 10px;border:1px solid rgba(255,255,255,.25);border-radius:0;background:rgba(0,0,0,.35);color:#fff;font:14px system-ui,sans-serif}
#wmfly{position:absolute;right:18px;bottom:42px;z-index:2;padding:14px 54px;border:0;background:#00c2ff;color:#04121f;font:700 24px "Barlow Condensed","Roboto Condensed","Arial Narrow",system-ui,sans-serif;letter-spacing:.14em;text-transform:uppercase;cursor:pointer;clip-path:polygon(14px 0,100% 0,calc(100% - 14px) 100%,0 100%)}
#wmfly:hover{background:#fff}
#wmfly.landing{top:60px;bottom:auto;right:56px;padding:8px 26px;font-size:16px;background:rgba(10,18,30,.82);color:#fff}
#wmcockpit{position:absolute;inset:0;pointer-events:none;z-index:1}
#wmhud{position:absolute;inset:0;width:100%;height:100%}
#wmplane{position:absolute;left:50%;top:60%;width:170px;margin-left:-85px;filter:drop-shadow(0 8px 10px rgba(0,0,0,.6))}
#wmpad{position:absolute;left:0;right:0;bottom:34px;display:flex;justify-content:center;gap:2px;pointer-events:auto}
#wmpad button{padding:9px 14px;font:600 14px "Roboto Condensed","Arial Narrow",system-ui,sans-serif;letter-spacing:.08em;text-transform:uppercase;color:#fff;cursor:pointer;touch-action:none;user-select:none}
#wmpad button:active{background:#00c2ff;color:#04121f}
.wmcard{width:120px;cursor:pointer;background:#141722;border:1px solid #333a4d;border-radius:8px;overflow:hidden;color:#eaedf4;font:600 11px system-ui,sans-serif}
.wmcard img{width:120px;height:68px;object-fit:cover;display:block}
.wmcard span{display:block;padding:2px 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.wmpop{color:#14161c;font:14px system-ui,sans-serif}
.wmpop img{width:100%;border-radius:6px;margin-top:6px;display:block}
.wm .note{color:var(--dim);font-size:13px}
</style>
<div class=wm><h1>World map of websites</h1><p id=wmn class=note>Loading…</p><div class=wmbox id=wmbox><div id=wmap></div>
<div id=wmtop class=wmglass><b>Flowsearch Flight</b><span class=on id=wmtab1>World map</span><span id=wmtab2>Free flight</span></div>
<div id=wmdep class=wmglass><h2>Departure</h2><h3 id=wmdn>Swiss Alps</h3><p id=wmdp>Switzerland · type a website to change</p><input id=wmfind list=wmlist placeholder="Search a website…" autocomplete=off><datalist id=wmlist></datalist></div>
<button id=wmfly type=button>Fly</button>
<div id=wmcockpit hidden><canvas id=wmhud></canvas>
<svg id=wmplane viewBox="0 0 100 60" aria-hidden=true><path d="M50 8c3 0 5 6 5 14l40 12v6l-40-6-2 14 10 7v4l-13-4-13 4v-4l10-7-2-14-40 6v-6l40-12c0-8 2-14 5-14z" fill="#f4f6fb" stroke="#141722" stroke-width="1.5"/></svg>
<div id=wmpad><button class=wmglass data-k=ArrowLeft>◀</button><button class=wmglass data-k=ArrowUp>Nose down</button><button class=wmglass data-k=ArrowDown>Nose up</button><button class=wmglass data-k=ArrowRight>▶</button><button class=wmglass data-k=s>Thr −</button><button class=wmglass data-k=w>Thr +</button></div></div></div>
<p class=note>Each site sits at the headquarters of the organisation behind it, as <a href="https://www.wikidata.org">Wikidata</a> (CC0) has it. Sites Wikidata does not know are not shown. Satellite pictures: <a href="https://s2maps.eu">Sentinel-2 cloudless by EOX</a> (CC BY 4.0, modified Copernicus Sentinel data 2016). Sharp aerial photos when zoomed in: © GeoBasis-DE (survey offices of the German states), © IGN France, © swisstopo, PNOA © IGN España (CC BY 4.0), basemap.at (CC BY 4.0), USDA NAIP. Elsewhere when zoomed in: Powered by <a href="https://www.esri.com">Esri</a> | Esri, Maxar, Earthstar Geographics, and the GIS User Community. Heights: <a href="https://mapterhorn.com/attribution">Mapterhorn</a>. Names and borders: <a href="https://openfreemap.org">OpenFreeMap</a>, © OpenStreetMap contributors.</p></div>
<script type=module>
const note=document.getElementById('wmn');
try{
const lib=await import('/flowcdn/vendor/maplibre/maplibre-gl.mjs');
const pins=await (await fetch('/worldmap.json')).json();
note.textContent=pins.length.toLocaleString('en')+' websites with pictures. Zoom in to see them.';
// sites at exactly the same spot are spread in a small spiral so each can be clicked
const at={};
for(const p of pins){const k=p.lat.toFixed(3)+','+p.lon.toFixed(3);const n=at[k]=(at[k]||0)+1;
  if(n>1){const a=n*2.4,r=0.004*Math.sqrt(n);p.lat+=r*Math.sin(a);p.lon+=r*Math.cos(a)/Math.max(.2,Math.cos(p.lat*Math.PI/180));}}
// satellite pictures (Sentinel-2 cloudless by EOX) with OpenFreeMap's names and borders on top
const style=await (await fetch('https://tiles.openfreemap.org/styles/dark')).json();
style.sources.sat={type:'raster',tiles:['https://tiles.maps.eox.at/wmts/1.0.0/s2cloudless_3857/default/g/{z}/{y}/{x}.jpg'],tileSize:256,maxzoom:13,
  attribution:'Sentinel-2 cloudless by EOX (CC BY 4.0, modified Copernicus Sentinel data 2016)'};
// sharp aerial photos over it when zoomed in, through Flowsearch's relays: [id, address, west, south, east, north, from zoom, credit]
const aerial=[
  ['us','/api/naip.bin?z={z}&y={y}&x={x}',-125,24.4,-66.9,49.4,12,'USDA NAIP'],
  ['es','/api/aerial?src=es&z={z}&y={y}&x={x}',-9.4,35.9,3.4,43.8,12,'PNOA © Instituto Geográfico Nacional de España (CC BY 4.0)'],
  ['fr','/api/aerial?src=fr&z={z}&y={y}&x={x}',-5.2,41.3,9.6,51.1,12,'© IGN France (Licence Ouverte)'],
  ['at','/api/aerial?src=at&z={z}&y={y}&x={x}',9.5,46.4,17.2,49.0,12,'basemap.at (CC BY 4.0)'],
  ['ch','/api/aerial?src=ch&z={z}&y={y}&x={x}',5.9,45.8,10.5,47.8,12,'© swisstopo']];
for(const [s,w,so,e,n] of [['bavaria',8.97,47.27,13.84,50.57],['lower-saxony',6.65,51.29,11.6,53.9],['mecklenburg',10.59,53.11,14.42,54.69],['hesse',7.77,49.39,10.24,51.66],
  ['rhineland',6.11,48.97,8.51,50.94],['saarland-nrw',5.87,50.32,9.46,52.53],['saxony-anhalt',10.56,50.94,13.19,53.04],['thuringia',9.87,50.2,12.65,51.65],
  ['saxony',11.87,50.17,15.04,51.69],['brandenburg',11.27,51.36,14.77,53.56],['berlin2024',13.09,52.34,13.76,52.68]])
  aerial.push([s,'https://mesh.flowsearch.org/dop/'+s+'/{z}/{x}/{y}.png',w,so,e,n,13,'© GeoBasis-DE, survey offices of the German states']);
for(const [id,url,w,so,e,n,from,credit] of aerial)
  style.sources[id]={type:'raster',tiles:[url.startsWith('/')?location.origin+url:url],tileSize:256,bounds:[w,so,e,n],minzoom:from,maxzoom:18,attribution:credit};
// everywhere else, zoomed in: Esri's pictures, loaded by the visitor's browser
style.sources.esri={type:'raster',tiles:['https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}'],tileSize:256,minzoom:9,maxzoom:18,
  attribution:'Powered by <a href="https://www.esri.com">Esri</a> | Esri, Maxar, Earthstar Geographics, and the GIS User Community'};
style.layers=[{id:'sat',type:'raster',source:'sat'},{id:'esri',type:'raster',source:'esri',minzoom:9},...aerial.map(a=>({id:a[0],type:'raster',source:a[0],minzoom:a[6]})),
  ...style.layers.filter(l=>l.type==='symbol'||(l.type==='line'&&/boundary/.test(l.id)))];
// a globe with air around it, and real mountains (height tiles from Mapterhorn)
style.projection={type:'globe'};
style.sky={'atmosphere-blend':['interpolate',['linear'],['zoom'],0,1,5,.5,8,0]};
style.sources.dem={type:'raster-dem',tiles:['https://tiles.mapterhorn.com/{z}/{x}/{y}.webp'],encoding:'terrarium',tileSize:512,maxzoom:14,
  attribution:'<a href="https://mapterhorn.com/attribution">Mapterhorn</a>'};
const map=new lib.Map({container:'wmap',style,center:[10,35],zoom:1.8,maxPitch:75});
map.addControl(new lib.NavigationControl({visualizePitch:true}));
map.addControl(new lib.FullscreenControl({container:document.getElementById('wmbox')}));
// the departure panel: where the next flight starts
let dep=null;
function depart(p){dep=p;document.getElementById('wmdn').textContent=p.name;document.getElementById('wmdp').textContent=[p.place,p.host].filter(Boolean).join(' · ')}
// mountains only when near: far away they cannot be seen and only cost downloads
let high=false;
map.on('zoom',()=>{const near=map.getZoom()>=8;if(near!==high){high=near;map.setTerrain(near?{source:'dem',exaggeration:1.2}:null)}});
// the globe turns slowly until somebody touches it
let spin=true;
const turn=()=>{if(spin&&map.getZoom()<3){const c=map.getCenter();map.easeTo({center:[c.lng+6,c.lat],duration:2000,easing:t=>t})}};
for(const ev of ['pointerdown','wheel','touchstart','keydown'])document.getElementById('wmap').addEventListener(ev,()=>{if(spin){spin=false;map.stop()}},{passive:true});
map.on('moveend',turn);map.once('load',turn);
// search: type a website or a name, and fly there
const find=document.getElementById('wmfind'),list=document.getElementById('wmlist');
for(const p of pins){const o=document.createElement('option');o.value=p.host;o.label=p.name;list.append(o)}
find.addEventListener('change',()=>{const v=find.value.trim().toLowerCase();if(!v)return;
  const p=pins.find(x=>x.host===v)||pins.find(x=>x.host.includes(v)||x.name.toLowerCase().includes(v));
  if(!p){note.textContent='No website like that on the map.';return}
  spin=false;map.flyTo({center:[p.lon,p.lat],zoom:15,pitch:55,speed:1.4});map.once('moveend',()=>open(p))});
// flight mode: the camera flies; arrows steer and climb, W and S change the speed, Esc lands
const flyBtn=document.getElementById('wmfly'),cockpit=document.getElementById('wmcockpit'),hud=document.getElementById('wmhud'),planeIcon=document.getElementById('wmplane');
const held=new Set();let plane=null,last=0,bank=0;
// the glass cockpit: compass tape on top, speed tape left, height tape right, horizon in the middle
function drawHud(speed,height){
  const w=hud.clientWidth,h=hud.clientHeight,r=devicePixelRatio||1,g=hud.getContext('2d');
  if(hud.width!==Math.round(w*r)||hud.height!==Math.round(h*r)){hud.width=Math.round(w*r);hud.height=Math.round(h*r)}
  g.setTransform(r,0,0,r,0,0);g.clearRect(0,0,w,h);
  g.font='600 14px "Roboto Condensed","Arial Narrow",system-ui,sans-serif';g.textBaseline='middle';g.lineWidth=1.5;
  const box=(x,y,bw,bh)=>{g.fillStyle='rgba(10,18,30,.66)';g.fillRect(x,y,bw,bh)};
  const text=(s,x,y,c,a)=>{g.fillStyle=c||'#fff';g.textAlign=a||'center';g.fillText(s,x,y)};
  const line=(a,b,c,d,col)=>{g.strokeStyle=col||'#fff';g.beginPath();g.moveTo(a,b);g.lineTo(c,d);g.stroke()};
  // compass
  const cx=w/2,cw=Math.min(420,w-40);box(cx-cw/2,56,cw,34);
  for(let d=Math.ceil((plane.heading-40)/5)*5;d<=plane.heading+40;d+=5){const x=cx+(d-plane.heading)*cw/84,v=(d+360)%360;
    line(x,56,x,v%10?61:65);if(v%30===0)text({0:'N',90:'E',180:'S',270:'W'}[v]||v,x,77)}
  box(cx-26,92,52,22);text(String(Math.round(plane.heading)%360).padStart(3,'0')+'°',cx,103,'#00c2ff');line(cx,88,cx,56,'#00c2ff');
  // tapes
  const tape=(x,value,step,label,left)=>{const th=Math.min(260,h*.45),cy=h/2;box(x,cy-th/2,76,th);
    for(let v=Math.ceil((value-step*4)/step)*step;v<=value+step*4;v+=step){const y=cy-(v-value)/step*(th/8);
      if(y<cy-th/2+6||y>cy+th/2-6||v<0)continue;line(left?x+66:x,y,left?x+76:x+10,y);text(v.toLocaleString('en'),x+38,y)}
    box(x-4,cy-14,84,28);g.fillStyle='#000';g.fillRect(x-4,cy-14,84,28);g.strokeStyle='#00c2ff';g.strokeRect(x-4,cy-14,84,28);
    text(Math.round(value).toLocaleString('en'),x+38,cy,'#fff');text(label,x+38,cy-th/2-12,'#00c2ff')};
  const nice=v=>{const p=Math.pow(10,Math.floor(Math.log10(Math.max(10,v/4))));return Math.max(10,Math.round(v/8/p)*p)};
  tape(16,speed,nice(speed),'KM/H',true);tape(w-92,height,nice(height),'ALT M',false);
  // horizon
  const climb=(held.has('ArrowDown')?1:0)-(held.has('ArrowUp')?1:0);
  g.save();g.translate(cx,h*.45);g.rotate(-bank*Math.PI/180);
  for(const [dy,len] of [[-44,26],[0,90],[44,26]]){const y=dy+climb*14;line(-len-34,y,-34,y,'rgba(255,255,255,.75)');line(34,y,len+34,y,'rgba(255,255,255,.75)')}
  g.restore();line(cx-24,h*.45,cx-8,h*.45,'#ffb300');line(cx+8,h*.45,cx+24,h*.45,'#ffb300');line(cx,h*.45-3,cx,h*.45+3,'#ffb300');
  text(plane.lat.toFixed(4)+'   '+plane.lon.toFixed(4),cx,h-92,'#fff');
}
function frame(t){
  if(!plane)return;
  const dt=Math.min(.05,(t-last)/1000||0);last=t;
  const steer=(held.has('ArrowRight')||held.has('d')?1:0)-(held.has('ArrowLeft')||held.has('a')?1:0);
  const climb=(held.has('ArrowDown')?1:0)-(held.has('ArrowUp')?1:0); // like a stick: pull back to go up
  if(held.has('w'))plane.speed=Math.min(420,plane.speed+120*dt);
  if(held.has('s'))plane.speed=Math.max(40,plane.speed-120*dt);
  plane.heading=(plane.heading+steer*40*dt+360)%360;
  plane.zoom=Math.max(10,Math.min(15.5,plane.zoom-climb*.6*dt));
  const mpp=40075016*Math.cos(plane.lat*Math.PI/180)/(512*Math.pow(2,plane.zoom)); // metres a screen pixel stands for
  const go=plane.speed*mpp*dt,h=plane.heading*Math.PI/180;
  plane.lat=Math.max(-84,Math.min(84,plane.lat+go*Math.cos(h)/111320));
  plane.lon+=go*Math.sin(h)/(111320*Math.cos(plane.lat*Math.PI/180));
  map.jumpTo({center:[plane.lon,plane.lat],bearing:plane.heading,pitch:76,zoom:plane.zoom});
  bank+=(steer*28-bank)*Math.min(1,dt*6);planeIcon.style.transform='rotate('+bank.toFixed(1)+'deg)';
  const height=mpp*map.getContainer().clientHeight*1.5*Math.cos(76*Math.PI/180);
  drawHud(Math.round(plane.speed*mpp*3.6),Math.round(height));
  requestAnimationFrame(frame);
}
function takeoff(){
  spin=false;map.stop();
  const c=map.getCenter(),near=map.getZoom()>=8; // from far out: the departure chosen, else the Swiss Alps
  plane={lon:near?c.lng:dep?dep.lon:7.75,lat:near?c.lat:dep?dep.lat:45.9,heading:near?map.getBearing():0,speed:110,zoom:12.2};
  showMode(true);
  map.flying=true;map.keyboard.disable();map.dragPan.disable();map.dragRotate.disable();map.scrollZoom.disable();map.touchZoomRotate.disable();
  for(const m of document.querySelectorAll('.wmcard,.maplibregl-popup'))m.remove();
  flyBtn.blur();last=performance.now();requestAnimationFrame(frame);
}
function showMode(flying){
  cockpit.hidden=!flying;document.getElementById('wmdep').hidden=flying;
  flyBtn.textContent=flying?'End flight':'Fly';flyBtn.classList.toggle('landing',flying);
  document.getElementById('wmtab1').classList.toggle('on',!flying);document.getElementById('wmtab2').classList.toggle('on',flying);
}
function land(){
  plane=null;held.clear();map.flying=false;showMode(false);
  map.keyboard.enable();map.dragPan.enable();map.dragRotate.enable();map.scrollZoom.enable();map.touchZoomRotate.enable();
  map.easeTo({pitch:30,zoom:10});
}
flyBtn.addEventListener('click',()=>plane?land():takeoff());
const keyName=e=>e.key.length===1?e.key.toLowerCase():e.key;
addEventListener('keydown',e=>{if(!plane)return;const k=keyName(e);if(k==='Escape'){land();return}
  if(k.startsWith('Arrow')||'wasd'.includes(k)){held.add(k);e.preventDefault()}});
addEventListener('keyup',e=>held.delete(keyName(e)));
addEventListener('blur',()=>held.clear());
for(const b of document.querySelectorAll('#wmpad button')){
  b.addEventListener('pointerdown',e=>{e.preventDefault();b.setPointerCapture(e.pointerId);held.add(b.dataset.k)});
  for(const ev of ['pointerup','pointercancel'])b.addEventListener(ev,()=>held.delete(b.dataset.k));
}
const el=(tag,text)=>{const e=document.createElement(tag);if(text)e.textContent=text;return e};
function open(p){
  depart(p);
  const d=el('div');d.className='wmpop';
  d.append(el('b',p.name),el('div',[p.place,p.pages+(p.pages===1?' picture':' pictures')].filter(Boolean).join(' · ')));
  for(const s of p.shots.slice(0,3)){const i=el('img');i.src=s;i.alt='';i.loading='lazy';d.append(i)}
  const a=el('a',p.host);a.href='/site/'+encodeURIComponent(p.host);d.append(a);
  new lib.Popup({maxWidth:'280px'}).setLngLat([p.lon,p.lat]).setDOMContent(d).addTo(map);
}
map.on('load',()=>{
  map.addSource('sites',{type:'geojson',cluster:true,clusterRadius:40,clusterMaxZoom:9,data:{type:'FeatureCollection',
    features:pins.map((p,i)=>({type:'Feature',geometry:{type:'Point',coordinates:[p.lon,p.lat]},properties:{i}}))}});
  map.addLayer({id:'cl',type:'circle',source:'sites',filter:['has','point_count'],paint:{'circle-color':'#6d8bff','circle-opacity':.85,'circle-radius':['step',['get','point_count'],12,10,17,50,23,200,30]}});
  map.addLayer({id:'cln',type:'symbol',source:'sites',filter:['has','point_count'],layout:{'text-field':['get','point_count_abbreviated'],'text-font':['Noto Sans Regular'],'text-size':12},paint:{'text-color':'#fff'}});
  map.addLayer({id:'pt',type:'circle',source:'sites',filter:['!',['has','point_count']],paint:{'circle-color':'#ffb454','circle-radius':6,'circle-stroke-width':1.5,'circle-stroke-color':'#111'}});
  map.on('click','cl',async e=>{const f=e.features[0];const z=await map.getSource('sites').getClusterExpansionZoom(f.properties.cluster_id);map.easeTo({center:f.geometry.coordinates,zoom:z})});
  map.on('click','pt',e=>open(pins[e.features[0].properties.i]));
  // picture cards once zoomed in, at most 30 at a time
  const cards=new Map();
  function draw(){
    const want=new Set();
    if(map.getZoom()>=7&&!map.flying){const b=map.getBounds();
      for(let i=0;i<pins.length&&want.size<30;i++){if(b.contains([pins[i].lon,pins[i].lat]))want.add(i)}}
    for(const [i,m] of cards){if(!want.has(i)){m.remove();cards.delete(i)}}
    for(const i of want){if(cards.has(i))continue;const p=pins[i];
      const c=el('div');c.className='wmcard';const img=el('img');img.src=p.shots[0];img.alt='';c.append(img,el('span',p.name));
      c.addEventListener('click',ev=>{ev.stopPropagation();open(p)});
      cards.set(i,new lib.Marker({element:c,anchor:'bottom',offset:[0,-8]}).setLngLat([p.lon,p.lat]).addTo(map))}
  }
  map.on('moveend',draw);draw();
});
}catch(e){note.textContent='The map could not be loaded.';console.warn(e)}
</script>`

func init() {
	http.HandleFunc("/worldmap", worldmapPage)
	http.HandleFunc("/worldmap.json", worldmapData)
}
