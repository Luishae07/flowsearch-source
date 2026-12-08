package main

// Screenshots and the rights of the sites they show.
//   * shotOptedOut: before a page is photographed, its site is asked: robots.txt must not forbid the page (for MySearchBot or for everybody), and the
//     page must not say noimageindex, noarchive, nosnippet or none (X-Robots-Tag header, or a robots / googlebot meta tag). If it does, nothing is taken.
//   * shotDeleteHost: every screenshot held of a site goes away (used when the owner removes the site in the webmaster tools).
//   * shotSweep: goes through the screenshots already held, deletes those of sites that opt out or were removed by their owner.
//   * shotEncode: screenshots are kept small (at most 720 pixels wide), like a preview, not a copy of the page; shotShrinkAll makes the old ones small.
//   * /internal/shot-sweep and /internal/shot-shrink start the two jobs; only a request made on this machine itself is accepted.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var errShotOptOut = errors.New("the site asks not to be photographed")

var shotOptTokens = []string{"noimageindex", "noarchive", "nosnippet", "none"}

type robotRule struct {
	allow bool
	path  string
}

type robotsEntry struct {
	at    time.Time
	rules []robotRule
}

var (
	robotsMu    sync.Mutex
	robotsCache = map[string]robotsEntry{}
)

// robotsRulesFor: the Allow / Disallow lines that apply to MySearchBot (or, if no group names it, to everybody) in the site's robots.txt; cached a day.
func robotsRulesFor(scheme, host string) []robotRule {
	robotsMu.Lock()
	if e, ok := robotsCache[host]; ok && time.Since(e.at) < 24*time.Hour {
		robotsMu.Unlock()
		return e.rules
	}
	robotsMu.Unlock()
	var rules []robotRule
	if resp, err := safeClient.Get(scheme + "://" + host + "/robots.txt"); err == nil {
		if resp.StatusCode == 200 {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
			rules = parseRobotsRules(string(body))
		}
		resp.Body.Close()
	}
	robotsMu.Lock()
	if len(robotsCache) > 20000 {
		robotsCache = map[string]robotsEntry{}
	}
	robotsCache[host] = robotsEntry{time.Now(), rules}
	robotsMu.Unlock()
	return rules
}

func parseRobotsRules(body string) []robotRule {
	type group struct {
		agents []string
		rules  []robotRule
	}
	var groups []*group
	var cur *group
	lastWasAgent := false
	for _, line := range strings.Split(body, "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if !lastWasAgent || cur == nil {
				cur = &group{}
				groups = append(groups, cur)
			}
			cur.agents = append(cur.agents, strings.ToLower(v))
			lastWasAgent = true
		case "allow", "disallow":
			lastWasAgent = false
			if cur != nil && v != "" {
				cur.rules = append(cur.rules, robotRule{k == "allow", v})
			}
		default:
			lastWasAgent = false
		}
	}
	var star []robotRule
	for _, g := range groups {
		for _, a := range g.agents {
			if strings.Contains(a, "mysearchbot") {
				return g.rules
			}
			if a == "*" {
				star = append(star, g.rules...)
			}
		}
	}
	return star
}

// robotsMatch: does the robots.txt pattern (with * and a closing $) match the path?
func robotsMatch(pattern, path string) bool {
	exact := strings.HasSuffix(pattern, "$")
	pattern = strings.TrimSuffix(pattern, "$")
	parts := strings.Split(pattern, "*")
	pos := 0
	for i, p := range parts {
		if i == 0 {
			if !strings.HasPrefix(path, p) {
				return false
			}
			pos = len(p)
			continue
		}
		j := strings.Index(path[pos:], p)
		if j < 0 {
			return false
		}
		pos += j + len(p)
	}
	if exact {
		return pos == len(path) || (len(parts) > 1 && parts[len(parts)-1] == "")
	}
	return true
}

func robotsAllows(rules []robotRule, path string) bool {
	best, allowed := -1, true
	for _, r := range rules {
		if robotsMatch(r.path, path) {
			if n := len(r.path); n > best || (n == best && r.allow) {
				best, allowed = n, r.allow
			}
		}
	}
	return allowed
}

var (
	metaRobotsA = regexp.MustCompile(`(?is)<meta[^>]+name\s*=\s*["']?(?:robots|googlebot|googlebot-image|bingbot|mysearchbot)["']?[^>]*content\s*=\s*["']([^"']*)["']`)
	metaRobotsB = regexp.MustCompile(`(?is)<meta[^>]+content\s*=\s*["']([^"']*)["'][^>]*name\s*=\s*["']?(?:robots|googlebot|googlebot-image|bingbot|mysearchbot)["']?`)
)

func hasOptTokens(s string) string {
	toks := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == ':' })
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t == "max-image-preview" {
			// "max-image-preview:none" is the site's "no image preview of my page". Its value is not a robots word of its own: the "none"
			// after it is not the "none" that means noindex and nofollow (which would opt out the whole site), and "standard" or "large"
			// after it say nothing against a screenshot.
			if i+1 < len(toks) {
				if toks[i+1] == "none" {
					return "max-image-preview:none"
				}
				i++
			}
			continue
		}
		for _, o := range shotOptTokens {
			if t == o {
				return o
			}
		}
	}
	return ""
}

