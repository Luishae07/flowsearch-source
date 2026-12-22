package main

// The sitemap scan, done right when "Scan now" is pressed: the site's robots.txt and the sitemaps it lists (or the usual
// file names) are read side by side through cmd/scanfetch, which sits in the Swiss VPN network and only reaches public
// addresses. The result is saved like the reports of the old Scrapy Cloud job and drawn by sitemapview.go.

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// scanClient talks to scanfetch over its socket.
// (the fetcher may first have to wait for its turn at the VPN, hence the long timeout)
var scanClient = &http.Client{Timeout: 85 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", fsData+"/darkshots/scan.sock")
}}}

var (
	smLine = regexp.MustCompile(`(?im)^\s*sitemap\s*:\s*(\S+)`)
	smLoc  = regexp.MustCompile(`<loc>\s*(?:<!\[CDATA\[)?\s*([^<\]]+?)\s*(?:\]\]>)?\s*</loc>`)
)

func scanGet(ctx context.Context, address string) (int, string) { return scanFetch(ctx, address, "") }

// scanFetch is scanGet with more for the fetcher: "&card=1" reads under the name of the robots.txt cards.
func scanFetch(ctx context.Context, address, extra string) (int, string) {
	if !strings.HasPrefix(address, "https://") && !strings.HasPrefix(address, "http://") {
		return 0, ""
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "http://scanfetch/fetch?url="+url.QueryEscape(address)+extra, nil)
	if err != nil {
		return 0, ""
	}
	res, err := scanClient.Do(req)
	if err != nil {
		return 0, ""
	}
	defer res.Body.Close()
	status, err := strconv.Atoi(res.Header.Get("X-Site-Status"))
	if err != nil {
		return 0, ""
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 12<<20))
	if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b { // a .gz sitemap
		if z, err := gzip.NewReader(bytes.NewReader(body)); err == nil {
			body, _ = io.ReadAll(io.LimitReader(z, 30<<20))
		}
	}
	return status, string(body)
}

func scanLocs(text string) (out []string) {
	for _, m := range smLoc.FindAllStringSubmatch(text, 100000) {
		out = append(out, html.UnescapeString(strings.TrimSpace(m[1])))
	}
	return out
}

func scanNow(site string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out := scanFile{Site: site, Robots: "not reachable", Sitemaps: []scanSM{}}
	code, body := scanGet(ctx, "https://"+site+"/robots.txt")
	out.RobotsCode = code
	var listed []string
	if code == 200 {
		out.RobotsBody, out.Robots = clip(body, 100000), "found" // the robots.txt tab looks for exactly this word
		seen := map[string]bool{}
		for _, m := range smLine.FindAllStringSubmatch(body, 200) {
			if a := m[1]; !seen[a] && (strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://")) {
				seen[a] = true
				listed = append(listed, a)
			}
		}
	} else if code != 0 {
		out.Robots = "missing (the site answered " + strconv.Itoa(code) + ")"
	}
	addresses, guess := listed, len(listed) == 0
	if guess {
		addresses = []string{"https://" + site + "/sitemap.xml", "https://" + site + "/sitemap_index.xml"}
	} else {
		out.FoundBy, out.Listed = "robots", len(listed)
		addresses = addresses[:min(len(addresses), 20)]
	}
	found := make([]*scanSM, len(addresses))
	var wg sync.WaitGroup
	for i, address := range addresses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, text := scanGet(ctx, address)
			head := text[:min(len(text), 3000)]
			e := &scanSM{Addr: address}
			if code != 200 || !strings.Contains(head, "<urlset") && !strings.Contains(head, "<sitemapindex") {
				if guess {
					return
				}
				switch {
				case code == 0:
					e.Error = "not reachable"
				case code != 200:
					e.Error = "the site answered " + strconv.Itoa(code)
				default:
					e.Error = "this is not a sitemap"
				}
				found[i] = e
				return
			}
			locs := scanLocs(text)
			e.Total, e.Index = len(locs), strings.Contains(head, "<sitemapindex")
			if !e.Index {
				e.Locs = locs[:min(len(locs), 100)]
			} else {
				e.Children = make([]scanChild, min(len(locs), 50))
				var inner sync.WaitGroup
				for n := range e.Children {
					e.Children[n].Addr = locs[n]
					if n < 10 { // the first ten are opened and counted
						inner.Add(1)
						go func() {
							defer inner.Done()
							code, text := scanGet(ctx, locs[n])
							if code != 200 {
								e.Children[n].Error = "did not answer"
								return
							}
							total := len(scanLocs(text))
							e.Children[n].Total = &total
						}()
					}
				}
				inner.Wait()
			}
			found[i] = e
		}()
	}
	wg.Wait()
	for _, e := range found {
		if e != nil {
			out.Sitemaps = append(out.Sitemaps, *e)
		}
	}
	if guess && len(out.Sitemaps) > 0 {
		out.FoundBy = "guess"
	}
	out.Scanned = time.Now().UTC().Format(time.RFC3339)
	b, err := json.Marshal(out)
	if err != nil {
		return
	}
	os.MkdirAll(scanDir, 0o755)
	if os.WriteFile(scanDir+site+".new", b, 0o644) == nil {
		os.Rename(scanDir+site+".new", scanDir+site+".json")
	}
}
