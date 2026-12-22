package main

// The Flowsearch API, version 1: /api/v1/...  (the older /api/search, /api/stats and so on keep working unchanged)
//   * one style everywhere: JSON, UTF-8, CORS open to every website, errors as {"error":{"code":"...","message":"..."}}
//   * limits: 60 requests a minute for each address, told in X-RateLimit-Limit / X-RateLimit-Remaining / X-RateLimit-Reset (and Retry-After on a 429)
//   * ?pretty=1 prints the JSON indented
//   * GET /api/v1                  the list of endpoints          GET /api/v1/openapi.json   the same as an OpenAPI 3 description
//   * GET /api/v1/search           pages: q, page, per_page, lang, site, kind, correct     GET /api/v1/suggest     completions of the last word
//   * GET /api/v1/spell            spelling fixes                 GET /api/v1/site?host=     what is known about one site
//   * GET /api/v1/recent           the newest pages               GET /api/v1/stats          the size of the index
//   * GET /api/v1/forums           the forum numbers              GET /api/v1/dumps          the daily data dumps
//   * the documentation page is /developers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"mysearch/sgindex"
)

const apiV1Limit = 60 // requests a minute for each address

var (
	apiRLMu sync.Mutex
	apiRL   = map[string][]time.Time{}
)

// apiGate handles CORS and the limit; false means the answer has been sent already.
func apiGate(w http.ResponseWriter, r *http.Request) bool {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Content-Type, Accept, X-Lang, X-API-Key, Authorization")
	h.Set("Access-Control-Expose-Headers", "X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset, Retry-After")
	h.Set("Access-Control-Max-Age", "86400")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, OPTIONS")
		apiErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is supported.")
		return false
	}
	if key := apiKeyOf(r); key != "" { // a key has a limit of its own (10,000 a minute by default) instead of the address's 60
		id, valid := apiKeyLookup(key)
		if !valid {
			apiErr(w, http.StatusUnauthorized, "invalid_key", "The API key is not valid or was revoked.")
			return false
		}
		ok, left, reset := apiKeyCount(id)
		limit := apiKeyDefaultLimit
		h.Set("X-RateLimit-Limit", strconv.Itoa(limit))
		h.Set("X-RateLimit-Remaining", strconv.Itoa(left))
		h.Set("X-RateLimit-Reset", strconv.Itoa(reset))
		if !ok {
			h.Set("Retry-After", strconv.Itoa(reset))
			apiErr(w, http.StatusTooManyRequests, "rate_limited", fmt.Sprintf("This key is limited to %d requests a minute. Try again in %d seconds.", limit, reset))
			return false
		}
		return true
	}
	ip := clientIP(r)
	if ip == "127.0.0.1" || ip == "::1" {
		return true
	}
	now := time.Now()
	apiRLMu.Lock()
	if len(apiRL) > 20000 {
		apiRL = map[string][]time.Time{}
	}
	l := apiRL[ip][:0]
	for _, t := range apiRL[ip] {
		if now.Sub(t) < time.Minute {
			l = append(l, t)
		}
	}
	reset := 60
	if len(l) > 0 {
		reset = max(1, 60-int(now.Sub(l[0]).Seconds()))
	}
	if len(l) >= apiV1Limit {
		apiRL[ip] = l
		apiRLMu.Unlock()
		h.Set("X-RateLimit-Limit", strconv.Itoa(apiV1Limit))
		h.Set("X-RateLimit-Remaining", "0")
		h.Set("X-RateLimit-Reset", strconv.Itoa(reset))
		h.Set("Retry-After", strconv.Itoa(reset))
		apiErr(w, http.StatusTooManyRequests, "rate_limited", fmt.Sprintf("At most %d requests a minute for each address. Try again in %d seconds. For bulk data use the daily dump (https://flowsearch.org/data) or a free API key.", apiV1Limit, reset))
		return false
	}
	l = append(l, now)
	apiRL[ip] = l
	apiRLMu.Unlock()
	h.Set("X-RateLimit-Limit", strconv.Itoa(apiV1Limit))
	h.Set("X-RateLimit-Remaining", strconv.Itoa(apiV1Limit-len(l)))
	h.Set("X-RateLimit-Reset", strconv.Itoa(reset))
	return true
}

func apiErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func apiOut(w http.ResponseWriter, r *http.Request, cache int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if cache > 0 {
		w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(cache))
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if r.URL.Query().Get("pretty") == "1" {
		enc.SetIndent("", "  ")
	}
	enc.Encode(v)
}

func apiInt(r *http.Request, name string, def, lo, hi int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return def
	}
	return min(max(n, lo), hi)
}

var apiHostRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)

type v1Result struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Host        string `json:"host"`
	Description string `json:"description"`
	Snippet     string `json:"snippet"`
	Source      string `json:"source,omitempty"`
	Screenshot  string `json:"screenshot"` // a path on this server (JPEG XL)
}

func apiV1(w http.ResponseWriter, r *http.Request) {
	if !apiGate(w, r) {
		return
	}
	switch strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1"), "/") {
	case "":
		apiOut(w, r, 300, apiIndex())
	case "/openapi.json":
		apiOut(w, r, 300, apiOpenAPI())
	case "/search":
		apiSearchV1(w, r)
	case "/ip":
		apiIPV1(w, r)
	case "/code/search":
		apiCodeSearchV1(w, r)
	case "/suggest":
		apiSuggestV1(w, r)
	case "/spell":
		apiSpellV1(w, r)
	case "/site":
		apiSiteV1(w, r)
	case "/recent":
		items := ix.RecentList()
		n := apiInt(r, "limit", 20, 1, 50)
		if len(items) > n {
			items = items[:n]
		}
		out := make([]map[string]string, 0, len(items))
		for _, it := range items {
			if adultHost(it.Host) || adultText(it.Title) || isPageRemoved(it.URL, it.Title) {
				continue
			}
			out = append(out, map[string]string{"title": it.Title, "host": it.Host, "url": it.URL})
		}
		apiOut(w, r, 5, map[string]any{"results": out})
	case "/stats":
		apiOut(w, r, 30, statsJSON())
	case "/forums/search":
		apiForumsSearchV1(w, r)
	case "/forums":
		s := foSummary()
		apiOut(w, r, 30, map[string]any{"posts": s["total"], "communities": s["communities"], "servers": s["instances"], "language_forum_posts": s["languages"],
			"platforms": map[string]int{"lemmy": s["lemmy"], "discourse": s["discourse"], "flowforum": s["flowforum"]}})
	case "/dumps":
		ms := dumpMetas()
		type d struct {
			File    string    `json:"file"`
			Pages   int       `json:"pages"`
			Bytes   int64     `json:"bytes"`
			SHA256  string    `json:"sha256"`
			Created time.Time `json:"created"`
			URL     string    `json:"url"`
		}
		out := []d{}
		for _, m := range ms {
			out = append(out, d{m.File, m.Pages, m.Bytes, m.SHA256, m.Created, "/data/files/" + m.File})
		}
		latest := ""
		if len(ms) > 0 {
			latest = "/data/latest.jsonl.gz"
		}
		apiOut(w, r, 60, map[string]any{"latest": latest, "dumps": out})
	default:
		apiErr(w, http.StatusNotFound, "not_found", "No such endpoint. GET /api/v1 lists them.")
	}
}

