package main

// The forum box on the main results page without Jev. Jev decides which extra box (products, forum posts, videos, Roblox games) a search gets, but only when it
// is sure, and not at all when it does not answer in time. forumBoxFits is the second way to get the forum box: when the forum index holds many posts that
// contain every word of the search, and the best of them have all the words in their title, a box with the best three forum posts is shown too.

import (
	"strings"
	"sync"
	"time"

	"mysearch/sgindex"
)

type fbEntry struct {
	ok bool
	at time.Time
}

var (
	fbMu    sync.Mutex
	fbCache = map[string]fbEntry{}
)

func forumBoxFits(q string) bool {
	if !forumReady.Load() { // the forum index is still loading after a start: no box this time, and no waiting
		return false
	}
	words := sgindex.Tokens(q)
	if len(words) < 2 || len(words) > 8 {
		return false
	}
	key := strings.Join(words, " ")
	fbMu.Lock()
	if e, ok := fbCache[key]; ok && time.Since(e.at) < 10*time.Minute {
		fbMu.Unlock()
		return e.ok
	}
	fbMu.Unlock()
	res := forumIndex().search(words, len(words), "", "", 3)
	ok := false
	if res.Total >= 8 { // at least 8 posts contain every word ...
		for _, p := range res.Posts { // ... and one of the best three has every word in its title
			t, all := strings.ToLower(p.T), true
			for _, w := range words {
				if !strings.Contains(t, w) {
					all = false
					break
				}
			}
			if all {
				ok = true
				break
			}
		}
	}
	fbMu.Lock()
	if len(fbCache) > 5000 {
		fbCache = map[string]fbEntry{}
	}
	fbCache[key] = fbEntry{ok, time.Now()}
	fbMu.Unlock()
	return ok
}
