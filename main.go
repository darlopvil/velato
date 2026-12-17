package main

import (
	"embed"
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

var (
	//go:embed templates
	templatesFS embed.FS

	//go:embed static
	staticFS embed.FS
)

// env returns the value of an environment variable, or fallback when it is
// unset or empty.
func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// writeTimeout is how long the server gives itself to answer a request. The
// upstream client gives up long before it (requestTimeout), so a slow
// Tezenis ends in a clean error page instead of a dropped connection.
const writeTimeout = 30 * time.Second

func main() {
	// The default host is 0.0.0.0 rather than localhost: inside a container,
	// localhost would leave the process unreachable.
	defaultPort, err := strconv.Atoi(env("VELATO_PORT", "8080"))
	if err != nil {
		log.Fatalf("VELATO_PORT is not a valid number: %v", err)
	}
	port := flag.Int("p", defaultPort, "Listen port")
	host := flag.String("h", env("VELATO_HOST", "0.0.0.0"), "Listen address")
	probePath := flag.String("probe", "", "Request one path from tezenis.com (for example /es/search/?q=pijama) with the guard's headers, print a summary and exit")
	flag.Parse()

	if *probePath != "" {
		os.Exit(probe(*probePath, os.Stdout, os.Stderr))
	}

	srv := &http.Server{
		Addr:              *host + ":" + strconv.Itoa(*port),
		Handler:           routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

// routes builds every route of the site. Tezenis's own paths are mirrored
// one to one, so a browser redirect rule only has to change the host.
func routes() http.Handler {
	mux := http.NewServeMux()

	// The market's home is the shop window. "/" goes to it, as tezenis.com
	// sends its visitors to their market.
	mux.HandleFunc("GET /es/{$}", home)
	// Search, at Tezenis's search path.
	mux.HandleFunc("GET /es/search/{$}", search)
	mux.HandleFunc("GET /es/search", searchWithoutSlash)
	// Product pages, at the path Tezenis's listings link.
	mux.HandleFunc("GET /es/product/", product)
	mux.HandleFunc("GET "+sizeGuidePath, sizeGuide)
	mux.HandleFunc("POST "+sizeGuidePath, sizeGuide)
	for p := range styleGuidePages {
		mux.HandleFunc("GET "+p, styleGuide)
	}
	// Every other page under the market is a category listing.
	mux.HandleFunc("GET /es/", category)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/es/", http.StatusFound)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, http.StatusNotFound, "error", pageData{
			Title:   ui.NotFoundTitle,
			Message: ui.NotFoundMessage,
		})
	})

	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		render(w, http.StatusOK, "about", pageData{Title: ui.About})
	})

	// Browsers request /favicon.ico without looking at the <head>.
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusMovedPermanently)
	})

	// Product photos, under the same path as Tezenis's image service.
	mux.HandleFunc("GET "+catalogImagePrefix, image)
	mux.HandleFunc("GET "+swatchPrefix, library)
	mux.HandleFunc("GET /get/v/", video)

	// Health checks for monitors (#11).
	mux.HandleFunc("GET /health", healthCheck)
	mux.HandleFunc("GET /health/full", healthFull)

	mux.HandleFunc("/robots.txt", robots)

	mux.Handle("/static/", staticFiles())

	return headers(withVisitor(mux))
}
