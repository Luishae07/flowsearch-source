package main

// /meshlib/: the 3D scan loader and the scan lists of the Mesh Atlas, served from here so that /worldmap can load them
// as its own files. Only the named files and the loader's vendor folder are handed out.

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var meshFiles = map[string]bool{"meshlayer.js": true, "tiles3d.js": true, "surface.js": true, "lod2.js": true, "scans.json": true, "sources.json": true}

func meshlib(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/meshlib/")
	if !meshFiles[name] && !strings.HasPrefix(name, "vendor/") && !strings.HasPrefix(name, "models/") {
		http.NotFound(w, r)
		return
	}
	file := filepath.Join(meshDir, filepath.FromSlash(name))
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	switch path.Ext(name) {
	case ".js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".wasm":
		w.Header().Set("Content-Type", "application/wasm")
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeFile(w, r, file)
}

func init() { http.HandleFunc("/meshlib/", meshlib) }
