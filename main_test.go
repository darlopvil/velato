package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeTezenis points the guard at a fake Tezenis for one test.
func fakeTezenis(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	old := tezenis
	tezenis = newUpstream(srv.URL)
	t.Cleanup(func() { srv.Close(); tezenis = old })
}

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestPages(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(menuFixture))
	})
	cases := []struct {
		path   string
		status int
		want   string
	}{
		{"/", http.StatusFound, "/es/"},
		{"/es/", http.StatusOK, `href="/es/mujer/ropa_interior/sujetadores/"`},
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
	rec := get(t, "/about")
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

func TestHome(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/es/" {
			t.Errorf("home asked Tezenis for %s", r.URL.Path)
		}
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(menuFixture))
	})
	rec := get(t, "/es/")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("status %d, Cache-Control %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	for _, want := range []string{">Mujer</a>", ">Hombre</a>", "Ropa interior y Lencería", `href="/es/mini_me/"`,
		"<summary>Sujetadores</summary>", `href="/es/mujer/ropa_interior/sujetadores/promocion_de_sujetadores/"`,
		"<details open>\n    <summary>Tipo</summary>", `href="/es/mujer/ropa_interior/braguitas/brasilenas/"`, "Brasileñas"} {
		if !strings.Contains(body, want) {
			t.Errorf("home lacks %q", want)
		}
	}
	for _, unwanted := range []string{"<script", "tezenis_app", "/es/account/", "/es/giftcard/", "/es/cart/", "controlador", "Bañadores", "/es/product/"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("home contains %q", unwanted)
		}
	}
}

func TestHomeErrors(t *testing.T) {
	cases := []struct {
		name   string
		h      http.HandlerFunc
		status int
		want   string
	}{
		{"Tezenis pushes back", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) },
			http.StatusServiceUnavailable, ui.PausedTitle},
		{"the menu is gone", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>redesigned</html>")) },
			http.StatusBadGateway, ui.ReadErrorTitle},
		{"Tezenis says 404", http.NotFound, http.StatusNotFound, ui.NotFoundTitle},
	}
	for _, c := range cases {
		fakeTezenis(t, c.h)
		rec := get(t, "/es/")
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s: status %d, want %d with %q", c.name, rec.Code, c.status, c.want)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: error page may be stored", c.name)
		}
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
