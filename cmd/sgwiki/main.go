// sgwiki is a small service that answers "what is the Wikeutral article for this search?".
//
//	GET /card?q=linux+kernel   ->  {"found":true,"title":...,"extract":<the article's summary>,"url":...,"thumb":...}
//
// It asks our own wiki (Wikeutral) for the best article, checks that the article's title really matches what was
// searched for, and remembers every answer in a JSON-lines file.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

type Card struct {
	Found   bool   `json:"found"`
	Title   string `json:"title,omitempty"`
	Extract string `json:"extract,omitempty"` // the article's summary
	URL     string `json:"url,omitempty"`
	Thumb   string `json:"thumb,omitempty"`
	Source  string `json:"source,omitempty"`
}

type entry struct {
	Key  string `json:"k"`
	Exp  int64  `json:"exp"`
	Card Card   `json:"c"`
}

var (
	mu       sync.Mutex
	cache    = map[string]entry{}
	logFile  *os.File
	client   = &http.Client{Timeout: 4 * time.Second}
	inner    = "http://127.0.0.1:8802"    // where the wiki answers to us
	public   = "http://127.0.0.1:8802" // where the browser reaches it
	imageRe  = regexp.MustCompile(`\[\[Image:([^|\]]+)`)
	cacheKey = "wik3|"

	tunnelLog  = fsUploads + "/stuff/tunnel-wiki.jsonl" // the tunnel's log (cloudflared --output json): one JSON object per line
	tunnelRe   = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)
	tunnelAt   time.Time
	tunnelBase string
)

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func subset(a, b []string) bool { // every word of a is in b
	set := map[string]bool{}
	for _, w := range b {
		set[w] = true
	}
	for _, w := range a {
		if !set[w] {
			return false
		}
	}
	return len(a) > 0
}

// relevant says whether an article fits the search: the title (without a bracket like "(planet)") is made only of
// query words, or the query is only made of title words.
func relevant(query, title string) bool {
	core := title
	if i := strings.Index(core, " ("); i > 0 {
		core = core[:i]
	}
	q, t := words(query), words(core)
	if len(q) == 0 || len(t) == 0 {
		return false
	}
	if subset(t, q) {
		return true
	}
	return subset(q, t) && len(strings.Join(q, "")) >= 4
}

// publicBase is where a browser anywhere can reach Wikeutral: the tunnel's address, or else the LAN address.
// The tunnel says its address in the "message" of one of its JSON log lines.
func publicBase() string {
	mu.Lock()
	defer mu.Unlock()
	if time.Since(tunnelAt) > 30*time.Second {
		tunnelAt = time.Now()
		tunnelBase = ""
		if f, err := os.Open(tunnelLog); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<16), 1<<20)
			for sc.Scan() {
				var l struct {
					Message string `json:"message"`
				}
				if json.Unmarshal(sc.Bytes(), &l) == nil {
					if u := tunnelRe.FindString(l.Message); u != "" {
						tunnelBase = u
					}
				}
			}
			f.Close()
		}
	}
	if tunnelBase != "" {
		return tunnelBase
	}
	return public
}

func getJSON(ctx context.Context, path string, out any) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", inner+path, nil)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return io.ErrUnexpectedEOF
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

func lookup(ctx context.Context, q string) (Card, error) {
	var res struct {
		Results []struct {
			Title   string `json:"title"`
			Summary string `json:"summary"`
		} `json:"results"`
	}
	if err := getJSON(ctx, "/api/search?limit=5&q="+url.QueryEscape(q), &res); err != nil {
		return Card{}, err
	}
	for _, r := range res.Results {
		if strings.TrimSpace(r.Summary) == "" || !relevant(q, r.Title) {
			continue
		}
		c := Card{Found: true, Title: r.Title, Extract: strings.TrimSpace(r.Summary), Source: "Wikipedia",
			// the article came from Wikipedia: "go" opens the article with this title, or the best match
			URL: "https://en.wikipedia.org/wiki/Special:Search?go=Go&search=" + url.QueryEscape(r.Title)}
		// the first picture of the article, if it has one
		var art struct {
			Text string `json:"text"`
		}
		if getJSON(ctx, "/api/article?title="+url.QueryEscape(r.Title), &art) == nil {
			if m := imageRe.FindStringSubmatch(art.Text); m != nil {
				c.Thumb = publicBase() + "/image/" + url.PathEscape(strings.TrimSpace(m[1]))
			}
		}
		return c, nil
	}
	return Card{}, nil // nothing fits
}

func remember(e entry) {
	mu.Lock()
	defer mu.Unlock()
	cache[e.Key] = e
	if logFile != nil {
		b, _ := json.Marshal(e)
		logFile.Write(append(b, '\n'))
	}
}

func card(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := strings.Join(words(r.URL.Query().Get("q")), " ")
	if len(q) < 3 || len(q) > 100 || len(strings.Fields(q)) > 6 {
		json.NewEncoder(w).Encode(Card{})
		return
	}
	key := cacheKey + q
	mu.Lock()
	e, ok := cache[key]
	mu.Unlock()
	if ok && e.Exp > time.Now().Unix() {
		json.NewEncoder(w).Encode(e.Card)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	c, err := lookup(ctx, q)
	if err != nil {
		log.Printf("lookup %q: %v", q, err)
		json.NewEncoder(w).Encode(Card{}) // not remembered: try again next time
		return
	}
	ttl := 10 * time.Minute // our own wiki changes, so answers are kept only briefly
	remember(entry{key, time.Now().Add(ttl).Unix(), c})
	json.NewEncoder(w).Encode(c)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8813", "listen address")
	path := flag.String("cache", fsData + "/wiki-cache.jsonl", "answers are kept here")
	flag.StringVar(&inner, "wiki", inner, "where to reach Wikeutral from here")
	flag.StringVar(&public, "public", public, "where the browser reaches Wikeutral if there is no tunnel")
	flag.StringVar(&tunnelLog, "tunnel-log", tunnelLog, "JSON log of the quick tunnel to Wikeutral")
	flag.Parse()
	if f, err := os.Open(*path); err == nil { // load, dropping what has expired or came from the old source
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<16), 4<<20)
		for sc.Scan() {
			var e entry
			if json.Unmarshal(sc.Bytes(), &e) == nil && e.Exp > time.Now().Unix() && strings.HasPrefix(e.Key, cacheKey) {
				cache[e.Key] = e
			}
		}
		f.Close()
	}
	var keep []byte
	for _, e := range cache {
		b, _ := json.Marshal(e)
		keep = append(keep, append(b, '\n')...)
	}
	os.WriteFile(*path, keep, 0o644)
	var err error
	if logFile, err = os.OpenFile(*path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/card", card)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	log.Printf("sgwiki (Wikeutral) on %s, %d answers remembered", *addr, len(cache))
	log.Fatal((&http.Server{Addr: *addr, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
