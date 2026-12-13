package main

import (
	"errors"
	"net/http"
	"path"
	"strings"
	"time"
)

// Product photos, mirrored under the same path as on Tezenis's image
// service, so a browser redirect rule only changes the host. velato keeps
// none of them: each one is fetched when a browser asks for it, and the
// browser may keep it for as long as Tezenis allows (#4).

// catalogImagePrefix is the part of the image service that holds the
// catalogue's photos (measured Dec 2026: every product and swatch image).
const catalogImagePrefix = imagePrefix + "on/demandware.static/-/Sites-TEZ_EC_COM/"

// imageWidths are the widths the site itself asks for: 150 on the product
// page, 400 to 1200 in the listings' srcset (measured Dec 2026). A width is
// mandatory, so nobody can make velato fetch full-size originals.
var imageWidths = map[string]bool{"150": true, "400": true, "600": true, "800": true, "1200": true}

var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

func image(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !strings.HasPrefix(p, catalogImagePrefix) || !imageExts[strings.ToLower(path.Ext(p))] {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	sw, sfrm := q.Get("sw"), q.Get("sfrm")
	if !imageWidths[sw] || (sfrm != "" && sfrm != "jpeg") {
		http.Error(w, "bad image parameters", http.StatusBadRequest)
		return
	}
	if _, ok := imageLimit.take(visitor(r.Context())); !ok {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many images", http.StatusTooManyRequests)
		return
	}

	// The same order as the site's own URLs, so Cloudflare answers from
	// its cache.
	upstreamPath := r.URL.EscapedPath() + "?sw=" + sw
	if sfrm != "" {
		upstreamPath += "&sfrm=" + sfrm
	}
	res, err := tezenis.fetch(r.Context(), upstreamPath)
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
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	case res.Status == http.StatusNotFound:
		http.NotFound(w, r)
		return
	case res.Status != http.StatusOK:
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	}
	ct := res.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") || strings.Contains(ct, "svg") {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "not an image", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	_, _ = w.Write(res.Body)
}

// localImage turns a Tezenis catalogue image URL into velato's own path
// with the given width, or "" if it is not one velato serves.
func localImage(raw, width string) string {
	p := strings.TrimPrefix(raw, "https://"+upstreamHost)
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if !strings.HasPrefix(p, catalogImagePrefix) || !imageExts[strings.ToLower(path.Ext(p))] || !imageWidths[width] {
		return ""
	}
	return p + "?sw=" + width + "&sfrm=jpeg"
}