// A site that says noimageindex or none on any page is treated as opted out as a whole: all its screenshots are deleted and none is taken again.
// The sites are kept in shot-optout-hosts.txt (one host a line; a host can also be added there by hand).
var (
	optHostsMu sync.Mutex
	optHosts   = map[string]bool{}
)

func optHostsFile() string { return fsData + "/shot-optout-hosts.txt" }

func optHostsLoad() {
	f, err := os.Open(optHostsFile())
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if h := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(sc.Text())), "www."); h != "" {
			optHostsMu.Lock()
			optHosts[h] = true
			optHostsMu.Unlock()
			go shotDeleteHost(h)
		}
	}
}

func optHostIs(host string) bool {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	optHostsMu.Lock()
	defer optHostsMu.Unlock()
	for h := host; h != ""; {
		if optHosts[h] {
			return true
		}
		i := strings.IndexByte(h, '.')
		if i < 0 {
			break
		}
		h = h[i+1:]
	}
	return false
}

func optHostAdd(host string) {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	optHostsMu.Lock()
	if optHosts[host] {
		optHostsMu.Unlock()
		return
	}
	optHosts[host] = true
	optHostsMu.Unlock()
	if f, err := os.OpenFile(optHostsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		f.WriteString(host + "\n")
		f.Close()
	}
	go shotDeleteHost(host)
	log.Printf("screenshots: %s opts out (noimageindex or none): all its screenshots are deleted", host)
}

// shotOptedOut says whether the page must not be photographed, and why.
func shotOptedOut(raw string) (bool, string) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false, ""
	}
	if optHostIs(u.Hostname()) {
		return true, "the site opts out"
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	if !robotsAllows(robotsRulesFor(u.Scheme, u.Host), path) {
		return true, "robots.txt forbids it"
	}
	resp, err := safeClient.Get(raw)
	if err != nil {
		return false, "" // an unreachable page fails by itself when it is photographed
	}
	defer resp.Body.Close()
	found := func(t, how string) (bool, string) {
		if t == "noimageindex" || t == "none" { // a clear "no" to images: the whole site
			optHostAdd(u.Hostname())
		}
		return true, how + " " + t
	}
	for _, h := range resp.Header.Values("X-Robots-Tag") {
		if t := hasOptTokens(h); t != "" {
			return found(t, "X-Robots-Tag")
		}
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	for _, re := range []*regexp.Regexp{metaRobotsA, metaRobotsB} {
		for _, m := range re.FindAllSubmatch(body, -1) {
			if t := hasOptTokens(string(m[1])); t != "" {
				return found(t, "meta robots")
			}
		}
	}
	return false, ""
}

func shotHostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func hostIs(h, site string) bool { return h == site || strings.HasSuffix(h, "."+site) }

// shotDeleteKey removes the screenshot of one page.
func shotDeleteKey(key string) {
	for _, ext := range []string{".jxl", ".wb"} {
		os.Remove(pageShotDir + "/" + key + ext)
	}
}

// shotDeleteHost removes every screenshot held of a site: its front page and every page of it.
func shotDeleteHost(site string) int {
	n := 0
	for _, h := range []string{site, "www." + site} { // the German copies and their WebP versions
		os.Remove(deShotFile(h))
		os.Remove(fsShots + "/webp/de_" + h + ".webp")
	}
	for _, d := range []string{fsShots, shotsDir} {
		for _, h := range []string{site, "www." + site} {
			for _, ext := range []string{".jxl", ".wb"} {
				if os.Remove(d+"/"+h+ext) == nil && ext == ".jxl" {
					n++
				}
			}
		}
	}
	for _, e := range shotPageIndex() {
		if hostIs(shotHostOf(e.U), site) {
			if _, err := os.Stat(pageShotDir + "/" + e.K + ".jxl"); err == nil {
				n++
			}
			shotDeleteKey(e.K)
		}
	}
	return n
}

type pageIdxEntry struct{ K, U string }

// shotPageIndex: the pages that have a screenshot (from index.jsonl, each key once).
func shotPageIndex() []pageIdxEntry {
	var out []pageIdxEntry
	seen := map[string]bool{}
	f, err := os.Open(pageShotDir + "/index.jsonl")
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var v struct {
			K string `json:"k"`
			U string `json:"u"`
		}
		if json.Unmarshal(sc.Bytes(), &v) == nil && v.K != "" && !seen[v.K] {
			seen[v.K] = true
			out = append(out, pageIdxEntry{v.K, v.U})
		}
	}
	return out
}

var sweepRunning atomic.Bool

