// panofetch reads street-level picture positions from Panoramax (open street photos, https://panoramax.fr) for one area and adds them to
// streets.jsonl, the file our own street map (the /streets page) is drawn from. Only positions are kept: picture id, sequence id, time,
// longitude, latitude, viewing direction and licence. The pictures themselves are not stored (the /streets page passes them on live).
//
//	panofetch [-file streets.jsonl] [-bbox minLon,minLat,maxLon,maxLat] [-max 60000]
//
// Panoramax has no "next page": a search answers up to the limit (10000). A crowded area is therefore split into four smaller squares,
// again and again, until every square's answer is complete.
// Pictures are CC BY-SA 4.0, CC0 or Etalab 2.0 (France's open licence, credit required): the map made from them must credit
// "Panoramax contributors" and stay under CC BY-SA 4.0. Pictures with any other licence are left out.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type pt struct {
	I string  `json:"i"`           // picture id
	S string  `json:"s"`           // sequence id
	T int64   `json:"t"`           // taken at (unix seconds)
	X float64 `json:"x"`           // longitude
	Y float64 `json:"y"`           // latitude
	A float64 `json:"a,omitempty"` // viewing direction in degrees
	L string  `json:"l"`           // licence
}

type page struct {
	Features []struct {
		ID         string `json:"id"`
		Collection string `json:"collection"`
		Geometry   struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
		Properties struct {
			Datetime string  `json:"datetime"`
			Azimuth  float64 `json:"view:azimuth"`
			License  string  `json:"license"`
		} `json:"properties"`
	} `json:"features"`
}

const limit = 10000

var (
	client   = &http.Client{Timeout: 120 * time.Second}
	have     = map[string]bool{}
	enc      *json.Encoder
	seen     int
	added    int
	skipped  int
	maxTotal int
)

func get(u string, v any) error {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "flowsearch-panofetch (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// fetch reads one square; when the answer is full it splits the square in four (at most depth more times)
func fetch(x0, y0, x1, y1 float64, depth int) {
	if seen >= maxTotal {
		return
	}
	var pg page
	u := fmt.Sprintf("https://api.panoramax.xyz/api/search?limit=%d&bbox=%.6f,%.6f,%.6f,%.6f", limit, x0, y0, x1, y1)
	if err := get(u, &pg); err != nil {
		fmt.Fprintln(os.Stderr, "panoramax", err)
		return
	}
	if len(pg.Features) >= limit && depth > 0 {
		mx, my := (x0+x1)/2, (y0+y1)/2
		fetch(x0, y0, mx, my, depth-1)
		fetch(mx, y0, x1, my, depth-1)
		fetch(x0, my, mx, y1, depth-1)
		fetch(mx, my, x1, y1, depth-1)
		return
	}
	for _, f := range pg.Features {
		seen++
		if have[f.ID] || len(f.Geometry.Coordinates) < 2 {
			continue
		}
		lic := f.Properties.License
		if lic != "CC-BY-SA-4.0" && lic != "CC0-1.0" && lic != "etalab-2.0" {
			skipped++
			continue
		}
		t, _ := time.Parse(time.RFC3339, f.Properties.Datetime)
		have[f.ID] = true
		enc.Encode(pt{I: f.ID, S: f.Collection, T: t.Unix(), X: f.Geometry.Coordinates[0], Y: f.Geometry.Coordinates[1], A: f.Properties.Azimuth, L: lic})
		added++
	}
	fmt.Printf("square %.4f,%.4f to %.4f,%.4f: %d pictures (read %d, added %d)\n", x0, y0, x1, y1, len(pg.Features), seen, added)
	time.Sleep(400 * time.Millisecond)
}

func main() {
	file := flag.String("file", "/media/data/mysearch/streets.jsonl", "the streets file")
	bbox := flag.String("bbox", "2.285,48.853,2.305,48.863", "area: minLon,minLat,maxLon,maxLat (default: around the Eiffel Tower)")
	flag.IntVar(&maxTotal, "max", 60000, "most pictures to read")
	flag.Parse()
	var x0, y0, x1, y1 float64
	if n, _ := fmt.Sscanf(*bbox, "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 {
		fmt.Fprintln(os.Stderr, "bad -bbox")
		os.Exit(2)
	}
	if f, err := os.Open(*file); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var p pt
			if json.Unmarshal(sc.Bytes(), &p) == nil && p.I != "" {
				have[p.I] = true
			}
		}
		f.Close()
	}
	out, err := os.OpenFile(*file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer out.Close()
	enc = json.NewEncoder(out)
	fetch(x0, y0, x1, y1, 6)
	fmt.Printf("done: %d pictures read, %d added, %d left out for their licence\n", seen, added, skipped)
}
