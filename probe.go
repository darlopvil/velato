package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

// probeHeaders are the response headers worth seeing: caching (#4) and
// what tells Cloudflare and Commerce Cloud apart.
var probeHeaders = []string{
	"Content-Type", "Cache-Control", "Expires", "ETag", "Last-Modified",
	"Vary", "Age", "Location", "Cf-Cache-Status", "Cf-Mitigated", "Server",
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>\s*(.*?)\s*</title>`)

// probe requests one path from tezenis.com with the same headers as the
// guard, prints its status, size, time, interesting headers and page title,
// and returns the exit code. It only accepts paths velato itself may
// request. Redirects are not followed, so they show up as they are.
func probe(raw string, stdout, stderr io.Writer) int {
	k, ok := classify(raw)
	if !ok {
		fmt.Fprintln(stderr, "probe: velato never requests this path")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	req, err := tezenis.newRequest(ctx, raw, k)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", err)
		return 2
	}
	client := *tezenis.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", redact(err))
		return 1
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, k.limit()+1))
	elapsed := time.Since(start)
	if err != nil {
		fmt.Fprintf(stderr, "probe: reading the body: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "%s %s (%s)\n", resp.Proto, resp.Status, k)
	fmt.Fprintf(stdout, "size: %d bytes (decoded), time: %d ms\n", len(body), elapsed.Milliseconds())
	if int64(len(body)) > k.limit() {
		fmt.Fprintf(stdout, "over the %s limit of %d bytes\n", k, k.limit())
	}
	for _, h := range probeHeaders {
		for _, v := range resp.Header.Values(h) {
			fmt.Fprintf(stdout, "%s: %s\n", h, v)
		}
	}
	if m := titlePattern.FindSubmatch(body); m != nil {
		fmt.Fprintf(stdout, "title: %s\n", m[1])
	}
	if pb, ok := pushback(k, resp); ok {
		fmt.Fprintf(stdout, "the guard would pause on this: %v\n", pb)
		return 1
	}
	if unknownProduct(k, resp.StatusCode, resp.Header) {
		fmt.Fprintln(stdout, "Commerce Cloud's answer to a product that does not exist: velato shows a 404")
	}
	if resp.StatusCode >= 400 {
		return 1
	}
	return 0
}
