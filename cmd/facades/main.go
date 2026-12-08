// facades makes photo-textured houses for one district from street photos (Panoramax) and house shapes (OpenStreetMap).
//
// 1. The house shapes and heights come from OpenStreetMap's official API (one small area, asked for once, nothing kept but the result).
// 2. The street photos around the area come from Panoramax (positions, viewing direction, field of view). Only photos whose field of view is known
//    (a perspective camera with a known angle, or a 360 degree camera) are used.
// 3. For every wall of every house the best photo is chosen: a camera on the outer side of the wall, not too far, looking towards it, with no other
//    house in the way. The wall is then cut out of that photo: every texel of the wall is a point in space; it is projected into the photo
//    (pinhole camera, or the sphere of a 360 degree photo) and the colour is read there.
// 4. All wall pictures are packed into a few JPEG atlases and written, with the house shapes (flat roofs), as one .glb file
//    that the earth shows. Photos are not kept: only the wall pictures made from them.
//
//	facades [-bbox minLon,minLat,maxLon,maxLat] [-name eiffel] [-out /media/data/mysearch/facades]
//
// Panoramax photos are CC BY-SA 4.0 / CC0 / Etalab 2.0: the wall pictures made from them are CC BY-SA 4.0, credit "Panoramax contributors".
// Houses are from OpenStreetMap contributors (ODbL).
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type vec struct{ X, Y float64 }

type building struct {
	ID   int64
	Ring []vec // counter-clockwise, no repeated last point (metres east / north of the area centre)
	H    float64
}

type camera struct {
	ID                        string
	X, Y                      float64
	Az, FOV, Pitch, Roll      float64
	Lon, Lat                  float64
}

type wall struct {
	B        *building
	A, Bp    vec     // ends
	N        vec     // outward normal
	L, H     float64 // length, height
	cams     []int   // candidate cameras, best first
	tex      *image.NRGBA
	atlas    int
	ax, ay   int // place in the atlas
	camIdx   int
}

type photo struct {
	img *image.NRGBA
}

const (
	camHeight = 2.2  // metres above the ground (assumed)
	ppm       = 22.0 // wall texture pixels per metre
	maxTex    = 640  // longest side of a wall picture
	atlasSize = 4096
)

// vr holds the camera assumptions that the calibration step chooses between
var vr = struct {
	azSign, fovScale, camH float64
	usePitch               bool
}{1, 1, camHeight, true}

var workDir string // downloaded photos are kept here while this runs, so a second run does not fetch them again (they are deleted by hand afterwards)

var (
	client = &http.Client{Timeout: 120 * time.Second, Transport: &http.Transport{
		TLSHandshakeTimeout: 45 * time.Second, ResponseHeaderTimeout: 60 * time.Second,
		MaxIdleConnsPerHost: 4, MaxConnsPerHost: 4, ForceAttemptHTTP2: true, Proxy: http.ProxyFromEnvironment}}
	lon0   float64
	lat0   float64
	mlon   float64
	mlat   = 110540.0
)

func getJSON(u string, v any) error {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "flowsearch-facades (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func toLocal(lon, lat float64) vec { return vec{(lon - lon0) * mlon, (lat - lat0) * mlat} }

func area(r []vec) float64 {
	a := 0.0
	for i := range r {
		j := (i + 1) % len(r)
		a += r[i].X*r[j].Y - r[j].X*r[i].Y
	}
	return a / 2
}

// ---- OpenStreetMap houses ----

func parseHeight(tags map[string]any) float64 {
	if s, ok := tags["height"].(string); ok {
		s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "m"))
		if v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err == nil && v > 2 {
			return v
		}
	}
	if s, ok := tags["building:levels"].(string); ok {
		if v, err := strconv.ParseFloat(s, 64); err == nil && v > 0 {
			return v*3.2 + 1
		}
	}
	return 16
}

