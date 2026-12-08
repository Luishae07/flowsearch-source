package main

// The script of the forum galaxy on the Queue tab of /live (queuegalaxy.js). Raise ?v= in live2.go after changing it:
// Cloudflare keeps .js files.

import (
	_ "embed"
	"net/http"
)

//go:embed queuegalaxy.js
var queueGalaxyJS []byte

func init() {
	http.HandleFunc("/queue-galaxy.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Write(queueGalaxyJS)
	})
}
