package main

import (
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"regexp"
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

// imageWidths are the widths the site itself asks for (measured Dec 2026):
// 35 for colour swatches (always 35x35), 150 and 600 to 1200 on product
// pages, 400 to 1200 in the listings' srcset. A width is mandatory, so
// nobody can make velato fetch full-size originals.
var imageWidths = map[string]bool{"35": true, "150": true, "400": true, "600": true, "800": true, "1200": true}

// swatchWidth is the colour swatches' width; they are square, and the site
// asks for them with sh as well.
const swatchWidth = "35"

// imageFormats are the formats velato asks the image service for: JPEG,
// and PNG where Tezenis's own URL asks for it. Some colour swatches only
// exist that way (measured Dec 2026: 1ZC058_1748_sw.jpg answers 404 with
// sfrm=jpeg and 200 with sfrm=png, the format its product data gives).
var imageFormats = map[string]bool{"jpeg": true, "png": true}

// imageQuery is the query velato sends to the image service, in the order
// the site's own URLs use, so Cloudflare answers from its cache.
func imageQuery(width, format string) string {
	if !imageFormats[format] {
		format = "jpeg"
	}
	if width == swatchWidth {
		return "sw=35&sh=35&sfrm=" + format
	}
	return "sw=" + width + "&sfrm=" + format
}

var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

func image(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !strings.HasPrefix(p, catalogImagePrefix) || !imageExts[strings.ToLower(path.Ext(p))] {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	sw, sh, sfrm := q.Get("sw"), q.Get("sh"), q.Get("sfrm")
	if !imageWidths[sw] || (sfrm != "" && !imageFormats[sfrm]) || (sh != "" && (sw != swatchWidth || sh != swatchWidth)) {
		http.Error(w, "bad image parameters", http.StatusBadRequest)
		return
	}
	proxyImage(w, r, r.URL.EscapedPath()+"?"+imageQuery(sw, sfrm))
}

// The colour samples of the listing filters (#13): 48 px PNGs of
// Tezenis's content library, one per colour, named in English capitals
// (BLACK, BURGUNDY, ANIMALIER...), behind a version segment that changes
// when the file does (measured Dec 2026: all 13 answer image/png, 0.4 to
// 5.8 KB, public, max-age=2592000). Only that folder and only PNG: the
// same samples also exist as SVG, which can carry code, and nothing else
// of the library is served.
const swatchPrefix = "/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/"

var swatchPath = regexp.MustCompile(`^` + regexp.QuoteMeta(swatchPrefix) + `dw[0-9a-f]{8}/filters/colors/[A-Z][A-Z_]{0,31}\.png$`)

// The pictures of Tezenis's own pages: the size guide's illustrations
// (#14) and the guides of tights and bras (measured Dec 2026): JPG, PNG
// and WebP files of the library's images/Landing folder, straight in it
// ("A%20Marrone.jpg", "tappa-008-denari_1ZC08B019-FI.webp") or in one
// folder below (TZN_20221220_Size_Style_guide_restyle,
// TZN_20221220_LP_New_Bra_Guide), all public, max-age=2592000. Only
// those: the same folders also hold the pages' scripts, styles and SVG
// icons, which velato never serves. The rule is checked on the path as
// sent (escaped), the only escape allowed being a space (%20).
var landingImagePath = regexp.MustCompile(`^` + regexp.QuoteMeta(swatchPrefix) + `dw[0-9a-f]{8}/images/Landing/(?:[A-Za-z0-9_]{1,80}/)?(?:[A-Za-z0-9_-]|%20){1,120}\.(?:jpg|png|webp)$`)

// library serves the two kinds of content library images velato uses.
func library(w http.ResponseWriter, r *http.Request) {
	p := r.URL.EscapedPath()
	switch {
	case swatchPath.MatchString(p):
		// The site asks for them without a query, and so does velato.
		proxyImage(w, r, p)
	case landingImagePath.MatchString(p):
		// The pages' pictures can weigh over a megabyte (measured Dec
		// 2026: the trend cards of the guide of tights, PNGs of 1.0 to
		// 1.35 MB), and the image service does not shrink them (404): they
		// are passed on as they arrive instead of being held whole.
		streamImage(w, r, p)
	default:
		http.NotFound(w, r)
	}
}

// localLandingImage turns a picture's URL into velato's path (the same
// one), or "" if it is not one velato serves.
func localLandingImage(raw string) string {
	p := strings.TrimPrefix(strings.TrimSpace(raw), "https://"+upstreamHost)
	if !landingImagePath.MatchString(p) {
		return ""
	}
	return p
}

// localSwatch turns a colour sample's URL into velato's path (the same
// one), or "" if it is not one velato serves.
func localSwatch(raw string) string {
	p := strings.TrimPrefix(raw, "https://"+upstreamHost)
	if !swatchPath.MatchString(p) {
		return ""
	}
	return p
}

// proxyImage fetches one image for a browser and passes it on with the
// time Tezenis lets browsers keep it, and nothing else of the response.
func proxyImage(w http.ResponseWriter, r *http.Request, target string) {
	if _, ok := imageLimit.take(visitor(r.Context())); !ok {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many images", http.StatusTooManyRequests)
		return
	}

	res, err := tezenis.fetch(r.Context(), target)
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
		health.fail(areaImages, "unreachable: "+err.Error())
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	case res.Status == http.StatusNotFound:
		http.NotFound(w, r)
		return
	case res.Status != http.StatusOK:
		health.fail(areaImages, fmt.Sprintf("an image answered %d", res.Status))
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	}
	ct := res.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") || strings.Contains(ct, "svg") {
		health.fail(areaImages, "an image came as "+ct)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "not an image", http.StatusBadGateway)
		return
	}
	health.ok(areaImages)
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
	format := ""
	if u, err := url.Parse(html.UnescapeString(raw)); err == nil {
		format = u.Query().Get("sfrm")
	}
	return p + "?" + imageQuery(width, format)
}