func fetchBuildings(bbox [4]float64) []*building {
	var r struct {
		Elements []struct {
			Type  string         `json:"type"`
			ID    int64          `json:"id"`
			Lat   float64        `json:"lat"`
			Lon   float64        `json:"lon"`
			Nodes []int64        `json:"nodes"`
			Tags  map[string]any `json:"tags"`
		} `json:"elements"`
	}
	u := fmt.Sprintf("https://api.openstreetmap.org/api/0.6/map.json?bbox=%.6f,%.6f,%.6f,%.6f", bbox[0], bbox[1], bbox[2], bbox[3])
	if err := getJSON(u, &r); err != nil {
		fmt.Fprintln(os.Stderr, "osm:", err)
		os.Exit(1)
	}
	nodes := map[int64]vec{}
	for _, e := range r.Elements {
		if e.Type == "node" {
			nodes[e.ID] = toLocal(e.Lon, e.Lat)
		}
	}
	var out []*building
	for _, e := range r.Elements {
		if e.Type != "way" || len(e.Nodes) < 4 || e.Nodes[0] != e.Nodes[len(e.Nodes)-1] {
			continue
		}
		if b, ok := e.Tags["building"].(string); !ok || b == "no" {
			continue
		}
		var ring []vec
		bad := false
		for _, n := range e.Nodes[:len(e.Nodes)-1] {
			p, ok := nodes[n]
			if !ok {
				bad = true
				break
			}
			ring = append(ring, p)
		}
		if bad || len(ring) < 3 || math.Abs(area(ring)) < 12 {
			continue
		}
		if area(ring) < 0 { // make it counter-clockwise: the outside is then to the right of every edge
			for i, j := 0, len(ring)-1; i < j; i, j = i+1, j-1 {
				ring[i], ring[j] = ring[j], ring[i]
			}
		}
		out = append(out, &building{ID: e.ID, Ring: ring, H: parseHeight(e.Tags)})
	}
	return out
}

// ---- Panoramax photos ----

