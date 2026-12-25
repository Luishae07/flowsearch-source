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
.wm{max-width:1200px;margin:0 auto;padding:12px 16px}
.wm h1{margin:6px 0}
#wmap{height:75vh;border-radius:14px;overflow:hidden;background-color:#05070d;
  background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(1px 1px at 90px 160px,#cfd8ff,transparent),radial-gradient(1.5px 1.5px at 170px 60px,#fff,transparent),radial-gradient(1px 1px at 230px 200px,#aab6e8,transparent),radial-gradient(1px 1px at 130px 250px,#fff,transparent);
  background-size:260px 280px}
.wmbox{position:relative}
#wmfly{margin:0 0 10px;padding:9px 18px;border:0;border-radius:10px;background:#6d8bff;color:#fff;font:600 15px system-ui,sans-serif;cursor:pointer}
#wmcockpit{position:absolute;inset:0;pointer-events:none}
#wmhud{position:absolute;top:10px;left:10px;padding:8px 12px;border-radius:10px;background:rgba(5,8,14,.72);color:#8ef7b0;font:13px/1.5 ui-monospace,monospace;white-space:pre}
#wmplane{position:absolute;left:50%;bottom:16%;width:150px;margin-left:-75px;filter:drop-shadow(0 6px 8px rgba(0,0,0,.6))}
#wmpad{position:absolute;left:0;right:0;bottom:30px;display:flex;justify-content:center;gap:6px;pointer-events:auto}
#wmpad button{padding:10px 12px;border:1px solid #333a4d;border-radius:10px;background:rgba(20,23,34,.85);color:#eaedf4;font:600 13px system-ui,sans-serif;touch-action:none;user-select:none}
#wmfind{width:100%;box-sizing:border-box;margin:0 0 10px;padding:10px 14px;border-radius:10px;border:1px solid #333a4d;background:#141722;color:#eaedf4;font:15px system-ui,sans-serif}
.wmcard{width:120px;cursor:pointer;background:#141722;border:1px solid #333a4d;border-radius:8px;overflow:hidden;color:#eaedf4;font:600 11px system-ui,sans-serif}
.wmcard img{width:120px;height:68px;object-fit:cover;display:block}
.wmcard span{display:block;padding:2px 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.wmpop{color:#14161c;font:14px system-ui,sans-serif}
.wmpop img{width:100%;border-radius:6px;margin-top:6px;display:block}
.wm .note{color:var(--dim);font-size:13px}
</style>
<div class=wm><h1>World map of websites</h1><p id=wmn class=note>Loading…</p><input id=wmfind list=wmlist placeholder="Fly to a website… (apple.com, mozilla.org)" autocomplete=off><datalist id=wmlist></datalist><button id=wmfly type=button>✈️ Fly</button><div class=wmbox><div id=wmap></div>
<div id=wmcockpit hidden><div id=wmhud></div>
<svg id=wmplane viewBox="0 0 100 60" aria-hidden=true><path d="M50 8c3 0 5 6 5 14l40 12v6l-40-6-2 14 10 7v4l-13-4-13 4v-4l10-7-2-14-40 6v-6l40-12c0-8 2-14 5-14z" fill="#f4f6fb" stroke="#141722" stroke-width="1.5"/></svg>
<div id=wmpad><button data-k=ArrowLeft>◀</button><button data-k=ArrowUp>▼ nose</button><button data-k=ArrowDown>▲ nose</button><button data-k=ArrowRight>▶</button><button data-k=s>slower</button><button data-k=w>faster</button></div></div></div>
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
map.addControl(new lib.FullscreenControl());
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
  hud.textContent='HDG '+String(Math.round(plane.heading)).padStart(3,'0')+'°\nSPD '+Math.round(plane.speed*mpp*3.6).toLocaleString('en')+' km/h\nALT '+Math.round(height).toLocaleString('en')+' m\n'+plane.lat.toFixed(3)+', '+plane.lon.toFixed(3);
  requestAnimationFrame(frame);
}
function takeoff(){
  spin=false;map.stop();
  const c=map.getCenter(),near=map.getZoom()>=8; // from far out, start over the Swiss Alps
  plane={lon:near?c.lng:7.75,lat:near?c.lat:45.9,heading:near?map.getBearing():0,speed:110,zoom:12.2};
  map.flying=true;map.keyboard.disable();map.dragPan.disable();map.dragRotate.disable();map.scrollZoom.disable();map.touchZoomRotate.disable();
  for(const m of document.querySelectorAll('.wmcard,.maplibregl-popup'))m.remove();
  cockpit.hidden=false;flyBtn.textContent='🛬 Land';flyBtn.blur();last=performance.now();requestAnimationFrame(frame);
}
function land(){
  plane=null;held.clear();map.flying=false;cockpit.hidden=true;flyBtn.textContent='✈️ Fly';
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
