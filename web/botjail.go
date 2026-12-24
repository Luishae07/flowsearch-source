package main

// The penalty box of the results page: a visitor who asks more searches in a minute than any person types (40) gets no more
// results for 15 minutes. Addresses are held in memory only, for those 15 minutes at most.

import (
	"net/http"
	"sync"
	"time"
)

const (
	jailPerMinute = 40
	jailTime      = 15 * time.Minute
)

var (
	jailMu    sync.Mutex
	jailHits  = map[string][]time.Time{}
	jailUntil = map[string]time.Time{}
	jailSwept time.Time
)

func searchJailed(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now()
	jailMu.Lock()
	defer jailMu.Unlock()
	if now.Sub(jailSwept) > time.Minute { // forget everyone who has been quiet
		jailSwept = now
		for k, h := range jailHits {
			if len(h) == 0 || now.Sub(h[len(h)-1]) > time.Minute {
				delete(jailHits, k)
			}
		}
		for k, t := range jailUntil {
			if now.After(t) {
				delete(jailUntil, k)
			}
		}
	}
	if now.Before(jailUntil[ip]) {
		return true
	}
	h := jailHits[ip][:0]
	for _, t := range jailHits[ip] {
		if now.Sub(t) < time.Minute {
			h = append(h, t)
		}
	}
	h = append(h, now)
	jailHits[ip] = h
	if len(h) > jailPerMinute {
		jailUntil[ip] = now.Add(jailTime)
		delete(jailHits, ip)
		return true
	}
	return false
}
