package main

// The description of a page for search engines and link previews: <meta name=description>, Open Graph and Twitter tags in the head of every page, and, on
// the home page, structured data (schema.org WebSite) that tells Google the name of the site. Without a description, Google makes a snippet from whatever text
// it finds on the page (for the home page that was the tile texts).

import (
	"html"
	"strings"
)

const defaultDescription = "Flowsearch is an independent, open source web search engine with its own crawler and index. Search the web, forums and website screenshots, without tracking."

var pageDescriptions = []struct{ prefix, desc string }{
	{"About - ", "About Flowsearch: an independent, open source search engine with its own crawler and index, no ads and no tracking."},
	{"Screenshots - ","Screenshots of the websites that Flowsearch knows: browse, search and open previews of pages from all over the web."},
	{"Flowsearch API", "A free JSON API for Flowsearch: search, suggestions, spelling, site facts, statistics and daily data dumps, with examples in several languages."},
	{"Daily data dump", "The pages Flowsearch added in the last 24 hours, once a day, as one compressed file: address, site, title and description."},
	{"Privacy - ", "What data Flowsearch collects, why, and how long it stays. No tracking and no ads."},
	{"Datenschutz - ", "Welche Daten Flowsearch sammelt, wozu und wie lange sie bleiben. Kein Tracking und keine Werbung."},
	{"Terms of use - ", "The terms of use of flowsearch.org: what can be done, what cannot, and what happens with data."},
	{"Account - ", "An account for API keys for the Flowsearch API."},
}

// metaFor returns the head tags for a page with this title.
func metaFor(title string) string {
	desc := defaultDescription
	for _, p := range pageDescriptions {
		if strings.HasPrefix(title, p.prefix) {
			desc = p.desc
			break
		}
	}
	d, t := html.EscapeString(desc), html.EscapeString(title)
	s := `<meta name=description content="` + d + `">` +
		`<meta property=og:site_name content=Flowsearch><meta property=og:type content=website><meta property=og:title content="` + t + `"><meta property=og:description content="` + d + `">` +
		`<meta property=og:image content="https://flowsearch.org/og.png"><meta property=og:image:width content=1200><meta property=og:image:height content=630>` +
		`<meta name=twitter:card content=summary_large_image><meta name=twitter:title content="` + t + `"><meta name=twitter:description content="` + d + `"><meta name=twitter:image content="https://flowsearch.org/og.png">` +
		`<meta name=theme-color content="#0b0d12">`
	if title == "Flowsearch" { // the home page
		s += `<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebSite","name":"Flowsearch","alternateName":"flowsearch.org","url":"https://flowsearch.org/","description":"` +
			strings.ReplaceAll(defaultDescription, `"`, `\"`) + `","potentialAction":{"@type":"SearchAction","target":"https://flowsearch.org/search?q={search_term_string}","query-input":"required name=search_term_string"}}</script>`
	}
	return s
}
