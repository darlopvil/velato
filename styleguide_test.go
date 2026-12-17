package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// As measured in Dec 2026: Tezenis redirects a category id in one or two
// steps (Tezenis_Kids_Girls-Swimwear → Tezenis_Kids_Girls_Swimwear →
// /es/nina/trajes_de_bano_y_accesorios/), and lists its whole catalogue
// for an id it does not know.
// freshLimits gives a test the visitor's limits of its own: the shared
// ones may be spent by the tests before it.
func freshLimits(t *testing.T) {
	t.Helper()
	oldPages, oldImages := pageLimit, imageLimit
	pageLimit, imageLimit = newLimiter(pagesBurst, pagesRate), newLimiter(imagesBurst, imagesRate)
	t.Cleanup(func() { pageLimit, imageLimit = oldPages, oldImages })
}

func TestCategoryID(t *testing.T) {
	freshLimits(t)
	var asked atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		switch r.URL.RequestURI() {
		case "/es/search/?cgid=Tezenis_Kids_Girls-Swimwear":
			http.Redirect(w, r, "/es/search/?cgid=Tezenis_Kids_Girls_Swimwear", http.StatusMovedPermanently)
		case "/es/search/?cgid=Tezenis_Kids_Girls_Swimwear":
			http.Redirect(w, r, "https://www.tezenis.com/es/nina/trajes_de_bano_y_accesorios/", http.StatusMovedPermanently)
		case "/es/search/?cgid=Tezenis_Women_Knitwear_Sweatshirts":
			http.Redirect(w, r, "/es/mujer/ropa/punto/sudaderas/", http.StatusMovedPermanently)
		case "/es/search/?cgid=Loop":
			http.Redirect(w, r, "/es/search/?cgid=Loop", http.StatusMovedPermanently)
		case "/es/search/?cgid=Away":
			http.Redirect(w, r, "https://evil.example/es/mujer/", http.StatusMovedPermanently)
		case "/es/search/?cgid=Checkout":
			http.Redirect(w, r, "/es/checkout/", http.StatusMovedPermanently)
		default:
			w.Write([]byte(`<div class="tile" data-pid="1PL2300">1.517 Productos</div>`))
		}
	})
	for path, want := range map[string]string{
		"/es/search/?cgid=Tezenis_Kids_Girls-Swimwear":        "/es/nina/trajes_de_bano_y_accesorios/",
		"/es/search/?cgid=Tezenis_Women_Knitwear_Sweatshirts": "/es/mujer/ropa/punto/sudaderas/",
	} {
		rec := get(t, path)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
			t.Errorf("%s: %d to %q, want %q", path, rec.Code, rec.Header().Get("Location"), want)
		}
	}
	for _, path := range []string{"/es/search/?cgid=Tezenis_Kids_Girls_Knitwear", "/es/search/?cgid=Loop", "/es/search/?cgid=Away", "/es/search/?cgid=Checkout"} {
		if rec := get(t, path); rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "1.517") {
			t.Errorf("%s: status %d", path, rec.Code)
		}
	}
	before := asked.Load()
	for _, path := range []string{"/es/search/?cgid=a/b", "/es/search/?cgid=a&cgid=b", "/es/search/?cgid=a&sz=96", "/es/search/?cgid=" + strings.Repeat("a", 81)} {
		if rec := get(t, path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", path, rec.Code)
		}
	}
	if asked.Load() != before {
		t.Errorf("bad ids reached Tezenis")
	}
	// A search with words is still a search.
	if rec := get(t, "/es/search/?q=pijama&cgid=x"); rec.Code == http.StatusFound {
		t.Errorf("a search with cgid was redirected")
	}
}

// The guide's markup, cut from Tezenis's pages as measured in Dec 2026.
const sgLib = "https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/"

