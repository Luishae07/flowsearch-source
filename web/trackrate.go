package main

// The privacy grade of a website, A (no trackers seen) to G (a lot), shown as a small letter at the end of the line of a search result.
//
// Nothing is asked of the visitor and nothing is shown while a site is unrated. When a search shows a site that has no grade yet, the site is put
// in a line (queueTrackRating); the waiting sites go together to Scrapy Cloud (scrapytrack.go), which reads each front page's code, and the hosts it
// names are matched against EasyList (advertising) and EasyPrivacy (tracking), see cmd/trackerlist. The grade is saved in tracker-ratings.jsonl
// (one line each, only ever appended) and shown on the next search that has the site.
//
// Only what the page's code names is seen, so the grade says "at least": a tracker added later by a script is missed. A site that does not load is
// not graded. Grades without a method in the file were measured earlier in a real browser, which saw more.
//
//	GET /api/v1/trackers?site=example.com   ->   {"ok":true,"rated":true,"grade":"C","score":7,"ad_companies":1,"tracking_companies":3,...}

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	trackRatingsFile = fsData + "/tracker-ratings.jsonl"
	trackDomainsFile = fsData + "/tracker-domains.json"
)

type trackRating struct {
	Site    string   `json:"site"`
	Grade   string   `json:"grade"`
	Score   int      `json:"score"`
	Ads     int      `json:"ads"`   // advertising companies the page talked to
	Track   int      `json:"track"` // tracking companies
	Print   bool     `json:"fingerprint"`
	Cookies int      `json:"cookies"` // cookies set by other companies
	Names   []string `json:"names"`
	Reqs    int      `json:"requests"`
	At      int64    `json:"at"`
	Method  string   `json:"method,omitempty"` // "code": from the page's code; "browser": the own browser, from the US; "": in a real browser
	Accepted bool `json:"accepted,omitempty"` // measured after pressing "accept" on a cookie banner
	Coded []string `json:"coded,omitempty"` // ad and tracking companies named in the page's code but not seen loading
	BlockedURLs []string `json:"blocked_urls,omitempty"` // full addresses uBlock Origin stopped
	CodeURLs    []string `json:"code_urls,omitempty"`    // full addresses in the code, of the companies above
	// EU: the same page as a visitor from the EU got it (nil: not measured from there)
	EU *trackRating `json:"eu,omitempty"`
	JP *trackRating `json:"jp,omitempty"` // and as a visitor from Japan
}

var (
	grdMu     sync.RWMutex
	trRatings = map[string]*trackRating{}
	trAd      = map[string]bool{}
	trTr      = map[string]bool{}
	trTried   = map[string]time.Time{}
	trLine    = make(chan string, 3000)
	trOnce    sync.Once
	trReady   bool
)

const trRefresh = 30 * 24 * time.Hour // a grade is measured again after this
const trCounted = 1796722711          // since then only what uBlock itself stopped is counted
const trRetry = 7 * 24 * time.Hour    // a site that did not load is tried again after this

func trLoad() {
	trOnce.Do(func() {
		var lists map[string][]string
		if b, err := os.ReadFile(trackDomainsFile); err == nil && json.Unmarshal(b, &lists) == nil {
			for _, d := range lists["ad"] {
				trAd[d] = true
			}
			for _, d := range lists["track"] {
				trTr[d] = true
			}
		}
		if len(trAd) == 0 && len(trTr) == 0 {
			return // no tracker list yet (go run ./cmd/trackerlist): no grades, no queue
		}
		if f, err := os.Open(trackRatingsFile); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 4<<20)
			for sc.Scan() {
				var r trackRating
				// Only grades a real browser measured are shown: reading the code alone misses most trackers and made sites look clean.
				// Browser scores from before trCounted also counted requests cancelled by a reload as blocked: not believed either.
				if json.Unmarshal(sc.Bytes(), &r) == nil && r.Site != "" && r.Grade != "" && r.Method == "ublock" && r.At >= trCounted {
					rr := r
					trRatings[r.Site] = &rr // the last line of a site wins
				}
			}
			f.Close()
		}
		trReady = browseToken() != ""
		if trReady {
			go trSubmitter()
		}
	})
}

var twoPartSuffix = map[string]bool{"co.uk": true, "org.uk": true, "ac.uk": true, "gov.uk": true, "com.au": true, "net.au": true, "org.au": true, "co.jp": true, "co.nz": true,
	"com.br": true, "co.in": true, "com.cn": true, "co.za": true, "com.tr": true, "com.mx": true, "co.kr": true, "com.sg": true, "com.hk": true, "com.tw": true, "co.il": true}

