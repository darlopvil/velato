package main

import (
	"net/http"
	"strings"
	"testing"
)

const lib = "https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/"

// tightsFixture follows /es/la_guia_de_medias/ as measured in Dec 2026.
const tightsFixture = `<html><head><title>La guía de medias - Compra online en Tezenis</title></head><body>
<header class="tzg-hero"><h1 class="tzg-hero__title">La guía de medias</h1><figure><picture><source srcset="data:image/webp;base64,UklGRop3AAB"><img src="data:image/webp;base64,UklGRop3AAB"></picture></figure></header>
<main> <section class="tzg-scrolly" id="tzg-denari" aria-labelledby="tzg-denari-title"> <div class="tzg-scrolly__head"> <p class="tzg-eyebrow">La escala de denier</p> <h2 class="tzg-module-title" id="tzg-denari-title">De 8 a 100 denier</h2> <p class="tzg-module-lead">Desde un acabado natural hasta una cobertura total.</p> </div> <div class="tzg-scrolly__track"> <div class="tzg-frame__stack" data-stack></div> <ol class="tzg-scale__ticks" data-scale></ol> <div class="tzg-scrolly__steps" data-steps></div> </div> </section>
<section class="tzg-promoline" aria-labelledby="tzg-promo-title"> <div class="tzg-promoline__inner"> <div> <h2 class="tzg-promoline__title" id="tzg-promo-title">3x2 en pantis y medias</h2> <p class="tzg-promoline__lead">Compra 3 pares de pantis y/o medias y llévate gratis el de menor precio.</p> </div> <a class="tzg-btn tzg-promoline__cta" href="https://www.tezenis.com/es/medias_y_calcetines/">Descubre la promoción</a> </div> </section>
<section class="tzg-multicat" aria-labelledby="tzg-trend-title"> <h2 class="tzg-module-title tzg-multicat__title" id="tzg-trend-title">Compra por tendencia</h2> <p class="tzg-module-lead tzg-multicat__lead">Colores, texturas y estampados decorativos.</p> <div class="tzg-multicat__cards"> <a class="tzg-multicat__card no-hover"
         href="https://www.tezenis.com/es/product/pantis_semitupidos_30_deniers_soft_touch-1ZC30C.html?dwvar_1ZC30C_Z_COL_TEZD=1910"> <span class="tzg-multicat__frame"> <img src="` + lib + `dw66b93bff/images/Landing/A%20Marrone.jpg" alt="" loading="lazy" decoding="async" width="1024" height="1024"> <span class="tzg-multicat__veil"></span> </span> <span class="tzg-multicat__content"> <span class="tzg-multicat__label">Marrón</span> <span class="tzg-multicat__cta">Descubre</span> </span> </a> </div> </section>
<section class="tzg-multicat" aria-labelledby="tzg-modello-title"> <h2 class="tzg-module-title tzg-multicat__title" id="tzg-modello-title">Medias para cada necesidad</h2> <p class="tzg-module-lead tzg-multicat__lead">Cada estilo tiene características únicas.</p> <div class="tzg-promo__carousel" data-promo-carousel> <div class="tzg-promo__cards"> <a class="tzg-promo__card" href="https://www.tezenis.com/es/product/media_sin_costuras_40_denier-1ZC40S.html?dwvar_1ZC40S_Z_COL_TEZD=019"> <span class="tzg-promo__frame"> <img src="https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dw9d011d7e/images/1ZC40S019-FI.jpg?sw=800&amp;sfrm=jpeg" alt="" loading="lazy" width="800" height="1200"> </span> <span class="tzg-promo__panel"> <span class="tzg-promo__title">Medias sin costuras</span> <span class="tzg-promo__text">Una cintura invisible y un diseño sin costuras.</span> <span class="tzg-promo__cta"> <svg width="20" height="20"><path d="M4 12h15"/></svg> </span> </span> </a> </div> </div> </section>
<section class="tzg-tips" aria-labelledby="tzg-tips-title"> <h2 class="tzg-module-title" id="tzg-tips-title">Consejos de cuidado</h2> <p class="tzg-module-lead">Los secretos para que tus medias duren temporada tras temporada.</p> <div class="tzg-tips__grid"> <div class="tzg-tips__item"> <svg class="tzg-tips__icon"><path d="M6 3"/></svg> <h3 class="tzg-tips__title">Siempre con agua fría</h3> <ul class="tzg-tips__rules"> <li>Lavar a máquina a 30 °C con colores similares</li> <li>No planchar</li> </ul> </div> <div class="tzg-tips__item"> <svg class="tzg-tips__icon"><path d="M6 3"/></svg> <h3 class="tzg-tips__title">Póntelas con cuidado</h3> <p class="tzg-tips__text">Enróllalas hasta la punta del pie.</p> </div> </div> </section> </main>
<noscript> <p style="padding:2rem;text-align:center"> Esta guía interactiva requiere JavaScript. <a href="https://www.tezenis.com/es/mujer/medias_y_calcetines/pantis_y_medias/">tezenis.com</a>. </p> </noscript>
<script type="application/json"
    id="tzg-tights-data">{"meta": {"source": "https://www.tezenis.com/it/donna/calze_e_collant/"}, "pages": [
 {"slug": "root", "filterLabel": "Tutti i collant", "denier": null, "url": "https://www.tezenis.com/es/mujer/medias_y_calcetines/pantis_y_medias/", "prefooter": {"title": "Collant donna e calze parigine", "intro": "Acabados transparentes."}, "sampleProducts": []},
 {"slug": "velati", "filterLabel": "Velati", "denier": null, "url": "https://www.tezenis.com/it/donna/calze_e_collant/collant_e_autoreggenti/velati/", "prefooter": {"title": "Collant velati", "intro": "Italiano."}, "sampleProducts": []},
 {"slug": "8_denari", "denier": 8, "url": "https://www.tezenis.com/es/mujer/medias_y_calcetines/pantis_y_medias/8_denier/", "linkLabel": "Descubre las medias de 8 denier", "prefooter": {"title": "Transparencia total", "intro": "Un velo invisible."}, "sampleProducts": [{"image": "https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dw1/images/1ZC08B019-FI.jpg?sw=700&sfrm=jpeg", "name": "Medias Supertransparentes 8 Denier", "priceLabel": "3,99 €", "url": "https://www.tezenis.com/es/product/medias_supertransparentes_8_denier-1ZC08B.html?dwvar_1ZC08B_Z_COL_TEZD=019"}]},
 {"slug": "100_denari", "denier": 100, "url": "https://www.tezenis.com/es/mujer/medias_y_calcetines/pantis_y_medias/100_denier/", "linkLabel": "Descubre las medias de 100 denier", "prefooter": {"title": "Cobertura total", "intro": "Para el invierno."}, "sampleProducts": [{"image": "https://www.tezenis.com/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dw2/images/1ZC090019-FI.jpg?sw=700&sfrm=jpeg", "name": "Medias Tupidas con Cashmere", "priceLabel": "8,99 €", "url": "https://www.tezenis.com/es/product/medias_tupidas_con_cashmere-1ZC090.html?dwvar_1ZC090_Z_COL_TEZD=019"}]}
]}</script>
<script> (() => { const CUTOUTS = { '1ZC08B019-FI.webp': 'https://www.tezenis.com/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/dwab991cf3/images/Landing/tappa-008-denari_1ZC08B019-FI.webp', }; })(); </script>
</body></html>`