// shotSweep goes through the screenshots already held and deletes those whose site opts out or was removed by its owner.
func shotSweep() {
	if !sweepRunning.CompareAndSwap(false, true) {
		return
	}
	defer sweepRunning.Store(false)
	type job struct {
		url, host, key string // key is set for a page screenshot, host for a front page
	}
	var jobs []job
	seenHost := map[string]bool{}
	for _, d := range []string{fsShots, shotsDir} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			if h, ok := strings.CutSuffix(e.Name(), ".jxl"); ok && !e.IsDir() && !seenHost[h] {
				seenHost[h] = true
				jobs = append(jobs, job{url: "https://" + h + "/", host: h})
			}
		}
	}
	for _, e := range shotPageIndex() {
		if _, err := os.Stat(pageShotDir + "/" + e.K + ".jxl"); err == nil {
			jobs = append(jobs, job{url: e.U, host: shotHostOf(e.U), key: e.K})
		}
	}
	var wg sync.WaitGroup
	ch := make(chan job)
	var removed, checked atomic.Int32
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				checked.Add(1)
				why := ""
				if isBlocked(j.host) {
					why = "removed by its owner"
				} else if out, w := shotOptedOut(j.url); out {
					why = w
				}
				if why != "" {
					if j.key != "" {
						shotDeleteKey(j.key)
					} else {
						shotDeleteHost(strings.TrimPrefix(j.host, "www."))
					}
					removed.Add(1)
					log.Printf("screenshot sweep: %s deleted (%s)", j.url, why)
				}
				time.Sleep(150 * time.Millisecond)
			}
		}()
	}
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	wg.Wait()
	log.Printf("screenshot sweep: %d screenshots checked, %d deleted", checked.Load(), removed.Load())
}

// shotEncode makes a JPEG XL preview of a screenshot: at most 720 pixels wide, without metadata.
func shotEncode(img []byte) ([]byte, error) {
	var small, errb bytes.Buffer
	rs := exec.Command("convert", "-", "-resize", "720x>", "-strip", "png:-")
	rs.Stdin, rs.Stdout, rs.Stderr = bytes.NewReader(img), &small, &errb
	if err := rs.Run(); err != nil || small.Len() == 0 {
		return nil, fmt.Errorf("resizing failed: %v %s", err, strings.TrimSpace(errb.String()))
	}
	var out bytes.Buffer
	errb.Reset()
	enc := exec.Command("cjxl", "-", "-", "-q", "75", "-e", "7")
	enc.Stdin, enc.Stdout, enc.Stderr = bytes.NewReader(small.Bytes()), &out, &errb
	if err := enc.Run(); err != nil || out.Len() == 0 {
		return nil, fmt.Errorf("JPEG XL encoding failed: %v %s", err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}

var shrinkRunning atomic.Bool

// shotShrinkAll makes the screenshots already held small (files over 60 KB are decoded, resized to at most 720 pixels wide and encoded again).
func shotShrinkAll() {
	if !shrinkRunning.CompareAndSwap(false, true) {
		return
	}
	defer shrinkRunning.Store(false)
	var files []string
	for _, d := range []string{fsShots, pageShotDir, shotsDir} {
		m, _ := filepath.Glob(d + "/*.jxl")
		files = append(files, m...)
	}
	var wg sync.WaitGroup
	ch := make(chan string)
	var done, saved atomic.Int64
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range ch {
				st, err := os.Stat(f)
				if err != nil || st.Size() < 60<<10 {
					continue
				}
				var png, errb bytes.Buffer
				dec := exec.Command("djxl", f, "-", "--output_format", "png")
				dec.Stdout, dec.Stderr = &png, &errb
				if dec.Run() != nil || png.Len() == 0 {
					continue
				}
				out, err := shotEncode(png.Bytes())
				if err != nil || len(out) >= int(st.Size()) {
					continue
				}
				tmp := f + ".tmp"
				if os.WriteFile(tmp, out, 0o644) == nil && os.Rename(tmp, f) == nil {
					done.Add(1)
					saved.Add(st.Size() - int64(len(out)))
				}
			}
		}()
	}
	for _, f := range files {
		ch <- f
	}
	close(ch)
	wg.Wait()
	log.Printf("screenshot shrink: %d of %d files made small, %d MB saved", done.Load(), len(files), saved.Load()>>20)
}

func internalLocal(w http.ResponseWriter, r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if (host != "127.0.0.1" && host != "::1") || r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Real-Ip") != "" {
		http.NotFound(w, r)
		return false
	}
	return true
}

func init() {
	go optHostsLoad()
	http.HandleFunc("/internal/shot-sweep", func(w http.ResponseWriter, r *http.Request) {
		if internalLocal(w, r) {
			if sweepRunning.Load() {
				fmt.Fprintln(w, "a sweep is already running")
				return
			}
			go shotSweep()
			fmt.Fprintln(w, "sweep started")
		}
	})
	http.HandleFunc("/internal/shot-shrink", func(w http.ResponseWriter, r *http.Request) {
		if internalLocal(w, r) {
			if shrinkRunning.Load() {
				fmt.Fprintln(w, "shrinking is already running")
				return
			}
			go shotShrinkAll()
			fmt.Fprintln(w, "shrinking started")
		}
	})
}
