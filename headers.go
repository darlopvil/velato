package main

import (
	"io/fs"
	"net/http"
)

// contentPolicy only lets pages use what this same server sends: its
// stylesheet, images and the size guide's videos. No scripts at all, no
// third parties, no framing, and forms that can only submit here.
const contentPolicy = "default-src 'none'; script-src 'none'; style-src 'self'; img-src 'self'; media-src 'self'; " +
	"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// headers adds the headers every response carries. velato's own pages may
// be kept but must be checked first ("no-cache"); anything built from
// Tezenis data replaces it with browserCacheControl.
func headers(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		// A personal instance: search engines must not index it.
		c.Set("X-Robots-Tag", "noindex, nofollow")
		c.Set("Cache-Control", "no-cache")
		c.Set("Content-Security-Policy", contentPolicy)
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

// robots blocks every crawler, so none of them spends requests to Tezenis.
func robots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
}

// staticFiles serves the embedded stylesheet and images. They only change
// with a new build; "no-cache" (set by headers) makes the browser check
// before reusing them, so it never keeps a stale copy.
func staticFiles() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // embedded files: only a broken build gets here
	}
	return http.StripPrefix("/static/", http.FileServerFS(sub))
}