func apiSearchV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		apiErr(w, http.StatusBadRequest, "missing_parameter", "The parameter q (the search) is required.")
		return
	}
	if len(q) > 200 {
		apiErr(w, http.StatusBadRequest, "bad_parameter", "q is at most 200 characters.")
		return
	}
	if site := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("site"))); site != "" {
		if !apiHostRe.MatchString(site) {
			apiErr(w, http.StatusBadRequest, "bad_parameter", "site must be a host name such as example.com.")
			return
		}
		q += " site:" + site
	}
	pg := apiInt(r, "page", 1, 1, 10)
	per := apiInt(r, "per_page", 10, 1, 20)
	de := r.URL.Query().Get("lang") == "de" || r.Header.Get("X-Lang") == "de"
	kind := r.URL.Query().Get("kind") // Jev's label of a page; an unknown one simply finds nothing
	if adultQuery(q) {
		apiOut(w, r, 0, map[string]any{"query": q, "filtered": true, "total": 0, "page": pg, "per_page": per, "pages": 0, "next_page": nil, "took_ms": 0, "results": []v1Result{}})
		return
	}
	a := adultScrub(runWith(q, pg, per, de, kind))
	from := ""
	if r.URL.Query().Get("correct") != "0" && a.DidYouMean != "" {
		if b := adultScrub(runWith(a.DidYouMean, pg, per, de, kind)); (a.Total <= 2 && b.Total > a.Total || b.Total >= a.Total*3 && b.Total > 20) && !adultQuery(a.DidYouMean) {
			from, a = q, b
			a.DidYouMean = ""
		}
	}
	res := make([]v1Result, 0, len(a.Results))
	for _, x := range a.Results {
		res = append(res, v1Result{x.URL, x.Title, x.Host, x.Description, x.Snippet, x.Source, "/shot/" + x.Host + ".jxl"})
	}
	var next any
	if pg < a.Pages {
		next = pg + 1
	}
	out := map[string]any{"query": a.Query, "total": a.Total, "page": a.Page, "per_page": a.PerPage, "pages": a.Pages, "next_page": next, "took_ms": a.TookMs, "results": res}
	if a.JevMs > 0 { // how long Jev took to order the top results, and how many of them it removed as nonsense
		out["jev_ms"] = a.JevMs
	}
	if a.JevCut > 0 {
		out["jev_removed"] = a.JevCut
	}
	if from != "" {
		out["corrected_from"] = from
	}
	if a.DidYouMean != "" {
		out["did_you_mean"] = a.DidYouMean
	}
	if len(a.Related) > 0 {
		out["related"] = a.Related
	}
	if len(a.Narrow) > 0 {
		out["narrow_to_sites"] = a.Narrow
	}
	apiOut(w, r, 30, out)
}

func apiSuggestV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	out := []string{}
	words := strings.Fields(q)
	if len(words) > 0 && len(q) <= 100 && !adultQuery(q) {
		last := strings.ToLower(words[len(words)-1])
		if !strings.HasPrefix(last, "site:") {
			prefix := strings.Join(words[:len(words)-1], " ")
			for _, c := range ix.Suggest(last, apiInt(r, "limit", 8, 1, 20)) {
				if adultText(c) {
					continue
				}
				if prefix != "" {
					c = prefix + " " + c
				}
				out = append(out, c)
			}
		}
	}
	apiOut(w, r, 60, map[string]any{"query": q, "suggestions": out})
}

func apiSpellV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 200 {
		apiErr(w, http.StatusBadRequest, "missing_parameter", "The parameter q (1 to 200 characters) is required.")
		return
	}
	type wd struct {
		Word       string `json:"word"`
		Suggestion string `json:"suggestion,omitempty"`
	}
	var words []wd
	fixed := []string{}
	changed := false
	for _, t := range sgindex.Tokens(q) {
		alt := dictFix(t)
		words = append(words, wd{t, alt})
		if alt != "" {
			fixed, changed = append(fixed, alt), true
		} else {
			fixed = append(fixed, t)
		}
	}
	apiOut(w, r, 300, map[string]any{"query": q, "changed": changed, "corrected": strings.Join(fixed, " "), "words": words})
}

func apiSiteV1(w http.ResponseWriter, r *http.Request) {
	host := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host"))), "www.")
	if !apiHostRe.MatchString(host) {
		apiErr(w, http.StatusBadRequest, "bad_parameter", "The parameter host (a host name such as example.com) is required.")
		return
	}
	if adultHost(host) {
		apiOut(w, r, 300, map[string]any{"host": host, "found": false})
		return
	}
	pages := ix.HostPagesAny(host)
	hosts, all := ix.HostsWithSuffix(host)
	apiOut(w, r, 60, map[string]any{"host": host, "found": pages > 0 || all > 0, "pages": pages, "addresses": hosts, "pages_in_all_addresses": all,
		"screenshot": "/shot/" + host + ".jxl", "search": "/search?q=site:" + host})
}

