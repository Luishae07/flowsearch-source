package main

// Our own street map (/streets): it is drawn only from the positions of street-level pictures in Panoramax (open street photos, filled into
// streets.jsonl by cmd/panofetch). Every sequence of pictures is a line along a street; together the lines are the streets people have
// photographed. There is no other map underneath. Clicking a street shows the nearest picture, passed on by this server (nothing is stored),
// so the visitor's address never reaches Panoramax.
// Pictures are CC BY-SA 4.0 / CC0 / Etalab 2.0 (credit required): the page credits "Panoramax contributors".

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var streetsFile = fsData + "/streets.jsonl"

type streetPt struct {
	ID   string  `json:"i"`
	Seq  string  `json:"s"`
	T    int64   `json:"t"`
	X, Y float64 `json:"-"`
	A    float64 `json:"a"`
	Lon  float64 `json:"x"`
	Lat  float64 `json:"y"`
}

var (
	stMu    sync.Mutex
	stMtime time.Time
	stSeqs  [][]streetPt // one slice per sequence, in the order the pictures were taken
	stByID  map[string]streetPt
	stPos   map[string][2]int // picture id -> its sequence and its place in the sequence
)

func streetData() [][]streetPt {
	stMu.Lock()
	defer stMu.Unlock()
	st, err := os.Stat(streetsFile)
	if err != nil {
		return nil
	}
	if !st.ModTime().Equal(stMtime) {
		bySeq := map[string][]streetPt{}
		ids := map[string]streetPt{}
		if f, err := os.Open(streetsFile); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				var p streetPt
				if json.Unmarshal(sc.Bytes(), &p) != nil || p.ID == "" {
					continue
				}
				p.X, p.Y = p.Lon, p.Lat
				bySeq[p.Seq] = append(bySeq[p.Seq], p)
				ids[p.ID] = p
			}
			f.Close()
		}
		var seqs [][]streetPt
		for _, s := range bySeq {
			sort.Slice(s, func(i, j int) bool { return s[i].T < s[j].T })
			seqs = append(seqs, s)
		}
		pos := map[string][2]int{}
		for si, s := range seqs {
			for pi, p := range s {
				pos[p.ID] = [2]int{si, pi}
			}
		}
		stSeqs, stByID, stPos, stMtime = seqs, ids, pos, st.ModTime()
	}
	return stSeqs
}

// apiStreets: the lines inside a rectangle: {"q":[[[lon,lat,direction],...],...], "n": number of pictures}
func apiStreets(w http.ResponseWriter, r *http.Request) {
	var x0, y0, x1, y1 float64
	if n, _ := fmt.Sscanf(r.URL.Query().Get("bbox"), "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 {
		http.Error(w, "bbox=minLon,minLat,maxLon,maxLat", 400)
		return
	}
	round := func(v float64) float64 { return math.Round(v*1e6) / 1e6 }
	runs := [][][3]float64{}
	total := 0
	for _, s := range streetData() {
		var run [][3]float64
		for _, p := range s {
			if p.X >= x0 && p.X <= x1 && p.Y >= y0 && p.Y <= y1 {
				run = append(run, [3]float64{round(p.X), round(p.Y), math.Round(p.A)})
				continue
			}
			if len(run) > 0 {
				runs = append(runs, run)
				total += len(run)
				run = nil
			}
		}
		if len(run) > 0 {
			runs = append(runs, run)
			total += len(run)
		}
		if total > 90000 {
			break
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"q": runs, "n": total})
}

