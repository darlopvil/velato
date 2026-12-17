package main

import (
	"fmt"
	"strings"
	"testing"
)

// menuFixture follows the markup measured on tezenis.com in Dec 2026: a
// promotion ribbon before the menu, department tabs, one block per
// department, "Ver todo" links, a services menu, then the breadcrumb, the
// page's own filters and its products.
const menuFixture = `<html><body>
<div class="cm-pd-scrolling-text"><a href="/es/mujer/navidad/">Navidad</a><a href="/es/tezenis_app/">App</a></div>
<nav role="navigation" class="navigation--tezenis"><ul class="menu-top-level">
<li><a href="javascript:void(0)" title="Mujer" class="top-category js-menu-tab" data-menu-top-level-category-id="Tezenis_Women"> Mujer </a></li>
<li><a href="javascript:void(0)" title="Hombre" class="top-category js-menu-tab" data-menu-top-level-category-id="Tezenis_Men"> Hombre </a></li>
</ul></nav>
<a data-analytic-name="account" href="/es/account/?menuOverlay=true" class="no-hover">Entrar</a>
<div class="menu-header" data-menu-top-level-category-id="Tezenis_Women">
<li class="tab-menu"><a href="/es/mujer/ropa_interior/" class="tab-name analytics-menu-item-level-2" title="Ropa interior" aria-expanded=&quot;false&quot;> Ropa interior </a></li>
<li class="tab-menu"><a href="/es/mujer/navidad/" class="tab-name analytics-menu-item-level-2" style="color: #8D020E" title="Navidad"> Navidad </a></li>
<a href="/es/mujer/ropa_interior/" class="dropdown-link view-all-link analytics-menu-item no-hover"> Ver todo </a>
<a href="/es/mujer/ropa_interior/sujetadores/" style=color:#8D020E class="dropdown-link no-hover analytics-menu-item " title="Sujetadores"> Sujetadores </a>
<a href="/es/mujer/navidad/ropa_interior_y_lenceria/" class="dropdown-link no-hover" title="Ropa interior y Lencer&iacute;a"> Ropa interior y Lencer&iacute;a </a>
<a href="/es/mujer/ropa_interior/sujetadores/" class="third-level-category no-hover">Ver todo</a>
<a href="/es/mujer/ropa_interior/sujetadores/promocion_de_sujetadores/" class="fourth-level-category no-hover highlight" style=color:#80251D> Sujetadores 2&ordm; al -50% </a>
<div class="tab-subsubmenu" data-menu-third-level-category-id="Tezenis_Women_Underwear_Knickers" tabindex="-1">
<div class="category-name js-menu-back" data-menu-previous-level="2"><span class="menu-item-name" style="color: "> Braguitas </span>
<ul class="list">
<li class="list-item"><a href="/es/mujer/ropa_interior/braguitas/" class="third-level-category no-hover" data-analytics-category-id="Tezenis_Women_Underwear_Knickers-all">Ver todo</a></li>
<li class="list-item"><a href="/es/mujer/ropa_interior/braguitas/braguitas/" class="fourth-level-category no-hover highlight" style=color:#80251D> Braguitas 4x18,99&euro;|6x24,99&euro; </a></li>
<li class="list-item accordion accordion-page" data-accordion-size="all">
<div class="accordion-item active" data-accordion-item>
<div class="accordion-title"><span class="accordion-title__text" >Tipo</span><i class="minus" role="presentation"></i><i class="plus" role="presentation"></i></div>
<div class="accordion-content " data-tab-content><ul class="list">
<li class="list-item"><a href="/es/mujer/ropa_interior/braguitas/brasilenas/" class="fifth-level-category no-hover"> Brasile&ntilde;as </a></li>
<li class="list-item"><a href="/es/mujer/ropa_interior/braguitas/clasicas/" class="fifth-level-category no-hover"> Cl&aacute;sicas </a></li>
</ul></div></div></li>
<li class="list-item accordion accordion-page" data-accordion-size="all">
<div class="accordion-item " data-accordion-item>
<div class="accordion-title"><span class="accordion-title__text" >Colecci&oacute;n</span></div>
<div class="accordion-content " data-tab-content><ul class="list">
<li class="list-item"><a href="/es/mujer/ropa_interior/braguitas/basic/" class="fifth-level-category no-hover"> Basic </a></li>
</ul></div></div></li>
</ul></div></div>
<div class="tab-subsubmenu" data-menu-third-level-category-id="Tezenis_Women_Underwear_Bras" tabindex="-1">
<a href="/es/mujer/ropa_interior/sujetadores/push_up/" class="fourth-level-category no-hover"> Push up </a>
</div>
</div>
<div class="cc-services-menu"><a href="https://www.tezenis.com/es/giftcard/" class="no-hover"><span>Tarjeta regalo</span></a><a href="/es/tezenis_app/" class="no-hover"><span>Descarga la app</span></a></div>
<a data-analytic-name="account" href="/es/account/?menuOverlay=true" class="no-hover analytic-header-icon js-layer-login" title="Entrar">x</a>
<a href="/es/cart/" class="minicart-link">Cesta</a>
<ul class="accordion accordion-page"><li class=" accordion-item" data-accordion-item><a href="#" class="accordion-title padding-fix no-hover">¿Quién es el controlador de los datos?</a></li></ul>
<div class="menu-header" data-menu-top-level-category-id="Tezenis_Men">
<a href="/es/hombre/ropa/" class="tab-name analytics-menu-item-level-2" title="Ropa"> Ropa </a>
<a href="https://www.tezenis.com/es/ideas_de_regalo/presupuesto_bajo/" class="dropdown-link no-hover" title="Presupuesto bajo"> Presupuesto bajo </a>
<a href="https://www.tezenis.com/es/mini_me/" class="dropdown-link no-hover analytics-menu-item " title="Mini Me"> Mini Me </a>
<a href="/es/hombre/ropa/pantalones/pantalones_largos/" class="fourth-level-category no-hover"> Pantalones largos </a>
<div class="cc-services-menu"><a href="#" class="js-order-status-form-menu no-hover">Seguimiento</a><a href="/es/tezenis_app/">Descarga la app</a></div>
</div>
<ol class="breadcrumb"><li><a href="/es/mujer/">Mujer</a></li></ol>
<div class="refinement"><a href="/es/mujer/bano/banadores/" class="dropdown-link">Bañadores</a></div>
<a href="/es/product/pijama-1PL2300_color_667Z.html">Pijama</a>
</body></html>`

