package main

// Live cars from people's phones (earth.flowsearch.org). A person who chooses to share opens a WebSocket here and their phone sends its position every
// 2 to 5 seconds; everybody who looks at the earth gets the cars in their view, pushed every 2 seconds.
//
//   /ws/cars?mode=share   the phone sends {"lat":..,"lon":..,"speed":m/s,"heading":deg} (a message every 2-5 s)
//   /ws/cars?mode=watch   the viewer sends {"b":[west,south,east,north]} and gets {"n":cars_total,"cars":[[id,lat,lon,heading],...]} every 2 seconds
//
// PRIVACY, by design (this is other people's live position):
//   * Nothing is written to disk, ever: the positions live only in this program's memory and are forgotten 15 seconds after the last message or at once
//     when the phone disconnects. There is no history, no log of positions, no account, no name. The only thing kept for a moment is how many shares
//     one address has open (a counter), to stop one person from filling the map.
//   * The id shown to viewers is random for each connection; it is not the address and cannot be linked to a person.
//   * A phone that is standing or walking is never shown (speed under 4 m/s = 14 km/h), and a car is only shown after it has been moving for 30 seconds in a row,
//     so the start of a trip (where somebody lives or works) and the places where they stop stay private.
//   * Positions are rounded to 5 decimals (about 1 metre) and only cars inside the viewer's rectangle are sent.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	carMinSpeed  = 4.0              // m/s: slower than this is never shown
	carShowAfter = 30 * time.Second // moving this long in a row before the car appears
	carForget    = 15 * time.Second
	carsMaxShare = 3000
	carsMaxWatch = 300
	carsPerAddr  = 3
	carsMaxSent  = 600
)

type liveCar struct {
	lat, lon, hdg float64
	seen, since   time.Time // since: when the current stretch of driving began (zero = not driving)
}

var (
	carsMu    sync.Mutex
	carsAll   = map[string]*liveCar{}
	carsAddr  = map[string]int{}
	carWatch  atomic.Int32
	carsOrigs = map[string]bool{"https://earth.flowsearch.org": true, "https://flowsearch.org": true, "https://www.flowsearch.org": true}
)

