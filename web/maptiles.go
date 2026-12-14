package main

// POST /api/forum-map?z=&y=&x=: one Esri World Imagery picture for the forum map of /live. This server asks Esri with the
// ArcGIS key (/srv/secrets/arcgis_api_key), so the key is never in the page and Esri does not see the visitor. Nothing is
// stored here. Only the site's own pages are served (and maps.flowsearch.org, whose satellite view uses it too), and the
// number per visitor and minute is limited.

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const tilePerMinute = 8000 // for one visitor; no limit per day (past Esri's free allowance, Esri decides what happens)

// the other sites of ours whose maps use these pictures
var tileOrigins = map[string]bool{"https://maps.flowsearch.org": true, "https://amenity.flowsearch.org": true, "https://town.flowsearch.org": true, "https://flight.flowsearch.org": true}

var (
	tileMu     sync.Mutex
	tileMinute int64
	tileSeen   = map[string]int{}
	// many pictures are asked for at once while a map moves: keep plenty of connections to Esri open (the default keeps only two idle ones, so
	// nearly every picture paid for a new secure connection), and speak HTTP/2 where Esri offers it
	tileClient = &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true,
		MaxIdleConns: 128, MaxIdleConnsPerHost: 64, IdleConnTimeout: 90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second, DialContext: (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
	}}
)

func mapKey() string {
	b, _ := os.ReadFile(fsSecrets + "/arcgis_api_key")
	return strings.TrimSpace(string(b))
}

// tileAllowed counts one picture for this visitor; false when the limit is reached.
func tileAllowed(who string) bool {
	tileMu.Lock()
	defer tileMu.Unlock()
	now := time.Now().UTC()
	if m := now.Unix() / 60; m != tileMinute {
		tileMinute, tileSeen = m, map[string]int{}
	}
	if tileSeen[who] >= tilePerMinute {
		return false
	}
	tileSeen[who]++
	return true
}

// ownPage: the request comes from a page of this site (browsers say so; other websites cannot change what their visitors' browsers say).
func ownPage(r *http.Request) bool {
	if s := r.Header.Get("Sec-Fetch-Site"); s != "" {
		return s == "same-origin"
	}
	u, err := url.Parse(r.Header.Get("Referer"))
	return err == nil && u.Host != "" && u.Host == r.Host
}

func apiMapTile(w http.ResponseWriter, r *http.Request) {
	// asked for with POST: Cloudflare in front never keeps such an answer, whatever its rules say
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	n, ok := tileNumbers(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	// the browser itself writes Origin; another website cannot pretend to be one of ours
	if origin := r.Header.Get("Origin"); tileOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	} else if !ownPage(r) {
		http.Error(w, "only for the pages of this site", http.StatusForbidden)
		return
	}
	sendEsriTile(w, r, n)
}

// tileNumbers: z, y and x of the picture asked for, if there is such a picture.
func tileNumbers(r *http.Request) (n [3]int, ok bool) {
	ok = true
	for i, name := range []string{"z", "y", "x"} {
		v, err := strconv.Atoi(r.URL.Query().Get(name))
		n[i], ok = v, ok && err == nil && v >= 0
	}
	return n, ok && n[0] <= 18 && n[1] < 1<<n[0] && n[2] < 1<<n[0]
}

// sendEsriTile counts the picture for this visitor, fetches it from Esri with the key and passes it on.
func sendEsriTile(w http.ResponseWriter, r *http.Request, n [3]int) {
	key := mapKey()
	if key == "" {
		http.NotFound(w, r)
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
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "https://ibasemaps-api.arcgis.com/arcgis/rest/services/World_Imagery/MapServer/tile/"+
		strconv.Itoa(n[0])+"/"+strconv.Itoa(n[1])+"/"+strconv.Itoa(n[2])+"?token="+url.QueryEscape(key), nil)
	req.Header.Set("Referer", "https://flowsearch.org/") // a key limited to this site is accepted
	resp, err := tileClient.Do(req)
	if err != nil {
		http.Error(w, "no map picture", http.StatusBadGateway) // the error text holds the address with the key: never shown
		return
	}
	defer resp.Body.Close()
	kind := resp.Header.Get("Content-Type")
	if resp.StatusCode != 200 || !strings.HasPrefix(kind, "image/") {
		http.Error(w, "no map picture", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, no-store") // no copy anywhere: Esri's pictures are not stored
	w.Header().Set("CDN-Cache-Control", "no-store")          // Cloudflare in front would otherwise keep a copy and hand it to anybody
	w.Header().Set("Cloudflare-CDN-Cache-Control", "no-store")
	// with f=jxl the picture is passed on as JPEG XL (turned into it in memory, still nothing stored)
	if r.URL.Query().Get("f") == "jxl" && strings.Contains(kind, "jpeg") {
		data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		if err != nil {
			http.Error(w, "no map picture", http.StatusBadGateway)
			return
		}
		if j := jxlBytes(data); j != nil {
			w.Header().Set("Content-Type", "image/jxl")
			data = j
		}
		w.Write(data)
		return
	}
	io.Copy(w, io.LimitReader(resp.Body, 2<<20))
}

func init() { http.HandleFunc("/api/forum-map", apiMapTile) }