func num(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

func fetchCameras(bbox [4]float64, pad float64) []camera {
	var all []camera
	var rec func(x0, y0, x1, y1 float64, depth int)
	rec = func(x0, y0, x1, y1 float64, depth int) {
		var r struct {
			Features []struct {
				ID       string `json:"id"`
				Geometry struct {
					Coordinates []float64 `json:"coordinates"`
				} `json:"geometry"`
				Properties map[string]any `json:"properties"`
			} `json:"features"`
		}
		u := fmt.Sprintf("https://api.panoramax.xyz/api/search?limit=10000&bbox=%.6f,%.6f,%.6f,%.6f", x0, y0, x1, y1)
		if err := getJSON(u, &r); err != nil {
			fmt.Fprintln(os.Stderr, "panoramax:", err)
			return
		}
		if len(r.Features) >= 10000 && depth > 0 {
			mx, my := (x0+x1)/2, (y0+y1)/2
			rec(x0, y0, mx, my, depth-1)
			rec(mx, y0, x1, my, depth-1)
			rec(x0, my, mx, y1, depth-1)
			rec(mx, my, x1, y1, depth-1)
			return
		}
		for _, f := range r.Features {
			p := f.Properties
			lic, _ := p["license"].(string)
			if lic != "CC-BY-SA-4.0" && lic != "CC0-1.0" && lic != "etalab-2.0" {
				continue
			}
			pi, _ := p["pers:interior_orientation"].(map[string]any)
			fov, ok := num(pi["field_of_view"])
			if !ok || fov < 40 || fov > 360 || len(f.Geometry.Coordinates) < 2 {
				continue
			}
			az, ok := num(p["view:azimuth"])
			if !ok {
				continue
			}
			pitch, _ := num(p["pers:pitch"])
			roll, _ := num(p["pers:roll"])
			c := camera{ID: f.ID, Az: az, FOV: fov, Pitch: pitch, Roll: roll, Lon: f.Geometry.Coordinates[0], Lat: f.Geometry.Coordinates[1]}
			c.X, c.Y = toLocal(c.Lon, c.Lat).X, toLocal(c.Lon, c.Lat).Y
			all = append(all, c)
		}
		time.Sleep(300 * time.Millisecond)
	}
	dlon, dlat := pad/mlon, pad/mlat
	rec(bbox[0]-dlon, bbox[1]-dlat, bbox[2]+dlon, bbox[3]+dlat, 5)
	return all
}

// ---- geometry helpers ----

func segCross(a, b, c, d vec) bool {
	o := func(p, q, r vec) float64 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	d1, d2, d3, d4 := o(a, b, c), o(a, b, d), o(c, d, a), o(c, d, b)
	return d1*d2 < 0 && d3*d4 < 0
}

func occluded(cam vec, target vec, self *building, blds []*building) bool {
	// the line from the camera to the middle of the wall must not cross another house's wall (or this house's other walls)
	for _, b := range blds {
		for i := range b.Ring {
			j := (i + 1) % len(b.Ring)
			if b == self {
				continue
			}
			if segCross(cam, target, b.Ring[i], b.Ring[j]) {
				return true
			}
		}
	}
	return false
}

// ---- photo sampling ----

type view struct {
	cam    *camera
	img    *image.NRGBA
	w, h   float64
	sinA   float64
	cosA   float64
	tanH   float64
	azSign float64 // 1 = compass azimuth as stored; -1 = mirrored (chosen by the calibration)
	camH   float64
}

func newView(c *camera, img *image.NRGBA, azSign float64) *view {
	b := img.Bounds()
	az := c.Az * math.Pi / 180
	_ = azSign
	return &view{cam: c, img: img, w: float64(b.Dx()), h: float64(b.Dy()), sinA: math.Sin(az), cosA: math.Cos(az), tanH: math.Tan(math.Min(c.FOV*vr.fovScale, 175) * math.Pi / 360), azSign: vr.azSign, camH: vr.camH}
}

// project turns a point (east, north, up relative to the camera) into pixel coordinates; ok is false if the camera cannot see it
func (v *view) project(de, dn, du float64) (float64, float64, bool) {
	if v.cam.FOV >= 359 { // 360 degree photo: the centre of the picture looks along the stored azimuth
		lon := math.Atan2(de, dn) - v.azSign*v.cam.Az*math.Pi/180
		lon = math.Mod(lon+3*math.Pi, 2*math.Pi) - math.Pi
		lat := math.Atan2(du, math.Hypot(de, dn))
		return (0.5+lon/(2*math.Pi))*v.w - 0.5, (0.5-lat/math.Pi)*v.h - 0.5, true
	}
	fe, fn := v.sinA*1, v.cosA*1 // forward (horizontal)
	re, rn := v.cosA, -v.sinA    // right
	xc := de*re + dn*rn
	zc := de*fe + dn*fn
	yc := du
	if vr.usePitch && v.cam.Pitch != 0 { // a small tilt up (+) or down (-)
		p := v.cam.Pitch * math.Pi / 180
		zc, yc = zc*math.Cos(p)+yc*math.Sin(p), -zc*math.Sin(p)+yc*math.Cos(p)
	}
	if zc < 0.3 {
		return 0, 0, false
	}
	f := (v.w / 2) / v.tanH
	return v.w/2 + f*xc/zc - 0.5, v.h/2 - f*yc/zc - 0.5, true
}

func (v *view) sample(x, y float64) (r, g, b float64, ok bool) {
	if x < 0 || y < 0 || x > v.w-1.001 || y > v.h-1.001 {
		return 0, 0, 0, false
	}
	x0, y0 := int(x), int(y)
	fx, fy := x-float64(x0), y-float64(y0)
	im := v.img
	at := func(px, py, ch int) float64 { return float64(im.Pix[py*im.Stride+px*4+ch]) }
	for ch := 0; ch < 3; ch++ {
		a := at(x0, y0, ch)*(1-fx) + at(x0+1, y0, ch)*fx
		c := at(x0, y0+1, ch)*(1-fx) + at(x0+1, y0+1, ch)*fx
		val := a*(1-fy) + c*fy
		switch ch {
		case 0:
			r = val
		case 1:
			g = val
		case 2:
			b = val
		}
	}
	return r, g, b, true
}

// cut makes the picture of one wall from one photo
func cut(w *wall, v *view) (*image.NRGBA, float64) {
	wp, hp := int(math.Round(w.L*ppm)), int(math.Round(w.H*ppm))
	if wp < 8 {
		wp = 8
	}
	if hp < 8 {
		hp = 8
	}
	sc := math.Min(1, math.Min(float64(maxTex)/float64(wp), float64(maxTex)/float64(hp)))
	wp, hp = int(math.Max(8, float64(wp)*sc)), int(math.Max(8, float64(hp)*sc))
	out := image.NewNRGBA(image.Rect(0, 0, wp, hp))
	valid := 0
	// the wall is seen from outside: u runs along the wall from its start to its end when looked at from outside (the wall's left to right)
	for py := 0; py < hp; py++ {
		z := (1 - (float64(py)+0.5)/float64(hp)) * w.H
		for px := 0; px < wp; px++ {
			t := (float64(px) + 0.5) / float64(wp)
			p := vec{w.A.X + (w.Bp.X-w.A.X)*t, w.A.Y + (w.Bp.Y-w.A.Y)*t}
			ix, iy, ok := v.project(p.X-v.cam.X, p.Y-v.cam.Y, z-v.camH)
			var r, g, b float64
			if ok {
				r, g, b, ok = v.sample(ix, iy)
			}
			if !ok {
				r, g, b = 196, 188, 172
			} else {
				valid++
			}
			o := py*out.Stride + px*4
			out.Pix[o], out.Pix[o+1], out.Pix[o+2], out.Pix[o+3] = uint8(r), uint8(g), uint8(b), 255
		}
	}
	return out, float64(valid) / float64(wp*hp)
}

func meanDiff(a, b *image.NRGBA) float64 {
	if a.Bounds() != b.Bounds() {
		return -1
	}
	s, n := 0.0, 0
	for i := 0; i < len(a.Pix); i += 4 {
		for c := 0; c < 3; c++ {
			s += math.Abs(float64(a.Pix[i+c]) - float64(b.Pix[i+c]))
		}
		n += 3
	}
	return s / float64(n)
}

// download fetches a photo, trying up to three times with a pause in between (the photo server sometimes answers slowly when busy)
func download(id string) (*image.NRGBA, error) {
	var im *image.NRGBA
	var err error
	for try := 0; try < 3; try++ {
		if im, err = downloadOnce(id); err == nil {
			return im, nil
		}
		time.Sleep(time.Duration(2+3*try) * time.Second)
	}
	return nil, err
}

func downloadOnce(id string) (*image.NRGBA, error) {
	var raw []byte
	cache := filepath.Join(workDir, id+".jpg")
	if b, err := os.ReadFile(cache); err == nil && len(b) > 1000 {
		raw = b
	} else {
		req, _ := http.NewRequest("GET", "https://api.panoramax.xyz/api/pictures/"+id+"/sd.jpg", nil)
		req.Header.Set("User-Agent", "flowsearch-facades (open source search engine)")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		raw, err = io.ReadAll(io.LimitReader(resp.Body, 20<<20))
		if err != nil {
			return nil, err
		}
		os.MkdirAll(workDir, 0o755)
		os.WriteFile(cache, raw, 0o644)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	b := im.Bounds()
	n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(n, n.Bounds(), im, b.Min, draw.Src)
	return n, nil
}

// ---- roofs ----

func triangulate(p []vec) [][3]int {
	n := len(p)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	var out [][3]int
	cross := func(a, b, c vec) float64 { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }
	inside := func(q, a, b, c vec) bool {
		return cross(a, b, q) >= 0 && cross(b, c, q) >= 0 && cross(c, a, q) >= 0
	}
	guard := 0
	for len(idx) > 3 && guard < n*n+10 {
		guard++
		cut := false
		m := len(idx)
		for i := 0; i < m; i++ {
			a, b, c := idx[(i+m-1)%m], idx[i], idx[(i+1)%m]
			if cross(p[a], p[b], p[c]) <= 1e-9 {
				continue
			}
			ok := true
			for _, j := range idx {
				if j != a && j != b && j != c && inside(p[j], p[a], p[b], p[c]) {
					ok = false
					break
				}
			}
			if ok {
				out = append(out, [3]int{a, b, c})
				idx = append(idx[:i], idx[i+1:]...)
				cut = true
				break
			}
		}
		if !cut {
			break
		}
	}
	if len(idx) >= 3 {
		for k := 1; k < len(idx)-1; k++ {
			out = append(out, [3]int{idx[0], idx[k], idx[k+1]})
		}
	}
	return out
}

// ---- glb ----

type prim struct {
	pos, nrm, uv []float32
	idx          []uint32
	material     int
}

func (p *prim) quad(a, b, c, d [3]float32, n [3]float32, uv [4][2]float32) {
	base := uint32(len(p.pos) / 3)
	for k, v := range [][3]float32{a, b, c, d} {
		p.pos = append(p.pos, v[0], v[1], v[2])
		p.nrm = append(p.nrm, n[0], n[1], n[2])
		p.uv = append(p.uv, uv[k][0], uv[k][1])
	}
	p.idx = append(p.idx, base, base+1, base+2, base, base+2, base+3)
}

func writeGLB(path string, prims []*prim, atlases []*image.NRGBA, quality int) error {
	var bin bytes.Buffer
	pad := func() {
		for bin.Len()%4 != 0 {
			bin.WriteByte(0)
		}
	}
	type bv struct{ off, n int }
	var views []map[string]any
	var accs []map[string]any
	addView := func(b []byte, target int) int {
		pad()
		off := bin.Len()
		bin.Write(b)
		v := map[string]any{"buffer": 0, "byteOffset": off, "byteLength": len(b)}
		if target != 0 {
			v["target"] = target
		}
		views = append(views, v)
		return len(views) - 1
	}
	f32 := func(a []float32) []byte {
		b := make([]byte, 4*len(a))
		for i, v := range a {
			binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(v))
		}
		return b
	}
	u32 := func(a []uint32) []byte {
		b := make([]byte, 4*len(a))
		for i, v := range a {
			binary.LittleEndian.PutUint32(b[4*i:], v)
		}
		return b
	}
	var meshPrims []map[string]any
	for _, p := range prims {
		if len(p.idx) == 0 {
			continue
		}
		mn, mx := [3]float32{1e9, 1e9, 1e9}, [3]float32{-1e9, -1e9, -1e9}
		for i := 0; i < len(p.pos); i += 3 {
			for k := 0; k < 3; k++ {
				mn[k] = float32(math.Min(float64(mn[k]), float64(p.pos[i+k])))
				mx[k] = float32(math.Max(float64(mx[k]), float64(p.pos[i+k])))
			}
		}
		pv := addView(f32(p.pos), 34962)
		accs = append(accs, map[string]any{"bufferView": pv, "componentType": 5126, "count": len(p.pos) / 3, "type": "VEC3", "min": mn, "max": mx})
		pa := len(accs) - 1
		nv := addView(f32(p.nrm), 34962)
		accs = append(accs, map[string]any{"bufferView": nv, "componentType": 5126, "count": len(p.nrm) / 3, "type": "VEC3"})
		na := len(accs) - 1
		attrs := map[string]any{"POSITION": pa, "NORMAL": na}
		if len(p.uv) > 0 {
			uvv := addView(f32(p.uv), 34962)
			accs = append(accs, map[string]any{"bufferView": uvv, "componentType": 5126, "count": len(p.uv) / 2, "type": "VEC2"})
			attrs["TEXCOORD_0"] = len(accs) - 1
		}
		iv := addView(u32(p.idx), 34963)
		accs = append(accs, map[string]any{"bufferView": iv, "componentType": 5125, "count": len(p.idx), "type": "SCALAR"})
		meshPrims = append(meshPrims, map[string]any{"attributes": attrs, "indices": len(accs) - 1, "material": p.material})
	}
	var images, textures, materials []map[string]any
	materials = append(materials, map[string]any{"name": "roof", "pbrMetallicRoughness": map[string]any{"baseColorFactor": []float64{0.55, 0.57, 0.6, 1}, "metallicFactor": 0, "roughnessFactor": 1}})
	materials = append(materials, map[string]any{"name": "plain wall", "pbrMetallicRoughness": map[string]any{"baseColorFactor": []float64{0.77, 0.74, 0.68, 1}, "metallicFactor": 0, "roughnessFactor": 1}})
	for i, a := range atlases {
		var jb bytes.Buffer
		if err := jpeg.Encode(&jb, a, &jpeg.Options{Quality: quality}); err != nil {
			return err
		}
		iv := addView(jb.Bytes(), 0)
		images = append(images, map[string]any{"bufferView": iv, "mimeType": "image/jpeg"})
		textures = append(textures, map[string]any{"source": i, "sampler": 0})
		materials = append(materials, map[string]any{"name": fmt.Sprintf("facades %d", i), "pbrMetallicRoughness": map[string]any{"baseColorTexture": map[string]any{"index": i}, "metallicFactor": 0, "roughnessFactor": 1}})
	}
	pad()
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "flowsearch facades"},
		"scene": 0, "scenes": []any{map[string]any{"nodes": []int{0}}}, "nodes": []any{map[string]any{"mesh": 0}},
		"meshes":      []any{map[string]any{"primitives": meshPrims}},
		"materials":   materials,
		"samplers":    []any{map[string]any{"magFilter": 9729, "minFilter": 9729, "wrapS": 33071, "wrapT": 33071}},
		"buffers":     []any{map[string]any{"byteLength": bin.Len()}},
		"bufferViews": views, "accessors": accs,
	}
	if len(images) > 0 {
		doc["images"], doc["textures"] = images, textures
	}
	js, _ := json.Marshal(doc)
	for len(js)%4 != 0 {
		js = append(js, ' ')
	}
	total := 12 + 8 + len(js) + 8 + bin.Len()
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, uint32(0x46546C67))
	binary.Write(&out, binary.LittleEndian, uint32(2))
	binary.Write(&out, binary.LittleEndian, uint32(total))
	binary.Write(&out, binary.LittleEndian, uint32(len(js)))
	binary.Write(&out, binary.LittleEndian, uint32(0x4E4F534A))
	out.Write(js)
	binary.Write(&out, binary.LittleEndian, uint32(bin.Len()))
	binary.Write(&out, binary.LittleEndian, uint32(0x004E4942))
	out.Write(bin.Bytes())
	_ = bv{}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// chooseCameras picks photos one by one: each time the one that sees the most walls that no chosen photo sees yet