const styleFrontFixture = `<html><head><title>Style Guide</title></head><body><header>menu</header>
<section class="donna_style_guide_01_wrapper">
 <p class="cnt-title h4">Sigue nuestros consejos de estilo</p>
 <ul class="tabs js-tab-selector">
 <li class="active" data-target="tab-1">Mujer</li>
 <li data-target="tab-2">Hombre</li>
 <li data-target="tab-3" class="no-margin">Niños</li>
 </ul>
 <div class="js-tab-content" id="tab-1" style="display: block">
 <div class="donna_style_guide_01_cnt_container">
 <a href="https://www.tezenis.com/es/style-guide-woman-bras.html">
 <div class="dona_style_guide_01_cnt">
 <div class="donna_style_guide_01_cnt_image">
 <picture>
 <img
 src="` + sgLib + `dwe11b52e1/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5122_Categories_Donna_Regisseni_tzn.jpg"
 alt="Tezenis"
 class="donna_style_guide_01_img"
 />
 </picture>
 </div>
 <div class="dona_style_guide_01_cnt_title">
 <p class="cnt-text">Sujetadores</p>
 </div>
 </div>
 </a>
 <a href="https://www.tezenis.com/es/style-guide-woman-panties.html">
 <div class="dona_style_guide_01_cnt">
 <div class="donna_style_guide_01_cnt_image"><picture><img src="` + sgLib + `dw2ab4cfdf/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5122_Categories_Donna_Slip_tzn.jpg" alt="Tezenis" class="donna_style_guide_01_img" /></picture></div>
 <div class="dona_style_guide_01_cnt_title"><p class="cnt-text">Braguitas</p></div>
 </div>
 </a>
 </div>
 </div>
 <div class="js-tab-content" id="tab-2" style="display: none">
 <div class="all_style_guide_02_cnt_wrapper"><div class="similar-guide">
 <h2 class="similar-guide__h2">
 Sigue nuestros consejos de estilo
 </h2>
 <div class="similar-guide__container">
 <div class="similar-guide__item"> 
 <a href="https://www.tezenis.com/es/hombre/ropa_interior/boxers/">
 <img class="similar-guide__img" src="` + sgLib + `dw576b6e64/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5222_Subcategories_Uomo_Boxer_tzn.jpg"  alt="guide_image">
 </a>
 <span class="similar-guide__title">Calzoncillos/Bóxer</span>
 <p class="similar-guide__info">
 En Tezenis encontrarás una amplia selección de bóxers y calzoncillos.
 </p>
 <a class="similar-guide__link" href="https://www.tezenis.com/es/hombre/ropa_interior/boxers/"><span>Descubre </span></a>
 </div>
 </div></div></div>
 </div>
 <div class="js-tab-content" id="tab-3" style="display: none">
 <div class="all_style_guide_02_cnt_wrapper"><div class="similar-guide">
 <h2 class="similar-guide__h2">
 Sigue nuestros consejos de estilo
 </h2>
 <div class="similar-guide__container">
 <div class="similar-guide__item">
 <a href="https://www.tezenis.com/es/search/?cgid=Tezenis_Kids_Girls_Knitwear"><img class="similar-guide__img" src="` + sgLib + `dwa132ec1f/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5222_Subcategories_Bimbi_Abligamento_tzn.jpg" alt="guide_image"></a>
 <span class="similar-guide__title">Prendas</span>
 <p class="similar-guide__info">Tezenis ha pensado en una mezcla perfecta de prendas para cada momento del día.</p>
 <a class="similar-guide__link" href="https://www.tezenis.com/es/search/?cgid=Tezenis_Kids_Girls_Knitwear"><span>Descubre </span></a>
 </div>
 </div></div></div>
 </div>
</section>
<footer>pie</footer></body></html>`

