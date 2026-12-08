package main

// The 3D models of a place, for the map card of a search result: GET /api/scans/near?lat=..&lon=.. gives the photo meshes and the Esri scene
// layers whose area covers that point (the lists of the Mesh Atlas at mesh.flowsearch.org: scans.json and sources.json). Each answer has a
// link that opens the atlas at that place. The lists are read from disk once, when the first request comes (a change needs a restart).

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
)

var meshDir = fsEnv("FLOWSEARCH_MESH_DIR", "/srv/uploads/flowsites/earthmesh")

const meshSite = "https://mesh.flowsearch.org"

type meshScan struct {
	ID    string      `json:"id"`
	T     string      `json:"t"`
	O     string      `json:"o"`
	E     [][]float64 `json:"e"`
	V     float64     `json:"v"`
	Type  string      `json:"type"`
	photo bool
}

var (
	meshOnce  sync.Once
	meshScans []meshScan
)

func loadMeshScans() {
	var a, b []meshScan
	if d, err := os.ReadFile(meshDir + "/scans.json"); err == nil {
		json.Unmarshal(d, &a)
	}
	if d, err := os.ReadFile(meshDir + "/sources.json"); err == nil {
		json.Unmarshal(d, &b)
	}
	for i := range b {
		b[i].photo = b[i].Type == "3dt" // a photo mesh streamed as 3D Tiles (Berlin, Hamburg, Bochum, Hong Kong)
		if b[i].ID == "" {
			b[i].ID = fmt.Sprintf("src%d", i)
		}
	}
	for _, s := range append(b, a...) {
		// a scan whose area is wider than 3 degrees has a wrong extent (one such layer "covers" Berlin and Paris): leave it out
		if len(s.E) == 2 && len(s.E[0]) == 2 && len(s.E[1]) == 2 && s.E[1][0]-s.E[0][0] <= 5 && s.E[1][1]-s.E[0][1] <= 5 {
			meshScans = append(meshScans, s)
		}
	}
}

func scansNear(w http.ResponseWriter, r *http.Request) {
	lat, e1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, e2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if e1 != nil || e2 != nil || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
		http.Error(w, `{"error":"lat and lon, please"}`, 400)
		return
	}
	meshOnce.Do(loadMeshScans)
	var hit []meshScan
	for _, s := range meshScans {
		if lon >= s.E[0][0] && lon <= s.E[1][0] && lat >= s.E[0][1] && lat <= s.E[1][1] {
			hit = append(hit, s)
		}
	}
	// photo meshes first, then the scans with the most views
	sort.SliceStable(hit, func(i, j int) bool {
		if hit[i].photo != hit[j].photo {
			return hit[i].photo
		}
		return hit[i].V > hit[j].V
	})
	if len(hit) > 4 {
		hit = hit[:4]
	}
	type item struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Owner string `json:"owner,omitempty"`
		Kind  string `json:"kind"`
		URL   string `json:"url"`
	}
	out := []item{}
	for _, s := range hit {
		kind, h := "3D scan (Esri scene layer)", 600
		if s.photo {
			kind, h = "photo mesh of the city", 900
		} else if s.E[1][0]-s.E[0][0] > 0.04 || s.E[1][1]-s.E[0][1] > 0.04 {
			h = 1500
		}
		out = append(out, item{s.ID, s.T, s.O, kind, fmt.Sprintf("%s/cesium.html?lon=%.5f&lat=%.5f&h=%d", meshSite, lon, lat, h)})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	json.NewEncoder(w).Encode(map[string]any{"scans": out})
}

func init() { http.HandleFunc("/api/scans/near", scansNear) }