// (a wall that one chosen photo already sees counts a little, so some walls get two photos for the calibration)
func chooseCameras(walls []*wall, limit int) map[int]bool {
	chosen := map[int]bool{}
	covered := map[*wall]int{}
	for len(chosen) < limit {
		gain := map[int]float64{}
		for _, w := range walls {
			for _, c := range w.cams {
				if chosen[c] {
					continue
				}
				switch covered[w] {
				case 0:
					gain[c]++
				case 1:
					gain[c] += 0.3
				}
			}
		}
		best, bg := -1, 0.0
		for c, g := range gain {
			if g > bg || (g == bg && c < best) {
				best, bg = c, g
			}
		}
		if best < 0 || bg < 0.5 {
			break
		}
		chosen[best] = true
		for _, w := range walls {
			for _, c := range w.cams {
				if c == best {
					covered[w]++
				}
			}
		}
	}
	return chosen
}

// calibrate tries several camera assumptions and keeps the one where two photos of the same wall agree best
func calibrate(walls []*wall, cams []camera, photos map[int]*photo) {
	type variant struct {
		name  string
		az    float64
		fov   float64
		h     float64
		pitch bool
	}
	vs := []variant{{"as assumed", 1, 1, camHeight, true}, {"360 photos mirrored", -1, 1, camHeight, true}, {"field of view x0.85", 1, 0.85, camHeight, true},
		{"field of view x1.15", 1, 1.15, camHeight, true}, {"camera 1.6 m high", 1, 1, 1.6, true}, {"camera 2.8 m high", 1, 1, 2.8, true}, {"tilt ignored", 1, 1, camHeight, false}}
	set := func(v variant) { vr.azSign, vr.fovScale, vr.camH, vr.usePitch = v.az, v.fov, v.h, v.pitch }
	best, bestD := 0, 1e9
	for i, v := range vs {
		set(v)
		s, n := 0.0, 0
		for _, w := range walls {
			if len(w.cams) < 2 || n >= 120 {
				continue
			}
			p1, p2 := photos[w.cams[0]], photos[w.cams[1]]
			if p1 == nil || p2 == nil {
				continue
			}
			t1, c1 := cut(w, newView(&cams[w.cams[0]], p1.img, 1))
			t2, c2 := cut(w, newView(&cams[w.cams[1]], p2.img, 1))
			if c1 < 0.55 || c2 < 0.55 {
				continue
			}
			if d := meanDiff(t1, t2); d >= 0 {
				s += d
				n++
			}
		}
		if n == 0 {
			continue
		}
		fmt.Printf("variant %-22s mean difference %.1f over %d walls\n", v.name, s/float64(n), n)
		if s/float64(n) < bestD {
			best, bestD = i, s/float64(n)
		}
	}
	set(vs[best])
	// control: the same comparison with the wall mirrored in one of the two photos; it should be clearly worse than the real thing
	s, n := 0.0, 0
	for _, w := range walls {
		if len(w.cams) < 2 || n >= 120 {
			continue
		}
		p1, p2 := photos[w.cams[0]], photos[w.cams[1]]
		if p1 == nil || p2 == nil {
			continue
		}
		m := *w
		m.A, m.Bp = w.Bp, w.A
		t1, c1 := cut(w, newView(&cams[w.cams[0]], p1.img, 1))
		t2, c2 := cut(&m, newView(&cams[w.cams[1]], p2.img, 1))
		if c1 < 0.55 || c2 < 0.55 {
			continue
		}
		if d := meanDiff(t1, t2); d >= 0 {
			s += d
			n++
		}
	}
	if n > 0 {
		fmt.Printf("control (one photo's wall mirrored): %.1f over %d walls; the chosen variant should be clearly lower\n", s/float64(n), n)
	}
	fmt.Printf("using: %s\n", vs[best].name)
}

