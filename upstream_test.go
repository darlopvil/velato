package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		path string
		kind kind
		ok   bool
	}{
		{"/es/", kindPage, true},
		{"/es/search/?q=pijama", kindPage, true},
		{"/es/mujer/bano/?srule=top-sellers&start=24&sz=24", kindPage, true},
		{"/es/product/pijama-1PL2300_color_667Z.html", kindPage, true},
		{productVariationPath + "?pid=1PL2300_color_667Z", kindJSON, true},
		{imagePrefix + "on/demandware.static/-/Sites-TEZ_EC_COM/default/dw1/images/x.jpg?sw=600&sfrm=jpeg", kindImage, true},
		{swatchPrefix + "dw9954b9ac/filters/colors/BLACK.png", kindImage, true},
		{swatchPrefix + "dwa1b93b85/filters/colors/BLACK.svg", 0, false},
		{swatchPrefix + "dw16921a40/menu/category_images/x.png", 0, false},
		{"/es/cart/", 0, false},
		{"/es/Account/", 0, false},
		{"/es/wishlist", 0, false},
		{"/es/../on/demandware.store/x", 0, false},
		{"/es/%2e%2e/cart/", 0, false},
		{"/on/demandware.store/Sites-tezenis-es-Site/es_ES/Cart-AddProduct", 0, false},
		{"/on/demandware.store/Sites-tezenis-es-Site/es_ES/Search-ShowAjax?q=x", 0, false},
		{"/robots.txt", 0, false},
		{"/it/", 0, false},
		{"https://evil.example/es/", 0, false},
		{"//evil.example/es/", 0, false},
		{"es/", 0, false},
	}
	for _, c := range cases {
		k, ok := classify(c.path)
		if ok != c.ok || (ok && k != c.kind) {
			t.Errorf("classify(%q) = %v, %v; want %v, %v", c.path, k, ok, c.kind, c.ok)
		}
	}
}

// testUpstream points a guard at a fake Tezenis.
func testUpstream(t *testing.T, h http.HandlerFunc) (*upstream, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return newUpstream(srv.URL), srv
}

func TestFetchSendsBrowserHeadersAndNoCookies(t *testing.T) {
	var gotCookie, gotUA, gotAccept atomic.Value
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		gotCookie.Store(r.Header.Get("Cookie"))
		gotUA.Store(r.Header.Get("User-Agent"))
		gotAccept.Store(r.Header.Get("Accept"))
		http.SetCookie(w, &http.Cookie{Name: "dwsid", Value: "x"})
		w.Write([]byte("{}"))
	})
	for range 2 {
		if _, err := u.fetch(context.Background(), productVariationPath+"?pid=1"); err != nil {
			t.Fatal(err)
		}
	}
	if c := gotCookie.Load().(string); c != "" {
		t.Errorf("sent cookie %q", c)
	}
	if gotUA.Load().(string) != userAgent || gotAccept.Load().(string) != "application/json" {
		t.Errorf("headers: UA %q, Accept %q", gotUA.Load(), gotAccept.Load())
	}
}

func TestFetchRefusesPathsOutsideTheAllowlist(t *testing.T) {
	var hits atomic.Int32
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	if _, err := u.fetch(context.Background(), "/es/cart/"); !errors.Is(err, errNotAllowed) {
		t.Errorf("err = %v, want errNotAllowed", err)
	}
	if hits.Load() != 0 {
		t.Error("a refused path reached the server")
	}
}

func TestFetchCoalescesIdenticalRequests(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-release
		w.Write([]byte("ok"))
	})
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := u.fetch(context.Background(), "/es/mujer/")
			if err != nil || string(res.Body) != "ok" {
				t.Errorf("fetch: %v", err)
			}
		}()
	}
	// Let every goroutine join the call before the server answers.
	for {
		u.mu.Lock()
		n := len(u.inflight)
		u.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := hits.Load(); n != 1 {
		t.Errorf("server hit %d times, want 1", n)
	}
}

