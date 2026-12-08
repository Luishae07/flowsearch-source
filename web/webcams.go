package main

// The Public cameras tab (tab=webcams): an earth to turn and zoom, with a dot for every camera that an official body publishes for everyone
// (USGS volcano cameras, Finnish and Californian road cameras). The list is webcams.jsonl (filled by cmd/camfetch): name, place, position and
// the address of the live picture. The land and lakes come from Natural Earth (public domain), served from fsData/naturalearth.
// The pictures are NOT stored. A visitor's browser asks Flowsearch for /flowcdn/cam/<id>; the server fetches that one picture from the
// camera's own server at that moment and passes it on (nothing is kept), so the visitor's address never reaches the camera owner.
// Only an id from the file can be fetched, never an address given by the visitor.

import (
	"bufio"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var webcamsFile = fsData + "/webcams.jsonl"

type webcam struct {
	ID, T, Place, Cc, Img, Page, Src, Credit, Kind, Video string
	Lat, Lon                                               float64
}

var (
	camMu    sync.Mutex
	camMtime time.Time
	camData  []webcam
	camByID  map[string]webcam
)

func webcamList() []webcam {
	camMu.Lock()
	defer camMu.Unlock()
	st, err := os.Stat(webcamsFile)
	if err != nil {
		return nil
	}
	if !st.ModTime().Equal(camMtime) {
		var out []webcam
		by := map[string]webcam{}
		if f, err := os.Open(webcamsFile); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				var m map[string]json.RawMessage
				if json.Unmarshal(sc.Bytes(), &m) != nil {
					continue
				}
				var c webcam
				get := func(k string, v any) { json.Unmarshal(m[k], v) }
				get("id", &c.ID)
				get("t", &c.T)
				get("place", &c.Place)
				get("cc", &c.Cc)
				get("img", &c.Img)
				get("page", &c.Page)
				get("src", &c.Src)
				get("credit", &c.Credit)
				get("kind", &c.Kind)
				get("video", &c.Video)
				get("lat", &c.Lat)
				get("lon", &c.Lon)
				if c.ID == "" || (c.Kind != "history" && !strings.HasPrefix(c.Img, "https://") && !strings.HasPrefix(c.Video, "https://")) {
					continue
				}
				out = append(out, c)
				by[c.ID] = c
			}
			f.Close()
		}
		camData, camByID, camMtime = out, by, st.ModTime()
	}
	return camData
}

var camClient = &http.Client{Timeout: 10 * time.Second}

