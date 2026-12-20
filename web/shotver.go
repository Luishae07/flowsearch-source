package main

// Every screenshot address on a page gets the time the picture was taken (?v=), so that a cache between us and the
// visitor cannot show an old picture after a new one was taken.

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var shotLinks = regexp.MustCompile(`(/p?shot/)([^"'?\s<>+/]+)(\.(?:jxl|webp))(\?l=de)?(["' ])`)

func versionShots(page []byte) []byte {
	seen := map[string]string{}
	return shotLinks.ReplaceAllFunc(page, func(link []byte) []byte {
		m := shotLinks.FindSubmatch(link)
		kind, name := string(m[1]), string(m[2])
		v, ok := seen[kind+name]
		if !ok {
			file := ""
			if plain, err := url.PathUnescape(name); err == nil && !strings.ContainsAny(plain, "/\\") && !strings.Contains(plain, "..") {
				if kind == "/pshot/" {
					file = pageShotDir + "/" + plain + ".jxl"
				} else {
					file = shotFile(plain)
				}
			}
			if info, err := os.Stat(file); err == nil {
				v = strconv.FormatInt(info.ModTime().Unix(), 10)
			}
			seen[kind+name] = v
		}
		if v == "" {
			return link
		}
		join := "?v="
		if len(m[4]) > 0 {
			join = "&v="
		}
		return []byte(kind + name + string(m[3]) + string(m[4]) + join + v + string(m[5]))
	})
}

type shotWriter struct {
	http.ResponseWriter
	buf  []byte
	code int
}

func (s *shotWriter) WriteHeader(c int)           { s.code = c }
func (s *shotWriter) Write(b []byte) (int, error) { s.buf = append(s.buf, b...); return len(b), nil }

// shotVersions rewrites the pages a browser opens; everything else passes through untouched.
func shotVersions(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Upgrade") != "" || !strings.Contains(r.Header.Get("Accept"), "text/html") ||
			strings.HasPrefix(r.URL.Path, "/ws/") || strings.HasPrefix(r.URL.Path, "/chat") {
			next.ServeHTTP(w, r)
			return
		}
		s := &shotWriter{ResponseWriter: w}
		next.ServeHTTP(s, r)
		body := s.buf
		if strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") && w.Header().Get("Content-Encoding") == "" {
			body = versionShots(body)
		}
		if w.Header().Get("Content-Length") != "" {
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		}
		if s.code != 0 {
			w.WriteHeader(s.code)
		}
		w.Write(body)
	})
}
