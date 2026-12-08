// codeindex: a crawler for the source code of MIT-licensed GitHub repositories, with a searchable trigram index that grows while it crawls.
//
//	codeindex -crawl                 run for ever: find repositories, read them, add their code files, build index segments
//	codeindex -crawl -max-gb 150     stop reading when the code file is 150 GB
//
// Every repository is read as one tarball; only code files are kept (allow-list of extensions); data, documentation, images, lock files, minified and
// generated files, copied libraries (node_modules, vendor ...), binaries and files over 200 KB are skipped. A file whose content is already stored
// is stored once. Files in the output folder (default /media/data/mysearch/code):
//
//	code.dat         the unique contents one after the other
//	docs.bin         per unique content: offset uint64, length uint32 (12 bytes); the number of the entry is the "document number"
//	files.jsonl      one line per file: {"r":"owner/name","p":"path","o":offset,"n":length,"h":"hash","d":document number}
//	repos.jsonl      one line per finished repository (name, stars, language, branch, description, the start of its LICENSE file)
//	done.txt         the finished repositories; windows-done.txt the finished search windows (a stopped crawl carries on)

//
// MIT requires that the copyright notice and the licence text stay with the code, so every result shows the repository and links to its licence.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type repo struct {
	Name    string `json:"name"`
	Stars   int    `json:"stars"`
	Lang    string `json:"lang"`
	Branch  string `json:"branch"`
	SizeKB  int    `json:"size_kb"`
	Pushed  string `json:"pushed"`
	Desc    string `json:"desc"`
	Licence string `json:"licence_head,omitempty"`
	Files   int    `json:"files,omitempty"`
	Bytes   int64  `json:"bytes,omitempty"`
}

var codeExt = map[string]bool{}
var codeNames = map[string]bool{"makefile": true, "dockerfile": true, "cmakelists.txt": true, "rakefile": true, "justfile": true}
var skipDirs = map[string]bool{"node_modules": true, "vendor": true, "third_party": true, "thirdparty": true, "dist": true, "build": true, ".git": true, "out": true,
	"bin": true, "obj": true, "__pycache__": true, ".venv": true, "venv": true, "site-packages": true, "external": true, "extern": true, "deps": true, "bower_components": true,
	"coverage": true, "target": true, ".next": true, ".nuxt": true, "pods": true, "generated": true}

func init() {
	for _, e := range strings.Fields(`c h cc cpp cxx hpp hh cs go rs py pyi js mjs cjs jsx ts tsx java kt kts swift m mm rb php lua pl pm sh bash zsh fish ps1 sql zig nim ex exs erl hrl hs ml mli fs fsx
		scala clj cljs dart r jl v sv vhd vhdl asm s html htm css scss sass less vue svelte gradle cmake tcl groovy cr d elm purs lisp scm rkt f90 f95 cu cuh glsl hlsl wgsl proto`) {
		codeExt[e] = true
	}
}

var (
	token  string
	client = &http.Client{Timeout: 0}
)

func ghGet(url string) (*http.Response, error) {
	for try := 0; try < 8; try++ {
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "flowsearch-codeindex")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			time.Sleep(time.Duration(try+1) * 5 * time.Second)
			continue
		}
		if resp.StatusCode == 403 || resp.StatusCode == 429 {
			wait := 60 * time.Second
			if ra, _ := strconv.Atoi(resp.Header.Get("Retry-After")); ra > 0 {
				wait = time.Duration(ra+2) * time.Second
			} else if reset, _ := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); reset > 0 {
				if w := time.Until(time.Unix(reset, 0)) + 5*time.Second; w > 0 && w < 90*time.Minute {
					wait = w
				}
			}
			resp.Body.Close()
			log.Printf("rate limited; waiting %s", wait.Round(time.Second))
			time.Sleep(wait)
			continue
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			time.Sleep(10 * time.Second)
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("giving up on %s", url)
}

// keep says whether a file of this path is a code file worth indexing
func keep(p string, size int64) bool {
	if size < 20 || size > 200*1024 {
		return false
	}
	parts := strings.Split(strings.ToLower(p), "/")
	for _, d := range parts[:len(parts)-1] {
		if skipDirs[d] {
			return false
		}
	}
	base := parts[len(parts)-1]
	if strings.HasSuffix(base, ".min.js") || strings.HasSuffix(base, ".min.css") || strings.HasSuffix(base, ".bundle.js") || strings.HasSuffix(base, ".pb.go") ||
		strings.HasSuffix(base, "_pb2.py") || strings.HasSuffix(base, ".d.ts.map") || strings.HasSuffix(base, ".lock") {
		return false
	}
	if codeNames[base] {
		return true
	}
	return codeExt[strings.TrimPrefix(path.Ext(base), ".")]
}

