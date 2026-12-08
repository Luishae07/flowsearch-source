package main

// The font of the whole site: Newsreader (Production Type, SIL Open Font License), a serif made for reading on screens. It is a variable font: one file
// holds all weights (200 to 800) and the optical size (letters get sturdier at small sizes and finer at large ones, by themselves).
// The files are on this server (/media/data/mysearch/fonts/newsreader-*.woff2) and served at /static/fonts/: a visitor's browser never asks an outside
// service for a font. Code (code, pre, kbd, samp) stays monospace.

import (
	"net/http"
	"regexp"
	"strings"
)

var fontFileRe = regexp.MustCompile(`^newsreader-(normal|italic)-(latin|latin-ext|vietnamese)\.woff2$`)

func init() {
	http.HandleFunc("/static/fonts/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/static/fonts/")
		if !fontFileRe.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "font/woff2")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFile(w, r, fsData+"/fonts/"+name)
	})
}

const fontCSS = `@font-face{font-family:Newsreader;font-style:normal;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-normal-vietnamese.woff2) format('woff2');unicode-range:U+0102-0103,U+0110-0111,U+0128-0129,U+0168-0169,U+01A0-01A1,U+01AF-01B0,U+0300-0301,U+0303-0304,U+0308-0309,U+0323,U+0329,U+1EA0-1EF9,U+20AB}
@font-face{font-family:Newsreader;font-style:normal;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-normal-latin-ext.woff2) format('woff2');unicode-range:U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+0304,U+0308,U+0329,U+1D00-1DBF,U+1E00-1E9F,U+1EF2-1EFF,U+2020,U+20A0-20AB,U+20AD-20C4,U+2113,U+2C60-2C7F,U+A720-A7FF}
@font-face{font-family:Newsreader;font-style:normal;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-normal-latin.woff2) format('woff2');unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
@font-face{font-family:Newsreader;font-style:italic;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-italic-vietnamese.woff2) format('woff2');unicode-range:U+0102-0103,U+0110-0111,U+0128-0129,U+0168-0169,U+01A0-01A1,U+01AF-01B0,U+0300-0301,U+0303-0304,U+0308-0309,U+0323,U+0329,U+1EA0-1EF9,U+20AB}
@font-face{font-family:Newsreader;font-style:italic;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-italic-latin-ext.woff2) format('woff2');unicode-range:U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+0304,U+0308,U+0329,U+1D00-1DBF,U+1E00-1E9F,U+1EF2-1EFF,U+2020,U+20A0-20AB,U+20AD-20C4,U+2113,U+2C60-2C7F,U+A720-A7FF}
@font-face{font-family:Newsreader;font-style:italic;font-weight:200 800;font-display:swap;src:url(/static/fonts/newsreader-italic-latin.woff2) format('woff2');unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
html body,html body button,html body input,html body select,html body textarea,html body h1,html body h2,html body h3,html body h4,html body h5,html body h6,html body .logo,html body .nv-logo,html body .t,html body .s{font-family:Newsreader,Georgia,"Times New Roman",serif;font-optical-sizing:auto}
html body code,html body pre,html body kbd,html body samp,html body pre *,html body .nx-code,html body .cs pre,html body .tabset pre{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
`
