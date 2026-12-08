package main

// Wikipedia articles inside the results list. search() is searchMain() (the main index, in main.go) plus the articles of Flowsearch's own
// Wikipedia search (its own file and index, service wikisearch on port 8870, see /srv/uploads/wikisearch):
//   * an article whose title is exactly the search (ignoring a bracket like "(programming language)") goes to place 2, right after the first result;
//   * up to two more articles whose title contains the search go to places 5 and 8;
//   * an article that the main index has already is not added twice; German articles only for a German search.
// If the Wikipedia search does not answer within 0.4 seconds, the results are the main index alone.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var wikiMergeHTTP = &http.Client{Timeout: 400 * time.Millisecond}

func search(q string, de bool) (terms []string, hits []hit, total int, jevMs int64, cut int) {
	terms, hits, total, jevMs, cut = searchMain(q, de)
	if strings.Contains(strings.ToLower(q), "site:") || len(hits) == 0 {
		return
	}
	return terms, withWikipedia(q, de, hits), total, jevMs, cut
}

func withWikipedia(q string, de bool, hits []hit) []hit {
	resp, err := wikiMergeHTTP.Get("http://127.0.0.1:8870/search?n=4&q=" + url.QueryEscape(q))
	if err != nil || resp.StatusCode != 200 {
		return hits
	}
	defer resp.Body.Close()
	var out struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Lang    string `json:"lang"`
			Snippet string `json:"snippet"`
			Exact   bool   `json:"exact"`
		} `json:"results"`
	}
	if json.NewDecoder(resp.Body).Decode(&out) != nil {
		return hits
	}
	norm := func(u string) string { return strings.TrimSuffix(strings.ToLower(u), "/") }
	have := map[string]bool{}
	for _, h := range hits {
		have[norm(h.rec.URL)] = true
	}
	ql := strings.ToLower(strings.TrimSpace(q))
	type ins struct {
		pos int
		h   hit
	}
	var add []ins
	more := []int{4, 7} // places for the articles that only contain the search in their title
	for _, r := range out.Results {
		if r.Exact && have[norm(r.URL)] && !(r.Lang == "de" && !de) {
			// the main index has this very article, but further down: it moves up to place 2
			for i := range hits {
				if norm(hits[i].rec.URL) == norm(r.URL) {
					if i > 1 {
						h := hits[i]
						copy(hits[2:i+1], hits[1:i])
						hits[1] = h
					}
					break
				}
			}
			continue
		}
		if have[norm(r.URL)] || (r.Lang == "de" && !de) {
			continue
		}
		pos := -1
		switch {
		case r.Exact:
			pos = 1
		case strings.Contains(strings.ToLower(r.Title), ql) && len(more) > 0:
			pos, more = more[0], more[1:]
		}
		if pos < 0 {
			continue
		}
		desc := []rune(r.Snippet)
		if len(desc) > 300 {
			desc = desc[:300]
		}
		h := hit{rec: record{URL: r.URL, Title: r.Title + " - Wikipedia", Description: string(desc), Text: r.Snippet, Source: "wikipedia"}}
		if u, err := url.Parse(r.URL); err == nil {
			h.d.Host = u.Host
		}
		if len(hits) > 0 {
			h.score = hits[0].score // the score of the best result: only the place in the list matters here
		}
		add = append(add, ins{pos, h})
	}
	// The arXiv collection (only the papers whose authors released them under CC0; own service on port 8871, see /srv/uploads/wikisearch): up to two papers
	// whose title contains the whole search, at places 6 and 9, with the authors, the year, the category and "CC0" under the title.
	if pr, err := wikiMergeHTTP.Get("http://127.0.0.1:8871/search?n=4&q=" + url.QueryEscape(q)); err == nil {
		defer pr.Body.Close()
		var po struct {
			Results []struct {
				Title   string `json:"title"`
				URL     string `json:"url"`
				Snippet string `json:"snippet"`
				Extra   string `json:"extra"`
			} `json:"results"`
		}
		if pr.StatusCode == 200 && json.NewDecoder(pr.Body).Decode(&po) == nil && len(ql) >= 3 {
			places := []int{5, 8}
			for _, r := range po.Results {
				if len(places) == 0 || have[norm(r.URL)] || !strings.Contains(strings.ToLower(r.Title), ql) {
					continue
				}
				desc := []rune(r.Extra + " — " + r.Snippet)
				if len(desc) > 300 {
					desc = desc[:300]
				}
				h := hit{rec: record{URL: r.URL, Title: r.Title + " - arXiv", Description: string(desc), Text: r.Snippet, Source: "arxiv"}}
				h.d.Host = "arxiv.org"
				if len(hits) > 0 {
					h.score = hits[0].score
				}
				add = append(add, ins{places[0], h})
				places = places[1:]
			}
		}
	}
	// insert from the last place to the first, so the places stay right
	for i := len(add) - 1; i >= 0; i-- {
		for j := 0; j < i; j++ {
			if add[j].pos < add[j+1].pos {
				add[j], add[j+1] = add[j+1], add[j]
			}
		}
	}
	for _, a := range add {
		p := a.pos
		if p > len(hits) {
			p = len(hits)
		}
		hits = append(hits, hit{})
		copy(hits[p+1:], hits[p:])
		hits[p] = a.h
	}
	return hits
}
