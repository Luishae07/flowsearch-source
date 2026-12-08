package main

// /impressum.txt: the legal notice, as a plain text file (no page around it). The text is a file that the operator wrote and is shown exactly as it is
// written there: impressum.txt in the data folder, or, if that is missing, Impressum.txt next to this source file. It is read on every request, so a
// change in the file shows at once.

import (
	"net/http"
	"os"
	"strings"
)

var impressumFiles = []string{fsData + "/impressum.txt", "/srv/uploads/mysearch/web/Impressum.txt"}

func impressumTxt(w http.ResponseWriter, r *http.Request) {
	for _, f := range impressumFiles {
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) != "" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(b)
			return
		}
	}
	http.NotFound(w, r)
}

func init() { http.HandleFunc("/impressum.txt", impressumTxt) }
