package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSearchURLs(t *testing.T) {
	cases := map[string]string{
		listingURL(searchPath, "pijama", nil, "", 0):                        "/es/search/?q=pijama",
		listingURL(searchPath, "pijama rojo", nil, "price-low-to-high", 24): "/es/search/?q=pijama+rojo&srule=price-low-to-high&start=24&sz=24",
		listingURL(searchPath, "a&b=c", nil, "", 48):                        "/es/search/?q=a%26b%3Dc&start=48&sz=24",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestSearchPage(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(listingFixture(62,
			realTile("1PL2300_color_667Z", "pijama_largo_forro_polar", "Pijama Largo Forro Polar", "29.99", false))))
	})
	rec := get(t, "/es/search/?q=pijama+largo&start=24&sz=24&utm_source=x")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, Cache-Control %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if got := asked.Load(); got != "/es/search/?q=pijama+largo&start=24&sz=24" {
		t.Errorf("asked Tezenis for %q", got)
	}
	for _, want := range []string{
		"<h1>Resultados para «pijama largo»</h1>", "62 productos", "Pijama Largo Forro Polar", "29,99 €",
		`value="pijama largo"`, `<input type="hidden" name="q" value="pijama largo">`,
		`href="/es/search/?q=pijama&#43;largo&amp;start=48&amp;sz=24"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(body, "utm_source") || strings.Contains(body, `class="crumbs"`) {
		t.Error("search page carries stray parameters or a breadcrumb")
	}
}

func TestSearchWithoutResults(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(menuFixture)) })
	rec := get(t, "/es/search/?q=zzqxw")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "No hay resultados para «zzqxw».") {
		t.Errorf("status %d", rec.Code)
	}
}

func TestSearchRedirectsAndRefusals(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	if rec := get(t, "/es/search?q=pijama"); rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/es/search/?q=pijama" {
		t.Errorf("no slash: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// "?q=" is what an empty search box sends.
	for _, p := range []string{"/es/search/?q=", "/es/search/?q=+", "/es/search/", "/es/search/?q=&srule=top-sellers"} {
		if rec := get(t, p); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/es/" {
			t.Errorf("empty search %q: %d %q", p, rec.Code, rec.Header().Get("Location"))
		}
	}
	for _, p := range []string{"/es/search/?q=" + strings.Repeat("a", maxQueryRunes+1), "/es/search/?q=a&srule=evil", "/es/search/?q=a&start=7"} {
		if rec := get(t, p); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", p[:30], rec.Code)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("refused searches reached Tezenis %d times", hits.Load())
	}
}
