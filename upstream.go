package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Every request to Tezenis goes through one client, the guard, which
// behaves like an ordinary anonymous browser visit: no cookies, no
// analytics, only the paths velato needs, and it backs off on its own when
// Tezenis pushes back.

// upstreamHost is Tezenis's shop, where velato gets everything but the
// size guide's videos (see videoHost).
const upstreamHost = "www.tezenis.com"

// Plain browser-like headers, the same ones the manual probes used. No
// cookies: Tezenis answered every probe without them.
const (
	userAgent      = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"
	acceptLanguage = "es-ES,es;q=0.9"
)

// kind is the type of resource a path points to. It decides the Accept
// header and the size limit.
type kind int

const (
	kindPage kind = iota
	kindJSON
	kindImage
	kindVideo
)

func (k kind) String() string {
	switch k {
	case kindJSON:
		return "json"
	case kindImage:
		return "image"
	case kindVideo:
		return "video"
	}
	return "page"
}

func (k kind) accept() string {
	switch k {
	case kindJSON:
		return "application/json"
	case kindImage:
		return "image/*"
	case kindVideo:
		return "video/mp4,video/*;q=0.9"
	}
	return "text/html,application/xhtml+xml"
}

// limit is the largest body accepted for each kind. Measured in Dec 2026
// (decoded): the home page 1.93 MB, the largest page; Product-Variation
// 32.7 KB; a 600 px image 99.7 KB. Pages get twice the largest one seen.
// JSON and images only need a stop for a runaway response, well above what
// a product with many colours or a large photo may weigh.
func (k kind) limit() int64 {
	switch k {
	case kindJSON:
		return 1 << 20
	case kindImage:
		return 1 << 20
	}
	// Pages. Videos are never held whole: they are streamed (streamLimit).
	return 4 << 20
}

// The paths velato may request. Product data comes from one Commerce Cloud
// controller; images from the image service, and the filters' colour
// samples and the pictures of Tezenis's own pages from two folders of the
// content library (swatchPath, landingImagePath); everything else is a
// market page under /es/.
const (
	marketPrefix         = "/es/"
	productVariationPath = "/on/demandware.store/Sites-tezenis-es-Site/es_ES/Product-Variation"
	imagePrefix          = "/dw/image/v2/BCXQ_PRD/"
)

// blockedSections are the parts of the market that velato never touches:
// accounts, carts, checkout and anything tied to a customer. Taken from
// Tezenis's robots.txt and its menu.
var blockedSections = map[string]bool{
	"account": true, "cart": true, "checkout": true, "checkoutlogin": true,
	"checkoutflow": true, "wishlist": true, "orderdetails": true,
	"returndetails": true, "contactform": true, "unsubscribe": true,
	"refund": true, "login": true, "logout": true,
}

// classify says whether velato may request a path (with its query) and what
// kind of resource it is. Anything unexpected is refused: absolute URLs,
// other hosts, dot segments and every controller but Product-Variation.
func classify(raw string) (kind, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || !strings.HasPrefix(u.Path, "/") {
		return 0, false
	}
	p := u.Path
	if clean := path.Clean(p); clean != p && clean+"/" != p {
		return 0, false
	}
	switch {
	case p == productVariationPath:
		return kindJSON, true
	case strings.HasPrefix(p, imagePrefix):
		return kindImage, true
	case swatchPath.MatchString(p), landingImagePath.MatchString(u.EscapedPath()):
		return kindImage, true
	case strings.HasPrefix(p, marketPrefix):
		section, _, _ := strings.Cut(strings.TrimPrefix(p, marketPrefix), "/")
		if blockedSections[strings.ToLower(section)] {
			return 0, false
		}
		return kindPage, true
	}
	return 0, false
}

