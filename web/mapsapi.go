package main

// The server side of maps.flowsearch.org: places of any kind in the part of the map you see, and directions.
//
//   GET /api/v1/places?cat=food&bbox=west,south,east,north   -> {"cat":"food","places":[{"x":lon,"y":lat,"n":"name","t":{"opening_hours":"..","phone":".."}}]}
//   GET /api/v1/route?profile=car|bike|foot&from=lon,lat&to=lon,lat   -> the OSRM answer (routes with a GeoJSON line, distance in metres, duration in seconds, steps)
//
// Places come from OpenStreetMap (ODbL) through public Overpass servers; the visitor's browser never talks to them, only this server does (with an honest
// User-Agent, one request per view, and the answer kept in memory for a minute so that panning back and forth does not ask again). Directions come from the
// OpenStreetMap community's routing service (routing.openstreetmap.de, OSRM, run by FOSSGIS). Nothing about the visitor is stored.

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var mpCats = map[string]string{
	"food":        `["amenity"~"^(restaurant|fast_food|food_court)$"]`,
	"cafe":        `["amenity"~"^(cafe|ice_cream)$"]`,
	"bar":         `["amenity"~"^(bar|pub|biergarten)$"]`,
	"hotel":       `["tourism"~"^(hotel|hostel|guest_house|motel|apartment)$"]`,
	"fuel":        `["amenity"="fuel"]`,
	"charging":    `["amenity"="charging_station"]`,
	"supermarket": `["shop"~"^(supermarket|convenience)$"]`,
	"pharmacy":    `["amenity"="pharmacy"]`,
	"toilets":     `["amenity"="toilets"]`,
	"atm":         `["amenity"~"^(atm|bank)$"]`,
	"playground":  `["leisure"="playground"]`,
	"waterpark":   `["leisure"="water_park"]`,
	"museum":      `["tourism"~"^(museum|gallery)$"]`,
}

var mpOverpass = []string{"https://overpass.private.coffee/api/interpreter", "https://overpass.kumi.systems/api/interpreter", "https://overpass-api.de/api/interpreter"}

var mpKeep = []string{"opening_hours", "phone", "website", "cuisine", "brand", "operator", "wheelchair", "fee", "capacity", "diet:vegan", "diet:vegetarian", "stars", "internet_access", "socket:type2", "socket:type2_combo", "socket:chademo"}

type mpAnswer struct {
	at   time.Time
	data []byte
}

var (
	mpMu    sync.Mutex
	mpCache = map[string]mpAnswer{}
	mpHits  = map[string][]time.Time{} // address hash -> request times in the last minute (memory only)
)

func mapsRate(r *http.Request, per int) bool {
	who := acctAddrHash(clientIP(r))
	mpMu.Lock()
	defer mpMu.Unlock()
	cut := time.Now().Add(-time.Minute)
	keep := mpHits[who+"|"+strconv.Itoa(per)][:0]
	for _, t := range mpHits[who+"|"+strconv.Itoa(per)] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= per {
		mpHits[who+"|"+strconv.Itoa(per)] = keep
		return false
	}
	mpHits[who+"|"+strconv.Itoa(per)] = append(keep, time.Now())
	return true
}