const styleBrasFixture = `<html><head><title>Style Guide</title></head><body><header>menu</header>
<div class="grid-container size-guide-container customer-service-container">
<p class="size-guide-title h2">Guía de producto</p>
<ul class="tabs js-tab-selector">
 <a href="https://www.tezenis.com/es/style-guide.html">
 <li class="active" data-target="tab-1">Mujer</li>
</a> 
<a href="https://www.tezenis.com/es/style-guide.html?tab.reg=1">
 <li data-target="tab-2">Hombre</li>
</a>
<a href="https://www.tezenis.com/es/style-guide.html?tab.reg=2">
 <li data-target="tab-3" class="no-margin">Niños</li>
 </a>
</ul>
 <div class="js-tab-content" id="tab-1" style="display: block">
 <div class="all_style_guide_02_cnt_wrapper"><div class="similar-guide">
 <h2 class="similar-guide__h2">Sujetadores</h2>
 <div class="similar-guide__container">
<div class="similar-guide__item">
 <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores/triangular/" >
 <img 
 class="similar-guide__img"
 src="` + sgLib + `dwc95cd749/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5222_Subcategories_Reggiseni_Triangolo_tzn.jpg"
 alt="guide_image"
 />
 </a>
 <span class="similar-guide__title">TRIANGULAR</span>
 <p class="similar-guide__info">
 Sujetador caracterizado por un profundo escote de pico, con copas triangulares con o sin relleno y aro.
 </p>
 <p class="similar-guide__tip">
 Un sujetador triangular de encaje es perfecto cuando se lleva al descubierto bajo un top escotado.
 </p>
 <a
 class="similar-guide__link"
 href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores/triangular/" 
 ><span>Descubre </span></a
 >
 </div>
<div class="similar-guide__item">
 <a href="https://www.tezenis.com/es/product/banador_entero_bandeau_frunce_microfibra_reciclada-1KIN328P.html" >
 <img class="similar-guide__img" src="` + sgLib + `dw30b8db60/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_StyleGuide_CW5222_Subcategories_Donna_Costumi_Interi_tzn.jpg" alt="guide_image" />
 </a>
 <span class="similar-guide__title">Bañadores</span>
 <p class="similar-guide__info">La colección de Tezenis ofrece muchos modelos.</p>
 <!-- <p class="similar-guide__tip">
 TIP: Indossalo se desideri un leggero sostegno senza rinunciare ad uno
 stile
 essenziale.
 </p> -->
 <a class="similar-guide__link" href="https://www.tezenis.com/es/product/banador_entero_bandeau_frunce_microfibra_reciclada-1KIN328P.html"><span>Descubre </span></a>
 </div>
 </div></div></div>
 </div>
 <div class="js-tab-content" id="tab-2" style="display: none">
 </div>
 <div class="js-tab-content" id="tab-3" style="display: none">
 </div>
</div>
<footer>pie</footer></body></html>`