// streamImage passes a large picture on as it arrives, with the same
// answers as proxyImage for every failure.
func streamImage(w http.ResponseWriter, r *http.Request, target string) {
	if _, ok := imageLimit.take(visitor(r.Context())); !ok {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many images", http.StatusTooManyRequests)
		return
	}
	resp, release, err := tezenis.stream(r.Context(), target, "")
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
		health.fail(areaImages, "unreachable: "+err.Error())
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	}
	defer release()
	ct := resp.Header.Get("Content-Type")
	switch {
	case resp.StatusCode == http.StatusNotFound:
		http.NotFound(w, r)
		return
	case resp.StatusCode != http.StatusOK:
		health.fail(areaImages, fmt.Sprintf("an image answered %d", resp.StatusCode))
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	case !strings.HasPrefix(ct, "image/") || strings.Contains(ct, "svg"):
		health.fail(areaImages, "an image came as "+ct)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "not an image", http.StatusBadGateway)
		return
	case resp.ContentLength > streamLimit:
		log.Printf("upstream image too large: %d bytes", resp.ContentLength)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "image too large", http.StatusBadGateway)
		return
	}
	health.ok(areaImages)
	w.Header().Set("Content-Type", ct)
	if resp.ContentLength >= 0 {
		w.Header().Set("Content-Length", fmt.Sprint(resp.ContentLength))
	}
	w.Header().Set("Cache-Control", browserCacheControl(resp.Header, time.Now()))
	copyStream(w, resp.Body)
}

// copyStream copies an upstream body to the browser, up to streamLimit,
// giving itself streamWriteTime past the server's general write timeout.
func copyStream(w http.ResponseWriter, body io.Reader) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(streamWriteTime))
	if _, err := io.Copy(w, io.LimitReader(body, streamLimit)); err != nil {
		// A visitor leaving mid-way is ordinary; nothing else to do.
		return
	}
}
