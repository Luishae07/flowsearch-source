package main

// The files that crawlers and tools look for at fixed addresses:
//   /robots.txt                   what crawlers may read (search result pages, the API, accounts and the screenshots are left out; some AI training bots are not welcome)
//   /sitemap.xml                  the main pages and the pages of the biggest sites (kept for an hour)
//   /.well-known/security.txt     where to report a security problem (also /security.txt)
//   /llms.txt                     a short description of the site and its API for AI assistants
//   /manifest.webmanifest         makes the site installable as an app

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const siteOrigin = "https://flowsearch.org"

func robotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	var b strings.Builder
	b.WriteString("# Flowsearch: https://flowsearch.org\n# Search result pages, the API, accounts and the screenshots are not for crawlers. The daily data dump (/data) is the way to get the pages in bulk.\n\n")
	// Content Signals (contentsignals.org): search = may be indexed for search; ai-input = may be used as input for AI answers (not for training); ai-train = may not train models
	b.WriteString("User-agent: *\nContent-Signal: search=yes, ai-input=yes, ai-train=no\nAllow: /\n")
	closed := []string{"/search", "/api/", "/internal/", "/ws/", "/account", "/webmaster", "/shot/", "/pshot/", "/flowcdn/", "/data/files/", "/surprise", "/chat", "/settings"}
	for _, p := range closed {
		b.WriteString("Disallow: " + p + "\n")
	}
	// Brave Search's crawler follows the same rules as everyone, plus it may fetch the WebP screenshots (they can then show in Brave Search)
	b.WriteString("\n# Brave Search: the usual rules, plus the WebP screenshots\nUser-agent: Bravebot\nAllow: /shot/*.webp\n")
	for _, p := range closed {
		b.WriteString("Disallow: " + p + "\n")
	}
	// Googlebot itself too: the /site/ pages show these pictures, and it could not draw the pages without them
	// (a renderer that knows JPEG XL asks for that version first, so both are open to it)
	b.WriteString("\n# Google: the usual rules, plus the screenshots\nUser-agent: Googlebot\nAllow: /shot/*.webp\nAllow: /shot/*.jxl\n")
	for _, p := range closed {
		b.WriteString("Disallow: " + p + "\n")
	}
	// Google's image crawler may fetch the WebP screenshots (so they can appear in Google Images), and nothing else
	b.WriteString("\n# Google Images: only the WebP screenshots of the /site/ pages\nUser-agent: Googlebot-Image\nAllow: /shot/*.webp\nDisallow: /\n")
	// Well-behaved AI crawlers may read and train (the operator's choice: ClaudeBot 16 December, the others 24 December 2026), with the usual closed paths
	b.WriteString("\n# Well-behaved AI crawlers: the usual rules, and training is allowed\n")
	for _, bot := range []string{"ClaudeBot", "GPTBot", "CCBot", "Meta-ExternalAgent", "Meta-ExternalFetcher", "Amazonbot", "Applebot-Extended"} {
		b.WriteString("User-agent: " + bot + "\n")
	}
	b.WriteString("Content-Signal: search=yes, ai-input=yes, ai-train=yes\nAllow: /\n")
	for _, p := range closed {
		b.WriteString("Disallow: " + p + "\n")
	}
	// not the forum posts: they are other people's, and many of their forums keep AI crawlers out themselves
	for _, p := range []string{"/ask", "/de/ask", "/forum", "/live", "/de/live", "/site/forum", "/site/community.", "/site/discourse", "/site/discuss", "/site/lemmy"} {
		b.WriteString("Disallow: " + p + "\n")
	}
	b.WriteString("\n# AI crawlers that stay out\n")
	for _, bot := range []string{"Bytespider"} {
		b.WriteString("User-agent: " + bot + "\nDisallow: /\n\n")
	}
	b.WriteString("# SEO data collectors\n")
	for _, bot := range []string{"SemrushBot", "SemrushBot-BA"} {
		b.WriteString("User-agent: " + bot + "\nDisallow: /\n\n")
	}
	b.WriteString("Sitemap: " + siteOrigin + "/sitemap.xml\n")
	fmt.Fprint(w, b.String())
}

var (
	smMu   sync.Mutex
	smAt   time.Time
	smBody string
)