func TestFetchPausesOnPushback(t *testing.T) {
	var hits atomic.Int32
	status := atomic.Int32{}
	status.Store(http.StatusTooManyRequests)
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(int(status.Load()))
	})
	now := time.Date(2026, 12, 13, 3, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }

	_, err := u.fetch(context.Background(), "/es/")
	var pb pushbackError
	if !errors.As(err, &pb) || pb.status != http.StatusTooManyRequests {
		t.Fatalf("err = %v, want pushback 429", err)
	}
	// Paused for Retry-After: nothing reaches the server.
	now = now.Add(119 * time.Second)
	if _, err := u.fetch(context.Background(), "/es/"); !errors.As(err, new(pausedError)) {
		t.Errorf("err = %v, want paused", err)
	}
	if hits.Load() != 1 {
		t.Errorf("hits = %d during the pause", hits.Load())
	}
	// After the pause, a good answer resets the backoff.
	now = now.Add(2 * time.Second)
	status.Store(http.StatusOK)
	if _, err := u.fetch(context.Background(), "/es/"); err != nil {
		t.Fatal(err)
	}
	if u.backoff != 0 {
		t.Errorf("backoff = %v after a good answer", u.backoff)
	}
}

func TestBackoffDoublesUpToTheCap(t *testing.T) {
	u := newUpstream("http://example.invalid")
	now := time.Date(2026, 12, 13, 3, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	want := []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute}
	for _, w := range want {
		u.pause("")
		if got := u.pausedUntil.Sub(now); got != w {
			t.Errorf("pause = %v, want %v", got, w)
		}
	}
	for range 10 {
		u.pause("")
	}
	if got := u.pausedUntil.Sub(now); got != maxBackoff {
		t.Errorf("pause = %v, want the %v cap", got, maxBackoff)
	}
	u.pause("999999")
	if got := u.pausedUntil.Sub(now); got != maxBackoff {
		t.Errorf("Retry-After not capped: %v", got)
	}
}

func TestChallengeIsPushbackWhateverItsStatus(t *testing.T) {
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cf-Mitigated", "challenge")
		w.Write([]byte("<title>Just a moment...</title>"))
	})
	_, err := u.fetch(context.Background(), "/es/")
	var pb pushbackError
	if !errors.As(err, &pb) || !pb.challenge {
		t.Errorf("err = %v, want a challenge pushback", err)
	}
}

func TestNotFoundIsAResponse(t *testing.T) {
	u, _ := testUpstream(t, http.NotFound)
	res, err := u.fetch(context.Background(), "/es/nope/")
	if err != nil || res.Status != http.StatusNotFound {
		t.Errorf("res = %+v, err = %v; want a 404 response", res, err)
	}
	if u.backoff != 0 || !u.pausedUntil.IsZero() {
		t.Error("a 404 must not pause the guard")
	}
}

func TestFetchRejectsOversizedBodies(t *testing.T) {
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("x", int(kindJSON.limit())+1)))
	})
	if _, err := u.fetch(context.Background(), productVariationPath+"?pid=1"); !errors.Is(err, errTooLarge) {
		t.Errorf("err = %v, want errTooLarge", err)
	}
}

func TestRedirects(t *testing.T) {
	u, _ := testUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/es/search":
			http.Redirect(w, r, "/es/search/?"+r.URL.RawQuery, http.StatusMovedPermanently)
		case "/es/away/":
			http.Redirect(w, r, "https://evil.example/es/", http.StatusFound)
		case "/es/to-cart/":
			http.Redirect(w, r, "/es/cart/", http.StatusFound)
		default:
			w.Write([]byte(r.URL.RequestURI()))
		}
	})
	res, err := u.fetch(context.Background(), "/es/search?q=pijama")
	if err != nil || string(res.Body) != "/es/search/?q=pijama" {
		t.Errorf("normalising redirect: %v, %v", res, err)
	}
	for _, p := range []string{"/es/away/", "/es/to-cart/"} {
		if _, err := u.fetch(context.Background(), p); !errors.Is(err, errNotAllowed) {
			t.Errorf("%s: err = %v, want errNotAllowed", p, err)
		}
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 13, 3, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter("30", now); !ok || d != 30*time.Second {
		t.Errorf("seconds: %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(90*time.Second).Format(http.TimeFormat), now); !ok || d != 90*time.Second {
		t.Errorf("date: %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("soon", now); ok {
		t.Error("garbage accepted")
	}
}
