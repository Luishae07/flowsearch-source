package main

import (
	"fmt"
	"net/http"
)

// /howto: the two-minute video (without sound) on how to use Flowsearch, made by /media/data/mysearch/howto.

const howtoBody = `<div style="max-width:960px;margin:0 auto;padding:16px">
<h1>How to use Flowsearch</h1>
<video src="/howto.mp4?v=3" controls playsinline muted preload="metadata" style="width:100%;border-radius:12px;background:#000"></video>
<p>Two minutes, no sound. <a href="/howto10h">There is also a 10 hour version</a>.</p>

<h2>Searching</h2>
<p>Type what you are looking for on the <a href="/">home page</a> and press <b>Search</b>. Press <b>/</b> to jump to the search box, or <b>Ctrl K</b> for the quick menu.</p>
<p>Under the results you can narrow them: the coloured buttons filter by kind (news, reference, tutorials and so on), and <b>Narrow to</b> keeps one website. You can also type it yourself: <code>pierogi site:wikipedia.org</code></p>

<h2>Tabs</h2>
<ul>
<li><b>All</b>: web pages</li>
<li><b>Videos</b>: videos, with their preview pictures</li>
<li><b>Shopping</b>: products with prices from amazon.com and amazon.de</li>
<li><b>Images</b>: pictures from NASA and Wikimedia Commons, with their credits</li>
<li><b>Roblox</b>: the Roblox results</li>
<li><b>Forums</b>: posts and comments from forums</li>
<li><b>Stack Overflow</b>: programming questions and answers</li>
<li><b>Packages</b>: npm, Rust and Python packages</li>
<li><b>3D scans</b>: 3D models of places</li>
</ul>

<h2>Privacy scores</h2>
<p>Many results carry a score out of 10. <b>10</b> means no trackers were seen on the website, <b>1</b> means very many. It is a check of what a browser saw, not a promise about everything the company does.</p>

<h2>Site pages</h2>
<p>Every website has its own page, for example <a href="/site/apple.com">apple.com</a>: a screenshot, the privacy score, the pages we know and a search inside that website. <b>Sniff again</b> checks the trackers once more, <b>New screenshot</b> takes a fresh picture.</p>

<h2>More to explore</h2>
<ul>
<li><a href="/screenshots">The Wall</a>: websites photographed by our own robot</li>
<li><a href="/worldmap">World map</a>: websites on a 3D globe</li>
<li><a href="/forum">Flowforum</a>: start a topic or join a community</li>
<li><a href="/privacy">Privacy</a>: what is collected and for how long</li>
</ul></div>`

const howto10hBody = `<div style="max-width:960px;margin:0 auto;padding:16px">
<h1>How to use Flowsearch: 10 hours</h1>
<video src="/howto10h.mp4" controls playsinline muted preload="metadata" style="width:100%;border-radius:12px;background:#000"></video>
<p>The two-minute video, 300 times. No sound. <a href="/howto">The short one</a>.</p></div>`

func init() {
	http.HandleFunc("/howto10h", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page("How to use Flowsearch: 10 hours", "", howto10hBody))
	})
	http.HandleFunc("/howto10h.mp4", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, fsData+"/howto/howto10h.mp4")
	})
	http.HandleFunc("/howto", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page("How to use Flowsearch", "", howtoBody))
	})
	http.HandleFunc("/howto.mp4", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFile(w, r, fsData+"/howto/howto.mp4")
	})
}
