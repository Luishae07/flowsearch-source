package main

// Our own check for the website's search, instead of a captcha service.
//   * An address gets a few searches free. Then it gets a full-screen "captcha" (a joke); behind it the browser solves a
//     real puzzle (proof of work: find a number whose SHA-256 begins with enough zero bits). Each solved puzzle gives a few
//     more searches, and the next puzzle is harder, so people hardly notice and mass searching gets expensive. No cookie.
//   * A link that no person can see leads to /search-trap. Whoever follows it gets no search for a day.
//   * Caught clients (the trap, wrong solutions, or many puzzles asked for and never solved) are written down with
//     everything their requests carry (cookies and passwords left out) in <data>/abuse/bots-<day>.jsonl: at most 500 MB a
//     day, deleted after 14 days.

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	powFree     = 3  // searches after every solved puzzle; the first search already needs one
	powBaseBits = 17 // a few seconds in a browser, four times the work of 15
	powMaxBits  = 21
	powIgnored  = 5  // so many puzzles without a single solution: not a person with a browser
	powMostDay  = 30 // solved puzzles in one unbroken visit; beyond that a program is at work
	powBusyNet  = 20 // puzzles asked by one network in an hour before its puzzles get harder
	powWar      = 60 // puzzles asked by everybody in a minute before all puzzles get harder
	powTrapped  = 24 * time.Hour
	powForget   = time.Hour
	botsKeep    = 14 * 24 * time.Hour
	botsDayMax  = 500 << 20
)

var ( // all under powMu
	powNets      = map[string]int{} // puzzles asked per network (IPv4 /24, IPv6 /48) in this hour
	powNetsSince time.Time
	powMinute    int // puzzles asked in this minute
	powMinuteAt  time.Time
)

// powTrusted: addresses that never get a puzzle, one per line in <data>/abuse/trusted.txt (kept out of the source code).
func powTrusted(key string) bool {
	b, err := os.ReadFile(botsDir + "/trusted.txt")
	if err != nil {
		return false
	}
	for _, a := range strings.Fields(string(b)) {
		if a == key {
			return true
		}
	}
	return false
}

// powHardness: how many zero bits the next puzzle asks for; powMu must be held.
func powHardness(key string, solved int, r *http.Request) int {
	need := powBaseBits + solved
	if time.Since(powNetsSince) > time.Hour {
		powNets, powNetsSince = map[string]int{}, time.Now()
	}
	if time.Since(powMinuteAt) > time.Minute {
		powMinute, powMinuteAt = 0, time.Now()
	}
	powMinute++
	if a, err := netip.ParseAddr(key); err == nil {
		size := 24
		if a.Is6() {
			size = 48
		}
		p, _ := a.Prefix(size)
		powNets[p.String()]++
		if powNets[p.String()] > powBusyNet {
			need += 2 // many addresses from one network
		}
	}
	if powMinute > powWar {
		need++ // a wave is running
	}
	// every current browser sends these; a script that only claims to be one often forgets them
	if r.Header.Get("Accept-Language") == "" || r.Header.Get("Sec-Fetch-Mode") == "" {
		need += 2
	}
	return min(need, powMaxBits)
}

type powVisitor struct {
	used, solved, asked int
	seen, trapped       time.Time
}

var (
	powMu       sync.Mutex
	powVisitors = map[string]*powVisitor{}
	powSpent    = map[string]time.Time{} // solutions already used
	powSecret   = func() []byte { b := make([]byte, 32); rand.Read(b); return b }()
	botLines    = make(chan []byte, 2048)
	botsDir     = fsData + "/abuse"
)

// powKey: the address of a visitor from outside (an IPv6 household as one), "" for this machine and the home network.
func powKey(r *http.Request) string {
	a, err := netip.ParseAddr(r.Header.Get("Cf-Connecting-Ip"))
	if err != nil || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() {
		return ""
	}
	if a.Is6() && !a.Is4In6() {
		p, _ := a.Prefix(64)
		return p.Addr().String()
	}
	return a.String()
}

// visitor returns the state of an address; powMu must be held.
func visitor(key string) *powVisitor {
	v := powVisitors[key]
	if v == nil {
		if len(powVisitors) > 300_000 {
			powVisitors = map[string]*powVisitor{}
		}
		v = &powVisitor{used: powFree} // a new address solves a puzzle before its first search
		powVisitors[key] = v
	}
	v.seen = time.Now()
	return v
}

