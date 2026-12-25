package main

// /worldmap: the websites we have screenshots of, on a globe at their headquarters (atlas.json, made by cmd/atlaspins from
// Wikidata, CC0). Far out the globe is NASA's Blue Marble with the clouds of /api/clouds; closer come satellite and aerial photos.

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
.wm .note{color:var(--dim);font-size:13px}
.wmbox{position:relative;height:84vh;min-height:480px;overflow:hidden;background:#000;color:#eee;font:14px system-ui,sans-serif}
.wmbox [hidden]{display:none!important}
#wmap{position:absolute;inset:0;background-color:#000;
  background-image:radial-gradient(.6px .6px at 40px 70px,#999,transparent),radial-gradient(.5px .5px at 210px 190px,#777,transparent),radial-gradient(.8px .8px at 330px 40px,#bbb,transparent),radial-gradient(.5px .5px at 120px 310px,#666,transparent),radial-gradient(.6px .6px at 390px 260px,#888,transparent);
  background-size:437px 383px}
#wmfind{position:absolute;z-index:2;top:12px;left:12px;width:250px;max-width:calc(100% - 24px);box-sizing:border-box;padding:9px 12px;border:0;border-radius:6px;background:rgba(0,0,0,.6);color:#eee;font:14px system-ui,sans-serif}
#wminfo{position:absolute;z-index:2;top:12px;right:12px;width:270px;max-height:calc(100% - 70px);overflow:auto;padding:12px;box-sizing:border-box;border-radius:6px;background:rgba(0,0,0,.72)}
#wminfo h3{margin:0 24px 4px 0;font-size:17px}
#wminfo p{margin:2px 0;color:#bbb;font-size:13px}
#wminfo img{display:block;width:100%;margin-top:8px}
#wminfo a{color:#9cc3ff}
#wminfo button{position:absolute;top:8px;right:8px;background:none;border:0;color:#bbb;cursor:pointer}
.wmcard{width:110px;cursor:pointer;background:rgba(0,0,0,.75);color:#eee;font:11px system-ui,sans-serif}
.wmcard img{width:110px;height:62px;object-fit:cover;display:block}
.wmcard span{display:block;padding:2px 5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:700px){#wminfo{top:auto;bottom:40px;left:12px;width:auto;max-height:42%}}
</style>
<div class=wm><h1>World map of websites</h1><p id=wmn class=note>Loading…</p><div class=wmbox id=wmbox><div id=wmap></div>
<input id=wmfind list=wmlist placeholder="Search a website…" autocomplete=off><datalist id=wmlist></datalist>
<div id=wminfo hidden></div></div>
<p class=note>Each site sits at the headquarters of the organisation behind it, as <a href="https://www.wikidata.org">Wikidata</a> (CC0) has it. Sites Wikidata does not know are not shown. The Earth from far out: <a href="https://science.nasa.gov/earth/earth-observatory/blue-marble-next-generation/">NASA Blue Marble</a> and, at night, Black Marble, via GIBS; satellite orbits from <a href="https://celestrak.org">CelesTrak</a>; clouds drawn from forecasts by MET Norway (CC BY 4.0). Closer: <a href="https://s2maps.eu">Sentinel-2 cloudless by EOX</a> (CC BY 4.0, modified Copernicus Sentinel data 2016). Sharp aerial photos: © GeoBasis-DE (survey offices of the German states), © IGN France, © swisstopo, PNOA © IGN España (CC BY 4.0), basemap.at (CC BY 4.0), USDA NAIP. Elsewhere when zoomed in: Powered by <a href="https://www.esri.com">Esri</a> | Esri, Maxar, Earthstar Geographics, and the GIS User Community. Heights: <a href="https://mapterhorn.com/attribution">Mapterhorn</a>. Photo-real 3D: city scans, each named with its owner while shown. Names and borders: <a href="https://openfreemap.org">OpenFreeMap</a>, © OpenStreetMap contributors.</p></div>
<script type=importmap>{"imports":{"three":"/meshlib/vendor/three.module.js"}}</script>
<script type=module>
const note=document.getElementById('wmn');
try{
const lib=await import('/flowcdn/vendor/maplibre/maplibre-gl.mjs');
const pins=await (await fetch('/worldmap.json')).json();
note.textContent=pins.length.toLocaleString('en')+' websites with pictures.';
// sites at exactly the same spot are spread in a small spiral so each can be clicked
const at={};
for(const p of pins){const k=p.lat.toFixed(3)+','+p.lon.toFixed(3);const n=at[k]=(at[k]||0)+1;
  if(n>1){const a=n*2.4,r=0.004*Math.sqrt(n);p.lat+=r*Math.sin(a);p.lon+=r*Math.cos(a)/Math.max(.2,Math.cos(p.lat*Math.PI/180));}}
const style=await (await fetch('https://tiles.openfreemap.org/styles/dark')).json();
style.sources.sat={type:'raster',tiles:['https://tiles.maps.eox.at/wmts/1.0.0/s2cloudless_3857/default/g/{z}/{y}/{x}.jpg'],tileSize:256,maxzoom:13,
  attribution:'Sentinel-2 cloudless by EOX (CC BY 4.0, modified Copernicus Sentinel data 2016)'};
// the Earth as seen from space, with the sea floor showing through the water
style.sources.marble={type:'raster',tiles:['https://gibs.earthdata.nasa.gov/wmts/epsg3857/best/BlueMarble_ShadedRelief_Bathymetry/default/GoogleMapsCompatible_Level8/{z}/{y}/{x}.jpeg'],tileSize:256,maxzoom:8,
  attribution:'NASA Blue Marble'};
// sharp aerial photos when zoomed in, through Flowsearch's relays: [id, address, west, south, east, north, from zoom, credit]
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
// clouds: our grey picture of the whole world (white = cloud), turned into see-through map tiles
let sky;
const skyPicture=()=>sky||(sky=fetch('/api/clouds').then(r=>{if(!r.ok)throw new Error(r.status);return r.blob()}).then(createImageBitmap));
lib.addProtocol('cloud',async p=>{
  const [z,y,x]=p.url.slice('cloud://'.length).split('/').map(Number),img=await skyPicture(),n=2**z,size=256;
  const c=new OffscreenCanvas(size,size),g=c.getContext('2d');
  for(let row=0;row<size;row++){const lat=Math.atan(Math.sinh(Math.PI*(1-2*(y+(row+.5)/size)/n)))*180/Math.PI;
    g.drawImage(img,x/n*img.width,Math.min(img.height-1,(90-lat)/180*img.height),img.width/n,1,0,row,size,1)}
  const d=g.getImageData(0,0,size,size),a=d.data;
  for(let i=0;i<a.length;i+=4){a[i+3]=a[i];a[i]=a[i+1]=a[i+2]=255}
  g.putImageData(d,0,0);
  return {data:await (await c.convertToBlob()).arrayBuffer()}});
style.sources.clouds={type:'raster',tiles:['cloud://{z}/{y}/{x}'],tileSize:256,maxzoom:3};
const fade=(a,b,v)=>['interpolate',['linear'],['zoom'],a,v,b,0];
// where the sun stands right now, and how far the Earth has turned
const rad=Math.PI/180,days=t=>t/864e5+2440587.5-2451545,gmst=t=>(280.46061837+360.98564736629*days(t))%360;
function sunAt(t){const d=days(t),g=(357.529+.98560028*d)*rad,L=(280.459+.98564736*d+1.915*Math.sin(g)+.02*Math.sin(2*g))*rad,e=23.439*rad;
  return {lat:Math.asin(Math.sin(e)*Math.sin(L)),lon:Math.atan2(Math.cos(e)*Math.sin(L),Math.cos(L))-gmst(t)*rad}}
// the night side: NASA's picture of the city lights, see-through where the sun shines
const sun=sunAt(Date.now());
lib.addProtocol('night',async(p,stop)=>{
  const [z,y,x]=p.url.slice('night://'.length).split('/').map(Number),n=2**z,size=256;
  const r=await fetch('https://gibs.earthdata.nasa.gov/wmts/epsg3857/best/VIIRS_Black_Marble/default/2016-01-01/GoogleMapsCompatible_Level8/'+z+'/'+y+'/'+x+'.png',{signal:stop.signal});
  if(!r.ok)throw new Error(r.status);
  const c=new OffscreenCanvas(size,size),g=c.getContext('2d');g.drawImage(await createImageBitmap(await r.blob()),0,0,size,size);
  const d=g.getImageData(0,0,size,size),a=d.data;
  for(let row=0,i=3;row<size;row++){const lat=Math.atan(Math.sinh(Math.PI*(1-2*(y+(row+.5)/size)/n)));
    const s=Math.sin(lat)*Math.sin(sun.lat),k=Math.cos(lat)*Math.cos(sun.lat);
    for(let col=0;col<size;col++,i+=4){const lon=((x+(col+.5)/size)/n*360-180)*rad,up=s+k*Math.cos(lon-sun.lon);
      a[i]=Math.max(0,Math.min(1,(.1-up)/.25))*238}}
  g.putImageData(d,0,0);
  return {data:await (await c.convertToBlob()).arrayBuffer()}});
style.sources.night={type:'raster',tiles:['night://{z}/{y}/{x}'],tileSize:256,maxzoom:5,attribution:'NASA Black Marble'};
// names and borders only once close: from the sky there are none
const names=style.layers.filter(l=>l.type==='symbol'||(l.type==='line'&&/boundary/.test(l.id)));
for(const l of names)l.minzoom=Math.max(l.minzoom||0,6);
style.layers=[{id:'sat',type:'raster',source:'sat'},
  {id:'marble',type:'raster',source:'marble',maxzoom:8,paint:{'raster-opacity':fade(5,7.5,1)}},
  {id:'esri',type:'raster',source:'esri',minzoom:9},...aerial.map(a=>({id:a[0],type:'raster',source:a[0],minzoom:a[6]})),
  {id:'clouds',type:'raster',source:'clouds',maxzoom:7,paint:{'raster-opacity':fade(3,6.5,.85)}},
  {id:'night',type:'raster',source:'night',maxzoom:7,paint:{'raster-opacity':fade(4,6.5,1)}},
  ...names];
// a globe with its thin blue edge of air, and real mountains (height tiles from Mapterhorn)
style.projection={type:'globe'};
style.sky={'atmosphere-blend':['interpolate',['linear'],['zoom'],0,.8,5,.5,8,0]};
style.sources.dem={type:'raster-dem',tiles:['https://tiles.mapterhorn.com/{z}/{x}/{y}.webp'],encoding:'terrarium',tileSize:512,maxzoom:14,
  attribution:'<a href="https://mapterhorn.com/attribution">Mapterhorn</a>'};
const map=new lib.Map({container:'wmap',style,center:[10,35],zoom:1.8,maxPitch:75,attributionControl:{compact:true}});
map.addControl(new lib.NavigationControl({visualizePitch:true}),'bottom-left');
map.addControl(new lib.FullscreenControl({container:document.getElementById('wmbox')}),'bottom-left');
// mountains only when near: far away they cannot be seen and only cost downloads
let high=false;
map.on('zoom',()=>{const near=map.getZoom()>=8;if(near!==high){high=near;map.setTerrain(near?{source:'dem',exaggeration:1}:null)}});
// photo-real 3D: the city scans of the Mesh Atlas, drawn when zoomed in on one (the loader is fetched only then)
let scans,showing=null;
const scanNote=el0();
function el0(){const e=document.createElement('div');e.style.cssText='position:absolute;z-index:2;left:50%;transform:translateX(-50%);bottom:10px;max-width:70%;padding:4px 10px;border-radius:6px;background:rgba(0,0,0,.65);font-size:12px;pointer-events:none';e.hidden=true;document.getElementById('wmbox').append(e);return e}
const big=s=>s.e[1][0]-s.e[0][0]>.04||s.e[1][1]-s.e[0][1]>.04;
const inside=(s,c,pad)=>{const [[a,b],[x,y]]=s.e,px=(x-a)*pad,py=(y-b)*pad;return c.lng>=a-px&&c.lng<=x+px&&c.lat>=b-py&&c.lat<=y+py};
const loadScans=()=>scans||(scans=(async()=>{
  const [{EarthMesh},a,b]=await Promise.all([import('/meshlib/meshlayer.js'),fetch('/meshlib/sources.json').then(r=>r.json()),fetch('/meshlib/scans.json').then(r=>r.json())]);
  EarthMesh.attach(map,lib);
  EarthMesh.onStatus=t=>{scanNote.textContent=t&&showing?t+' · 3D scan by '+showing.o:t;scanNote.hidden=!t};
  // our own chosen sources first, then the rest by how often they were looked at; the atlas's own models are served from here
  for(const s of a)s.u=(s.u||'').replace('https://mesh.flowsearch.org/',location.origin+'/meshlib/').replace('http://localhost','https://localhost');
  const all=[...a.filter(s=>(s.type!=='3dt'||s.at)&&s.type!=='surface'&&s.type!=='lod2').map(s=>({...s,rank:1e12})),...b.map(s=>({...s,rank:s.v||0}))]
    .filter(s=>s.u&&s.u.startsWith('https://')&&Array.isArray(s.e)&&Array.isArray(s.e[0])&&Math.abs(s.e[0][0])<=180&&Math.abs(s.e[0][1])<=90);
  return {EarthMesh,all}})());
async function scanSync(){
  const z=map.getZoom();
  if(z<12){if(showing){showing=null;(await scans).EarthMesh.hide()}return}
  const {EarthMesh,all}=await loadScans(),c=map.getCenter(),least=s=>s.minZoom||(big(s)?12:15);
  if(showing&&inside(showing,c,.5)&&map.getZoom()>=least(showing)-1)return;
  let best=null;
  for(const s of all)if(map.getZoom()>=least(s)&&inside(s,c,0)&&(!best||s.rank>best.rank))best=s;
  if(!best){if(showing){showing=null;EarthMesh.hide()}return}
  showing=best;EarthMesh.show(best.t,best.u.replace(/\/+$/,''),best,{lon:c.lng,lat:c.lat})}
map.on('moveend',()=>scanSync().catch(console.warn));
// the globe turns slowly until somebody touches it
let spin=true;
const turn=()=>{if(spin&&map.getZoom()<3){const c=map.getCenter();map.easeTo({center:[c.lng+2,c.lat],duration:2000,easing:t=>t})}};
for(const ev of ['pointerdown','wheel','touchstart','keydown'])document.getElementById('wmap').addEventListener(ev,()=>{if(spin){spin=false;map.stop()}},{passive:true});
map.on('moveend',turn);map.once('load',turn);
const el=(tag,text)=>{const e=document.createElement(tag);if(text)e.textContent=text;return e};
const info=document.getElementById('wminfo');
function open(p){
  info.hidden=false;
  const x=el('button','✕');x.type='button';x.onclick=()=>{info.hidden=true};
  const a=el('a',p.host);a.href='/site/'+encodeURIComponent(p.host);
  info.replaceChildren(x,el('h3',p.name),a,el('p',[p.place,p.pages+(p.pages===1?' picture':' pictures')].filter(Boolean).join(' · ')));
  for(const s of p.shots.slice(0,3)){const i=el('img');i.src=s;i.alt='';i.loading='lazy';info.append(i)}
}
// search: type a website or a name, and go there
const find=document.getElementById('wmfind'),list=document.getElementById('wmlist');
for(const p of pins){const o=el('option');o.value=p.host;o.label=p.name;list.append(o)}
find.addEventListener('change',()=>{const v=find.value.trim().toLowerCase();if(!v)return;
  const p=pins.find(x=>x.host===v)||pins.find(x=>x.host.includes(v)||x.name.toLowerCase().includes(v));
  if(!p){note.textContent='No website like that on the map.';return}
  spin=false;open(p);map.flyTo({center:[p.lon,p.lat],zoom:15,pitch:55,speed:1.4})});
// satellites: their real orbits from CelesTrak, drawn over the globe at their height (worked out simply, good to some km)
async function satellites(){
  const list=await (await fetch('/api/satellites')).json();
  const box=map.getContainer(),cv=el('canvas');cv.style.cssText='position:absolute;inset:0;width:100%;height:100%;pointer-events:none';box.append(cv);
  const g=cv.getContext('2d');let drawn=[];
  const where=(s,t)=>{const [name,epoch,inc,node,peri,anom,turns,ecc]=s,n=turns*2*Math.PI/86400,a=Math.cbrt(398600.4418/(n*n)),dt=(t-epoch)/1000,i=inc*rad;
    const M=anom*rad+n*dt,u=peri*rad+M+2*ecc*Math.sin(M),O=node*rad-1.5*n*.00108263*(6378.14/a)**2*Math.cos(i)*dt;
    const X=Math.cos(O)*Math.cos(u)-Math.sin(O)*Math.sin(u)*Math.cos(i),Y=Math.sin(O)*Math.cos(u)+Math.cos(O)*Math.sin(u)*Math.cos(i),Z=Math.sin(u)*Math.sin(i);
    const lon=Math.atan2(Y,X)/rad-gmst(t);
    return {name,lat:Math.asin(Z)/rad,lon:((lon+540)%360+360)%360-180,h:a*(1-ecc*Math.cos(M))-6378}};
  function frame(){
    const w=box.clientWidth,h=box.clientHeight,r=devicePixelRatio||1;
    if(cv.width!==Math.round(w*r)||cv.height!==Math.round(h*r)){cv.width=Math.round(w*r);cv.height=Math.round(h*r)}
    g.setTransform(r,0,0,r,0,0);g.clearRect(0,0,w,h);drawn=[];
    if(map.getZoom()<4&&map.getPitch()<5){
      const t=Date.now(),c=map.getCenter(),mid=map.project(c);
      g.font='11px system-ui,sans-serif';
      for(const s of list){const q=where(s,t),k=1+q.h/6371;
        const cos=Math.sin(q.lat*rad)*Math.sin(c.lat*rad)+Math.cos(q.lat*rad)*Math.cos(c.lat*rad)*Math.cos((q.lon-c.lng)*rad);
        if(cos<0&&Math.sqrt(1-cos*cos)*k<1.02)continue; // behind the Earth
        const p=map.project([q.lon,q.lat]),x=mid.x+(p.x-mid.x)*k,y=mid.y+(p.y-mid.y)*k,iss=q.name.startsWith('ISS (');
        drawn.push({x,y,q});
        g.fillStyle=iss?'#7df3ff':'rgba(255,255,255,.85)';g.fillRect(x-1.5,y-1.5,iss?5:3,iss?5:3);
        if(iss)g.fillText('ISS',x+7,y+3);
      }
    }
    requestAnimationFrame(frame);
  }
  frame();
  map.on('click',e=>{const hit=drawn.find(d=>Math.hypot(d.x-e.point.x,d.y-e.point.y)<8);if(!hit)return;
    info.hidden=false;const x=el('button','✕');x.type='button';x.onclick=()=>{info.hidden=true};
    info.replaceChildren(x,el('h3',hit.q.name),el('p','Satellite, '+Math.round(hit.q.h).toLocaleString('en')+' km up'),el('p','over '+hit.q.lat.toFixed(2)+', '+hit.q.lon.toFixed(2)))});
}
map.once('load',()=>satellites().catch(console.warn));
map.on('load',()=>{
  map.addSource('sites',{type:'geojson',cluster:true,clusterRadius:40,clusterMaxZoom:9,data:{type:'FeatureCollection',
    features:pins.map((p,i)=>({type:'Feature',geometry:{type:'Point',coordinates:[p.lon,p.lat]},properties:{i}}))}});
  // small quiet dots, like lights seen from far up
  map.addLayer({id:'cl',type:'circle',source:'sites',filter:['has','point_count'],paint:{'circle-color':'#ffd9a0','circle-opacity':.8,'circle-radius':['step',['get','point_count'],3,10,4.5,50,6,200,8]}});
  map.addLayer({id:'pt',type:'circle',source:'sites',filter:['!',['has','point_count']],paint:{'circle-color':'#ffd9a0','circle-radius':2.5,'circle-opacity':.9}});
  map.on('click','cl',async e=>{const f=e.features[0];const z=await map.getSource('sites').getClusterExpansionZoom(f.properties.cluster_id);map.easeTo({center:f.geometry.coordinates,zoom:z})});
  map.on('click','pt',e=>open(pins[e.features[0].properties.i]));
  // picture cards once zoomed in, at most 30 at a time
  const cards=new Map();
  function draw(){
    const want=new Set();
    if(map.getZoom()>=7){const b=map.getBounds();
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
</script>` + ""

func init() {
	http.HandleFunc("/worldmap", worldmapPage)
	http.HandleFunc("/worldmap.json", worldmapData)
}
