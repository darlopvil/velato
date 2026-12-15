package main

import (
	"net/http"
	"strings"
	"testing"
)

// guideFixture follows /es/size-guide.html as measured in Dec 2026: the
// privacy policy's table first, the tab list, then each tab's garments,
// with the bra calculator, steps with illustrations, an empty table and
// joined cells.
const guideFixture = `<html><body>
<table><tr><td>Tipo de procesamiento</td><td>Navegación en el sitio web</td></tr></table>
<span class="arrow-navigation-text">Guía de producto</span>
<div class="size-guide-page"> <ul class="tabs js-tab-selector"> <li class="active" data-target="tab-1">Mujer</li> <li data-target="tab-2">Hombre</li> <li data-target="tab-3" class="no-margin">Ni&ntilde;os</li> </ul>
<div class="tab-content" id="tab-1"> <div class="accordion_main_title"> <p>Guía de tallas</p> </div> <div class="size-block-wrap">
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Sujetadores </h4> </div>
<section> <p class="h3">Tu talla es:</p> <a href="javascript:void(0);" class="cnt-btn">Recalcula</a> </section>
<p class="h6">1. Mide el busto</p> <p class="cnt-text"> Pasa el metro justo por la parte más amplia del seno. </p>
<div class="guide-type__ver-table"><div class="guide-type__table-holder all-th">
<table cellspacing="0" cellpadding="0" class="guide-type__table hover-special "> <thead> <tr> <th>Contorno bajo pecho (cm)</th> <th colspan="6">Busto (cm)</th> </tr> </thead> <tbody> <tr class="tr-hover"> <th class="th-hover"></th> <td class="td-hover">78-83 </td><td class="td-hover">84-88</td> </tr> <tr class="tr-hover"> <th class="th-hover">68-72</th> <td class="td-hover">80B </td><td class="td-hover">80C</td> </tr> </tbody> </table>
</div></div> </div><!-- accordion item : END -->
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Slip </h4> </div>
<picture><img src="https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/dw1/style_guide_restyle/all_SizeGuide_CW5222_Mesurements_02_Donna_Slip_tzn.jpg" alt="Tezenis" class="img-cnt"></picture>
<p class="h6">2. Mide la cadera </p> <p class="cnt-text"> El contorno de la cadera se mide de pie,
 a la altura de las nalgas. </p>
<div class="donna_accordion_03 table_cnt"><table cellspacing="0" cellpadding="0" class="guide-type__table "> <tbody> <tr class="tr-hover"> <th class="abs3" style="height: 67px !important"> TALLA </th> <th class="th-hover">CONTORNO DE CADERA</th> </tr> <tr class="tr-hover"> <th class="th-hover">XS</th> <td class="td-hover">86-90</td> </tr> </tbody> </table></div>
</div>
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Medias </h4> </div>
<table cellspacing="0" cellpadding="0" class="guide-type__table "> </table><table cellspacing="0" cellpadding="0" class="guide-type__table "> <tbody> <tr class="tr-hover"> <th class="abs3"> TALLA </th> <th class="th-hover">ALTURA (CM)</th> </tr> <tr class="tr-hover"> <th class="th-hover">1 / XS</th> <td class="td-hover">140-160</td> </tr> </tbody> </table>
</div>
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Sin tabla </h4> </div> <p class="h6">1. Nada</p> <p class="cnt-text">Nada.</p> </div>
</div></div>
<div class="tab-content" id="tab-2" style="display: none;"> <div class="size-block-wrap"> <div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Calzoncillos/Bóxer </h4> </div>
<div class="uomo_accordion_01 table_cnt"><table class="guide-type__table"> <tbody> <tr class="tr-hover"> <th>TALLA</th> <th>CONTORNO DE CADERA</th> </tr> <tr> <th>S</th> <td>91-95</td> </tr> </tbody> </table></div> </div></div></div>
<div class="tab-content" id="tab-3" style="display: none;"> <div class="size-block-wrap"> <div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Niños </h4> </div>
<div class="bambini_accordion_01 table_cnt"><table class="guide-type__table"> <tbody> <tr><th>TALLA</th><th>EDAD</th></tr> <tr><th>S/M</th><td>2/3</td></tr> </tbody> </table></div> </div></div></div>
</div>
<script>alert(1)</script>
</body></html>`

func TestParseSizeGuide(t *testing.T) {
	tabs := parseSizeGuide([]byte(guideFixture))
	if len(tabs) != 3 || tabs[0].ID != "mujer" || tabs[1].ID != "hombre" || tabs[2].Label != "Niños" || tabs[2].ID != "ninos" {
		t.Fatalf("tabs: %+v", tabs)
	}
	women := tabs[0].Blocks
	if len(women) != 3 {
		t.Fatalf("women's garments (the one without a table left out): %+v", women)
	}
	bra := women[0]
	if bra.ID != "mujer-sujetadores" || len(bra.Tables) != 1 || len(bra.Steps) != 1 {
		t.Fatalf("bra: %+v", bra)
	}
	if head := bra.Tables[0][0]; len(head) != 2 || head[1] != (guideCell{"Busto (cm)", true, 6}) {
		t.Errorf("bra head: %+v", head)
	}
	if row := bra.Tables[0][2]; row[0] != (guideCell{"68-72", true, 1}) || row[1].Text != "80B" {
		t.Errorf("bra row: %+v", row)
	}
	if st := women[1].Steps; len(st) != 1 || st[0] != (guideStep{"2. Mide la cadera", "El contorno de la cadera se mide de pie, a la altura de las nalgas."}) {
		t.Errorf("slip steps: %+v", st)
	}
	if m := women[2]; m.Title != "Medias" || len(m.Tables) != 1 || m.Tables[0][1][0].Text != "1 / XS" {
		t.Errorf("Medias, without its empty table: %+v", m)
	}
	if b := tabs[1].Blocks; len(b) != 1 || b[0].ID != "hombre-calzoncillos-boxer" {
		t.Errorf("men: %+v", b)
	}
	for _, tab := range tabs {
		for _, b := range tab.Blocks {
			for _, tb := range b.Tables {
				for _, row := range tb {
					for _, c := range row {
						if strings.Contains(c.Text, "procesamiento") {
							t.Error("the privacy policy's table got in")
						}
					}
				}
			}
		}
	}
}

func TestSizeGuidePage(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != sizeGuidePath {
			t.Errorf("asked Tezenis for %q", r.URL.Path)
		}
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(guideFixture))
	})
	rec := get(t, sizeGuidePath)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, Cache-Control %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	for _, want := range []string{
		"<h1>Guía de tallas</h1>", `<a href="#mujer">Mujer</a>`, `<a href="#ninos">Niños</a>`,
		`<details id="mujer-sujetadores">`, `<th colspan="6">Busto (cm)</th>`, "<td>80B</td>",
		"<dt>2. Mide la cadera</dt>", "<summary>Calzoncillos/Bóxer</summary>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Recalcula", "Tu talla es", "procesamiento", "<script", "javascript:", ".jpg", "Sin tabla", "style="} {
		if strings.Contains(body, unwanted) {
			t.Errorf("page contains %q", unwanted)
		}
	}
}

func TestSizeGuideUnreadable(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>otra cosa</html>")) })
	if rec := get(t, sizeGuidePath); rec.Code != http.StatusBadGateway {
		t.Errorf("status %d", rec.Code)
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"Calzoncillos/Bóxer": "calzoncillos-boxer", "Niños": "ninos", "Vestidos y combinaciones": "vestidos-y-combinaciones", " Tops de bikini ": "tops-de-bikini"} {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q", in, got)
		}
	}
}