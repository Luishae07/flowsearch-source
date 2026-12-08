package main

// /static/earth.jpg: the world picture behind the map in the Forums tab of /live (an equirectangular NASA Earth texture, 1024 x 512).
// The file is kept in the data folder, map/earth.jpg.

import "net/http"

func init() {
	http.HandleFunc("/static/earth.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeFile(w, r, fsData+"/map/earth.jpg")
	})
}
