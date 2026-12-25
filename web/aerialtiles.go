package main

// GET /api/aerial?src=&z=&y=&x=: one aerial photo tile of another country's national open photos, for the flight simulator (see naiptiles.go for the US).
// Each source is a government's open aerial photos (open licences that allow keeping copies). The first time a tile is asked for, this server fetches it,
// turns the JPEG into JPEG XL (lossless, about 14 percent smaller) and keeps it on its disk (/media/data/aerial-cache/src/z/x/y.jxl); after that the copy is
// sent as it is, as image/jxl. The country never sees the visitor. The number per visitor and minute is limited like the Esri relay, and nothing new is
// stored once the folder holds more than aerialMaxBytes.
//
//	fr  France        IGN, Licence Ouverte 2.0                    data.geopf.fr (ORTHOIMAGERY.ORTHOPHOTOS)
//	ch  Switzerland   swisstopo SWISSIMAGE (open government data)  wmts.geo.admin.ch
//	es  Spain         PNOA, Instituto Geografico Nacional, CC BY 4.0  www.ign.es
//	at  Austria       basemap.at, CC BY 4.0                         mapsneu.wien.gv.at (30 cm orthophoto)

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	aerialDir      = "/media/data/aerial-cache"
	aerialMaxBytes = 40 << 30
)

// aerialURL: where each source has the tile (z, y = row, x = column in the usual web map numbering)
var aerialURL = map[string]func(z, y, x int) string{
	"fr": func(z, y, x int) string {
		return fmt.Sprintf("https://data.geopf.fr/wmts?SERVICE=WMTS&REQUEST=GetTile&VERSION=1.0.0&LAYER=ORTHOIMAGERY.ORTHOPHOTOS&STYLE=normal&FORMAT=image/jpeg&TILEMATRIXSET=PM&TILEMATRIX=%d&TILEROW=%d&TILECOL=%d", z, y, x)
	},
	"ch": func(z, y, x int) string {
		return fmt.Sprintf("https://wmts.geo.admin.ch/1.0.0/ch.swisstopo.swissimage/default/current/3857/%d/%d/%d.jpeg", z, x, y)
	},
	"es": func(z, y, x int) string {
		return fmt.Sprintf("https://www.ign.es/wmts/pnoa-ma?service=WMTS&request=GetTile&version=1.0.0&layer=OI.OrthoimageCoverage&style=default&format=image/jpeg&tilematrixset=GoogleMapsCompatible&tilematrix=%d&tilerow=%d&tilecol=%d", z, y, x)
	},
	"at": func(z, y, x int) string {
		return fmt.Sprintf("https://mapsneu.wien.gv.at/basemap/bmaporthofoto30cm/normal/google3857/%d/%d/%d.jpeg", z, y, x)
	},
}

var (
	aerialBytes   atomic.Int64
	aerialCounted sync.Once
)

func init() { http.HandleFunc("/api/aerial", apiAerial) }

func aerialCount() {
	aerialCounted.Do(func() {
		go func() {
			var total int64
			filepath.Walk(aerialDir, func(_ string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					total += info.Size()
				}
				return nil
			})
			aerialBytes.Add(total)
		}()
	})
}

func apiAerial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	src := r.URL.Query().Get("src")
	build, known := aerialURL[src]
	n, ok := tileNumbers(r) // z, y, x
	if !known || !ok {
		http.NotFound(w, r)
		return
	}
	if origin := r.Header.Get("Origin"); tileOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	} else if !ownPage(r) {
		http.Error(w, "only for the pages of this site", http.StatusForbidden)
		return
	}
	aerialCount()
	z, y, x := n[0], n[1], n[2]
	base := filepath.Join(aerialDir, src, strconv.Itoa(z), strconv.Itoa(x), strconv.Itoa(y))
	send := func(data []byte, kind string) {
		data, kind = forBrowser(r, data, kind)
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Write(data)
	}
	have := func() bool {
		if data, err := os.ReadFile(base + ".jxl"); err == nil && len(data) > 0 {
			send(data, "image/jxl")
			return true
		}
		if data, err := os.ReadFile(base + ".jpg"); err == nil && len(data) > 0 {
			send(data, "image/jpeg")
			return true
		}
		return false
	}
	if have() {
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
	naipMu.Lock()
	lock := naipLocks[base]
	if lock == nil {
		lock = &sync.Mutex{}
		naipLocks[base] = lock
	}
	naipMu.Unlock()
	lock.Lock()
	defer func() { lock.Unlock(); naipMu.Lock(); delete(naipLocks, base); naipMu.Unlock() }()
	if have() {
		return
	}
	naipSlots <- struct{}{}
	defer func() { <-naipSlots }()
	req, _ := http.NewRequestWithContext(r.Context(), "GET", build(z, y, x), nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; FlowsearchFlight/1.0; +https://flowsearch.org/bots)")
	resp, err := naipClient.Do(req)
	if err != nil {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	kind := resp.Header.Get("Content-Type")
	if resp.StatusCode != 200 || !strings.HasPrefix(kind, "image/") {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil || len(data) < 200 {
		http.Error(w, "no picture", http.StatusBadGateway)
		return
	}
	ext := ".jpg"
	if strings.Contains(kind, "jpeg") {
		if j := jxlBytes(data); j != nil {
			data, kind, ext = j, "image/jxl", ".jxl"
		}
	}
	send(data, kind)
	if aerialBytes.Load() < aerialMaxBytes && keepFile(base+ext, data) {
		aerialBytes.Add(int64(len(data)))
	}
}
