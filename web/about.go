package main

// The public face of the site now that it has a domain: the About page, a friendly 404 page, the link-preview picture (/og.png) and the home page tagline.

import (
	"bytes"
	"fmt"
	"net/http"
	"os/exec"
	"sync"
)

// homeTagline: the sentence under the logo (the AI sentence only while the AI answers are on).
func homeTagline() string {
	if aiEnabled() {
		return "Search the web without being tracked. Ask a question and get an answer with sources."
	}
	return "Search the web, forums and website screenshots, without being tracked."
}

func aboutPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	pages, sites := ix.NDocs(), ix.Sites()
	fmt.Fprint(w, proseShell("About - Flowsearch", fmt.Sprintf(`<h1>About Flowsearch</h1>
<p class=sub>An independent, open source search engine with its own crawler and its own index.</p>
<h2>What it is</h2>
<p>Flowsearch looks at the web itself instead of asking another search engine. Right now it knows <b>%s pages</b> on <b>%s websites</b>. It searches web pages, forums (Lemmy and Discourse), videos, shopping and Roblox games, shows small previews of websites, and has a free JSON API for anybody who wants to build with it.</p>
<h2>How it works</h2>
<ul>
<li><b>Crawling.</b> A crawler named MySearchBot reads public pages and follows links. It obeys <code>robots.txt</code>, skips sites that ask not to be photographed or used, and never reads private pages.</li>
<li><b>Index.</b> The words of every page go into an index on Flowsearch's own server, so a search never leaves it, and no other search engine is asked.</li>
<li><b>Ranking.</b> Pages are scored by how well they match, and an AI model puts the best results in order and can add a box of forum posts, products, videos or games when they fit the search.</li>
<li><b>Spelling.</b> Typos are fixed with a dictionary on the server.</li>
</ul>
<h2>No tracking, no ads</h2>
<p>There are no ads, no analytics scripts and no visitor profiles. What is stored, and for how long, is listed piece by piece on the <a href="/privacy">privacy page</a>.</p>
<h2>Open source</h2>
<p>The code is open source under the AGPL-3.0: <a href="https://github.com/Luishae07/flowsearch-source">github.com/Luishae07/flowsearch-source</a>. Anybody can run their own copy.</p>
<p>Flowsearch runs on <a href="https://www.kernel.org/">Linux</a> and <a href="https://www.debian.org/">Debian</a>, and is written in <a href="https://go.dev/">Go</a>. Thank you to everybody who makes them.</p>
<p>The icon (the globe with a dot on Berlin) is free for everybody under <a href="https://creativecommons.org/publicdomain/zero/1.0/">CC0</a> (public domain): use it, change it and share it, no credit needed. It is drawn from the country shapes of <a href="https://www.naturalearthdata.com/">Natural Earth</a> (also public domain). Please do not use it to pass as Flowsearch.</p>
<p>Leo the lion and Oink the pig are © Flowsearch under the <a href="https://creativecommons.org/licenses/by-nc-nd/4.0/">Creative Commons Attribution-NonCommercial-NoDerivatives 4.0 International Public License</a> (CC BY-NC-ND 4.0): you may share them with credit to Flowsearch, not for commercial use, and without changes.</p>
<h2>Build with it</h2>
<p>The <a href="/developers">API</a> (free, with keys for more requests), the <a href="/data">daily data dump</a> and the <a href="https://mcp.flowsearch.org">MCP server</a> for AI assistants are open to everybody. The <a href="/terms">terms of use</a> apply.</p>
<h2>For website owners</h2>
<p>Flowsearch follows <code>robots.txt</code>. In the <a href="/webmaster">webmaster tools</a>, the owner of a site can add it, check how Flowsearch sees it, and remove it. A page that shows personal information can be removed by anybody at <a href="/webmaster/remove">/webmaster/remove</a>, with no account. Pages called Impressum or Imprint are never shown.</p>
<h2>Who runs it</h2>
<p>The person responsible is named in the <a href="/impressum.txt">Impressum</a>, which also has the address for questions and requests.</p>`,
		commas(pages), commas(sites))))
}

// notFound: a 404 page with a search box instead of two words.
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, page("Page not found - Flowsearch", "", `<main class=wrap style="max-width:640px;margin:0 auto;text-align:center;padding-top:40px"><h1 style="font-size:46px;letter-spacing:-.04em;margin:0">404</h1>
<p style="color:var(--dim);font-size:18px;margin:6px 0 20px">There is nothing at this address. Try a search instead:</p>`+searchForm("", "Search Flowsearch", true)+`
<p style="color:var(--dim);margin-top:22px"><a href="/">Home</a> · <a href="/screenshots">Screenshots</a> · <a href="/about">About</a> · <a href="/developers">API</a></p></main>`))
}

// /og.png: the picture that shows when a link to Flowsearch is shared (made once with ImageMagick, then kept in memory).
var (
	ogMu  sync.Mutex
	ogPNG []byte
)

func ogImage(w http.ResponseWriter, r *http.Request) {
	ogMu.Lock()
	if ogPNG == nil {
		var out, errb bytes.Buffer
		cmd := exec.Command("convert", "-size", "1200x630", "gradient:#0b0d12-#1b1230",
			"-font", "DejaVu-Sans-Bold", "-fill", "#ffb347", "-pointsize", "128", "-gravity", "center", "-annotate", "+0-70", "Flowsearch",
			"-font", "DejaVu-Sans", "-fill", "#eaedf4", "-pointsize", "42", "-annotate", "+0+60", "An independent, open source search engine",
			"-fill", "#8b95a8", "-pointsize", "32", "-annotate", "+0+135", "no tracking · no ads · flowsearch.org", "png:-")
		cmd.Stdout, cmd.Stderr = &out, &errb
		if cmd.Run() == nil && out.Len() > 1000 {
			ogPNG = out.Bytes()
		}
	}
	b := ogPNG
	ogMu.Unlock()
	if b == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(b)
}

func init() {
	http.HandleFunc("/about", aboutPage)
	http.HandleFunc("/og.png", ogImage)
}
