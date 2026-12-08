package main

// The Code tab: search the source code of MIT-licensed GitHub repositories (collected by cmd/codeindex, files in /media/data/mysearch/code/).
// Only code files are in it. There is NO index and nothing is kept in memory between searches: every search reads the stored code straight from
// the disk, like grep, with all CPU cores, the most-starred repositories first, and stops when it has enough results or after 6 seconds
// (then the page says the result is partial).
//   code.dat     the unique file contents one after the other        docs.bin   per content: offset uint64, length uint32
//   files.jsonl  one line per file {"r":repo,"p":path,"o":offset,...}   repos.jsonl  one line per repository
//   /search?q=...&tab=code        in the query: lang:go  repo:owner/name  path:text  re:regular-expression  (the rest is the text)
//   /api/v1/code/search?q=...     the same as JSON
// A search with a capital letter in it is case sensitive; without one it is not (like "smart case" in ripgrep).
// MIT requires the copyright notice and the licence to stay with the code: every result names its repository, links to the licence and to the file.

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"regexp/syntax"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var codeDir = fsData + "/code"

type codeRepo struct {
	Name   string `json:"name"`
	Stars  int    `json:"stars"`
	Lang   string `json:"lang"`
	Branch string `json:"branch"`
	Desc   string `json:"desc"`
}

type codeFile struct {
	repo string
	path string
}

type codeHit struct {
	doc   uint32
	lines []codeLine
	files []codeFile
	stars int
}

type codeLine struct {
	n    int
	text string
	from int
	to   int
}

type codeQuery struct {
	lang, repo, path string
	re               *regexp.Regexp
	lit              []byte // the text to find (lower case when fold is true)
	fold             bool   // not case sensitive
	prefilter        bool   // a regular expression whose plain text is checked first
}

func parseCodeQuery(q string) (codeQuery, error) {
	var cq codeQuery
	var rest []string
	for _, w := range strings.Fields(q) {
		lw := strings.ToLower(w)
		switch {
		case strings.HasPrefix(lw, "lang:"):
			cq.lang = strings.TrimPrefix(lw, "lang:")
		case strings.HasPrefix(lw, "repo:"):
			cq.repo = strings.TrimPrefix(lw, "repo:")
		case strings.HasPrefix(lw, "path:"):
			cq.path = strings.TrimPrefix(lw, "path:")
		default:
			rest = append(rest, w)
		}
	}
	text := strings.Join(rest, " ")
	cq.fold = text == strings.ToLower(text)
	if strings.HasPrefix(text, "re:") {
		expr := strings.TrimPrefix(text, "re:")
		cq.fold = expr == strings.ToLower(expr)
		pat := expr
		if cq.fold {
			pat = "(?i)" + expr
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return cq, fmt.Errorf("that regular expression is not valid: %v", err)
		}
		cq.re = re
		if sx, err := syntax.Parse(pat, syntax.Perl); err == nil && cq.fold {
			if lit := longestLiteral(sx); len(lit) >= 3 {
				cq.lit, cq.prefilter = []byte(lit), true
			}
		}
		return cq, nil
	}
	if len(text) < 3 {
		return cq, fmt.Errorf("type at least 3 characters")
	}
	if cq.fold {
		cq.lit = []byte(text)
	} else {
		cq.lit = []byte(text)
	}
	return cq, nil
}

// longestLiteral: the longest piece of plain text that every match of a regular expression must contain (lower-cased)
func longestLiteral(re *syntax.Regexp) string {
	best := ""
	var walk func(r *syntax.Regexp)
	walk = func(r *syntax.Regexp) {
		switch r.Op {
		case syntax.OpLiteral:
			s := strings.ToLower(string(r.Rune))
			if len(s) > len(best) {
				best = s
			}
		case syntax.OpConcat, syntax.OpCapture, syntax.OpPlus:
			for _, s := range r.Sub {
				walk(s)
			}
		}
	}
	walk(re.Simplify())
	return best
}

var lowerTab = func() [256]byte {
	var t [256]byte
	for i := range t {
		c := byte(i)
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		t[i] = c
	}
	return t
}()

func lowerInto(dst, src []byte) []byte {
	if cap(dst) < len(src) {
		dst = make([]byte, len(src))
	}
	dst = dst[:len(src)]
	i := 0
	// eight bytes at a time: the capital ASCII letters get the bit 0x20 set, every other byte stays as it is
	for ; i+8 <= len(src); i += 8 {
		w := binary.LittleEndian.Uint64(src[i:])
		h := w & 0x7f7f7f7f7f7f7f7f
		upper := ^w & ((h + 0x3f3f3f3f3f3f3f3f) ^ (h + 0x2525252525252525)) & 0x8080808080808080
		binary.LittleEndian.PutUint64(dst[i:], w|(upper>>2))
	}
	for ; i < len(src); i++ {
		dst[i] = lowerTab[src[i]]
	}
	return dst
}

