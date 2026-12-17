package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// realTile follows a product card of /es/mujer/ropa_interior/braguitas/brasilenas/
// as measured in Dec 2026: hidden labels, a visible multi-buy promo, the
// quick buy overlay's "Agotado online", three photos with a srcset,
// swatches, the title link and the price.
func realTile(pid, slug, name, price string, isNew bool) string {
	newClass := " hidden"
	if isNew {
		newClass = ""
	}
	img := "https://www.tezenis.com" + catalogImagePrefix + "default/dwd606572b/images/" + strings.ReplaceAll(pid, "_color_", "") + "-M.jpg"
	return fmt.Sprintf(`<div class="product-tile js-pdp-link no-hover" data-quickview="">
<!-- dwMarker="product" dwContentID="b6ebd2d8e060ff0fb8de29cf3d" -->
<div class="analytics productListingItem hidden" data-item_name="Recycled Lace Brazilian Briefs" data-item_id="1SB070" data-price="%[4]s" data-discount="0.0" data-item_on_sale="No"></div>
<a href="https://www.tezenis.com/es/product/%[2]s-1SB070.html?dwvar_1SB070_Z_COL_TEZ=578Z" class="main-product-link" aria-label="%[3]s"></a>
<p class="label-cta js-new-msg label-cta--new%[5]s"> Nuevo </p>
<div class="label-cta-topseller hidden">Best result</div>
<p class="label-cta bg-white text-sale js-discount-msg box-discount-msg-on-img hidden"> %% </p>
<div class="label-cta pills-message__coming-soon js-coming-soon-msg hidden"> El producto llegar&aacute; pronto </div>
<p class="label-cta bg-white text-promotion pills-message__text js-promo-msg promotion-info-plp " data-promo-id="TEZ_Women_Multipack"> 4x18,99&#8364; | 6x24,99&#8364; </p>
<img class="tile-image " src="%[6]s?sw=400&amp;sfrm=jpeg" alt="%[3]s" srcset="%[6]s?sw=400&amp;sfrm=jpeg 400w, %[6]s?sw=600&amp;sfrm=jpeg 600w">
<img class="tile-image hidden" src="%[6]s?sw=400&amp;sfrm=jpeg" alt="%[3]s">
<p class="label-cta bg-white text-black"> Agotado online </p>
<span class="plp-swatch swatches__variation-number" > 11 Colores </span>
<p class="cell auto link js-pdp-link analytics-pdp-link-name pdp-link__title" href="/es/product/%[2]s-%[1]s.html" itemprop="url" title="%[3]s" >%[3]s</p>
<span class="value dark grid-x align-middle" itemprop=price content="%[4]s"> 5,99 &euro; </span>
<meta itemprop="availability" content="OutOfStock" />
<!-- END_dwmarker -->
<script type="text/javascript">dw.ac._capture({id: "%[1]s", type: "searchhit"});</script>
`, pid, slug, name, price, newClass, img)
}

// listingFixture is a category page: the menu (reused from the home page
// fixture, which every Tezenis page carries), then the count and cards.
func listingFixture(count int, tiles ...string) string {
	page := strings.Replace(menuFixture, `<a href="/es/product/pijama-1PL2300_color_667Z.html">Pijama</a>`, "", 1)
	return strings.Replace(page, "</body>", fmt.Sprintf(`<div class="search-results"><span>%d Productos</span>%s</div></body>`, count, strings.Join(tiles, "")), 1)
}

func TestParseListing(t *testing.T) {
	page := listingFixture(125,
		realTile("1SB070_color_578Z", "braguita_brasilena_de_encaje_reciclado", "Braguita Brasile&ntilde;a de Encaje Reciclado", "5.99", false),
		realTile("1SB05V_color_019", "braguitas_brasilenas_sin_costuras", "Braguitas Brasile&ntilde;as Sin Costuras", "4.99", true))
	l := parseListing([]byte(page))
	if l.Count != 125 || len(l.Tiles) != 2 {
		t.Fatalf("count %d, tiles %d", l.Count, len(l.Tiles))
	}
	first := l.Tiles[0]
	want := tile{
		Path:   "/es/product/braguita_brasilena_de_encaje_reciclado-1SB070_color_578Z.html",
		Name:   "Braguita Brasileña de Encaje Reciclado",
		Price:  "5,99 €",
		Image:  catalogImagePrefix + "default/dwd606572b/images/1SB070578Z-M.jpg?sw=400&sfrm=jpeg",
		Colors: "11 Colores",
		Promo:  "4x18,99€ | 6x24,99€",
	}
	want.Srcset = want.Image + " 400w, " + strings.Replace(want.Image, "sw=400", "sw=600", 1) + " 600w, " + strings.Replace(want.Image, "sw=400", "sw=800", 1) + " 800w"
	if first != want {
		t.Errorf("tile:\n%+v\nwant:\n%+v", first, want)
	}
	if l.Tiles[0].New || !l.Tiles[1].New {
		t.Errorf("New: %v, %v", l.Tiles[0].New, l.Tiles[1].New)
	}
}

