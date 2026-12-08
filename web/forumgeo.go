package main

// Where the forum servers really are, for the map in the Forums tab of /live.
// Every forum server name (the "instance" of the posts) is turned into an IP address by DNS, and our own location data (geoip.go) says where
// that address is. Nothing is sent to an outside service except the DNS question. The answers are kept in forum-geo.json in the data folder.
// A forum behind a CDN (Cloudflare, Fastly, ...) shows the place of the CDN's address: that is marked with cdn=true.
//   GET /api/forum-geo  ->  {"servers":[{"h":"lemmy.ml","lat":48.8,"lon":2.3,"cc":"FR","n":123456,"cdn":false}, ...],"known":N,"all":N}

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type geoRec struct {
	Lat, Lon float64
	CC       string
	Org      string
	CDN      bool
	At       int64
	Fail     int64 // when the last lookup failed (it is tried again after a day)
}

var (
	geoMu   sync.Mutex
	geoData = map[string]geoRec{}
	geoFile = fsData + "/forum-geo.json"
)

func geoLoad() {
	geoMu.Lock()
	defer geoMu.Unlock()
	if b, err := os.ReadFile(geoFile); err == nil {
		json.Unmarshal(b, &geoData)
	}
}

func geoSave() { // (geoMu held)
	b, _ := json.Marshal(geoData)
	tmp := geoFile + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, geoFile)
	}
}

func geoLookup(host string) (geoRec, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
	if err != nil || len(ips) == 0 {
		return geoRec{}, err
	}
	loc, ok := ipLookup(ips[0].String())
	if !ok {
		return geoRec{}, net.InvalidAddrError("not found")
	}
	return geoRec{Lat: loc.Lat, Lon: loc.Lon, CC: loc.Country, Org: loc.Org, CDN: loc.CDN, At: time.Now().Unix()}, nil
}

// forumServers: the forum server names and how many posts each has.
func forumServers() map[string]int {
	x := forumIndex()
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := make(map[string]int, len(x.instNames))
	for i, n := range x.instNames {
		if i < len(x.instN) && x.instN[i] > 0 {
			out[n] = x.instN[i]
		}
	}
	return out
}

func geoWorker() {
	geoLoad()
	for ipDB.Load() == nil { // wait for the location data
		time.Sleep(10 * time.Second)
	}
	time.Sleep(2 * time.Minute) // after the forum index has loaded
	for {
		servers := forumServers()
		var todo []string
		now := time.Now().Unix()
		geoMu.Lock()
		for h := range servers {
			if r, ok := geoData[h]; ok && (r.Fail == 0 || now-r.Fail < 86400) {
				continue
			}
			todo = append(todo, h)
		}
		geoMu.Unlock()
		sort.Slice(todo, func(i, j int) bool { return servers[todo[i]] > servers[todo[j]] }) // the biggest servers first
		for _, h := range todo {
			rec, err := geoLookup(h)
			geoMu.Lock()
			if err != nil {
				geoData[h] = geoRec{Fail: time.Now().Unix()}
			} else {
				geoData[h] = rec
			}
			geoMu.Unlock()
		}
		if len(todo) > 0 {
			geoMu.Lock()
			geoSave()
			geoMu.Unlock()
			log.Printf("forum map: placed %d forum servers", len(todo))
		}
		time.Sleep(15 * time.Minute)
	}
}

func apiForumGeo(w http.ResponseWriter, r *http.Request) {
	servers := forumServers()
	type row struct {
		H   string  `json:"h"`
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
		CC  string  `json:"cc"`
		N   int     `json:"n"`
		CDN bool    `json:"cdn"`
	}
	var out []row
	geoMu.Lock()
	for h, n := range servers {
		if g, ok := geoData[h]; ok && g.Fail == 0 && g.CC != "" {
			out = append(out, row{h, g.Lat, g.Lon, g.CC, n, g.CDN})
		}
	}
	known, total := len(out), len(servers)
	geoMu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].N > out[j].N })
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=120")
	json.NewEncoder(w).Encode(map[string]any{"servers": out, "known": known, "all": total})
}

func init() {
	http.HandleFunc("/api/forum-geo", apiForumGeo)
	go geoWorker()
}
