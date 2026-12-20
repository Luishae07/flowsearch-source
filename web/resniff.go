package main

// "Sniff again" on the page about a website (/site/…): measures its privacy score anew. Guarded like the new-screenshot
// button (only a person's browser, with a solved puzzle and Turnstile), and at most 40 times an hour for each website. (The browser itself visits one website once a minute at most.)

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

const sniffPerHour = 40 // for one website

type sniffCount struct {
	from time.Time
	n    int
}

var (
	sniffMu    sync.Mutex
	sniffAsked = map[string]time.Time{}
	sniffHour  = map[string]sniffCount{}
	sniffFail  = map[string]sniffFailure{} // why the last measuring of a website did not work
	sniffStage = map[string]string{}       // what is happening to a website's measuring right now, for the button to show
)

// setSniffStage: told to the button the next time it asks.
func setSniffStage(site, text string) {
	sniffMu.Lock()
	if len(sniffStage) > 20000 {
		clear(sniffStage)
	}
	sniffStage[site] = text
	sniffMu.Unlock()
}

type sniffFailure struct {
	at  time.Time
	why string
}

// noteSniffFailure: the browser could not measure this website; the button says so at once instead of waiting five minutes.
func noteSniffFailure(site string, err error) {
	why := "Our browser could not measure it."
	switch msg := err.Error(); {
	case strings.Contains(msg, "bot check"):
		why = "The website showed a bot check, so our browser could not look at it."
	case strings.Contains(msg, "not a public web address"):
		why = "That address is not public, so we do not visit it."
	case strings.Contains(msg, "must not be visited"):
		why = "The page led to an address we must not visit."
	case strings.Contains(msg, "robots.txt"):
		why = "The website's robots.txt asks us not to visit."
	case strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline"):
		why = "The website took too long to load."
	}
	sniffMu.Lock()
	if len(sniffFail) > 20000 {
		clear(sniffFail)
	}
	sniffFail[site] = sniffFailure{time.Now(), why}
	sniffMu.Unlock()
}

func apiResniff(w http.ResponseWriter, r *http.Request) {
	say := func(state, message string) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]string{"state": state, "message": message})
	}
	site := trackSite(r.URL.Query().Get("site"))
	trLoad()
	if site == "" || adultHost(site) || !trReady {
		say("failed", "That website cannot be sniffed.")
		return
	}
	sniffMu.Lock()
	asked, known := sniffAsked[site]
	failed, hasFailed := sniffFail[site]
	stage := sniffStage[site]
	sniffMu.Unlock()
	if stage == "" {
		stage = "Sniffing…"
	}
	if r.Method != http.MethodPost { // how it is getting on
		switch rated := trGet(site); {
		case known && rated != nil && rated.At >= asked.Unix():
			say("done", "Done.")
		case known && hasFailed && failed.at.After(asked):
			say("failed", failed.why)
		case known && time.Since(asked) < 5*time.Minute:
			say("running", stage)
		default:
			say("failed", "No result. The website may refuse our visit (robots.txt, bot check) or not load.")
		}
		return
	}
	if !shotPassShared(r) { // shottwice.go, shotguard.go
		w.WriteHeader(http.StatusForbidden)
		say("failed", "The check was not passed.")
		return
	}
	sniffMu.Lock()
	h := sniffHour[site]
	if time.Since(h.from) > time.Hour {
		h = sniffCount{from: time.Now()}
	}
	h.n++
	sniffHour[site] = h
	if len(sniffHour) > 20000 {
		clear(sniffHour)
	}
	sniffMu.Unlock()
	if h.n > sniffPerHour {
		say("failed", "This website was sniffed 40 times in the last hour. Try again later.")
		return
	}
	// only sites Flowsearch knows: the button is not a way to send our browser anywhere
	if ix.HostPagesAny(site)+ix.HostPagesAny("www."+site) == 0 && trGet(site) == nil {
		say("failed", "That website is not in Flowsearch.")
		return
	}
	// already in line a moment ago (the second copy of the request): not twice
	sniffMu.Lock()
	just, waiting := sniffAsked[site]
	mine := !waiting || time.Since(just) >= 30*time.Second
	if mine {
		sniffAsked[site] = time.Now() // marked while still locked, so that only one of two copies gets through
	}
	sniffMu.Unlock()
	if !mine {
		say("running", "In line.")
		return
	}
	select {
	case trPriority <- site: // before the bulk lists
	default:
		say("failed", "The line is full. Try again later.")
		return
	}
	sniffMu.Lock()
	if len(sniffAsked) > 20000 {
		clear(sniffAsked)
	}
	sniffAsked[site] = time.Now()
	sniffStage[site] = "In line: the browser finishes what it is doing"
	sniffMu.Unlock()
	say("running", "In line.")
}

// sniffButton: the button and its script, for the page about a website. h is the website's name, escaped.
func sniffButton(h string) string {
	return `<button type=button id=sn data-h="` + h + `">🐽 Sniff again</button>`
}

const sniffJS = `<script>(function(){const b=document.getElementById('sn');if(!b)return;const h=encodeURIComponent(b.dataset.h),old=b.textContent;let t0=0;
const end=m=>{b.textContent=m;b.disabled=false;setTimeout(()=>{b.textContent=old},12000)};
const poll=()=>fetch('/api/resniff?site='+h+'&t='+Date.now()).then(r=>r.json()).then(d=>{if(d.state==='done'){b.textContent='✅ Done';location.hash='privacy';location.reload()}else if(d.state==='running'){b.textContent='🐽 Running in background';setTimeout(poll,3000)}else end('🚫 '+d.message.slice(0,90))}).catch(()=>end('Lost contact. Reload later.'));
b.onclick=()=>{b.disabled=true;t0=Date.now();b.textContent='⏳ Checking you…';fetch('/api/resniff?site='+h,{method:'POST'}).then(r=>r.json()).then(d=>{if(d.state==='running')poll();else end('🚫 '+d.message.slice(0,90))}).catch(()=>end('Could not ask.'))}})();</script>`

func init() { http.HandleFunc("/api/resniff", apiResniff) }
