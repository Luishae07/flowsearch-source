// chargefetch makes the station list for charge.flowsearch.org from OFFICIAL data, with no map service in between.
//
//	chargers:  the Bundesnetzagentur's Ladesäulenregister (CSV, CC BY 4.0), https://www.bundesnetzagentur.de/ladeinfrastruktur
//	fuel:      the stations of the Markttransparenzstelle für Kraftstoffe (MTS-K) as published by Tankerkönig (CSV, CC BY 4.0), see -fuel
//
//	go run ./cmd/chargefetch -chargers data/ladesaeulenregister.csv [-fuel data/stations-fuel.csv] -out /srv/uploads/flowsites/charge/data/stations.json
//
// The output is one compact file: an array of stations [lon, lat, kind, name, brand, hours, text, kW]
//
//	kind  "f" = fuel, "c" = charger
//	text  fuel: "";  charger: the plugs ("CCS 150 kW ×4, Type 2 22 kW ×2")
//	kW    the strongest plug of a charger (0 for fuel)
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func num(s string) float64 {
	v, _ := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
	return v
}
// osmAll reads an Overpass JSON answer that holds fuel stations and chargers of one country (OpenStreetMap, ODbL), e.g. for Belgium.
func osmAll(path string) ([][]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var op struct {
		Elements []struct {
			Lat, Lon float64
			Center   *struct{ Lat, Lon float64 }
			Tags     map[string]string
		} `json:"elements"`
	}
	if err := json.NewDecoder(f).Decode(&op); err != nil {
		return nil, err
	}
	var out [][]any
	for _, e := range op.Elements {
		lat, lon := e.Lat, e.Lon
		if e.Center != nil {
			lat, lon = e.Center.Lat, e.Center.Lon
		}
		if lat == 0 && lon == 0 {
			continue
		}
		t := e.Tags
		name := t["name"]
		if name == "" {
			name = t["brand"]
		}
		if name == "" {
			name = t["operator"]
		}
		if t["amenity"] == "fuel" {
			var fuels []string
			for _, p := range [][2]string{{"fuel:diesel", "Diesel"}, {"fuel:octane_95", "Super 95"}, {"fuel:e10", "E10"}, {"fuel:octane_98", "Super 98"}, {"fuel:octane_100", "Super 100"}, {"fuel:lpg", "LPG"}, {"fuel:cng", "CNG"}, {"fuel:hvo", "HVO"}, {"fuel:adblue", "AdBlue"}, {"fuel:biodiesel", "Biodiesel"}} {
				if t[p[0]] == "yes" {
					fuels = append(fuels, p[1])
				}
			}
			out = append(out, []any{round5(lon), round5(lat), "f", trim(name, 80), trim(t["brand"], 60), trim(t["opening_hours"], 120), strings.Join(fuels, ", "), 0})
			continue
		}
		var plugs []string
		var maxkw float64
		for _, p := range [][2]string{{"type2_combo", "CCS"}, {"type2", "Type 2"}, {"chademo", "CHAdeMO"}, {"tesla_supercharger", "Tesla"}, {"tesla_supercharger_ccs", "Tesla"}, {"type2_cable", "Type 2"}, {"type1", "Type 1"}, {"schuko", "Schuko"}, {"cee_blue", "CEE"}, {"cee_red", "CEE"}} {
			n := t["socket:"+p[0]]
			if n == "" || n == "0" {
				continue
			}
			s := p[1]
			if o := num(t["socket:"+p[0]+":output"]); o > 0 {
				if strings.Contains(strings.ToLower(t["socket:"+p[0]+":output"]), "kw") || o < 1000 {
					s += " " + strconv.FormatFloat(o, 'f', -1, 64) + " kW"
					if o > maxkw {
						maxkw = o
					}
				}
			}
			if c, err := strconv.Atoi(n); err == nil && c > 1 {
				s += " ×" + n
			}
			plugs = append(plugs, s)
		}
		if o := num(t["charging_station:output"]); o > maxkw && o < 1000 {
			maxkw = o
		}
		text := strings.Join(plugs, ", ")
		if text == "" && t["capacity"] != "" {
			text = t["capacity"] + " charging points"
		}
		out = append(out, []any{round5(lon), round5(lat), "c", trim(name, 80), trim(t["operator"], 60), trim(t["opening_hours"], 120), trim(text, 200), maxkw})
	}
	return out, nil
}

