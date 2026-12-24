// atlaspins: where on the world map do the websites we have screenshots of belong? Wikidata (CC0) knows the headquarters of many of
// them. Writes <data>/atlas.json for /worldmap. People (Q5) are left out, so nobody's home gets a pin. Run by hand:
//
//	go run ./cmd/atlaspins
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pagesDir = "/media/data/flowsearch-wmshots/pages"
	outFile  = "/media/data/mysearch/atlas.json"
)

type pin struct {
	Host  string   `json:"host"`
	Name  string   `json:"name"`
	Place string   `json:"place,omitempty"`
	Lat   float64  `json:"lat"`
	Lon   float64  `json:"lon"`
	QID   string   `json:"qid"`
	Shots []string `json:"shots"` // up to 6 picture addresses
	Pages int      `json:"pages"`
	rank  int
}

var hostRe = regexp.MustCompile(`^[a-z0-9.-]+\.[a-z]{2,}$`)
var pointRe = regexp.MustCompile(`Point\(([-0-9.eE]+) ([-0-9.eE]+)\)`)

func clean(h string) string { return strings.TrimPrefix(strings.ToLower(h), "www.") }

func main() {
	shots := map[string][]string{} // site -> pictures
	count := map[string]int{}
	for _, d := range []string{"/media/data/flowsearch-wmshots", "/media/data/flowsearch-shots"} {
		m, _ := filepath.Glob(d + "/*.jxl")
		for _, p := range m {
			h := strings.TrimSuffix(filepath.Base(p), ".jxl")
			if c := clean(h); hostRe.MatchString(c) && len(shots[c]) == 0 {
				shots[c] = []string{"/shot/" + h + ".jxl"}
				count[c] = 1
			}
		}
	}
	f, err := os.Open(pagesDir + "/index.jsonl")
	if err != nil {
		log.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	seen := map[string]bool{}
	for sc.Scan() {
		var l struct{ K, U string }
		if json.Unmarshal(sc.Bytes(), &l) != nil || seen[l.K] {
			continue
		}
		seen[l.K] = true
		u, err := url.Parse(l.U)
		if err != nil {
			continue
		}
		if _, err := os.Stat(pagesDir + "/" + l.K + ".jxl"); err != nil {
			continue
		}
		if h := clean(u.Hostname()); hostRe.MatchString(h) {
			count[h]++
			if len(shots[h]) < 6 {
				shots[h] = append(shots[h], "/pshot/"+l.K+".jxl")
			}
		}
	}
	f.Close()

	var hosts []string
	for h := range shots {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)
	log.Printf("%d sites have pictures", len(hosts))
	pins := map[string]*pin{}
	client := &http.Client{Timeout: 65 * time.Second}
	var mu sync.Mutex
	var wg sync.WaitGroup
	turn := make(chan struct{}, 5) // five questions at once: the most the public query service allows
	for i := 0; i < len(hosts); i += 80 {
		wg.Add(1)
		turn <- struct{}{}
		go func(i int) {
			defer func() { <-turn; wg.Done() }()
			got := map[string]*pin{}
			err := ask(client, hosts[i:min(i+80, len(hosts))], got)
			if err != nil { // one more try after a pause, for "too many requests" and time-outs
				time.Sleep(20 * time.Second)
				err = ask(client, hosts[i:min(i+80, len(hosts))], got)
			}
			if err != nil {
				log.Printf("batch at %d: %v", i, err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for h, p := range got {
				if old := pins[h]; old == nil || p.rank > old.rank {
					pins[h] = p
				}
			}
			log.Printf("batch at %d done, %d pins so far", i, len(pins))
		}(i)
	}
	wg.Wait()
	var out []*pin
	for h, p := range pins {
		p.Shots, p.Pages = shots[h], count[h]
		out = append(out, p)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Host < out[b].Host })
	b, _ := json.Marshal(out)
	if err := os.WriteFile(outFile+".tmp", b, 0o644); err != nil {
		log.Fatal(err)
	}
	os.Rename(outFile+".tmp", outFile)
	log.Printf("%d of %d sites got a pin -> %s", len(out), len(hosts), outFile)
}

func ask(client *http.Client, hosts []string, pins map[string]*pin) error {
	var v strings.Builder
	for _, h := range hosts {
		for _, pre := range []string{"https://", "https://www.", "http://", "http://www."} {
			fmt.Fprintf(&v, "<%s%s> <%s%s/> ", pre, h, pre, h)
		}
	}
	q := `SELECT ?u ?item ?itemLabel ?placeLabel ?coord ?links ?hq WHERE {
  VALUES ?u { ` + v.String() + `}
  ?item wdt:P856 ?u; wikibase:sitelinks ?links.
  FILTER NOT EXISTS { ?item wdt:P31 wd:Q5 }
  { ?item p:P159 ?st. ?st ps:P159 ?place. FILTER NOT EXISTS { ?st pq:P582 ?end }
    OPTIONAL { ?st pq:P625 ?c1 } OPTIONAL { ?place wdt:P625 ?c2 } BIND(COALESCE(?c1, ?c2) AS ?coord) BIND(1 AS ?hq) }
  UNION { ?item wdt:P625 ?coord. BIND(0 AS ?hq) }
  SERVICE wikibase:label { bd:serviceParam wikibase:language "en,mul,de". }
}`
	req, _ := http.NewRequest("POST", "https://query.wikidata.org/sparql", strings.NewReader(url.Values{"query": {q}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/sparql-results+json")
	req.Header.Set("User-Agent", "FlowsearchAtlas/1.0 (+https://flowsearch.org/bots)")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("Wikidata answered %d", res.StatusCode)
	}
	var out struct {
		Results struct {
			Bindings []map[string]struct{ Value string }
		}
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&out); err != nil {
		return err
	}
	for _, r := range out.Results.Bindings {
		u, err := url.Parse(r["u"].Value)
		m := pointRe.FindStringSubmatch(r["coord"].Value)
		if err != nil || m == nil {
			continue
		}
		lon, _ := strconv.ParseFloat(m[1], 64)
		lat, _ := strconv.ParseFloat(m[2], 64)
		links, _ := strconv.Atoi(r["links"].Value)
		hq, _ := strconv.Atoi(r["hq"].Value)
		rank := links*2 + hq // the best known thing with this website; its headquarters before its own point
		h := clean(u.Hostname())
		if old := pins[h]; old == nil || rank > old.rank {
			qid := r["item"].Value
			pins[h] = &pin{Host: h, Name: r["itemLabel"].Value, Place: r["placeLabel"].Value, Lat: lat, Lon: lon,
				QID: qid[strings.LastIndex(qid, "/")+1:], rank: rank}
		}
	}
	return nil
}