func lowerASCII(b []byte) []byte { return lowerInto(nil, b) }

var codeLang = map[string][]string{
	"go": {".go"}, "rust": {".rs"}, "python": {".py", ".pyi"}, "py": {".py", ".pyi"}, "js": {".js", ".mjs", ".cjs", ".jsx"}, "javascript": {".js", ".mjs", ".cjs", ".jsx"},
	"ts": {".ts", ".tsx"}, "typescript": {".ts", ".tsx"}, "java": {".java"}, "kotlin": {".kt", ".kts"}, "swift": {".swift"}, "c": {".c", ".h"}, "cpp": {".cpp", ".cc", ".cxx", ".hpp", ".hh"},
	"c++": {".cpp", ".cc", ".cxx", ".hpp", ".hh"}, "csharp": {".cs"}, "cs": {".cs"}, "ruby": {".rb"}, "php": {".php"}, "lua": {".lua"}, "shell": {".sh", ".bash", ".zsh"}, "sh": {".sh", ".bash", ".zsh"},
	"sql": {".sql"}, "html": {".html", ".htm"}, "css": {".css", ".scss", ".sass", ".less"}, "zig": {".zig"}, "dart": {".dart"}, "scala": {".scala"}, "haskell": {".hs"}, "elixir": {".ex", ".exs"},
}

// matchLines: the first lines of a file that match (at most 4)
func matchLines(buf []byte, cq codeQuery) []codeLine {
	var out []codeLine
	n := 0
	for len(buf) > 0 {
		i := bytes.IndexByte(buf, '\n')
		var line []byte
		if i < 0 {
			line, buf = buf, nil
		} else {
			line, buf = buf[:i], buf[i+1:]
		}
		n++
		var from, to int
		switch {
		case cq.re != nil:
			loc := cq.re.FindIndex(line)
			if loc == nil {
				continue
			}
			from, to = loc[0], loc[1]
		case cq.fold:
			p := bytes.Index(lowerASCII(line), cq.lit)
			if p < 0 {
				continue
			}
			from, to = p, p+len(cq.lit)
		default:
			p := bytes.Index(line, cq.lit)
			if p < 0 {
				continue
			}
			from, to = p, p+len(cq.lit)
		}
		t := string(line)
		if len(t) > 240 { // a long line: only the part around the match
			a := max(0, from-90)
			b := min(len(t), to+120)
			t, from, to = t[a:b], from-a, to-a
		}
		out = append(out, codeLine{n: n, text: t, from: from, to: to})
		if len(out) >= 4 {
			break
		}
	}
	return out
}

// has: does this file content match (a quick yes or no; low is the lower-case copy of buf when the search is not case sensitive)
func (cq codeQuery) has(buf, low []byte) bool {
	switch {
	case cq.re != nil && cq.prefilter:
		return bytes.Contains(low, cq.lit) && cq.re.Match(buf)
	case cq.re != nil:
		return cq.re.Match(buf)
	case cq.fold:
		return bytes.Contains(low, cq.lit)
	default:
		return bytes.Contains(buf, cq.lit)
	}
}

type codeDoc struct {
	off uint64
	n   uint32
}

