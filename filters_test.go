package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

const braguitas = "/es/mujer/ropa_interior/braguitas/"

// panelValue is one value of the filter panel as measured in Dec 2026 on
// braguitas/?prefn1=color&prefv1=Negro&srule=price-low-to-high.
type panelValue struct{ attr, value, checked, href, png string }

var measuredPanel = []panelValue{
	{"color", "Negro", "true", braguitas + "?srule=price-low-to-high", "dw9954b9ac/filters/colors/BLACK.png"},
	{"color", "Marr&oacute;n", "false", braguitas + "?prefn1=color&amp;prefv1=Negro%7CMarr%C3%B3n&amp;srule=price-low-to-high", "dw3dc80868/filters/colors/BROWN.png"},
	{"color", "Animalier", "false", braguitas + "?prefn1=color&amp;prefv1=Negro%7CAnimalier&amp;srule=price-low-to-high", "dw36e8e127/filters/colors/ANIMALIER.png"},
	{"size", "XS", "false", braguitas + "?prefn1=color&amp;prefv1=Negro&amp;prefn2=size&amp;prefv2=XS&amp;srule=price-low-to-high", ""},
	{"productType", "Brazilian cuts", "false", braguitas + "?prefn1=color&amp;prefv1=Negro&amp;prefn2=productType&amp;prefv2=Brazilian%20cuts&amp;srule=price-low-to-high", ""},
	{"collectionType", "Colecci&oacute;n b&aacute;sica", "false", braguitas + "?prefn1=collectionType&amp;prefv1=Colecci%C3%B3n%20b%C3%A1sica&amp;prefn2=color&amp;prefv2=Negro&amp;srule=price-low-to-high", ""},
	// Traps: a link to another page, and one with an unknown sort order.
	{"collectionType", "Otra", "false", "/es/mujer/pijamas/?prefn1=collectionType&amp;prefv1=Otra", ""},
	{"collectionType", "Rara", "false", braguitas + "?prefn1=collectionType&amp;prefv1=Rara&amp;srule=evil", ""},
}

var measuredHeaders = []struct{ id, attr, name string }{
	{"color", "color", "Color"},
	{"talla", "size", "Talla"},
	{"categor&iacute;a", "productType", "Categor&iacute;a"},
	{"colecci&oacute;n", "collectionType", "Colecci&oacute;n"},
}

// panelFixture writes the panel the way Tezenis does: a header per filter,
// then its values twice (the desktop list and the phone one); colours
// carry an SVG sample with a PNG one in srcset; sizes put href before
// data-checked.
func panelFixture() string {
	var b strings.Builder
	b.WriteString(`<div class="quick-filter-chips"><a class="quick-filter-chip js-quick-filter-chip " data-filter-id="color" data-filter-name="Color">Color</a></div><div class="refinements">`)
	for _, h := range measuredHeaders {
		fmt.Fprintf(&b, `<div id="%[3]s" class="filter refinement refinement-%[1]s " data-refinement-id="%[1]s" data-analytics-refinement-id="%[2]s">
<div class="refinement-header refinement-header--tezenis">
<span class="filter-name">%[3]s</span>
<span class="%[2]s-checked-counter refinement-header__counter d-none">
(0)
</span>
</div>
<div class="filter-body refinement-body refinement-body--tezenis">`, h.id, h.attr, h.name)
		for _, list := range []string{"hide-for-small-only", "show-for-small-only"} {
			fmt.Fprintf(&b, `<ul class="values content %s">`, list)
			for _, v := range measuredPanel {
				if v.attr != h.attr {
					continue
				}
				if v.png != "" {
					svg := strings.ReplaceAll(v.png, ".png", ".svg")
					fmt.Fprintf(&b, `<li tabindex="-1" title="Filtrar por Color: %[2]s" class="analytic-value-container value color ">
<a tabindex="0" role="button" data-attribute-id="%[1]s" data-value-id="%[2]s" data-checked="%[3]s" href="%[4]s" rel="nofollow" class="swatch choice-pill choice-pill--color no-hover  " >
<span class="choice-pill__content">
<img tabindex="-1"
src="%[5]s%[6]s"
srcset="%[5]s%[7]s 2x"
class="bucket-swatch choice-pill__swatch "
alt="%[2]s"
onerror="this.onerror = null;"/>
%[2]s
</span>
</a>
</li>`, v.attr, v.value, v.checked, v.href, swatchPrefix, svg, v.png)
				} else {
					fmt.Fprintf(&b, `<li title="Filtrar por: %[2]s" class="analytic-value-container value %[1]s ">
<a tabindex="0" data-attribute-id="%[1]s" data-value-id="%[2]s" href="%[4]s" data-checked="%[3]s" rel="nofollow" class="choice-pill choice-pill--%[1]s no-hover  " >
<span class="choice-pill__text">%[2]s</span>
</a>
</li>`, v.attr, v.value, v.checked, v.href)
				}
			}
			b.WriteString(`</ul>`)
		}
		b.WriteString(`</div></div>`)
	}
	b.WriteString(`<a class="modal-footer__btn modal-footer__btn--reset reset " href="` + braguitas + `" role="button"><span class="modal-footer__reset-text">Eliminar</span></a></div>`)
	return b.String()
}