func botNote(why string, r *http.Request) {
	headers := r.Header.Clone()
	for _, secret := range []string{"Cookie", "Authorization", "Proxy-Authorization", "X-Api-Key"} {
		if headers.Get(secret) != "" {
			headers.Set(secret, "(left out)")
		}
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
	if bytes.Contains(bytes.ToLower(body), []byte("password")) { // a login or sign-up: a password never goes into a log
		body = []byte("(left out)")
	}
	line, err := json.Marshal(map[string]any{"time": time.Now().UTC().Format(time.RFC3339Nano), "why": why, "ip": r.Header.Get("Cf-Connecting-Ip"),
		"method": r.Method, "host": r.Host, "address": r.URL.RequestURI(), "protocol": r.Proto, "headers": headers, "body": string(body)})
	if err == nil {
		select {
		case botLines <- append(line, '\n'):
		default:
		}
	}
}

func botWriter() {
	tick := time.NewTicker(time.Minute)
	for {
		select {
		case line := <-botLines:
			name := botsDir + "/bots-" + time.Now().UTC().Format("2006-01-02") + ".jsonl"
			if st, err := os.Stat(name); err == nil && st.Size() > botsDayMax {
				continue
			}
			if f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
				f.Write(line)
				f.Close()
			}
		case <-tick.C:
			old, _ := filepath.Glob(botsDir + "/bots-*.jsonl")
			for _, name := range old {
				if st, err := os.Stat(name); err == nil && time.Since(st.ModTime()) > botsKeep {
					os.Remove(name)
				}
			}
			powMu.Lock()
			for k, v := range powVisitors {
				if time.Since(v.seen) > powForget && time.Since(v.trapped) > powTrapped {
					delete(powVisitors, k)
				}
			}
			for k, t := range powSpent {
				if time.Since(t) > 10*time.Minute {
					delete(powSpent, k)
				}
			}
			powMu.Unlock()
		}
	}
}

func powSign(puzzle, key string) string {
	m := hmac.New(sha256.New, powSecret)
	m.Write([]byte(puzzle + "|" + key))
	return hex.EncodeToString(m.Sum(nil))[:32]
}

// powSolved checks a solution: our puzzle, for this address, not older than 5 minutes, enough zero bits.
func powSolved(key, puzzle, sign, number string) bool {
	parts := strings.Split(puzzle, ".") // time.bits.random
	if len(parts) != 3 || len(number) > 20 || !hmac.Equal([]byte(sign), []byte(powSign(puzzle, key))) {
		return false
	}
	at, _ := strconv.ParseInt(parts[0], 10, 64)
	need, _ := strconv.Atoi(parts[1])
	if need < powBaseBits || time.Since(time.Unix(at, 0)) > 5*time.Minute {
		return false
	}
	h := sha256.Sum256([]byte(puzzle + ":" + number))
	zeros := bits.LeadingZeros32(uint32(h[0])<<24 | uint32(h[1])<<16 | uint32(h[2])<<8 | uint32(h[3]))
	return zeros >= need
}

const powPage = `<!doctype html><html lang=en><head><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><meta name=robots content=noindex><title>Quick check - Flowsearch</title>
<style>html,body{margin:0;height:100%%;background:#0b0d12;color:#eee;font:17px/1.5 system-ui,sans-serif}main{min-height:100%%;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:20px;box-sizing:border-box}h1{font-size:clamp(30px,8vw,64px);margin:0 0 18px;color:#ff5d5d}.q{font-size:22px;border:2px dashed #888;border-radius:14px;padding:18px 22px;max-width:560px}p{color:#aab}a.t{display:none}</style></head><body><main>
<h1 id=h>SOLVE THIS CAPTCHA</h1><div class=q>Calculate the integral of a banana over all Tuesdays.<br>Show your work.</div><p id=s>(Please wait. Your browser is doing something much more sensible.)</p>%s
<noscript><p>This check needs JavaScript. Programs: use the <a href=/data>daily data dump</a> or a <a href="/developers#keys">free API key</a>.</p></noscript>
<a class=t href=/search-trap rel=nofollow aria-hidden=true tabindex=-1>more results</a></main>
<script>
const puzzle = "%s", sign = "%s", need = %d;
const zeros = (b) => Math.clz32(new DataView(b).getUint32(0));
(async () => {
  const say = (t) => document.getElementById("s").textContent = t;
  if (navigator.webdriver) return say("This browser is steered by a program. Programs: use the daily data dump or a free API key.");
  try {
    const text = new TextEncoder();
    for (let n = 0; ; n += 256) {
      const all = await Promise.all(Array.from({length: 256}, (_, i) => crypto.subtle.digest("SHA-256", text.encode(puzzle + ":" + (n + i)))));
      const i = all.findIndex((h) => zeros(h) >= need);
      if (i < 0) continue;
      const r = await fetch("/search-check", {method: "POST", body: new URLSearchParams({c: puzzle, m: sign, n: String(n + i)})});
      if (!r.ok) return say("The check did not work. Reload the page.");
      document.getElementById("h").textContent = "JUST KIDDING. YOU PASSED.";
      return setTimeout(() => location.reload(), 600);
    }
  } catch (e) { say("The check could not run in this browser."); }
})();
</script></body></html>`

