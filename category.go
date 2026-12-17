package main

import (
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// sortOption is one of the sort orders Tezenis offers on its listings
// (srule, measured Dec 2026); the empty one is its default order.
type sortOption struct {
	ID       string
	Label    string
	Selected bool
}

var sortIDs = []string{"", "top-sellers", "new-arrivals-cs", "price-low-to-high", "price-high-to-low", "product-name-ascending", "product-name-descending"}

// pageLink is one link of the pagination.
type pageLink struct {
	Number  int
	URL     string
	Current bool
}

// categoryPage is what the listing template shows, for a category or a
// search.
type categoryPage struct {
	Path         string
	Query        string // the search, on search pages
	Crumbs       []*menuNode
	Sidebar      *menuNode
	Listing      listing
	Sorts        []sortOption
	Sort         string
	SortFields   []hiddenField // the search and filters, kept when sorting
	Filters      []filterGroup
	ClearFilters string // the listing without filters, when some are on
	Pages        []pageLink
	Previous     string
	Next         string
}

// category is the shop window of one category: its products, 24 a page,
// with its subcategories and filters beside them. One request to the same
// page on Tezenis, which also carries the menu and the filters, so nothing
// else is asked.
func category(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !categoryPath.MatchString(path) {
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
		return
	}
	if _, ok := classify(path); !ok {
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
		return
	}
	q, ok := cleanQuery(r.URL.Query(), "srule", "start", "sz")
	filters, filtersOK := parseFilters(r.URL.Query())
	if !ok || !filtersOK {
		renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
		return
	}
	start, _ := strconv.Atoi(q.Get("start"))
	if start%tilesPerPage != 0 {
		renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
		return
	}
	sort := q.Get("srule")
	if !allow(w, r, pageLimit) {
		return
	}

	res, ok := fetchPage(w, r, listingURL(path, "", filters, sort, start))
	if !ok {
		return
	}
	// One copy of the page as text for every reader below: a page can
	// weigh 2 MB, and each reader making its own would take four times
	// that (audit, #17).
	body := string(res.Body)
	listing := parseListing(body)
	// A guide of Tezenis's (tights, bras) lives at a category's address
	// but lists no products: it is shown as the content it is.
	if listing.Count == 0 && len(listing.Tiles) == 0 {
		if content := parseContentPage(body); content != nil {
			w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
			render(w, http.StatusOK, "content", pageData{Title: content.Title, Content: content})
			return
		}
	}
	page := categoryPage{
		Path:       path,
		Listing:    listing,
		Sort:       sort,
		SortFields: filterFields("", filters),
		Filters:    parseFilterPanel(body, path),
	}
	if len(filters) > 0 {
		page.ClearFilters = listingURL(path, "", nil, sort, 0)
	}
	if menu, err := parseMenu(body); err == nil {
		page.Crumbs = findPath(menu, path)
		health.ok(areaMenu)
	} else {
		log.Printf("category: %v", err)
		health.fail(areaMenu, "unreadable on a category page")
	}
	switch {
	case page.Listing.Count > 0 && len(page.Listing.Tiles) == 0:
		health.fail(areaListing, "a page counts products but no card could be read")
	case len(page.Listing.Tiles) > 0:
		health.ok(areaListing)
	}
	if n := len(page.Crumbs); n > 0 {
		page.Sidebar = page.Crumbs[n-1]
		if len(page.Sidebar.Children) == 0 && n > 1 {
			page.Sidebar = page.Crumbs[n-2]
		}
		carryListing(page.Sidebar, page.Sidebar.Path, listingURL("", "", filters, sort, 0))
	}
	for _, id := range sortIDs {
		page.Sorts = append(page.Sorts, sortOption{ID: id, Label: ui.SortLabels[id], Selected: id == sort})
	}
	page.Pages, page.Previous, page.Next = paginate(path, "", filters, sort, start, page.Listing.Count)

	title := labelFromSlug(path)
	if n := len(page.Crumbs); n > 0 {
		title = page.Crumbs[n-1].Label
	}
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "category", pageData{Title: title, Category: &page})
}

// listingURL builds a listing's address in the order Tezenis's own links
// use: q, the filters, srule, start, sz. The first page of a category
// without a sort order is the bare path, as the menu links it.
func listingURL(path, query string, filters []filter, sort string, start int) string {
	var parts []string
	if query != "" {
		parts = append(parts, "q="+url.QueryEscape(query))
	}
	parts = append(parts, filterQuery(filters)...)
	if sort == "" && start == 0 {
		if len(parts) == 0 {
			return path
		}
		return path + "?" + strings.Join(parts, "&")
	}
	if sort != "" {
		// sort is one of sortRules: plain letters and hyphens.
		parts = append(parts, "srule="+sort)
	}
	parts = append(parts, "start="+strconv.Itoa(start), "sz="+strconv.Itoa(tilesPerPage))
	return path + "?" + strings.Join(parts, "&")
}

// paginate links every page of a listing, with previous and next.
func paginate(path, query string, filters []filter, sort string, start, count int) (pages []pageLink, previous, next string) {
	total := (count + tilesPerPage - 1) / tilesPerPage
	if total <= 1 {
		return nil, "", ""
	}
	current := start / tilesPerPage
	for i := 0; i < total; i++ {
		pages = append(pages, pageLink{Number: i + 1, URL: listingURL(path, query, filters, sort, i*tilesPerPage), Current: i == current})
	}
	if current > 0 {
		previous = listingURL(path, query, filters, sort, (current-1)*tilesPerPage)
	}
	if current < total-1 {
		next = listingURL(path, query, filters, sort, (current+1)*tilesPerPage)
	}
	return pages, previous, next
}

// carryListing makes the sidebar's links keep the listing's filters and
// sort order, so a size chosen once stays on while moving between kinds
// of bra. Tezenis does the same in its links to subcategories (measured
// Dec 2026: balconette/?prefn1=size&prefv1=85C&srule=price-low-to-high,
// and ?srule= alone without filters). Only links below the sidebar's
// category carry them: a grouped link to another branch of the menu
// leads to other products, which those filters may not fit. The
// breadcrumbs keep plain links.
func carryListing(n *menuNode, root, query string) {
	if query == "" || n == nil {
		return
	}
	if strings.HasPrefix(n.Path, root) {
		n.Query = query
	}
	for _, c := range n.Children {
		carryListing(c, root, query)
	}
}