func TestParseFilters(t *testing.T) {
	good := map[string][]filter{
		"":                                   nil,
		"prefn1=color&prefv1=Negro":          {{"color", []string{"Negro"}}},
		"prefn1=color&prefv1=Negro%7CBlanco": {{"color", []string{"Negro", "Blanco"}}},
		"prefn1=color&prefv1=Negro|Blanco":   {{"color", []string{"Negro", "Blanco"}}},
		"prefv2=XS&prefn2=size&prefn1=collectionType&prefv1=Colecci%C3%B3n+b%C3%A1sica": {
			{"collectionType", []string{"Colección básica"}}, {"size", []string{"XS"}}},
	}
	for raw, want := range good {
		q, _ := url.ParseQuery(raw)
		got, ok := parseFilters(q)
		if !ok || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%q: %v, %v; want %v", raw, got, ok, want)
		}
	}
	bad := []string{
		"prefn1=color",                // no values
		"prefv1=Negro",                // no attribute
		"prefn2=color&prefv2=Negro",   // skips 1
		"prefn01=color&prefv01=Negro", // not Tezenis's numbering
		"prefn9=a&prefv9=b",           // too many
		"prefn1=color&prefv1=Negro&prefn2=color&prefv2=Azul", // repeated
		"prefn1=co%3Clor&prefv1=Negro",                       // odd attribute
		"prefn1=color&prefv1=Negro%7C",                       // empty value
		"prefn1=color&prefv1=Ne%0Agro",                       // control character
		"prefn1=color&prefv1=" + strings.Repeat("a", 101),
		"prefnx=color",
	}
	for _, raw := range bad {
		q, _ := url.ParseQuery(raw)
		if _, ok := parseFilters(q); ok {
			t.Errorf("%q: ok = %v", raw, ok)
		}
	}
}

func TestListingURLWithFilters(t *testing.T) {
	negro := []filter{{"color", []string{"Negro"}}}
	cases := map[string]string{
		// As Tezenis's own sort and page links (measured Dec 2026).
		listingURL(braguitas, "", negro, "new-arrivals-cs", 0):    braguitas + "?prefn1=color&prefv1=Negro&srule=new-arrivals-cs&start=0&sz=24",
		listingURL(braguitas, "", negro, "price-low-to-high", 24): braguitas + "?prefn1=color&prefv1=Negro&srule=price-low-to-high&start=24&sz=24",
		listingURL(braguitas, "", negro, "", 0):                   braguitas + "?prefn1=color&prefv1=Negro",
		listingURL(braguitas, "", []filter{{"color", []string{"Negro", "Marrón"}}, {"productType", []string{"Brazilian cuts"}}}, "", 0): braguitas +
			"?prefn1=color&prefv1=Negro%7CMarr%C3%B3n&prefn2=productType&prefv2=Brazilian%20cuts",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q\nwant %q", got, want)
		}
	}
	if _, _, next := paginate(braguitas, "", negro, "", 0, 63); next != braguitas+"?prefn1=color&prefv1=Negro&start=24&sz=24" {
		t.Errorf("next page: %q", next)
	}
}