// braFixture follows /es/guia_de_sujetadores/ as measured in Dec 2026.
const braFixture = `<html><head><title>Guía de sujetadores - Compra online en Tezenis</title>
<style> .area01.bra-guide-update .artist-block .h4 { margin-bottom: 4px; }
.area01.bra-guide-update .artist-block:nth-child(1) img.img-responsive { content: url("` + lib + `dw1a1a1a1a/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3524_BraGuide_Refresh_Card01_tzn.png"); }
.area01.bra-guide-update .artist-block:nth-child(2) img.img-responsive { content: url("` + lib + `dw2a2a2a2a/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3524_BraGuide_Refresh_Card02_tzn.png"); }
@media screen and (max-width: 1022px) { .area01.bra-guide-update .artist-block:nth-child(1) img.img-responsive { content: url("` + lib + `dw1b1b1b1b/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3524_BraGuide_Refresh_Card01_m_tzn.png"); } }
</style></head><body>
<div class="area01 bra-guide-update newBraGuideLP"> <div class="heroHalfWrap"> <div class="halfVideoWrap"> <a href="#anchorToGalleryArea"> <video autoplay="" loop="" muted="" playsinline="" class="cnt-banner-video" src="https://images.calzedonia.com/get/v/all_LP_HeroVideo_Area01_CW2723_BraGuide_Update_Restyle_tzn.mp4" poster="` + lib + `dw9688450e/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Hero_Video_Area01_BraGuide_Poster_NEW_02_tzn.jpg"></video>
<span class="scrollVideoIcon no-hover"> <img src="` + lib + `dw52ae50fd/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_HeroVideoIcon_Area01_BraGuide_tzn.svg" alt="Tezenis"> Haz scroll para ver más </span> </a> </div>
<div class="cmPDScrollingTextContentText"> <p class="h1">Guía de sujetadores Guía de sujetadores</p> </div> <div class="bottomCopy"> <p> Descubre nuestra guía para encontrar el sujetador perfecto para ti </p> </div>
<div class="halfVideoWrap"> <div class="artist-section"> <div class="artist-container"> <div class="artist-headline"> <p class="h3">Comprar por efecto</p> </div> <div class="artist-blocks">
<div class="artist-block"> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores_con_efecto/efecto_natural/" class="artist-image"> <img src="` + lib + `dw00000000/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3324_ThePerfectBra_BraGuide_Card01_m_tzn.png" class="img-responsive" alt="Tezenis"> </a> <p class="h4">Natural</p> <p class="p">Para quienes buscan un relleno ligero</p> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores_con_efecto/efecto_natural/" class="button"> Comprar ahora </a> </div>
<div class="artist-block"> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores_con_efecto/efecto_volumen/" class="artist-image"> <img src="` + lib + `dw00000000/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3324_ThePerfectBra_BraGuide_Card02_m_tzn.png" class="img-responsive" alt="Tezenis"> </a> <p class="h4">Volumen</p> <p class="p">Para realzar el escote</p> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores_con_efecto/efecto_volumen/" class="button"> Comprar ahora </a> </div>
</div> <a href="#anchorToGalleryArea"> <span class="scrollVideoIcon no-hover"> Haz scroll para ver más </span> </a>
</div> </div> </div> </div> </div> </div><!-- END: Area 01 -->
<div class="area02Swipe newBraGuideLP" id="anchorToGalleryArea"> <div class="swiperContainer"> <div class="swiper"> <div class="swiper-wrapper"> <div class="swiper-slide"> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores/triangular/" class="no-hover"> <img src="` + lib + `dwb3a45bbb/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_ProductSlider_Area02_BraGuide_Categories_Triangolo_tzn.jpg" alt="Tezenis" class="img-responsive"> <h5 class="galleryTitle">TRIÁNGULO</h5> </a> </div> </div> </div> </div> </div><!-- END: area02Swipe -->
<div class="area03 newBraGuideLP"> <h3>Encuentra tu favorito</h3> <div class="filterNav"> <ul> <li><a href="#" data-filter="nonimbottiti" class="no-hover">Sin relleno</a></li> <li><a href="#" data-filter="conimbottitura" class="no-hover">Súper relleno</a></li> <li><a href="#" data-filter="conferretto" class="no-hover">Con aros</a></li> </ul> </div> <div class="filterAreaWrap"> <div class="filterBoxesWrap">
<div class="filterBox conimbottitura conferretto"> <a href="https://www.tezenis.com/es/guia/efecto_volumen/malibu/"> <img src="` + lib + `dw60c4f3e6/images/Landing/TZN_20221220_LP_New_Bra_Guide/01_all_LP_CategoriesBanners_Area03_BraGuide_Malibu_tzn.jpg" alt="Tezenis" class="img-responsive" /> </a> <h4>Malibù</h4> <a href="https://www.tezenis.com/es/guia/efecto_volumen/malibu/" class="ctaLink no-hover">Comprar ahora</a> </div>
<div class="filterBox nonimbottiti"> <a href="https://www.tezenis.com/es/guia/efecto_natural/havana/"> <img src="` + lib + `dw11111111/images/Landing/TZN_20221220_LP_New_Bra_Guide/04_all_LP_CategoriesBanners_Area03_BraGuide_Havana_tzn.jpg" alt="Tezenis" class="img-responsive" /> </a> <h4>Havana</h4> <a href="https://www.tezenis.com/es/guia/efecto_natural/havana/" class="ctaLink no-hover">Comprar ahora</a> </div>
</div> </div> </div><!-- END: Area 03 -->
<div class="area04 newBraGuideLP"> <h3>Nuestro tejidos</h3> <div class="flipTabsWrap"> <ul class="tabs tabs-center"> <li class="tab-link current iconPizzo" data-tab="tab-1"> <p class="cnt-txt cnt-no-margin text xxlarge"> <img src="` + lib + `dw190bfe3e/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_IconPizzo_Area01_BraGuide_tzn_white.svg" alt="Tezenis"> Pizzo </p> </li> </ul>
<div id="tab-1" class="tab-content border-b current"> <div class="area04-card"> <picture> <source srcset="` + lib + `dw3a277651/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_NotFw_CW0523_Area04_BraGuide_Materials_Pizzo_m_tzn_ovy.jpg" media="(max-width: 821px)"> <img src="` + lib + `dwfb17e7c0/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_NotFw_CW0523_Area04_BraGuide_Materials_Pizzo_tzn_ovy.jpg" alt="Tezenis" class="card-img" /> </picture> <h4>Encaje</h4> <p> Elige un sujetador de encaje y consigue un look elegante y sensual. </p> <a href="https://www.tezenis.com/es/mujer/ropa_interior/sujetadores/encaje/" class="button button-primary-black-outline no-hover"> Comprar ahora </a> </div> </div> </div> </div><!-- END: Area 04 -->
<div class="area05 newBraGuideLP"> <h3>Inspírate</h3> <div class="inspoSliderWrap"> <div class="area05-card"> <a href="https://www.tezenis.com/es/guia/fashion/"> <picture> <source srcset="` + lib + `dwf45073d1/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_NotFw_Area05_0523_BraGuide_Collections_Fashion_m_tzn_ovy.jpg" media="(max-width: 821px)"> <img src="` + lib + `dw7885c4eb/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_NotFw_Area05_0523_BraGuide_Collections_Fashion_tzn_ovy.jpg" alt="Tezenis" class="img-responsive" /> </picture> </a> <div class="buttonBox"> <a href="https://www.tezenis.com/es/guia/fashion/" class="button"> Fashion </a> </div> </div> </div> </div><!-- END: Area 05 -->
<div class="area06 newBraGuideLP"> <div class="guideBoxesWrap "> <div class="guideBox-wrp"> <div class="guideBox"> <div class="guideBoxIcon"><img src="` + lib + `dwb79c2f36/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_IconStile_Area01_BraGuide_tzn.svg" alt="Tezenis" /></div> <h5>Guía de tallas</h5> <p> Descubre en pocos y sencillos pasos cómo encontrar la talla perfecta para ti. </p> <a href="https://www.tezenis.com/es/size-guide.html" class="ctaLink no-hover">Ver guía</a> </div> </div>
<div class="guideBox-wrp"> <div class="guideBox"> <div class="guideBoxIcon"><img src="` + lib + `dw41f2679c/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_IconTaglia_Area01_BraGuide_tzn.svg" alt="Tezenis" /></div> <h5>Guía de estilo</h5> <p> ¡Tips para combinar de la mejor manera todos los artículos de la colección! </p> <a href="https://www.tezenis.com/es/style-guide.html" class="ctaLink no-hover">Ver guía</a> </div> </div> </div> </div>
<a href="/es/loyaltylanding/">Tezenis Club</a>
</body></html>`

