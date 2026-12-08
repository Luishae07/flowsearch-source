// ccimport takes the pages of a list of sites out of Common Crawl (no website is contacted): it looks up where the pages are in the files of the URL index,
// fetches only those records (HTTP range requests on data.commoncrawl.org) and writes title and text, one JSON object a line, to <out>/<site>.jsonl.gz.
// A site whose file is finished is skipped when the program is started again.
//
//	go build -o ccimport main.go && ./ccimport -sites sites.txt -out /media/data/commoncrawl
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const agent = "flowsearch-ccimport/1.0"

var client = &http.Client{Timeout: 90 * time.Second}

type record struct {
	URL       string `json:"url"`
	Filename  string `json:"filename"`
	Offset    string `json:"offset"`
	Length    string `json:"length"`
	Languages string `json:"languages"`
	Timestamp string `json:"timestamp"`
	Status    string `json:"status"`
	Mime      string `json:"mime"`
}

type page struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Lang  string `json:"lang,omitempty"`
	Date  string `json:"date"`
}

var errNone = errors.New("not in the index")

// pace lets requests through no faster than the server is fine with, whatever the number of workers.
var pace = time.NewTicker(400 * time.Millisecond)

// get fetches an address; a busy server (429, 503) is asked again after a growing pause. A refusal (403) ends the program: asking on would only
// lengthen the block.
func get(address string, from, length int64) ([]byte, error) {
	var last error
	for try := 0; try < 7; try++ {
		if try > 0 {
			time.Sleep(time.Duration(try*try*3) * time.Second)
		}
		req, err := http.NewRequest("GET", address, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", agent)
		if length > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, from+length-1))
		}
		<-pace.C
		r, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		r.Body.Close()
		switch {
		case r.StatusCode == 404:
			return nil, errNone
		case r.StatusCode == 403:
			log.Fatal("the server refuses us (403): stopping. Start again in some hours; finished sites are skipped.")
		case err != nil:
			last = err
		case r.StatusCode == 200 || r.StatusCode == 206:
			return b, nil
		default:
			last = fmt.Errorf("HTTP %d", r.StatusCode)
		}
	}
	return nil, last
}

// index is the table of contents of the crawl's URL index (cluster.idx): one line for every compressed block of the index files, sorted by the address
// written backwards ("com,google)/search"): "key time \t file \t offset \t length \t number".
type index struct {
	base   string // https://data.commoncrawl.org/cc-index/collections/<crawl>/indexes/
	data   []byte
	starts []int
}

// openIndex downloads cluster.idx of a crawl once (it is kept in the output folder).
func openIndex(crawl, dir string) (*index, error) {
	x := &index{base: "https://data.commoncrawl.org/cc-index/collections/" + crawl + "/indexes/"}
	path := filepath.Join(dir, "cluster-"+crawl+".idx")
	if _, err := os.Stat(path); err != nil {
		log.Println("downloading the table of the index (cluster.idx)")
		req, err := http.NewRequest("GET", x.base+"cluster.idx", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", agent)
		r, err := (&http.Client{Timeout: 30 * time.Minute}).Do(req)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return nil, fmt.Errorf("cluster.idx: HTTP %d", r.StatusCode)
		}
		f, err := os.Create(path + ".part")
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(f, r.Body)
		if err := errors.Join(err, f.Close()); err != nil {
			return nil, err
		}
		if err := os.Rename(path+".part", path); err != nil {
			return nil, err
		}
	}
	var err error
	if x.data, err = os.ReadFile(path); err != nil {
		return nil, err
	}
	for at := 0; at < len(x.data); {
		x.starts = append(x.starts, at)
		k := bytes.IndexByte(x.data[at:], '\n')
		if k < 0 {
			break
		}
		at += k + 1
	}
	if len(x.starts) == 0 {
		return nil, errors.New("cluster.idx is empty")
	}
	return x, nil
}

func (x *index) line(i int) []byte {
	l := x.data[x.starts[i]:]
	if k := bytes.IndexByte(l, '\n'); k >= 0 {
		l = l[:k]
	}
	return l
}

// blocks returns the numbers of the blocks that can hold keys that start with prefix.
func (x *index) blocks(prefix string) []int {
	p := []byte(prefix)
	first := sort.Search(len(x.starts), func(i int) bool { return bytes.Compare(x.line(i), p) >= 0 })
	var out []int
	if first > 0 {
		out = append(out, first-1) // the block before may end with keys of the prefix
	}
	for i := first; i < len(x.starts) && bytes.HasPrefix(x.line(i), p); i++ {
		out = append(out, i)
	}
	return out
}