func TestParseListingEmpty(t *testing.T) {
	l := parseListing([]byte(menuFixture))
	if l.Count != 0 || len(l.Tiles) != 0 {
		t.Errorf("count %d, tiles %d", l.Count, len(l.Tiles))
	}
}

func TestFormatPrice(t *testing.T) {
	for in, want := range map[string]string{"5.99": "5,99 €", "29.9": "29,90 €", "12": "12,00 €", "x": ""} {
		if got := formatPrice(in); got != want {
			t.Errorf("formatPrice(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestListingURLAndPaginate(t *testing.T) {
	const p = "/es/mujer/ropa_interior/braguitas/brasilenas/"
	if got := listingURL(p, "", nil, "", 0); got != p {
		t.Errorf("first page: %q", got)
	}
	if got := listingURL(p, "", nil, "top-sellers", 24); got != p+"?srule=top-sellers&start=24&sz=24" {
		t.Errorf("sorted second page: %q", got)
	}
	pages, prev, next := paginate(p, "", nil, "", 24, 125)
	if len(pages) != 6 || !pages[1].Current || prev != p || next != p+"?start=48&sz=24" {
		t.Errorf("pages %d, current %v, prev %q, next %q", len(pages), pages[1].Current, prev, next)
	}
	if pages, _, _ := paginate(p, "", nil, "", 0, 24); pages != nil {
		t.Error("a single page needs no pagination")
	}
}

func TestCategoryPage(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(listingFixture(125,
			realTile("1SB070_color_578Z", "braguita_brasilena_de_encaje_reciclado", "Braguita Brasile&ntilde;a de Encaje Reciclado", "5.99", false))))
	})
	rec := get(t, "/es/mujer/ropa_interior/braguitas/?srule=price-low-to-high&start=24&sz=24&utm_source=x")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, Cache-Control %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if got := asked.Load(); got != "/es/mujer/ropa_interior/braguitas/?srule=price-low-to-high&start=24&sz=24" {
		t.Errorf("asked Tezenis for %q", got)
	}
	for _, want := range []string{
		"<h1>Braguitas</h1>", "125 productos", "Braguita Brasileña de Encaje Reciclado", "5,99 €", "4x18,99€ | 6x24,99€",
		`href="/es/product/braguita_brasilena_de_encaje_reciclado-1SB070_color_578Z.html"`,
		`src="/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dwd606572b/images/1SB070578Z-M.jpg?sw=400&amp;sfrm=jpeg"`,
		`<option value="price-low-to-high" selected>`, `<span aria-current="page">2</span>`,
		`href="/es/mujer/">Mujer</a>`, "<summary>Tipo</summary>",
		// The sidebar keeps the sort order, as Tezenis's links to subcategories.
		`href="/es/mujer/ropa_interior/braguitas/brasilenas/?srule=price-low-to-high&amp;start=0&amp;sz=24"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Agotado online", "Recycled Lace", "<script", "www.tezenis.com", "utm_source"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("page contains %q", unwanted)
		}
	}
}

func TestCategoryRefuses(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	cases := map[string]int{
		"/es/mujer/?srule=evil": http.StatusBadRequest,
		"/es/mujer/?start=5":    http.StatusBadRequest,
		"/es/mujer/?sz=1000":    http.StatusBadRequest,
		"/es/cart/":             http.StatusNotFound,
		"/es/Mujer/":            http.StatusNotFound,
		"/es/mujer":             http.StatusNotFound,
	}
	for p, want := range cases {
		if rec := get(t, p); rec.Code != want {
			t.Errorf("%s: status %d, want %d", p, rec.Code, want)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("refused pages reached Tezenis %d times", hits.Load())
	}
}