// plausible: text, not minified, not generated
func plausible(b []byte) bool {
	head := b
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return false
	}
	lo := head
	if len(lo) > 600 {
		lo = lo[:600]
	}
	s := string(lo)
	if strings.Contains(s, "Code generated") || strings.Contains(s, "DO NOT EDIT") || strings.Contains(s, "@generated") || strings.Contains(s, "auto-generated") {
		return false
	}
	line := 0
	for _, c := range b {
		if c == '\n' {
			line = 0
		} else if line++; line > 2000 {
			return false
		}
	}
	return true
}

type entry struct {
	off int64
	id  uint32
}

type store struct {
	dir    string
	mu     sync.Mutex
	dat    *bufio.Writer
	datF   *os.File
	idx    *bufio.Writer
	idxF   *os.File
	docs   *bufio.Writer
	docsF  *os.File
	repos  *bufio.Writer
	reposF *os.File
	off    int64
	nDocs  uint32
	seen   map[string]entry
	nFiles int
	nBytes int64
	uBytes int64
}

func (s *store) add(r, p string, b []byte) {
	sum := sha256.Sum256(b)
	h := hex.EncodeToString(sum[:12])
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.seen[h]
	if !ok {
		e = entry{s.off, s.nDocs}
		s.dat.Write(b)
		var d [12]byte
		binary.LittleEndian.PutUint64(d[:8], uint64(s.off))
		binary.LittleEndian.PutUint32(d[8:], uint32(len(b)))
		s.docs.Write(d[:])
		s.off += int64(len(b))
		s.nDocs++
		s.seen[h] = e
		s.uBytes += int64(len(b))
	}
	line, _ := json.Marshal(map[string]any{"r": r, "p": p, "o": e.off, "n": len(b), "h": h, "d": e.id})
	s.idx.Write(line)
	s.idx.WriteByte('\n')
	s.nFiles++
	s.nBytes += int64(len(b))
}

func (s *store) flush() {
	s.mu.Lock()
	s.dat.Flush()
	s.docs.Flush()
	s.idx.Flush()
	s.repos.Flush()
	s.mu.Unlock()
}

func (s *store) addRepo(rp repo) {
	line, _ := json.Marshal(rp)
	s.mu.Lock()
	s.repos.Write(line)
	s.repos.WriteByte('\n')
	s.mu.Unlock()
}

func fetchRepo(rp *repo, s *store) error {
	resp, err := ghGet("https://api.github.com/repos/" + rp.Name + "/tarball")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	files, bytesN := 0, int64(0)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		i := strings.IndexByte(h.Name, '/')
		if i < 0 {
			continue
		}
		p := h.Name[i+1:]
		low := strings.ToLower(p)
		if rp.Licence == "" && (low == "license" || low == "license.md" || low == "license.txt" || low == "copying" || low == "licence") {
			b, _ := io.ReadAll(io.LimitReader(tr, 1500))
			rp.Licence = string(b)
			continue
		}
		if !keep(p, h.Size) {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tr, 200*1024+1))
		if err != nil || len(b) > 200*1024 || !plausible(b) {
			continue
		}
		s.add(rp.Name, p, b)
		files++
		bytesN += int64(len(b))
	}
	rp.Files, rp.Bytes = files, bytesN
	return nil
}