// scan reads the stored code in chunks of about 16 MB, several at the same time, in the order it was stored (most-starred repositories first), and
// returns the documents that match, in that order. It stops when `want` matching documents are in the finished first part, or at the deadline.
func scanCode(cq codeQuery, want int, deadline time.Time) ([]codeHit, bool, error) {
	db, err := os.ReadFile(codeDir + "/docs.bin")
	if err != nil {
		return nil, false, fmt.Errorf("there is no code yet")
	}
	n := len(db) / 12
	docs := make([]codeDoc, n)
	for i := range docs {
		docs[i] = codeDoc{binary.LittleEndian.Uint64(db[i*12:]), binary.LittleEndian.Uint32(db[i*12+8:])}
	}
	db = nil
	f, err := os.Open(codeDir + "/code.dat")
	if err != nil {
		return nil, false, fmt.Errorf("there is no code yet")
	}
	defer f.Close()
	// chunks of documents
	type chunk struct{ from, to int }
	var chunks []chunk
	start, size := 0, uint64(0)
	for i, d := range docs {
		size += uint64(d.n)
		if size >= 16<<20 {
			chunks = append(chunks, chunk{start, i + 1})
			start, size = i+1, 0
		}
	}
	if start < n {
		chunks = append(chunks, chunk{start, n})
	}
	res := make([][]codeHit, len(chunks))
	done := make([]bool, len(chunks))
	var mu sync.Mutex
	next := 0
	var stop atomic.Bool
	var cut atomic.Bool
	workers := min(runtime.NumCPU(), 8)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var buf, low []byte
			for !stop.Load() {
				mu.Lock()
				i := next
				next++
				mu.Unlock()
				if i >= len(chunks) {
					return
				}
				if time.Now().After(deadline) {
					cut.Store(true)
					stop.Store(true)
					return
				}
				c := chunks[i]
				first, last := docs[c.from], docs[c.to-1]
				total := int(last.off + uint64(last.n) - first.off)
				if cap(buf) < total {
					buf = make([]byte, total)
				}
				buf = buf[:total]
				if _, err := f.ReadAt(buf, int64(first.off)); err != nil {
					mu.Lock()
					done[i] = true
					mu.Unlock()
					continue
				}
				if cq.fold {
					low = lowerInto(low, buf)
				}
				if cq.re == nil || cq.prefilter { // plain text: a chunk that does not have it anywhere is skipped without looking at each file
					probe := buf
					if cq.fold {
						probe = low
					}
					if !bytes.Contains(probe, cq.lit) {
						mu.Lock()
						done[i] = true
						mu.Unlock()
						continue
					}
				}
				var hits []codeHit
				for d := c.from; d < c.to; d++ {
					a := int(docs[d].off - first.off)
					b := a + int(docs[d].n)
					var lw []byte
					if cq.fold {
						lw = low[a:b]
					}
					if cq.has(buf[a:b], lw) {
						hits = append(hits, codeHit{doc: uint32(d), lines: matchLines(buf[a:b], cq)})
					}
				}
				mu.Lock()
				res[i], done[i] = hits, true
				got := 0
				for k := 0; k < len(chunks) && done[k]; k++ {
					got += len(res[k])
				}
				mu.Unlock()
				if got >= want {
					cut.Store(true)
					stop.Store(true)
				}
			}
		}()
	}
	wg.Wait()
	var out []codeHit
	complete := true
	for i := range chunks {
		if !done[i] {
			complete = false
			break
		}
		out = append(out, res[i]...)
	}
	return out, !complete || (cut.Load() && len(out) >= want), nil
}

// codeFilesOf finds the repository and path of the matching documents in files.jsonl (read once, line by line; only the lines of matching documents are parsed)
func codeFilesOf(hits []codeHit) error {
	if len(hits) == 0 {
		return nil
	}
	db, err := os.ReadFile(codeDir + "/docs.bin")
	if err != nil {
		return err
	}
	offOf := map[uint64]int{}
	for i, h := range hits {
		offOf[binary.LittleEndian.Uint64(db[int(h.doc)*12:])] = i
	}
	ff, err := os.Open(codeDir + "/files.jsonl")
	if err != nil {
		return err
	}
	defer ff.Close()
	sc := bufio.NewScanner(ff) // read line by line, and stop as soon as every hit has its first path (the hits are mostly in the early part)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	first := 0
	for first < len(hits) && sc.Scan() {
		line := sc.Bytes()
		p := bytes.Index(line, []byte(`"o":`))
		if p < 0 {
			continue
		}
		q := p + 4
		e := q
		for e < len(line) && line[e] >= '0' && line[e] <= '9' {
			e++
		}
		off, _ := strconv.ParseUint(string(line[q:e]), 10, 64)
		hi, ok := offOf[off]
		if !ok || len(hits[hi].files) >= 3 {
			continue
		}
		var r struct{ R, P string }
		if json.Unmarshal(line, &r) == nil {
			if len(hits[hi].files) == 0 {
				first++
			}
			hits[hi].files = append(hits[hi].files, codeFile{r.R, r.P})
		}
	}
	return nil
}

func codeRepos() map[string]codeRepo {
	m := map[string]codeRepo{}
	b, err := os.ReadFile(codeDir + "/repos.jsonl")
	if err != nil {
		return m
	}
	for _, l := range bytes.Split(b, []byte{'\n'}) {
		var r codeRepo
		if len(l) > 2 && json.Unmarshal(l, &r) == nil && r.Name != "" {
			m[r.Name] = r
		}
	}
	return m
}

