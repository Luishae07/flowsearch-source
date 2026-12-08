// universefetch packs the star data for universe.flowsearch.org.
//
//	stars:   ESA Gaia DR3 (open data), the stars within about 326 light-years, downloaded by fetch.sh as data/gaia-slice-*.csv
//	planets: the NASA Exoplanet Archive (open data), data/exoplanets.csv
//
//	go run ./cmd/universefetch -out /srv/uploads/flowsites/universe/data
//
// Output:
//
//	stars.bin    16 bytes per star, little endian: x, y, z (float32, light-years, the Sun at 0,0,0, ICRS axes), G magnitude * 100 (int16), BP-RP colour * 1000 (int16, -32768 = unknown)
//	hosts.json   every star with confirmed planets: {"n":name,"x":..,"y":..,"z":..,"d":distance in ly,"v":apparent magnitude,"t":temperature K,"r":radius in suns,"p":[{"n":..,"r":Earth radii,"o":orbit days,"a":AU,"q":equilibrium K,"m":method,"y":year}]}
package main

import (
	"encoding/binary"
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

const lyPerParsec = 3.26156

func f(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsNaN(v)
}

func xyz(raDeg, decDeg, dLy float64) (float32, float32, float32) {
	ra, dec := raDeg*math.Pi/180, decDeg*math.Pi/180
	return float32(dLy * math.Cos(dec) * math.Cos(ra)), float32(dLy * math.Cos(dec) * math.Sin(ra)), float32(dLy * math.Sin(dec))
}

func main() {
	out := flag.String("out", "data-out", "folder for stars.bin and hosts.json")
	in := flag.String("in", "cmd/universefetch/data", "folder with the downloaded files")
	flag.Parse()
	os.MkdirAll(*out, 0o755)

	// ---- the stars ----
	files, _ := filepath.Glob(filepath.Join(*in, "gaia-slice-*.csv"))
	sort.Strings(files)
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no gaia-slice-*.csv found: run fetch.sh first")
		os.Exit(1)
	}
	bin, err := os.Create(filepath.Join(*out, "stars.bin.tmp"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := 0
	buf := make([]byte, 16)
	for _, p := range files {
		fh, err := os.Open(p)
		if err != nil {
			continue
		}
		rd := csv.NewReader(fh)
		rd.FieldsPerRecord = -1
		rd.Read() // header: source_id, ra, dec, parallax, phot_g_mean_mag, bp_rp
		for {
			r, err := rd.Read()
			if err == io.EOF {
				break
			}
			if err != nil || len(r) < 6 {
				continue
			}
			ra, ok1 := f(r[1])
			dec, ok2 := f(r[2])
			plx, ok3 := f(r[3])
			if !ok1 || !ok2 || !ok3 || plx <= 0 {
				continue
			}
			g, okg := f(r[4])
			c, okc := f(r[5])
			x, y, z := xyz(ra, dec, 1000*lyPerParsec/plx)
			binary.LittleEndian.PutUint32(buf[0:], math.Float32bits(x))
			binary.LittleEndian.PutUint32(buf[4:], math.Float32bits(y))
			binary.LittleEndian.PutUint32(buf[8:], math.Float32bits(z))
			gm, cm := int16(-32768), int16(-32768)
			if okg {
				gm = int16(math.Round(g * 100))
			}
			if okc {
				cm = int16(math.Round(c * 1000))
			}
			binary.LittleEndian.PutUint16(buf[12:], uint16(gm))
			binary.LittleEndian.PutUint16(buf[14:], uint16(cm))
			bin.Write(buf)
			n++
		}
		fh.Close()
	}
	bin.Close()
	os.Rename(filepath.Join(*out, "stars.bin.tmp"), filepath.Join(*out, "stars.bin"))
	fmt.Printf("stars.bin: %d stars, %.1f MB\n", n, float64(n*16)/1e6)

	// ---- the planets, grouped by the star they orbit ----
	fh, err := os.Open(filepath.Join(*in, "exoplanets.csv"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer fh.Close()
	rd := csv.NewReader(fh)
	rd.FieldsPerRecord = -1
	head, _ := rd.Read()
	col := map[string]int{}
	for i, h := range head {
		col[h] = i
	}
	type planet struct {
		N string   `json:"n"`
		R *float64 `json:"r,omitempty"`
		O *float64 `json:"o,omitempty"`
		A *float64 `json:"a,omitempty"`
		Q *float64 `json:"q,omitempty"`
		M string   `json:"m,omitempty"`
		Y int      `json:"y,omitempty"`
	}
	type host struct {
		N string   `json:"n"`
		X float32  `json:"x"`
		Y float32  `json:"y"`
		Z float32  `json:"z"`
		D float64  `json:"d"`
		V *float64 `json:"v,omitempty"`
		T *float64 `json:"t,omitempty"`
		R *float64 `json:"r,omitempty"`
		P []planet `json:"p"`
	}
	hosts := map[string]*host{}
	var order []string
	get := func(r []string, k string) string {
		if i, ok := col[k]; ok && i < len(r) {
			return r[i]
		}
		return ""
	}
	ptr := func(s string) *float64 {
		if v, ok := f(s); ok {
			return &v
		}
		return nil
	}
	np := 0
	for {
		r, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		name := get(r, "hostname")
		ra, ok1 := f(get(r, "ra"))
		dec, ok2 := f(get(r, "dec"))
		dpc, ok3 := f(get(r, "sy_dist"))
		if name == "" || !ok1 || !ok2 || !ok3 || dpc <= 0 {
			continue
		}
		h := hosts[name]
		if h == nil {
			x, y, z := xyz(ra, dec, dpc*lyPerParsec)
			h = &host{N: name, X: x, Y: y, Z: z, D: math.Round(dpc*lyPerParsec*100) / 100, V: ptr(get(r, "sy_vmag")), T: ptr(get(r, "st_teff")), R: ptr(get(r, "st_rad")), P: []planet{}}
			hosts[name] = h
			order = append(order, name)
		}
		yr, _ := strconv.Atoi(get(r, "disc_year"))
		h.P = append(h.P, planet{N: get(r, "pl_name"), R: ptr(get(r, "pl_rade")), O: ptr(get(r, "pl_orbper")), A: ptr(get(r, "pl_orbsmax")), Q: ptr(get(r, "pl_eqt")), M: get(r, "discoverymethod"), Y: yr})
		np++
	}
	sort.Slice(order, func(i, j int) bool { return hosts[order[i]].D < hosts[order[j]].D })
	list := make([]*host, 0, len(order))
	for _, k := range order {
		list = append(list, hosts[k])
	}
	b, _ := json.Marshal(list)
	os.WriteFile(filepath.Join(*out, "hosts.json"), b, 0o644)
	fmt.Printf("hosts.json: %d stars with %d planets, %.1f MB\n", len(list), np, float64(len(b))/1e6)
}
