package main

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The answer box above the results. It no longer uses a writing model: it quotes the best passage of one of the top results word for
// word, with its source (snippet.go). The old DeepSeek code is kept in ai.go.bak-before-quote; DeepSeek is only reachable through the
// AI switch features (AI mode, cache warm-up, webmaster AI explore), which are off while the file ai-off exists (aiswitch.go).

var deepseekKeyFile = fsSecrets + "/deepseek_api_key"

var (
	aiMu    sync.Mutex
	aiHits  = map[string][]time.Time{}
	aiDay   string
	aiToday int
)

const aiVer = "v14q|" // changes when the way answers are made changes, so old saved answers are not used

const (
	aiDailyCap = 6000
)

var citeRe = regexp.MustCompile(`\s*\[\d+\]`)

func aiAllowed(ip string) bool {
	aiMu.Lock()
	defer aiMu.Unlock()
	now := time.Now()
	cut := now.Add(-time.Minute)
	h := aiHits[ip][:0]
	for _, t := range aiHits[ip] {
		if t.After(cut) {
			h = append(h, t)
		}
	}
	if len(h) >= 20 {
		aiHits[ip] = h
		return false
	}
	aiHits[ip] = append(h, now)
	if len(aiHits) > 5000 {
		aiHits = map[string][]time.Time{}
	}
	return true
}

func aiCount() bool {
	aiMu.Lock()
	defer aiMu.Unlock()
	if d := time.Now().UTC().Format("2006-01-02"); d != aiDay {
		aiDay, aiToday = d, 0
	}
	if aiToday >= aiDailyCap {
		return false
	}
	aiToday++
	return true
}

type aiSrc struct {
	N     int    `json:"n"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// apiAI streams the answer as JSON lines (application/x-ndjson), the same format the results page has always read:
//
//	{"sources":[{"n":1,"title":"...","url":"..."}]}
//	{"delta":"the quoted passage"}
//	{"done":true}
//
// or the single line {"found":false}.
func apiAI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	fl, _ := w.(http.Flusher)
	line := func(v any) {
		b, _ := json.Marshal(v)
		w.Write(append(b, '\n'))
		if fl != nil {
			fl.Flush()
		}
	}
	none := func() { line(map[string]bool{"found": false}) }
	if !aiEnabled() { // the AI switch is off (aiswitch.go): no quoted passages either, and nothing is sent to Jev for them
		none()
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 150 || strings.Contains(strings.ToLower(q), "site:") || adultQuery(q) {
		none()
		return
	}
	de := isDE(r)
	key := aiVer + strings.ToLower(strings.Join(strings.Fields(q), " "))
	if de {
		key = "de|" + key
	}
	if saved, ok := aiGet(key); ok {
		var c struct {
			Text    string  `json:"text"`
			Sources []aiSrc `json:"sources"`
		}
		if json.Unmarshal(saved, &c) == nil && c.Text != "" {
			line(map[string]any{"sources": c.Sources})
			line(map[string]string{"delta": c.Text})
			line(map[string]bool{"done": true})
			return
		}
	}
	if !aiAllowed(clientIP(r)) || !aiCount() {
		none()
		return
	}
	pick, ok, dbg := snippetAnswerDbg(q, de)
	if r.URL.Query().Get("dbg") == "1" && warmAuth(r) { // a look behind the scenes, only with the server's own token
		line(map[string]string{"debug": dbg})
	}
	if !ok {
		none()
		return
	}
	var srcs []aiSrc // the quoted page first, then every other page that says the same
	for i, a := range pick.agree {
		srcs = append(srcs, aiSrc{i + 1, a.title, a.url})
	}
	if len(srcs) == 0 {
		srcs = []aiSrc{{1, pick.title, pick.url}}
	}
	line(map[string]any{"sources": srcs})
	line(map[string]string{"delta": pick.text})
	line(map[string]bool{"done": true})
	out, _ := json.Marshal(map[string]any{"found": true, "text": pick.text, "sources": srcs})
	aiPut(key, out)
}

// warmAuth: the request carries the box's secret token (the cache warm-up script), so it is not rate limited.
func warmAuth(r *http.Request) bool {
	tb, err := os.ReadFile(fsSecrets + "/mysearch_token")
	return err == nil && len(tb) > 20 && strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") == strings.TrimSpace(string(tb))
}
