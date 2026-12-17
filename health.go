package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Two health checks, for monitors.
//
// /health asks Tezenis nothing: it reports what real traffic found. Each
// area turns red with its last failure and green again with its next
// success.
//
// /health/full does what a person does (home page, a category, a product,
// a photo) and keeps its result for fullCheckEvery, however often it is
// asked. Four requests, about 3.1 MB decoded (measured Dec 2026): kept 30
// minutes, that is 48 checks and 192 requests a day, less than two
// ordinary visits to tezenis.com (152 requests and 35 MB each).

const fullCheckEvery = 30 * time.Minute

// The areas /health reports on.
const (
	areaUpstream = "upstream"
	areaMenu     = "menu"
	areaListing  = "listing"
	areaProduct  = "product"
	areaImages   = "images"
)

type healthState struct {
	mu      sync.Mutex
	reasons map[string]string
}

var health = &healthState{reasons: map[string]string{}}

func (h *healthState) fail(area, reason string) {
	h.mu.Lock()
	h.reasons[area] = reason
	h.mu.Unlock()
}

func (h *healthState) ok(area string) {
	h.mu.Lock()
	delete(h.reasons, area)
	h.mu.Unlock()
}

// report lists the current problems, the guard's pause first.
func (h *healthState) report(now time.Time) []string {
	var lines []string
	tezenis.mu.Lock()
	until := tezenis.pausedUntil
	tezenis.mu.Unlock()
	if now.Before(until) {
		lines = append(lines, "paused: Tezenis pushed back, nothing is requested until "+until.UTC().Format(time.RFC3339))
	}
	h.mu.Lock()
	areas := make([]string, 0, len(h.reasons))
	for a := range h.reasons {
		areas = append(areas, a)
	}
	sort.Strings(areas)
	for _, a := range areas {
		lines = append(lines, a+": "+h.reasons[a])
	}
	h.mu.Unlock()
	return lines
}

// healthCheck is /health.
func healthCheck(w http.ResponseWriter, r *http.Request) {
	writeHealth(w, health.report(time.Now()), nil)
}

// writeHealth answers 200 "ok" or 503 with one "reason:" line per problem,
// plus any detail lines. Never kept by anyone.
func writeHealth(w http.ResponseWriter, problems, details []string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	var b strings.Builder
	if len(problems) == 0 {
		b.WriteString("ok\n")
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		for _, p := range problems {
			b.WriteString("reason: " + p + "\n")
		}
	}
	for _, d := range details {
		b.WriteString(d + "\n")
	}
	_, _ = w.Write([]byte(b.String()))
}

// fullCheck keeps the last full check's result.
type fullCheck struct {
	mu       sync.Mutex
	at       time.Time
	problems []string
	details  []string
	now      func() time.Time
}

var full = &fullCheck{now: time.Now}

// healthFull is /health/full. Concurrent calls wait for the same check.
func healthFull(w http.ResponseWriter, r *http.Request) {
	full.mu.Lock()
	defer full.mu.Unlock()
	now := full.now()
	if full.at.IsZero() || now.Sub(full.at) >= fullCheckEvery {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), writeTimeout-5*time.Second)
		full.problems, full.details = runFullCheck(ctx)
		cancel()
		full.at = now
	}
	details := append([]string{"checked: " + full.at.UTC().Format(time.RFC3339) + ", next check after " + full.at.Add(fullCheckEvery).UTC().Format(time.RFC3339)}, full.details...)
	writeHealth(w, full.problems, details)
}

// runFullCheck walks home page, category, product and photo, stopping at
// the first step that fails. Logs name the step, never a path.
func runFullCheck(ctx context.Context) (problems, details []string) {
	step := func(name string, start time.Time) {
		details = append(details, fmt.Sprintf("%s: ok in %d ms", name, time.Since(start).Milliseconds()))
	}
	failed := func(name, why string) ([]string, []string) {
		log.Printf("full health check: %s: %s", name, why)
		return []string{name + ": " + why}, details
	}

	start := time.Now()
	res, err := tezenis.fetch(ctx, "/es/")
	if err != nil {
		return failed("home", err.Error())
	}
	if res.Status != http.StatusOK {
		return failed("home", fmt.Sprintf("status %d", res.Status))
	}
	menu, err := parseMenu(string(res.Body))
	if err != nil {
		return failed("home", "menu unreadable")
	}
	var categoryPath string
	for _, d := range menu {
		if len(d.Children) > 0 {
			categoryPath = d.Children[0].Path
			break
		}
	}
	if categoryPath == "" {
		return failed("home", "menu without categories")
	}
	step("home", start)

	start = time.Now()
	res, err = tezenis.fetch(ctx, categoryPath)
	if err != nil {
		return failed("category", err.Error())
	}
	if res.Status != http.StatusOK {
		return failed("category", fmt.Sprintf("status %d", res.Status))
	}
	l := parseListing(string(res.Body))
	if len(l.Tiles) == 0 {
		return failed("category", "no product cards read")
	}
	step("category", start)

	start = time.Now()
	m := productRoute.FindStringSubmatch(l.Tiles[0].Path)
	if m == nil {
		return failed("product", "card links to an unexpected address")
	}
	pid := m[2] + "_color_" + m[3]
	res, err = tezenis.fetch(ctx, productVariationPath+"?pid="+pid)
	if err != nil {
		return failed("product", err.Error())
	}
	var answer pvAnswer
	if res.Status != http.StatusOK || json.Unmarshal(res.Body, &answer) != nil || answer.Product.ID != pid || answer.Product.ProductName == "" {
		return failed("product", fmt.Sprintf("data unreadable (status %d)", res.Status))
	}
	step("product", start)

	start = time.Now()
	if len(answer.Product.Images.Large) == 0 {
		return failed("image", "product without photos")
	}
	img := localImage(answer.Product.Images.Large[0].URL, "400")
	if img == "" {
		return failed("image", "photo at an unexpected address")
	}
	res, err = tezenis.fetch(ctx, img)
	if err != nil {
		return failed("image", err.Error())
	}
	if res.Status != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "image/") {
		return failed("image", fmt.Sprintf("status %d, %s", res.Status, res.Header.Get("Content-Type")))
	}
	step("image", start)
	return nil, details
}