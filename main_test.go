package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestPages(t *testing.T) {
	cases := []struct {
		path   string
		status int
		want   string
	}{
		{"/", http.StatusOK, `action="/es/search/"`},
		{"/es/", http.StatusOK, `action="/es/search/"`},
		{"/about", http.StatusOK, "No es una tienda"},
		{"/nope", http.StatusNotFound, ui.NotFoundTitle},
		{"/robots.txt", http.StatusOK, "Disallow: /"},
		{"/static/style.css", http.StatusOK, "--accent"},
	}
	for _, c := range cases {
		rec := get(t, c.path)
		if rec.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.path, rec.Code, c.status)
		}
		if !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s: body does not contain %q", c.path, c.want)
		}
	}
}

func TestHeaders(t *testing.T) {
	rec := get(t, "/")
	h := rec.Header()
	if got := h.Get("Content-Security-Policy"); !strings.Contains(got, "script-src 'none'") {
		t.Errorf("CSP allows scripts: %q", got)
	}
	for name, want := range map[string]string{
		"Referrer-Policy":        "no-referrer",
		"X-Content-Type-Options": "nosniff",
		"X-Robots-Tag":           "noindex, nofollow",
	} {
		if got := h.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if h.Get("Set-Cookie") != "" {
		t.Error("velato must not set cookies")
	}
}

func TestHomeHasNoScripts(t *testing.T) {
	if strings.Contains(get(t, "/").Body.String(), "<script") {
		t.Error("the home page must not contain scripts")
	}
}

func TestProbeRejectsBadPaths(t *testing.T) {
	var out, errOut strings.Builder
	for _, p := range []string{"es/", "//evil.example/", "https://evil.example/", "/es/cart/", "/robots.txt"} {
		if code := probe(p, &out, &errOut); code != 2 {
			t.Errorf("probe(%q) = %d, want 2", p, code)
		}
	}
}
