package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(3, 1) // 3 at once, 1 a second
	now := time.Date(2026, 12, 13, 13, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	for i := range 3 {
		if _, ok := l.take("a"); !ok {
			t.Fatalf("take %d refused within the burst", i)
		}
	}
	wait, ok := l.take("a")
	if ok || wait != time.Second {
		t.Errorf("over the burst: ok %v, wait %v; want refused, 1s", ok, wait)
	}
	if _, ok := l.take("b"); !ok {
		t.Error("another IP shares the bucket")
	}
	now = now.Add(time.Second)
	if _, ok := l.take("a"); !ok {
		t.Error("not refilled after a second")
	}
}

func TestLimiterForgetsWhenFull(t *testing.T) {
	l := newLimiter(1, 1)
	for i := range maxIPs + 1 {
		l.take("ip" + string(rune(i)))
	}
	if len(l.buckets) > maxIPs {
		t.Errorf("%d buckets, over the %d cap", len(l.buckets), maxIPs)
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		remote, realIP, want string
	}{
		{"172.18.0.5:4000", "203.0.113.7", "203.0.113.7"},   // from the proxy
		{"203.0.113.9:4000", "198.51.100.1", "203.0.113.9"}, // header from outside ignored
		{"172.18.0.5:4000", "", "172.18.0.5"},
		{"172.18.0.5:4000", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"[2001:db8:aa:bb::1]:4000", "", "2001:db8:aa:bb::/64"},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = c.remote
		if c.realIP != "" {
			r.Header.Set("X-Real-IP", c.realIP)
		}
		if got := clientIP(r); got != c.want {
			t.Errorf("clientIP(%s, %q) = %q, want %q", c.remote, c.realIP, got, c.want)
		}
	}
}

func TestAllowAnswers429(t *testing.T) {
	l := newLimiter(1, 1.0/60)
	h := withVisitor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if allow(w, r, l) {
			w.Write([]byte("ok"))
		}
	}))
	for i, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != want {
			t.Errorf("request %d: status %d, want %d", i, rec.Code, want)
		}
		if want == http.StatusTooManyRequests {
			if rec.Header().Get("Retry-After") != "60" || !strings.Contains(rec.Body.String(), ui.TooManyTitle) {
				t.Errorf("429 without Retry-After or page: %q", rec.Header().Get("Retry-After"))
			}
		}
	}
}

func TestCleanQuery(t *testing.T) {
	q, _ := url.ParseQuery("q=pijama&q=otro&start=24&sz=24&srule=top-sellers&utm_source=x&prefn1=color")
	clean, ok := cleanQuery(q, "q", "start", "sz", "srule")
	if !ok || clean.Encode() != "q=pijama&srule=top-sellers&start=24&sz=24" {
		t.Errorf("clean = %q, ok %v", clean.Encode(), ok)
	}
	for _, bad := range []string{"start=-1", "start=123456", "sz=1000", "srule=evil", "q=" + strings.Repeat("a", maxQueryRunes+1), "q=a%00b"} {
		q, _ := url.ParseQuery(bad)
		if _, ok := cleanQuery(q, "q", "start", "sz", "srule"); ok {
			t.Errorf("%s accepted", bad)
		}
	}
	q, _ = url.ParseQuery("pid=1PL2300_color_667Z&sw=600&sfrm=jpeg")
	if _, ok := cleanQuery(q, "pid", "sw", "sfrm"); !ok {
		t.Error("valid pid, sw and sfrm refused")
	}
	for _, bad := range []string{"pid=../x", "pid=1PL2300", "sw=4000", "sfrm=gif"} {
		q, _ := url.ParseQuery(bad)
		if _, ok := cleanQuery(q, "pid", "sw", "sfrm"); ok {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestPlainText(t *testing.T) {
	cases := map[string]string{
		`<p>Pijama <b>largo</b>&nbsp;de franela.</p><p>100% algodón</p>`: "Pijama largo de franela.\n100% algodón",
		`Línea uno<br>Línea dos<br/><br />`:                              "Línea uno\nLínea dos",
		`<script>alert(1)</script>Texto`:                                 "alert(1)Texto",
		`&lt;img src=x onerror=alert(1)&gt;`:                             "<img src=x onerror=alert(1)>",
		"    \n\n\n   ":                                                  "",
	}
	for in, want := range cases {
		if got := plainText(in); got != want {
			t.Errorf("plainText(%q) = %q, want %q", in, got, want)
		}
	}
}

// What someone searched never shows on /health, which monitors read and
// anyone may open, even when Tezenis cannot be reached and the error
// names the request (audit, #17).
func TestSearchNeverOnHealth(t *testing.T) {
	freshLimits(t)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	gone := srv.URL
	srv.Close() // nobody answers there any more
	old := tezenis
	tezenis = newUpstream(gone)
	t.Cleanup(func() { tezenis = old; health.ok(areaUpstream); health.ok(areaImages) })

	if rec := get(t, "/es/search/?q=regalo+para+laura"); rec.Code != http.StatusBadGateway {
		t.Errorf("search: status %d", rec.Code)
	}
	get(t, catalogImagePrefix+"default/dwd606572b/images/1SB070578Z-M.jpg?sw=400&sfrm=jpeg")
	body := get(t, "/health").Body.String()
	if !strings.Contains(body, "reason: upstream: unreachable:") {
		t.Errorf("the failure is not reported:\n%s", body)
	}
	for _, private := range []string{"laura", "q=", "/es/search", "1SB070"} {
		if strings.Contains(body, private) {
			t.Errorf("/health shows %q:\n%s", private, body)
		}
	}
}

// A picture whose body stops arriving midway frees its slot when its time
// is up, instead of holding it until the visitor leaves (audit, #17).
func TestStalledStreamEnds(t *testing.T) {
	freshLimits(t)
	old := streamLifetime
	streamLifetime = 300 * time.Millisecond
	t.Cleanup(func() { streamLifetime = old })
	stop := make(chan struct{})
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", "1354593")
		w.Write([]byte(strings.Repeat("P", 1000)))
		w.(http.Flusher).Flush()
		select { // and nothing more
		case <-stop:
		case <-r.Context().Done():
		}
	})
	t.Cleanup(func() { close(stop) })
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- get(t, landing+"dw3d181253/images/Landing/A%20Rete.png") }()
	select {
	case rec := <-done:
		if rec.Body.Len() != 1000 {
			t.Errorf("passed on %d bytes", rec.Body.Len())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a stalled picture held on past its lifetime")
	}
	if n := len(tezenis.streams); n != 0 {
		t.Errorf("%d stream slots still taken", n)
	}
}