func apiIndex() map[string]any {
	type ep struct {
		Path        string `json:"path"`
		Description string `json:"description"`
	}
	return map[string]any{
		"name": "Flowsearch API", "version": "1", "documentation": "/developers", "openapi": "/api/v1/openapi.json",
		"limits": map[string]any{"requests_per_minute_per_address": apiV1Limit},
		"endpoints": []ep{
			{"/api/v1/search", "Search the pages. q, page, per_page, lang, site, kind, correct."},
			{"/api/v1/suggest", "Completions of the last word of q."},
			{"/api/v1/spell", "Spelling fixes for the words of q."},
			{"/api/v1/site", "What is known about one site: host."},
			{"/api/v1/recent", "The newest pages. limit."},
			{"/api/v1/stats", "The size of the index."},
			{"/api/v1/forums", "The forum numbers."},
				{"/api/v1/ip", "Where an IPv4 address (or host name) is: country, city, coordinates, network. ip."},
				{"/api/v1/code/search", "Search the source code of popular MIT-licensed repositories. q, page, per_page."},
				{"/api/v1/forums/search", "Search the forum posts. q, page, per_page, sort, community."},
			{"/api/v1/dumps", "The daily data dumps."},
		},
	}
}

func apiOpenAPI() map[string]any {
	str := map[string]any{"type": "string"}
	param := func(name, desc string, schema map[string]any, required bool) map[string]any {
		return map[string]any{"name": name, "in": "query", "description": desc, "required": required, "schema": schema}
	}
	intp := func(def, lo, hi int) map[string]any {
		return map[string]any{"type": "integer", "default": def, "minimum": lo, "maximum": hi}
	}
	op := func(summary string, ps ...map[string]any) map[string]any {
		return map[string]any{"get": map[string]any{"summary": summary, "parameters": ps, "responses": map[string]any{
			"200": map[string]any{"description": "OK"}, "400": map[string]any{"description": "A parameter is missing or wrong"}, "429": map[string]any{"description": "Too many requests"}}}}
	}
	return map[string]any{
		"openapi": "3.0.3",
		"info":    map[string]any{"title": "Flowsearch API", "version": "1", "description": "Search, suggestions, spelling, site facts, statistics and data dumps. An API key is required (free from https://flowsearch.org/account): at most 10,000 requests a minute for each key."},
		"servers": []map[string]string{{"url": "/"}},
		"security": []map[string][]string{{"ApiKey": {}}},
		"components": map[string]any{"securitySchemes": map[string]any{
			"ApiKey": map[string]any{"type": "apiKey", "in": "header", "name": "X-API-Key", "description": "Required. Free from https://flowsearch.org/account; without it a captcha is shown. 10,000 requests a minute."},
		}},
		"paths": map[string]any{
			"/api/v1/search": op("Search the pages",
				param("q", "The search (at most 200 characters).", str, true),
				param("page", "Page of results, 1 to 10.", intp(1, 1, 10), false),
				param("per_page", "Results on a page, 1 to 20.", intp(10, 1, 20), false),
				param("lang", "de searches the German pages.", map[string]any{"type": "string", "enum": []string{"en", "de"}}, false),
				param("site", "Only this site, such as example.com.", str, false),
				param("kind", "Only pages of one kind.", str, false),
				param("correct", "0 turns off the automatic spelling fix.", map[string]any{"type": "string", "enum": []string{"0", "1"}}, false)),
			"/api/v1/suggest": op("Completions of the last word", param("q", "The words typed so far.", str, true), param("limit", "How many, 1 to 20.", intp(8, 1, 20), false)),
			"/api/v1/spell":   op("Spelling fixes", param("q", "The words to check.", str, true)),
			"/api/v1/site":    op("Facts about one site", param("host", "The host name, such as example.com.", str, true)),
			"/api/v1/recent":  op("The newest pages", param("limit", "How many, 1 to 50.", intp(20, 1, 50), false)),
			"/api/v1/stats":   op("The size of the index"),
			"/api/v1/forums":  op("The forum numbers"),
				"/api/v1/ip":      op("Where an IP address is", param("ip", "An IPv4 address or a host name. Without it, the address of the caller.", str, false)),
				"/api/v1/forums/search": op("Search the forum posts",
					param("q", "The search (at most 200 characters).", str, true),
					param("page", "Page of results, 1 to 10.", intp(1, 1, 10), false),
					param("per_page", "Results on a page, 1 to 20.", intp(10, 1, 20), false),
					param("sort", "The order of the posts.", map[string]any{"type": "string", "enum": []string{"best", "new", "top", "comments"}}, false),
					param("community", "Only posts of one community.", str, false)),
			"/api/v1/dumps":   op("The daily data dumps"),		},
	}
}

func init() {
	http.HandleFunc("/api/v1", apiV1)
	http.HandleFunc("/api/v1/", apiV1)
}
