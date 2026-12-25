package main

// GET /api/satellites: orbits of the best known satellites for the globe on /worldmap, from CelesTrak. Asked at most once
// in six hours and kept in a file. Each entry: name, epoch (ms), inclination, node, perigee, mean anomaly, turns a day, eccentricity.

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	satFile  = fsData + "/satellites.json"
	satMu    sync.Mutex
	satTried time.Time
)

func satFetch() error {
	client := &http.Client{Timeout: 20 * time.Second}
	seen := map[int]bool{}
	var out [][]any
	for _, group := range []string{"stations", "visual", "weather", "science", "resource"} {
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
			if err != nil || seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			out = append(out, []any{s.Name, t.UnixMilli(), s.Inc, s.Node, s.Peri, s.Anom, s.Turns, s.Ecc})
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
