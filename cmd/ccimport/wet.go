// The fast way: whole text files of the crawl (WET). One download holds tens of thousands of pages, so it is a handful of requests instead of one for
// every page. The pages of the wanted language are written to <out>/wet-<number>.jsonl.gz; a finished file is skipped when the program is started again.
// The text files have no titles: the first line of the text stands for the title.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// a long download: no limit for the whole of it, only for the start of the answer
var long = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: time.Minute}}

// wetPage reads the next record; ok is false for a record that is not wanted.
func wetPage(r *bufio.Reader, lang string) (p page, ok bool, err error) {
	head := map[string]string{}
	started := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return p, false, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			if started {
				break
			}
			continue
		}
		started = true
		if k, v, found := strings.Cut(line, ": "); found {
			head[k] = v
		}
	}
	n, err := strconv.ParseInt(head["Content-Length"], 10, 64)
	if err != nil || n < 0 {
		return p, false, errors.New("broken record")
	}
	// the main language is the first one of the list ("eng" or "eng,deu")
	first, _, _ := strings.Cut(head["WARC-Identified-Content-Language"], ",")
	address := head["WARC-Target-URI"]
	if head["WARC-Type"] != "conversion" || (lang != "" && first != lang) || n < 300 || n > 1<<20 || adult.MatchString(address) {
		_, err := io.CopyN(io.Discard, r, n)
		return p, false, err
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return p, false, err
	}
	whole := strings.ToValidUTF8(string(body), "")
	title, _, _ := strings.Cut(strings.TrimSpace(whole), "\n")
	title = strings.Join(strings.Fields(title), " ")
	if len(title) > 200 {
		title = strings.ToValidUTF8(title[:200], "")
	}
	text := strings.Join(strings.Fields(whole), " ")
	if len(text) > 20000 {
		text = strings.ToValidUTF8(text[:20000], "")
	}
	if len(title) < 3 || len(text) < 300 || adult.MatchString(title) {
		return p, false, nil
	}
	return page{URL: address, Title: title, Text: text, Lang: head["WARC-Identified-Content-Language"], Date: head["WARC-Date"]}, true, nil
}

// wetFile takes the pages out of one file, at most want of them.
func wetFile(path, out, lang string, want int, seen map[uint64]bool) (int, error) {
	req, err := http.NewRequest("GET", "https://data.commoncrawl.org/"+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", agent)
	resp, err := long.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 403 {
		log.Fatal("the server refuses us (403): stopping. Start again in some hours; finished files are skipped.")
	}
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	z, err := gzip.NewReader(resp.Body)
	if err != nil {
		return 0, err
	}
	r := bufio.NewReaderSize(z, 1<<20)
	f, err := os.Create(out + ".part")
	if err != nil {
		return 0, err
	}
	defer f.Close()
	w := gzip.NewWriter(f)
	enc := json.NewEncoder(w)
	n := 0
	for n < want {
		p, ok, err := wetPage(r, lang)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}
		h := fnv.New64a()
		h.Write([]byte(p.Text))
		if seen[h.Sum64()] {
			continue
		}
		seen[h.Sum64()] = true
		if err := enc.Encode(p); err != nil {
			return 0, err
		}
		n++
	}
	if err := errors.Join(w.Close(), f.Close()); err != nil {
		return 0, err
	}
	return n, os.Rename(out+".part", out)
}

// countLines says how many pages a finished file holds.
func countLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return 0
	}
	n := 0
	buf := make([]byte, 64<<10)
	for {
		k, err := z.Read(buf)
		n += strings.Count(string(buf[:k]), "\n")
		if err != nil {
			return n
		}
	}
}

// runWET takes files spread over the whole crawl, one after the other, until there are total pages.
func runWET(crawl, out, lang string, total int, minFree uint64) {
	b, err := get("https://data.commoncrawl.org/crawl-data/"+crawl+"/wet.paths.gz", 0, 0)
	if err != nil {
		log.Fatal("list of files: ", err)
	}
	z, err := gzip.NewReader(strings.NewReader(string(b)))
	if err != nil {
		log.Fatal("list of files: ", err)
	}
	all, err := io.ReadAll(z)
	if err != nil {
		log.Fatal("list of files: ", err)
	}
	paths := strings.Fields(string(all))
	log.Printf("%d text files in %s; language %q, %d pages wanted", len(paths), crawl, lang, total)
	seen := map[uint64]bool{}
	sum := 0
	// a step that is far from a divisor of the number of files visits them all, spread out
	const step = 997
	for i := 0; i < len(paths) && sum < total; i++ {
		k := (i * step) % len(paths)
		name := filepath.Join(out, fmt.Sprintf("wet-%05d.jsonl.gz", k))
		if _, err := os.Stat(name); err == nil {
			sum += countLines(name)
			continue
		}
		if freeGB(out) < minFree {
			log.Println("the disk is getting full: stopping")
			break
		}
		start := time.Now()
		var n int
		for try := 1; try <= 3; try++ {
			if n, err = wetFile(paths[k], name, lang, total-sum, seen); err == nil {
				break
			}
			log.Printf("file %d, try %d: %v", k, try, err)
			time.Sleep(time.Duration(try) * 30 * time.Second)
		}
		if err != nil {
			continue
		}
		sum += n
		log.Printf("file %d: %d pages in %s (altogether %d)", k, n, time.Since(start).Round(time.Second), sum)
	}
	log.Println("finished:", sum, "pages")
}
