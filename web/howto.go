package main

import (
	"fmt"
	"net/http"
)

// /howto: the two-minute video (without sound) on how to use Flowsearch, made by /media/data/mysearch/howto.

const howtoBody = `<div style="max-width:960px;margin:0 auto;padding:16px">
<h1>How to use Flowsearch</h1>
<video src="/howto.mp4?v=3" controls playsinline muted preload="metadata" style="width:100%;border-radius:12px;background:#000"></video>
<p>Two minutes, no sound: searching, the tabs, privacy scores, site pages, screenshots, the world map and the forum.</p></div>`

func init() {
	http.HandleFunc("/howto", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page("How to use Flowsearch", "", howtoBody))
	})
	http.HandleFunc("/howto.mp4", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFile(w, r, fsData+"/howto/howto.mp4")
	})
}
