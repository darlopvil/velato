package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const stepVideo = "/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step1_m_tzn.mp4"

func fakeVideos(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	old := videos
	videos = newVideoGuard(srv.URL)
	t.Cleanup(func() { srv.Close(); videos = old })
}

func getRange(t *testing.T, path, rng string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	routes().ServeHTTP(rec, req)
	return rec
}

func TestClassifyVideo(t *testing.T) {
	for raw, ok := range map[string]bool{
		stepVideo:          true,
		stepVideo + "?x=1": false,
		"/get/v/../x.mp4":  false,
		"/get/v/a/b.mp4":   false,
		"/get/v/x.mov":     false,
		"/get/i/x.jpg":     false,
		"https://images.calzedonia.com" + stepVideo: false,
	} {
		if _, got := classifyVideo(raw); got != ok {
			t.Errorf("classifyVideo(%q) = %v", raw, got)
		}
	}
	if got := localVideo("https://images.calzedonia.com" + stepVideo); got != stepVideo {
		t.Errorf("localVideo: %q", got)
	}
	for _, bad := range []string{"http://images.calzedonia.com" + stepVideo, "https://evil.example" + stepVideo, stepVideo} {
		if got := localVideo(bad); got != "" {
			t.Errorf("localVideo(%q) = %q", bad, got)
		}
	}
}

// As measured in Dec 2026: the CDN honours Range with 206 and a
// Content-Range, and sends no Cache-Control.
func TestVideoRange(t *testing.T) {
	var asked atomic.Value
	body := strings.Repeat("V", 3372121)
	fakeVideos(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI() + " | " + r.Header.Get("Range"))
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		if r.Header.Get("Range") == "bytes=0-1" {
			w.Header().Set("Content-Range", "bytes 0-1/3372121")
			w.Header().Set("Content-Length", "2")
			w.WriteHeader(http.StatusPartialContent)
			w.Write([]byte("VV"))
			return
		}
		w.Header().Set("Content-Length", "3372121")
		w.Write([]byte(body))
	})
	rec := getRange(t, stepVideo, "bytes=0-1")
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "VV" || rec.Header().Get("Content-Range") != "bytes 0-1/3372121" ||
		rec.Header().Get("Content-Type") != "video/mp4" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("range: status %d, body %q, headers %v", rec.Code, rec.Body.String(), rec.Header())
	}
	if got := asked.Load(); got != stepVideo+" | bytes=0-1" {
		t.Errorf("asked the CDN %q", got)
	}
	rec = getRange(t, stepVideo, "bytes=0-1, 5-9; x=evil")
	if rec.Code != http.StatusOK || rec.Body.Len() != len(body) {
		t.Errorf("an odd Range is not passed on: status %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if got := asked.Load(); got != stepVideo+" | " {
		t.Errorf("asked the CDN %q", got)
	}
}

func TestVideoRefusals(t *testing.T) {
	var hits atomic.Int32
	fakeVideos(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html>"))
	})
	for _, p := range []string{"/get/v/x.mov", "/get/v/a/b.mp4", "/get/v/" + strings.Repeat("a", 130) + ".mp4"} {
		if rec := getRange(t, p, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d", p, rec.Code)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("refused paths reached the CDN %d times", hits.Load())
	}
	if rec := getRange(t, stepVideo, ""); rec.Code != http.StatusBadGateway {
		t.Errorf("HTML instead of a video: status %d", rec.Code)
	}
}

// The computer versions answer 503 from Akamai: the video guard pauses,
// the shop's pages do not.
func TestVideoOutageLeavesPagesAlone(t *testing.T) {
	freshLimits(t)
	fakeVideos(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	if rec := getRange(t, stepVideo, ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d", rec.Code)
	}
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(menuFixture)) })
	if rec := get(t, "/es/"); rec.Code != http.StatusOK {
		t.Errorf("home after a video outage: status %d", rec.Code)
	}
}

// Four people watching the size guide's three videos at once fit, and the
// shop's own slots stay apart (audit, #17).
func TestVideoSlots(t *testing.T) {
	if cap(videos.streams) != 12 || cap(tezenis.streams) != maxStreams || videos.streams == tezenis.streams {
		t.Errorf("video slots %d, shop slots %d", cap(videos.streams), cap(tezenis.streams))
	}
}