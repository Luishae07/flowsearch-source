package main

// GET /api/satellites: orbits of the best known satellites for the globe on /worldmap, from CelesTrak. Asked at most once
// in six hours and kept in a file. Each entry: name, epoch (ms), inclination, node, perigee, mean anomaly, turns a day, eccentricity.

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"regexp"
	"sync"
	"time"
)

var (
	satFile  = fsData + "/satellites.json"
	satMu    sync.Mutex
	satTried time.Time
)

// which of NASA's models (in fsData/satmodels) stands for a satellite, by CelesTrak's name for it
var satNames = []struct{ name, model string }{
	{`ISS \(ZARYA\)`, "iss"}, {`HST`, "hubble"}, {`AQUA`, "aqua"}, {`AURA`, "aura"}, {`TERRA`, "terra"}, {`LANDSAT 7`, "landsat7"}, {`LANDSAT [89]`, "landsat8"},
	{`ICESAT-2`, "icesat2"}, {`CXO`, "chandra"}, {`FGRST.*|GLAST.*|FERMI.*`, "fermi"}, {`CALIPSO`, "calipso"}, {`CLOUDSAT`, "cloudsat"}, {`CYGFM.*|CYGNSS.*`, "cygnss"},
	{`GOES \d+`, "goes"}, {`GRACE-FO.*`, "grace"}, {`JASON-\d`, "jason"}, {`SENTINEL-6.*`, "sentinel6"}, {`MMS \d`, "mms"}, {`OCO[ -]2`, "oco2"}, {`ICON`, "icon"},
	{`NOAA (15|18|19)`, "poes"}, {`SDO`, "sdo"}, {`SWIFT`, "swift"}, {`TDRS \d+`, "tdrs"}, {`SUOMI NPP|NOAA (20|21).*`, "suomi"}, {`GPM-CORE`, "gpm"}, {`TESS`, "tess"},
	{`AIM`, "aim"}, {`IBEX`, "ibex"},
}

var satMatch = func() (m []*regexp.Regexp) {
	for _, n := range satNames {
		m = append(m, regexp.MustCompile(`^(?:`+n.name+`)$`))
	}
	return
}()

func satModel(name string) string {
	for i, re := range satMatch {
		if re.MatchString(name) {
			return satNames[i].model
		}
	}
	return ""
}

func satFetch() error {
	client := &http.Client{Timeout: 60 * time.Second}
	seen := map[int]bool{}
	var out [][]any
	for _, group := range []string{"active"} { // one request holds every working satellite; only those with a 3D model are kept
		req, _ := http.NewRequest("GET", "https://celestrak.org/NORAD/elements/gp.php?FORMAT=json&GROUP="+group, nil)
		req.Header.Set("User-Agent", "Flowsearch/1.0 https://flowsearch.org/bots")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		var list []struct {
			Name  string  `json:"OBJECT_NAME"`
			ID    int     `json:"NORAD_CAT_ID"`
			Epoch string  `json:"EPOCH"`
			Inc   float64 `json:"INCLINATION"`
			Node  float64 `json:"RA_OF_ASC_NODE"`
			Peri  float64 `json:"ARG_OF_PERICENTER"`
			Anom  float64 `json:"MEAN_ANOMALY"`
			Turns float64 `json:"MEAN_MOTION"`
			Ecc   float64 `json:"ECCENTRICITY"`
		}
		err = json.NewDecoder(resp.Body).Decode(&list)
		resp.Body.Close()
		if err != nil {
			return err
		}
		for _, s := range list {
			t, err := time.Parse("2006-01-02T15:04:05.999999", s.Epoch)
			model := satModel(s.Name)
			if err != nil || seen[s.ID] || model == "" {
				continue
			}
			seen[s.ID] = true
			out = append(out, []any{s.Name, t.UnixMilli(), s.Inc, s.Node, s.Peri, s.Anom, s.Turns, s.Ecc, model})
		}
	}
	if len(out) == 0 {
		return errors.New("no satellites in the answer")
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return os.WriteFile(satFile, b, 0o644)
}

func apiSatellites(w http.ResponseWriter, r *http.Request) {
	satMu.Lock()
	info, err := os.Stat(satFile)
	if (err != nil || time.Since(info.ModTime()) > 6*time.Hour) && time.Since(satTried) > time.Hour {
		satTried = time.Now()
		if e := satFetch(); e != nil {
			log.Println("satellites:", e)
		}
	}
	satMu.Unlock()
	b, err := os.ReadFile(satFile)
	if err != nil {
		http.Error(w, "no satellites yet", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(b)
}

func init() { http.HandleFunc("/api/satellites", apiSatellites) }
