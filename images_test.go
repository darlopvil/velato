package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// A product photo as the listings link it (measured Dec 2026).
const testImage = catalogImagePrefix + "default/dwd606572b/images/1SB070578Z-M.jpg"

func TestImageProxy(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=2592000")
		w.Header().Set("Age", "1492916")
		w.Header().Set("Set-Cookie", "x=y")
		w.Write([]byte("JPEG"))
	})
	rec := get(t, testImage+"?sw=400&sfrm=jpeg")
	if rec.Code != http.StatusOK || rec.Body.String() != "JPEG" {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	if got := asked.Load(); got != testImage+"?sw=400&sfrm=jpeg" {
		t.Errorf("asked Tezenis for %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=1099084" {
		t.Errorf("Cache-Control = %q", got)
	}
	if rec.Header().Get("Set-Cookie") != "" || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("headers: %v", rec.Header())
	}
}

func TestImageProxyRefuses(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	cases := map[string]int{
		testImage:                                     http.StatusBadRequest, // no width
		testImage + "?sw=4000":                        http.StatusBadRequest,
		testImage + "?sw=400&sfrm=gif":                http.StatusBadRequest,
		catalogImagePrefix + "default/x/y.svg?sw=400": http.StatusNotFound,
		imagePrefix + "on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/a/logo.png?sw=400": http.StatusNotFound,
	}
	for p, want := range cases {
		if rec := get(t, p); rec.Code != want {
			t.Errorf("%s: status %d, want %d", p, rec.Code, want)
		}
	}
	// A path with dot segments never gets through, whatever the mux answers.
	if rec := get(t, catalogImagePrefix+"../../../../es/cart/x.jpg?sw=400"); rec.Code == http.StatusOK {
		t.Error("a path with dot segments was served")
	}
	if hits.Load() != 0 {
		t.Errorf("a refused image reached Tezenis %d times", hits.Load())
	}
}

func TestImageProxyRejectsNonImages(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html>"))
	})
	if rec := get(t, testImage+"?sw=400&sfrm=jpeg"); rec.Code != http.StatusBadGateway || strings.Contains(rec.Body.String(), "<html>") {
		t.Errorf("status %d, body %q", rec.Code, rec.Body.String())
	}
}

func TestLocalImage(t *testing.T) {
	cases := map[[2]string]string{
		{"https://www.tezenis.com" + testImage + "?sw=400&amp;sfrm=jpeg", "400"}: testImage + "?sw=400&sfrm=jpeg",
		{testImage, "600"}: testImage + "?sw=600&sfrm=jpeg",
		// The format of Tezenis's own URL is kept: some swatches only exist as PNG.
		{"https://www.tezenis.com" + testImage + "?sw=35&sh=35&sfrm=png", "35"}: testImage + "?sw=35&sh=35&sfrm=png",
		{testImage + "?sfrm=gif", "35"}:                                         testImage + "?sw=35&sh=35&sfrm=jpeg",
		{testImage, "999"}:                                                      "",
		{"https://evil.example/x.jpg", "400"}:                                   "",
		{"https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/a/logo.png", "400"}: "",
	}
	for in, want := range cases {
		if got := localImage(in[0], in[1]); got != want {
			t.Errorf("localImage(%q, %s) = %q, want %q", in[0], in[1], got, want)
		}
	}
}

func TestSwatchAsPNG(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write([]byte("JPEG"))
	})
	if rec := get(t, testImage+"?sw=35&sh=35&sfrm=png"); rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := asked.Load(); got != testImage+"?sw=35&sh=35&sfrm=png" {
		t.Errorf("asked Tezenis for %q", got)
	}
}