// find looks up up to want pages of a site (with its subdomains), taken from places spread over the whole site.
func find(x *index, site string, want int) ([]record, error) {
	labels := strings.Split(strings.TrimPrefix(site, "www."), ".")
	slices.Reverse(labels)
	key := strings.Join(labels, ",")
	prefixes := []string{key + ")", key + ","}
	var list []int
	for _, p := range prefixes {
		list = append(list, x.blocks(p)...)
	}
	slices.Sort(list)
	list = slices.Compact(list)
	if len(list) == 0 {
		return nil, errNone
	}
	parts := min(len(list), 40)
	each := want/parts + 1
	var out []record
	seen := map[string]bool{}
	for i := 0; i < parts && len(out) < want; i++ {
		f := strings.Split(string(x.line(list[i*len(list)/parts])), "\t")
		if len(f) < 4 {
			continue
		}
		off, err1 := strconv.ParseInt(f[2], 10, 64)
		n, err2 := strconv.ParseInt(f[3], 10, 64)
		if err1 != nil || err2 != nil || n <= 0 {
			continue
		}
		b, err := get(x.base+f[1], off, n)
		if err != nil {
			log.Printf("%s: index block: %v", site, err)
			continue
		}
		z, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			continue
		}
		// the lines of the block: "key time {json}"; every stride-th one that fits, so that a block gives different pages
		var match []record
		s := bufio.NewScanner(z)
		s.Buffer(make([]byte, 1<<20), 1<<20)
		for s.Scan() {
			l := s.Text()
			if !strings.HasPrefix(l, prefixes[0]) && !strings.HasPrefix(l, prefixes[1]) {
				continue
			}
			k := strings.IndexByte(l, '{')
			if k < 0 {
				continue
			}
			var r record
			if json.Unmarshal([]byte(l[k:]), &r) != nil || r.Status != "200" || r.Mime != "text/html" || r.Filename == "" || seen[r.URL] {
				continue
			}
			if head := strings.Fields(l[:k]); len(head) > 1 {
				r.Timestamp = head[1]
			}
			seen[r.URL] = true
			match = append(match, r)
		}
		stride := max(1, len(match)/each)
		for j := 0; j < len(match) && len(out) < want; j += stride {
			out = append(out, match[j])
		}
	}
	if len(out) == 0 {
		return nil, errNone
	}
	return out, nil
}

var (
	drop   = regexp.MustCompile(`(?is)<(script|style|noscript|svg|template|nav|footer|iframe|select)\b.*?</(script|style|noscript|svg|template|nav|footer|iframe|select)\s*>|<!--.*?-->`)
	titleR = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	breaks = regexp.MustCompile(`(?i)</?(p|div|br|li|h[1-6]|tr|section|article)\b[^>]*>`)
	tags   = regexp.MustCompile(`(?s)<[^>]*>`)
	adult  = regexp.MustCompile(`(?i)porn|xxx|escort|hentai|camgirl`)
)

func clean(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(strings.ToValidUTF8(s, ""))), " ")
}

// span is one request: a piece of one file of the crawl that holds one or more wanted records.
type span struct {
	file       string
	from, to   int64
	records    []record
	recordFrom []int64
}

// spans sorts the records by their place and joins those that lie close together in the same file (the gap is fetched too: one request is
// cheaper than two as long as the gap is small).
func spans(records []record) []span {
	const gap, largest = 384 << 10, 8 << 20
	type place struct {
		r        record
		from, to int64
	}
	var all []place
	for _, r := range records {
		off, err1 := strconv.ParseInt(r.Offset, 10, 64)
		n, err2 := strconv.ParseInt(r.Length, 10, 64)
		if err1 == nil && err2 == nil && n > 0 && n <= 2<<20 && !adult.MatchString(r.URL) {
			all = append(all, place{r, off, off + n})
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].r.Filename != all[j].r.Filename {
			return all[i].r.Filename < all[j].r.Filename
		}
		return all[i].from < all[j].from
	})
	var out []span
	for _, p := range all {
		if k := len(out) - 1; k >= 0 && out[k].file == p.r.Filename && p.from-out[k].to <= gap && p.to-out[k].from <= largest {
			out[k].to = max(out[k].to, p.to)
			out[k].records = append(out[k].records, p.r)
			out[k].recordFrom = append(out[k].recordFrom, p.from)
			continue
		}
		out = append(out, span{p.r.Filename, p.from, p.to, []record{p.r}, []int64{p.from}})
	}
	return out
}

