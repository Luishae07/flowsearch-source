package main

// GET /api/naip?z=&y=&x=: one NAIP aerial picture of the United States (USDA / USGS, public domain, about 60 cm) for the flight simulator.
// The first time a picture is asked for, this server fetches it from the U.S. Geological Survey, turns the JPEG into JPEG XL (lossless: the JPEG could be
// rebuilt bit for bit, and the file is about 14 percent smaller) and keeps that on its disk (/media/data/naip-cache/z/x/y.jxl). After that the copy is
// sent as it is, as image/jxl. USGS never sees the visitor. NAIP is public domain, so keeping copies is allowed (unlike Esri's pictures, never kept: see maptiles.go).
// If the encoder is not there or fails, the JPEG is kept and sent instead. The number per visitor and minute is limited the same way as for the Esri relay,
// and nothing new is stored once the folder holds more than naipMaxBytes.

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	naipDir      = "/media/data/naip-cache"
	naipMaxBytes = 40 << 30 // stop storing new pictures past 40 GB
	naipMerc     = 40075016.685578488
)

var (
	naipClient = &http.Client{Timeout: 25 * time.Second, Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true,
		MaxIdleConns: 64, MaxIdleConnsPerHost: 32, IdleConnTimeout: 90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second, DialContext: (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
	}}
	naipSlots   = make(chan struct{}, 16) // at most this many pictures are asked of USGS at once
	naipEnc     = make(chan struct{}, 4)  // and this many are turned into JPEG XL at once
	naipMu      sync.Mutex
	naipLocks   = map[string]*sync.Mutex{}
	naipBytes   atomic.Int64
	naipCounted sync.Once
)

// the name ending in .bin is the one the simulator uses: Cloudflare keeps a copy of such answers near the visitor
func init() { http.HandleFunc("/api/naip", apiNaip); http.HandleFunc("/api/naip.bin", apiNaip) }

// naipCount adds up what the folder already holds (once, in the background)
func naipCount() {
	naipCounted.Do(func() {
		go func() {
			var total int64
			filepath.Walk(naipDir, func(_ string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					total += info.Size()
				}
				return nil
			})
			naipBytes.Add(total)
		}()
	})
}

// naipURL: where USGS has this picture. Up to level 16 the cached tiles of USGS Imagery Only (NAIP and Landsat), deeper the NAIP image service.
func naipURL(z, y, x int) string {
	if z <= 16 {
		return fmt.Sprintf("https://basemap.nationalmap.gov/arcgis/rest/services/USGSImageryOnly/MapServer/tile/%d/%d/%d", z, y, x)
	}
	s := naipMerc / float64(int(1)<<uint(z))
	return fmt.Sprintf("https://imagery.nationalmap.gov/arcgis/rest/services/USGSNAIPImagery/ImageServer/exportImage?bbox=%f,%f,%f,%f&bboxSR=3857&imageSR=3857&size=256,256&format=jpg&f=image",
		float64(x)*s-naipMerc/2, naipMerc/2-float64(y+1)*s, float64(x+1)*s-naipMerc/2, naipMerc/2-float64(y)*s)
}

// jxlBytes turns a JPEG into JPEG XL without losing anything (cjxl, from the libjxl tools), in memory through pipes: nothing is written. nil if it cannot.
func jxlBytes(jpeg []byte) []byte {
	naipEnc <- struct{}{}
	defer func() { <-naipEnc }()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cjxl", "-", "-", "--quiet")
	cmd.Stdin = bytes.NewReader(jpeg)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return nil
	}
	return out
}

// forBrowser: with f=jpg a kept JPEG XL is turned back into its JPEG, for browsers that cannot open JPEG XL.
func forBrowser(r *http.Request, data []byte, kind string) ([]byte, string) {
	if kind != "image/jxl" || r.URL.Query().Get("f") != "jpg" {
		return data, kind
	}
	naipEnc <- struct{}{}
	defer func() { <-naipEnc }()
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "djxl", "-", "-", "--output_format", "jpeg", "--quiet")
	cmd.Stdin = bytes.NewReader(data)
	if out, err := cmd.Output(); err == nil && len(out) > 0 {
		return out, "image/jpeg"
	}
	return data, kind
}

func apiNaip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	n, ok := tileNumbers(r) // z, y, x
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*") // public domain pictures, and one cached copy has to serve every page
	naipCount()
	z, y, x := n[0], n[1], n[2]
	base := filepath.Join(naipDir, strconv.Itoa(z), strconv.Itoa(x), strconv.Itoa(y))
	send := func(data []byte, kind string) {
		data, kind = forBrowser(r, data, kind)
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "public, max-age=604800") // public domain: the visitor's browser may keep it too
		w.Write(data)
	}
	// a copy already there: JPEG XL first, then a JPEG (kept when the encoder was not available)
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
	// one visitor's request fetches it, the others asking for the same picture meanwhile wait for the copy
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
	req, _ := http.NewRequestWithContext(r.Context(), "GET", naipURL(z, y, x), nil)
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
	// JPEG XL from the very first time: turned into it (a few thousandths of a second) before it is sent
	ext := ".jpg"
	if strings.Contains(kind, "jpeg") {
		if j := jxlBytes(data); j != nil {
			data, kind, ext = j, "image/jxl", ".jxl"
		}
	}
	send(data, kind)
	if naipBytes.Load() < naipMaxBytes && keepFile(base+ext, data) {
		naipBytes.Add(int64(len(data)))
	}
}

// keepFile writes a cache file whole or not at all, and says in the log when it cannot (a folder the service may not write, a full disk)
func keepFile(path string, data []byte) bool {
	tmp := path + ".tmp" + strconv.FormatInt(time.Now().UnixNano(), 36)
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		err = os.WriteFile(tmp, data, 0o644)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
		log.Println("tile cache:", err)
		return false
	}
	return true
}