// openStore opens (or creates) the output files, and rebuilds the memory of what is stored from files.jsonl
func openStore(dir string) *store {
	os.MkdirAll(dir, 0o755)
	s := &store{dir: dir, seen: map[string]entry{}}
	type u struct {
		off int64
		n   uint32
		h   string
	}
	var uniq []u
	have := map[int64]bool{}
	if f, err := os.Open(dir + "/files.jsonl"); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var r struct {
				O int64
				N uint32
				H string
			}
			if json.Unmarshal(sc.Bytes(), &r) != nil {
				continue
			}
			s.nFiles++
			s.nBytes += int64(r.N)
			if !have[r.O] {
				have[r.O] = true
				uniq = append(uniq, u{r.O, r.N, r.H})
				s.uBytes += int64(r.N)
				if r.O+int64(r.N) > s.off {
					s.off = r.O + int64(r.N)
				}
			}
		}
		f.Close()
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i].off < uniq[j].off })
	// docs.bin must list exactly these contents, in this order (a download of the first version did not write it)
	db, err := os.Create(dir + "/docs.bin")
	if err != nil {
		log.Fatal(err)
	}
	dw := bufio.NewWriter(db)
	for i, x := range uniq {
		var d [12]byte
		binary.LittleEndian.PutUint64(d[:8], uint64(x.off))
		binary.LittleEndian.PutUint32(d[8:], x.n)
		dw.Write(d[:])
		s.seen[x.h] = entry{x.off, uint32(i)}
	}
	dw.Flush()
	db.Close()
	s.nDocs = uint32(len(uniq))
	open := func(name string, flag int) *os.File {
		f, err := os.OpenFile(dir+"/"+name, flag, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		return f
	}
	s.datF = open("code.dat", os.O_WRONLY|os.O_CREATE)
	s.datF.Seek(s.off, 0)
	s.dat = bufio.NewWriterSize(s.datF, 1<<20)
	s.idxF = open("files.jsonl", os.O_WRONLY|os.O_CREATE|os.O_APPEND)
	s.idx = bufio.NewWriterSize(s.idxF, 1<<20)
	s.docsF = open("docs.bin", os.O_WRONLY|os.O_APPEND)
	s.docs = bufio.NewWriterSize(s.docsF, 1<<16)
	s.reposF = open("repos.jsonl", os.O_WRONLY|os.O_CREATE|os.O_APPEND)
	s.repos = bufio.NewWriterSize(s.reposF, 1<<16)
	// the first download wrote repos.json (a list); its finished repositories go into repos.jsonl once
	if st, _ := s.reposF.Stat(); st.Size() == 0 {
		var old []repo
		if b, err := os.ReadFile(dir + "/repos.json"); err == nil && json.Unmarshal(b, &old) == nil {
			done := readSet(dir + "/done.txt")
			for _, r := range old {
				if done[r.Name] {
					line, _ := json.Marshal(r)
					s.repos.Write(line)
					s.repos.WriteByte('\n')
				}
			}
			s.repos.Flush()
		}
	}
	return s
}

func readSet(file string) map[string]bool {
	m := map[string]bool{}
	if b, err := os.ReadFile(file); err == nil {
		for _, l := range strings.Fields(string(b)) {
			m[l] = true
		}
	}
	return m
}

func freeGB(dir string) float64 {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 1e9
	}
	return float64(st.Bavail) * float64(st.Bsize) / 1e9
}

func main() {
	out := flag.String("out", "/media/data/mysearch/code", "output folder")
	crawl := flag.Bool("crawl", false, "run for ever: find repositories, read them, add their code, build index segments")
	workers := flag.Int("w", 3, "repositories read at the same time")
	maxGB := flag.Float64("max-gb", 150, "stop reading new repositories when the code file has this many GB")
	minStars := flag.Int("min-stars", 10, "the smallest number of stars a repository needs")
	flag.Parse()
	b, _ := os.ReadFile("/srv/secrets/github_token.txt")
	token = strings.TrimSpace(string(b))
	if !*crawl {
		fmt.Println("usage: codeindex -crawl [-max-gb 10] [-min-stars 10] [-w 3]")
		return
	}
	s := openStore(*out)
	done := readSet(*out + "/done.txt")
	doneF, _ := os.OpenFile(*out+"/done.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	log.Printf("crawl: %d repositories done, %d files, %.2f GB (%.2f GB unique), %d documents", len(done), s.nFiles, float64(s.nBytes)/1e9, float64(s.uBytes)/1e9, s.nDocs)

	jobs := make(chan repo, 8)
	var wg sync.WaitGroup
	var mu sync.Mutex
	finished := len(done)
	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for rp := range jobs {
				t0 := time.Now()
				if err := fetchRepo(&rp, s); err != nil {
					log.Printf("%s: %v", rp.Name, err)
					continue
				}
				s.addRepo(rp)
				s.flush()
				mu.Lock()
				doneF.WriteString(rp.Name + "\n")
				finished++
				k := finished
				mu.Unlock()
				s.mu.Lock()
				log.Printf("[%d] %s (%d stars): %d files, %.1f MB in %s | total %d files, %.2f GB, unique %.2f GB", k, rp.Name, rp.Stars, rp.Files, float64(rp.Bytes)/1e6, time.Since(t0).Round(time.Second), s.nFiles, float64(s.nBytes)/1e9, float64(s.uBytes)/1e9)
				s.mu.Unlock()
			}
		}()
	}
	stop := func() bool {
		s.mu.Lock()
		gb := float64(s.off) / 1e9
		s.mu.Unlock()
		return gb >= *maxGB || freeGB(*out) < 40
	}
	enumerate(*out, *minStars, done, jobs, stop)
	close(jobs)
	wg.Wait()
	s.flush()
	log.Printf("FINISHED: %d repositories, %d files, %.2f GB of code, %.2f GB after removing duplicates", finished, s.nFiles, float64(s.nBytes)/1e9, float64(s.uBytes)/1e9)
}
