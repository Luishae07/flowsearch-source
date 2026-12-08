// plateauindex lists the 3D building models of Japan's Project PLATEAU (open data of the Ministry of Land, Infrastructure, Transport and Tourism, MLIT)
// that can be streamed as 3D Tiles, with the area each one covers, so the earth knows which city's tiles to load where.
//
//	go run ./cmd/plateauindex -out /srv/uploads/flowsites/earth/data/plateau-index.json
//
// It reads PLATEAU VIEW's public data catalogue (one request), keeps for every city its best building set (LoD2 before LoD1, with textures before without,
// newest first), and reads each set's tileset.json (about 15 KB) to find its bounding area. Output: [{"c":city code,"n":city name,"u":tileset address,"l":LoD,"t":textured,"b":[west,south,east,north]}]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

const catalog = "https://api.plateauview.mlit.go.jp/datacatalog/plateau-datasets"

type ds struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CityCode string `json:"city_code"`
	City     string `json:"city"`
	Ward     string `json:"ward"`
	WardCode string `json:"ward_code"`
	TypeEN   string `json:"type_en"`
	URL      string `json:"url"`
	Format   string `json:"format"`
	LOD      string `json:"lod"`
	Texture  bool   `json:"texture"`
	Year     int    `json:"year"`
}

type entry struct {
	C string     `json:"c"`
	N string     `json:"n"`
	U string     `json:"u"`
	L int        `json:"l"`
	T bool       `json:"t"`
	B [4]float64 `json:"b"`
}

var client = &http.Client{Timeout: 40 * time.Second}

func get(url string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "flowsearch-earth (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// ecef -> longitude, latitude in degrees (spherical is plenty for a rough area)
func lonlat(x, y, z float64) (float64, float64) {
	return math.Atan2(y, x) * 180 / math.Pi, math.Atan2(z, math.Hypot(x, y)) * 180 / math.Pi
}

func bounds(raw []byte) ([4]float64, bool) {
	var t struct {
		Root struct {
			Transform      []float64 `json:"transform"`
			BoundingVolume struct {
				Region []float64 `json:"region"`
				Box    []float64 `json:"box"`
			} `json:"boundingVolume"`
		} `json:"root"`
	}
	if json.Unmarshal(raw, &t) != nil {
		return [4]float64{}, false
	}
	bv := t.Root.BoundingVolume
	if len(bv.Region) >= 4 {
		r := 180 / math.Pi
		return [4]float64{bv.Region[0] * r, bv.Region[1] * r, bv.Region[2] * r, bv.Region[3] * r}, true
	}
	if len(bv.Box) >= 12 { // centre + three half axes, in the tile's own frame (moved to the Earth by the transform)
		cx, cy, cz := bv.Box[0], bv.Box[1], bv.Box[2]
		if len(t.Root.Transform) == 16 {
			m := t.Root.Transform
			cx, cy, cz = m[0]*bv.Box[0]+m[4]*bv.Box[1]+m[8]*bv.Box[2]+m[12], m[1]*bv.Box[0]+m[5]*bv.Box[1]+m[9]*bv.Box[2]+m[13], m[2]*bv.Box[0]+m[6]*bv.Box[1]+m[10]*bv.Box[2]+m[14]
		}
		lon, lat := lonlat(cx, cy, cz)
		half := math.Max(math.Hypot(bv.Box[3], math.Hypot(bv.Box[4], bv.Box[5])), math.Max(math.Hypot(bv.Box[6], math.Hypot(bv.Box[7], bv.Box[8])), math.Hypot(bv.Box[9], math.Hypot(bv.Box[10], bv.Box[11]))))
		dLat := half / 111320
		dLon := half / (111320 * math.Max(0.2, math.Cos(lat*math.Pi/180)))
		return [4]float64{lon - dLon, lat - dLat, lon + dLon, lat + dLat}, true
	}
	return [4]float64{}, false
}

func main() {
	out := flag.String("out", "plateau-index.json", "the file to write")
	flag.Parse()
	raw, err := get(catalog)
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalogue:", err)
		os.Exit(1)
	}
	var cat struct {
		Datasets []ds `json:"datasets"`
	}
	if err := json.Unmarshal(raw, &cat); err != nil {
		fmt.Fprintln(os.Stderr, "catalogue:", err)
		os.Exit(1)
	}
	best := map[string]ds{} // one set per city (or ward)
	score := func(d ds) int {
		l, _ := strconv.Atoi(d.LOD)
		s := l*1000 + d.Year
		if d.Texture {
			s += 100
		}
		return s
	}
	for _, d := range cat.Datasets {
		if d.TypeEN != "bldg" || d.Format != "3D Tiles" || d.URL == "" {
			continue
		}
		key := d.CityCode
		if d.WardCode != "" {
			key = d.WardCode
		}
		if b, ok := best[key]; !ok || score(d) > score(b) {
			best[key] = d
		}
	}
	keys := make([]string, 0, len(best))
	for k := range best {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("%d cities with building tiles; reading their areas…\n", len(keys))
	var mu sync.Mutex
	var res []entry
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	failed := 0
	for _, k := range keys {
		wg.Add(1)
		sem <- struct{}{}
		go func(d ds) {
			defer wg.Done()
			defer func() { <-sem }()
			b, err := get(d.URL)
			var bb [4]float64
			ok := false
			if err == nil {
				bb, ok = bounds(b)
			}
			mu.Lock()
			defer mu.Unlock()
			if !ok {
				failed++
				return
			}
			l, _ := strconv.Atoi(d.LOD)
			name := d.City
			if d.Ward != "" {
				name += " " + d.Ward
			}
			res = append(res, entry{d.CityCode + d.WardCode, name, d.URL, l, d.Texture, [4]float64{math.Round(bb[0]*1e4) / 1e4, math.Round(bb[1]*1e4) / 1e4, math.Round(bb[2]*1e4) / 1e4, math.Round(bb[3]*1e4) / 1e4}})
		}(best[k])
	}
	wg.Wait()
	sort.Slice(res, func(i, j int) bool { return res[i].C < res[j].C })
	b, _ := json.Marshal(res)
	tmp := *out + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Rename(tmp, *out)
	l2, tex := 0, 0
	for _, e := range res {
		if e.L == 2 {
			l2++
		}
		if e.T {
			tex++
		}
	}
	fmt.Printf("wrote %s: %d cities (%d with LoD2 roofs, %d with textures), %d skipped, %.0f KB\n", *out, len(res), l2, tex, failed, float64(len(b))/1e3)
}
