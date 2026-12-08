package main

// GET /api/v1/forums/search: search the forum posts (what the Forums tab searches) and get them as JSON.
//   q (required), page (1 to 10), per_page (1 to 20), sort (best, new, top, comments), community (only one community)
// The order "best" is the match score of the forum index (how many of the words, in the title, how rare they are); no AI is used, so the answer is fast.

import (
	"net/http"
	"strings"
)

type v1ForumPost struct {
	URL        string        `json:"url"`
	Title      string        `json:"title"`
	Snippet    string        `json:"snippet"`
	Community  string        `json:"community"`
	Server     string        `json:"server"`
	Platform   string        `json:"platform"`
	Score      int           `json:"score"`
	Comments   int           `json:"comments"`
	Published  string        `json:"published"`
	TopComment *v1ForumReply `json:"top_comment,omitempty"`
}

type v1ForumReply struct {
	Author string `json:"author,omitempty"`
	Text   string `json:"text"`
	Score  int    `json:"score"`
}

func apiForumsSearchV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 200 {
		apiErr(w, http.StatusBadRequest, "missing_parameter", "The parameter q (1 to 200 characters) is required.")
		return
	}
	sortBy := r.URL.Query().Get("sort")
	mode := ""
	switch sortBy {
	case "", "best":
		sortBy = "best"
	case "new", "top", "comments":
		mode = sortBy
	default:
		apiErr(w, http.StatusBadRequest, "bad_parameter", "The parameter sort must be best, new, top or comments.")
		return
	}
	community := strings.TrimSpace(r.URL.Query().Get("community"))
	if len(community) > 100 {
		apiErr(w, http.StatusBadRequest, "bad_parameter", "The parameter community is too long.")
		return
	}
	page := apiInt(r, "page", 1, 1, 10)
	per := apiInt(r, "per_page", 10, 1, 20)
	empty := map[string]any{"query": q, "sort": sortBy, "total": 0, "page": page, "per_page": per, "pages": 0, "next_page": nil, "results": []v1ForumPost{}}
	if adultQuery(q) {
		apiOut(w, r, 30, empty)
		return
	}
	terms := tabTerms(q)
	if len(terms) == 0 {
		apiOut(w, r, 30, empty)
		return
	}
	need := len(terms) // every word must be in the post; a long search needs at least half of them
	if len(terms) >= 4 {
		need = (len(terms) + 1) / 2
	}
	res := forumIndex().search(terms, need, mode, community, page*per+40)
	var all []v1ForumPost
	for _, p := range res.Posts {
		if adultText(p.T) || adultText(p.Community) || nsfwSlugAt(p.Community, p.Instance) || adultHost(p.Instance) || forumBlocked(p.Instance) || isPageRemoved(p.U, p.T) {
			continue
		}
		fp := v1ForumPost{URL: p.U, Title: p.T, Snippet: clip(strings.TrimSpace(p.Body), 260), Community: p.Community, Server: p.Instance,
			Platform: p.Platform, Score: p.Score, Comments: p.Comments, Published: p.Published}
		if fp.Platform == "" {
			fp.Platform = "lemmy"
		}
		if len(p.Top) > 0 {
			fp.TopComment = &v1ForumReply{Author: p.Top[0].A, Text: clip(p.Top[0].T, 300), Score: p.Top[0].S}
		}
		all = append(all, fp)
	}
	total := res.Total
	pages := min((total+per-1)/per, 10)
	from, to := min((page-1)*per, len(all)), min(page*per, len(all))
	out := all[from:to]
	if out == nil {
		out = []v1ForumPost{}
	}
	var next any
	if page < pages {
		next = page + 1
	}
	apiOut(w, r, 30, map[string]any{"query": q, "sort": sortBy, "total": total, "page": page, "per_page": per, "pages": pages, "next_page": next, "results": out})
}
