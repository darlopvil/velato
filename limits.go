package main

import (
	"context"
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Limits per visitor IP. They count requests that really go to Tezenis;
// velato's own pages (home, about, static files) are free.
//
// Pages: every velato page that shows Tezenis data costs exactly one
// request (velato keeps no data cache, #4). SimpleEbay and wowpop, run on
// the same server, allow 30 one-request pages at once refilled at 30 a
// minute, and velato does the same.
//
// Images: counted apart, because one page shows many of them. A listing
// shows 24 (Tezenis pages by 24), the most on any page, so the limit is
// four such pages at once and two a minute, as in wowpop. The browser
// keeps each image for as long as Tezenis allows (#4), so going back to a
// page costs nothing.
const (
	pagesBurst  = 30
	pagesRate   = 30.0 / 60 // per second
	imagesBurst = 4 * 24
	imagesRate  = 2 * 24.0 / 60
	// maxIPs bounds the memory of the limits; past it, the IPs not seen
	// for longest are forgotten.
	maxIPs = 10000
)

var (
	pageLimit  = newLimiter(pagesBurst, pagesRate)
	imageLimit = newLimiter(imagesBurst, imagesRate)
)

// limiter is a token bucket per IP.
type limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	burst   float64
	rate    float64
	now     func() time.Time
}

type bucket struct {
	tokens float64
	seen   time.Time
}

func newLimiter(burst, rate float64) *limiter {
	return &limiter{buckets: map[string]*bucket{}, burst: burst, rate: rate, now: time.Now}
}

// take takes one token from ip's bucket. When there is none, it says how
// long until there is.
func (l *limiter) take(ip string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b := l.buckets[ip]
	if b == nil {
		if len(l.buckets) >= maxIPs {
			l.forget(now)
		}
		b = &bucket{tokens: l.burst, seen: now}
		l.buckets[ip] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.seen).Seconds()*l.rate)
	b.seen = now
	if b.tokens < 1 {
		return time.Duration((1 - b.tokens) / l.rate * float64(time.Second)), false
	}
	b.tokens--
	return 0, true
}

// forget drops the buckets that are full again, which are the same as new
// ones, and if that is not enough, half of all of them.
func (l *limiter) forget(now time.Time) {
	full := time.Duration(l.burst / l.rate * float64(time.Second))
	for ip, b := range l.buckets {
		if now.Sub(b.seen) >= full {
			delete(l.buckets, ip)
		}
	}
	for ip := range l.buckets {
		if len(l.buckets) < maxIPs/2 {
			break
		}
		delete(l.buckets, ip)
	}
}

// allow takes a token for the visitor of r. Over the limit, it answers 429
// with Retry-After and a page saying how long to wait, and returns false.
func allow(w http.ResponseWriter, r *http.Request, l *limiter) bool {
	wait, ok := l.take(visitor(r.Context()))
	if ok {
		return true
	}
	secs := int(math.Ceil(wait.Seconds()))
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	render(w, http.StatusTooManyRequests, "error", pageData{
		Title:   ui.TooManyTitle,
		Message: ui.tooManyMessage(secs),
	})
	return false
}

type visitorKey struct{}

// withVisitor puts the visitor's IP in the request's context. Behind the
// reverse proxy every connection comes from the proxy, so the IP is taken
// from X-Real-IP, which the proxy sets, but only when the connection comes
// from a private address: from anywhere else the header could be made up.
// IPv6 visitors are grouped by /64, the block a single home or phone gets.
// The IP is only used for the limits and is never logged.
func withVisitor(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), visitorKey{}, clientIP(r))))
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip != nil && (ip.IsPrivate() || ip.IsLoopback()) {
		if real := net.ParseIP(r.Header.Get("X-Real-IP")); real != nil {
			ip = real
		}
	}
	if ip == nil {
		return host
	}
	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
	}
	return ip.String()
}

func visitor(ctx context.Context) string {
	ip, _ := ctx.Value(visitorKey{}).(string)
	return ip
}