func TestParseFilterPanel(t *testing.T) {
	groups := parseFilterPanel([]byte(panelFixture()), braguitas)
	if len(groups) != 4 {
		t.Fatalf("%d groups: %+v", len(groups), groups)
	}
	color := groups[0]
	if color.Label != "Color" || color.Checked != 1 || len(color.Values) != 3 {
		t.Fatalf("color: %+v", color)
	}
	sort := "&srule=price-low-to-high&start=0&sz=24"
	if v := color.Values[0]; v.Label != "Negro" || !v.Checked || v.URL != braguitas+"?srule=price-low-to-high&start=0&sz=24" ||
		v.Swatch != swatchPrefix+"dw9954b9ac/filters/colors/BLACK.png" {
		t.Errorf("Negro (on, its link removes it): %+v", v)
	}
	if v := color.Values[1]; v.Label != "Marrón" || v.Checked || v.URL != braguitas+"?prefn1=color&prefv1=Negro%7CMarr%C3%B3n"+sort {
		t.Errorf("Marrón (adds itself to Negro): %+v", v)
	}
	if g := groups[1]; g.Label != "Talla" || g.Values[0].URL != braguitas+"?prefn1=color&prefv1=Negro&prefn2=size&prefv2=XS"+sort || g.Values[0].Swatch != "" {
		t.Errorf("Talla: %+v", g)
	}
	if g := groups[2]; g.Label != "Categoría" || g.Values[0].Label != "Brazilian cuts" {
		t.Errorf("Categoría keeps Tezenis's English names: %+v", g)
	}
	coll := groups[3]
	if coll.Label != "Colección" || len(coll.Values) != 3 {
		t.Fatalf("Colección: %+v", coll)
	}
	if v := coll.Values[0]; v.URL != braguitas+"?prefn1=collectionType&prefv1=Colecci%C3%B3n%20b%C3%A1sica&prefn2=color&prefv2=Negro"+sort {
		t.Errorf("Colección keeps Tezenis's order of filters: %q", v.URL)
	}
	if coll.Values[1].URL != "" || coll.Values[2].URL != "" {
		t.Errorf("links to another page or with an odd sort order must not be followed: %+v", coll.Values[1:])
	}
}

