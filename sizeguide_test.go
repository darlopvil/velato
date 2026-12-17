package main

import (
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// braTableFixture is the bra table as the guide shows it (Dec 2026), with
// the sizes of Tezenis's calculator script.
var braTableFixture = func() string {
	sizes := [][]string{
		{"80B", "80C", "80D", "80E", "", ""},
		{"85A", "85B", "85C", "85D", "85E", ""},
		{"", "90A", "90B", "90C", "90D", "90E"},
		{"", "", "95A", "95B", "95C", "95D"},
		{"", "", "", "100A", "100B", "100C"},
	}
	under := []string{"68-72", "73-77", "78-82", "83-87", "88-92"}
	var b strings.Builder
	b.WriteString(`<table cellspacing="0" cellpadding="0" class="guide-type__table hover-special "> <thead> <tr> <th>Contorno bajo pecho (cm)</th> <th colspan="6">Busto (cm)</th> </tr> </thead> <tbody> <tr class="tr-hover"> <th class="th-hover"></th> <td class="td-hover">78-83 </td><td class="td-hover">84-88</td> <td class="td-hover">89-93</td> <td class="td-hover">94-98</td> <td class="td-hover">99-103</td> <td class="td-hover">104-108</td> </tr>`)
	for i, row := range sizes {
		b.WriteString(`<tr class="tr-hover"> <th class="th-hover">` + under[i] + `</th>`)
		for _, c := range row {
			b.WriteString(` <td class="td-hover">` + c + ` </td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody> </table>`)
	return b.String()
}()

// guideFixture follows /es/size-guide.html as measured in Dec 2026: the
// privacy policy's table first, the tab list, then each tab's garments,
// with the bra calculator, steps with illustrations, an empty table and
// joined cells.
var guideFixture = `<html><body>
<table><tr><td>Tipo de procesamiento</td><td>Navegación en el sitio web</td></tr></table>
<span class="arrow-navigation-text">Guía de producto</span>
<div class="size-guide-page"> <ul class="tabs js-tab-selector"> <li class="active" data-target="tab-1">Mujer</li> <li data-target="tab-2">Hombre</li> <li data-target="tab-3" class="no-margin">Ni&ntilde;os</li> </ul>
<div class="tab-content" id="tab-1"> <div class="accordion_main_title"> <p>Guía de tallas</p> </div> <div class="size-block-wrap">
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Sujetadores </h4> </div>
<section class="accordion_01"> <div class="container-wrapper step-1 acc-01-visible"> <video data-desktop-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step1_tzn.mp4" data-mobile-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step1_m_tzn.mp4" muted="" autoplay="" playsinline="" controls="" class="cnt-video video-1 dark-overlay"></video>
<p class="h4">1. Mide el contorno bajo pecho</p> <p class="text"> Colócate frente a un espejo con un sujetador sin relleno o sin sujetador. </p>
<div class="form-group"><input class="value-1" placeholder="bajo pecho" type="email" required=""></div> </div>
<div class="container-wrapper step-2"> <video data-desktop-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step2_tzn.mp4" data-mobile-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step2_m_tzn.mp4" muted="" autoplay="" controls="" playsinline="" class="cnt-video video-2"></video>
<p class="h4">2. Mide el busto</p> <p class="text"> Pasa el metro justo por la parte más amplia del seno, pegado al cuerpo. </p>
<div class="form-group"><input class="value-2" placeholder="Busto" type="email" required=""></div> </div>
<div class="container-wrapper step-3"> <video data-desktop-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step3_tzn.mp4" data-mobile-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step3_m_tzn.mp4" muted="" autoplay="" controls="" playsinline="" class="cnt-video video-3"></video>
<p class="h4">3. Descubre tu talla</p> <p class="text"> Ahora que ya has introducido la información, solo te falta descubrir qué talla se adapta a ti. </p> </div>
<div class="container-wrapper step-final"> <video data-desktop-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step3_tzn.mp4" data-mobile-video="https://images.calzedonia.com/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step3_m_tzn.mp4" muted="" autoplay="" controls="" playsinline="" class="cnt-video video-4"></video>
<p class="h3">Tu talla es:</p> <p class="h1 value-final"></p> <div class="cnt-row"> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores/" class="cnt-btn no-hover wide button-step-final-link"> <span class="cnt-btn-label">Compra ahora</span> </a> <a href="javascript:void(0);" class="cnt-btn no-hover wide button-step-final-back-to-start">Recalcula</a> </div> </section>
<p class="h6">1. Mide el busto</p> <p class="cnt-text"> Pasa el metro justo por la parte más amplia del seno. </p>
<div class="guide-type__ver-table"><div class="guide-type__table-holder all-th">
` + braTableFixture + `
</div></div> </div><!-- accordion item : END -->
<div class="size-block"> <div class="size-block-header js-size-block-header"> <h4 class="size-block-header-title"> Slip </h4> </div>
<picture> <img src=" https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_SizeGuide_CW5222_Mesurements_02_Donna_Slip_tzn.jpg" alt="Tezenis" class="img-cnt"> </picture>
<img src="https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_LP_SizeGuide_CW0423_Icon_Player_tzn.svg" class="icon">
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
	if head := bra.Tables[0][0]; len(head) != 2 || head[1] != (guideCell{Text: "Busto (cm)", Header: true, Span: 6}) {
		t.Errorf("bra head: %+v", head)
	}
	if row := bra.Tables[0][2]; row[0] != (guideCell{Text: "68-72", Header: true, Span: 1}) || row[1].Text != "80B" {
		t.Errorf("bra row: %+v", row)
	}
	if bra.Calc == nil || bra.Calc.shop != "/es/mujer/ropa_interior/sujetadores/" || bra.Steps[0].Image != "" {
		t.Errorf("bra calculator and its link, steps without an illustration: %+v %+v", bra.Calc, bra.Steps)
	}
	want := guideStep{"2. Mide la cadera", "El contorno de la cadera se mide de pie, a la altura de las nalgas.",
		swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_SizeGuide_CW5222_Mesurements_02_Donna_Slip_tzn.jpg"}
	if st := women[1].Steps; len(st) != 1 || st[0] != want || women[1].Calc != nil {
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
		"<strong>2. Mide la cadera</strong>", "<summary>Calzoncillos/Bóxer</summary>",
		`<img src="` + swatchPrefix + `dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_SizeGuide_CW5222_Mesurements_02_Donna_Slip_tzn.jpg" alt="" loading="lazy">`,
		`<form class="calc" id="calc" action="/es/size-guide.html#calc" method="post">`, `name="underbust" value=""`,
		`<video src="/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step1_m_tzn.mp4" controls preload="metadata" playsinline></video>`,
		"<strong>2. Mide el busto</strong> Pasa el metro justo por la parte más amplia del seno, pegado al cuerpo.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Recalcula", "Tu talla es", "procesamiento", "<script", "javascript:", "Icon_Player", "Step1_tzn", "calzedonia", "autoplay", "Sin tabla", "style=", `class="hit"`} {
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

func TestBraSize(t *testing.T) {
	tabs := parseSizeGuide([]byte(guideFixture))
	table := tabs[0].Blocks[0].Tables[0]
	cases := []struct {
		under, bust float64
		size        string
	}{
		{70, 80, "80B"}, {68, 78, "80B"}, {72, 83, "80B"},
		{75, 90, "85C"}, {72.5, 83.5, "85B"}, // between ranges: the next one up, as Tezenis's script
		{92, 108, "100C"}, {80, 95, "90C"},
		{70, 104, ""}, {90, 80, ""}, // empty cells
		{67.9, 80, ""}, {92.1, 80, ""}, {70, 77, ""}, {70, 108.5, ""}, // out of range
	}
	for _, c := range cases {
		row, col, ok := braSize(table, c.under, c.bust)
		got := ""
		if ok {
			got = table[row][col].Text
		}
		if got != c.size {
			t.Errorf("%v / %v: %q, want %q", c.under, c.bust, got, c.size)
		}
	}
}

func TestBraCalculator(t *testing.T) {
	var asked atomic.Value
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.Method + " " + r.URL.RequestURI())
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Write([]byte(guideFixture))
	})
	post := func(form string) string {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, sizeGuidePath, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: status %d, Cache-Control %q", form, rec.Code, rec.Header().Get("Cache-Control"))
		}
		return rec.Body.String()
	}
	body := post("underbust=75%2C5&bust=90")
	if got := asked.Load(); got != "GET "+sizeGuidePath {
		t.Errorf("asked Tezenis %q: the measurements must not reach it", got)
	}
	for _, want := range []string{
		`<details id="mujer-sujetadores" open>`, "Tu talla es: <strong>85C</strong>",
		`<a href="/es/mujer/ropa_interior/sujetadores/?prefn1=size&amp;prefv1=85C">Ver sujetadores de tu talla</a>`,
		`<td class="hit">85C</td>`, `name="underbust" value="75,5"`, `name="bust" value="90"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for form, msg := range map[string]string{
		"underbust=&bust=90":        ui.CalcEmpty,
		"underbust=75&bust=noventa": ui.CalcNumber,
		"underbust=70&bust=104":     ui.CalcRange,
		"underbust=60&bust=90":      ui.CalcRange,
		"underbust=75":              ui.CalcEmpty,
	} {
		b := post(form)
		if !strings.Contains(b, `<p class="calc-error" role="alert">`+template.HTMLEscapeString(msg)+`</p>`) || strings.Contains(b, `class="hit"`) {
			t.Errorf("%s: no error %q", form, msg)
		}
	}
}

func TestBraCalculatorRefusesHugeBodies(t *testing.T) {
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(guideFixture)) })
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, sizeGuidePath, strings.NewReader("underbust="+strings.Repeat("7", 4096)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status %d", rec.Code)
	}
}