// codeSearchRun does a whole search and returns the hits to show (sorted by stars), how many there are and whether the result is partial
func codeSearchRun(cq codeQuery) ([]codeHit, map[string]codeRepo, bool, error) {
	filtered := cq.lang != "" || cq.repo != "" || cq.path != ""
	want := 100
	if filtered {
		want = 1500
	}
	hits, partial, err := scanCode(cq, want, time.Now().Add(6*time.Second))
	if err != nil {
		return nil, nil, false, err
	}
	if len(hits) > want*2 {
		hits, partial = hits[:want*2], true
	}
	if err := codeFilesOf(hits); err != nil {
		return nil, nil, false, err
	}
	repos := codeRepos()
	var exts []string
	if cq.lang != "" {
		exts = codeLang[cq.lang]
		if exts == nil {
			exts = []string{"." + cq.lang}
		}
	}
	var out []codeHit
	for _, h := range hits {
		var keep []codeFile
		for _, f := range h.files {
			if cq.repo != "" && !strings.Contains(strings.ToLower(f.repo), cq.repo) {
				continue
			}
			if cq.path != "" && !strings.Contains(strings.ToLower(f.path), cq.path) {
				continue
			}
			if exts != nil {
				okx := false
				lp := strings.ToLower(f.path)
				for _, e := range exts {
					if strings.HasSuffix(lp, e) {
						okx = true
					}
				}
				if !okx {
					continue
				}
			}
			keep = append(keep, f)
		}
		if len(keep) == 0 {
			continue
		}
		h.files = keep
		h.stars = repos[keep[0].repo].Stars
		out = append(out, h)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].stars > out[j].stars })
	return out, repos, partial, nil
}

func codeHTMLLine(l codeLine) string {
	from, to := l.from, l.to
	if from < 0 || to > len(l.text) || from > to {
		return html.EscapeString(l.text)
	}
	return html.EscapeString(l.text[:from]) + "<mark>" + html.EscapeString(l.text[from:to]) + "</mark>" + html.EscapeString(l.text[to:])
}

var codeRepl = strings.NewReplacer("\t", "    ")

const codeCSS = `<style>
.cs{max-width:900px}
.cs .note{padding:12px 16px;border-radius:12px;background:rgba(127,127,127,.14);font-size:14px;margin:0 0 14px}
.cs article{margin:0 0 16px;border:1px solid rgba(127,127,127,.28);border-radius:14px;overflow:hidden}
.cs .hd{display:flex;gap:10px;align-items:baseline;flex-wrap:wrap;padding:10px 14px;background:rgba(127,127,127,.1);font-size:14px}
.cs .hd a{font-weight:650;text-decoration:none}
.cs .hd .p{opacity:.8;font-family:ui-monospace,Menlo,monospace;font-size:13px;overflow-wrap:anywhere}
.cs .hd .st{margin-left:auto;opacity:.7;font-size:13px;white-space:nowrap}
.cs pre{margin:0;padding:8px 0;overflow-x:auto;font:13px/1.55 ui-monospace,SFMono-Regular,Menlo,monospace}
.cs pre div{padding:0 14px;white-space:pre}
.cs pre i{display:inline-block;width:3.2em;margin-right:12px;opacity:.5;text-align:right;font-style:normal;user-select:none}
.cs pre mark{background:rgba(255,200,60,.4);color:inherit;border-radius:2px}
.cs .lic{padding:7px 14px;font-size:12.5px;opacity:.75;border-top:1px solid rgba(127,127,127,.2)}
.cs .lic a{color:inherit}
.cs code{background:rgba(127,127,127,.18);padding:1px 6px;border-radius:5px}
</style>`

