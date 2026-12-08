// skytiles makes our own "view from the sky" from Panoramax street photos only.
// A 360 degree photo (equirectangular) contains the ground around the camera. For every such photo the ground part is flattened onto a map:
// each pixel of the map, up to 12 m from the camera, is looked up in the photo along the line from the camera to that ground point
// (the camera is assumed to be 2.2 m above the ground). The patches of all photos along the streets are stitched into map tiles (Web Mercator,
// 256 x 256 px, zoom 19 is the finest, about 0.2 m per pixel in Paris) and the lower zoom levels are made by shrinking those.
// Tiles are PNG files: the colour is the ground, the alpha is how sure we are (128..255, higher = nearer to a camera); 0 means no data.
//
//	skytiles [-bbox minLon,minLat,maxLon,maxLat] [-max N]     make the finest tiles for the photos listed in streets.jsonl, then the lower zooms
//	skytiles -pyramid                                          only (re)make the lower zooms
//
// Only photos of a 2:1 shape (360 degree) are used; they are fetched from Panoramax one at a time by a few workers, and not kept.
// Panoramax photos are CC BY-SA 4.0 / CC0 / Etalab 2.0: the tiles are made from them and must credit "Panoramax contributors" (CC BY-SA 4.0).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type pt struct {
	I string  `json:"i"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
	A float64 `json:"a"`
}

const (
	zMax     = 19
	zMin     = 12
	tileSize = 256
)

var (
	outDir   = "/media/data/mysearch/skytiles"
	camH     = 2.2
	radius   = 12.0
	client   = &http.Client{Timeout: 90 * time.Second}
	tiles    = map[[2]int]*image.NRGBA{}
	tileLock sync.Mutex
)

func tilePath(z, x, y int) string { return filepath.Join(outDir, fmt.Sprint(z), fmt.Sprint(x), fmt.Sprintf("%d.png", y)) }

func loadTile(z, x, y int) *image.NRGBA {
	f, err := os.Open(tilePath(z, x, y))
	if err != nil {
		return nil
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		return nil
	}
	n := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
	draw.Draw(n, n.Bounds(), im, image.Point{}, draw.Src)
	return n
}

func saveTile(z, x, y int, t *image.NRGBA) error {
	p := tilePath(z, x, y)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(f, t); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return os.Rename(tmp, p)
}

func getTile(x, y int) *image.NRGBA {
	k := [2]int{x, y}
	if t, ok := tiles[k]; ok {
		return t
	}
	t := loadTile(zMax, x, y)
	if t == nil {
		t = image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
	}
	tiles[k] = t
	return t
}

func flush() {
	for k, t := range tiles {
		if err := saveTile(zMax, k[0], k[1], t); err != nil {
			fmt.Fprintln(os.Stderr, "save", err)
		}
	}
	tiles = map[[2]int]*image.NRGBA{}
}

// global pixel position at zoom zMax
func gpx(lon, lat float64) (float64, float64) {
	s := float64(tileSize) * math.Pow(2, zMax)
	x := (lon + 180) / 360 * s
	y := (1 - math.Log(math.Tan(math.Pi/4+lat*math.Pi/360))/math.Pi) / 2 * s
	return x, y
}

// weight of a ground point at distance d from the camera: nothing right under the camera (the person or car is there), best 3 m out, fading to nothing at the radius
func weight(d float64) float64 {
	if d < 1.2 || d >= radius {
		return 0
	}
	ramp := math.Min(1, (d-1.2)/1.8)
	fall := 1.0
	if d > 3 {
		fall = math.Pow(1-(d-3)/(radius-3), 1.5)
	}
	return ramp * fall
}

// compose flattens the ground around one photo into the tiles
func compose(p pt, img *image.NRGBA) {
	W, H := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	cx, cy := gpx(p.X, p.Y)
	mpp := 156543.03392 * math.Cos(p.Y*math.Pi/180) / math.Pow(2, zMax) // metres per pixel here
	r := radius / mpp
	azr := p.A * math.Pi / 180
	for py := int(math.Floor(cy - r)); py <= int(math.Ceil(cy+r)); py++ {
		for px := int(math.Floor(cx - r)); px <= int(math.Ceil(cx+r)); px++ {
			east := (float64(px) + 0.5 - cx) * mpp
			north := -(float64(py) + 0.5 - cy) * mpp
			d := math.Hypot(east, north)
			w := weight(d)
			if w <= 0 {
				continue
			}
			lon := math.Atan2(east, north) - azr
			lon = math.Mod(lon+3*math.Pi, 2*math.Pi) - math.Pi
			lat := math.Atan2(-camH, d)
			u := (0.5+lon/(2*math.Pi))*W - 0.5
			v := (0.5-lat/math.Pi)*H - 0.5
			u0, v0 := int(math.Floor(u)), int(math.Floor(v))
			fu, fv := u-float64(u0), v-float64(v0)
			if v0 < 0 {
				v0, fv = 0, 0
			}
			if v0 > int(H)-2 {
				v0 = int(H) - 2
			}
			ua, ub := ((u0%int(W))+int(W))%int(W), (((u0+1)%int(W))+int(W))%int(W)
			var c [3]float64
			for ch := 0; ch < 3; ch++ {
				a := float64(img.Pix[v0*img.Stride+ua*4+ch])*(1-fu) + float64(img.Pix[v0*img.Stride+ub*4+ch])*fu
				b := float64(img.Pix[(v0+1)*img.Stride+ua*4+ch])*(1-fu) + float64(img.Pix[(v0+1)*img.Stride+ub*4+ch])*fu
				c[ch] = a*(1-fv) + b*fv
			}
			a := uint8(128 + w*127)
			t := getTile(px/tileSize, py/tileSize)
			o := (py%tileSize)*t.Stride + (px%tileSize)*4
			if a > t.Pix[o+3] {
				t.Pix[o], t.Pix[o+1], t.Pix[o+2], t.Pix[o+3] = uint8(c[0]), uint8(c[1]), uint8(c[2]), a
			}
		}
	}
}

func download(id string) (*image.NRGBA, error) {
	req, _ := http.NewRequest("GET", "https://api.panoramax.xyz/api/pictures/"+id+"/sd.jpg", nil)
	req.Header.Set("User-Agent", "flowsearch-skytiles (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	im, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, err
	}
	b := im.Bounds()
	if d := float64(b.Dx()) / float64(b.Dy()); math.Abs(d-2) > 0.1 {
		return nil, fmt.Errorf("not a 360 degree picture")
	}
	n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(n, n.Bounds(), im, b.Min, draw.Src)
	return n, nil
}

// ---- lower zooms ----

func pyramid() {
	for z := zMax - 1; z >= zMin; z-- {
		parents := map[[2]int]bool{}
		root := filepath.Join(outDir, fmt.Sprint(z+1))
		filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(p, ".png") {
				return nil
			}
			var x, y int
			rel, _ := filepath.Rel(root, p)
			if n, _ := fmt.Sscanf(strings.ReplaceAll(strings.TrimSuffix(rel, ".png"), string(filepath.Separator), " "), "%d %d", &x, &y); n == 2 {
				parents[[2]int{x / 2, y / 2}] = true
			}
			return nil
		})
		made := 0
		for k := range parents {
			t := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
			any := false
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					c := loadTile(z+1, k[0]*2+dx, k[1]*2+dy)
					if c == nil {
						continue
					}
					any = true
					for y := 0; y < tileSize/2; y++ {
						for x := 0; x < tileSize/2; x++ {
							var sr, sg, sb, n, amax int
							for yy := 0; yy < 2; yy++ {
								for xx := 0; xx < 2; xx++ {
									o := (y*2+yy)*c.Stride + (x*2+xx)*4
									if a := int(c.Pix[o+3]); a > 0 {
										sr += int(c.Pix[o])
										sg += int(c.Pix[o+1])
										sb += int(c.Pix[o+2])
										n++
										if a > amax {
											amax = a
										}
									}
								}
							}
							if n == 0 {
								continue
							}
							o := (dy*tileSize/2+y)*t.Stride + (dx*tileSize/2+x)*4
							t.Pix[o], t.Pix[o+1], t.Pix[o+2], t.Pix[o+3] = uint8(sr/n), uint8(sg/n), uint8(sb/n), uint8(amax)
						}
					}
				}
			}
			if any {
				if err := saveTile(z, k[0], k[1], t); err != nil {
					fmt.Fprintln(os.Stderr, "save", err)
				}
				made++
			}
		}
		fmt.Printf("zoom %d: %d tiles\n", z, made)
	}
}

func main() {
	file := flag.String("file", "/media/data/mysearch/streets.jsonl", "the streets file")
	bbox := flag.String("bbox", "", "only photos inside minLon,minLat,maxLon,maxLat (default: all)")
	flag.StringVar(&outDir, "out", outDir, "where the tiles go")
	maxN := flag.Int("max", 1000000, "most photos to use this run")
	workers := flag.Int("workers", 4, "photos fetched at the same time")
	cell := flag.Float64("cell", 3, "use one photo per square of this many metres")
	onlyPyramid := flag.Bool("pyramid", false, "only make the lower zooms")
	flag.Float64Var(&camH, "height", camH, "assumed height of the camera in metres")
	flag.Parse()
	if *onlyPyramid {
		pyramid()
		return
	}
	var x0, y0, x1, y1 float64 = -180, -90, 180, 90
	if *bbox != "" {
		if n, _ := fmt.Sscanf(*bbox, "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 {
			fmt.Fprintln(os.Stderr, "bad -bbox")
			os.Exit(2)
		}
	}
	os.MkdirAll(outDir, 0o755)
	done := map[string]bool{}
	if f, err := os.Open(filepath.Join(outDir, "done.txt")); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			done[sc.Text()] = true
		}
		f.Close()
	}
	var pts []pt
	seen := map[[2]int]bool{}
	if f, err := os.Open(*file); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var p pt
			if json.Unmarshal(sc.Bytes(), &p) != nil || p.I == "" || p.X < x0 || p.X > x1 || p.Y < y0 || p.Y > y1 || done[p.I] {
				continue
			}
			k := [2]int{int(math.Floor(p.X * 111320 * math.Cos(p.Y*math.Pi/180) / *cell)), int(math.Floor(p.Y * 110540 / *cell))}
			if seen[k] {
				continue
			}
			seen[k] = true
			pts = append(pts, p)
			if len(pts) >= *maxN {
				break
			}
		}
		f.Close()
	}
	fmt.Printf("%d photos to use (one per %.0f m square)\n", len(pts), *cell)
	// work through the photos block by block (a block is a zoom 15 tile), so only a few tiles are in memory at a time
	blockOf := func(p pt) [2]int {
		x, y := gpx(p.X, p.Y)
		return [2]int{int(x) / tileSize >> 4, int(y) / tileSize >> 4}
	}
	sort.Slice(pts, func(i, j int) bool {
		a, b := blockOf(pts[i]), blockOf(pts[j])
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		return a[0] < b[0]
	})
	df, _ := os.OpenFile(filepath.Join(outDir, "done.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	defer df.Close()
	usedN, skippedN := 0, 0
	for i := 0; i < len(pts); {
		j := i
		b := blockOf(pts[i])
		for j < len(pts) && blockOf(pts[j]) == b {
			j++
		}
		type res struct {
			p   pt
			img *image.NRGBA
			err error
		}
		jobs := make(chan pt)
		results := make(chan res, *workers*2)
		var wg sync.WaitGroup
		for w := 0; w < *workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := range jobs {
					im, err := download(p.I)
					results <- res{p, im, err}
					time.Sleep(100 * time.Millisecond)
				}
			}()
		}
		go func() {
			for _, p := range pts[i:j] {
				jobs <- p
			}
			close(jobs)
			wg.Wait()
			close(results)
		}()
		for r := range results {
			if r.err == nil {
				compose(r.p, r.img)
				usedN++
			} else {
				skippedN++
			}
			fmt.Fprintln(df, r.p.I)
		}
		flush()
		fmt.Printf("block %d,%d done: %d photos used, %d skipped so far\n", b[0], b[1], usedN, skippedN)
		i = j
	}
	fmt.Printf("finest tiles done: %d used, %d skipped (not 360 degree or not available). Making the lower zooms...\n", usedN, skippedN)
	pyramid()
}
