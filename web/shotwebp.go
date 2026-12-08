package main

// WebP copies of the website screenshots, at /shot/<host>.webp.
// The screenshots are JPEG XL files, which Google (and some browsers) cannot show or index. A WebP is made from the JPEG XL the first
// time it is asked for (djxl, then ImageMagick), kept in a cache folder next to the screenshots, and made again when the screenshot
// is newer. If the screenshot is removed (an opt-out), nothing is served and the cached copy is deleted.

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"time"
)

var webpSem = make(chan struct{}, 2) // at most two conversions at once

func serveShotWebp(w http.ResponseWriter, r *http.Request, name, src string) {
	dir := fsShots + "/webp"
	os.MkdirAll(dir, 0o755)
	out := dir + "/" + name + ".webp"
	si, err := os.Stat(src)
	if err != nil {
		os.Remove(out)
		http.NotFound(w, r)
		return
	}
	if oi, err := os.Stat(out); err != nil || oi.ModTime().Before(si.ModTime()) {
		select {
		case webpSem <- struct{}{}:
			defer func() { <-webpSem }()
		case <-r.Context().Done():
			return
		}
		tmpPng, tmpWebp := out+".tmp.png", out+".tmp.webp"
		defer os.Remove(tmpPng)
		defer os.Remove(tmpWebp)
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		if err := exec.CommandContext(ctx, "djxl", src, tmpPng).Run(); err != nil {
			http.Error(w, "could not convert the screenshot", http.StatusBadGateway)
			return
		}
		if err := exec.CommandContext(ctx, "magick", tmpPng, "-resize", "1280x>", "-quality", "82", tmpWebp).Run(); err != nil {
			http.Error(w, "could not convert the screenshot", http.StatusBadGateway)
			return
		}
		if err := os.Rename(tmpWebp, out); err != nil {
			http.Error(w, "could not save the converted screenshot", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, out)
}
