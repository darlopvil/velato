package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// velato keeps no data cache. Every response from Tezenis is dropped once
// the page built from it has been sent; the only sharing is between
// identical requests in flight (see fetch). What a browser may keep is
// exactly what Tezenis allows a browser to keep, and no longer:
//
//	Measured in Dec 2026      Tezenis sends
//	pages (home, category,    no-cache, no-store, must-revalidate
//	search) and product JSON
//	images                    public, max-age=2592000 (30 days)

// browserCacheControl turns the caching headers of a Tezenis response into
// the Cache-Control velato sends for content built from it. It is always
// private (velato is not a shared cache) and never grants more than
// Tezenis does: the freshness left is max-age minus the Age the response
// already had. With no permission at all, nothing may be stored.
func browserCacheControl(h http.Header, now time.Time) string {
	directives := map[string]string{}
	for _, part := range strings.Split(strings.ToLower(h.Get("Cache-Control")), ",") {
		name, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		if name != "" {
			directives[name] = strings.Trim(value, `"`)
		}
	}
	if _, ok := directives["no-store"]; ok {
		return "no-store"
	}
	if _, ok := directives["no-cache"]; ok {
		return "private, no-cache"
	}

	var fresh time.Duration
	if v, ok := directives["max-age"]; ok {
		secs, err := strconv.Atoi(v)
		if err != nil || secs < 0 {
			return "no-store"
		}
		fresh = time.Duration(secs) * time.Second
		if age, err := strconv.Atoi(h.Get("Age")); err == nil && age > 0 {
			fresh -= time.Duration(age) * time.Second
		}
	} else if exp, err := http.ParseTime(h.Get("Expires")); err == nil {
		fresh = exp.Sub(now)
	} else {
		return "no-store"
	}

	if fresh <= 0 {
		return "private, no-cache"
	}
	return "private, max-age=" + strconv.Itoa(int(fresh/time.Second))
}

// strictest picks the tighter of two Cache-Control values from
// browserCacheControl, for a page built from more than one response.
func strictest(a, b string) string {
	rank := func(cc string) (int, int) {
		switch {
		case cc == "no-store":
			return 0, 0
		case strings.HasSuffix(cc, "no-cache"):
			return 1, 0
		}
		secs, _ := strconv.Atoi(strings.TrimPrefix(cc, "private, max-age="))
		return 2, secs
	}
	ra, sa := rank(a)
	rb, sb := rank(b)
	if ra < rb || (ra == rb && sa <= sb) {
		return a
	}
	return b
}