// writeCells splits the stations into files of one degree of longitude by one degree of latitude (cells/<lon>_<lat>.json) and writes cells.json, which says
// how many fuel stations and chargers each cell holds. The page loads cells.json first and then only the cells that are on the screen.
func writeCells(dir string, all [][]any) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	old, _ := os.ReadDir(dir)
	for _, e := range old {
		os.Remove(filepath.Join(dir, e.Name()))
	}
	by := map[string][][]any{}
	count := map[string][2]int{}
	for _, s := range all {
		key := fmt.Sprintf("%d_%d", int(math.Floor(s[0].(float64))), int(math.Floor(s[1].(float64))))
		by[key] = append(by[key], s)
		c := count[key]
		if s[2] == "f" {
			c[0]++
		} else {
			c[1]++
		}
		count[key] = c
	}
	for key, list := range by {
		b, _ := json.Marshal(list)
		if err := os.WriteFile(filepath.Join(dir, key+".json"), b, 0o644); err != nil {
			return err
		}
	}
	b, _ := json.Marshal(count)
	if err := os.WriteFile(filepath.Join(dir, "cells.json"), b, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d cell files in %s\n", len(by), dir)
	return nil
}

func round5(v float64) float64 {
	if v < 0 {
		return float64(int64(v*1e5-0.5)) / 1e5
	}
	return float64(int64(v*1e5+0.5)) / 1e5
}
func trim(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func plugName(s string) string {
	l := strings.ToLower(s)
	switch {
	case strings.Contains(l, "combo"):
		return "CCS"
	case strings.Contains(l, "chademo"):
		return "CHAdeMO"
	case strings.Contains(l, "tesla"):
		return "Tesla"
	case strings.Contains(l, "typ 2"):
		return "Type 2"
	case strings.Contains(l, "typ 1"):
		return "Type 1"
	case strings.Contains(l, "schuko"):
		return "Schuko"
	case strings.Contains(l, "cee"):
		return "CEE"
	}
	return trim(s, 30)
}

type plug struct {
	kind string
	kw   float64
}
type station struct {
	lon, lat      float64
	name, brand   string
	hours         string
	plugs         map[plug]int
	maxkw         float64
}

func hoursOf(r []string) string {
	if strings.TrimSpace(r[20]) == "247" {
		return "24/7"
	}
	days := strings.Split(strings.Trim(r[21], `" `), ";")
	times := strings.Split(strings.Trim(r[22], `" `), ";")
	if len(times) == 0 || strings.TrimSpace(times[0]) == "" {
		return ""
	}
	same := true
	for _, t := range times {
		if strings.TrimSpace(t) != strings.TrimSpace(times[0]) {
			same = false
		}
	}
	if same && len(days) == 7 {
		return "daily " + strings.TrimSpace(times[0])
	}
	if same {
		return trim(strings.TrimSpace(times[0])+" ("+strings.Join(shortDays(days), ", ")+")", 120)
	}
	return ""
}
func shortDays(d []string) []string {
	m := map[string]string{"Montag": "Mon", "Dienstag": "Tue", "Mittwoch": "Wed", "Donnerstag": "Thu", "Freitag": "Fri", "Samstag": "Sat", "Sonntag": "Sun"}
	var o []string
	for _, x := range d {
		x = strings.TrimSpace(x)
		if s, ok := m[x]; ok {
			x = s
		}
		o = append(o, x)
	}
	return o
}

func chargers(path string) ([][]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.Comma, rd.FieldsPerRecord, rd.LazyQuotes = ';', -1, true
	by := map[string]*station{}
	header := false
	for {
		r, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if !header { // the title block ends with the header row, which starts with "Ladeeinrichtungs-ID"
			if len(r) > 0 && strings.Contains(r[0], "Ladeeinrichtungs-ID") {
				header = true
			}
			continue
		}
		if len(r) < 27 || strings.TrimSpace(r[3]) != "In Betrieb" {
			continue
		}
		lat, lon := num(r[15]), num(r[16])
		if lat < 46 || lat > 56 || lon < 5 || lon > 16 {
			continue
		}
		brand := trim(r[1], 60)
		key := fmt.Sprintf("%.4f,%.4f|%s", lat, lon, brand)
		s := by[key]
		if s == nil {
			name := trim(r[2], 80)
			if name == "" {
				name = brand
			}
			s = &station{lon: lon, lat: lat, name: name, brand: brand, hours: hoursOf(r), plugs: map[plug]int{}}
			by[key] = s
		}
		for i := 0; i < 6; i++ {
			c := 23 + i*4
			if c+1 >= len(r) || strings.TrimSpace(r[c]) == "" {
				continue
			}
			p := plug{plugName(r[c]), num(r[c+1])}
			s.plugs[p]++
			if p.kw > s.maxkw {
				s.maxkw = p.kw
			}
		}
		if k := num(r[6]); k > s.maxkw && len(s.plugs) == 0 {
			s.maxkw = k
		}
	}
	if !header {
		return nil, fmt.Errorf("the header row was not found: the file's layout has changed")
	}
	var out [][]any
	for _, s := range by {
		type pc struct {
			p plug
			n int
		}
		var l []pc
		for p, n := range s.plugs {
			l = append(l, pc{p, n})
		}
		sort.Slice(l, func(i, j int) bool { return l[i].p.kw > l[j].p.kw || (l[i].p.kw == l[j].p.kw && l[i].p.kind < l[j].p.kind) })
		var parts []string
		for _, x := range l {
			t := x.p.kind
			if x.p.kw > 0 {
				t += " " + strconv.FormatFloat(x.p.kw, 'f', -1, 64) + " kW"
			}
			if x.n > 1 {
				t += " ×" + strconv.Itoa(x.n)
			}
			parts = append(parts, t)
		}
		out = append(out, []any{round5(s.lon), round5(s.lat), "c", s.name, s.brand, s.hours, trim(strings.Join(parts, ", "), 200), s.maxkw})
	}
	return out, nil
}

// fuel: the Tankerkönig/MTS-K station list (columns: uuid,name,brand,street,house_number,post_code,city,latitude,longitude,...)
func fuelCSV(path string) ([][]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.LazyQuotes, rd.FieldsPerRecord = true, -1
	head, err := rd.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(strings.TrimPrefix(h, "\xef\xbb\xbf"))] = i
	}
	for _, k := range []string{"name", "brand", "latitude", "longitude"} {
		if _, ok := col[k]; !ok {
			return nil, fmt.Errorf("the fuel file has no column %q", k)
		}
	}
	var out [][]any
	for {
		r, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(r) <= col["longitude"] {
			continue
		}
		lat, lon := num(r[col["latitude"]]), num(r[col["longitude"]])
		if lat < 46 || lat > 56 || lon < 5 || lon > 16 {
			continue
		}
		out = append(out, []any{round5(lon), round5(lat), "f", trim(r[col["name"]], 80), trim(r[col["brand"]], 60), "", "", 0})
	}
	return out, nil
}

