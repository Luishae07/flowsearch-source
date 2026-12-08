package main

// /crawling: the guide to open crawling for flowsearch.org (how to crawl for this site), written for this instance only: the address of the server,
// how to get a token, how to start, the rules. The text is the file crawling.md (in the data folder, or next to this source file); it is read on every
// request, so a change shows at once. The technical guide for running a server of your own is CRAWLING.md in the repository (github.com/Luishae07/flowsearch-source).
//   /crawling      the page            /crawling.md   the Markdown text as it is

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

var crawlingFiles = []string{fsData + "/crawling.md", "/srv/uploads/mysearch/web/crawling.md"}

func crawlingDoc() (string, error) {
	for _, f := range crawlingFiles {
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) != "" {
			return string(b), nil
		}
	}
	return "", fmt.Errorf("the guide could not be loaded")
}

func crawlingPage(w http.ResponseWriter, r *http.Request) {
	doc, err := crawlingDoc()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := mdToHTML(doc)
	if i := strings.Index(html, "<h2"); i > 0 { // the token box goes after the first paragraph, before the first heading
		html = html[:i] + crawlTokenBox + html[i:]
	}
	body := openCrawlCSS + `<div class=oc>` + html + `<p><small><a href="/crawling.md">Markdown version</a></small></p></div>`
	fmt.Fprint(w, page("Help crawl for flowsearch.org - Flowsearch", "", body))
}

func crawlingRaw(w http.ResponseWriter, r *http.Request) {
	doc, err := crawlingDoc()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	fmt.Fprint(w, strings.TrimSpace(doc)+"\n")
}

func init() {
	http.HandleFunc("/crawling", crawlingPage)
	http.HandleFunc("/crawling.md", crawlingRaw)
}
