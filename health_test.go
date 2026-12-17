package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// resetHealth starts a test with every area green and no kept full check.
func resetHealth(t *testing.T) {
	t.Helper()
	health = &healthState{reasons: map[string]string{}}
	full = &fullCheck{now: time.Now}
}

func TestHealthFollowsRealTraffic(t *testing.T) {
	resetHealth(t)
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html>redesigned</html>"))
	})
	if rec := get(t, "/health"); rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Fatalf("fresh: %d %q", rec.Code, rec.Body.String())
	}
	get(t, "/es/") // the menu cannot be read
	rec := get(t, "/health")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "reason: menu: unreadable on the home page") {
		t.Errorf("after a failure: %d %q", rec.Code, rec.Body.String())
	}
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(menuFixture)) })
	get(t, "/es/")
	if rec := get(t, "/health"); rec.Code != http.StatusOK {
		t.Errorf("after a success: %d %q", rec.Code, rec.Body.String())
	}
}

func TestHealthReportsPause(t *testing.T) {
	resetHealth(t)
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	get(t, "/es/")
	rec := get(t, "/health")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "reason: paused:") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("health may be stored")
	}
}

func TestHealthListingWithoutCards(t *testing.T) {
	resetHealth(t)
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		// The count says 125 but no card can be read.
		w.Write([]byte(listingFixture(125, `<div class="product-tile">unexpected markup<!-- END_dwmarker -->`)))
	})
	get(t, "/es/mujer/ropa_interior/braguitas/")
	if rec := get(t, "/health"); !strings.Contains(rec.Body.String(), "reason: listing:") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
}

// fakeSite answers like Tezenis for the full check: home page, category,
// product data and photo.
func fakeSite(t *testing.T, hits *atomic.Int32, breakProduct bool) {
	t.Helper()
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case r.URL.Path == "/es/":
			w.Write([]byte(menuFixture))
		case r.URL.Path == "/es/mujer/ropa_interior/":
			w.Write([]byte(listingFixture(125, realTile("1SB070_color_578Z", "braguita_brasilena_de_encaje_reciclado", "Braguita", "5.99", false))))
		case r.URL.Path == productVariationPath && !breakProduct:
			w.Write([]byte(pvFixture))
		case r.URL.Path == productVariationPath:
			w.Write([]byte("{}"))
		case strings.HasPrefix(r.URL.Path, catalogImagePrefix):
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write([]byte("JPEG"))
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	})
}

func TestHealthFull(t *testing.T) {
	resetHealth(t)
	var hits atomic.Int32
	fakeSite(t, &hits, false)
	now := time.Date(2026, 12, 15, 13, 0, 0, 0, time.UTC)
	full.now = func() time.Time { return now }

	rec := get(t, "/health/full")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.HasPrefix(body, "ok\n") {
		t.Fatalf("%d %q", rec.Code, body)
	}
	for _, step := range []string{"home: ok", "category: ok", "product: ok", "image: ok"} {
		if !strings.Contains(body, step) {
			t.Errorf("lacks %q", step)
		}
	}
	if hits.Load() != 4 {
		t.Errorf("full check made %d requests, want 4", hits.Load())
	}

	// Kept: asked again within fullCheckEvery, Tezenis is not asked.
	now = now.Add(fullCheckEvery - time.Second)
	get(t, "/health/full")
	if hits.Load() != 4 {
		t.Errorf("a kept result asked Tezenis again (%d requests)", hits.Load())
	}
	now = now.Add(time.Second)
	get(t, "/health/full")
	if hits.Load() != 8 {
		t.Errorf("an expired result was not refreshed (%d requests)", hits.Load())
	}
}

func TestHealthFullReportsTheBrokenStep(t *testing.T) {
	resetHealth(t)
	var hits atomic.Int32
	fakeSite(t, &hits, true)
	rec := get(t, "/health/full")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "reason: product: data unreadable") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
	if hits.Load() != 3 {
		t.Errorf("%d requests: the check must stop at the broken step", hits.Load())
	}
}
