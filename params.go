package main

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Every query parameter velato accepts, each with its own check. A route
// names the ones it uses; anything else in the query is dropped, so no
// unexpected parameter ever reaches Tezenis.
var paramChecks = map[string]func(string) bool{
	// q is a search: text of reasonable length, without control characters.
	"q": func(v string) bool {
		n := utf8.RuneCountInString(v)
		return n >= 1 && n <= maxQueryRunes && strings.IndexFunc(v, unicode.IsControl) < 0
	},
	// start and sz are Tezenis's pagination: an offset, and the page size
	// it uses everywhere (24).
	"start": regexp.MustCompile(`^[0-9]{1,5}$`).MatchString,
	"sz":    func(v string) bool { return v == "24" },
	// srule is the sort order: only the ones the site offers.
	"srule": func(v string) bool { return sortRules[v] },
	// pid is a product: style and colour, as in 1PL2300_color_667Z.
	"pid": regexp.MustCompile(`^[0-9A-Z]{4,16}_color_[0-9A-Z]{1,8}$`).MatchString,
	// sw and sfrm are the image service's width and format: only the ones
	// the site itself uses (see imageWidths).
	"sw":   func(v string) bool { return imageWidths[v] },
	"sfrm": func(v string) bool { return imageFormats[v] },
}

// maxQueryRunes is the length of velato's own search box.
const maxQueryRunes = 200

// sortRules are the sort orders offered on Tezenis's listings (measured
// in Dec 2026).
var sortRules = map[string]bool{
	"top-sellers": true, "price-low-to-high": true, "price-high-to-low": true,
	"new-arrivals-cs": true, "product-name-ascending": true,
	"product-name-descending": true,
}

// cleanQuery keeps the parameters in names that pass their check, the
// first value of each, and drops everything else. ok is false when a
// named parameter is present but invalid, so the route can answer 400
// instead of silently showing something else.
func cleanQuery(q url.Values, names ...string) (clean url.Values, ok bool) {
	clean = url.Values{}
	ok = true
	for _, name := range names {
		vals, present := q[name]
		if !present || len(vals) == 0 {
			continue
		}
		check, known := paramChecks[name]
		if !known {
			panic("cleanQuery: no check for " + name)
		}
		if !check(vals[0]) {
			ok = false
			continue
		}
		clean.Set(name, vals[0])
	}
	return clean, ok
}
