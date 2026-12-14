package main

// A time limit for searches, and a cap on how many run at once, so that a flood of them cannot pile up and stop the
// whole site. The visitor gets an answer after 10 seconds at the latest. A search that is still running then keeps its
// place until it is really done: no more than searchAtOnce are ever worked on.

import (
	"net/http"
	"time"
)

const (
	searchAtOnce = 16 // twice the processor cores of the server
	searchMax    = 10 * time.Second
	searchWait   = 2 * time.Second // how long a search waits for a free place
)

var searchPlaces = make(chan struct{}, searchAtOnce)

func searchGate(next http.Handler) http.Handler {
	held := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.NewTimer(searchWait)
		defer t.Stop()
		select {
		case searchPlaces <- struct{}{}:
		case <-t.C:
			w.Header().Set("Retry-After", "10")
			http.Error(w, "The search is very busy. Please try again in a moment. Collecting results with a program? Do not scrape the search: use the daily data dump, https://flowsearch.org/data", http.StatusServiceUnavailable)
			return
		case <-r.Context().Done(): // nobody is waiting for it any more
			return
		}
		defer func() { <-searchPlaces }()
		next.ServeHTTP(w, r)
	})
	limited := http.TimeoutHandler(held, searchMax, "The search took too long. Please try again, or use fewer words.")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search", "/de/search", "/api/v1/search", "/api/v1/forums/search":
			limited.ServeHTTP(w, r)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