const powTrapLink = `<a href="/search-trap" rel="nofollow" style="display:none" aria-hidden="true" tabindex="-1">more results</a>`

func powGate(next http.Handler) http.Handler {
	os.MkdirAll(botsDir, 0o700)
	go botWriter()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/de/search" { // the German search is the same search: the same protection
			path = "/search"
		}
		if path == "/grass" { // Cloudflare sends the searches of the worst bot networks here
			w.Header().Set("Cache-Control", "public, max-age=3600, s-maxage=2592000") // Cloudflare keeps it for a month
			grassBlock(w, http.StatusForbidden, "Blocked: automated traffic.")
			return
		}
		if path == "/touch-grass" {
			grassAdd(0, 1)
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, grassVideo, http.StatusFound)
			return
		}
		if path != "/search" && path != "/search-check" && path != "/search-trap" {
			next.ServeHTTP(w, r)
			return
		}
		key := powKey(r)
		w.Header().Set("Cache-Control", "no-store")
		switch path {
		case "/search-trap":
			if key != "" {
				powMu.Lock()
				visitor(key).trapped = time.Now()
				powMu.Unlock()
				botNote("followed the hidden link", r)
			}
			http.NotFound(w, r)
		case "/search-check":
			r.Body = http.MaxBytesReader(w, r.Body, 2048)
			puzzle, sign, number := r.PostFormValue("c"), r.PostFormValue("m"), r.PostFormValue("n")
			if r.Method != http.MethodPost || key == "" || !powSolved(key, puzzle, sign, number) {
				botNote("wrong solution", r)
				http.Error(w, "no", http.StatusForbidden)
				return
			}
			powMu.Lock()
			defer powMu.Unlock()
			if _, used := powSpent[puzzle]; used {
				http.Error(w, "used", http.StatusForbidden)
				return
			}
			powSpent[puzzle] = time.Now()
			v := visitor(key)
			v.used, v.asked = 0, 0
			v.solved++
			w.WriteHeader(http.StatusNoContent)
		default:
			if key == "" || r.URL.Query().Get("q") == "" || powTrusted(key) || warming(r) {
				next.ServeHTTP(w, r)
				return
			}
			powMu.Lock()
			v := visitor(key)
			trapped := time.Since(v.trapped) < powTrapped
			pass := !trapped && v.used < powFree
			tooMany := !trapped && !pass && v.solved >= powMostDay
			var need, asked, solved int
			if pass {
				v.used++
			} else if !trapped && !tooMany {
				v.asked++
				asked, solved = v.asked, v.solved
				need = powHardness(key, v.solved, r)
			}
			powMu.Unlock()
			switch {
			case tooMany:
				botNote("too many solved puzzles", r)
				grassBlock(w, http.StatusTooManyRequests, "Too many searches in one visit.")
			case trapped:
				botNote("searched after the hidden link", r)
				grassBlock(w, http.StatusForbidden, "Blocked: automated traffic.")
			case pass:
				next.ServeHTTP(w, r)
				if r.Method == http.MethodGet && r.URL.Query().Get("json") == "" && strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
					io.WriteString(w, powTrapLink)
				}
			default:
				grass := ""
				if solved == 0 && asked >= powIgnored {
					botNote("never solves the puzzle", r)
					grass = grassLink
					grassAdd(1, 0)
				}
				rnd := make([]byte, 9)
				rand.Read(rnd)
				puzzle := fmt.Sprintf("%d.%d.%s", time.Now().Unix(), need, hex.EncodeToString(rnd))
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintf(w, powPage, grass, puzzle, powSign(puzzle, key), need)
			}
		}
	})
}
