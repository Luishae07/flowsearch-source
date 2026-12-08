package main

// Surprise me > Forums: a random forum post that has some discussion (at least 3 comments), never an adult or removed one.

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"os"
)

// randomForumPost draws posts at random from the forum index until one is good enough (at most 400 tries).
func randomForumPost() (lemmyPost, bool) {
	x := forumIndex()
	x.mu.RLock()
	defer x.mu.RUnlock()
	if x.n == 0 {
		return lemmyPost{}, false
	}
	f, err := os.Open(lemmyPostsFile)
	if err != nil {
		return lemmyPost{}, false
	}
	defer f.Close()
	for try := 0; try < 400; try++ {
		id := uint32(rand.Intn(int(x.n)))
		if int(id) >= len(x.alive) || !x.alive[id] || x.comments[id] < 3 {
			continue
		}
		buf := make([]byte, x.lens[id])
		if _, err := f.ReadAt(buf, x.offs[id]); err != nil {
			continue
		}
		var p lemmyPost
		if json.Unmarshal(buf, &p) != nil || p.U == "" || p.T == "" {
			continue
		}
		if adultText(p.T) || adultText(p.Community) || nsfwSlugAt(p.Community, p.Instance) || adultHost(p.Instance) || isPageRemoved(p.U, p.T) {
			continue
		}
		return p, true
	}
	return lemmyPost{}, false
}

func surpriseForum(w http.ResponseWriter, r *http.Request) {
	p, ok := randomForumPost()
	if !ok {
		http.Redirect(w, r, "/ask", http.StatusFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, p.U, http.StatusFound) // straight to the discussion: no "Surprise!" screen and no countdown
}
