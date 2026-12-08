package main

// jevMainSite: for a one-word search ("google", "github"), which web address is that word's own site? Jev (a classifier: it answers yes/no with a
// probability, it cannot write) is asked, in one request, about the same word with .com, .org, .net, .io, .dev ... and the best one above 0.8 is
// the answer. The search then looks up only that one site in the index, instead of five guesses. The answer is kept for a day.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

var mainSiteTLDs = []string{"com", "org", "net", "io", "dev", "co", "app", "ai", "de", "info"}

type mainSiteAns struct {
	dom string
	at  time.Time
}

var (
	mainSiteMu    sync.Mutex
	mainSiteCache = map[string]mainSiteAns{}
)

func jevMainSite(word string) string {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" || len(word) > 40 {
		return ""
	}
	mainSiteMu.Lock()
	if a, ok := mainSiteCache[word]; ok && time.Since(a.at) < 24*time.Hour {
		mainSiteMu.Unlock()
		return a.dom
	}
	mainSiteMu.Unlock()
	key := jevKeyValue()
	if key == "" {
		return ""
	}
	qs := map[string]any{}
	for i, t := range mainSiteTLDs {
		qs[fmt.Sprintf("q%d", i)] = map[string]any{"type": "noul",
			"instructions": "Is " + word + "." + t + " the real, well-known main website of the thing, company or product called \"" + word + "\"?",
			"criteria":     map[string]string{"true": "yes, this is its own website", "false": "no, a different site or an unknown one"}}
	}
	body, _ := json.Marshal(map[string]any{"model": jevModel, "state": "Search word: " + word, "questions": qs})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", jevURL, bytes.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := jevClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var out struct {
		Answers map[string]struct {
			Noul *float64 `json:"noul"`
		} `json:"answers"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&out) != nil {
		return ""
	}
	best, dom := 0.8, ""
	for i, t := range mainSiteTLDs {
		if a, ok := out.Answers[fmt.Sprintf("q%d", i)]; ok && a.Noul != nil && *a.Noul >= best {
			best, dom = *a.Noul, word+"."+t
		}
	}
	mainSiteMu.Lock()
	mainSiteCache[word] = mainSiteAns{dom, time.Now()}
	if len(mainSiteCache) > 5000 {
		mainSiteCache = map[string]mainSiteAns{}
	}
	mainSiteMu.Unlock()
	return dom
}
