package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"
)

// home is the shop window: every department with its categories, read
// from Tezenis's own menu. Like a browser opening tezenis.com, it costs
// one request to the home page, and nothing is kept (#4).
func home(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, pageLimit) {
		return
	}
	res, ok := fetchPage(w, r, "/es/")
	if !ok {
		return
	}
	menu, err := parseMenu(string(res.Body))
	if err != nil {
		log.Printf("home: %v", err)
		health.fail(areaMenu, "unreadable on the home page")
		renderError(w, http.StatusBadGateway, ui.ReadErrorTitle, ui.ReadErrorMessage)
		return
	}
	health.ok(areaMenu)
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "home", pageData{Menu: menu})
}

// fetchPage asks the guard for a Tezenis page and, when that fails,
// answers with the right error page and returns false. A 404 from Tezenis
// is velato's 404.
func fetchPage(w http.ResponseWriter, r *http.Request, path string) (*upstreamResponse, bool) {
	res, err := tezenis.fetch(r.Context(), path)
	switch {
	case err != nil:
		fetchPageError(w, err)
		return nil, false
	case res.Status == http.StatusNotFound:
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
		return nil, false
	case res.Status != http.StatusOK:
		log.Printf("upstream page answered %d", res.Status)
		health.fail(areaUpstream, fmt.Sprintf("a page answered %d", res.Status))
		renderError(w, http.StatusBadGateway, ui.UpstreamErrorTitle, ui.UpstreamErrorMessage)
		return nil, false
	}
	health.ok(areaUpstream)
	return res, true
}

// fetchPageError answers with the error page for a failed request to
// Tezenis: paused guard, refused path, or Tezenis unreachable.
func fetchPageError(w http.ResponseWriter, err error) {
	var paused pausedError
	var pb pushbackError
	switch {
	case errors.As(err, &paused):
		mins := int(math.Ceil(time.Until(paused.until).Minutes()))
		w.Header().Set("Retry-After", strconv.Itoa(mins*60))
		renderError(w, http.StatusServiceUnavailable, ui.PausedTitle, ui.pausedMessage(mins))
	case errors.As(err, &pb):
		w.Header().Set("Retry-After", strconv.Itoa(int(firstBackoff.Seconds())))
		renderError(w, http.StatusServiceUnavailable, ui.PausedTitle, ui.pausedMessage(int(firstBackoff.Minutes())))
	case errors.Is(err, errNotAllowed):
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
	default:
		health.fail(areaUpstream, "unreachable: "+err.Error())
		renderError(w, http.StatusBadGateway, ui.UpstreamErrorTitle, ui.UpstreamErrorMessage)
	}
}

// renderError shows the error page. Nothing about an error may be kept.
func renderError(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Cache-Control", "no-store")
	render(w, status, "error", pageData{Title: title, Message: message})
}