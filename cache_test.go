package main

import (
	"net/http"
	"testing"
	"time"
)

func TestBrowserCacheControl(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{"pages and product JSON, as measured",
			map[string]string{"Cache-Control": "no-cache, no-store, must-revalidate", "Expires": "Thu, 01 Dec 1994 16:00:00 GMT"},
			"no-store"},
		{"images, as measured: max-age minus Age",
			map[string]string{"Cache-Control": "public, max-age=2592000", "Age": "1492916"},
			"private, max-age=1099084"},
		{"no-cache without no-store",
			map[string]string{"Cache-Control": "no-cache"},
			"private, no-cache"},
		{"already stale",
			map[string]string{"Cache-Control": "max-age=60", "Age": "61"},
			"private, no-cache"},
		{"Expires only",
			map[string]string{"Expires": now.Add(time.Hour).Format(http.TimeFormat)},
			"private, max-age=3600"},
		{"no permission at all",
			map[string]string{"Last-Modified": "Wed, 25 Nov 2026 19:42:12 GMT"},
			"no-store"},
		{"garbage max-age",
			map[string]string{"Cache-Control": "max-age=soon"},
			"no-store"},
	}
	for _, c := range cases {
		h := http.Header{}
		for k, v := range c.headers {
			h.Set(k, v)
		}
		if got := browserCacheControl(h, now); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestStrictest(t *testing.T) {
	cases := [][3]string{
		{"no-store", "private, max-age=60", "no-store"},
		{"private, max-age=60", "private, no-cache", "private, no-cache"},
		{"private, max-age=60", "private, max-age=30", "private, max-age=30"},
		{"private, max-age=30", "private, max-age=60", "private, max-age=30"},
	}
	for _, c := range cases {
		if got := strictest(c[0], c[1]); got != c[2] {
			t.Errorf("strictest(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
