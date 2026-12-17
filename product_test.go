package main

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// pvFixture is Product-Variation's answer for 1SB070_color_578Z, cut down
// to the fields velato reads, with the values measured in Dec 2026: 12
// colours of which one is not selectable, 5 sizes, 5 large photos, a
// multi-buy offer, composition by part, and the madeIn value that is not
// a country.
const pvFixture = `{"action":"Product-Variation","product":{
"id":"1SB070_color_578Z","productName":"Braguita Brasileña de Encaje Reciclado","productType":"variationGroup","style":"1SB070",
"price":{"sales":{"value":5.99,"currency":"EUR","formatted":"5,99 €"},"list":null,"html":"<div class=\"price\">5,99</div>"},
"images":{"large":[
 {"url":"https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dwd606572b/images/1SB070578Z-M.jpg?sw=600&sfrm=jpeg"},
 {"url":"https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dwa7f3f060/images/1SB070578Z-F.jpg?sw=600&sfrm=jpeg"}],
 "small":[]},
"variationAttributes":[
 {"attributeId":"color","displayName":"Color","values":[
  {"id":"001","displayValue":"Blanco","selectable":true,"selected":false,"images":{"swatch":[{"url":"https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dwcd778978/images/1SB070001-SW.jpg?sw=35&sh=35&sfrm=jpeg"}]}},
  {"id":"578Z","displayValue":"EDEN GREEN","selectable":true,"selected":true,"images":{"swatch":[{"url":"https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dw5e07f7a1/images/1SB070578Z-SW.jpg?sw=35&sh=35&sfrm=jpeg"}]}},
  {"id":"393Z","displayValue":"Delicate Blue","selectable":false,"selected":false,"images":{"swatch":[]}}]},
 {"attributeId":"size","displayName":"Talla","values":[
  {"id":"XS","displayValue":"XS","selectable":true,"isLowStockSize":true},
  {"id":"S","displayValue":"S","selectable":true},
  {"id":"M","displayValue":"M","selectable":false},
  {"id":"L","displayValue":"L","selectable":true,"isComingSoon":true}]}],
"longDescription":"Braguita brasileña confeccionada con <b>encaje reciclado</b>.<br>Lavar a mano.",
"promotions":[{"calloutMsg":"4x18,99€ | 6x24,99€","enabled":true}],
"availability":{"messages":["Disponible"],"orderable":true},
"partTypes":[{"type":"Encaje principal","material":"Poliamídica","percentage":"85"},{"type":"Encaje principal","material":"Elastano","percentage":"15"},{"type":"Felpa","material":"Algodón","percentage":"100"}],
"madeIn":["Benji"],"New":false,"comingSoon":false,"isSoldout":false,"categoryName":"Brasileñas"}}`

const testProduct = "/es/product/braguita_brasilena_de_encaje_reciclado-1SB070_color_578Z.html"

func TestProductPage(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(pvFixture))
	})
	rec := get(t, testProduct)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, Cache-Control %q\n%s", rec.Code, rec.Header().Get("Cache-Control"), body)
	}
	if got := asked.Load(); got != productVariationPath+"?pid=1SB070_color_578Z" {
		t.Errorf("asked Tezenis for %q", got)
	}
	for _, want := range []string{
		"<h1>Braguita Brasileña de Encaje Reciclado</h1>", "Brasileñas", "5,99 €", "4x18,99€ | 6x24,99€", "Disponible",
		`src="/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dwd606572b/images/1SB070578Z-M.jpg?sw=600&amp;sfrm=jpeg"`,
		`1SB070578Z-F.jpg?sw=1200&amp;sfrm=jpeg 1200w`,
		`href="/es/product/braguita_brasilena_de_encaje_reciclado-1SB070_color_001.html"`, "Blanco",
		`1SB070001-SW.jpg?sw=35&amp;sh=35&amp;sfrm=jpeg`, `aria-current="true"`,
		"últimas unidades", "agotada", "próximamente",
		`<a class="size-guide-link" href="/es/size-guide.html">Guía de tallas</a>`,
		"Braguita brasileña confeccionada con encaje reciclado.\nLavar a mano.",
		"<strong>Encaje principal:</strong> 85 % Poliamídica, 15 % Elastano", "<strong>Felpa:</strong> 100 % Algodón",
		`href="https://www.tezenis.com` + testProduct + `"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Delicate Blue", "Benji", "<b>", "<script", "class=\"price\">5,99</div>"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("page contains %q", unwanted)
		}
	}
}

func TestProductListPrice(t *testing.T) {
	p := buildProduct(pvProduct{ID: "1SB070_color_578Z", ProductName: "X", Style: "1SB070", Price: struct {
		Sales *pvPrice `json:"sales"`
		List  *pvPrice `json:"list"`
	}{Sales: &pvPrice{Value: 3.5}, List: &pvPrice{Value: 5.99}}}, "x")
	if p.Price != "3,50 €" || p.ListPrice != "5,99 €" {
		t.Errorf("price %q, list %q", p.Price, p.ListPrice)
	}
}

// Commerce Cloud answers a product that does not exist with a 500 and its
// own HTML error page (measured Dec 2026): a 404 for velato, and no pause.
func TestUnknownProductDoesNotPause(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "text/html;charset=UTF-8")
		w.Header().Set("X-Dw-Request-Base-Id", "gW4Evp-mHmsBAAB_")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("<!DOCTYPE html><title>Tezenis - Italian Style Underwear and Apparel</title>"))
	})
	for range 3 {
		if rec := get(t, "/es/product/x-XXXX9999_color_999.html"); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), ui.ProductNotFoundTitle) {
			t.Errorf("status %d", rec.Code)
		}
	}
	if hits.Load() != 3 || !tezenis.pausedUntil.IsZero() {
		t.Errorf("hits %d, paused until %v", hits.Load(), tezenis.pausedUntil)
	}
}

// A 500 without Commerce Cloud's mark (a network or Cloudflare error)
// still pauses the guard.
func TestOtherServerErrorPauses(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusInternalServerError)
	})
	if rec := get(t, testProduct); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d, want 503", rec.Code)
	}
	if _, err := tezenis.fetch(t.Context(), "/es/"); !errors.As(err, new(pausedError)) {
		t.Errorf("guard not paused: %v", err)
	}
}

func TestProductRefuses(t *testing.T) {
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	for _, p := range []string{
		"/es/product/x-1SB070.html", "/es/product/x-1sb070_color_578z.html", "/es/product/",
		"/es/product/x-1SB070_color_578Z.html.bak", "/es/product/../cart/x-1SB070_color_578Z.html",
	} {
		if rec := get(t, p); rec.Code == http.StatusOK {
			t.Errorf("%s served", p)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("refused products reached Tezenis %d times", hits.Load())
	}
}

func TestProductMismatchedAnswer(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Replace(pvFixture, `"id":"1SB070_color_578Z"`, `"id":"OTHER_color_1"`, 1)))
	})
	if rec := get(t, testProduct); rec.Code != http.StatusBadGateway {
		t.Errorf("status %d, want 502", rec.Code)
	}
}
