// trackerlist builds /media/data/mysearch/tracker-domains.json for the privacy grade of search results (web/trackrate.go).
//
// The lists are EasyList (advertising) and EasyPrivacy (tracking) from https://easylist.to, which are free to use under CC BY-SA 3.0 (or GPLv3):
// the credit is printed on the privacy page. Only the plain domain rules are used, the ones that look like  ||example.com^  (a rule with a path, a
// wildcard or a domain= condition says something about one page, not about the company).
//
//	go run ./cmd/trackerlist -out /media/data/mysearch/tracker-domains.json
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

var lists = []struct{ kind, url string }{
	{"ad", "https://easylist.to/easylist/easylist.txt"},
	{"track", "https://easylist.to/easylist/easyprivacy.txt"},
	// the other lists uBlock Origin has switched on: its own privacy filters (GPLv3) and Peter Lowe's ad and tracking servers
	{"track", "https://ublockorigin.github.io/uAssets/filters/privacy.txt"},
	{"ad", "https://pgl.yoyo.org/adservers/serverlist.php?hostformat=adblockplus&showintro=0&mimetype=plaintext"},
}

func domainsOf(r io.Reader) map[string]bool {
	out := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(l, "||") || strings.HasPrefix(l, "@@") {
			continue
		}
		l = l[2:]
		opts := ""
		if i := strings.Index(l, "$"); i >= 0 {
			opts, l = l[i+1:], l[:i]
		}
		if strings.Contains(opts, "domain=") || strings.Contains(opts, "~third-party") {
			continue
		}
		end := strings.IndexAny(l, "^/*:?")
		if end >= 0 {
			if l[end] != '^' || end != len(l)-1 { // a rule for a path or with a wildcard: not a whole domain
				continue
			}
			l = l[:end]
		}
		l = strings.ToLower(l)
		if !strings.Contains(l, ".") || strings.ContainsAny(l, " ,|") || len(l) > 100 {
			continue
		}
		out[l] = true
	}
	return out
}

func main() {
	outPath := flag.String("out", "tracker-domains.json", "where to write the list")
	flag.Parse()
	res := map[string][]string{}
	for _, li := range lists {
		req, _ := http.NewRequest("GET", li.url, nil)
		req.Header.Set("User-Agent", "flowsearch-trackerlist/1.0")
		resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		set := domainsOf(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || len(set) < 100 {
			fmt.Fprintf(os.Stderr, "error: %s answered %d with %d domains\n", li.url, resp.StatusCode, len(set))
			os.Exit(1)
		}
		for d := range set {
			res[li.kind] = append(res[li.kind], d)
		}
		sort.Strings(res[li.kind])
		fmt.Printf("%s: %d domains\n", li.kind, len(res[li.kind]))
	}
	b, _ := json.Marshal(res)
	tmp := *outPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := os.Rename(tmp, *outPath); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("written:", *outPath)
}
