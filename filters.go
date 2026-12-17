package main

import (
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Listing filters (#13), as Tezenis builds them (measured Dec 2026 on
// /es/mujer/ropa_interior/braguitas/):
//
//   - A filter is a pair of parameters on the category's own address:
//     prefn1=color&prefv1=Negro. Several values of one filter are joined
//     with "|" and add up (Negro|Blanco: 106 products, Negro alone: 63);
//     different filters are numbered pairs and narrow down
//     (prefn2=size&prefv2=XS: 24).
//   - The pairs are not always in the order they were chosen: Tezenis
//     puts collectionType first. Each pair is checked on its own.
//   - Every value of the panel is a plain link whose address already is
//     the result of clicking it: adding the value, or removing it when it
//     is checked (data-checked="true"). The sort order is kept; sorting
//     and pagination keep the filters. velato copies those links rather
//     than working out the combinations itself.
//   - Each filter's header has its name (Color, Talla, Categoría, Tejido,
//     Colección); a value's name is its data-value-id, which is also the
//     text the panel shows (Tezenis shows the Categoría values in English,
//     "Brazilian cuts", and so does velato).
//   - Every value is in the page twice (the desktop list and the phone
//     one), and each colour has a sample: a 48 px PNG of Tezenis's content
//     library (see swatchPath).

// filter is one active filter: an attribute and the values chosen in it.
type filter struct {
	Attr   string
	Values []string
}

// filterGroup is one filter of the panel, with its values.
type filterGroup struct {
	Attr    string
	Label   string
	Checked int
	Values  []filterValue
}

// filterValue is one value of the panel: a link that adds it, or removes
// it if it is checked.
type filterValue struct {
	Label   string
	URL     string
	Swatch  string
	Checked bool
}

// hiddenField keeps a listing's search and filters in the sort form.
type hiddenField struct {
	Name  string
	Value string
}

// The limits of a filter in velato's addresses: Tezenis offers five
// filters on a category, of up to 13 values, with names of a few words.
const (
	maxFilters          = 8
	maxFilterValues     = 30
	maxFilterValueRunes = 100
)

var (
	filterParam = regexp.MustCompile(`^pref([nv])([1-9][0-9]?)$`)
	filterAttr  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,31}$`)
)

// parseFilters reads the numbered prefn/prefv pairs of a query. ok is
// false when a pair is missing a half, the numbers skip one, an attribute
// repeats or a value is not reasonable, so the route can answer 400.
func parseFilters(q url.Values) (filters []filter, ok bool) {
	n := 0
	for key := range q {
		m := filterParam.FindStringSubmatch(key)
		if m == nil {
			if strings.HasPrefix(key, "prefn") || strings.HasPrefix(key, "prefv") {
				return nil, false
			}
			continue
		}
		i, _ := strconv.Atoi(m[2])
		if i > maxFilters {
			return nil, false
		}
		n = max(n, i)
	}
	seen := map[string]bool{}
	for i := 1; i <= n; i++ {
		num := strconv.Itoa(i)
		attr, raw := q.Get("prefn"+num), q.Get("prefv"+num)
		if !filterAttr.MatchString(attr) || seen[attr] {
			return nil, false
		}
		seen[attr] = true
		values := strings.Split(raw, "|")
		if len(values) > maxFilterValues {
			return nil, false
		}
		for _, v := range values {
			r := utf8.RuneCountInString(v)
			if r < 1 || r > maxFilterValueRunes || strings.IndexFunc(v, unicode.IsControl) >= 0 {
				return nil, false
			}
		}
		filters = append(filters, filter{Attr: attr, Values: values})
	}
	return filters, true
}

// filterQuery writes the filters as Tezenis does: numbered pairs, spaces
// as %20 and the values joined with %7C.
func filterQuery(filters []filter) []string {
	var parts []string
	for i, f := range filters {
		num := strconv.Itoa(i + 1)
		parts = append(parts, "prefn"+num+"="+queryEscape(f.Attr), "prefv"+num+"="+queryEscape(strings.Join(f.Values, "|")))
	}
	return parts
}

func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// filterFields are the hidden fields that keep a listing's search and
// filters when it is sorted.
func filterFields(query string, filters []filter) []hiddenField {
	var fields []hiddenField
	if query != "" {
		fields = append(fields, hiddenField{"q", query})
	}
	for i, f := range filters {
		num := strconv.Itoa(i + 1)
		fields = append(fields, hiddenField{"prefn" + num, f.Attr}, hiddenField{"prefv" + num, strings.Join(f.Values, "|")})
	}
	return fields
}

var (
	filterHeader  = regexp.MustCompile(`data-analytics-refinement-id="([^"]+)"`)
	filterName    = regexp.MustCompile(`class="filter-name">\s*([^<]*?)\s*<`)
	filterAnchor  = regexp.MustCompile(`<a\s[^>]*\bdata-attribute-id="[^"]*"[^>]*>`)
	tagAttribute  = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	swatchSrcset  = regexp.MustCompile(`srcset="([^"\s]+?\.png)`)
	filterNameWin = 3000
)

