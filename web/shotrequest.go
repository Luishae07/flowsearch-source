package main

// A visitor may ask for a screenshot of one single page (POST /screenshots/page). It goes the same way as every other
// preview: opt-outs, robots.txt and the adult check apply, the daily quota counts it, and the dark browser takes it.
// So that nobody floods the queue: five an hour for one address, and only a few waiting at once.

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var (
	askMu      sync.Mutex
	askCount   = map[string]int{}
	askSince   time.Time
	askWaiting = make(chan struct{}, 5000) // places in the line
)

type askState struct {
	state, why string // checking, taking, done, failed
	since      time.Time
}

var askStates = map[string]askState{} // under askMu

func askSay(page, state, why string, since time.Time) {
	askMu.Lock()
	defer askMu.Unlock()
	if len(askStates) > 20000 {
		askStates = map[string]askState{}
	}
	askStates[page] = askState{state, why, since}
}

// askWhy: the reason for no picture, in words for the visitor.
func askWhy(err string) string {
	for _, c := range [][2]string{
		{"robots.txt", "The site's robots.txt does not allow it"}, {"opt", "The site does not want screenshots"},
		{"noimageindex", "The site does not want screenshots"}, {"noarchive", "The site does not want screenshots"}, {"nosnippet", "The site does not want screenshots"},
		{"shows an error", "The site showed an error page (often: too many requests)"}, {"IP address", "The page shows an IP address"},
		{"title card", "The site has a bot check and offers no preview picture"},
		{"judged", "The adult check said no"}, {"blocklist", "The adult check said no"}, {"the check", "The adult check did not answer"},
		{"did not answer in time", "The line was too long"}, {"too long", "The page took too long"}, {"answered", "The site refused the visit"},
	} {
		if strings.Contains(err, c[0]) {
			return c[1]
		}
	}
	return "It did not work"
}

// askedPage: the address as it may be photographed, or "" if it is not one for that.
func askedPage(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 400 || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Port() != "" {
		return "", ""
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, ".") || net.ParseIP(host) != nil || holdsIP(raw) {
		return "", ""
	}
	u.Fragment = ""
	return u.String(), host
}

func askShot(w http.ResponseWriter, r *http.Request) {
	back := func(what, host string) {
		log.Printf("asked-for screenshot: answered %q (%s)", what, host)
		http.Redirect(w, r, "/screenshots?kind=pages&asked="+what+"&q="+url.QueryEscape(host), http.StatusSeeOther)
	}
	if r.Method == http.MethodGet { // how a request is getting on
		page, _ := askedPage(r.URL.Query().Get("url"))
		askMu.Lock()
		st := askStates[page]
		askMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]any{"state": st.state, "why": st.why, "seconds": int(time.Since(st.since).Seconds()), "key": pageShotKey(page)})
		return
	}
	if r.Method != http.MethodPost || !shotPass(r) { // only a person's browser, with a ticket (shotguard.go)
		http.Error(w, "no", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	page, host := askedPage(r.PostFormValue("url"))
	if page == "" || adultHost(host) {
		back("bad", "")
		return
	}
	if r.PostFormValue("retake") == "" && pageShotFile(pageShotKey(page)) != "" {
		back("have", strings.TrimPrefix(host, "www."))
		return
	}
	who := r.Header.Get("Cf-Connecting-Ip")
	if who == "" {
		who, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	askMu.Lock()
	if time.Since(askSince) > time.Hour {
		askCount, askSince = map[string]int{}, time.Now()
	}
	askCount[who]++
	tooMany := askCount[who] > 5000
	askMu.Unlock()
	if tooMany {
		back("slow", "")
		return
	}
	select {
	case askWaiting <- struct{}{}:
	default:
		back("full", "")
		return
	}
	since := time.Now()
	askSay(page, "checking", "", since)
	go func() {
		defer func() { <-askWaiting }()
		err := askedPageSafe(host, page)
		if err == nil {
			askSay(page, "taking", "", since)
			err = takePageShot(page)
		}
		if err != nil {
			log.Printf("asked-for screenshot of %s failed: %v", page, err)
			askSay(page, "failed", askWhy(err.Error()), since)
			return
		}
		log.Printf("asked-for screenshot of %s taken", page)
		askSay(page, "done", "", since)
	}()
	back("yes", strings.TrimPrefix(host, "www."))
}

// askForm: the box on the screenshots page, with the answer to the last request.
func askForm(answer string) string {
	said := map[string]string{
		"yes":  "In line. It takes about half a minute; reload to see it. A site that does not allow screenshots gets none.",
		"have": "There is a screenshot of that page already.",
		"bad":  "That is not an address of a public page we photograph.",
		"slow": "Five requests an hour are enough. Try again later.",
		"full": "The line is full at the moment. Try again later.",
	}[answer]
	if said != "" {
		said = `<p role=status>` + said + `</p>`
	}
	if said == "" {
		return ""
	}
	return `<div class=wl-ask>` + said + `</div>` // only the answer to "New screenshot" on a single page; the address box is gone
}

func init() { http.HandleFunc("/screenshots/page", askShot) }