const landing = "/on/demandware.static/-/Library-Sites-TezenisContentLibrary/default/"

func TestParseTightsGuide(t *testing.T) {
	c := parseContentPage([]byte(tightsFixture))
	if c == nil || c.Title != "La guía de medias" || len(c.Sections) != 5 {
		t.Fatalf("%+v", c)
	}
	scale := c.Sections[0]
	if scale.Eyebrow != "La escala de denier" || scale.Title != "De 8 a 100 denier" || len(scale.Cards) != 2 {
		t.Fatalf("scale: %+v", scale)
	}
	eight := scale.Cards[0]
	if eight.Number != "8" || eight.Title != "Transparencia total" || eight.URL != "/es/mujer/medias_y_calcetines/pantis_y_medias/8_denier/" ||
		eight.CTA != "Descubre las medias de 8 denier" || eight.Image != landing+"dwab991cf3/images/Landing/tappa-008-denari_1ZC08B019-FI.webp" ||
		eight.Product == nil || eight.Product.URL != "/es/product/medias_supertransparentes_8_denier-1ZC08B_color_019.html" || eight.Price != "3,99 €" {
		t.Errorf("8 denier (with its cut-out): %+v %+v", eight, eight.Product)
	}
	if hundred := scale.Cards[1]; hundred.Image != "/dw/image/v2/BCXQ_PRD/on/demandware.static/-/Sites-TEZ_EC_COM/default/dw2/images/1ZC090019-FI.jpg?sw=600&sfrm=jpeg" {
		t.Errorf("100 denier, without a cut-out, takes the catalogue photo: %q", hundred.Image)
	}
	if promo := c.Sections[1]; promo.Link == nil || promo.Link.URL != "/es/medias_y_calcetines/" || promo.Link.Label != "Descubre la promoción" {
		t.Errorf("promo: %+v", promo)
	}
	trend := c.Sections[2].Cards[0]
	if trend.Title != "Marrón" || trend.Image != landing+"dw66b93bff/images/Landing/A%20Marrone.jpg" || trend.URL != "/es/product/pantis_semitupidos_30_deniers_soft_touch-1ZC30C_color_1910.html" {
		t.Errorf("trend card: %+v", trend)
	}
	if need := c.Sections[3].Cards[0]; need.Title != "Medias sin costuras" || need.Text != "Una cintura invisible y un diseño sin costuras." {
		t.Errorf("need card: %+v", need)
	}
	tips := c.Sections[4].Cards
	if len(tips) != 2 || len(tips[0].Items) != 2 || tips[0].Items[0] != "Lavar a máquina a 30 °C con colores similares" || tips[1].Text != "Enróllalas hasta la punta del pie." {
		t.Errorf("tips: %+v", tips)
	}
}

