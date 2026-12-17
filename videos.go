package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

// The videos of the bra calculator's steps (#14), on Calzedonia's CDN
// (measured Dec 2026): images.calzedonia.com/get/v/<name>.mp4, one per
// step and two versions of each. The computer ones fail for everyone
// (Akamai answers 503, "DNS failure", its origin unreachable); the phone
// ones (_m) answer video/mp4, 1.7 to 3.4 MB, from an Express server that
// honours Range (206 and Content-Range) and sends no Cache-Control. There
// is no poster.
//
// velato serves them under the same path, streamed with the visitor's
// Range so a player can start and seek without fetching the whole file,
// and nothing else of that host.
const videoHost = "images.calzedonia.com"

var videoPath = regexp.MustCompile(`^/get/v/[A-Za-z0-9_]{1,120}\.mp4$`)

// classifyVideo is the only thing the video guard may request.
func classifyVideo(raw string) (kind, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
		return 0, false
	}
	if path.Clean(u.Path) != u.Path || !videoPath.MatchString(u.Path) {
		return 0, false
	}
	return kindVideo, true
}

// videos is the guard for Calzedonia's CDN: its own slots and its own
// pauses, so a fault there never stops the shop's pages.
var videos = newVideoGuard("https://" + videoHost)

// maxVideoStreams: the size guide shows three videos, and a player keeps
// its download open while it buffers (up to streamWriteTime), so one
// visitor can hold three slots. Twelve let four people watch the three
// steps at once (audit, #17).
const maxVideoStreams = 12

func newVideoGuard(base string) *upstream {
	u := newUpstreamFor(base, classifyVideo)
	u.streams = make(chan struct{}, maxVideoStreams)
	return u
}

// byteRange accepts the one Range a player sends: a single span of bytes.
var byteRange = regexp.MustCompile(`^bytes=[0-9]{0,15}-[0-9]{0,15}$`)

// localVideo turns a video's URL into velato's path (the same one), or ""
// if it is not one velato serves.
func localVideo(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host != videoHost {
		return ""
	}
	if _, ok := classifyVideo(u.EscapedPath()); !ok {
		return ""
	}
	return u.EscapedPath()
}

func video(w http.ResponseWriter, r *http.Request) {
	p := r.URL.EscapedPath()
	if _, ok := classifyVideo(p); !ok {
		http.NotFound(w, r)
		return
	}
	// A player asks for many ranges of one video: they count as images,
	// whose budget allows dozens a minute.
	if _, ok := imageLimit.take(visitor(r.Context())); !ok {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}
	rng := r.Header.Get("Range")
	if !byteRange.MatchString(rng) || rng == "bytes=-" {
		rng = ""
	}
	resp, release, err := videos.stream(r.Context(), p, rng)
	var paused pausedError
	var pb pushbackError
	switch {
	case errors.As(err, &paused), errors.As(err, &pb):
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "paused", http.StatusServiceUnavailable)
		return
	case errors.Is(err, errNotAllowed):
		http.NotFound(w, r)
		return
	case err != nil:
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "video unavailable", http.StatusBadGateway)
		return
	}
	defer release()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		http.NotFound(w, r)
		return
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable:
		w.Header().Set("Content-Range", resp.Header.Get("Content-Range"))
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	case resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent:
		log.Printf("upstream video answered %d", resp.StatusCode)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "video unavailable", http.StatusBadGateway)
		return
	case resp.Header.Get("Content-Type") != "video/mp4":
		log.Printf("upstream video came as %q", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "not a video", http.StatusBadGateway)
		return
	case resp.ContentLength > streamLimit:
		log.Printf("upstream video too large: %d bytes", resp.ContentLength)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "video too large", http.StatusBadGateway)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "video/mp4")
	h.Set("Accept-Ranges", "bytes")
	if cr := resp.Header.Get("Content-Range"); cr != "" {
		h.Set("Content-Range", cr)
	}
	if resp.ContentLength >= 0 {
		h.Set("Content-Length", fmt.Sprint(resp.ContentLength))
	}
	h.Set("Cache-Control", browserCacheControl(resp.Header, time.Now()))
	w.WriteHeader(resp.StatusCode)
	copyStream(w, resp.Body)
}