// apiStreetsCoverage: where we have street pictures, in cells of 0.1 degrees: [[lon, lat, pictures],...] (for the earth view)
func apiStreetsCoverage(w http.ResponseWriter, r *http.Request) {
	cells := map[[2]int]int{}
	for _, s := range streetData() {
		for _, p := range s {
			cells[[2]int{int(math.Floor(p.X * 10)), int(math.Floor(p.Y * 10))}]++
		}
	}
	out := make([][3]float64, 0, len(cells))
	for k, n := range cells {
		out = append(out, [3]float64{(float64(k[0]) + 0.5) / 10, (float64(k[1]) + 0.5) / 10, float64(n)})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(out)
}

// apiStreetsStep: the next (d=1) or previous (d=-1) picture of the same sequence, to walk along a street
func apiStreetsStep(w http.ResponseWriter, r *http.Request) {
	seqs := streetData()
	d, _ := strconv.Atoi(r.URL.Query().Get("d"))
	stMu.Lock()
	pos, ok := stPos[r.URL.Query().Get("id")]
	stMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !ok || (d != 1 && d != -1) || pos[0] >= len(seqs) {
		w.Write([]byte(`{"id":""}`))
		return
	}
	s := seqs[pos[0]]
	i := pos[1] + d
	if i < 0 || i >= len(s) {
		w.Write([]byte(`{"id":""}`))
		return
	}
	p := s[i]
	json.NewEncoder(w).Encode(map[string]any{"id": p.ID, "t": p.T, "a": p.A, "x": p.X, "y": p.Y})
}

// apiStreetsNear: the picture nearest to a point (within about 60 m): {"id":..., "t":..., "a":..., "x":..., "y":...}
func apiStreetsNear(w http.ResponseWriter, r *http.Request) {
	lon, _ := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	best, bd := streetPt{}, 60.0
	kx := 111320 * math.Cos(lat*math.Pi/180)
	for _, s := range streetData() {
		for _, p := range s {
			dx, dy := (p.X-lon)*kx, (p.Y-lat)*110540
			if d := math.Hypot(dx, dy); d < bd {
				bd, best = d, p
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if best.ID == "" {
		w.Write([]byte(`{"id":""}`))
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"id": best.ID, "t": best.T, "a": best.A, "x": best.X, "y": best.Y})
}

var skyTileRe = regexp.MustCompile(`^[0-9]{1,2}/[0-9]{1,8}/[0-9]{1,8}\.png$`)

// flowcdnSky serves the "view from the sky" tiles made by cmd/skytiles from Panoramax street photos (/flowcdn/sky/<zoom>/<x>/<y>.png).
func flowcdnSky(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/flowcdn/sky/")
	if !skyTileRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, fsData+"/skytiles/"+name)
}

var panoClient = &http.Client{Timeout: 20 * time.Second}

// ---- drone photos from OpenAerialMap (HOT, https://imagery.hotosm.org; open drone and aerial images, CC BY 4.0 mostly) ----
// The new OpenAerialMap has a STAC catalogue (api.imagery.hotosm.org/stac) and a tile server (api.imagery.hotosm.org/raster). This server asks them
// for the visitor, so the visitor's address never reaches them, and stores nothing.

var oamBboxRe = regexp.MustCompile(`^-?[0-9]{1,3}(\.[0-9]+)?(,-?[0-9]{1,3}(\.[0-9]+)?){3}$`)
var oamTileRe = regexp.MustCompile(`^([0-9a-f]{24})/([0-9]{1,2})/([0-9]{1,8})/([0-9]{1,8})\.png$`)

// apiOAMItems: the drone image sets inside a rectangle: [{"i":id,"t":title,"g":metres per pixel,"d":date,"b":[w,s,e,n],"l":licence,"p":who made it},...]
func apiOAMItems(w http.ResponseWriter, r *http.Request) {
	bbox := r.URL.Query().Get("bbox")
	if !oamBboxRe.MatchString(bbox) {
		http.Error(w, "bbox=minLon,minLat,maxLon,maxLat", 400)
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "https://api.imagery.hotosm.org/stac/search?collections=openaerialmap&limit=150&bbox="+bbox, nil)
	req.Header.Set("User-Agent", "flowsearch-streets (open source search engine)")
	resp, err := panoClient.Do(req)
	if err != nil {
		http.Error(w, "OpenAerialMap did not answer", 502)
		return
	}
	defer resp.Body.Close()
	var in struct {
		Features []struct {
			ID         string    `json:"id"`
			BBox       []float64 `json:"bbox"`
			Properties struct {
				Title     string   `json:"title"`
				Datetime  string   `json:"datetime"`
				GSD       float64  `json:"gsd"`
				License   string   `json:"license"`
				Providers []struct {
					Name string `json:"name"`
				} `json:"providers"`
			} `json:"properties"`
		} `json:"features"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&in) != nil {
		http.Error(w, "OpenAerialMap gave no list", 502)
		return
	}
	out := []map[string]any{}
	for _, f := range in.Features {
		if len(f.BBox) != 4 || !regexp.MustCompile(`^[0-9a-f]{24}$`).MatchString(f.ID) {
			continue
		}
		who := ""
		if len(f.Properties.Providers) > 0 {
			who = f.Properties.Providers[0].Name
		}
		out = append(out, map[string]any{"i": f.ID, "t": f.Properties.Title, "g": f.Properties.GSD, "d": f.Properties.Datetime, "b": f.BBox, "l": f.Properties.License, "p": who})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(out)
}

// flowcdnOAM passes on one drone-photo tile: /flowcdn/oam/<item id>/<zoom>/<x>/<y>.png. Only an item id of the catalogue's own shape is used.
func flowcdnOAM(w http.ResponseWriter, r *http.Request) {
	m := oamTileRe.FindStringSubmatch(strings.TrimPrefix(r.URL.Path, "/flowcdn/oam/"))
	if m == nil {
		http.NotFound(w, r)
		return
	}
	u := "https://api.imagery.hotosm.org/raster/collections/openaerialmap/items/" + m[1] + "/tiles/WebMercatorQuad/" + m[2] + "/" + m[3] + "/" + m[4] + ".png?assets=visual"
	req, err := http.NewRequestWithContext(r.Context(), "GET", u, nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", "flowsearch-streets (open source search engine)")
	resp, err := panoClient.Do(req)
	if err != nil {
		http.Error(w, "OpenAerialMap did not answer", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.Header().Set("Cache-Control", "no-store")
	io.Copy(w, io.LimitReader(resp.Body, 6<<20))
}

// flowcdnPano passes on one street picture from Panoramax. Only an id from the file is fetched. Nothing is stored.
func flowcdnPano(w http.ResponseWriter, r *http.Request) {
	streetData()
	id := strings.TrimPrefix(r.URL.Path, "/flowcdn/pano/")
	stMu.Lock()
	_, ok := stByID[id]
	stMu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", "https://api.panoramax.xyz/api/pictures/"+id+"/sd.jpg", nil)
	if err != nil {
		http.Error(w, "bad picture", 502)
		return
	}
	req.Header.Set("User-Agent", "flowsearch-streets (open source search engine)")
	resp, err := panoClient.Do(req)
	if err != nil {
		http.Error(w, "Panoramax did not answer", 502)
		return
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != 200 || !strings.HasPrefix(ct, "image/") {
		http.Error(w, "no picture", 502)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-store")
	io.Copy(w, io.LimitReader(resp.Body, 8<<20))
}

const streetsCSS = `<style>
.sw{position:relative;height:min(78vh,780px);min-height:440px;border:1px solid var(--line);border-radius:16px;overflow:hidden;background:#07090f}
.sw canvas{width:100%;height:100%;display:block;touch-action:none;cursor:grab}.sw canvas:active{cursor:grabbing}
#sp{position:absolute;right:12px;bottom:12px;width:min(420px,calc(100% - 24px));background:#0c0e16ee;color:#e6eaf5;border:1px solid #2d3448;border-radius:14px;overflow:hidden;box-shadow:0 6px 24px #000a}
#sp[hidden]{display:none}#sp img{width:100%;aspect-ratio:4/3;object-fit:cover;display:block;background:#000}
#sp .tx{padding:9px 13px 11px;font-size:13px;color:#98a2bb}#sx{position:absolute;right:8px;top:6px;border:0;background:#000a;color:#fff;border-radius:99px;width:26px;height:26px;cursor:pointer;font-size:16px;z-index:2}
#soamc{position:absolute;right:14px;top:12px;max-width:min(420px,50%);text-align:right;font-size:11.5px;color:#cfd6e8;text-shadow:0 0 3px #000;pointer-events:none}
#sinfo{position:absolute;left:14px;bottom:10px;font-size:12.5px;color:#98a2bb;pointer-events:none}
.sbtns{position:absolute;left:12px;top:12px;display:flex;gap:8px}
.sbtns button{padding:8px 13px;border:1px solid #2d3448;border-radius:99px;background:#161a24cc;color:#e6eaf5;font-size:14px;cursor:pointer}
.sbtns button:hover,#sgx:hover{background:#1f2433}
.sbtns button[aria-pressed=false]{opacity:.5}
#sg{position:absolute;inset:0;z-index:3;background:radial-gradient(ellipse at 50% 40%,#0b1226,#02030a)}#sg[hidden]{display:none}
#sg canvas{width:100%;height:100%;display:block;touch-action:none;cursor:grab}#sg canvas:active{cursor:grabbing}
#sgx{position:absolute;left:12px;top:12px;padding:8px 13px;border:1px solid #2d3448;border-radius:99px;background:#161a24cc;color:#e6eaf5;font-size:14px;cursor:pointer}
#sgi{position:absolute;left:14px;bottom:10px;font-size:12.5px;color:#98a2bb;pointer-events:none}
</style>`

const streetsBody = `<div class=sw><canvas id=sc aria-label="Street map drawn from open street photos"></canvas>
<div class=sbtns><button id=szi type=button aria-label="Zoom in">+</button><button id=szo type=button aria-label="Zoom out">−</button><button class=scity data-x="2.2945" data-y="48.8584" data-z="16" type=button>🗼 Paris</button><button class=scity data-x="13.405" data-y="52.52" data-z="15" type=button>Berlin</button><button class=scity data-x="9.9937" data-y="53.5511" data-z="14" type=button>Hamburg</button><button class=scity data-x="11.5754" data-y="48.1374" data-z="14" type=button>Munich</button><button id=searth type=button>🌍 See earth</button><button id=ssky type=button aria-pressed=true>🛰️ Sky view</button><button id=soam type=button aria-pressed=false>📸 Drone photos</button></div><div id=soamc></div>
<div id=sg hidden><canvas id=gcv aria-label="Earth: where we have street photos"></canvas><button id=sgx type=button>← Back to the street map</button><div id=sgi></div></div>
<div id=sinfo></div>
<aside id=sp hidden><button id=sx type=button aria-label=Close>×</button><img id=simg alt="Street picture"><div class=tx id=stx></div></aside></div>
<p class=gnote>Our own street map: every line is a street that someone photographed for <a href="https://panoramax.fr" rel="noopener noreferrer">Panoramax</a>, drawn by Flowsearch from the pictures' positions. There is no other map underneath. Click a street to see the nearest photo. Street photos © Panoramax contributors, <a href="https://creativecommons.org/licenses/by-sa/4.0/" rel="noopener noreferrer">CC BY-SA 4.0</a> / Etalab 2.0.</p>`

const streetsJS = `<script>
(function(){
var $=function(i){return document.getElementById(i)};
var cv=$('sc'),ctx=cv.getContext('2d'),W=0,H=0,dpr=1;
var lon0=2.2945,lat0=48.8584,zoom=16,runs=[],ptr={},pinch=0,moved=0,sel=null,timer=0,need=true,ver=0;
function px(lon,lat){var s=256*Math.pow(2,zoom);return [(lon+180)/360*s,(1-Math.log(Math.tan(Math.PI/4+lat*Math.PI/360))/Math.PI)/2*s]}
function unpx(x,y){var s=256*Math.pow(2,zoom);var lon=x/s*360-180,n=Math.PI-2*Math.PI*y/s;return [lon,180/Math.PI*Math.atan(0.5*(Math.exp(n)-Math.exp(-n)))]}
function size(){dpr=window.devicePixelRatio||1;var b=cv.getBoundingClientRect();W=b.width;H=b.height;cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr);need=true;load()}
function view(){var c=px(lon0,lat0),a=unpx(c[0]-W/2,c[1]-H/2),b=unpx(c[0]+W/2,c[1]+H/2);return {x0:a[0],y1:a[1],x1:b[0],y0:b[1]}}
function load(){clearTimeout(timer);timer=setTimeout(function(){oamLoad();var v=view(),my=++ver;fetch('/api/streets?bbox='+[v.x0,v.y0,v.x1,v.y1].map(function(n){return n.toFixed(6)}).join(',')).then(function(r){return r.json()}).then(function(d){if(my!==ver)return;runs=d.q;$('sinfo').textContent=d.n.toLocaleString('en-GB')+' pictures in view';need=true}).catch(function(){})},200)}
// the view from the sky: tiles made from the street photos themselves (flattened ground), zoom 12 to 19, stretched when zoomed in further
var skyOn=true,tilesC={};
function skyTiles(ox,oy){
  if(!skyOn||zoom<10)return;
  var z=Math.max(12,Math.min(19,Math.round(zoom))),ts=256*Math.pow(2,zoom-z),n=Math.pow(2,z);
  var tx0=Math.floor(ox/ts),tx1=Math.floor((ox+W)/ts),ty0=Math.floor(oy/ts),ty1=Math.floor((oy+H)/ts);
  if((tx1-tx0+1)*(ty1-ty0+1)>150)return;
  for(var ty=ty0;ty<=ty1;ty++)for(var tx=tx0;tx<=tx1;tx++){
    if(tx<0||ty<0||tx>=n||ty>=n)continue;
    var key=z+'/'+tx+'/'+ty,t=tilesC[key];
    if(!t){if(Object.keys(tilesC).length>800)tilesC={};t=tilesC[key]={img:new Image(),ok:false};(function(t){t.img.onload=function(){t.ok=true;need=true};t.img.onerror=function(){t.bad=true}})(t);t.img.src='/flowcdn/sky/'+key+'.png'}
    if(t.ok)ctx.drawImage(t.img,tx*ts-ox,ty*ts-oy,ts+0.5,ts+0.5)}}
$('ssky').onclick=function(){skyOn=!skyOn;this.setAttribute('aria-pressed',skyOn?'true':'false');need=true};
// drone photos from OpenAerialMap: outlines of the image sets when zoomed out, the pictures themselves (tiles) from zoom 14
var oamOn=false,oamItems=[],oamT={};
function oamLoad(){if(!oamOn||zoom<11){oamItems=[];need=true;return}var v=view();fetch('/api/oam/items?bbox='+[v.x0,v.y0,v.x1,v.y1].map(function(n){return n.toFixed(5)}).join(',')).then(function(r){return r.json()}).then(function(d){if(!oamOn)return;oamItems=d.sort(function(a,b){return b.g-a.g});need=true}).catch(function(){})}
function oamTx(lon,z){return (lon+180)/360*Math.pow(2,z)}
function oamTy(lat,z){return (1-Math.log(Math.tan(Math.PI/4+lat*Math.PI/360))/Math.PI)/2*Math.pow(2,z)}
function oamDraw(ox,oy){
  var credit={},any=false;
  if(oamOn&&oamItems.length){
    var s=256*Math.pow(2,zoom);
    for(var i=0;i<oamItems.length;i++){var it=oamItems[i],b=it.b,x0=(b[0]+180)/360*s-ox,x1=(b[2]+180)/360*s-ox,y0=oamTy(b[3],zoom)*256-oy,y1=oamTy(b[1],zoom)*256-oy;
      if(x1<0||y1<0||x0>W||y0>H)continue;
      if(zoom<14){ctx.strokeStyle='rgba(80,220,200,.9)';ctx.lineWidth=1.5;ctx.strokeRect(x0,y0,x1-x0,y1-y0);continue}
      var z=Math.max(14,Math.min(21,Math.round(zoom))),ts=256*Math.pow(2,zoom-z);
      var ax0=Math.max(Math.floor(oamTx(b[0],z)),Math.floor(ox/ts)),ax1=Math.min(Math.floor(oamTx(b[2],z)),Math.floor((ox+W)/ts)),ay0=Math.max(Math.floor(oamTy(b[3],z)),Math.floor(oy/ts)),ay1=Math.min(Math.floor(oamTy(b[1],z)),Math.floor((oy+H)/ts));
      if((ax1-ax0+1)*(ay1-ay0+1)>80)continue;
      for(var ty=ay0;ty<=ay1;ty++)for(var tx=ax0;tx<=ax1;tx++){
        var key=it.i+'/'+z+'/'+tx+'/'+ty,t=oamT[key];
        if(!t){if(Object.keys(oamT).length>700)oamT={};t=oamT[key]={img:new Image(),ok:false};(function(t){t.img.onload=function(){t.ok=true;need=true};t.img.onerror=function(){t.bad=true}})(t);t.img.src='/flowcdn/oam/'+key+'.png'}
        if(t.ok){ctx.drawImage(t.img,tx*ts-ox,ty*ts-oy,ts+0.5,ts+0.5);credit[(it.p||'a drone pilot')+(it.l?' ('+it.l+')':'')]=1;any=true}}}}
  $('soamc').textContent=any?'Drone photos: '+Object.keys(credit).join(', ')+' · via OpenAerialMap (HOT)':(oamOn&&zoom<14&&oamItems.length?'Teal boxes: drone photos exist here. Zoom in to see them.':'')}
$('soam').onclick=function(){oamOn=!oamOn;this.setAttribute('aria-pressed',oamOn?'true':'false');if(oamOn)oamLoad();else{oamItems=[];need=true}};
function draw(){
  ctx.setTransform(dpr,0,0,dpr,0,0);ctx.clearRect(0,0,W,H);
  var c=px(lon0,lat0),ox=c[0]-W/2,oy=c[1]-H/2,i,j,s=256*Math.pow(2,zoom);
  skyTiles(ox,oy);oamDraw(ox,oy);
  ctx.lineCap='round';ctx.lineJoin='round';
  ctx.strokeStyle='rgba(255,179,71,'+(zoom<15?0.55:0.8)+')';ctx.lineWidth=zoom<15?1:zoom<17?1.6:2.4;
  ctx.beginPath();
  for(i=0;i<runs.length;i++){var r=runs[i],px0=null,py0=null;
    for(j=0;j<r.length;j++){var X=(r[j][0]+180)/360*s-ox,Y=(1-Math.log(Math.tan(Math.PI/4+r[j][1]*Math.PI/360))/Math.PI)/2*s-oy;
      if(px0===null||Math.abs(X-px0)+Math.abs(Y-py0)>60)ctx.moveTo(X,Y);else ctx.lineTo(X,Y); // a jump of more than 60 pixels is a gap between two photo sessions
      px0=X;py0=Y}}
  ctx.stroke();
  if(zoom>=17){ctx.fillStyle='rgba(255,230,160,.9)';
    for(i=0;i<runs.length;i++)for(j=0;j<runs[i].length;j++){var q=runs[i][j],X2=(q[0]+180)/360*s-ox,Y2=(1-Math.log(Math.tan(Math.PI/4+q[1]*Math.PI/360))/Math.PI)/2*s-oy;if(X2<-5||Y2<-5||X2>W+5||Y2>H+5)continue;ctx.fillRect(X2-1,Y2-1,2,2)}}
  if(sel){var P=px(sel.x,sel.y),sx=P[0]-ox,sy=P[1]-oy;ctx.strokeStyle='#fff';ctx.lineWidth=2;ctx.beginPath();ctx.arc(sx,sy,7,0,6.2832);ctx.stroke();
    var a=(sel.a-90)*Math.PI/180;ctx.strokeStyle='#6ea8ff';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(sx,sy);ctx.lineTo(sx+Math.cos(a)*34,sy+Math.sin(a)*34);ctx.stroke()}
}
function loop(){if(need&&W){need=false;draw()}requestAnimationFrame(loop)}
function pick(x,y){var c=px(lon0,lat0),p=unpx(c[0]-W/2+x,c[1]-H/2+y);fetch('/api/streets/near?lon='+p[0]+'&lat='+p[1]).then(function(r){return r.json()}).then(function(d){if(!d.id)return;sel=d;need=true;
  $('simg').src='/flowcdn/pano/'+d.id;var dt=new Date(d.t*1000);$('stx').textContent='Photo of '+dt.toLocaleDateString('en-GB')+', looking '+Math.round(d.a)+'° ('+['north','north-east','east','south-east','south','south-west','west','north-west'][Math.round(d.a/45)%8]+'). Passed on by Flowsearch from Panoramax.';$('sp').hidden=false}).catch(function(){})}
$('sx').onclick=function(){$('sp').hidden=true;sel=null;need=true};
function zoomBy(f,cx,cy){var c=px(lon0,lat0),ax=c[0]-W/2+cx,ay=c[1]-H/2+cy,p=unpx(ax,ay);zoom=Math.max(3,Math.min(21,zoom+f));var n=px(p[0],p[1]),nc=unpx(n[0]-cx+W/2,n[1]-cy+H/2);lon0=nc[0];lat0=nc[1];need=true;load()}
cv.addEventListener('pointerdown',function(e){cv.setPointerCapture(e.pointerId);ptr[e.pointerId]={x:e.clientX,y:e.clientY};moved=0;var ids=Object.keys(ptr);if(ids.length===2){var a=ptr[ids[0]],b=ptr[ids[1]];pinch=Math.hypot(a.x-b.x,a.y-b.y)}});
cv.addEventListener('pointermove',function(e){var p=ptr[e.pointerId];if(!p)return;var ids=Object.keys(ptr);
  if(ids.length===2){p.x=e.clientX;p.y=e.clientY;var a=ptr[ids[0]],b=ptr[ids[1]],d=Math.hypot(a.x-b.x,a.y-b.y);if(pinch>0)zoomBy(Math.log(d/pinch)/Math.LN2,W/2,H/2);pinch=d;moved=99;return}
  var dx=e.clientX-p.x,dy=e.clientY-p.y;p.x=e.clientX;p.y=e.clientY;moved+=Math.abs(dx)+Math.abs(dy);
  var c=px(lon0,lat0),n=unpx(c[0]-dx,c[1]-dy);lon0=n[0];lat0=Math.max(-85,Math.min(85,n[1]));need=true;load()});
cv.addEventListener('pointerup',function(e){var p=ptr[e.pointerId];delete ptr[e.pointerId];pinch=0;if(p&&moved<6){var b=cv.getBoundingClientRect();if(zoom>=14)pick(e.clientX-b.left,e.clientY-b.top)}});
cv.addEventListener('pointercancel',function(e){delete ptr[e.pointerId];pinch=0});
cv.addEventListener('wheel',function(e){e.preventDefault();var b=cv.getBoundingClientRect();zoomBy(-e.deltaY*0.002,e.clientX-b.left,e.clientY-b.top)},{passive:false});
$('szi').onclick=function(){zoomBy(1,W/2,H/2)};$('szo').onclick=function(){zoomBy(-1,W/2,H/2)};
[].forEach.call(document.querySelectorAll('.scity'),function(b){b.onclick=function(){lon0=parseFloat(b.dataset.x);lat0=parseFloat(b.dataset.y);zoom=parseFloat(b.dataset.z);need=true;load()}});
// ---- the earth: Natural Earth land (public domain) with a dot wherever we have street photos ----
var G={land:[],lakes:[],cov:[],lon:0,lat:0,zoom:1.6,need:false,loaded:false,ptr:{},moved:0,pinch:0,W:0,H:0,dpr:1,R:100,vis:[]};
var gcv=$('gcv'),gx=gcv.getContext('2d'),GT=6.2832,gsl0,gcl0,gsp0,gcp0,GX=[],GY=[],GZ=[];
function grings(gj){var out=[];gj.features.forEach(function(f){var g=f.geometry;if(!g)return;var polys=g.type==='Polygon'?[g.coordinates]:g.type==='MultiPolygon'?g.coordinates:[];polys.forEach(function(p){p.forEach(function(r){var a=new Float32Array(r.length*4);for(var i=0;i<r.length;i++){var l=r[i][0]*Math.PI/180,q=r[i][1]*Math.PI/180;a[4*i]=Math.sin(l);a[4*i+1]=Math.cos(l);a[4*i+2]=Math.sin(q);a[4*i+3]=Math.cos(q)}out.push(a)})})});return out}
function gsize(){G.dpr=window.devicePixelRatio||1;var b=gcv.getBoundingClientRect();G.W=b.width;G.H=b.height;gcv.width=Math.round(G.W*G.dpr);gcv.height=Math.round(G.H*G.dpr);G.need=true}
function ghz(a,b){var t=GZ[a]/(GZ[a]-GZ[b]),x=GX[a]+t*(GX[b]-GX[a]),y=GY[a]+t*(GY[b]-GY[a]),L=Math.sqrt(x*x+y*y)||1;return [x/L,y/L]}
function gang(p){return Math.atan2(-p[1],p[0])}
function gring(a){var cx=G.W/2,cy=G.H/2,R=G.R,n=a.length/4,m=0,i,any=false,allv=true;
  for(i=0;i<n;i++){var sl=a[4*i],cl=a[4*i+1],sp=a[4*i+2],cp=a[4*i+3],cd=cl*gcl0+sl*gsl0;GX[m]=cp*(sl*gcl0-cl*gsl0);GY[m]=gcp0*sp-gsp0*cp*cd;GZ[m]=gsp0*sp+gcp0*cp*cd;if(GZ[m]>0)any=true;else allv=false;m++}
  if(!any||m<3)return;
  if(allv){gx.moveTo(cx+R*GX[0],cy-R*GY[0]);for(i=1;i<m;i++)gx.lineTo(cx+R*GX[i],cy-R*GY[i]);gx.closePath();return}
  var s=-1;for(i=0;i<m;i++){if(GZ[i]>0&&GZ[(i+m-1)%m]<=0){s=i;break}}
  if(s<0)return;
  var pin=ghz((s+m-1)%m,s),ex=0,k,p;
  gx.moveTo(cx+R*pin[0],cy-R*pin[1]);gx.lineTo(cx+R*GX[s],cy-R*GY[s]);
  for(k=0;k<m;k++){var u=(s+k)%m,v=(u+1)%m,zu=GZ[u]>0,zv=GZ[v]>0;
    if(zu&&zv)gx.lineTo(cx+R*GX[v],cy-R*GY[v]);
    else if(zu){p=ghz(u,v);gx.lineTo(cx+R*p[0],cy-R*p[1]);ex=gang(p)}
    else if(zv){p=ghz(u,v);var a2=gang(p),d=a2-ex;while(d>Math.PI)d-=GT;while(d<-Math.PI)d+=GT;gx.arc(cx,cy,R,ex,ex+d,d<0);gx.lineTo(cx+R*p[0],cy-R*p[1]);gx.lineTo(cx+R*GX[v],cy-R*GY[v])}}
  gx.closePath()}
function gpath(rs){gx.beginPath();for(var k=0;k<rs.length;k++)gring(rs[k])}
function gdraw(){var cx=G.W/2,cy=G.H/2;G.R=Math.min(G.W,G.H)*0.46*G.zoom;var R=G.R;gx.setTransform(G.dpr,0,0,G.dpr,0,0);gx.clearRect(0,0,G.W,G.H);
  gsl0=Math.sin(G.lon);gcl0=Math.cos(G.lon);gsp0=Math.sin(G.lat);gcp0=Math.cos(G.lat);
  var g=gx.createRadialGradient(cx,cy,R*0.98,cx,cy,R*1.14);g.addColorStop(0,'rgba(90,150,255,.4)');g.addColorStop(1,'rgba(90,150,255,0)');gx.fillStyle=g;gx.beginPath();gx.arc(cx,cy,R*1.14,0,GT);gx.fill();
  var o=gx.createRadialGradient(cx-R*0.3,cy-R*0.35,R*0.1,cx,cy,R);o.addColorStop(0,'#1f5183');o.addColorStop(1,'#0a2342');gx.fillStyle=o;gx.beginPath();gx.arc(cx,cy,R,0,GT);gx.fill();
  gx.save();gx.beginPath();gx.arc(cx,cy,R,0,GT);gx.clip();
  gpath(G.land);gx.fillStyle='#3a5a40';gx.fill('evenodd');gx.lineWidth=.6;gx.strokeStyle='rgba(255,255,255,.3)';gx.stroke();
  gpath(G.lakes);gx.fillStyle='#17406d';gx.fill('evenodd');
  var sh=gx.createRadialGradient(cx-R*0.25,cy-R*0.3,R*0.25,cx,cy,R);sh.addColorStop(0,'rgba(0,0,0,0)');sh.addColorStop(1,'rgba(0,0,0,.5)');gx.fillStyle=sh;gx.fillRect(cx-R,cy-R,2*R,2*R);gx.restore();
  G.vis.length=0;gx.fillStyle='#ffb347';gx.strokeStyle='rgba(255,255,255,.7)';gx.lineWidth=1;
  for(var i=0;i<G.cov.length;i++){var c=G.cov[i],l=c[0]*Math.PI/180,q=c[1]*Math.PI/180,sl=Math.sin(l),cl=Math.cos(l),sp=Math.sin(q),cp=Math.cos(q),cd=cl*gcl0+sl*gsl0,cc=gsp0*sp+gcp0*cp*cd;if(cc<=0.02)continue;
    var X=cx+R*cp*(sl*gcl0-cl*gsl0),Y=cy-R*(gcp0*sp-gsp0*cp*cd),r=3+Math.min(6,Math.log(c[2])/Math.LN10*1.6);G.vis.push(i,X,Y,r);gx.beginPath();gx.arc(X,Y,r,0,GT);gx.fill();gx.stroke()}}
function gloop(){if(!$('sg').hidden&&G.need&&G.W){G.need=false;gdraw()}requestAnimationFrame(gloop)}
function openEarth(){$('sg').hidden=false;G.lon=lon0*Math.PI/180;G.lat=lat0*Math.PI/180;G.zoom=1.6;gsize();
  if(!G.loaded){G.loaded=true;$('sgi').textContent='Loading the earth…';Promise.all([fetch('/flowcdn/ne/countries.geojson').then(function(r){return r.json()}),fetch('/flowcdn/ne/lakes.geojson').then(function(r){return r.json()}),fetch('/api/streets/coverage').then(function(r){return r.json()})]).then(function(d){G.land=grings(d[0]);G.lakes=grings(d[1]);G.cov=d[2];var n=0;d[2].forEach(function(c){n+=c[2]});$('sgi').textContent=n.toLocaleString('en-GB')+' street photos in '+d[2].length.toLocaleString('en-GB')+' places · orange dots show where our map has streets · click one to go there';G.need=true}).catch(function(){G.loaded=false;$('sgi').textContent='The earth could not be loaded.'})}
  G.need=true}
$('searth').onclick=openEarth;$('sgx').onclick=function(){$('sg').hidden=true;need=true};
gcv.addEventListener('pointerdown',function(e){gcv.setPointerCapture(e.pointerId);G.ptr[e.pointerId]={x:e.clientX,y:e.clientY};G.moved=0;var ids=Object.keys(G.ptr);if(ids.length===2){var a=G.ptr[ids[0]],b=G.ptr[ids[1]];G.pinch=Math.hypot(a.x-b.x,a.y-b.y)}});
gcv.addEventListener('pointermove',function(e){var p=G.ptr[e.pointerId];if(!p)return;var ids=Object.keys(G.ptr);
  if(ids.length===2){p.x=e.clientX;p.y=e.clientY;var a=G.ptr[ids[0]],b=G.ptr[ids[1]],d=Math.hypot(a.x-b.x,a.y-b.y);if(G.pinch>0)G.zoom=Math.min(40,Math.max(0.8,G.zoom*d/G.pinch));G.pinch=d;G.moved=99;G.need=true;return}
  var dx=e.clientX-p.x,dy=e.clientY-p.y;p.x=e.clientX;p.y=e.clientY;G.moved+=Math.abs(dx)+Math.abs(dy);
  G.lon-=dx/G.R/Math.max(0.15,Math.cos(G.lat));G.lat=Math.max(-1.45,Math.min(1.45,G.lat+dy/G.R));G.need=true});
gcv.addEventListener('pointerup',function(e){var p=G.ptr[e.pointerId];delete G.ptr[e.pointerId];G.pinch=0;
  if(p&&G.moved<6){var b=gcv.getBoundingClientRect(),x=e.clientX-b.left,y=e.clientY-b.top,best=-1,bd=18*18;for(var j=0;j<G.vis.length;j+=4){var dx=G.vis[j+1]-x,dy=G.vis[j+2]-y,d=dx*dx+dy*dy;if(d<bd){bd=d;best=G.vis[j]}}
    if(best>=0){var c=G.cov[best];lon0=c[0];lat0=c[1];zoom=14;$('sg').hidden=true;sel=null;$('sp').hidden=true;need=true;load()}}});
gcv.addEventListener('pointercancel',function(e){delete G.ptr[e.pointerId];G.pinch=0});
gcv.addEventListener('wheel',function(e){e.preventDefault();G.zoom=Math.min(40,Math.max(0.8,G.zoom*Math.exp(-e.deltaY*0.0015)));G.need=true},{passive:false});
window.addEventListener('resize',function(){if(!$('sg').hidden)gsize()});requestAnimationFrame(gloop);
window.addEventListener('resize',size);size();requestAnimationFrame(loop);
})();
</script>`

func streetsPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(shell("Street map - Flowsearch", `<main class="wrap" style="max-width:1100px;margin:0 auto;padding:16px 14px">`+logoHTML()+`<div style="height:12px"></div>`+streetsCSS+streetsBody+streetsJS+`</main>`)))
}
