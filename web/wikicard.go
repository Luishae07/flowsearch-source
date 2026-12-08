package main

// Flowsearch's own Wikipedia search (its own file and index, in the service /srv/uploads/wikisearch, port 8870): /api/wiki?q=... passes the
// search on and returns the best Wikipedia articles. The results page uses it for the Wikipedia card in the sidebar. Cloudflare caches
// this answer for 2 minutes like the other /api answers.

import (
	"io"
	"net/http"
	"net/url"
	"time"
)

var wikiHTTP = &http.Client{Timeout: 4 * time.Second}

func apiWiki(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" || len(q) > 200 {
		http.Error(w, `{"results":[]}`, http.StatusBadRequest)
		return
	}
	resp, err := wikiHTTP.Get("http://127.0.0.1:8870/search?n=3&q=" + url.QueryEscape(q))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil || resp.StatusCode != 200 {
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, `{"results":[]}`)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Cache-Control", "public, max-age=120")
	io.Copy(w, io.LimitReader(resp.Body, 1<<20))
}

func init() { http.HandleFunc("/api/wiki", apiWiki) }
