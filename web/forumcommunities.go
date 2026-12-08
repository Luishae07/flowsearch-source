package main

// /communities: the community finder, built on the forum index that already exists (forumsindex.go). Search for a topic and get the communities whose
// posts match it most: the server, the platform, how many posts the community has, when it was last active, and its best matching threads.
// A search asks the index for the posts that match (the same call as the Forums tab), counts them per community, and reads the size and last activity of
// those few communities from the index arrays. Nothing is built or stored.

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type commStat struct {
	posts int
	last  int64
	inst  map[uint32]int
	plat  map[uint8]int
}

// commStats: for the given communities, how many posts they have, the time of the newest, and which forum sites and platforms they are on
func (x *fIndex) commStats(ids map[uint32]bool) map[uint32]*commStat {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := make(map[uint32]*commStat, len(ids))
	for id := range ids {
		out[id] = &commStat{inst: map[uint32]int{}, plat: map[uint8]int{}}
	}
	for i, c := range x.comm {
		s := out[c]
		if s == nil || !x.alive[i] {
			continue
		}
		s.posts++
		if x.pub[i] > s.last {
			s.last = x.pub[i]
		}
		s.inst[x.instOf[i]]++
		s.plat[x.plat[i]]++
	}
	return out
}

// commBiggest: the communities with the most posts (kept for a minute)
var (
	cbMu   sync.Mutex
	cbAt   time.Time
	cbList []uint32
)

func (x *fIndex) biggestComms(n int) []uint32 {
	cbMu.Lock()
	defer cbMu.Unlock()
	if time.Since(cbAt) < time.Minute && len(cbList) >= n {
		return cbList[:n]
	}
	x.mu.RLock()
	cnt := make([]int, len(x.commNames))
	for i, c := range x.comm {
		if x.alive[i] && int(c) < len(cnt) {
			cnt[c]++
		}
	}
	x.mu.RUnlock()
	ids := make([]uint32, len(cnt))
	for i := range ids {
		ids[i] = uint32(i)
	}
	sort.Slice(ids, func(a, b int) bool { return cnt[ids[a]] > cnt[ids[b]] })
	cbList, cbAt = ids[:min(200, len(ids))], time.Now()
	return cbList[:min(n, len(cbList))]
}

func agoShort(t int64) string {
	if t <= 0 {
		return "unknown"
	}
	d := time.Since(time.Unix(t, 0))
	switch {
	case d < time.Hour:
		return "just now"
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	case d < 90*24*time.Hour:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	}
	return fmt.Sprintf("%d months ago", int(d.Hours()/24/30))
}

const communitiesCSS = `<style>
.cf{max-width:860px;margin:0 auto;padding:6px 4px 50px}
.cf h1{margin:0 0 6px;font-size:clamp(28px,4vw,40px);letter-spacing:-.04em}
.cf .lead{opacity:.75;margin:0 0 18px}
.cf form{display:flex;gap:8px;margin:0 0 20px}
.cf input[type=text]{flex:1;min-width:0;padding:12px 16px;border:1px solid rgba(127,127,127,.4);border-radius:999px;background:transparent;color:inherit;font:inherit;font-size:16px}
.cf button{padding:0 22px;border:0;border-radius:999px;background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);font:inherit;font-weight:700;cursor:pointer}
.cf .c{padding:16px 18px;border:1px solid rgba(127,127,127,.28);border-radius:16px;margin:0 0 12px}
.cf .c h3{margin:0 0 3px;font-size:18px}
.cf .c h3 a{text-decoration:none}
.cf .m{opacity:.7;font-size:13.5px;margin:0 0 8px}
.cf .tag{display:inline-block;padding:1px 9px;border-radius:999px;background:rgba(127,127,127,.18);font-size:12px;margin-right:6px}
.cf ul{margin:6px 0 0;padding-left:18px;font-size:14.5px;line-height:1.5}
.cf li a{text-decoration:none}
.cf .note{opacity:.7;font-size:13.5px}
</style>`

var platName = []string{"lemmy", "discourse", "flowforum"}

func communitiesPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	var b strings.Builder
	b.WriteString(communitiesCSS + `<div class=cf><h1>Find communities</h1><p class=lead>Search for a topic and see the forum communities that talk about it most: where they are, how big they are and how active, with their best threads.</p>`)
	b.WriteString(`<form action=/communities method=get role=search><input type=text name=q value="` + html.EscapeString(q) + `" placeholder="home server, rust beginners, photography ..." aria-label="Topic" autofocus><button>Find</button></form>`)
	if adultQuery(q) {
		b.WriteString(`<p class=note>No community matches that.</p></div>`)
		fmt.Fprint(w, page("Find communities - Flowsearch", q, b.String()))
		return
	}
	x := forumIndex()
	terms := tabTerms(q)
	type cand struct {
		id      uint32
		matches int
		byName  bool
		posts   []lemmyPost
	}
	var cands []cand
	if len(terms) == 0 {
		for _, id := range x.biggestComms(24) {
			cands = append(cands, cand{id: id})
		}
		b.WriteString(`<p class=note>The biggest communities. Type a topic above to find the ones about it.</p>`)
	} else {
		need := len(terms)
		if len(terms) >= 4 {
			need = (len(terms) + 1) / 2
		}
		res := x.search(terms, need, "", "", 400) // the same call as the Forums tab
		byID := map[uint32]*cand{}
		x.mu.RLock()
		for name, n := range res.CommCounts {
			if id, ok := x.commID[name]; ok {
				byID[id] = &cand{id: id, matches: n}
			}
		}
		for id, name := range x.commNames { // a community whose own name has the words
			ln := strings.ToLower(name)
			hit := true
			for _, t := range terms {
				if !strings.Contains(ln, t) {
					hit = false
				}
			}
			if hit {
				if c := byID[uint32(id)]; c != nil {
					c.byName = true
				} else {
					byID[uint32(id)] = &cand{id: uint32(id), byName: true}
				}
			}
		}
		for _, c := range byID {
			for _, p := range res.Posts {
				if c.id == x.commID[p.Community] {
					c.posts = append(c.posts, p)
				}
			}
			cands = append(cands, *c)
		}
		x.mu.RUnlock()
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].byName != cands[j].byName {
				return cands[i].byName
			}
			return cands[i].matches > cands[j].matches
		})
		if len(cands) > 24 {
			cands = cands[:24]
		}
		if len(cands) == 0 {
			b.WriteString(`<p class=note>No community matches that. Try a shorter or more general topic.</p>`)
		}
	}
	ids := map[uint32]bool{}
	for _, c := range cands {
		ids[c.id] = true
	}
	stats := x.commStats(ids)
	x.mu.RLock()
	names := x.commNames
	instNames := x.instNames
	x.mu.RUnlock()
	for _, c := range cands {
		s := stats[c.id]
		if s == nil || s.posts == 0 {
			continue
		}
		name := names[c.id]
		bestInst, bestN := uint32(0), -1
		for i, n := range s.inst {
			if n > bestN {
				bestInst, bestN = i, n
			}
		}
		bestPlat, bestPN := uint8(0), -1
		for p, n := range s.plat {
			if n > bestPN {
				bestPlat, bestPN = p, n
			}
		}
		inst := ""
		if int(bestInst) < len(instNames) {
			inst = instNames[bestInst]
		}
		link := "/search?tab=forums&c=" + url.QueryEscape(name) + "&q=" + url.QueryEscape(commFirst(q, strings.TrimPrefix(name, "c/")))
		b.WriteString(`<div class=c><h3><a href="` + html.EscapeString(link) + `">` + html.EscapeString(name) + `</a></h3><p class=m><span class=tag>` + platName[min(int(bestPlat), 2)] + `</span>` + html.EscapeString(inst) + ` · ` + commas(s.posts) + ` posts`)
		if c.matches > 0 {
			b.WriteString(` · ` + commas(c.matches) + ` match your words`)
		}
		b.WriteString(` · last post ` + agoShort(s.last) + `</p>`)
		sort.SliceStable(c.posts, func(i, j int) bool { return c.posts[i].Score > c.posts[j].Score })
		if len(c.posts) > 0 {
			b.WriteString(`<ul>`)
			for i, p := range c.posts {
				if i >= 3 {
					break
				}
				b.WriteString(`<li><a href="` + html.EscapeString(p.U) + `" rel="noopener noreferrer">` + html.EscapeString(clip(p.T, 120)) + `</a></li>`)
			}
			b.WriteString(`</ul>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	fmt.Fprint(w, page("Find communities - Flowsearch", q, b.String()))
}

func commFirst(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func init() { http.HandleFunc("/communities", communitiesPage) }