func TestParseBraGuide(t *testing.T) {
	c := parseContentPage([]byte(braFixture))
	if c == nil || c.Title != "Guía de sujetadores" || c.Intro != "Descubre nuestra guía para encontrar el sujetador perfecto para ti" ||
		c.Image != landing+"dw9688450e/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Hero_Video_Area01_BraGuide_Poster_NEW_02_tzn.jpg" {
		t.Fatalf("%+v", c)
	}
	if len(c.Sections) != 5 {
		t.Fatalf("%d sections", len(c.Sections))
	}
	effects := c.Sections[0]
	if effects.Title != "Comprar por efecto" || len(effects.Cards) != 2 {
		t.Fatalf("effects: %+v", effects)
	}
	if e := effects.Cards[1]; e.Title != "Volumen" || e.Text != "Para realzar el escote" || e.CTA != "Comprar ahora" ||
		e.URL != "/es/mujer/ropa_interior/sujetadores_con_efecto/efecto_volumen/" ||
		e.Image != landing+"dw2a2a2a2a/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_Area01_MagazineBanner_CW3524_BraGuide_Refresh_Card02_tzn.png" {
		t.Errorf("effect card, with the computer picture of the style rule: %+v", e)
	}
	if k := c.Sections[1].Cards[0]; k.Title != "TRIÁNGULO" || k.URL != "/es/mujer/ropa_interior/sujetadores/triangular/" {
		t.Errorf("kind: %+v", k)
	}
	models := c.Sections[2]
	if models.Title != "Encuentra tu favorito" || len(models.Cards) != 2 {
		t.Fatalf("models: %+v", models)
	}
	if m := models.Cards[0]; m.Title != "Malibù" || strings.Join(m.Tags, "|") != "Súper relleno|Con aros" || m.CTA != "Comprar ahora" || m.URL != "/es/guia/efecto_volumen/malibu/" {
		t.Errorf("model with its filters as tags: %+v", m)
	}
	if f := c.Sections[3].Cards[0]; f.Title != "Encaje" || f.Image != landing+"dwfb17e7c0/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_NotFw_CW0523_Area04_BraGuide_Materials_Pizzo_tzn_ovy.jpg" {
		t.Errorf("fabric (the computer picture): %+v", f)
	}
	if i := c.Sections[4].Cards[0]; i.Title != "Fashion" || i.URL != "/es/guia/fashion/" {
		t.Errorf("inspiration: %+v", i)
	}
	for _, sec := range c.Sections {
		for _, card := range sec.Cards {
			if card.Title == "Guía de tallas" || card.Title == "Guía de estilo" || strings.Contains(card.CTA, "scroll") {
				t.Errorf("left in: %+v", card)
			}
		}
	}
}

func TestContentURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.tezenis.com/es/product/a_b-1ZC30C.html?dwvar_1ZC30C_Z_COL_TEZD=1910": "/es/product/a_b-1ZC30C_color_1910.html",
		"https://www.tezenis.com/es/product/a_b-1ZC30C.html":                              "",
		"https://www.tezenis.com/es/product/a_b-1ZC30C_color_581Z.html":                   "/es/product/a_b-1ZC30C_color_581Z.html",
		"https://www.tezenis.com/es/guia/basic/":                                          "/es/guia/basic/",
		"https://www.tezenis.com/es/size-guide.html":                                      sizeGuidePath,
		"https://www.tezenis.com/es/style-guide.html":                                     "/es/style-guide.html",
		"https://www.tezenis.com/es/style-guide-woman-bras.html":                          "/es/style-guide-woman-bras.html",
		"https://www.tezenis.com/es/style-guide-woman-socks.html":                         "",
		"https://www.tezenis.com/es/style-guide.html?tab.reg=1":                           "/es/style-guide.html",
		"https://www.tezenis.com/es/search/?cgid=Tezenis_Women_Knitwear_Sweatshirts":      "/es/search/?cgid=Tezenis_Women_Knitwear_Sweatshirts",
		"https://www.tezenis.com/es/search/?cgid=Tezenis_Kids_Girls-Swimwear":             "/es/search/?cgid=Tezenis_Kids_Girls-Swimwear",
		"/es/search/?cgid=a&q=b":                                                          "",
		"/es/search/?cgid=a%2Fb":                                                          "",
		"/es/search/?q=pijama":                                                            "",
		"https://www.tezenis.com/it/donna/calze/":                                         "",
		"https://www.tezenis.com/es/cart/":                                                "",
		"https://evil.example/es/guia/basic/":                                             "",
		"#":                                                                               "",
	} {
		if got := contentURL(in); got != want {
			t.Errorf("contentURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestContentPages(t *testing.T) {
	for path, page := range map[string]string{"/es/la_guia_de_medias/": tightsFixture, "/es/guia_de_sujetadores/": braFixture} {
		body := page
		fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Write([]byte(body))
		})
		rec := get(t, path)
		got := rec.Body.String()
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: status %d, Cache-Control %q", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
		for _, want := range []string{`<article class="guide content">`, "Contenido de la guía oficial de Tezenis",
			`<nav class="guides" aria-label="Guías">`, `<a href="/es/guia_de_sujetadores/">Guía de sujetadores</a>`, `<a href="/es/la_guia_de_medias/">Guía de medias</a>`} {
			if !strings.Contains(got, want) {
				t.Errorf("%s lacks %q", path, want)
			}
		}
		for _, unwanted := range []string{"productos", "<script", "<video", ".mp4", "data:image", "BraGuide_tzn.svg", "www.tezenis.com", "calzedonia", "Tezenis Club", "Ver guía"} {
			if strings.Contains(got, unwanted) {
				t.Errorf("%s contains %q", path, unwanted)
			}
		}
	}
}