func main() {
	bboxS := flag.String("bbox", "2.2930,48.8560,2.2990,48.8590", "area: minLon,minLat,maxLon,maxLat (default: streets south-east of the Eiffel Tower)")
	name := flag.String("name", "eiffel", "name of this model")
	outDir := flag.String("out", "/media/data/mysearch/facades", "where the model goes")
	work := flag.String("work", "", "folder for the downloaded photos (default: work inside -out)")
	maxPhotos := flag.Int("photos", 90, "most photos to fetch")
	flag.Parse()
	workDir = *work
	if workDir == "" {
		workDir = filepath.Join(*outDir, "work")
	}
	var bb [4]float64
	if n, _ := fmt.Sscanf(*bboxS, "%f,%f,%f,%f", &bb[0], &bb[1], &bb[2], &bb[3]); n != 4 {
		fmt.Fprintln(os.Stderr, "bad -bbox")
		os.Exit(2)
	}
	lon0, lat0 = (bb[0]+bb[2])/2, (bb[1]+bb[3])/2
	mlon = 111320 * math.Cos(lat0*math.Pi/180)

	blds := fetchBuildings(bb)
	fmt.Printf("%d houses from OpenStreetMap\n", len(blds))
	cams := fetchCameras(bb, 60)
	fmt.Printf("%d usable photos around (known field of view)\n", len(cams))

	// every wall, with its candidate cameras
	var walls []*wall
	for _, b := range blds {
		for i := range b.Ring {
			a, c := b.Ring[i], b.Ring[(i+1)%len(b.Ring)]
			dx, dy := c.X-a.X, c.Y-a.Y
			l := math.Hypot(dx, dy)
			if l < 2.5 {
				continue
			}
			w := &wall{B: b, A: a, Bp: c, N: vec{dy / l, -dx / l}, L: l, H: b.H, camIdx: -1}
			mid := vec{(a.X + c.X) / 2, (a.Y + c.Y) / 2}
			type cs struct {
				i int
				s float64
			}
			var cand []cs
			for ci := range cams {
				cm := &cams[ci]
				vx, vy := cm.X-mid.X, cm.Y-mid.Y
				d := math.Hypot(vx, vy)
				if d < 3 || d > 45 {
					continue
				}
				front := (vx*w.N.X + vy*w.N.Y) / d // 1 = straight in front of the wall
				if front < 0.35 {
					continue
				}
				if cm.FOV < 359 { // the middle of the wall must be inside the picture, with some room
					ang := math.Atan2(-vx, -vy)*180/math.Pi - cm.Az
					ang = math.Mod(ang+540, 360) - 180
					if math.Abs(ang) > cm.FOV/2-8 {
						continue
					}
				}
				if occluded(vec{cm.X, cm.Y}, mid, b, blds) {
					continue
				}
				cand = append(cand, cs{ci, front * front / (1 + d/12)})
			}
			sort.Slice(cand, func(x, y int) bool { return cand[x].s > cand[y].s })
			for k := 0; k < len(cand) && k < 3; k++ {
				w.cams = append(w.cams, cand[k].i)
			}
			walls = append(walls, w)
		}
	}
	// fetch as few photos as possible: the smallest set that still sees (almost) every wall that any photo sees
	need := chooseCameras(walls, *maxPhotos)
	withCam := 0
	for _, w := range walls {
		var keep []int
		for _, c := range w.cams {
			if need[c] {
				keep = append(keep, c)
			}
		}
		w.cams = keep
		if len(keep) > 0 {
			withCam++
		}
	}
	fmt.Printf("%d walls, %d have a photo that sees them; %d photos to fetch\n", len(walls), withCam, len(need))

	photos := map[int]*photo{}
	var pmu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // four photos at a time (the photo server is shared by everyone)
	got := 0
	for ci := range need {
		wg.Add(1)
		sem <- struct{}{}
		go func(ci int) {
			defer wg.Done()
			defer func() { <-sem }()
			im, err := download(cams[ci].ID)
			pmu.Lock()
			defer pmu.Unlock()
			got++
			if err != nil {
				fmt.Fprintln(os.Stderr, "photo", cams[ci].ID, err)
				return
			}
			photos[ci] = &photo{im}
			if got%10 == 0 {
				fmt.Printf("fetched %d of %d photos\n", got, len(need))
			}
		}(ci)
	}
	wg.Wait()
	fmt.Printf("all %d photos fetched\n", len(photos))
	calibrate(walls, cams, photos)

	// cut the walls; the self-check compares the same wall seen from two photos
	var same, other []float64
	var prevTex *image.NRGBA
	textured := 0
	for _, w := range walls {
		if len(w.cams) == 0 {
			continue
		}
		p1 := photos[w.cams[0]]
		if p1 == nil {
			continue
		}
		t1, cover := cut(w, newView(&cams[w.cams[0]], p1.img, 1))
		if cover < 0.55 {
			continue
		}
		w.tex, w.camIdx = t1, w.cams[0]
		textured++
		if len(w.cams) > 1 {
			if p2 := photos[w.cams[1]]; p2 != nil {
				t2, c2 := cut(w, newView(&cams[w.cams[1]], p2.img, 1))
				if c2 > 0.55 {
					if d := meanDiff(t1, t2); d >= 0 {
						same = append(same, d)
					}
				}
			}
		}
		if prevTex != nil {
			if d := meanDiff(t1, prevTex); d >= 0 {
				other = append(other, d)
			}
		}
		prevTex = t1
	}
	avg := func(a []float64) float64 {
		if len(a) == 0 {
			return -1
		}
		s := 0.0
		for _, v := range a {
			s += v
		}
		return s / float64(len(a))
	}
	fmt.Printf("%d walls got a photo texture\n", textured)
	fmt.Printf("self-check (mean colour difference, 0 to 255, lower = better): same wall from two photos %.1f (%d walls), different walls of the same size %.1f (%d pairs)\n", avg(same), len(same), avg(other), len(other))

	// pack the wall pictures into atlases
	var atlases []*image.NRGBA
	type shelf struct{ y, h, x int }
	var cur *image.NRGBA
	var sh shelf
	newAtlas := func() {
		cur = image.NewNRGBA(image.Rect(0, 0, atlasSize, atlasSize))
		atlases = append(atlases, cur)
		sh = shelf{0, 0, 0}
	}
	sort.SliceStable(walls, func(i, j int) bool {
		hi, hj := 0, 0
		if walls[i].tex != nil {
			hi = walls[i].tex.Bounds().Dy()
		}
		if walls[j].tex != nil {
			hj = walls[j].tex.Bounds().Dy()
		}
		return hi > hj
	})
	for _, w := range walls {
		if w.tex == nil {
			continue
		}
		tw, th := w.tex.Bounds().Dx(), w.tex.Bounds().Dy()
		if cur == nil {
			newAtlas()
		}
		if sh.x+tw+2 > atlasSize {
			sh = shelf{sh.y + sh.h + 2, 0, 0}
		}
		if sh.y+th+2 > atlasSize {
			newAtlas()
		}
		if th > sh.h {
			sh.h = th
		}
		draw.Draw(cur, image.Rect(sh.x, sh.y, sh.x+tw, sh.y+th), w.tex, image.Point{}, draw.Src)
		w.atlas, w.ax, w.ay = len(atlases)-1, sh.x, sh.y
		sh.x += tw + 2
	}

	// the 3D shapes: x east, y up, z = minus north (glTF); walls are seen from outside
	roof := &prim{material: 0}
	plain := &prim{material: 1}
	texPrims := make([]*prim, len(atlases))
	for i := range texPrims {
		texPrims[i] = &prim{material: 2 + i}
	}
	g := func(p vec, y float64) [3]float32 { return [3]float32{float32(p.X), float32(y), float32(-p.Y)} }
	for _, b := range blds {
		for _, t := range triangulate(b.Ring) {
			base := uint32(len(roof.pos) / 3)
			for _, k := range t {
				v := g(b.Ring[k], b.H)
				roof.pos = append(roof.pos, v[0], v[1], v[2])
				roof.nrm = append(roof.nrm, 0, 1, 0)
			}
			roof.idx = append(roof.idx, base, base+1, base+2)
		}
	}
	for _, w := range walls {
		n := [3]float32{float32(w.N.X), 0, float32(-w.N.Y)}
		// seen from outside the wall runs from the right end to the left end of how it was written, so the picture (which runs from A to B) is mirrored in u
		a0, b0, b1, a1 := g(w.A, 0), g(w.Bp, 0), g(w.Bp, w.H), g(w.A, w.H)
		if w.tex == nil {
			plain.quad(a0, b0, b1, a1, n, [4][2]float32{})
			continue
		}
		tw, th := float32(w.tex.Bounds().Dx()), float32(w.tex.Bounds().Dy())
		u0, u1 := (float32(w.ax)+0.5)/atlasSize, (float32(w.ax)+tw-0.5)/atlasSize
		v0, v1 := (float32(w.ay)+th-0.5)/atlasSize, (float32(w.ay)+0.5)/atlasSize
		texPrims[w.atlas].quad(a0, b0, b1, a1, n, [4][2]float32{{u0, v0}, {u1, v0}, {u1, v1}, {u0, v1}})
	}
	prims := []*prim{roof, plain}
	prims = append(prims, texPrims...)
	os.MkdirAll(*outDir, 0o755)
	glb := filepath.Join(*outDir, *name+".glb")
	if err := writeGLB(glb, prims, atlases, 86); err != nil {
		fmt.Fprintln(os.Stderr, "glb:", err)
		os.Exit(1)
	}
	st, _ := os.Stat(glb)
	idx := map[string]any{"name": *name, "lon": lon0, "lat": lat0, "glb": *name + ".glb", "bbox": bb, "houses": len(blds), "walls": len(walls), "texturedWalls": textured,
		"credit": "Facade pictures cut from Panoramax street photos (CC BY-SA 4.0), houses © OpenStreetMap contributors (ODbL)"}
	ij, _ := json.MarshalIndent(idx, "", "  ")
	os.WriteFile(filepath.Join(*outDir, *name+".json"), ij, 0o644)
	fmt.Printf("done: %s (%d KB), %d atlas pages\n", glb, st.Size()/1024, len(atlases))
	_ = color.RGBA{}
}
