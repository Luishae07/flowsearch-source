package main

// /meshlib/: CesiumJS, the scan lists and the own models of the Mesh Atlas, served from here so that /worldmap can load
// them as its own files. Only the two lists and the cesium and models folders are handed out.

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var meshFiles = map[string]bool{"scans.json": true, "sources.json": true}

func meshlib(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/meshlib/")
	if !meshFiles[name] && !strings.HasPrefix(name, "cesium/") &&!strings.HasPrefix(name, "models/") {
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

// /satmodels/: NASA's 3D models of satellites, for the globe
func satModels(w http.ResponseWriter, r *http.Request) {
	name := path.Base(r.URL.Path)
	if path.Ext(name) != ".glb" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "model/gltf-binary")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, filepath.Join(fsData, "satmodels", name))
}

func init() {
	http.HandleFunc("/meshlib/", meshlib)
	http.HandleFunc("/satmodels/", satModels)
}