func TestLandingImageProxy(t *testing.T) {
	var asked []string
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.EscapedPath())
		w.Header().Set("Content-Type", "image/webp")
		w.Write([]byte("IMG"))
	})
	for _, p := range []string{
		landing + "dw66b93bff/images/Landing/A%20Marrone.jpg",
		landing + "dwab991cf3/images/Landing/tappa-008-denari_1ZC08B019-FI.webp",
		landing + "dw2a2a2a2a/images/Landing/TZN_20221220_LP_New_Bra_Guide/x.png",
	} {
		if rec := get(t, p); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", p, rec.Code)
		}
	}
	if len(asked) != 3 || asked[0] != landing+"dw66b93bff/images/Landing/A%20Marrone.jpg" {
		t.Errorf("asked Tezenis for %q", asked)
	}
	for _, p := range []string{
		landing + "dw52ae50fd/images/Landing/TZN_20221220_LP_New_Bra_Guide/all_LP_HeroVideoIcon_Area01_BraGuide_tzn.svg",
		landing + "dw66b93bff/images/Landing/A%2FB.jpg",
		landing + "dw66b93bff/images/Landing/A%00.jpg",
		landing + "dw66b93bff/images/Landing/A.jpg.js",
		landing + "dwXX/images/Landing/x.png",
	} {
		if rec := get(t, p); rec.Code == http.StatusOK {
			t.Errorf("%s was served", p)
		}
	}
}