func codeBody(q string, hits []codeHit, repos map[string]codeRepo, partial bool, page int) string {
	var b strings.Builder
	b.WriteString(codeCSS + `<div class=cs>`)
	if len(hits) == 0 {
		b.WriteString(`<p class=note>No code found in ` + strconv.Itoa(len(repos)) + ` MIT-licensed GitHub repositories (code files only).</p>`)
	} else {
		pp := strconv.Itoa(len(hits))
		if partial {
			pp += "+"
		}
		b.WriteString(`<p class=note>` + pp + ` files in ` + strconv.Itoa(len(repos)) + ` MIT-licensed repositories. A search with a capital letter is case sensitive. Use <code>lang:go</code>, <code>repo:owner/name</code>, <code>path:text</code>, or <code>re:regular expression</code>.`)
		if partial {
			b.WriteString(` This is the first part of the result: the most-starred repositories are read first.`)
		}
		b.WriteString(`</p>`)
	}
	from := (page - 1) * 20
	for i := from; i < len(hits) && i < from+20; i++ {
		h := hits[i]
		f := h.files[0]
		r := repos[f.repo]
		branch := r.Branch
		if branch == "" {
			branch = "HEAD"
		}
		file := "https://github.com/" + f.repo + "/blob/" + branch + "/" + f.path
		b.WriteString(`<article><div class=hd><a href="` + html.EscapeString("https://github.com/"+f.repo) + `" rel="noopener noreferrer">` + html.EscapeString(f.repo) + `</a><span class=p>` + html.EscapeString(f.path) + `</span><span class=st>★ ` + strconv.Itoa(r.Stars) + ` · ` + html.EscapeString(r.Lang) + `</span></div><pre>`)
		for _, l := range h.lines {
			t := codeRepl.Replace(l.text)
			shift := 3 * strings.Count(l.text[:min(l.from, len(l.text))], "\t")
			shift2 := 3 * strings.Count(l.text[:min(l.to, len(l.text))], "\t")
			b.WriteString(`<div><i><a href="` + html.EscapeString(file) + `#L` + strconv.Itoa(l.n) + `" rel="noopener noreferrer" style="color:inherit;text-decoration:none">` + strconv.Itoa(l.n) + `</a></i>` + codeHTMLLine(codeLine{text: t, from: l.from + shift, to: l.to + shift2}) + `</div>`)
		}
		b.WriteString(`</pre><div class=lic>MIT licence · <a href="` + html.EscapeString("https://github.com/"+f.repo+"/blob/"+branch+"/LICENSE") + `" rel="noopener noreferrer">licence and copyright notice</a> · <a href="` + html.EscapeString(file) + `" rel="noopener noreferrer">open the file</a>`)
		if len(h.files) > 1 {
			b.WriteString(` · the same file is also in ` + html.EscapeString(h.files[1].repo))
		}
		b.WriteString(`</div></article>`)
	}
	if len(hits) > from+20 {
		b.WriteString(fmt.Sprintf(`<p><a class=chip href="/search?q=%s&amp;tab=code&amp;page=%d">More results →</a></p>`, url.QueryEscape(q), page+1))
	}
	b.WriteString(`</div>`)
	return b.String()
}

func codeSearch(w http.ResponseWriter, r *http.Request, q string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	nav := tabNav(q, "code")
	cq, err := parseCodeQuery(q)
	if err != nil {
		fmt.Fprint(w, page(q+" - Flowsearch", q, nav+`<div class=cs><p class=note>`+html.EscapeString(err.Error())+`.</p></div>`))
		return
	}
	hits, repos, partial, err := codeSearchRun(cq)
	if err != nil {
		fmt.Fprint(w, page(q+" - Flowsearch", q, nav+`<div class=cs><p class=note>`+html.EscapeString(err.Error())+`.</p></div>`))
		return
	}
	pg, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pg = max(pg, 1)
	fmt.Fprint(w, page(q+" - Flowsearch", q, nav+codeBody(q, hits, repos, partial, pg)))
}

// GET /api/v1/code/search?q=...&page=1
func apiCodeSearchV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 200 {
		apiErr(w, http.StatusBadRequest, "missing_parameter", "The parameter q (1 to 200 characters) is required.")
		return
	}
	cq, err := parseCodeQuery(q)
	if err != nil {
		apiErr(w, http.StatusBadRequest, "bad_parameter", err.Error())
		return
	}
	hits, repos, partial, err := codeSearchRun(cq)
	if err != nil {
		apiErr(w, http.StatusServiceUnavailable, "not_ready", err.Error())
		return
	}
	pg := apiInt(r, "page", 1, 1, 10)
	per := apiInt(r, "per_page", 10, 1, 20)
	type line struct {
		N    int    `json:"line"`
		Text string `json:"text"`
	}
	type res struct {
		Repo    string `json:"repo"`
		Path    string `json:"path"`
		URL     string `json:"url"`
		Stars   int    `json:"stars"`
		Lang    string `json:"language"`
		Licence string `json:"licence"`
		Lines   []line `json:"lines"`
	}
	out := []res{}
	for i := (pg - 1) * per; i < len(hits) && i < pg*per; i++ {
		h := hits[i]
		f := h.files[0]
		rp := repos[f.repo]
		br := rp.Branch
		if br == "" {
			br = "HEAD"
		}
		e := res{Repo: f.repo, Path: f.path, URL: "https://github.com/" + f.repo + "/blob/" + br + "/" + f.path, Stars: rp.Stars, Lang: rp.Lang, Licence: "MIT"}
		for _, l := range h.lines {
			e.Lines = append(e.Lines, line{l.n, l.text})
		}
		out = append(out, e)
	}
	apiOut(w, r, 60, map[string]any{"query": q, "total": len(hits), "partial": partial, "page": pg, "per_page": per, "repositories": len(repos), "results": out})
}