// flatten writes the tree as indented "[group] label path" lines, easy to
// compare.
func flatten(nodes []*menuNode, depth int, b *strings.Builder) {
	for _, n := range nodes {
		b.WriteString(strings.Repeat("  ", depth))
		if n.Group != "" {
			b.WriteString("[" + n.Group)
			if n.GroupOpen {
				b.WriteString(", open")
			}
			b.WriteString("] ")
		}
		b.WriteString(n.Label + " " + n.Path + "\n")
		flatten(n.Children, depth+1, b)
	}
}

func TestParseMenu(t *testing.T) {
	roots, err := parseMenu([]byte(menuFixture))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	flatten(roots, 0, &b)
	want := `Mujer /es/mujer/
  Ropa interior /es/mujer/ropa_interior/
    Sujetadores /es/mujer/ropa_interior/sujetadores/
      Sujetadores 2º al -50% /es/mujer/ropa_interior/sujetadores/promocion_de_sujetadores/
      Push up /es/mujer/ropa_interior/sujetadores/push_up/
    Braguitas /es/mujer/ropa_interior/braguitas/
      Braguitas 4x18,99€|6x24,99€ /es/mujer/ropa_interior/braguitas/braguitas/
      [Tipo, open] Brasileñas /es/mujer/ropa_interior/braguitas/brasilenas/
      [Tipo, open] Clásicas /es/mujer/ropa_interior/braguitas/clasicas/
      [Colección] Basic /es/mujer/ropa_interior/braguitas/basic/
  Navidad /es/mujer/navidad/
    Ropa interior y Lencería /es/mujer/navidad/ropa_interior_y_lenceria/
Hombre /es/hombre/
  Ropa /es/hombre/ropa/
    Pantalones largos /es/hombre/ropa/pantalones/pantalones_largos/
Ideas de regalo /es/ideas_de_regalo/
  Presupuesto bajo /es/ideas_de_regalo/presupuesto_bajo/
Mini Me /es/mini_me/
`
	if got := b.String(); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
}