// flowcdnCam passes on one live picture of a listed camera. Nothing is stored.
func flowcdnCam(w http.ResponseWriter, r *http.Request) {
	webcamList()
	id := strings.TrimPrefix(r.URL.Path, "/flowcdn/cam/")
	camMu.Lock()
	c, ok := camByID[id]
	camMu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", c.Img, nil)
	if err != nil {
		http.Error(w, "bad camera", 502)
		return
	}
	req.Header.Set("User-Agent", "flowsearch-webcams (open source search engine)")
	resp, err := camClient.Do(req)
	if err != nil {
		http.Error(w, "the camera did not answer", 502)
		return
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != 200 || !strings.HasPrefix(ct, "image/") {
		http.Error(w, "the camera has no picture right now", 502)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-store")
	io.Copy(w, io.LimitReader(resp.Body, 4<<20))
}

var videoNameOK = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

var camVClient = &http.Client{Timeout: 20 * time.Second}

// flowcdnCamV passes on a camera's video, like flowcdnCam does for pictures, and stores nothing. /flowcdn/camv/<id>/v.mp4 is a short clip;
// /flowcdn/camv/<id>/index.m3u8 is a live stream, and the pieces it names (relative to it) are fetched from the same folder of the camera's server.
// Only the video address in the file is used, plus a plain file name made of letters, digits and . _ - / (never "..").
func flowcdnCamV(w http.ResponseWriter, r *http.Request) {
	webcamList()
	rest := strings.TrimPrefix(r.URL.Path, "/flowcdn/camv/")
	i := strings.Index(rest, "/")
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	id, name := rest[:i], rest[i+1:]
	camMu.Lock()
	c, ok := camByID[id]
	camMu.Unlock()
	if !ok || c.Video == "" || !strings.HasPrefix(c.Video, "https://") {
		http.NotFound(w, r)
		return
	}
	var up string
	if strings.HasSuffix(c.Video, ".mp4") {
		if name != "v.mp4" {
			http.NotFound(w, r)
			return
		}
		up = c.Video
	} else if name == "index.m3u8" {
		up = c.Video
	} else {
		if !videoNameOK.MatchString(name) || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
			http.NotFound(w, r)
			return
		}
		up = c.Video[:strings.LastIndex(c.Video, "/")+1] + name
		if r.URL.RawQuery != "" {
			up += "?" + r.URL.RawQuery
		}
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", up, nil)
	if err != nil {
		http.Error(w, "bad camera", 502)
		return
	}
	req.Header.Set("User-Agent", "flowsearch-webcams (open source search engine)")
	if rg := r.Header.Get("Range"); rg != "" {
		req.Header.Set("Range", rg)
	}
	resp, err := camVClient.Do(req)
	if err != nil {
		http.Error(w, "the camera did not answer", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		http.Error(w, "the camera has no video right now", 502)
		return
	}
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(resp.Body, 24<<20))
}

// apiCameras is the list for the earth: {"s":[[source, credit],...], "c":[[id, name, place, lat, lon, kind (0 road, 1 volcano, 2 history), source number, page, video (0 none, 1 clip, 2 stream)],...]}
func apiCameras(w http.ResponseWriter, r *http.Request) {
	r4 := func(x float64) float64 { return math.Round(x*1e4) / 1e4 }
	var srcs [][2]string
	idx := map[string]int{}
	cams := [][]any{}
	for _, c := range webcamList() {
		if adultText(c.T) || adultText(c.Place) {
			continue
		}
		key := c.Src + "|" + c.Credit
		i, ok := idx[key]
		if !ok {
			i = len(srcs)
			idx[key] = i
			srcs = append(srcs, [2]string{c.Src, c.Credit})
		}
		k := 0
		if c.Kind == "volcano" || c.Kind == "mountain" {
			k = 1
		} else if c.Kind == "history" {
			k = 2
		}
		vid := 0 // 1 = a short video clip (mp4), 2 = a live video stream (HLS)
		if strings.HasSuffix(c.Video, ".mp4") {
			vid = 1
		} else if strings.HasSuffix(c.Video, ".m3u8") {
			vid = 2
		}
		live := 0 // 1 = it has a live picture (the two history pins: the coffee pot has none, FogCam has)
		if c.Img != "" {
			live = 1
		}
		cams = append(cams, []any{c.ID, c.T, c.Place, r4(c.Lat), r4(c.Lon), k, i, c.Page, vid, live})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"s": srcs, "c": cams})
}

var neFiles = map[string]string{
	"countries.geojson": "ne_50m_admin_0_countries.geojson",
	"lakes.geojson":     "ne_50m_lakes.geojson",
}

// flowcdnNE serves the Natural Earth land and lakes (public domain) for the earth.
func flowcdnNE(w http.ResponseWriter, r *http.Request) {
	name, ok := neFiles[strings.TrimPrefix(r.URL.Path, "/flowcdn/ne/")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, fsData+"/naturalearth/"+name)
}

const camCSS = `<style>
.gw{position:relative;height:min(76vh,760px);min-height:420px;border:1px solid var(--line);border-radius:16px;overflow:hidden;background:radial-gradient(ellipse at 50% 40%,#0b1226,#02030a)}
.gw canvas{width:100%;height:100%;display:block;touch-action:none;cursor:grab}.gw canvas:active{cursor:grabbing}
#gload{position:absolute;inset:0;display:flex;align-items:center;justify-content:center;color:#98a2bb;font-size:15px;pointer-events:none}
#gload[hidden]{display:none}
.gbar{position:absolute;left:12px;top:12px;display:flex;gap:8px;flex-wrap:wrap;max-width:calc(100% - 24px)}
.gbar button{padding:8px 13px;border:1px solid #2d3448;border-radius:99px;background:#161a24cc;color:#e6eaf5;font-size:14px;cursor:pointer;backdrop-filter:blur(6px)}
.gbar button[aria-pressed=false]{opacity:.45}
.gbar button:hover{background:#1f2433}
#gcount{position:absolute;left:14px;bottom:10px;font-size:12.5px;color:#98a2bb;pointer-events:none}
#gp{position:absolute;right:12px;bottom:12px;width:min(360px,calc(100% - 24px));background:#0c0e16ee;color:#e6eaf5;border:1px solid #2d3448;border-radius:14px;overflow:hidden;box-shadow:0 6px 24px #000a;backdrop-filter:blur(8px)}
#gp[hidden]{display:none}
#gp .im{width:100%;aspect-ratio:16/9;object-fit:cover;display:block;background:#000}
#gp .tx{padding:10px 13px 12px}
#gp h3{margin:0 0 2px;font-size:15px;line-height:1.3;padding-right:26px}
#gp p{margin:0;font-size:12.5px;color:#98a2bb}
#gp a{color:#9db7ff;font-size:13px}
#gx{position:absolute;right:8px;top:6px;border:0;background:#000a;color:#fff;border-radius:99px;width:26px;height:26px;cursor:pointer;font-size:16px;line-height:1}
#gvid{width:100%;aspect-ratio:16/9;background:#000;display:block}#gvid[hidden]{display:none}
#gvb{margin:8px 0 2px;padding:7px 13px;border:1px solid #2d3448;border-radius:99px;background:#1f2433;color:#e6eaf5;cursor:pointer;font-size:13px}#gvb[hidden]{display:none}
#gerr{padding:34px 12px;text-align:center;color:#98a2bb;font-size:13px;background:#000}
.gnote{font-size:12.5px;color:var(--dim);margin:10px 2px 0}
</style>`

const camBody = `<div class=gw><canvas id=gl aria-label="Earth with public cameras"></canvas><div id=gload>Loading the earth…</div>
<div class=gbar><button id=gr type=button aria-pressed=true>🛣️ Roads</button><button id=gv type=button aria-pressed=true>🌋 Volcanoes and mountains</button><button id=gm type=button>🎲 Random camera</button></div>
<div id=gcount></div>
<aside id=gp hidden><button id=gx type=button aria-label=Close>×</button><img id=gimg class=im alt=""><video id=gvid controls muted playsinline hidden></video><div id=gerr hidden>No picture from this camera right now.</div><div class=tx><h3 id=gt></h3><p id=gpl></p><p id=gcr></p><button id=gvb type=button hidden>▶ Live video</button><p><a id=glink target=_blank rel="noopener noreferrer"></a></p></div></aside></div>
<p class=gnote>Drag to turn the earth, scroll or pinch to zoom, click a dot to see the camera. A new picture every minute, passed on by Flowsearch (nothing is stored). Land and lakes: <a href="https://www.naturalearthdata.com" rel="noopener noreferrer">Natural Earth</a> (public domain). Cameras published by USGS, Fintraffic, Caltrans, Transport for London, DriveBC, the City of Austin, MDOT (Michigan) the Schneefernerhaus station (Zugspitze, Germany), Transport for NSW, Vegagerðin (Iceland), the City of Calgary, DelDOT and WSDOT.</p>`

const camJS = `<script>
(function(){
var $=function(i){return document.getElementById(i)};
var cv=$('gl'),ctx=cv.getContext('2d'),TAU=6.2832;
var W=0,H=0,R=100,cx=0,cy=0,dpr=1,lon0=10*Math.PI/180,lat0=35*Math.PI/180,zoom=1;
var land=[],lakes=[],cams=[],srcs=[],csp=null,sel=null,show=[1,1],auto=true,need=true,tid=0,vis=[],ptr={},pinch=0,moved=0,step=1;
var tgt=null;
function rings(gj){var out=[];gj.features.forEach(function(f){var g=f.geometry;if(!g)return;var polys=g.type==='Polygon'?[g.coordinates]:g.type==='MultiPolygon'?g.coordinates:[];polys.forEach(function(p){p.forEach(function(r){var a=new Float32Array(r.length*4);for(var i=0;i<r.length;i++){var l=r[i][0]*Math.PI/180,q=r[i][1]*Math.PI/180;a[4*i]=Math.sin(l);a[4*i+1]=Math.cos(l);a[4*i+2]=Math.sin(q);a[4*i+3]=Math.cos(q)}out.push(a)})})});return out}
function size(){dpr=window.devicePixelRatio||1;var b=cv.getBoundingClientRect();W=b.width;H=b.height;cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr);cx=W/2;cy=H/2;need=true}
var sl0,cl0,sp0,cp0;
var PX=[],PY=[],PZ=[];
function hz(a,b){var t=PZ[a]/(PZ[a]-PZ[b]),x=PX[a]+t*(PX[b]-PX[a]),y=PY[a]+t*(PY[b]-PY[a]),L=Math.sqrt(x*x+y*y)||1;return [x/L,y/L]}
function ang(p){return Math.atan2(-p[1],p[0])}
function ringPath(a){
  var n=a.length/4,m=0,i,any=false,allv=true;
  for(i=0;i<n;i+=step){var sl=a[4*i],cl=a[4*i+1],sp=a[4*i+2],cp=a[4*i+3],cd=cl*cl0+sl*sl0;PX[m]=cp*(sl*cl0-cl*sl0);PY[m]=cp0*sp-sp0*cp*cd;PZ[m]=sp0*sp+cp0*cp*cd;if(PZ[m]>0)any=true;else allv=false;m++}
  if(!any||m<3)return;
  if(allv){ctx.moveTo(cx+R*PX[0],cy-R*PY[0]);for(i=1;i<m;i++)ctx.lineTo(cx+R*PX[i],cy-R*PY[i]);ctx.closePath();return}
  var s=-1;for(i=0;i<m;i++){if(PZ[i]>0&&PZ[(i+m-1)%m]<=0){s=i;break}}
  if(s<0)return;
  var pin=hz((s+m-1)%m,s),exit=0,k,p;
  ctx.moveTo(cx+R*pin[0],cy-R*pin[1]);ctx.lineTo(cx+R*PX[s],cy-R*PY[s]);
  for(k=0;k<m;k++){var u=(s+k)%m,v=(u+1)%m,zu=PZ[u]>0,zv=PZ[v]>0;
    if(zu&&zv)ctx.lineTo(cx+R*PX[v],cy-R*PY[v]);
    else if(zu){p=hz(u,v);ctx.lineTo(cx+R*p[0],cy-R*p[1]);exit=ang(p)}
    else if(zv){p=hz(u,v);var a2=ang(p),d=a2-exit;while(d>Math.PI)d-=TAU;while(d<-Math.PI)d+=TAU;ctx.arc(cx,cy,R,exit,exit+d,d<0);ctx.lineTo(cx+R*p[0],cy-R*p[1]);ctx.lineTo(cx+R*PX[v],cy-R*PY[v])}}
  ctx.closePath()}
function path(rs){ctx.beginPath();for(var k=0;k<rs.length;k++)ringPath(rs[k])}
function draw(){
  R=Math.min(W,H)*0.46*zoom;ctx.setTransform(dpr,0,0,dpr,0,0);ctx.clearRect(0,0,W,H);
  sl0=Math.sin(lon0);cl0=Math.cos(lon0);sp0=Math.sin(lat0);cp0=Math.cos(lat0);
  var g=ctx.createRadialGradient(cx,cy,R*0.98,cx,cy,R*1.14);g.addColorStop(0,'rgba(90,150,255,.4)');g.addColorStop(1,'rgba(90,150,255,0)');
  ctx.fillStyle=g;ctx.beginPath();ctx.arc(cx,cy,R*1.14,0,TAU);ctx.fill();
  var o=ctx.createRadialGradient(cx-R*0.3,cy-R*0.35,R*0.1,cx,cy,R);o.addColorStop(0,'#1f5183');o.addColorStop(1,'#0a2342');
  ctx.fillStyle=o;ctx.beginPath();ctx.arc(cx,cy,R,0,TAU);ctx.fill();
  ctx.save();ctx.beginPath();ctx.arc(cx,cy,R,0,TAU);ctx.clip();
  path(land);ctx.fillStyle='#3a5a40';ctx.fill('evenodd');ctx.lineWidth=.6;ctx.strokeStyle='rgba(255,255,255,.3)';ctx.stroke();
  path(lakes);ctx.fillStyle='#17406d';ctx.fill('evenodd');
  var sh=ctx.createRadialGradient(cx-R*0.25,cy-R*0.3,R*0.25,cx,cy,R);sh.addColorStop(0,'rgba(0,0,0,0)');sh.addColorStop(1,'rgba(0,0,0,.5)');ctx.fillStyle=sh;ctx.fillRect(cx-R,cy-R,2*R,2*R);
  ctx.restore();
  vis.length=0;var rad=zoom<3?2.1:zoom<12?3:4,k,c;
  for(k=0;k<3;k++){if(k<2&&!show[k])continue;ctx.fillStyle=['#ffb347','#ff5a4d','#c9a0ff'][k];ctx.beginPath();var r2=k===2?rad+3:rad;
    for(var i=0;i<cams.length;i++){c=cams[i];if(c[5]!==k)continue;var sl=csp[4*i],cl=csp[4*i+1],sp=csp[4*i+2],cp=csp[4*i+3];var cd=cl*cl0+sl*sl0,cc=sp0*sp+cp0*cp*cd;if(cc<=0.02)continue;var X=cx+R*cp*(sl*cl0-cl*sl0),Y=cy-R*(cp0*sp-sp0*cp*cd);vis.push(i,X,Y);ctx.moveTo(X+r2,Y);ctx.arc(X,Y,r2,0,TAU)}
    ctx.fill()}
  if(sel){for(var j=0;j<vis.length;j+=3)if(cams[vis[j]]===sel){ctx.strokeStyle='#fff';ctx.lineWidth=2;ctx.beginPath();ctx.arc(vis[j+1],vis[j+2],rad+5,0,TAU);ctx.stroke()}}
}
function loop(){
  if(tgt){var dl=tgt.lon-lon0;while(dl>Math.PI)dl-=TAU;while(dl<-Math.PI)dl+=TAU;lon0+=dl*0.12;lat0+=(tgt.lat-lat0)*0.12;zoom+=(tgt.zoom-zoom)*0.12;need=true;if(Math.abs(dl)<0.002&&Math.abs(tgt.lat-lat0)<0.002&&Math.abs(tgt.zoom-zoom)<0.02)tgt=null}
  else if(auto&&!document.hidden){lon0+=0.0015;need=true}
  if(need&&W){need=false;draw()}
  requestAnimationFrame(loop)}
var hls=null,vidOn=false;
function loadImg(){if(!sel||(sel[5]===2&&!sel[9])||vidOn)return;var im=$('gimg');$('gerr').hidden=true;im.hidden=false;im.src='/flowcdn/cam/'+sel[0]+'?t='+Date.now()}
$('gimg').onerror=function(){this.hidden=true;$('gerr').textContent='No picture from this camera right now.';$('gerr').hidden=false};
function stopVid(){var v=$('gvid');if(hls){hls.destroy();hls=null}v.pause();v.removeAttribute('src');v.load();v.hidden=true;vidOn=false;$('gvb').textContent='▶ Live video'}
function vidFail(){stopVid();$('gimg').hidden=true;$('gerr').textContent='No video from this camera right now.';$('gerr').hidden=false}
function withHls(cb){if(window.Hls)return cb();var s=document.createElement('script');s.src='/flowcdn/vendor/hlsjs/hls.min.js';s.onload=cb;s.onerror=vidFail;document.head.appendChild(s)}
function startVid(){var c=sel,v=$('gvid'),base='/flowcdn/camv/'+c[0]+'/';vidOn=true;$('gerr').hidden=true;$('gimg').hidden=true;v.hidden=false;$('gvb').textContent='■ Back to the picture';v.onerror=vidFail;
  if(c[8]===1){v.loop=true;v.src=base+'v.mp4';v.play().catch(function(){})}
  else withHls(function(){if(sel!==c||!vidOn)return;if(window.Hls&&Hls.isSupported()){hls=new Hls();hls.on(Hls.Events.ERROR,function(e,d){if(d&&d.fatal)vidFail()});hls.loadSource(base+'index.m3u8');hls.attachMedia(v);v.play().catch(function(){})}else if(v.canPlayType('application/vnd.apple.mpegurl')){v.src=base+'index.m3u8';v.play().catch(function(){})}else vidFail()})}
$('gvb').onclick=function(){if(vidOn){stopVid();loadImg()}else startVid()};
function open(c){stopVid();sel=c;auto=false;$('gp').hidden=false;$('gt').textContent=c[1];$('gpl').textContent=c[2];var s=srcs[c[6]]||['',''];$('gcr').textContent=s[1];$('glink').href=c[7];$('glink').textContent='Open on '+s[0];
  $('gvb').hidden=!c[8];clearInterval(tid);
  if(c[5]===2&&!c[9]){$('gimg').hidden=true;$('gerr').textContent='The first webcam in the world watched a coffee pot in the Trojan Room of the Cambridge Computer Laboratory from 1991 to 2001, so people on the Cambridge network could see if there was coffee. It is switched off now.';$('gerr').hidden=false}
  else if(!c[9]&&c[8]){$('gimg').hidden=true;startVid()}
  else{loadImg();tid=setInterval(loadImg,60000)}need=true}
function close(){stopVid();sel=null;$('gp').hidden=true;clearInterval(tid);need=true}
$('gx').onclick=close;
function fly(c,z){tgt={lon:c[4]*Math.PI/180,lat:c[3]*Math.PI/180,zoom:z};auto=false}
function pick(x,y){var best=-1,bd=15*15;for(var j=0;j<vis.length;j+=3){var dx=vis[j+1]-x,dy=vis[j+2]-y,d=dx*dx+dy*dy;if(d<bd){bd=d;best=vis[j]}}return best}
cv.addEventListener('pointerdown',function(e){cv.setPointerCapture(e.pointerId);ptr[e.pointerId]={x:e.clientX,y:e.clientY};moved=0;auto=false;tgt=null;var ids=Object.keys(ptr);if(ids.length===2){var a=ptr[ids[0]],b=ptr[ids[1]];pinch=Math.hypot(a.x-b.x,a.y-b.y)}});
cv.addEventListener('pointermove',function(e){var p=ptr[e.pointerId];if(!p)return;var ids=Object.keys(ptr);
  if(ids.length===2){p.x=e.clientX;p.y=e.clientY;var a=ptr[ids[0]],b=ptr[ids[1]],d=Math.hypot(a.x-b.x,a.y-b.y);if(pinch>0)zoom=Math.min(60,Math.max(0.8,zoom*d/pinch));pinch=d;moved=99;need=true;return}
  var dx=e.clientX-p.x,dy=e.clientY-p.y;p.x=e.clientX;p.y=e.clientY;moved+=Math.abs(dx)+Math.abs(dy);
  lon0-=dx/R/Math.max(0.15,cp0);lat0=Math.max(-1.45,Math.min(1.45,lat0+dy/R));step=zoom<2?2:1;need=true});
function up(e){var p=ptr[e.pointerId];delete ptr[e.pointerId];pinch=0;step=1;need=true;if(p&&moved<6){var b=cv.getBoundingClientRect();var i=pick(e.clientX-b.left,e.clientY-b.top);if(i>=0){open(cams[i]);fly(cams[i],Math.max(zoom,3))}}}
cv.addEventListener('pointerup',up);cv.addEventListener('pointercancel',function(e){delete ptr[e.pointerId];pinch=0;step=1});
cv.addEventListener('wheel',function(e){e.preventDefault();auto=false;zoom=Math.min(60,Math.max(0.8,zoom*Math.exp(-e.deltaY*0.0015)));need=true},{passive:false});
function tog(id,k){$(id).onclick=function(){show[k]=show[k]?0:1;this.setAttribute('aria-pressed',show[k]?'true':'false');need=true}}
tog('gr',0);tog('gv',1);
$('gm').onclick=function(){var pool=[];cams.forEach(function(c){if(show[c[5]])pool.push(c)});if(!pool.length)return;var c=pool[Math.floor(Math.random()*pool.length)];open(c);fly(c,8)};
window.addEventListener('resize',size);
function j(u){return fetch(u).then(function(r){return r.json()})}
Promise.all([j('/flowcdn/ne/countries.geojson'),j('/flowcdn/ne/lakes.geojson'),j('/api/cameras')]).then(function(d){
  land=rings(d[0]);lakes=rings(d[1]);cams=d[2].c;srcs=d[2].s;csp=new Float32Array(cams.length*4);
  for(var i=0;i<cams.length;i++){var l=cams[i][4]*Math.PI/180,q=cams[i][3]*Math.PI/180;csp[4*i]=Math.sin(l);csp[4*i+1]=Math.cos(l);csp[4*i+2]=Math.sin(q);csp[4*i+3]=Math.cos(q)}
  $('gload').hidden=true;$('gcount').textContent=cams.filter(function(c){return c[5]!==2}).length.toLocaleString('en-GB')+' public cameras · '+cams.filter(function(c){return c[8]}).length.toLocaleString('en-GB')+' with video · the violet dots are the first webcam in the world (switched off) and the oldest one still running';size();
}).catch(function(){$('gload').textContent='The earth could not be loaded.'});
size();requestAnimationFrame(loop);
})();
</script>`

func webcamsSearch(w http.ResponseWriter, r *http.Request, q string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(shell("Public cameras - Flowsearch", `<main class="wrap" style="max-width:1100px;margin:0 auto;padding:16px 14px">`+logoHTML()+`<div style="height:12px"></div>`+tabNav(q, "webcams")+camCSS+camBody+camJS+`</main>`)))
}