// The numbers of the guard.
const (
	// maxConcurrent is what a browser opens per host.
	maxConcurrent = 6
	// requestTimeout: the slowest response measured so far took 1.3 s, and
	// a page must still fit in the server's write timeout. Responses of
	// slowThreshold or more are logged so this can be revisited with data.
	requestTimeout = 10 * time.Second
	slowThreshold  = time.Second
	// maxRedirects: Tezenis only redirects to normalise a URL (adding the
	// trailing slash to /es/search), so a few are plenty.
	maxRedirects = 3
	// The pause after Tezenis pushes back: Retry-After if it says so
	// (capped), otherwise firstBackoff, doubled each time up to maxBackoff.
	firstBackoff = time.Minute
	maxBackoff   = time.Hour
)

var (
	errNotAllowed = errors.New("path not allowed")
	errTooLarge   = errors.New("response too large")
)

// pausedError means the guard is holding back after Tezenis pushed back.
type pausedError struct{ until time.Time }

func (e pausedError) Error() string {
	return "paused until " + e.until.Format(time.RFC3339)
}

// pushbackError is the response that made the guard pause.
type pushbackError struct {
	status    int
	challenge bool
}

func (e pushbackError) Error() string {
	if e.challenge {
		return fmt.Sprintf("challenge page (%d)", e.status)
	}
	return "status " + strconv.Itoa(e.status)
}

// upstreamResponse is a complete answer from Tezenis. A 404 comes back
// as a response, not an error: an unknown page is normal.
type upstreamResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

// noRedirects marks a request whose redirect is wanted as the answer,
// not followed: see byCategoryID.
type noRedirects struct{}

func withoutRedirects(ctx context.Context) context.Context {
	return context.WithValue(ctx, noRedirects{}, true)
}

// call is one request in flight, shared by everyone asking for the same
// path at the same time.
type call struct {
	done chan struct{}
	res  *upstreamResponse
	err  error
}

type upstream struct {
	base    string // scheme and host, without a trailing slash
	allow   func(raw string) (kind, bool)
	client  *http.Client
	slots   chan struct{}
	streams chan struct{}
	now     func() time.Time

	mu          sync.Mutex
	inflight    map[string]*call
	pausedUntil time.Time
	backoff     time.Duration
}

func newUpstream(base string) *upstream {
	return newUpstreamFor(base, classify)
}

// newUpstreamFor is a guard for one host and the paths allow lets it
// request there.
func newUpstreamFor(base string, allow func(string) (kind, bool)) *upstream {
	u := &upstream{
		base:     strings.TrimSuffix(base, "/"),
		allow:    allow,
		slots:    make(chan struct{}, maxConcurrent),
		streams:  make(chan struct{}, maxStreams),
		now:      time.Now,
		inflight: map[string]*call{},
	}
	baseURL, err := url.Parse(u.base)
	if err != nil {
		panic(err)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = maxConcurrent
	u.client = &http.Client{
		// No cookie jar: nothing Tezenis sets is kept or sent back.
		Jar: nil,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.Context().Value(noRedirects{}) != nil {
				return http.ErrUseLastResponse
			}
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != baseURL.Scheme || req.URL.Host != baseURL.Host {
				return errNotAllowed
			}
			if _, ok := u.allow(req.URL.RequestURI()); !ok {
				return errNotAllowed
			}
			return nil
		},
		Transport: transport,
	}
	return u
}

// tezenis is the guard every handler uses.
var tezenis = newUpstream("https://" + upstreamHost)

// newRequest builds a GET for an allowed path with the browser-like
// headers. Used by fetch and by -probe.
func (u *upstream) newRequest(ctx context.Context, raw string, k kind) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.base+raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", k.accept())
	req.Header.Set("Accept-Language", acceptLanguage)
	return req, nil
}

