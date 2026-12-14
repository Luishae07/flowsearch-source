package main

// A visit counter, like Groundcheck's: one plain number in visits.txt and nothing else. The home page asks once for each browser
// tab (the tab remembers that in its own session storage) and the number is shown on the home page. No address, ID or time of a
// single visit is kept. So that one address cannot push the number up, each address may add at most 3 an hour; that count lives
// in memory only and is thrown away every hour.

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	visitsFile  = fsData + "/visits.txt"
	visitsMu    sync.Mutex
	visitsCount = -1
	visitsFrom  = map[string]int{}
	visitsSince = time.Now()
)

func visitsLoad() int { // (visitsMu held)
	if visitsCount < 0 {
		b, _ := os.ReadFile(visitsFile)
		visitsCount, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		if visitsCount < 0 {
			visitsCount = 0
		}
	}
	return visitsCount
}

func visitsNow() int {
	visitsMu.Lock()
	defer visitsMu.Unlock()
	return visitsLoad()
}

func visitsAdd(r *http.Request) int {
	visitsMu.Lock()
	defer visitsMu.Unlock()
	n := visitsLoad()
	if time.Since(visitsSince) > time.Hour {
		visitsFrom, visitsSince = map[string]int{}, time.Now()
	}
	who := clientIP(r)
	if visitsFrom[who] >= 3 || len(visitsFrom) > 200000 {
		return n
	}
	visitsFrom[who]++
	visitsCount = n + 1
	part := visitsFile + ".part"
	if os.WriteFile(part, []byte(strconv.Itoa(visitsCount)+"\n"), 0o644) == nil {
		os.Rename(part, visitsFile)
	}
	return visitsCount
}

func registerVisits() {
	http.HandleFunc("/api/visit", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"use POST"}`, http.StatusMethodNotAllowed)
			return
		}
		json.NewEncoder(w).Encode(map[string]int{"visits": visitsAdd(r)})
	})
	http.HandleFunc("/api/visits", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"visits": visitsNow()})
	})
}
