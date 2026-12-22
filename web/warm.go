package main

// The few searches that are put into Cloudflare's cache ahead of time (warm/warm.sh). That script has no browser to pass the
// check with, so it sends a secret header; it opens the search only, and only for reading.

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
)

func warming(r *http.Request) bool {
	sent := r.Header.Get("X-Flow-Warm")
	if sent == "" || r.Method != http.MethodGet || r.URL.Path != "/search" {
		return false
	}
	b, err := os.ReadFile("/srv/secrets/warm_token")
	want := strings.TrimSpace(string(b))
	return err == nil && want != "" && subtle.ConstantTimeCompare([]byte(sent), []byte(want)) == 1
}
