package main

// The Images page (/images?q=): pictures of the NASA Image and Video Library, found through the nasasearch service (port 8872, a disk index), shown with
// their credit line and a link to the NASA page. The pictures come from our own address: the first time somebody looks at one, it is fetched from NASA
// and kept in /media/data/flowsearch-images/nasa (so the visitor never talks to NASA, and the next one gets it from our disk).
//
//	/images?q=apollo+11              the page
//	/images/file/<nasa id>/<size>    one picture; size is thumb, small, medium or large

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const nasaPicDir = "/media/data/flowsearch-images/nasa"

var (
	nasaIDRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,120}$`)
	nasaSizes  = map[string]bool{"thumb": true, "small": true, "medium": true, "large": true}
	nasaGet    = &http.Client{Timeout: 40 * time.Second}
	nasaFetchQ = make(chan struct{}, 4) // four downloads at a time
)

type nasaHit struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
	Extra   string `json:"extra"`
	Meta    struct {
		ID     string `json:"id"`
		Credit string `json:"credit"`
		Date   string `json:"date"`
		Center string `json:"center"`
		// Wikimedia Commons pictures (commonsimages.go)
		File    string `json:"file"`
		License string `json:"license"`
	} `json:"meta"`
}

func nasaSearch(q string, n int) ([]nasaHit, error) {
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1:8872/search?n=" + fmt.Sprint(n) + "&q=" + url.QueryEscape(q))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Results []nasaHit `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
		return nil, err
	}
	return out.Results, nil
}

// nasaPicture serves /images/file/<id>/<size>.
func nasaPicture(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/images/file/"), "/")
	if len(parts) != 2 || !nasaIDRe.MatchString(parts[0]) || !nasaSizes[parts[1]] {
		http.NotFound(w, r)
		return
	}
	id, size := parts[0], parts[1]
	path := filepath.Join(nasaPicDir, id+"~"+size+".jpg")
	if _, err := os.Stat(path); err != nil {
		nasaFetchQ <- struct{}{}
		err := nasaDownload(id, size, path)
		<-nasaFetchQ
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	http.ServeFile(w, r, path)
}

func nasaDownload(id, size, path string) error {
	if err := os.MkdirAll(nasaPicDir, 0o755); err != nil {
		return err
	}
	req, _ := http.NewRequest("GET", "https://images-assets.nasa.gov/image/"+url.PathEscape(id)+"/"+url.PathEscape(id)+"~"+size+".jpg", nil)
	req.Header.Set("User-Agent", "Flowsearch/1.0 (https://flowsearch.org/crawling)")
	resp, err := nasaGet.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("NASA answered %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(nasaPicDir, "download-*.tmp")
	if err != nil {
		return err
	}
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, 40<<20))
	tmp.Close()
	if err != nil || n < 200 {
		os.Remove(tmp.Name())
		return fmt.Errorf("picture not complete")
	}
	return os.Rename(tmp.Name(), path)
}

// imagesPage is /images?q=
func imagesPage(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var b strings.Builder
	b.WriteString(`<style>.ig{display:grid;grid-template-columns:repeat(auto-fill,minmax(210px,1fr));gap:14px}.ig figure{margin:0;border-radius:12px;overflow:hidden;background:var(--card,#f4f4f6);border:1px solid rgba(128,128,128,.25)}` +
		`.ig img{display:block;width:100%;aspect-ratio:4/3;object-fit:cover;background:#8884}.ig figcaption{padding:8px 10px 10px;font-size:13px;line-height:1.35}.ig figcaption a{font-weight:600}.ig .cr{opacity:.75;font-size:12px;margin-top:3px}</style>`)
	b.WriteString(`<main class="wrap">`)
	b.WriteString(pageHead("Images", "Pictures from the NASA Image and Video Library and public-domain photos from Wikimedia Commons, with their credit lines. They are shown from our own server."))
	b.WriteString(`<form action="/images" method="get" style="margin:0 0 16px"><input name="q" value="` + html.EscapeString(q) + `" placeholder="Search pictures" style="width:100%;max-width:520px;padding:10px 12px;font-size:16px"></form>`)
	if q == "" {
		b.WriteString(`<p>Type what you look for, for example <a href="/images?q=apollo+11">apollo 11</a>, <a href="/images?q=hubble+nebula">hubble nebula</a> or <a href="/images?q=mars+rover">mars rover</a>.</p>`)
	} else if hits, err := nasaSearch(q, 48); err != nil {
		b.WriteString(`<p>The picture search is not answering right now. Try again in a moment.</p>`)
	} else if len(hits) == 0 {
		b.WriteString(`<p>No pictures found for <b>` + html.EscapeString(q) + `</b>.</p>`)
	} else {
		b.WriteString(`<div class=ig>`)
		for _, h := range hits {
			id := h.Meta.ID
			if h.Meta.File != "" { // a Wikimedia Commons picture
				line := "Wikimedia Commons · " + h.Meta.Credit + " · " + h.Meta.License
				b.WriteString(`<figure><a href="` + html.EscapeString(h.URL) + `" rel="noopener"><img loading=lazy decoding=async alt="` + html.EscapeString(h.Title) + `" src="/images/commons/` + url.PathEscape(h.Meta.File) + `"></a>` +
					`<figcaption><a href="` + html.EscapeString(h.URL) + `" rel="noopener">` + html.EscapeString(h.Title) + `</a><div class=cr>` + html.EscapeString(line) + `</div></figcaption></figure>`)
				continue
			}
			if !nasaIDRe.MatchString(id) {
				continue
			}
			credit := h.Meta.Credit
			if credit == "" {
				credit = "NASA"
			}
			{ // "NASA/NASA/Aubrey Gemignani" in the older index: every name once
				var seen []string
				for _, p := range strings.Split(credit, "/") {
					p = strings.TrimSpace(p)
					dup := p == ""
					for _, s := range seen {
						if s == p {
							dup = true
						}
					}
					if !dup {
						seen = append(seen, p)
					}
				}
				if len(seen) > 0 {
					credit = strings.Join(seen, " / ")
				}
			}
			line := "Image credit: " + credit
			if len(h.Meta.Date) >= 4 {
				line += " · " + h.Meta.Date[:4]
			}
			if h.Meta.Center != "" {
				line += " · " + h.Meta.Center
			}
			b.WriteString(`<figure><a href="` + html.EscapeString(h.URL) + `" rel="noopener"><img loading=lazy decoding=async alt="` + html.EscapeString(h.Title) + `" src="/images/file/` + url.PathEscape(id) + `/small"></a>` +
				`<figcaption><a href="` + html.EscapeString(h.URL) + `" rel="noopener">` + html.EscapeString(h.Title) + `</a><div class=cr>` + html.EscapeString(line) + `</div></figcaption></figure>`)
		}
		b.WriteString(`</div><p style="margin-top:18px;font-size:13px;opacity:.75">Sources: NASA Image and Video Library (images.nasa.gov) and Wikimedia Commons (public domain and CC0). Credit lines are shown with every picture; the title links to the source page.</p>`)
	}
	b.WriteString(`</main>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page("Images - Flowsearch", q, b.String())))
}
