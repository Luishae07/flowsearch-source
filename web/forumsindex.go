package main

// The index of the Forums tab. The posts file (lemmy-posts.jsonl) holds the posts with their top comments; it is far too big to keep in
// memory for hundreds of thousands of posts, and too slow to scan for every search. So the index keeps only:
//   - where each post sits in the file (offset, length) and its score, comment count, date and community,
//   - for every word the list of posts that contain it (anywhere), and a second list for the posts with the word in the title.
// A search finds the posts that contain its words from these lists, picks the best few hundred with a cheap score and reads only those
// from the file; the careful scoring (forumsSearch) then works on that small set. The file only grows, so the index follows it.

import (
	"bufio"
	"encoding/json"
	"hash/fnv"
	"io"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"
)

type fIndex struct {
	mu         sync.RWMutex
	off        int64
	offs       []int64
	lens       []uint32
	score      []int32
	comments   []int32
	pub        []int64
	comm       []uint32
	alive      []bool
	commNames  []string
	commID     map[string]uint32
	servers    map[string]bool
	post       map[string][]uint32 // word -> posts that have it anywhere (only the newest posts: the others are in wf)
	title      map[string][]uint32 // word -> posts that have it in the title (the same)
	wfs        []*wordFile         // the word lists of the older posts, in files: a big base file, then small ones for the posts that came after it (forumwords.go)
	urlSeen    map[uint64]uint32
	cmu        sync.Mutex        // one compaction at a time (the load and the snapshot loop both can start one)
	pendingOld []string          // word files that a compaction during the load merged away: removed when a saved copy that does not name them is written
	n          int               // posts that count
	plat       []uint8           // the platform of each post: 0 Lemmy, 1 Discourse, 2 Flowforum
	platN      [3]int            // posts that count, for each platform
	instID     map[string]uint32 // forum site -> number
	instNames  []string
	instOf     []uint32 // the forum site of each post
	instN      []int    // posts that count, for each forum site
}

type instCount struct {
	H string `json:"h"`
	N int    `json:"n"`
}

// topInstances: the forum sites with the most posts.
func (x *fIndex) topInstances(n int) []instCount {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := make([]instCount, 0, len(x.instNames))
	for i, h := range x.instNames {
		if x.instN[i] > 0 {
			out = append(out, instCount{h, x.instN[i]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].N > out[j].N })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func platCode(p string) uint8 {
	switch p {
	case "discourse":
		return 1
	case "flowforum":
		return 2
	}
	return 0
}

// platformCounts: how many posts the Forums tab holds from each kind of forum.
func (x *fIndex) platformCounts() map[string]int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return map[string]int{"lemmy": x.platN[0], "discourse": x.platN[1], "flowforum": x.platN[2]}
}

// languageCounts: posts of each programming language (Python, Rust, Go, ...), from the language forums.
func (x *fIndex) languageCounts() map[string]int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := map[string]int{}
	for i, h := range x.instNames {
		if x.instN[i] > 0 && isLangHost(h) {
			out[langName(h)] += x.instN[i]
		}
	}
	return out
}

// languagePosts: how many posts the Python / programming language forums (forums-languages.txt) hold.
func (x *fIndex) languagePosts() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	n := 0
	for i, h := range x.instNames {
		if x.instN[i] > 0 && isLangHost(h) {
			n += x.instN[i]
		}
	}
	return n
}

var (
	forumIdx     *fIndex
	forumIdxOnce sync.Once
)

func forumIndex() *fIndex {
	forumIdxOnce.Do(func() {
		// a saved copy of the index (forumsnap.go) is loaded when there is one; then only what the posts file got after it is read.
		// The garbage collector is switched off meanwhile: it would scan the growing maps again and again, and most of the time went there.
		if _, err := os.Stat(forumSnapFile); err == nil { // (only for the copy: reading the whole posts file with the collector off would use far too much memory)
			old := debug.SetGCPercent(-1)
			defer func() { debug.SetGCPercent(old); debug.FreeOSMemory() }()
		}
		snap, haveCopy := loadForumSnap()
		if haveCopy {
			forumIdx = snap
		} else {
			forumIdx = &fIndex{instID: map[string]uint32{}, commID: map[string]uint32{}, servers: map[string]bool{}, post: map[string][]uint32{}, title: map[string][]uint32{}, urlSeen: map[uint64]uint32{}}
		}
		copyOff := forumIdx.off // how far the saved copy reaches (before the posts that came after it are read)
		forumIdx.update()
		forumReady.Store(true)
		go snapLoop(forumIdx, haveCopy, copyOff)
		go func() {
			for {
				time.Sleep(5 * time.Second)
				forumIdx.update()
			}
		}()
	})
	return forumIdx
}

