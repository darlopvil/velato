package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// searchPath is Tezenis's search page; /es/search without the slash
// redirects to it, as on Tezenis (measured Dec 2026).
const searchPath = "/es/search/"

// search shows Tezenis's results for a query with the same cards, sorting
// and pagination as a category. Tezenis answers every search with a 200,
// also one that matches a category name ("braguitas") and one with no
// results, which carries no cards and no count (measured Dec 2026). It
// offers the same filters as a category, with q first in their links (q,
// the filters, srule). The query never reaches velato's logs.
func search(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("cgid") && !r.URL.Query().Has("q") {
		byCategoryID(w, r)
		return
	}
	// An empty search box sends "?q=": nothing to search, back home.
	if strings.TrimSpace(r.URL.Query().Get("q")) == "" {
		http.Redirect(w, r, "/es/", http.StatusFound)
		return
	}
	q, ok := cleanQuery(r.URL.Query(), "q", "srule", "start", "sz")
	filters, filtersOK := parseFilters(r.URL.Query())
	if !ok || !filtersOK {
		renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
		return
	}
	query := strings.TrimSpace(q.Get("q"))
	start, _ := strconv.Atoi(q.Get("start"))
	if start%tilesPerPage != 0 {
		renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
		return
	}
	sort := q.Get("srule")
	if !allow(w, r, pageLimit) {
		return
	}

	res, ok := fetchPage(w, r, listingURL(searchPath, query, filters, sort, start))
	if !ok {
		return
	}
	body := string(res.Body) // one copy for both readers (see category)
	page := categoryPage{
		Path:       searchPath,
		Query:      query,
		Listing:    parseListing(body),
		Sort:       sort,
		SortFields: filterFields(query, filters),
		Filters:    parseFilterPanel(body, searchPath),
	}
	if len(filters) > 0 {
		page.ClearFilters = listingURL(searchPath, query, nil, sort, 0)
	}
	if page.Listing.Count > 0 && len(page.Listing.Tiles) == 0 {
		health.fail(areaListing, "a search counts products but no card could be read")
	} else if len(page.Listing.Tiles) > 0 {
		health.ok(areaListing)
	}
	for _, id := range sortIDs {
		page.Sorts = append(page.Sorts, sortOption{ID: id, Label: ui.SortLabels[id], Selected: id == sort})
	}
	page.Pages, page.Previous, page.Next = paginate(searchPath, query, filters, sort, start, page.Listing.Count)

	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "category", pageData{Title: ui.searchTitle(query), Query: query, Category: &page})
}

// searchWithoutSlash sends /es/search?q=... to /es/search/?q=..., as
// Tezenis does.
func searchWithoutSlash(w http.ResponseWriter, r *http.Request) {
	target := searchPath
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}