func TestGuideImageProxy(t *testing.T) {
	const img = swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_SizeGuide_CW5222_Mesurements_01_Donna_Body_tzn.jpg"
	var hits atomic.Int32
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=2592000")
		w.Write([]byte("JPEG"))
	})
	if rec := get(t, img); rec.Code != http.StatusOK || rec.Body.String() != "JPEG" {
		t.Fatalf("status %d", rec.Code)
	}
	for _, p := range []string{
		swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/all_LP_SizeGuide_CW0423_Icon_Player_tzn.svg",
		swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/TZN_20221215_Size_guide_restyle_04_EU_2.js",
		swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/size-guide-menu.css",
		swatchPrefix + "dwb4c0f3b2/images/Landing/TZN_20221220_Size_Style_guide_restyle/x%2Fy.jpg",
		swatchPrefix + "dwb4c0f3b2/images/Landing/a/b/c.jpg",
		swatchPrefix + "dwb4c0f3b2/images/Other/x/all_SizeGuide_x.jpg",
	} {
		if rec := get(t, p); rec.Code == http.StatusOK {
			t.Errorf("%s was served", p)
		}
	}
	if hits.Load() != 1 {
		t.Errorf("Tezenis was asked %d times", hits.Load())
	}
}

func TestCalcVideos(t *testing.T) {
	tabs := parseSizeGuide([]byte(guideFixture))
	v := tabs[0].Blocks[0].Calc.Videos
	want := []calcVideo{
		{"/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step1_m_tzn.mp4", "1. Mide el contorno bajo pecho", "Colócate frente a un espejo con un sujetador sin relleno o sin sujetador."},
		{"/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step2_m_tzn.mp4", "2. Mide el busto", "Pasa el metro justo por la parte más amplia del seno, pegado al cuerpo."},
		{"/get/v/all_SizeGuide_CW5222_Mesurements_DonnaBra_Step3_m_tzn.mp4", "3. Descubre tu talla", "Ahora que ya has introducido la información, solo te falta descubrir qué talla se adapta a ti."},
	}
	if fmt.Sprint(v) != fmt.Sprint(want) {
		t.Errorf("videos (the last step's repeat left out):\n%v\nwant\n%v", v, want)
	}
}
