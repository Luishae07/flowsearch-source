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
#wmap{height:75vh;border-radius:14px;overflow:hidden;background:#0b0d12}
.wmcard{width:120px;cursor:pointer;background:#141722;border:1px solid #333a4d;border-radius:8px;overflow:hidden;color:#eaedf4;font:600 11px system-ui,sans-serif}
.wmcard img{width:120px;height:68px;object-fit:cover;display:block}
.wmcard span{display:block;padding:2px 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.wmpop{color:#14161c;font:14px system-ui,sans-serif}
.wmpop img{width:100%;border-radius:6px;margin-top:6px;display:block}
.wm .note{color:var(--dim);font-size:13px}
</style>
<div class=wm><h1>World map of websites</h1><p id=wmn class=note>Loading…</p><div id=wmap></div>
<p class=note>Each site sits at the headquarters of the organisation behind it, as <a href="https://www.wikidata.org">Wikidata</a> (CC0) has it. Sites Wikidata does not know are not shown. Satellite pictures: <a href="https://s2maps.eu">Sentinel-2 cloudless by EOX</a> (CC BY 4.0, modified Copernicus Sentinel data 2016). Names and borders: <a href="https://openfreemap.org">OpenFreeMap</a>, © OpenStreetMap contributors.</p></div>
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
style.layers=[{id:'sat',type:'raster',source:'sat'},...style.layers.filter(l=>l.type==='symbol'||(l.type==='line'&&/boundary/.test(l.id)))];
const map=new lib.Map({container:'wmap',style,center:[10,35],zoom:1.5});
map.addControl(new lib.NavigationControl());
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
