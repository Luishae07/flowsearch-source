package main

// GET /api/osm/{z}/{x}/{y}.bin: the buildings of one map tile, for the flight simulator. The tile is OpenFreeMap's (OpenStreetMap data, ODbL, © OpenMapTiles);
// this server keeps only its "building" layer (the sim needs nothing else, so it is much smaller), packs it with gzip and keeps it on its disk
// (/media/data/osm-cache/z/x/y.bin) for two weeks. The name ends in .bin so that Cloudflare keeps a copy near the visitor too. Public map data: any page may read it.

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	osmDir  = "/media/data/osm-cache"
	osmKeep = 14 * 24 * time.Hour
)

var (
	osmMu      sync.Mutex
	osmAddress string
	osmAsked   time.Time
)

func init() { http.HandleFunc("/api/osm/", apiOSM) }

// osmTemplate: where OpenFreeMap's current tiles are (it changes when they renew the map), asked at most every six hours
func osmTemplate() string {
	osmMu.Lock()
	defer osmMu.Unlock()
	if osmAddress != "" && time.Since(osmAsked) < 6*time.Hour {
		return osmAddress
	}
	resp, err := naipClient.Get("https://tiles.openfreemap.org/planet")
	if err == nil {
		defer resp.Body.Close()
		var d struct {
			Tiles []string `json:"tiles"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&d) == nil && len(d.Tiles) > 0 {
			osmAddress, osmAsked = d.Tiles[0], time.Now()
		}
	}
	return osmAddress
}

// osmBuildings keeps only the layer called "building" of a vector tile (a protobuf message whose field 3 is a layer, the layer's field 1 its name)
func osmBuildings(tile []byte) []byte {
	var out []byte
	for p := 0; p < len(tile); {
		start := p
		key, n := binary.Uvarint(tile[p:])
		if n <= 0 || key&7 != 2 {
			break
		}
		p += n
		size, n := binary.Uvarint(tile[p:])
		if n <= 0 || size > uint64(len(tile)-p-n) {
			break
		}
		p += n
		layer := tile[p : p+int(size)]
		p += int(size)
		if key>>3 != 3 {
			continue
		}
		for q := 0; q < len(layer); {
			k, m := binary.Uvarint(layer[q:])
			if m <= 0 {
				break
			}
			q += m
			if k&7 == 0 {
				_, m = binary.Uvarint(layer[q:])
				if m <= 0 {
					break
				}
				q += m
				continue
			}
			l, m := binary.Uvarint(layer[q:])
			if k&7 != 2 || m <= 0 || l > uint64(len(layer)-q-m) {
				break
			}
			q += m
			if k>>3 == 1 {
				if string(layer[q:q+int(l)]) == "building" {
					out = append(out, tile[start:p]...)
				}
				break
			}
			q += int(l)
		}
	}
	return out
}

func apiOSM(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/osm/"), ".bin"), "/")
	if r.Method != http.MethodGet || len(parts) != 3 {
		http.NotFound(w, r)
		return
	}
	z, e1 := strconv.Atoi(parts[0])
	x, e2 := strconv.Atoi(parts[1])
	y, e3 := strconv.Atoi(parts[2])
	if e1 != nil || e2 != nil || e3 != nil || z != 14 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	path := filepath.Join(osmDir, "14", strconv.Itoa(x), strconv.Itoa(y)+".bin")
	send := func(packed []byte) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Write(packed)
	}
	old, oldErr := []byte(nil), error(nil)
	if info, err := os.Stat(path); err == nil {
		old, oldErr = os.ReadFile(path)
		if oldErr == nil && time.Since(info.ModTime()) < osmKeep {
			send(old)
			return
		}
	}
	who := r.Header.Get("CF-Connecting-IP")
	if who == "" {
		who, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	if !tileAllowed(who) {
		http.Error(w, "too many map tiles", http.StatusTooManyRequests)
		return
	}
	fail := func() {
		if len(old) > 0 { // an out of date copy is better than none
			send(old)
			return
		}
		http.Error(w, "no tile", http.StatusBadGateway)
	}
	address := osmTemplate()
	if address == "" {
		fail()
		return
	}
	address = strings.NewReplacer("{z}", parts[0], "{x}", parts[1], "{y}", parts[2]).Replace(address)
	req, _ := http.NewRequestWithContext(r.Context(), "GET", address, nil)
	req.Header.Set("User-Agent", "FlowsearchFlight/1.0 (+https://flowsearch.org/bots)")
	resp, err := naipClient.Do(req) // the client unpacks gzip by itself
	if err != nil {
		fail()
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fail()
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
	if err != nil {
		fail()
		return
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	zw.Write(osmBuildings(data))
	zw.Close()
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		tmp := path + ".tmp" + strconv.FormatInt(time.Now().UnixNano(), 36)
		if os.WriteFile(tmp, buf.Bytes(), 0o644) == nil && os.Rename(tmp, path) != nil {
			os.Remove(tmp)
		}
	}
	send(buf.Bytes())
}
