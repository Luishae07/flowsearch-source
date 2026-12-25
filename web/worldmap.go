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
.wmbox{position:relative;height:84vh;min-height:480px;overflow:hidden;background:#05070d;color:#fff;font-family:system-ui,sans-serif;border-radius:22px;border:1px solid rgba(120,160,255,.45);box-shadow:0 0 34px rgba(90,120,255,.45),0 0 90px rgba(150,80,255,.22)}
.wmbox [hidden]{display:none!important}
#wmap{position:absolute;inset:0;background-color:#05070d;
  background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(1px 1px at 90px 160px,#cfd8ff,transparent),radial-gradient(1.5px 1.5px at 170px 60px,#fff,transparent),radial-gradient(1px 1px at 230px 200px,#aab6e8,transparent),radial-gradient(1px 1px at 130px 250px,#fff,transparent);
  background-size:260px 280px}
.wmglass{position:absolute;z-index:2;background:rgba(16,20,40,.66);backdrop-filter:blur(14px);border:1px solid rgba(130,165,255,.4);border-radius:18px;box-shadow:0 0 22px rgba(90,130,255,.35),inset 0 0 18px rgba(120,150,255,.08)}
#wmtop{top:14px;left:16px;right:16px;display:flex;align-items:center;gap:16px;height:48px;padding:0 20px;font-size:14px}
#wmtop a{color:#b9c8ff;text-decoration:none}
#wmtop b{font-size:17px;text-shadow:0 0 12px rgba(150,180,255,.9)}
#wmtop span{margin-left:auto;opacity:.7;white-space:nowrap;overflow:hidden}
#wmbar{left:50%;transform:translateX(-50%);bottom:16px;display:flex;gap:8px;padding:8px;border-radius:999px;white-space:nowrap}
#wmbar button{background:rgba(255,255,255,.07);border:0;border-radius:999px;color:#fff;padding:10px 18px;font:600 14px system-ui,sans-serif;cursor:pointer;transition:box-shadow .2s,background .2s}
#wmbar button:hover{background:rgba(255,255,255,.16);box-shadow:0 0 16px rgba(130,170,255,.8)}
#wmbar #wmgo{background:linear-gradient(90deg,#3d8bff,#a066ff);padding:10px 30px;box-shadow:0 0 20px rgba(120,110,255,.85)}
#wmbar #wmgo:hover{box-shadow:0 0 32px rgba(150,130,255,1)}
#wmbar #wmgo:disabled{opacity:.4;box-shadow:none;cursor:default}
.wmpanel{top:76px;width:290px;max-width:calc(100% - 32px)}
.wmpanel h2{display:flex;justify-content:flex-end;margin:0;padding:0;font-size:0}
.wmpanel h2 button{background:none;border:0;color:#b9c8ff;font-size:16px;cursor:pointer;padding:10px 14px 0}
#wmsearch{left:16px;border-radius:999px}
#wmsearch h2{display:none}
#wmfind{width:100%;box-sizing:border-box;padding:12px 18px;border:0;border-radius:999px;background:transparent;color:#fff;font:15px system-ui,sans-serif;outline:0}
#wmsearch:focus-within{box-shadow:0 0 30px rgba(130,160,255,.85)}
#wminfo{right:16px;max-height:calc(100% - 170px);overflow:auto}
#wminfo h3{margin:4px 16px 2px;font-size:22px;text-shadow:0 0 14px rgba(150,180,255,.8)}
#wminfo p{margin:2px 16px;font-size:13px;opacity:.75}
#wminfo img{display:block;width:calc(100% - 32px);margin:10px 16px;border-radius:12px;box-shadow:0 0 16px rgba(100,140,255,.45)}
.wmbox .maplibregl-ctrl-bottom-left,.wmbox .maplibregl-ctrl-bottom-right{bottom:74px}
@media(max-width:700px){#wminfo{top:auto;bottom:84px;max-height:42%}#wmtop span{display:none}#wmbar #wmgo{padding:10px 18px}}
.wmcard{width:120px;cursor:pointer;background:#141722;border:1px solid #333a4d;border-radius:8px;overflow:hidden;color:#eaedf4;font:600 11px system-ui,sans-serif}
.wmcard img{width:120px;height:68px;object-fit:cover;display:block}
.wmcard span{display:block;padding:2px 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.wmpop{color:#14161c;font:14px system-ui,sans-serif}
.wmpop img{width:100%;border-radius:6px;margin-top:6px;display:block}
.wm .note{color:var(--dim);font-size:13px}
</style>
<div class=wm><h1>World map of websites</h1><div class=wmbox id=wmbox><div id=wmap></div>
<div id=wmtop class=wmglass><a href="/">‹ Flowsearch</a><b>World map</b><span id=wmn>Loading…</span></div>
<div id=wmsearch class="wmglass wmpanel"><h2>Website</h2><input id=wmfind list=wmlist placeholder="Search a website…" autocomplete=off><datalist id=wmlist></datalist></div>
<div id=wminfo class="wmglass wmpanel" hidden></div>
<div id=wmbar class=wmglass><button id=wmhome type=button>Globe view</button><button id=wmrandom type=button>Random</button><button id=wmgo type=button disabled>Visit ▸</button></div></div>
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
map.addControl(new lib.NavigationControl({visualizePitch:true}),'bottom-left');
map.addControl(new lib.FullscreenControl({container:document.getElementById('wmbox')}),'bottom-left');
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
const goTo=p=>{spin=false;open(p);map.flyTo({center:[p.lon,p.lat],zoom:15,pitch:55,speed:1.4})};
find.addEventListener('change',()=>{const v=find.value.trim().toLowerCase();if(!v)return;
  const p=pins.find(x=>x.host===v)||pins.find(x=>x.host.includes(v)||x.name.toLowerCase().includes(v));
  if(!p){note.textContent='No website like that on the map.';return}
  goTo(p)});
const el=(tag,text)=>{const e=document.createElement(tag);if(text)e.textContent=text;return e};
// the panel on the right shows the chosen website; the big button opens its page
const info=document.getElementById('wminfo'),visit=document.getElementById('wmgo');
let chosen=null;
function open(p){
  chosen=p;visit.disabled=false;info.hidden=false;
  const head=el('h2','Information'),x=el('button','✕');x.type='button';x.onclick=()=>{info.hidden=true;chosen=null;visit.disabled=true};head.append(x);
  info.replaceChildren(head,el('h3',p.name),el('p',p.host),el('p',[p.place,p.pages+(p.pages===1?' picture':' pictures')].filter(Boolean).join(' · ')),el('p',p.lat.toFixed(4)+', '+p.lon.toFixed(4)));
  for(const s of p.shots.slice(0,3)){const i=el('img');i.src=s;i.alt='';i.loading='lazy';info.append(i)}
}
visit.onclick=()=>{if(chosen)location.href='/site/'+encodeURIComponent(chosen.host)};
document.getElementById('wmrandom').onclick=()=>{if(pins.length)goTo(pins[Math.floor(Math.random()*pins.length)])};
document.getElementById('wmhome').onclick=()=>{spin=false;map.flyTo({center:[10,35],zoom:1.8,pitch:0,bearing:0})};
map.on('load',()=>{
  map.addSource('sites',{type:'geojson',cluster:true,clusterRadius:40,clusterMaxZoom:9,data:{type:'FeatureCollection',
    features:pins.map((p,i)=>({type:'Feature',geometry:{type:'Point',coordinates:[p.lon,p.lat]},properties:{i}}))}});
  // a soft light under every dot and group
  map.addLayer({id:'glow',type:'circle',source:'sites',paint:{'circle-color':['case',['has','point_count'],'#7c6bff','#ffb454'],'circle-blur':1,'circle-opacity':.75,
    'circle-radius':['case',['has','point_count'],['step',['get','point_count'],24,10,32,50,42,200,54],16]}});
  map.addLayer({id:'cl',type:'circle',source:'sites',filter:['has','point_count'],paint:{'circle-color':'#6d8bff','circle-opacity':.85,'circle-radius':['step',['get','point_count'],12,10,17,50,23,200,30]}});
  map.addLayer({id:'cln',type:'symbol',source:'sites',filter:['has','point_count'],layout:{'text-field':['get','point_count_abbreviated'],'text-font':['Noto Sans Regular'],'text-size':12},paint:{'text-color':'#fff'}});
  map.addLayer({id:'pt',type:'circle',source:'sites',filter:['!',['has','point_count']],paint:{'circle-color':'#ffb454','circle-radius':6,'circle-stroke-width':1.5,'circle-stroke-color':'#111'}});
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
</script>`

func init() {
	http.HandleFunc("/worldmap", worldmapPage)
	http.HandleFunc("/worldmap.json", worldmapData)
}