func apiPlaces(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	cat := r.URL.Query().Get("cat")
	filter, ok := mpCats[cat]
	if !ok {
		apiErr(w, 400, "bad_cat", "cat must be one of the known kinds of place")
		return
	}
	var x0, y0, x1, y1 float64
	if n, _ := fmt.Sscanf(r.URL.Query().Get("bbox"), "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 || x1 <= x0 || y1 <= y0 || y0 < -85 || y1 > 85 || x0 < -180 || x1 > 180 {
		apiErr(w, 400, "bad_bbox", "bbox=west,south,east,north")
		return
	}
	if (x1-x0)*(y1-y0) > 0.12 || x1-x0 > 0.6 || y1-y0 > 0.5 { // about 45 x 55 km: the map is zoomed in enough
		apiErr(w, 400, "too_big", "zoom in a little more")
		return
	}
	if !mapsRate(r, 90) {
		apiErr(w, 429, "slow_down", "too many requests; please wait a moment")
		return
	}
	// the box is rounded outwards to 0.01 degrees: nearby views share one answer
	rd := func(v float64, up bool) float64 {
		if up {
			return math.Ceil(v*100) / 100
		}
		return math.Floor(v*100) / 100
	}
	x0, y0, x1, y1 = rd(x0, false), rd(y0, false), rd(x1, true), rd(y1, true)
	key := fmt.Sprintf("%s|%.2f,%.2f,%.2f,%.2f", cat, x0, y0, x1, y1)
	mpMu.Lock()
	if a, ok := mpCache[key]; ok && time.Since(a.at) < time.Minute {
		mpMu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(a.data)
		return
	}
	if len(mpCache) > 300 {
		mpCache = map[string]mpAnswer{}
	}
	mpMu.Unlock()

	q := fmt.Sprintf(`[out:json][timeout:25];nwr%s(%.2f,%.2f,%.2f,%.2f);out center tags 500;`, filter, y0, x0, y1, x1)
	var body []byte
	var lastErr error
	for _, srv := range mpOverpass {
		req, _ := http.NewRequest("POST", srv, strings.NewReader(url.Values{"data": {q}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", "flowsearch-maps (open source search engine)")
		resp, err := (&http.Client{Timeout: 35 * time.Second}).Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
		resp.Body.Close()
		if resp.StatusCode == 200 && strings.Contains(string(b[:min(len(b), 400)]), `"elements"`) {
			body = b
			break
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if body == nil {
		_ = lastErr
		apiErr(w, 502, "busy", "the place servers are busy; please try again in a moment")
		return
	}
	var op struct {
		Elements []struct {
			Lat, Lon float64
			Center   *struct{ Lat, Lon float64 }
			Tags     map[string]string
		} `json:"elements"`
	}
	if json.Unmarshal(body, &op) != nil {
		apiErr(w, 502, "bad_answer", "the place servers gave an answer that could not be read")
		return
	}
	type place struct {
		X float64           `json:"x"`
		Y float64           `json:"y"`
		N string            `json:"n"`
		T map[string]string `json:"t,omitempty"`
	}
	out := make([]place, 0, len(op.Elements))
	for _, e := range op.Elements {
		lat, lon := e.Lat, e.Lon
		if e.Center != nil {
			lat, lon = e.Center.Lat, e.Center.Lon
		}
		if lat == 0 && lon == 0 {
			continue
		}
		t := map[string]string{}
		for _, k := range mpKeep {
			if v := e.Tags[k]; v != "" {
				t[k] = clean(v, 160)
			}
		}
		if a := strings.TrimSpace(e.Tags["addr:street"] + " " + e.Tags["addr:housenumber"]); a != "" {
			if c := e.Tags["addr:city"]; c != "" {
				a += ", " + strings.TrimSpace(e.Tags["addr:postcode"]+" "+c)
			}
			t["address"] = clean(a, 160)
		}
		name := e.Tags["name"]
		if name == "" {
			name = e.Tags["brand"]
		}
		if name == "" {
			name = e.Tags["operator"]
		}
		out = append(out, place{math.Round(lon*1e5) / 1e5, math.Round(lat*1e5) / 1e5, clean(name, 90), t})
	}
	b, _ := json.Marshal(map[string]any{"cat": cat, "places": out})
	mpMu.Lock()
	mpCache[key] = mpAnswer{time.Now(), b}
	mpMu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(b)
}

func apiRoute(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	q := r.URL.Query()
	prof := map[string]string{"car": "routed-car", "bike": "routed-bike", "foot": "routed-foot"}[q.Get("profile")]
	if prof == "" {
		apiErr(w, 400, "bad_profile", "profile=car, bike or foot")
		return
	}
	var fx, fy, tx, ty float64
	if n, _ := fmt.Sscanf(q.Get("from"), "%f,%f", &fx, &fy); n != 2 {
		apiErr(w, 400, "bad_from", "from=lon,lat")
		return
	}
	if n, _ := fmt.Sscanf(q.Get("to"), "%f,%f", &tx, &ty); n != 2 {
		apiErr(w, 400, "bad_to", "to=lon,lat")
		return
	}
	for _, v := range [][2]float64{{fx, fy}, {tx, ty}} {
		if v[0] < -180 || v[0] > 180 || v[1] < -85 || v[1] > 85 || math.IsNaN(v[0]+v[1]) {
			apiErr(w, 400, "bad_point", "a point is not on the Earth")
			return
		}
	}
	if !mapsRate(r, 30) {
		apiErr(w, 429, "slow_down", "too many requests; please wait a moment")
		return
	}
	u := fmt.Sprintf("https://routing.openstreetmap.de/%s/route/v1/driving/%.6f,%.6f;%.6f,%.6f?overview=full&geometries=geojson&steps=true&alternatives=false", prof, fx, fy, tx, ty)
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "flowsearch-maps (open source search engine)")
	resp, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		apiErr(w, 502, "busy", "the routing service did not answer")
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(resp.StatusCode)
	w.Write(b)
}

func init() {
	http.HandleFunc("/api/v1/places", apiPlaces)
	http.HandleFunc("/api/v1/route", apiRoute)
}