func uniqWords(texts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range texts {
		for _, w := range tabTerms(t) {
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// update reads the part of the file that is new since the last time.
func (x *fIndex) update() {
	f, err := os.Open(lemmyPostsFile)
	if err != nil {
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	x.mu.RLock()
	off := x.off
	x.mu.RUnlock()
	if st.Size() == off {
		return
	}
	if st.Size() < off { // the file was replaced: start again
		x.mu.Lock()
		x.off, x.offs, x.lens, x.score, x.comments, x.pub, x.comm, x.alive, x.commNames, x.n = 0, nil, nil, nil, nil, nil, nil, nil, nil, 0
		x.commID, x.servers, x.post, x.title, x.urlSeen = map[string]uint32{}, map[string]bool{}, map[string][]uint32{}, map[string][]uint32{}, map[uint64]uint32{}
		x.mu.Unlock()
		x.mu.Lock()
		for _, w := range x.wfs {
			w.close()
			os.Remove(w.path)
		}
		x.wfs = nil
		x.plat, x.platN = nil, [3]int{}
		x.instID, x.instNames, x.instOf, x.instN = map[string]uint32{}, nil, nil, nil
		x.mu.Unlock()
		off = 0
	}
	f.Seek(off, 0)
	rd := bufio.NewReaderSize(f, 1<<20)
	pos := off
	// A start has millions of posts to read (everything after the saved copy), and one core did all the work: the JSON, the words, the maps. Now a batch
	// of lines is read, the JSON and the words of the batch are made on all cores, and the posts are added in the order of the file (the ids follow it).
	type job struct {
		line   []byte
		start  int64
		p      lemmyPost
		ok     bool
		tw, pw []string
	}
	workers := runtime.NumCPU()
	for {
		batch := make([]*job, 0, 1024)
		eof := false
		for len(batch) < 1024 {
			line, err := rd.ReadBytes('\n')
			if err == io.EOF || len(line) == 0 || line[len(line)-1] != '\n' {
				eof = true // a line the crawler is still writing is read next time
				break
			}
			batch = append(batch, &job{line: line, start: pos})
			pos += int64(len(line))
		}
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := w; i < len(batch); i += workers {
					j := batch[i]
					if json.Unmarshal(j.line, &j.p) != nil || j.p.U == "" || (len(j.p.Top) == 0 && j.p.Platform != "flowforum") { // the Forums tab shows posts with a comments dropdown; our own forum's posts show from the start
						continue
					}
					j.tw, j.pw = postWords(j.p)
					j.ok = true
				}
			}(w)
		}
		wg.Wait()
		for _, j := range batch {
			if !j.ok {
				continue
			}
			p := j.p
			if adultText(p.T) || adultText(p.Community) || adultText(p.Name) || nsfwSlugAt(p.Community, p.Instance) || nsfwSlugAt(p.Name, p.Instance) || adultHost(p.Instance) {
				continue
			}
			x.mu.Lock()
			x.addWords(p, j.start, uint32(len(j.line)), j.tw, j.pw)
			x.mu.Unlock()
		}
		// A long read (a saved copy that is old, or none) puts the words of millions of posts into the maps: 5 GB, and the collector ran flat out at the
		// memory limit. So after every 400,000 posts the words go into a word file (compact), as they do later for 150,000.
		x.mu.RLock()
		behind := len(x.offs) - x.wfCut()
		x.mu.RUnlock()
		if behind > 400000 {
			if old, err := x.compact(); err != nil {
				log.Printf("forums: writing a word file during the load failed: %v", err)
			} else {
				x.mu.Lock()
				x.pendingOld = append(x.pendingOld, old...)
				x.mu.Unlock()
				log.Printf("forums: a word file written during the load")
			}
		}
		if eof {
			break
		}
	}
	x.mu.Lock()
	x.off = pos
	x.mu.Unlock()
}

// postWords: the words of the title, and the words of the title, community, name, text and top comments of a post (each word once).
func postWords(p lemmyPost) (tw, pw []string) {
	tw = uniqWords(p.T)
	var parts []string
	parts = append(parts, p.T, p.Community, p.Name, clip(p.Body, 600))
	for _, c := range p.Top {
		parts = append(parts, clip(c.T, 400))
	}
	return tw, uniqWords(parts...)
}

func (x *fIndex) add(p lemmyPost, off int64, ln uint32) {
	tw, pw := postWords(p)
	x.addWords(p, off, ln, tw, pw)
}

// addWords adds a post whose words are already made (postWords); the caller holds x.mu.
func (x *fIndex) addWords(p lemmyPost, off int64, ln uint32, tw, pw []string) {
	h := fnv.New64a()
	h.Write([]byte(p.U))
	key := h.Sum64()
	if old, ok := x.urlSeen[key]; ok && x.alive[old] { // the same post again (a re-read): the newer line wins
		x.alive[old] = false
		x.n--
		x.platN[x.plat[old]]--
		x.instN[x.instOf[old]]--
	}
	id := uint32(len(x.offs))
	x.urlSeen[key] = id
	cid, ok := x.commID[p.Community]
	if !ok {
		cid = uint32(len(x.commNames))
		x.commNames = append(x.commNames, p.Community)
		x.commID[strings.Clone(p.Community)] = cid
	}
	pubT := int64(0)
	if t, err := time.Parse(time.RFC3339, p.Published); err == nil {
		pubT = t.Unix()
	} else if len(p.Published) >= 19 {
		if t, err := time.Parse("2006-01-02T15:04:05", p.Published[:19]); err == nil {
			pubT = t.Unix()
		}
	}
	x.offs = append(x.offs, off)
	x.lens = append(x.lens, ln)
	x.score = append(x.score, int32(p.Score))
	x.comments = append(x.comments, int32(p.Comments))
	x.pub = append(x.pub, pubT)
	x.comm = append(x.comm, cid)
	x.alive = append(x.alive, true)
	x.servers[p.Instance] = true
	x.n++
	pc := platCode(p.Platform)
	x.plat = append(x.plat, pc)
	x.platN[pc]++
	iid, seenInst := x.instID[p.Instance]
	if !seenInst {
		iid = uint32(len(x.instNames))
		name := strings.Clone(p.Instance)
		x.instNames = append(x.instNames, name)
		x.instN = append(x.instN, 0)
		x.instID[name] = iid
	}
	x.instOf = append(x.instOf, iid)
	x.instN[iid]++
	for _, w := range tw {
		x.title[x.own(x.title, w)] = append(x.title[w], id)
	}
	for _, w := range pw {
		x.post[x.own(x.post, w)] = append(x.post[w], id)
	}
}

// own: the word as a key that does not keep the text it was cut from alive.
func (x *fIndex) own(m map[string][]uint32, w string) string {
	if _, ok := m[w]; ok {
		return w
	}
	return strings.Clone(w)
}

func (x *fIndex) count() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.n
}

// expand: the words of the index that count as a match for a search word (the same rule as wordMatches).
func (x *fIndex) expand(m map[string][]uint32, t string) []string {
	var out []string
	for _, c := range []string{t, t + "s", t + "es"} {
		if _, ok := m[c]; ok {
			out = append(out, c)
		}
	}
	if len(t) >= 4 {
		if strings.HasSuffix(t, "s") {
			if _, ok := m[strings.TrimSuffix(t, "s")]; ok {
				out = append(out, strings.TrimSuffix(t, "s"))
			}
		}
		for w := range m {
			if len(w) > len(t) && strings.HasPrefix(w, t) && w != t+"s" && w != t+"es" {
				out = append(out, w)
			}
		}
	}
	return out
}

func inList(l []uint32, id uint32) bool {
	i := sort.Search(len(l), func(i int) bool { return l[i] >= id })
	return i < len(l) && l[i] == id
}

type fSearch struct {
	Posts      []lemmyPost
	Total      int            // posts that match
	CommCounts map[string]int // matching posts per community
	DF         map[string]int // posts with each word
}

// search: the posts that have at least `need` of the words, the best `limit` of them by mode ("" = cheap match score, "new", "top", "comments").
func (x *fIndex) search(terms []string, need int, mode, comm string, limit int) fSearch {
	x.mu.RLock()
	defer x.mu.RUnlock()
	res := fSearch{CommCounts: map[string]int{}, DF: map[string]int{}}
	if len(terms) == 0 {
		return res
	}
	type tl struct {
		t     string
		lists [][]uint32
		tlist [][]uint32
		size  int
	}
	var ts []tl
	for _, t := range terms {
		e := tl{t: t}
		e.lists = x.gather(0, x.post, t)
		for _, l := range e.lists {
			e.size += len(l)
		}
		e.tlist = x.gather(1, x.title, t)
		res.DF[t] = min(e.size, x.n)
		ts = append(ts, e)
	}
	// very common words ("how", "to", "not") would put millions of posts into the pool and make the search take many seconds:
	// with other words present they are left out of the pool search (the careful scoring afterwards still looks at every word)
	if len(ts) > 2 {
		sort.Slice(ts, func(a, b int) bool { return ts[a].size < ts[b].size })
		keep := 2 // the two rarest words always stay
		for keep < len(ts) && ts[keep].size <= x.n/200 {
			keep++
		}
		ts = ts[:keep]
		need = min(need, len(ts))
	}
	// the pool: every post that has one of the rarest (len-need+1) words; a post that has `need` words must have at least one of them
	order := make([]int, len(ts))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return ts[order[a]].size < ts[order[b]].size })
	pool := map[uint32]bool{}
	for _, oi := range order[:len(ts)-need+1] {
		for _, l := range ts[oi].lists {
			for _, id := range l {
				pool[id] = true
			}
		}
	}
	type cand struct {
		id uint32
		sc float64
	}
	var cs []cand
	for id := range pool {
		if !x.alive[id] {
			continue
		}
		if comm != "" && x.commNames[x.comm[id]] != comm {
			continue
		}
		matched, sc := 0, 0.0
		for _, e := range ts {
			got := false
			for _, l := range e.lists {
				if inList(l, id) {
					got = true
					break
				}
			}
			if !got {
				continue
			}
			matched++
			w := 1.0
			for _, l := range e.tlist {
				if inList(l, id) {
					w = 5 // the word is in the title
					break
				}
			}
			df := float64(e.size)
			sc += w * (1 + 1/(1+df/50))
		}
		if matched < need {
			continue
		}
		res.Total++
		res.CommCounts[x.commNames[x.comm[id]]]++
		cs = append(cs, cand{id, sc})
	}
	key := func(c cand) float64 {
		switch mode {
		case "new":
			return float64(x.pub[c.id])
		case "top":
			return float64(x.score[c.id])
		case "comments":
			return float64(x.comments[c.id])
		}
		return c.sc*1000 + float64(x.pub[c.id])/1e10 // a tie goes to the newer post
	}
	sort.Slice(cs, func(i, j int) bool { return key(cs[i]) > key(cs[j]) })
	if len(cs) > limit {
		cs = cs[:limit]
	}
	f, err := os.Open(lemmyPostsFile)
	if err != nil {
		return res
	}
	defer f.Close()
	for _, c := range cs {
		buf := make([]byte, x.lens[c.id])
		if _, err := f.ReadAt(buf, x.offs[c.id]); err != nil {
			continue
		}
		var p lemmyPost
		if json.Unmarshal(buf, &p) == nil && !strings.Contains(p.U, ".workers.dev/p/") && !forumBlocked(p.Instance) { // posts of the old Flowforum Worker (gone; the forum moved to /forum) are not shown
			res.Posts = append(res.Posts, p)
		}
	}
	return res
}

// stats for the Live page
func (x *fIndex) stats() (posts, communities, servers int, top []struct {
	C string
	N int
}) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	counts := map[uint32]int{}
	for id, a := range x.alive {
		if a {
			counts[x.comm[id]]++
		}
	}
	for c, n := range counts {
		top = append(top, struct {
			C string
			N int
		}{x.commNames[c], n})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].N > top[j].N || (top[i].N == top[j].N && top[i].C < top[j].C) })
	if len(top) > 25 {
		top = top[:25]
	}
	return x.n, len(counts), len(x.servers), top
}
