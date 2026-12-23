package main

// Wikipedia articles inside the results list. search() is searchMain() (the main index, in main.go) plus the articles of Flowsearch's own
// Wikipedia search (its own file and index, service wikisearch on port 8870, see /srv/uploads/wikisearch):
//   * an article whose title is exactly the search (ignoring a bracket like "(programming language)") goes to place 2, right after the first result;
//   * up to two more articles whose title contains the search go to places 5 and 8;
//   * an article that the main index has already is not added twice; German articles only for a German search.
// If the Wikipedia search does not answer within 0.7 seconds, the results are the main index alone.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var wikiMergeHTTP = &http.Client{Timeout: 700 * time.Millisecond}

func search(q string, de bool) (terms []string, hits []hit, total int, jevMs int64, cut int) {
	if strings.Contains(strings.ToLower(q), "site:") {
		return searchMain(q, de)
	}
	// Wikipedia is asked while the main index is searched, not after it
	wiki := make(chan wikiAnswer, 1)
	go func() { wiki <- wikiLookup(q, de) }()
	terms, hits, total, jevMs, cut = searchMain(q, de)
	if len(hits) == 0 {
		return
	}
	return terms, withWikipedia(q, de, hits, <-wiki), total, jevMs, cut
}

// wikiAnswer: the articles found, what was looked up (the topic, for a question) and the place of an exact one.
type wikiAnswer struct {
	found []wikiResult
	wq    string
	top   int
}

func wikiLookup(q string, de bool) wikiAnswer {
	// for a question, the article of its topic is looked up and goes to the very top
	if topic := questionTopic(q); topic != "" {
		rs := wikiArticles(topic, de)
		if !hasExact(rs) && strings.HasSuffix(topic, "s") { // "what are pretzels"
			topic = strings.TrimSuffix(topic, "s")
			rs = wikiArticles(topic, de)
		}
		if hasExact(rs) {
			return wikiAnswer{rs, topic, 0}
		}
	}
	return wikiAnswer{wikiArticles(q, de), q, 1}
}

var meaningCache sync.Map // search -> the title picked

// jevPickMeaning: which of these articles most people who type q mean (0 when Jev does not answer in time).
func jevPickMeaning(q string, names []string) int {
	k := strings.ToLower(strings.TrimSpace(q))
	if v, ok := meaningCache.Load(k); ok {
		for i, n := range names {
			if n == v.(string) {
				return i
			}
		}
	}
	key := jevKeyValue()
	if key == "" {
		return 0
	}
	crit := map[string]string{}
	for i, n := range names {
		crit[strconv.Itoa(i)] = n
	}
	body, _ := json.Marshal(map[string]any{"model": jevModel, "state": "Search query: " + clipRunes(q, 100),
		"questions": map[string]any{"m": map[string]any{"type": "choice", "instructions": "Which meaning do most people who type this query want?", "criteria": crit}}})
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", jevURL, bytes.NewReader(body))
	if err != nil {
		return 0
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := jevClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var out struct {
		Answers map[string]struct {
			Choice string `json:"choice"`
		} `json:"answers"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&out) != nil {
		return 0
	}
	i, err := strconv.Atoi(out.Answers["m"].Choice)
	if err != nil || i < 0 || i >= len(names) {
		return 0
	}
	meaningCache.Store(k, names[i])
	return i
}

// questionRe: "what is a pretzel", "who was Ada Lovelace", "was ist eine Brezel": the article about the thing asked for is the answer.
var questionRe = regexp.MustCompile(`(?i)^\s*(?:what(?:'s| is| are| was| were)|who(?:'s| is| was)|define|was ist|was sind|wer ist|wer war)\s+(?:(?:a|an|the|ein|eine|der|die|das)\s+)?(.+?)[\s?!.]*$`)

// questionTopic: the thing a short question asks about, or "" when q is not such a question.
func questionTopic(q string) string {
	m := questionRe.FindStringSubmatch(q)
	if m == nil || len(strings.Fields(m[1])) > 4 {
		return ""
	}
	return m[1]
}

type wikiResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Lang    string `json:"lang"`
	Snippet string `json:"snippet"`
	Exact   bool   `json:"exact"`
}

func wikiArticles(q string, de bool) []wikiResult {
	lang := "&lang=en" // an English search: German articles must not take the places
	if de {
		lang = ""
	}
	resp, err := wikiMergeHTTP.Get("http://127.0.0.1:8870/search?n=4&q=" + url.QueryEscape(q) + lang)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var out struct {
		Results []wikiResult `json:"results"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&out) != nil {
		return nil
	}
	return out.Results
}

func hasExact(rs []wikiResult) bool {
	for _, r := range rs {
		if r.Exact {
			return true
		}
	}
	return false
}

func withWikipedia(q string, de bool, hits []hit, wa wikiAnswer) []hit {
	wq, top := wa.wq, wa.top
	out := struct{ Results []wikiResult }{wa.found}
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
	// Several articles can have the search as their title ("Python (missile)", "Python (programming language)"): only one of them
	// is treated as the exact match, the plain title if there is one, else the meaning Jev says most people mean.
	var exact []int
	for i, r := range out.Results {
		if r.Exact && (de || r.Lang != "de") {
			exact = append(exact, i)
		}
	}
	if len(exact) > 1 {
		best := -1
		var names []string
		for _, i := range exact {
			if !strings.Contains(out.Results[i].Title, "(") && best < 0 {
				best = i
			}
			names = append(names, out.Results[i].Title+": "+clipRunes(out.Results[i].Snippet, 100))
		}
		if best < 0 {
			best = exact[jevPickMeaning(wq, names)]
		}
		for _, i := range exact {
			if i != best {
				out.Results[i].Exact, out.Results[i].Title = false, "" // another meaning: not added
			}
		}
	}
	for _, r := range out.Results {
		if r.Title == "" {
			continue
		}
		if r.Exact && have[norm(r.URL)] && !(r.Lang == "de" && !de) {
			// the main index has this very article, but further down: it moves up to place 2 (to the top for a question)
			for i := range hits {
				if norm(hits[i].rec.URL) == norm(r.URL) {
					if i > top {
						h := hits[i]
						copy(hits[top+1:i+1], hits[top:i])
						hits[top] = h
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
			pos = top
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
