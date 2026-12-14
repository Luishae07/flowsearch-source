package main

// /winui/: Flowsearch in a Windows-app look, made with Uno Platform (source: /srv/uploads/flowsearch-winui, built with
// "dotnet publish"; the built files are in <data>/winui). The build has a .br copy of each file, sent to browsers that
// take it.

import (
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
)

func init() {
	for ext, kind := range map[string]string{".wasm": "application/wasm", ".dat": "application/octet-stream", ".blat": "application/octet-stream", ".dll": "application/octet-stream"} {
		mime.AddExtensionType(ext, kind)
	}
	root := fsData + "/winui"
	files := http.StripPrefix("/winui/", http.FileServer(http.Dir(root)))
	http.HandleFunc("/winui/", func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/winui/"))
		if name == "/" {
			files.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Header.Get("Accept-Encoding"), "br") {
			if _, err := os.Stat(root + name + ".br"); err == nil {
				if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
					w.Header().Set("Content-Type", kind)
				} else {
					w.Header().Set("Content-Type", "application/octet-stream")
				}
				w.Header().Set("Content-Encoding", "br")
				w.Header().Set("Vary", "Accept-Encoding")
				http.ServeFile(w, r, root+name+".br")
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}