// regDomain is the company-level name of a host: "stats.g.doubleclick.net" -> "doubleclick.net".
func regDomain(host string) string {
	p := strings.Split(strings.ToLower(strings.TrimSuffix(host, ".")), ".")
	if len(p) <= 2 {
		return strings.Join(p, ".")
	}
	if two := strings.Join(p[len(p)-2:], "."); twoPartSuffix[two] {
		return strings.Join(p[len(p)-3:], ".")
	}
	return strings.Join(p[len(p)-2:], ".")
}

// inList: the host or one of its parent domains is in the list.
func inTrackList(set map[string]bool, host string) bool {
	for h := host; strings.Contains(h, "."); h = h[strings.Index(h, ".")+1:] {
		if set[h] {
			return true
		}
	}
	return false
}

func trGrade(score int) string {
	switch {
	case score == 0:
		return "A"
	case score <= 3:
		return "B"
	case score <= 8:
		return "C"
	case score <= 15:
		return "D"
	case score <= 25:
		return "E"
	case score <= 40:
		return "F"
	}
	return "G"
}

// trackSite is the name a site is graded under: the host without www.
func trackSite(host string) string {
	h := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(host)), "www.")
	if h == "" || !strings.Contains(h, ".") || len(h) > 100 || net.ParseIP(h) != nil || strings.ContainsAny(h, "/ :@") {
		return ""
	}
	return h
}

func trGet(site string) *trackRating {
	grdMu.RLock()
	defer grdMu.RUnlock()
	return trRatings[site]
}

