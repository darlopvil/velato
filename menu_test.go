package main

import (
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
<a href="/es/mujer/ropa_interior/braguitas/" class="third-level-category no-hover">Ver todo</a>
</div>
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

// flatten writes the tree as indented "label path" lines, easy to compare.
func flatten(nodes []*menuNode, depth int, b *strings.Builder) {
	for _, n := range nodes {
		b.WriteString(strings.Repeat("  ", depth) + n.Label + " " + n.Path + "\n")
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
    Braguitas /es/mujer/ropa_interior/braguitas/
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