func TestCategoryWithFilters(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		page := listingFixture(63, realTile("1SB070_color_578Z", "braguita_brasilena_de_encaje_reciclado", "Braguita Brasile&ntilde;a de Encaje Reciclado", "5.99", false))
		w.Write([]byte(strings.Replace(page, `<div class="search-results">`, panelFixture()+`<div class="search-results">`, 1)))
	})
	rec := get(t, braguitas+"?prefn1=color&prefv1=Negro&srule=price-low-to-high&utm_source=x")
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := asked.Load(); got != braguitas+"?prefn1=color&prefv1=Negro&srule=price-low-to-high&start=0&sz=24" {
		t.Errorf("asked Tezenis for %q", got)
	}
	for _, want := range []string{
		`<summary>Color (1)</summary>`, `<details open>`, `<summary>Talla</summary>`,
		`class="pill on" href="/es/mujer/ropa_interior/braguitas/?srule=price-low-to-high&amp;start=0&amp;sz=24"`,
		`<img src="` + swatchPrefix + `dw9954b9ac/filters/colors/BLACK.png" alt="" width="16" height="16">✓ Negro</a>`,
		`<span class="pill">Otra</span>`,
		`<a class="clear-filters" href="/es/mujer/ropa_interior/braguitas/?srule=price-low-to-high&amp;start=0&amp;sz=24" rel="nofollow">Quitar filtros</a>`,
		`<input type="hidden" name="prefn1" value="color"><input type="hidden" name="prefv1" value="Negro">`,
		`href="/es/mujer/ropa_interior/braguitas/?prefn1=color&amp;prefv1=Negro&amp;srule=price-low-to-high&amp;start=24&amp;sz=24"`,
		"63 productos",
		// The sidebar keeps the filters and the sort order (#13 follow-up).
		`/brasilenas/?prefn1=color&amp;prefv1=Negro&amp;srule=price-low-to-high&amp;start=0&amp;sz=24"`,
		`<a href="/es/size-guide.html">Guía de tallas</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"BLACK.svg", "www.tezenis.com", "utm_source", "onerror", "<script"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("page contains %q", unwanted)
		}
	}
}

func TestCategoryRefusesBadFilters(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	for _, q := range []string{"prefn2=color&prefv2=Negro", "prefn1=color", "prefn1=c%3E&prefv1=x", "prefn1=color&prefv1=Negro%7C"} {
		if rec := get(t, braguitas+"?"+q); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", q, rec.Code)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("refused filters reached Tezenis %d times", hits.Load())
	}
}

func TestSwatchProxy(t *testing.T) {
	const black = swatchPrefix + "dw9954b9ac/filters/colors/BLACK.png"
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=2592000")
		w.Header().Set("Age", "441040")
		w.Write([]byte("PNG"))
	})
	rec := get(t, black+"?sw=4000")
	if rec.Code != http.StatusOK || rec.Body.String() != "PNG" || rec.Header().Get("Cache-Control") != "private, max-age=2150960" {
		t.Fatalf("status %d, body %q, Cache-Control %q", rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
	}
	if got := asked.Load(); got != black {
		t.Errorf("asked Tezenis for %q", got)
	}
}

func TestSwatchProxyRefuses(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	for _, p := range []string{
		swatchPrefix + "dwa1b93b85/filters/colors/BLACK.svg",
		swatchPrefix + "dw9954b9ac/filters/colors/black.png",
		swatchPrefix + "dw16921a40/menu/category_images/AppRestyle_4thLevel_Slip_Brasiliana_tzn.png",
		swatchPrefix + "a/logo.png",
		swatchPrefix + "dw9954b9ac/filters/colors/../../../x/BLACK.png",
	} {
		if rec := get(t, p); rec.Code == http.StatusOK {
			t.Errorf("%s was served", p)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("a refused sample reached Tezenis %d times", hits.Load())
	}
}

func TestSwatchProxyRejectsSVG(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte("<svg/>"))
	})
	if rec := get(t, swatchPrefix+"dw9954b9ac/filters/colors/BLACK.png"); rec.Code != http.StatusBadGateway {
		t.Errorf("status %d", rec.Code)
	}
}

func TestSearchWithFilters(t *testing.T) {
	var asked atomic.Value
	// The search's panel links as measured in Dec 2026: q first.
	panel := strings.NewReplacer(braguitas+"?prefn1=", searchPath+"?q=braguitas&amp;prefn1=", braguitas+"?srule=", searchPath+"?q=braguitas&amp;srule=").Replace(panelFixture())
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		page := listingFixture(30, realTile("1SB070_color_578Z", "braguita_brasilena_de_encaje_reciclado", "Braguita", "5.99", false))
		w.Write([]byte(strings.Replace(page, `<div class="search-results">`, panel+`<div class="search-results">`, 1)))
	})
	rec := get(t, searchPath+"?q=braguitas&prefn1=color&prefv1=Negro&srule=price-low-to-high")
	body := rec.Body.String()
	if got := asked.Load(); got != searchPath+"?q=braguitas&prefn1=color&prefv1=Negro&srule=price-low-to-high&start=0&sz=24" {
		t.Errorf("asked Tezenis for %q", got)
	}
	for _, want := range []string{
		`<summary>Color (1)</summary>`,
		`href="/es/search/?q=braguitas&amp;prefn1=color&amp;prefv1=Negro%7CMarr%C3%B3n&amp;srule=price-low-to-high&amp;start=0&amp;sz=24"`,
		`<a class="clear-filters" href="/es/search/?q=braguitas&amp;srule=price-low-to-high&amp;start=0&amp;sz=24"`,
		`<input type="hidden" name="q" value="braguitas"><input type="hidden" name="prefn1" value="color">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if rec := get(t, searchPath+"?q=braguitas&prefn2=color&prefv2=Negro"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad filters on a search: status %d", rec.Code)
	}
}
