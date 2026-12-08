package main

// /terms and /terms.txt: the terms of use. The text is a plain text file written by the operator (terms.txt in the data folder, or, if that is missing,
// terms.txt next to this source file); it is read on every request, so a change shows at once.
//   * /terms.txt   the file as it is, as plain text
//   * /terms       the same text as a page: a block with one short line and no full stop is a heading, a block of several lines is a list, the rest
//                  are paragraphs; a first line that ends in "!" (the greeting) goes under the main heading.

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var termsFiles = []string{fsData + "/terms.txt", "/srv/uploads/mysearch/web/terms.txt"}

// the German terms: terms.de.txt in the data folder, or next to this source file. German visitors (and /terms.de.txt) get this one.
var termsFilesDE = []string{fsData + "/terms.de.txt", "/srv/uploads/mysearch/web/terms.de.txt"}

func termsText() string { return termsTextLang(false) }

func termsTextLang(de bool) string {
	files := termsFiles
	if de {
		files = termsFilesDE
	}
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) != "" {
			return strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n"))
		}
	}
	return ""
}

// termsDE: is the German text wanted? /terms.de.txt always; /terms and /terms.txt for German visitors (the language of the site, or ?lang=de); ?lang=en forces English.
func termsDE(r *http.Request) bool {
	if r.URL.Path == "/terms.de.txt" {
		return true
	}
	if r.URL.Query().Get("lang") == "en" {
		return false
	}
	return isDE(r) && termsTextLang(true) != ""
}

func termsTxt(w http.ResponseWriter, r *http.Request) {
	t := termsTextLang(termsDE(r))
	if t == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	fmt.Fprintln(w, t)
}

var termsBlankRe = regexp.MustCompile(`\n[ \t]*\n+`)

func termsPage(w http.ResponseWriter, r *http.Request) {
	de := termsDE(r)
	text := termsTextLang(de)
	if text == "" {
		http.NotFound(w, r)
		return
	}
	var b strings.Builder
	sub := ""
	haveH1 := false
	for _, blk := range termsBlankRe.Split(text, -1) {
		var lines []string
		for _, l := range strings.Split(blk, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		switch {
		case len(lines) == 0:
		case len(lines) == 1 && len(lines[0]) <= 60 && !strings.HasSuffix(lines[0], ".") && !strings.HasSuffix(lines[0], "!"):
			if !haveH1 {
				haveH1 = true
				b.WriteString("<h1>" + html.EscapeString(lines[0]) + "</h1>")
				if sub != "" {
					b.WriteString("<p class=sub>" + sub + "</p>")
					sub = ""
				}
			} else {
				b.WriteString("<h2>" + html.EscapeString(lines[0]) + "</h2>")
			}
		case len(lines) == 1:
			if !haveH1 && sub == "" && strings.HasSuffix(lines[0], "!") {
				sub = html.EscapeString(lines[0]) // the greeting waits for the main heading
			} else {
				b.WriteString("<p>" + html.EscapeString(lines[0]) + "</p>")
			}
		default:
			b.WriteString("<ul>")
			for _, l := range lines {
				b.WriteString("<li>" + html.EscapeString(l) + "</li>")
			}
			b.WriteString("</ul>")
		}
	}
	if sub != "" {
		b.WriteString("<p class=sub>" + sub + "</p>")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if de {
		fmt.Fprint(w, proseShell("Nutzungsbedingungen - Flowsearch", b.String()+`<p><small><a href="/terms.de.txt">Textversion</a> · <a href="/terms?lang=en">English</a> · <a href="/privacy?lang=de">Datenschutz</a> · <a href="/impressum.txt">Impressum</a></small></p>`))
		return
	}
	more := ""
	if termsTextLang(true) != "" {
		more = ` · <a href="/terms?lang=de">Deutsch</a>`
	}
	fmt.Fprint(w, proseShell("Terms of use - Flowsearch", b.String()+`<p><small><a href="/terms.txt">Plain text version</a>`+more+` · <a href="/privacy">Privacy</a> · <a href="/impressum.txt">Impressum</a></small></p>`))
}

func init() {
	http.HandleFunc("/terms", termsPage)
	http.HandleFunc("/terms.txt", termsTxt)
	http.HandleFunc("/terms.de.txt", termsTxt)
}