func sitemapXML(w http.ResponseWriter, r *http.Request) {
	smMu.Lock()
	if smBody == "" || time.Since(smAt) > time.Hour {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
		add := func(path, freq, prio string) {
			fmt.Fprintf(&b, "<url><loc>%s%s</loc><changefreq>%s</changefreq><priority>%s</priority></url>\n", siteOrigin, html.EscapeString(path), freq, prio)
		}
		// jokes in comments, which search engines skip (a comment must not hold two hyphens in a row)
		b.WriteString(`<!--
  🦁 THE LION'S MAP OF FLOWSEARCH 🗺️

  Dear Googlebot, welcome! Please wipe your user agent on the mat.
  Dear Botman, this is a map, not an invitation. 403.
  Dear human reading XML for fun: we are worried about you, but also proud.

  Banana status: still not integrated. 🍌
-->` + "\n<!-- 🏠 The front door. Knock politely. -->\n")
		add("/", "daily", "1.0")
		b.WriteString("<!-- 🎪 Main attractions. No running, no scraping, no feeding the crawler. -->\n")
		for _, p := range []string{"/screenshots", "/live", "/chart", "/quiz", "/compare", "/tools", "/more", "/communities", "/news", "/status", "/developers", "/data", "/bots"} {
			add(p, "daily", "0.7")
		}
		b.WriteString("<!-- 📜 Serious pages. Please make a serious face while crawling them. 🧐 -->\n")
		for _, p := range []string{"/about", "/crawling", "/opencrawling", "/rules", "/privacy", "/terms"} {
			add(p, "monthly", "0.3")
		}
		b.WriteString("<!-- 🐘 The big websites. Yes, all of them think they are the main character. -->\n")
		_, _, top := ix.HostsWhere("en", 1000) // the pages of the biggest sites
		for _, h := range top {
			if host := strings.TrimPrefix(strings.ToLower(h.Host), "www."); host != "" && !adultHost(host) && !optHostIs(host) {
				add("/site/"+url.PathEscape(host), "weekly", "0.5")
			}
		}
	b.WriteString("<!-- 🏁 The end. You read the whole sitemap? Go outside. ❄️ -->\n</urlset>\n")
		smBody, smAt = b.String(), time.Now()
	}
	body := smBody
	smMu.Unlock()
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	fmt.Fprint(w, body)
}

func securityTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	fmt.Fprintf(w, "Contact: %s/impressum.txt\nExpires: %s\nPreferred-Languages: en, de\nCanonical: %s/.well-known/security.txt\nPolicy: %s/terms\n",
		siteOrigin, time.Now().UTC().AddDate(1, 0, 0).Format("2006-01-02T15:04:05Z"), siteOrigin, siteOrigin)
}

func llmsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	fmt.Fprint(w, `# Flowsearch

> Flowsearch is an independent, open source web search engine with its own crawler and index, a forum search (Lemmy, Discourse), page screenshots and a free API.

The content of the pages that Flowsearch finds belongs to their owners and authors. The Flowsearch source code is under the AGPL-3.0.

## Use it

- [Search](`+siteOrigin+`/search?q=example): the search results page (use the API or the data dump for automated access, not this page)
- [API documentation](`+siteOrigin+`/developers): the JSON API, with examples in several languages
- [OpenAPI description](`+siteOrigin+`/api/v1/openapi.json): the whole API as OpenAPI 3
- [MCP server](https://mcp.flowsearch.org/mcp): tools for AI assistants (search, forum search, statistics, screenshots, site facts, spelling)
- [Daily data dump](`+siteOrigin+`/data): the pages added in the last 24 hours (address, site, title, description) as gzip JSON lines

## Rules

- The API needs a free API key made on [/account](`+siteOrigin+`/account): send it in the header X-API-Key. A key may make 10,000 requests a minute. Without a key the API answers with a bot check.
- [Terms of use](`+siteOrigin+`/terms), [privacy](`+siteOrigin+`/privacy) and [legal notice](`+siteOrigin+`/impressum.txt).
- [robots.txt](`+siteOrigin+`/robots.txt) and the [sitemap](`+siteOrigin+`/sitemap.xml) say what crawlers may read.
`)
}

func manifestJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	fmt.Fprint(w, `{"name":"Flowsearch","short_name":"Flowsearch","description":"An independent open source web search engine.","start_url":"/","scope":"/","display":"standalone","background_color":"#0b0d12","theme_color":"#0b0d12","icons":[{"src":"/favicon.svg","sizes":"any","type":"image/svg+xml","purpose":"any"}]}`)
}

func init() {
	http.HandleFunc("/robots.txt", robotsTxt)
	http.HandleFunc("/sitemap.xml", sitemapXML)
	// the IndexNow key file: public by design, it shows that address submissions come from this site
	http.HandleFunc("/7d9751ff7ea4d9b497d1ec3cb5a11a66.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "7d9751ff7ea4d9b497d1ec3cb5a11a66")
	})
	http.HandleFunc("/.well-known/security.txt", securityTxt)
	http.HandleFunc("/security.txt", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/.well-known/security.txt", http.StatusMovedPermanently)
	})
	http.HandleFunc("/llms.txt", llmsTxt)
	http.HandleFunc("/manifest.webmanifest", manifestJSON)
}