// readSmall reads the next text message of a WebSocket client; messages over 2 KB end the connection (a position is about 80 bytes).
func readSmall(c net.Conn, br *bufio.Reader, wait time.Duration) ([]byte, error) {
	for {
		c.SetReadDeadline(time.Now().Add(wait))
		var h [2]byte
		if _, err := io.ReadFull(br, h[:]); err != nil {
			return nil, err
		}
		op, masked, n := h[0]&0xf, h[1]&0x80 != 0, uint64(h[1]&0x7f)
		if n == 126 {
			var b [2]byte
			if _, err := io.ReadFull(br, b[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		} else if n == 127 || !masked {
			return nil, errors.New("not allowed")
		}
		if n > 2048 {
			return nil, errors.New("message too big")
		}
		var mk [4]byte
		if _, err := io.ReadFull(br, mk[:]); err != nil {
			return nil, err
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(br, p); err != nil {
			return nil, err
		}
		for i := range p {
			p[i] ^= mk[i%4]
		}
		switch op {
		case 8:
			return nil, io.EOF
		case 1:
			return p, nil
		}
		// pings, pongs and everything else are ignored
	}
}

func wsCars(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || key == "" {
		http.Error(w, "WebSocket only", 400)
		return
	}
	if o := r.Header.Get("Origin"); o != "" && !carsOrigs[o] {
		http.Error(w, "forbidden", 403)
		return
	}
	mode := r.URL.Query().Get("mode")
	if mode != "share" && mode != "watch" {
		http.Error(w, "mode=share or mode=watch", 400)
		return
	}
	addr := acctAddrHash(clientIP(r))
	if mode == "share" {
		carsMu.Lock()
		if len(carsAll) >= carsMaxShare || carsAddr[addr] >= carsPerAddr {
			carsMu.Unlock()
			http.Error(w, "too many", 429)
			return
		}
		carsAddr[addr]++
		carsMu.Unlock()
	} else if carWatch.Load() >= carsMaxWatch {
		http.Error(w, "too many viewers", 503)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		if mode == "share" {
			carsRelease(addr, "")
		}
		http.Error(w, "no hijack", 500)
		return
	}
	conn, brw, err := hj.Hijack()
	if err != nil {
		if mode == "share" {
			carsRelease(addr, "")
		}
		return
	}
	defer conn.Close()
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n")
	if brw.Flush() != nil {
		if mode == "share" {
			carsRelease(addr, "")
		}
		return
	}
	if mode == "share" {
		carsShare(conn, brw.Reader, addr)
	} else {
		carsWatch(conn, brw.Reader)
	}
}

func carsRelease(addr, id string) {
	carsMu.Lock()
	if id != "" {
		delete(carsAll, id)
	}
	if carsAddr[addr] <= 1 {
		delete(carsAddr, addr)
	} else {
		carsAddr[addr]--
	}
	carsMu.Unlock()
}

func carsShare(conn net.Conn, br *bufio.Reader, addr string) {
	var rb [6]byte
	rand.Read(rb[:])
	id := hex.EncodeToString(rb[:])
	defer carsRelease(addr, id)
	conn.Write(wsFrame([]byte(`{"ok":true}`)))
	var last time.Time
	for {
		msg, err := readSmall(conn, br, 30*time.Second)
		if err != nil {
			return
		}
		now := time.Now()
		if now.Sub(last) < 900*time.Millisecond { // at most about one message a second
			continue
		}
		last = now
		var in struct {
			Lat     float64  `json:"lat"`
			Lon     float64  `json:"lon"`
			Speed   *float64 `json:"speed"`
			Heading *float64 `json:"heading"`
		}
		if json.Unmarshal(msg, &in) != nil || math.IsNaN(in.Lat+in.Lon) || in.Lat < -85 || in.Lat > 85 || in.Lon < -180 || in.Lon > 180 {
			continue
		}
		lat, lon := math.Round(in.Lat*1e5)/1e5, math.Round(in.Lon*1e5)/1e5
		carsMu.Lock()
		c := carsAll[id]
		if c == nil {
			c = &liveCar{}
			carsAll[id] = c
		}
		speed := -1.0
		if in.Speed != nil && !math.IsNaN(*in.Speed) {
			speed = *in.Speed
		} else if !c.seen.IsZero() { // the phone gave no speed: work it out from the last position
			dt := now.Sub(c.seen).Seconds()
			if dt > 0 {
				dy := (lat - c.lat) * 111320
				dx := (lon - c.lon) * 111320 * math.Cos(lat*math.Pi/180)
				speed = math.Hypot(dx, dy) / dt
			}
		}
		hdg := c.hdg
		if in.Heading != nil && !math.IsNaN(*in.Heading) {
			hdg = math.Mod(math.Mod(*in.Heading, 360)+360, 360)
		}
		c.lat, c.lon, c.hdg, c.seen = lat, lon, hdg, now
		if speed >= carMinSpeed && speed < 100 { // 360 km/h is the most a car can do; anything faster is not a car
			if c.since.IsZero() {
				c.since = now
			}
		} else {
			c.since = time.Time{} // stopped or walking: hidden at once, and the 30 seconds start again
		}
		carsMu.Unlock()
	}
}

func carsWatch(conn net.Conn, br *bufio.Reader) {
	carWatch.Add(1)
	defer carWatch.Add(-1)
	var rb [6]byte
	rand.Read(rb[:])
	var bmu sync.Mutex
	box := [4]float64{-180, -85, 180, 85}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			msg, err := readSmall(conn, br, 90*time.Second)
			if err != nil {
				return
			}
			var in struct {
				B []float64 `json:"b"`
			}
			if json.Unmarshal(msg, &in) == nil && len(in.B) == 4 {
				bmu.Lock()
				copy(box[:], in.B)
				bmu.Unlock()
			}
		}
	}()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		bmu.Lock()
		b := box
		bmu.Unlock()
		cars := [][]any{}
		total := 0
		now := time.Now()
		carsMu.Lock()
		for id, c := range carsAll {
			if c.since.IsZero() || now.Sub(c.since) < carShowAfter || now.Sub(c.seen) > carForget {
				continue
			}
			total++
			if c.lon < b[0] || c.lat < b[1] || c.lon > b[2] || c.lat > b[3] || len(cars) >= carsMaxSent {
				continue
			}
			cars = append(cars, []any{id[:6], c.lat, c.lon, math.Round(c.hdg)})
		}
		carsMu.Unlock()
		out, _ := json.Marshal(map[string]any{"n": total, "cars": cars})
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err := conn.Write(wsFrame(out)); err != nil {
			return
		}
		select {
		case <-done:
			return
		case <-tick.C:
		}
	}
}

func init() {
	http.HandleFunc("/ws/cars", wsCars)
	go func() { // forget cars whose phone went quiet
		for range time.Tick(5 * time.Second) {
			cut := time.Now().Add(-carForget)
			carsMu.Lock()
			for id, c := range carsAll {
				if c.seen.Before(cut) {
					delete(carsAll, id)
				}
			}
			carsMu.Unlock()
		}
	}()
}
