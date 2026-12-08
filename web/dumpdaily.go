package main

// The daily data dump: the pages Flowsearch added since the last dump (about 24 hours), as one gzip file of JSON lines, offered on /data.
//   * what it holds: address, site, title and description of each page (no page text, no forum posts, no screenshots); adult sites and pages are left out
//   * how: the pages file only grows, so the dump reads the part after the byte where the last dump stopped (kept in dump/offset.txt). The first dump
//     takes the last 1.5 GB of the file, about a day of pages.
//   * when: a check every 10 minutes starts a dump when the newest one is older than 24 hours; the first check is 5 minutes after the server starts.
//     A dump is written to a temporary file and renamed when it is complete, and the offset is saved only then; the newest 7 dumps are kept.
//   * downloads: /data lists them; /data/files/<name> (and /data/latest.jsonl.gz) serve them with resume; at most 4 downloads run at once, 1 per address.

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var dumpDir = fsData + "/dump"

const dumpFirstBytes = 1500 << 20 // the first dump: the last 1.5 GB of the pages file

type dumpMeta struct {
	File    string    `json:"file"`
	Pages   int       `json:"pages"`
	Skipped int       `json:"skipped"`
	Bytes   int64     `json:"bytes"`
	SHA256  string    `json:"sha256"`
	Created time.Time `json:"created"`
}

var dumpRunning atomic.Bool

func dumpMetas() []dumpMeta {
	ents, _ := os.ReadDir(dumpDir)
	var out []dumpMeta
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".json") || !strings.HasPrefix(e.Name(), "pages-") {
			continue
		}
		var m dumpMeta
		if b, err := os.ReadFile(dumpDir + "/" + e.Name()); err == nil && json.Unmarshal(b, &m) == nil && m.File != "" {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

const dumpAll = "everything.jsonl.gz" // the whole database in one file, made on request; the daily clean-up leaves it alone

// dumpRun writes one daily dump now, or with full the whole database.
func dumpRun(full bool) {
	if !dumpRunning.CompareAndSwap(false, true) {
		return
	}
	defer dumpRunning.Store(false)
	t0 := time.Now()
	os.MkdirAll(dumpDir, 0o755)
	f, err := os.Open(pagesFile)
	if err != nil {
		log.Printf("dump: %v", err)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	end := st.Size()
	start, saved := end-dumpFirstBytes, false
	if b, err := os.ReadFile(dumpDir + "/offset.txt"); err == nil {
		if v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && v >= 0 && v <= end {
			start, saved = v, true // a saved offset lies on the start of a line
		}
	}
	if start < 0 {
		start = 0
	}
	if full {
		start, saved = 0, true
	}
	f.Seek(start, 0)
	rd := bufio.NewReaderSize(f, 4<<20)
	pos := start
	if !saved && start > 0 { // the first dump begins in the middle of a line: go on to the next one
		skip, _ := rd.ReadBytes('\n')
		pos += int64(len(skip))
	}
	name := "pages-" + time.Now().UTC().Format("2006-01-02") + ".jsonl.gz"
	if full {
		name = dumpAll
	}
	tmp := dumpDir + "/" + name + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		log.Printf("dump: %v", err)
		return
	}
	h := sha256.New()
	cw := &dumpCount{w: io.MultiWriter(out, h)}
	gz, _ := gzip.NewWriterLevel(cw, 6)
	bw := bufio.NewWriterSize(gz, 1<<20)
	type rec struct {
		U string `json:"u"`
		T string `json:"t"`
		D string `json:"d"`
	}
	type outRec struct {
		URL   string `json:"url"`
		Host  string `json:"host"`
		Title string `json:"title"`
		Desc  string `json:"description"`
	}
	pages, skipped, lines := 0, 0, 0
	for pos < end {
		line, err := rd.ReadBytes('\n')
		if err != nil || len(line) == 0 || line[len(line)-1] != '\n' || pos+int64(len(line)) > end {
			break // a line still being written is read next time
		}
		pos += int64(len(line))
		lines++
		if lines%5000 == 0 {
			time.Sleep(15 * time.Millisecond) // a pause now and then, so the live search is not slowed down
		}
		var r rec
		if json.Unmarshal(line, &r) != nil || r.U == "" {
			continue
		}
		u, err := url.Parse(r.U)
		if err != nil || u.Host == "" {
			continue
		}
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if isPageRemoved(r.U, r.T) { // an Impressum page, or one removed on request
			skipped++
			continue
		}
		if adultHost(host) || adultText(r.T) || adultText(r.D) || adultText(u.Path) {
			skipped++
			continue
		}
		b, _ := json.Marshal(outRec{r.U, host, strings.TrimSpace(r.T), strings.TrimSpace(r.D)})
		bw.Write(b)
		bw.WriteByte('\n')
		pages++
	}
	err = bw.Flush()
	if e := gz.Close(); err == nil {
		err = e
	}
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp)
		log.Printf("dump: writing failed: %v", err)
		return
	}
	if err := os.Rename(tmp, dumpDir+"/"+name); err != nil {
		log.Printf("dump: %v", err)
		return
	}
	m := dumpMeta{File: name, Pages: pages, Skipped: skipped, Bytes: cw.n, SHA256: hex.EncodeToString(h.Sum(nil)), Created: time.Now().UTC()}
	if b, err := json.Marshal(m); err == nil {
		os.WriteFile(dumpDir+"/"+strings.TrimSuffix(name, ".jsonl.gz")+".json.tmp", b, 0o644)
		os.Rename(dumpDir+"/"+strings.TrimSuffix(name, ".jsonl.gz")+".json.tmp", dumpDir+"/"+strings.TrimSuffix(name, ".jsonl.gz")+".json")
	}
	if !full {
		os.WriteFile(dumpDir+"/offset.txt.tmp", []byte(strconv.FormatInt(pos, 10)), 0o644)
		os.Rename(dumpDir+"/offset.txt.tmp", dumpDir+"/offset.txt")
	}
	// keep the newest 7
	for i, old := range dumpMetas() {
		if i >= 7 {
			os.Remove(dumpDir + "/" + old.File)
			os.Remove(dumpDir + "/" + strings.TrimSuffix(old.File, ".jsonl.gz") + ".json")
		}
	}
	log.Printf("dump: %s written: %d pages (%d adult left out), %s, in %s", name, pages, skipped, dumpSize(cw.n), time.Since(t0).Round(time.Second))
}

