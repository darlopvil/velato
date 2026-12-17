package main

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

// A product listing (category pages, and search later): Tezenis renders it
// on the server, 24 products a page (measured Dec 2026). Each product card
// starts at an element with the class product-tile and ends at the
// <!-- END_dwmarker --> comment that follows it.

const tilesPerPage = 24

// tile is one product card.
type tile struct {
	Path   string // velato's (and Tezenis's) product page
	Name   string
	Price  string // formatted, "5,99 €"
	Image  string // velato path at 400 px
	Srcset string
	Colors string // as Tezenis writes it: "11 Colores"
	Promo  string // a multi-buy offer: "4x18,99 € | 6x24,99 €"
	New    bool
}

type listing struct {
	Count int
	Tiles []tile
}

var (
	tileStart   = regexp.MustCompile(`class="product-tile[\s"]`)
	tileEnd     = "END_dwmarker"
	titleTag    = regexp.MustCompile(`<[^>]*\bpdp-link__title\b[^>]*>`)
	productPath = regexp.MustCompile(`^/es/product/[a-z0-9_-]+-[0-9A-Z]{4,16}_color_[0-9A-Z]{1,8}\.html$`)
	priceAttr   = regexp.MustCompile(`itemprop=price content="([0-9]+(?:\.[0-9]+)?)"`)
	tileImage   = regexp.MustCompile(`<img class="tile-image[\s"][^>]*\ssrc="([^"]+)"`)
	colorsText  = regexp.MustCompile(`swatches__variation-number"\s*>\s*([^<]*?)\s*<`)
	labelTag    = regexp.MustCompile(`<(?:p|div)\s+class="(label-cta[^"]*)"[^>]*>([^<]*)<`)
	// The count of the whole listing ("125 Productos"), after the menu.
	countText = regexp.MustCompile(`(?i)\b([0-9][0-9.]*)\s+productos\b`)
)

// parseListing reads the product cards and the total count of a listing
// page. A page with no cards is not an error: some menu entries are
// content pages, and an empty category is possible.
func parseListing(page []byte) listing {
	s := string(page)
	var l listing

	after := 0
	if i := strings.Index(s, menuEnd); i >= 0 {
		after = i
	}
	if m := countText.FindStringSubmatch(s[after:]); m != nil {
		l.Count, _ = strconv.Atoi(strings.ReplaceAll(m[1], ".", ""))
	}

	for _, loc := range tileStart.FindAllStringIndex(s, -1) {
		end := strings.Index(s[loc[0]:], tileEnd)
		if end < 0 {
			break
		}
		if t, ok := parseTile(s[loc[0] : loc[0]+end]); ok {
			l.Tiles = append(l.Tiles, t)
		}
	}
	if l.Count < len(l.Tiles) {
		l.Count = len(l.Tiles)
	}
	return l
}

// parseTile reads one card. The Spanish name is in the title of the
// product link; data-item_name, though present, is in English.
func parseTile(b string) (tile, bool) {
	var t tile
	tag := titleTag.FindString(b)
	t.Path = firstGroup(hrefAttr, tag)
	t.Name = strings.TrimSpace(html.UnescapeString(firstGroup(titleAttr, tag)))
	if !productPath.MatchString(t.Path) || t.Name == "" {
		return tile{}, false
	}
	if m := priceAttr.FindStringSubmatch(b); m != nil {
		t.Price = formatPrice(m[1])
	}
	if m := tileImage.FindStringSubmatch(b); m != nil {
		src := html.UnescapeString(m[1])
		t.Image = localImage(src, "400")
		if t.Image != "" {
			t.Srcset = localImage(src, "400") + " 400w, " + localImage(src, "600") + " 600w, " + localImage(src, "800") + " 800w"
		}
	}
	if m := colorsText.FindStringSubmatch(b); m != nil {
		t.Colors = strings.TrimSpace(html.UnescapeString(m[1]))
	}
	// Labels the page shows from the start. "Agotado online" is the quick
	// buy overlay, shown or hidden by script, so it is never read here.
	for _, m := range labelTag.FindAllStringSubmatch(b, -1) {
		class, text := m[1], strings.TrimSpace(html.UnescapeString(m[2]))
		if text == "" || hasClass(class, "hidden") || hasClass(class, "hide") {
			continue
		}
		switch {
		case hasClass(class, "js-promo-msg"):
			t.Promo = text
		case hasClass(class, "label-cta--new"):
			t.New = true
		}
	}
	return t, true
}

// formatPrice writes "5.99" the Spanish way: "5,99 €".
func formatPrice(v string) string {
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return ""
	}
	return strings.Replace(strconv.FormatFloat(f, 'f', 2, 64), ".", ",", 1) + " €"
}