func TestSectionsPutUngroupedFirst(t *testing.T) {
	n := &menuNode{Children: []*menuNode{
		{Label: "Brasileñas", Group: "Tipo", GroupOpen: true},
		{Label: "Ver ofertas"},
		{Label: "Basic", Group: "Colección"},
		{Label: "Clásicas", Group: "Tipo", GroupOpen: true},
	}}
	var got []string
	for _, s := range n.Sections() {
		var labels []string
		for _, c := range s.Items {
			labels = append(labels, c.Label)
		}
		got = append(got, s.Title+":"+strings.Join(labels, ","))
	}
	want := ":Ver ofertas|Tipo:Brasileñas,Clásicas|Colección:Basic"
	if strings.Join(got, "|") != want {
		t.Errorf("sections = %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestParseMenuWithoutMenu(t *testing.T) {
	for _, page := range []string{"", "<html>no menu</html>", `<a data-menu-top-level-category-id="x">x</a> no end`} {
		if _, err := parseMenu([]byte(page)); err == nil {
			t.Errorf("parseMenu(%q) found a menu", page)
		}
	}
}

func TestLabelFromSlug(t *testing.T) {
	for in, want := range map[string]string{
		"/es/hombre/ropa/pantalones/pantalones_largos/": "Pantalones largos",
		"/es/ideas_de_regalo/":                          "Ideas de regalo",
	} {
		if got := labelFromSlug(in); got != want {
			t.Errorf("labelFromSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

// grp writes one group of a category list with the markup measured on
// tezenis.com: an accordion item, its title, and fifth-level links given as
// path, name pairs.
func grp(title string, active bool, links ...string) string {
	a := ""
	if active {
		a = " active"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<li class="list-item accordion accordion-page" data-accordion-size="all"><div class="accordion-item%s" data-accordion-item><div class="accordion-title"><span class="accordion-title__text" >%s</span></div><div class="accordion-content " data-tab-content><ul class="list">`, a, title)
	for i := 0; i+1 < len(links); i += 2 {
		fmt.Fprintf(&b, `<li class="list-item"><a href="%s" class="fifth-level-category no-hover"> %s </a></li>`, links[i], links[i+1])
	}
	b.WriteString(`</ul></div></div></li>`)
	return b.String()
}

// TestParseMenuRealGroups uses the groups of Sujetadores and Braguitas as
// measured on tezenis.com in Dec 2026: a hyphenated slug (push-up), links
// to other branches inside a group (a guide under Colección and Servicios),
// and a size guide page that is not a category.
func TestParseMenuRealGroups(t *testing.T) {
	page := `<a href="javascript:void(0)" title="Mujer" class="top-category" data-menu-top-level-category-id="Tezenis_Women"> Mujer </a>
<div class="menu-header" data-menu-top-level-category-id="Tezenis_Women">
<a href="/es/mujer/ropa_interior/" class="tab-name" title="Ropa interior">x</a>
<a href="/es/mujer/ropa_interior/sujetadores/" class="dropdown-link" title="Sujetadores">x</a>
<a href="/es/mujer/ropa_interior/braguitas/" class="dropdown-link" title="Braguitas">x</a>
<div class="tab-subsubmenu" data-menu-third-level-category-id="Tezenis_Women_Underwear_Bras"><ul class="list">
<li><a href="/es/mujer/ropa_interior/sujetadores/" class="third-level-category no-hover">Ver todo</a></li>` +
		grp("Tipo", true, "/es/mujer/ropa_interior/sujetadores/push-up/", "Push-up", "/es/mujer/ropa_interior/sujetadores/triangular/", "Triangular") +
		grp("Colecci&oacute;n", false, "https://www.tezenis.com/es/guia/basic/", "Basic", "/es/mujer/ropa_interior/sujetadores/sujetadores_invisibles/", "Invisibles") +
		grp("Material", false, "/es/mujer/ropa_interior/sujetadores/algodon/", "Algod&oacute;n", "/es/mujer/ropa_interior/sujetadores/encaje/", "Encaje") +
		grp("Servicios", false, "https://www.tezenis.com/es/guia_de_sujetadores/", "Gu&iacute;a de sujetadores", "https://www.tezenis.com/es/size-guide.html", "Gu&iacute;a de tallas") +
		`</ul></div><div class="tab-subsubmenu" data-menu-third-level-category-id="Tezenis_Women_Underwear_Knickers"><ul class="list">
<li><a href="/es/mujer/ropa_interior/braguitas/" class="third-level-category no-hover">Ver todo</a></li>` +
		grp("Tipo", true, "/es/mujer/ropa_interior/braguitas/brasilenas/", "Brasile&ntilde;as") +
		grp("Colecci&oacute;n", false, "/es/mujer/ropa_interior/braguitas/basic/", "Basic") +
		grp("Material", false, "/es/mujer/ropa_interior/braguitas/encaje/", "Encaje") +
		grp("Servicios", false, "https://www.tezenis.com/es/size-guide.html", "Gu&iacute;a de tallas") +
		`</ul></div></div><ol class="breadcrumb"></ol>`
	roots, err := parseMenu([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	flatten(roots, 0, &b)
	want := `Mujer /es/mujer/
  Ropa interior /es/mujer/ropa_interior/
    Sujetadores /es/mujer/ropa_interior/sujetadores/
      [Tipo, open] Push-up /es/mujer/ropa_interior/sujetadores/push-up/
      [Tipo, open] Triangular /es/mujer/ropa_interior/sujetadores/triangular/
      [Colección] Basic /es/guia/basic/
      [Colección] Invisibles /es/mujer/ropa_interior/sujetadores/sujetadores_invisibles/
      [Material] Algodón /es/mujer/ropa_interior/sujetadores/algodon/
      [Material] Encaje /es/mujer/ropa_interior/sujetadores/encaje/
      [Servicios] Guía de sujetadores /es/guia_de_sujetadores/
    Braguitas /es/mujer/ropa_interior/braguitas/
      [Tipo, open] Brasileñas /es/mujer/ropa_interior/braguitas/brasilenas/
      [Colección] Basic /es/mujer/ropa_interior/braguitas/basic/
      [Material] Encaje /es/mujer/ropa_interior/braguitas/encaje/
`
	if got := b.String(); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
}
