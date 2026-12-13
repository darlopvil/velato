package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// upstreamHost is the only host velato talks to.
const upstreamHost = "www.tezenis.com"

// Plain browser-like headers, the same ones the manual probes used. No
// cookies: Tezenis answered every probe without them.
const (
	userAgent      = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"
	acceptLanguage = "es-ES,es;q=0.9"
)

// probeTimeout is only an upper bound, kept below writeTimeout; the real
// timeout of the upstream client is settled with measured data in #3.
const probeTimeout = writeTimeout - 5*time.Second

// probeHeaders are the response headers worth seeing: caching (#4) and
// what tells Cloudflare and Commerce Cloud apart.
var probeHeaders = []string{
	"Content-Type", "Cache-Control", "Expires", "ETag", "Last-Modified",
	"Vary", "Age", "Location", "Cf-Cache-Status", "Server",
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>\s*(.*?)\s*</title>`)

// probe requests one path from tezenis.com, prints its status, size, time,
// interesting headers and page title, and returns the exit code. Redirects
// are not followed, so they show up as they are.
func probe(path string, stdout, stderr io.Writer) int {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		fmt.Fprintln(stderr, "probe: the path must start with a single /")
		return 2
	}
	req, err := http.NewRequest(http.MethodGet, "https://"+upstreamHost+path, nil)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", err)
		return 2
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", acceptLanguage)

	client := &http.Client{
		Timeout: probeTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	elapsed := time.Since(start)
	if err != nil {
		fmt.Fprintf(stderr, "probe: reading the body: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "%s %s\n", resp.Proto, resp.Status)
	fmt.Fprintf(stdout, "size: %d bytes (decoded), time: %d ms\n", len(body), elapsed.Milliseconds())
	for _, h := range probeHeaders {
		for _, v := range resp.Header.Values(h) {
			fmt.Fprintf(stdout, "%s: %s\n", h, v)
		}
	}
	if m := titlePattern.FindSubmatch(body); m != nil {
		fmt.Fprintf(stdout, "title: %s\n", m[1])
	}
	if resp.StatusCode >= 400 {
		return 1
	}
	return 0
}