type dumpCount struct {
	w io.Writer
	n int64
}

func (c *dumpCount) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func dumpSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d KB", n>>10)
}

func init() {
	go func() {
		time.Sleep(5 * time.Minute)
		for {
			ms := dumpMetas()
			if len(ms) == 0 || time.Since(ms[0].Created) > 24*time.Hour {
				dumpRun(false)
			}
			time.Sleep(10 * time.Minute)
		}
	}()
}

var (
	dumpDlMu  sync.Mutex
	dumpDlIP  = map[string]bool{}
	dumpDlAll = 0
	dumpName  = regexp.MustCompile(`^(pages-\d{4}-\d\d-\d\d|everything)\.jsonl\.gz$`)
)

var (
	dumpRemoteMu sync.Mutex
	dumpRemoteAt time.Time
	dumpRemoteOK bool
)

// dumpRemote: the Backblaze link, or "" when Backblaze does not answer for it. One byte is asked for to find out (a
// spent download limit, an expired link or an outage show there); the answer is kept for 5 minutes.
func dumpRemote() string {
	b, err := os.ReadFile(dumpDir + "/everything.url")
	u := strings.TrimSpace(string(b))
	if err != nil || !strings.HasPrefix(u, "https://") {
		return ""
	}
	dumpRemoteMu.Lock()
	defer dumpRemoteMu.Unlock()
	if time.Since(dumpRemoteAt) > 5*time.Minute {
		dumpRemoteOK = false
		if req, err := http.NewRequest("GET", u, nil); err == nil {
			req.Header.Set("Range", "bytes=0-0")
			client := http.Client{Timeout: 8 * time.Second}
			if res, err := client.Do(req); err == nil {
				res.Body.Close()
				dumpRemoteOK = res.StatusCode == http.StatusPartialContent || res.StatusCode == http.StatusOK
				if !dumpRemoteOK {
					log.Printf("dump: Backblaze answered %d, handing the file out from here", res.StatusCode)
				}
			} else {
				log.Printf("dump: Backblaze did not answer, handing the file out from here")
			}
		}
		dumpRemoteAt = time.Now()
	}
	if !dumpRemoteOK {
		return ""
	}
	return u
}

// dumpFile: /data/files/<name> and /data/latest.jsonl.gz
func dumpFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/data/files/")
	if r.URL.Path == "/data/latest.jsonl.gz" {
		ms := dumpMetas()
		if len(ms) == 0 {
			http.NotFound(w, r)
			return
		}
		name = ms[0].File
	}
	if !dumpName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	// the whole database is handed out by Backblaze, not over this server's line (the link: cmd/b2upload/link.py). If
	// Backblaze does not give out the file, or with ?local=1, it comes from this machine as before.
	if name == dumpAll && r.URL.Query().Get("local") == "" {
		if u := dumpRemote(); u != "" {
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, u, http.StatusFound)
			return
		}
	}
	f, err := os.Open(dumpDir + "/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	ip := clientIP(r)
	dumpDlMu.Lock()
	if dumpDlIP[ip] || dumpDlAll >= 4 {
		dumpDlMu.Unlock()
		w.Header().Set("Retry-After", "30")
		http.Error(w, "Too many downloads at once. Try again in a moment.", http.StatusTooManyRequests)
		return
	}
	dumpDlIP[ip] = true
	dumpDlAll++
	dumpDlMu.Unlock()
	defer func() {
		dumpDlMu.Lock()
		delete(dumpDlIP, ip)
		dumpDlAll--
		dumpDlMu.Unlock()
	}()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeContent(w, r, name, st.ModTime(), f)
}

func dumpPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/data" && r.URL.Path != "/data/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var b strings.Builder
	b.WriteString(`<style>.dd{max-width:860px;margin:0 auto;padding:24px 16px 60px}.dd h1{margin:0 0 6px;letter-spacing:-.03em}.dd p,.dd li{color:var(--dim);line-height:1.6}.dd table{width:100%;border-collapse:collapse;margin:16px 0}.dd td,.dd th{padding:9px 10px;border-bottom:1px solid var(--line);text-align:left;font-size:14.5px}.dd code{font-size:13px;word-break:break-all}.dd .big{display:inline-block;margin:6px 0 14px;padding:11px 20px;border-radius:99px;background:var(--acc);color:var(--acc-ink);font-weight:700;text-decoration:none}</style><main class=dd><h1>Daily data dump</h1><p>The pages Flowsearch added in the last 24 hours, once a day, as one compressed file of JSON lines.</p>`)
	ms := dumpMetas()
	if len(ms) == 0 {
		b.WriteString(`<p>The first dump is being prepared. It appears here within about ten minutes of the server starting.</p>`)
	} else {
		fmt.Fprintf(&b, `<a class=big href="/data/latest.jsonl.gz">Download the newest dump (%s)</a><table><tr><th>File</th><th>Pages</th><th>Size</th><th>Made</th></tr>`, dumpSize(ms[0].Bytes))
		for _, m := range ms {
			fmt.Fprintf(&b, `<tr><td><a href="/data/files/%s">%s</a><br><code>sha256 %s</code></td><td>%s</td><td>%s</td><td>%s</td></tr>`, html.EscapeString(m.File), html.EscapeString(m.File), m.SHA256, commas(m.Pages), dumpSize(m.Bytes), m.Created.Format("2 Jan 2006 15:04")+" UTC")
		}
		b.WriteString(`</table>`)
	}
	var all dumpMeta
	if j, err := os.ReadFile(dumpDir + "/everything.json"); err == nil && json.Unmarshal(j, &all) == nil && all.File != "" {
		fmt.Fprintf(&b, `<h2>The whole database</h2><a class=big href="/data/files/%s">Download everything (%s)</a><p>%s pages, made %s. The file comes from Backblaze B2, which sees your IP address when you download it. If that does not work, <a href="/data/files/everything.jsonl.gz?local=1">download it from the Flowsearch server</a>.<br><code>sha256 %s</code></p>`, dumpAll, dumpSize(all.Bytes), commas(all.Pages), all.Created.Format("2 Jan 2006 15:04")+" UTC", all.SHA256)
	}
	b.WriteString(`<h2>What is in it</h2><p>One line for each page: <code>url</code>, <code>host</code>, <code>title</code> and <code>description</code>.</p><h2>Licence</h2><p>The data dumps are licensed under the <a href="https://opendatacommons.org/licenses/odbl/1-0/">Open Database License (ODbL) 1.0</a>.</p><h2>What is left out</h2><ul><li>The text of the pages, forum posts, screenshots and pictures.</li><li>Adult sites and pages.</li></ul><h2>Notes</h2><ul><li>Each dump starts where the one before it stopped, so there are no gaps and no repeats. The first dump holds about the last day of pages.</li><li>Titles and descriptions belong to the sites they come from.</li><li>The newest seven dumps are kept. At most four downloads run at once, one for each address; a download can be resumed.</li></ul></main>`)
	fmt.Fprint(w, page("Daily data dump - Flowsearch", "", b.String()))
}

func init() {
	// starts a dump now; only for a request made on this machine itself (straight to the web server, not through the front or the tunnel)
	http.HandleFunc("/api/dump-run", func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if (host != "127.0.0.1" && host != "::1") || r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Real-Ip") != "" {
			http.NotFound(w, r)
			return
		}
		if dumpRunning.Load() {
			fmt.Fprintln(w, "a dump is already running")
			return
		}
		go dumpRun(r.URL.Query().Get("full") == "1")
		fmt.Fprintln(w, "dump started")
	})
	for _, p := range []string{"/dump", "/dump/"} { // /dump is the same page
		http.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/data", http.StatusFound) })
	}
	http.HandleFunc("/data", dumpPage)
	http.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/data/files/") || r.URL.Path == "/data/latest.jsonl.gz" {
			dumpFile(w, r)
			return
		}
		dumpPage(w, r)
	})
}
