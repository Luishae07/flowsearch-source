package main

import "net/http"

// secure puts the usual protective headers on every answer. A page that needs something else sets its own afterwards.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		// only our own sites may show these pages in a frame (against clickjacking)
		h.Set("Content-Security-Policy", "frame-ancestors 'self' https://flowsearch.org https://*.flowsearch.org; object-src 'none'; base-uri 'self'")
		next.ServeHTTP(w, r)
	})
}