// fetch requests an allowed path from Tezenis. Identical requests in
// flight are joined into one; while the guard is paused nothing is
// requested at all.
func (u *upstream) fetch(ctx context.Context, raw string) (*upstreamResponse, error) {
	k, ok := u.allow(raw)
	if !ok {
		return nil, errNotAllowed
	}

	u.mu.Lock()
	if until := u.pausedUntil; u.now().Before(until) {
		u.mu.Unlock()
		return nil, pausedError{until}
	}
	if c, ok := u.inflight[raw]; ok {
		u.mu.Unlock()
		select {
		case <-c.done:
			return c.res, c.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	c := &call{done: make(chan struct{})}
	u.inflight[raw] = c
	u.mu.Unlock()

	// The shared request is not tied to the first caller's context, so one
	// visitor closing the tab does not fail everyone else waiting on it.
	c.res, c.err = u.do(context.WithoutCancel(ctx), raw, k)

	u.mu.Lock()
	delete(u.inflight, raw)
	u.mu.Unlock()
	close(c.done)
	return c.res, c.err
}

// do performs one request, waiting for a free slot first.
func (u *upstream) do(ctx context.Context, raw string, k kind) (*upstreamResponse, error) {
	select {
	case u.slots <- struct{}{}:
		defer func() { <-u.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := u.newRequest(ctx, raw, k)
	if err != nil {
		return nil, err
	}
	start := u.now()
	resp, err := u.client.Do(req)
	if err != nil {
		// Never log the path, nor hand it on: it may carry a search, and
		// the error ends up in /health (redact).
		err = redact(err)
		log.Printf("upstream %s failed: %v", k, err)
		return nil, err
	}
	defer resp.Body.Close()

	if pb, ok := pushback(k, resp); ok {
		u.pause(resp.Header.Get("Retry-After"))
		log.Printf("upstream %s paused: %v, cf-ray %s", k, pb, resp.Header.Get("Cf-Ray"))
		return nil, pb
	}

	body, err := readBody(resp, k.limit())
	elapsed := u.now().Sub(start)
	if err != nil {
		err = redact(err)
		log.Printf("upstream %s failed reading: %v", k, err)
		return nil, err
	}
	if int64(len(body)) > k.limit() {
		log.Printf("upstream %s too large: over %d bytes", k, k.limit())
		return nil, errTooLarge
	}
	if elapsed >= slowThreshold {
		log.Printf("upstream %s slow: %d ms", k, elapsed.Milliseconds())
	}
	u.recover()
	return &upstreamResponse{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// readBody reads a body of up to limit bytes, plus one to tell when it is
// over. io.ReadAll grows its buffer a quarter at a time past 256 KB, which
// for a 2 MB page meant 10 MB allocated (measured in the audit, #17); a
// buffer that starts at the announced size, or doubles from 64 KB when
// there is none (compressed pages), stays near twice the page at most.
func readBody(resp *http.Response, limit int64) ([]byte, error) {
	size := int64(64 << 10)
	if n := resp.ContentLength; n > 0 && n <= limit {
		size = n + 1 // +1: the read that finds the end needs room
	}
	buf := bytes.NewBuffer(make([]byte, 0, size))
	_, err := buf.ReadFrom(io.LimitReader(resp.Body, limit+1))
	return buf.Bytes(), err
}

// Streamed responses: pictures that may weigh over a megabyte, and the
// size guide's videos. They get slots of their own, so a slow download
// never holds a page up, and a cap well above anything measured (3.4 MB).
const (
	maxStreams      = 4
	streamLimit     = 16 << 20
	streamWriteTime = 2 * time.Minute
)

// streamLifetime is the most a stream may last, whatever the visitor or
// Tezenis do: a body that stops arriving midway would otherwise hold its
// slot until the visitor leaves. The same as the write time given to the
// visitor's side (copyStream); a variable only for the tests.
var streamLifetime = streamWriteTime

// stream requests an allowed path and hands back the open response for
// the caller to pass on as it arrives; release closes it and frees the
// slot. Nothing is shared between callers and nothing is held whole. The
// answer's headers must come within requestTimeout; the body is tied to
// the visitor's request, so leaving the page stops it.
func (u *upstream) stream(ctx context.Context, raw, byteRange string) (*http.Response, func(), error) {
	k, ok := u.allow(raw)
	if !ok {
		return nil, nil, errNotAllowed
	}
	u.mu.Lock()
	if until := u.pausedUntil; u.now().Before(until) {
		u.mu.Unlock()
		return nil, nil, pausedError{until}
	}
	u.mu.Unlock()

	select {
	case u.streams <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	ctx, cancel := context.WithCancel(ctx)
	release := func() { cancel(); <-u.streams }

	req, err := u.newRequest(ctx, raw, k)
	if err != nil {
		release()
		return nil, nil, err
	}
	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}
	timer := time.AfterFunc(requestTimeout, cancel)
	resp, err := u.client.Do(req)
	timer.Stop()
	if err != nil {
		err = redact(err)
		log.Printf("upstream %s failed: %v", k, err)
		release()
		return nil, nil, err
	}
	if pb, ok := pushback(k, resp); ok {
		resp.Body.Close()
		release()
		u.pause(resp.Header.Get("Retry-After"))
		log.Printf("upstream %s paused: %v, cf-ray %s", k, pb, resp.Header.Get("Cf-Ray"))
		return nil, nil, pb
	}
	u.recover()
	lifetime := time.AfterFunc(streamLifetime, cancel)
	return resp, func() { lifetime.Stop(); resp.Body.Close(); release() }, nil
}

// pushback says whether a response means "back off": a 403, a 429, any
// 5xx, or a Cloudflare challenge whatever its status.
//
// One 500 is not: Product-Variation answers a product that does not exist
// with a 500 and Commerce Cloud's own HTML error page (measured Dec 2026,
// with an x-dw-request-base-id header, which an error from Cloudflare or
// the network would not carry). Pausing on it would let any mistyped
// address stop velato for everyone; the caller turns it into a 404.
func pushback(k kind, resp *http.Response) (pushbackError, bool) {
	challenge := resp.Header.Get("Cf-Mitigated") == "challenge"
	s := resp.StatusCode
	if unknownProduct(k, resp.StatusCode, resp.Header) && !challenge {
		return pushbackError{}, false
	}
	if challenge || s == http.StatusForbidden || s == http.StatusTooManyRequests || s >= 500 {
		return pushbackError{status: s, challenge: challenge}, true
	}
	return pushbackError{}, false
}

// unknownProduct recognises Commerce Cloud's answer to a product that does
// not exist (see pushback).
func unknownProduct(k kind, status int, h http.Header) bool {
	return k == kindJSON && status == http.StatusInternalServerError &&
		strings.HasPrefix(h.Get("Content-Type"), "text/html") && h.Get("X-Dw-Request-Base-Id") != ""
}

// pause stops every request for as long as Retry-After says, or for the
// next step of the backoff.
func (u *upstream) pause(retryAfter string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.backoff == 0 {
		u.backoff = firstBackoff
	} else {
		u.backoff = min(u.backoff*2, maxBackoff)
	}
	wait := u.backoff
	if d, ok := parseRetryAfter(retryAfter, u.now()); ok {
		wait = min(d, maxBackoff)
	}
	u.pausedUntil = u.now().Add(wait)
}

// recover resets the backoff after a good answer.
func (u *upstream) recover() {
	u.mu.Lock()
	u.backoff = 0
	u.mu.Unlock()
}

// parseRetryAfter reads both forms of Retry-After: seconds or an HTTP date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if s, err := strconv.Atoi(v); err == nil && s >= 0 {
		return time.Duration(s) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(t.Sub(now), 0), true
	}
	return 0, false
}

// redact drops the URL from a client error, so a search never reaches the
// logs nor /health. What it keeps still answers errors.Is (a timeout,
// errNotAllowed from a redirect).
func redact(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}