// A picture of a guide over the old 1 MiB limit (measured Dec 2026: the
// trend cards' PNGs, 1.0 to 1.35 MB) is passed on whole, as it arrives.
func TestLandingImageStreams(t *testing.T) {
	big := strings.Repeat("P", 1354593)
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", "1354593") // as Tezenis sends it
		w.Header().Set("Cache-Control", "public, max-age=2592000")
		w.Write([]byte(big))
	})
	rec := get(t, landing+"dw3d181253/images/Landing/A%20Rete.png")
	if rec.Code != http.StatusOK || rec.Body.Len() != len(big) || rec.Header().Get("Content-Length") != "1354593" ||
		rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("Cache-Control") != "private, max-age=2592000" {
		t.Fatalf("status %d, %d bytes, headers %v", rec.Code, rec.Body.Len(), rec.Header())
	}
}

func TestLandingImageStreamRefusals(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"svg": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Write([]byte("<svg/>"))
		},
		"html": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html>"))
		},
		"error": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) },
	} {
		fakeTezenis(t, h)
		if rec := get(t, landing+"dw3d181253/images/Landing/A%20Rete.png"); rec.Code != http.StatusBadGateway && rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status %d", name, rec.Code)
		}
	}
	fakeTezenis(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	if rec := get(t, landing+"dw3d181253/images/Landing/A%20Rete.png"); rec.Code != http.StatusNotFound {
		t.Errorf("404: status %d", rec.Code)
	}
}