// fuel: the fuel stations of OpenStreetMap (ODbL), filtered out of a Geofabrik extract with osmium and written as GeoJSON lines:
//
//	osmium tags-filter germany-latest.osm.pbf nwr/amenity=fuel -o fuel.osm.pbf
//	osmium export fuel.osm.pbf -f geojsonseq -x print_record_separator=false -o fuel.geojsonseq
func fuel(path string) ([][]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// the file is either GeoJSON lines (osmium export) or one GeoJSON FeatureCollection (Overpass Turbo: Export -> GeoJSON)
	var in io.Reader = f
	head := make([]byte, 400)
	hn, _ := f.Read(head)
	f.Seek(0, io.SeekStart)
	if strings.Contains(string(head[:hn]), "FeatureCollection") {
		var fc struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.NewDecoder(f).Decode(&fc); err != nil {
			return nil, err
		}
		var sb strings.Builder
		for _, x := range fc.Features {
			sb.Write(x)
			sb.WriteByte('\n')
		}
		in = strings.NewReader(sb.String())
	}
	if strings.Contains(string(head[:hn]), `"elements"`) { // Overpass's own JSON: {"elements":[{"type":"node","lat":..,"lon":..,"tags":{..}} ...]}
		var op struct {
			Elements []struct {
				Lat, Lon float64
				Center   *struct{ Lat, Lon float64 }
				Tags     map[string]string
			} `json:"elements"`
		}
		f.Seek(0, io.SeekStart)
		if err := json.NewDecoder(f).Decode(&op); err != nil {
			return nil, err
		}
		var sb strings.Builder
		for _, e := range op.Elements {
			lat, lon := e.Lat, e.Lon
			if e.Center != nil {
				lat, lon = e.Center.Lat, e.Center.Lon
			}
			props := map[string]any{}
			for k, v := range e.Tags {
				props[k] = v
			}
			b, _ := json.Marshal(map[string]any{"geometry": map[string]any{"type": "Point", "coordinates": []float64{lon, lat}}, "properties": props})
			sb.Write(b)
			sb.WriteByte('\n')
		}
		in = strings.NewReader(sb.String())
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	// a ring or a line: the middle of its points is where the station is
	mid := func(c any) (float64, float64, bool) {
		var sx, sy float64
		n := 0
		var walk func(v any)
		walk = func(v any) {
			a, ok := v.([]any)
			if !ok || len(a) == 0 {
				return
			}
			if x, ok := a[0].(float64); ok && len(a) >= 2 {
				y, _ := a[1].(float64)
				sx, sy, n = sx+x, sy+y, n+1
				return
			}
			walk(a[0]) // the outer ring of the first shape is enough
		}
		walk(c)
		if n == 0 {
			return 0, 0, false
		}
		return sx / float64(n), sy / float64(n), true
	}
	_ = mid
	var out [][]any
	seen := map[string]bool{}
	for sc.Scan() {
		line := strings.TrimLeft(sc.Text(), "\x1e")
		if line == "" {
			continue
		}
		var ft struct {
			Geometry struct {
				Type        string `json:"type"`
				Coordinates any    `json:"coordinates"`
			} `json:"geometry"`
			Properties map[string]any `json:"properties"`
		}
		if json.Unmarshal([]byte(line), &ft) != nil {
			continue
		}
		var lon, lat float64
		if ft.Geometry.Type == "Point" {
			a, _ := ft.Geometry.Coordinates.([]any)
			if len(a) < 2 {
				continue
			}
			lon, _ = a[0].(float64)
			lat, _ = a[1].(float64)
		} else {
			var ok bool
			if lon, lat, ok = midOf(ft.Geometry.Coordinates); !ok {
				continue
			}
		}
		if lat < 46 || lat > 56 || lon < 5 || lon > 16 {
			continue
		}
		tag := func(k string) string { s, _ := ft.Properties[k].(string); return s }
		name := tag("name")
		if name == "" {
			name = tag("brand")
		}
		if name == "" {
			name = tag("operator")
		}
		var fuels []string
		for _, p := range [][2]string{{"fuel:diesel", "Diesel"}, {"fuel:octane_95", "Super 95"}, {"fuel:e10", "E10"}, {"fuel:octane_98", "Super 98"}, {"fuel:octane_100", "Super 100"}, {"fuel:lpg", "LPG"}, {"fuel:cng", "CNG"}, {"fuel:hvo", "HVO"}, {"fuel:adblue", "AdBlue"}, {"fuel:biodiesel", "Biodiesel"}} {
			if tag(p[0]) == "yes" {
				fuels = append(fuels, p[1])
			}
		}
		key := fmt.Sprintf("%.4f,%.4f", lat, lon)
		if seen[key+name] { // a station mapped as a point and as an area counts once
			continue
		}
		seen[key+name] = true
		out = append(out, []any{round5(lon), round5(lat), "f", trim(name, 80), trim(tag("brand"), 60), trim(tag("opening_hours"), 120), strings.Join(fuels, ", "), 0})
	}
	return out, sc.Err()
}

// midOf is the middle of the points of a shape (the first ring of the first polygon, or a line)
func midOf(c any) (float64, float64, bool) {
	for {
		a, ok := c.([]any)
		if !ok || len(a) == 0 {
			return 0, 0, false
		}
		if _, isNum := a[0].(float64); isNum {
			return 0, 0, false
		}
		if p, ok := a[0].([]any); ok && len(p) >= 2 {
			if _, isNum := p[0].(float64); isNum { // a list of points: average them
				var sx, sy float64
				for _, q := range a {
					pt, _ := q.([]any)
					if len(pt) >= 2 {
						x, _ := pt[0].(float64)
						y, _ := pt[1].(float64)
						sx, sy = sx+x, sy+y
					}
				}
				return sx / float64(len(a)), sy / float64(len(a)), true
			}
		}
		c = a[0]
	}
}

func main() {
	cpath := flag.String("chargers", "", "the Bundesnetzagentur Ladesäulenregister CSV")
	fpath := flag.String("fuel", "", "the Tankerkönig/MTS-K stations CSV (optional)")
	out := flag.String("out", "stations.json", "the file to write")
	opath := flag.String("osm", "", "an Overpass JSON answer with fuel stations and chargers of one more country (e.g. Belgium)")
	cells := flag.String("cells", "", "folder for the per-degree station files (the site loads only the ones in view) and cells.json")
	flag.Parse()
	var all [][]any
	nc, nf := 0, 0
	if *cpath != "" {
		c, err := chargers(*cpath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "chargers:", err)
			os.Exit(1)
		}
		all, nc = append(all, c...), len(c)
	}
	if *fpath != "" {
		f, err := fuel(*fpath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fuel:", err)
			os.Exit(1)
		}
		all, nf = append(all, f...), len(f)
	}
	for _, p := range strings.Split(*opath, ",") { // one or more Overpass answers, separated by commas
		if strings.TrimSpace(p) == "" {
			continue
		}
		o, err := osmAll(strings.TrimSpace(p))
		if err != nil {
			fmt.Fprintln(os.Stderr, "osm:", p, err)
			os.Exit(1)
		}
		for _, s := range o {
			if s[2] == "f" {
				nf++
			} else {
				nc++
			}
		}
		all = append(all, o...)
	}
	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "nothing to write: give -chargers and/or -fuel")
		os.Exit(1)
	}
	tmp := *out + ".tmp"
	fh, err := os.Create(tmp)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fh.WriteString("[")
	for i, s := range all {
		b, _ := json.Marshal(s)
		if i > 0 {
			fh.WriteString(",\n")
		}
		fh.Write(b)
	}
	fh.WriteString("]\n")
	fh.Close()
	if err := os.Rename(tmp, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d chargers, %d fuel stations\n", *out, nc, nf)
	if *cells != "" {
		if err := writeCells(*cells, all); err != nil {
			fmt.Fprintln(os.Stderr, "cells:", err)
			os.Exit(1)
		}
	}
}
