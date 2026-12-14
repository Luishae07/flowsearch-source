package main

// GET /api/old.bin?id=&z=&y=&x=: one tile of the flight simulator's older pictures. Which sources there are is read from the simulator's own old.json
// (so only those can be asked for). The first time, this server fetches the tile, turns a JPEG into JPEG XL and keeps it under naipDir/old/<id>/;
// after that the copy is sent. The sources are public domain or openly licensed (credited on the page).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	oldList = "/srv/uploads/flowsites/flight/old.json"
	oldNaip = "https://planetarycomputer.microsoft.com/api/data/v1/mosaic"
)

type oldSource struct {
	ID   string   `json:"id"`
	URL  string   `json:"url"`
	Naip []string `json:"naip"`
}

var (
	oldMu       sync.Mutex
	oldSearches = map[string]string{} // the NAIP year pair's search number at the Planetary Computer, registered once
)

func init() { http.HandleFunc("/api/old.bin", apiOld) }

func findOld(id string) (oldSource, bool) {
	data, err := os.ReadFile(oldList)
	if err != nil {
		return oldSource{}, false
	}
	var list []oldSource
	if json.Unmarshal(data, &list) != nil {
		return oldSource{}, false
	}
	for _, s := range list {
		if s.ID == id && (s.URL != "" || len(s.Naip) > 0) {
			return s, true
		}
	}
	return oldSource{}, false
}

func oldSearch(years []string) (string, error) {
	oldMu.Lock()
	defer oldMu.Unlock()
	key := strings.Join(years, ",")
	if id := oldSearches[key]; id != "" {
		return id, nil
	}
	body, _ := json.Marshal(map[string]any{"collections": []string{"naip"}, "filter-lang": "cql2-json",
		"filter": map[string]any{"op": "in", "args": []any{map[string]string{"property": "naip:year"}, years}}})
	resp, err := naipClient.Post(oldNaip+"/register", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var got struct {
		SearchID string `json:"searchid"`
		ID       string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&got); err != nil {
		return "", err
	}
	id := got.SearchID
	if id == "" {
		id = got.ID
	}
	if id == "" {
		return "", fmt.Errorf("no search number (%s)", resp.Status)
	}
	oldSearches[key] = id
	return id, nil
}

func apiOld(w http.ResponseWriter, r *http.Request) {
	n, ok := tileNumbers(r) // z, y, x
	src, found := findOld(r.URL.Query().Get("id"))
	if r.Method != http.MethodGet || !ok || !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	naipCount()
	z, y, x := n[0], n[1], n[2]
	base := filepath.Join(naipDir, "old", filepath.Base(src.ID), strconv.Itoa(z), strconv.Itoa(x), strconv.Itoa(y))
	send := func(data []byte, kind string) {
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Write(data)
	}
	if data, err := os.ReadFile(base + ".jxl"); err == nil && len(data) > 0 {
		send(data, "image/jxl")
		return
	}
	if data, err := os.ReadFile(base + ".img"); err == nil && len(data) > 0 { // a PNG, kept as it came
		send(data, http.DetectContentType(data))
		return
	}
	who := r.Header.Get("CF-Connecting-IP")
	if who == "" {
		who, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	if !tileAllowed(who) {
		http.Error(w, "too many map pictures", http.StatusTooManyRequests)
		return
	}
	address := src.URL
	if len(src.Naip) > 0 {
		id, err := oldSearch(src.Naip)
		if err != nil {
			http.Error(w, "no picture", http.StatusBadGateway)
			return
		}
		address = oldNaip + "/" + id + "/tiles/WebMercatorQuad/{z}/{x}/{y}@1x.jpg?collection=naip&assets=image&asset_bidx=image%7C1%2C2%2C3"
	}
	size := naipMerc / float64(int(1)<<uint(z))
	box := fmt.Sprintf("%f,%f,%f,%f", float64(x)*size-naipMerc/2, naipMerc/2-float64(y+1)*size, float64(x+1)*size-naipMerc/2, naipMerc/2-float64(y)*size)
	address = strings.NewReplacer("{z}", strconv.Itoa(z), "{x}", strconv.Itoa(x), "{y}", strconv.Itoa(y), "{bbox}", box).Replace(address)
	naipSlots <- struct{}{}
	defer func() { <-naipSlots }()
	req, err := http.NewRequestWithContext(r.Context(), "GET", address, nil)
	if err != nil {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; FlowsearchFlight/1.0; +https://flowsearch.org/bots)")
	resp, err := naipClient.Do(req)
	if err != nil {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	kind := resp.Header.Get("Content-Type")
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != 200 || !strings.HasPrefix(kind, "image/") || err != nil || len(data) < 200 {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	ext := ".img"
	if strings.Contains(kind, "jp") { // image/jpeg, and the Planetary Computer's image/jpg
		if j := jxlBytes(data); j != nil {
			data, kind, ext = j, "image/jxl", ".jxl"
		}
	}
	send(data, kind)
	if naipBytes.Load() < naipMaxBytes && keepFile(base+ext, data) {
		naipBytes.Add(int64(len(data)))
	}
}