// queueTrackRating puts a site in the line to be graded, unless it has a fresh grade or was tried lately. It never waits.
func queueTrackRating(host string) {
	trLoad()
	site := trackSite(host)
	if site == "" || !trReady {
		return
	}
	grdMu.Lock()
	defer grdMu.Unlock()
	if r := trRatings[site]; r != nil && r.Method == "ublock" && r.At > 1796723658 /* code addresses count like blocked ones since then */ && (r.EU != nil || !euGrading()) && time.Since(time.Unix(r.At, 0)) < trRefresh { // grades from code alone are measured again
		return
	}
	if t, ok := trTried[site]; ok && time.Since(t) < trRetry {
		return
	}
	select {
	case trLine <- site:
		trTried[site] = time.Now()
		if len(trTried) > 200000 {
			trTried = map[string]time.Time{site: time.Now()}
		}
	default: // the line is full: the site comes up again on a later search
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// trOut10 is the privacy score people see: 10 = no trackers seen, 1 = about the worst there is. (The points in a rating count the bad things.)
func trOut10(points int) int {
	switch {
	case points <= 0:
		return 10
	case points <= 2:
		return 9
	case points <= 4:
		return 8
	case points <= 7:
		return 7
	case points <= 10:
		return 6
	case points <= 14:
		return 5
	case points <= 19:
		return 4
	case points <= 26:
		return 3
	case points <= 40:
		return 2
	}
	return 1
}

func trColor10(n int) string {
	switch {
	case n >= 9:
		return "#2e9e5b"
	case n >= 7:
		return "#7bb83b"
	case n >= 5:
		return "#e0b030"
	case n >= 3:
		return "#e27a30"
	}
	return "#d9483b"
}

// trWhat says in words what the page talked to, for example "2 advertising companies, 3 tracking companies, browser fingerprinting".
func trWhat(r *trackRating) string {
	var parts []string
	if r.Ads > 0 {
		parts = append(parts, fmt.Sprintf("%d advertising %s", r.Ads, map[bool]string{true: "company", false: "companies"}[r.Ads == 1]))
	}
	if r.Track > 0 {
		parts = append(parts, fmt.Sprintf("%d tracking %s", r.Track, map[bool]string{true: "company", false: "companies"}[r.Track == 1]))
	}
	if r.Print {
		parts = append(parts, "browser fingerprinting")
	}
	if r.Cookies > 0 {
		parts = append(parts, fmt.Sprintf("%d %s from other companies", r.Cookies, map[bool]string{true: "cookie", false: "cookies"}[r.Cookies == 1]))
	}
	if len(parts) == 0 {
		return "no trackers seen"
	}
	return strings.Join(parts, ", ")
}

// trackBlock is the "Privacy" part of the page about a website (/site/<host>#privacy): the score, what was found and how it was measured.
func trackBlock(host string) string {
	trLoad()
	site := trackSite(host)
	if site == "" {
		return ""
	}
	r := trGet(site)
	if r == nil {
		queueTrackRating(site)
		if gradeRefused(site) {
			return privHead() + `<div class=ft-box><b>Not measured:</b> this website's robots.txt asks robots like ours to stay out, and we do.</div>`
		}
		return privHead() + `<div class=ft-box>This website has not been measured yet. Flowsearch is doing it in the background: look again in about an hour.</div>`
	}
	queueTrackRating(site)
	n := trOut10(r.Score)
	var b strings.Builder
	b.WriteString(privHead())
	b.WriteString(`<style>.pv{padding:22px 24px;border-radius:20px}.pv-top{display:flex;align-items:center;gap:22px;flex-wrap:wrap}` +
		`.pv-ring{flex:none;width:112px;height:112px;border-radius:50%;display:grid;place-items:center;background:conic-gradient(var(--c) calc(var(--n)*36deg),color-mix(in srgb,var(--line) 70%,transparent) 0)}` +
		`.pv-ring b{width:90px;height:90px;border-radius:50%;display:grid;place-items:center;background:var(--card);font-size:30px;color:var(--c)}` +
		`.pv-say{flex:1;min-width:220px}.pv-say p{margin:0 0 6px;font-size:18px}.pv-say small{color:var(--dim)}` +
		`.pv-chips{display:flex;gap:8px;flex-wrap:wrap;margin:18px 0 6px}.pv-chips span{border:1px solid var(--line);border-radius:99px;padding:6px 14px;font-size:14px}.pv-chips small{color:var(--dim);margin-left:6px}` +
		`.pv-chips .ad{border-color:#d9434e;background:color-mix(in srgb,#d9434e 12%,transparent)}.pv-chips .tr{border-color:#c98a00;background:color-mix(in srgb,#c98a00 12%,transparent)}` +
		`.pv-two{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:12px;margin:14px 0}.pv-two div{border:1px solid var(--line);border-radius:14px;padding:14px 16px}.pv-two b{display:block;font-size:28px}.pv-two small{color:var(--dim)}` +
		`.pv details{margin:8px 0;border:1px solid var(--line);border-radius:12px;padding:10px 14px}</style>`)
	fmt.Fprintf(&b, `<div class="ft-box pv"><div class=pv-top><div class=pv-ring style="--c:%s;--n:%d"><b>%d/10</b></div><div class=pv-say><p>The front page talks to: <b>%s</b>.</p><small>Privacy score: 10 means no trackers seen, 1 means very many.</small></div></div>`,
		trColor10(n), n, n, html.EscapeString(trWhat(r)))
	if len(r.Names) > 0 {
		b.WriteString(`<div class=pv-chips>`)
		for i, nm := range r.Names {
			kind, cls := "tracking", "tr"
			if i < r.Ads {
				kind, cls = "advertising", "ad"
			}
			if r.Method == "ublock" && trWeight(nm) == 3 {
				kind += " · heavy"
			}
			fmt.Fprintf(&b, `<span class=%s>%s<small>%s</small></span>`, cls, html.EscapeString(nm), kind)
		}
		b.WriteString(`</div>`)
	}
	if r.EU != nil {
		seen := func(m *trackRating) string { // "10 blocked, accept pressed"
			if m.Method != "ublock" {
				return html.EscapeString(trWhat(m))
			}
			return fmt.Sprintf("%d found, %s", m.Reqs, map[bool]string{true: "after pressing accept", false: "no accept button found"}[m.Accepted])
		}
		fmt.Fprintf(&b, `<div class=pv-two><div>🇺🇸 Seen from the US<b style="color:%s">%d/10</b><small>%s</small></div><div>🇪🇺 Seen from the EU (Netherlands)<b style="color:%s">%d/10</b><small>%s</small></div></div>`,
			trColor10(n), n, seen(r), trColor10(trOut10(r.EU.Score)), trOut10(r.EU.Score), seen(r.EU))
	}
	if r.JP != nil {
		found := html.EscapeString(trWhat(r.JP))
		if r.JP.Method == "ublock" {
			found = fmt.Sprintf("%d found, %s", r.JP.Reqs, map[bool]string{true: "after pressing accept", false: "no accept button found"}[r.JP.Accepted])
		}
		fmt.Fprintf(&b, `<div class=pv-two><div>🇯🇵 Seen from Japan<b style="color:%s">%d/10</b><small>%s</small></div></div>`, trColor10(trOut10(r.JP.Score)), trOut10(r.JP.Score), found)
	}
	urls :=func(title string, list []string) {
		if len(list) == 0 {
			return
		}
		fmt.Fprintf(&b, `<details style="margin:8px 0"><summary style="cursor:pointer">%s (%d)</summary><ul style="margin:6px 0;padding-left:18px;font:12px/1.6 monospace;overflow-wrap:anywhere">`, title, len(list))
		for _, u := range list {
			b.WriteString(`<li>` + html.EscapeString(u) + `</li>`) // text only: nobody should click a tracker
		}
		b.WriteString(`</ul></details>`)
	}
	urls("🇺🇸 Tracker addresses, seen from the US", append(append([]string{}, r.BlockedURLs...), r.CodeURLs...))
	if r.JP != nil {
		urls("🇯🇵 Tracker addresses, seen from Japan", append(append([]string{}, r.JP.BlockedURLs...), r.JP.CodeURLs...))
	}
	if r.EU != nil {
		urls("🇪🇺 Tracker addresses, seen from the EU", append(append([]string{}, r.EU.BlockedURLs...), r.EU.CodeURLs...))
	}
	how := fmt.Sprintf("by opening the front page in a browser and watching which other companies it talks to (%d requests). It says &ldquo;at least&rdquo;: a tracker that only loads after a click or after accepting cookies is not seen", r.Reqs)
	if r.Method == "ublock" {
		how = fmt.Sprintf("by opening the front page in a browser with <b>uBlock Origin</b> switched on: tracker requests found from the US: <b>%d</b>, the website's own included: those uBlock blocked and those written in the page's code, which count the same. Every company adds a weight: 3 for those that profile people across websites or record what they do, 0 for privacy-friendly visitor counters, 1 for the rest. The page is scrolled down and back up, and a cookie banner&rsquo;s &ldquo;accept&rdquo; button is pressed where one is found (%s here)", r.Reqs, map[bool]string{true: "it was", false: "none was found"}[r.Accepted])
	}
	if r.Method == "code" {
		how = fmt.Sprintf("by reading the code of the front page, which names %d hosts. It says &ldquo;at least&rdquo;: a tracker that a script adds later, cookies and fingerprinting are not seen", r.Reqs)
	}
	fmt.Fprintf(&b, `<p style="color:var(--dim);font-size:13px;margin:8px 0 0">Measured %s %s. Lists: <a href="https://easylist.to" target=_blank rel="noopener noreferrer">EasyList and EasyPrivacy</a> (CC BY-SA 3.0).</p></div>`,
		time.Unix(r.At, 0).UTC().Format("2006-01-02"), how)
	return b.String()
}

// trackBadge is the small score at the end of the line of a result ("" while the site has no score: then it is put in the line to get one).
func trackBadge(host string) string {
	trLoad()
	site := trackSite(host)
	if site == "" {
		return ""
	}
	r := trGet(site)
	if r == nil {
		queueTrackRating(host)
		return ""
	}
	queueTrackRating(host) // show what there is; queueTrackRating decides whether it is old enough to be measured again
	n := trOut10(r.Score)
	tip := fmt.Sprintf("Privacy score %d out of 10 (10 = no trackers seen): %s. Click for the details.", n, trWhat(r))
	col := trColor10(n)
	// an outlined pill, so it looks the same on light and dark pages; it opens the privacy part of the page about the website
	return `<a href="/site/` + url.PathEscape(trackSite(host)) + `#privacy" title="` + html.EscapeString(tip) + `" style="margin-left:8px;display:inline-block;padding:0 8px;border-radius:12px;border:1.5px solid ` + col +
		`;color:` + col + `;font:700 12px/17px system-ui,sans-serif;text-decoration:none;white-space:nowrap;vertical-align:1px">` + fmt.Sprintf("%d/10", n) + `</a>`
}

func apiTrackers(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	site := trackSite(r.URL.Query().Get("site"))
	if site == "" {
		apiOut(w, r, 400, map[string]any{"ok": false, "error": "send a site as ?site=example.com"})
		return
	}
	rt := trGet(site)
	queueTrackRating(site)
	if rt == nil {
		apiOut(w, r, 0, map[string]any{"ok": true, "rated": false, "site": site})
		return
	}
	apiOut(w, r, 0, map[string]any{"ok": true, "rated": true, "site": site, "grade": rt.Grade, "score": rt.Score, "ad_companies": rt.Ads, "tracking_companies": rt.Track,
		"fingerprinting": rt.Print, "foreign_cookies": rt.Cookies, "companies": rt.Names, "requests": rt.Reqs, "measured": time.Unix(rt.At, 0).UTC().Format("2006-01-02")})
}

func init() {
	http.HandleFunc("/api/v1/trackers", apiTrackers)
}