// parseFilterPanel reads the filters a listing page offers, with velato's
// links for each value. A value whose link is not one velato would follow
// (another page, an unknown parameter) is shown without a link.
func parseFilterPanel(page []byte, path string) []filterGroup {
	s := string(page)
	var groups []filterGroup
	index := map[string]int{}
	for _, m := range filterHeader.FindAllStringSubmatchIndex(s, -1) {
		attr := s[m[2]:m[3]]
		if _, dup := index[attr]; dup {
			continue
		}
		label := attr
		if n := filterName.FindStringSubmatch(s[m[1]:min(len(s), m[1]+filterNameWin)]); n != nil && n[1] != "" {
			label = html.UnescapeString(n[1])
		}
		index[attr] = len(groups)
		groups = append(groups, filterGroup{Attr: attr, Label: label})
	}

	seen := map[string]bool{}
	for _, m := range filterAnchor.FindAllStringIndex(s, -1) {
		a := map[string]string{}
		for _, kv := range tagAttribute.FindAllStringSubmatch(s[m[0]:m[1]], -1) {
			a[kv[1]] = html.UnescapeString(kv[2])
		}
		g, ok := index[a["data-attribute-id"]]
		label := strings.TrimSpace(a["data-value-id"])
		if !ok || label == "" || seen[a["data-attribute-id"]+"\x00"+label] {
			continue
		}
		seen[a["data-attribute-id"]+"\x00"+label] = true
		v := filterValue{Label: label, URL: filterLink(a["href"], path), Checked: a["data-checked"] == "true"}
		body := s[m[1]:]
		if end := strings.Index(body, "</a>"); end >= 0 {
			body = body[:end]
		}
		if src := swatchSrcset.FindStringSubmatch(body); src != nil {
			v.Swatch = localSwatch(src[1])
		}
		if v.Checked {
			groups[g].Checked++
		}
		groups[g].Values = append(groups[g].Values, v)
	}

	var out []filterGroup
	for _, g := range groups {
		if len(g.Values) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// filterLink turns a filter link of Tezenis's panel into velato's, or ""
// if it leads anywhere but the same listing with valid filters. On a
// search the link carries the search (q) as well.
func filterLink(href, path string) string {
	u, err := url.Parse(href)
	if err != nil || (u.Host != "" && u.Host != upstreamHost) || u.Path != path {
		return ""
	}
	q := u.Query()
	filters, ok := parseFilters(q)
	sort, query := q.Get("srule"), q.Get("q")
	if !ok || (sort != "" && !sortRules[sort]) || (query != "" && !paramChecks["q"](query)) || (path == searchPath) != (query != "") {
		return ""
	}
	return listingURL(path, query, filters, sort, 0)
}