// parse takes one record of the crawl (its own gzip stream) and gets title and text out of it.
func parse(r record, b []byte) (page, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return page{}, err
	}
	z.Multistream(false)
	raw, err := io.ReadAll(io.LimitReader(z, 8<<20))
	if err != nil {
		return page{}, err
	}
	// the record: WARC headers, empty line, HTTP headers, empty line, the page
	for i := 0; i < 2; i++ {
		k := bytes.Index(raw, []byte("\r\n\r\n"))
		if k < 0 {
			return page{}, errors.New("broken record")
		}
		raw = raw[k+4:]
	}
	body := string(raw)
	if !utf8.ValidString(body) {
		body = strings.ToValidUTF8(body, "")
	}
	title := ""
	if m := titleR.FindStringSubmatch(body); m != nil {
		title = clean(tags.ReplaceAllString(m[1], " "))
	}
	if k := strings.Index(strings.ToLower(body), "<body"); k >= 0 && k < len(body) {
		body = body[k:]
	}
	body = drop.ReplaceAllString(body, " ")
	text := clean(tags.ReplaceAllString(breaks.ReplaceAllString(body, " "), " "))
	if len(text) > 20000 {
		text = strings.ToValidUTF8(text[:20000], "")
	}
	if title == "" || len(text) < 300 {
		return page{}, errors.New("too little text")
	}
	return page{URL: r.URL, Title: title, Text: text, Lang: r.Languages, Date: r.Timestamp}, nil
}

func freeGB(dir string) uint64 {
	var s syscall.Statfs_t
	if syscall.Statfs(dir, &s) != nil {
		return 0
	}
	return s.Bavail * uint64(s.Bsize) >> 30
}

// site writes the pages of one site and returns how many it wrote.
func site(x *index, name, out string, want, workers int) (int, error) {
	records, err := find(x, name, want)
	if err != nil {
		return 0, err
	}
	part := filepath.Join(out, name+".jsonl.gz.part")
	f, err := os.Create(part)
	if err != nil {
		return 0, err
	}
	z := gzip.NewWriter(f)
	enc := json.NewEncoder(z)
	jobs := make(chan span)
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		texts = map[uint64]bool{}
		n     int
		werr  error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for s := range jobs {
				b, err := get("https://data.commoncrawl.org/"+s.file, s.from, s.to-s.from)
				if err != nil {
					continue
				}
				for i, r := range s.records {
					at := s.recordFrom[i] - s.from
					length, _ := strconv.ParseInt(r.Length, 10, 64)
					if at < 0 || at+length > int64(len(b)) {
						continue
					}
					p, err := parse(r, b[at:at+length])
					if err != nil {
						continue
					}
					h := fnv.New64a()
					h.Write([]byte(p.Text))
					mu.Lock()
					if !texts[h.Sum64()] {
						texts[h.Sum64()] = true
						if err := enc.Encode(p); err != nil {
							werr = err
						} else {
							n++
						}
					}
					mu.Unlock()
				}
			}
		}()
	}
	requests := spans(records)
	log.Printf("%s: %d pages in the index, %d requests", name, len(records), len(requests))
	for _, s := range requests {
		jobs <- s
	}
	close(jobs)
	wg.Wait()
	if err := errors.Join(werr, z.Close(), f.Close()); err != nil {
		return n, err
	}
	return n, os.Rename(part, filepath.Join(out, name+".jsonl.gz"))
}

func main() {
	crawl := flag.String("crawl", "CC-MAIN-2026-47", "the crawl of Common Crawl")
	list := flag.String("sites", "sites.txt", "file with one site a line")
	out := flag.String("out", "/media/data/commoncrawl", "folder for the pages")
	per := flag.Int("per-site", 10000, "pages for a site at most")
	total := flag.Int("total", 1000000, "pages altogether at most")
	workers := flag.Int("workers", 2, "downloads at the same time")
	minFree := flag.Uint64("min-free-gb", 60, "stop when the disk has less free space")
	wet := flag.Bool("wet", false, "take whole text files (fast, a mix of the whole web) instead of the pages of the list of sites")
	lang := flag.String("lang", "eng", "with -wet: the main language of the pages (empty: all)")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	if *wet {
		runWET(*crawl, *out, *lang, *total, *minFree)
		return
	}
	b, err := os.ReadFile(*list)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("crawl", *crawl)
	x, err := openIndex(*crawl, *out)
	if err != nil {
		log.Fatal(err)
	}
	sum := 0
	for _, line := range strings.Split(string(b), "\n") {
		name := strings.ToLower(strings.TrimSpace(line))
		if name == "" || strings.HasPrefix(name, "#") || strings.ContainsAny(name, "/\\ ") {
			continue
		}
		if sum >= *total {
			break
		}
		if freeGB(*out) < *minFree {
			log.Println("the disk is getting full: stopping")
			break
		}
		if _, err := os.Stat(filepath.Join(*out, name+".jsonl.gz")); err == nil {
			log.Println(name, "already done")
			continue
		}
		start := time.Now()
		n, err := site(x, name, *out, min(*per, *total-sum), *workers)
		sum += n
		if err != nil {
			log.Printf("%s: %v", name, err)
			continue
		}
		log.Printf("%s: %d pages in %s (altogether %d)", name, n, time.Since(start).Round(time.Second), sum)
	}
	log.Println("finished:", sum, "pages")
}