func TestParseStyleGuide(t *testing.T) {
	c := parseStyleGuide([]byte(styleFrontFixture))
	if c == nil {
		t.Fatal("front page not read")
	}
	var got []string
	for _, s := range c.Sections {
		got = append(got, s.Eyebrow+"|"+s.Title)
		for _, k := range s.Cards {
			got = append(got, "  "+k.Title+"|"+k.URL+"|"+k.Image+"|"+k.Text+"|"+k.Tip+"|"+k.CTA)
		}
	}
	want := []string{
		"|Mujer",
		"  Sujetadores|/es/style-guide-woman-bras.html|" + landingPrefixFor("dwe11b52e1", "all_StyleGuide_CW5122_Categories_Donna_Regisseni_tzn.jpg") + "|||",
		"  Braguitas|/es/style-guide-woman-panties.html|" + landingPrefixFor("dw2ab4cfdf", "all_StyleGuide_CW5122_Categories_Donna_Slip_tzn.jpg") + "|||",
		"|Hombre",
		"  Calzoncillos/Bóxer|/es/hombre/ropa_interior/boxers/|" + landingPrefixFor("dw576b6e64", "all_StyleGuide_CW5222_Subcategories_Uomo_Boxer_tzn.jpg") + "|En Tezenis encontrarás una amplia selección de bóxers y calzoncillos.||Descubre",
		"|Niños",
		"  Prendas|/es/search/?cgid=Tezenis_Kids_Girls_Knitwear|" + landingPrefixFor("dwa132ec1f", "all_StyleGuide_CW5222_Subcategories_Bimbi_Abligamento_tzn.jpg") + "|Tezenis ha pensado en una mezcla perfecta de prendas para cada momento del día.||Descubre",
	}
	if c.Intro != "Sigue nuestros consejos de estilo" || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("intro %q, got:\n%s\nwant:\n%s", c.Intro, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	c = parseStyleGuide([]byte(styleBrasFixture))
	if c == nil || len(c.Sections) != 1 {
		t.Fatalf("women's page: %+v", c)
	}
	s := c.Sections[0]
	if s.Eyebrow != "Mujer" || s.Title != "Sujetadores" || len(s.Cards) != 2 || c.Intro != "" {
		t.Fatalf("women's page: %q %q, %d cards, intro %q", s.Eyebrow, s.Title, len(s.Cards), c.Intro)
	}
	if k := s.Cards[0]; k.URL != "/es/mujer/ropa_interior/sujetadores/triangular/" || k.CTA != "Descubre" || k.Tip != "Un sujetador triangular de encaje es perfecto cuando se lleva al descubierto bajo un top escotado." {
		t.Errorf("first card: %+v", k)
	}
	// The product link has no colour, which velato's pages need, and the
	// Italian tip is a comment.
	if k := s.Cards[1]; k.URL != "" || k.Tip != "" || k.Text != "La colección de Tezenis ofrece muchos modelos." {
		t.Errorf("second card: %+v", k)
	}
	if parseStyleGuide([]byte(`<html><body>nada</body></html>`)) != nil {
		t.Error("a page without tabs was read")
	}
}

func landingPrefixFor(dw, name string) string {
	return localLandingImage(sgLib + dw + "/images/Landing/TZN_20221220_Size_Style_guide_restyle/" + name)
}

func TestStyleGuidePages(t *testing.T) {
	freshLimits(t)
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		switch r.URL.Path {
		case "/es/style-guide.html":
			w.Write([]byte(styleFrontFixture))
		case "/es/style-guide-woman-bras.html":
			w.Write([]byte(styleBrasFixture))
		default:
			w.Write([]byte(menuFixture))
		}
	})
	rec := get(t, "/es/style-guide.html")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("front page: %d, %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	for _, want := range []string{
		"<h1>Guía de estilo</h1>", "Sigue nuestros consejos de estilo", "<h2>Mujer</h2>", "<h2>Hombre</h2>", "<h2>Niños</h2>",
		`<a href="/es/style-guide-woman-bras.html">Sujetadores</a>`, `href="/es/search/?cgid=Tezenis_Kids_Girls_Knitwear"`,
		`<a href="/es/style-guide.html">Guía de estilo</a>`,
		// Accessibility (#16): the way past the header, and one stop per
		// card (the picture's link is skipped, the title's is not).
		`<a class="skip" href="#main">Saltar al contenido</a>`, `<main id="main" tabindex="-1">`,
		`<a href="/es/hombre/ropa_interior/boxers/" tabindex="-1" aria-hidden="true"><img`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("front page lacks %q", want)
		}
	}
	rec = get(t, "/es/style-guide-woman-bras.html")
	body = rec.Body.String()
	for _, want := range []string{
		"<title>Sujetadores · Guía de estilo", `<p class="content-eyebrow">Mujer</p>`, "<h2>Sujetadores</h2>",
		`<a class="content-cta" href="/es/style-guide.html">Toda la guía de estilo</a>`, `<p class="card-tip">Un sujetador triangular`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("women's page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Indossalo", "www.tezenis.com", "<script", "Guía de producto", "1KIN328P"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("women's page has %q", unwanted)
		}
	}
	if rec := get(t, "/es/style-guide-woman-socks.html"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown page of the guide: %d", rec.Code)
	}
}
