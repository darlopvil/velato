package main

import (
	"errors"
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The category menu, read from the menu every Tezenis page carries (home
// and category pages alike, measured Dec 2026). The menu starts at the
// first department tab (an <a> with data-menu-top-level-category-id) and
// ends before the breadcrumb; the promotion ribbon is before it, and the
// page's own filters and products after it.
//
// The tree is built from the paths themselves, which already hold the
// hierarchy (/es/hombre/ropa/punto/ is Hombre > Ropa > Punto); the menu
// only gives each path its name. That is sturdier than following the
// nesting of Tezenis's markup.

// menuNode is one category: its path on Tezenis (and on velato, which
// mirrors it), its name, and its subcategories in menu order. Group is the
// heading it sits under in its parent's list, if any ("Tipo", "Material"),
// and GroupOpen whether Tezenis shows that group already open.
type menuNode struct {
	Path  string
	Label string
	// Query is what its link carries besides the path: a listing's filters
	// and sort order, in the sidebar (see carryListing).
	Query     string
	Children  []*menuNode
	Group     string
	GroupOpen bool
	// seq is where its grouped link sits in the menu, to keep groups in
	// menu order.
	seq int
}

// menuSection is a run of subcategories: those without a group first, then
// each group in menu order.
type menuSection struct {
	Title string
	Open  bool
	Items []*menuNode
}

// Sections splits a category's subcategories into their groups.
func (n *menuNode) Sections() []menuSection {
	var sections []menuSection
	index := map[string]int{}
	for _, c := range n.Children {
		i, ok := index[c.Group]
		if !ok {
			i = len(sections)
			index[c.Group] = i
			sections = append(sections, menuSection{Title: c.Group, Open: c.GroupOpen})
		}
		sections[i].Items = append(sections[i].Items, c)
	}
	// Ungrouped first, as Tezenis lists "Ver todo" and offers before
	// its groups.
	if i, ok := index[""]; ok && i != 0 {
		ungrouped := sections[i]
		sections = append(sections[:i], sections[i+1:]...)
		sections = append([]menuSection{ungrouped}, sections...)
	}
	return sections
}

const (
	topLevelAttr = `data-menu-top-level-category-id="`
	menuEnd      = "breadcrumb"
)

// The menu's own links, measured over the whole menu in Dec 2026:
// tab-name (second level), dropdown-link (third), and third- to
// fifth-level-category further down. Any *-level-category counts, so a new
// level is not lost. Other links in the menu (services such as the gift
// card or the app, the account, the cart) carry none of these classes.
func isMenuLink(class string) bool {
	for _, f := range strings.Fields(class) {
		if f == "tab-name" || f == "dropdown-link" || (strings.HasSuffix(f, "-level-category") && f != "top-category") {
			return true
		}
	}
	return false
}

func hasClass(class, name string) bool {
	for _, f := range strings.Fields(class) {
		if f == name {
			return true
		}
	}
	return false
}

var (
	anchorPattern = regexp.MustCompile(`(?s)<a\s([^>]*)>(.*?)</a>`)
	hrefAttr      = regexp.MustCompile(`\bhref="([^"]*)"`)
	titleAttr     = regexp.MustCompile(`\btitle="([^"]*)"`)
	classAttr     = regexp.MustCompile(`\bclass="([^"]*)"`)
	topLevelID    = regexp.MustCompile(`\bdata-menu-top-level-category-id="([^"]+)"`)
	sectionHref   = regexp.MustCompile(`href="(?:https://www\.tezenis\.com)?/es/([a-z0-9_-]+)/`)
	// A group heading inside a category's list: "Tipo", "Colección"...
	// The privacy text that also sits in the menu uses accordions too,
	// but never this class.
	groupTitle = regexp.MustCompile(`accordion-title__text"\s*>([^<]*)<`)
	// Slugs may carry hyphens ("push-up"), measured Dec 2026.
	categoryPath = regexp.MustCompile(`^/es/[a-z0-9_-]+(?:/[a-z0-9_-]+)*/$`)
)

var errNoMenu = errors.New("category menu not found in the page")

// parseMenu returns the departments (Mujer, Hombre...) in menu order, then
// any other top-level category the menu links to (gift ideas and the
// like), each with its subcategories.
func parseMenu(page []byte) ([]*menuNode, error) {
	region, ok := menuRegion(string(page))
	if !ok {
		return nil, errNoMenu
	}

	var (
		depLabels = map[string]string{} // department id -> name
		depOrder  []string
		nodes     = map[string]*menuNode{}
		order     []string
	)
	groups := findGroups(region)
	// Grouped links that point to another branch of the site (a size or
	// bra guide inside "Sujetadores > Servicios") stay where Tezenis puts
	// them, as plain links in that list, rather than becoming sections of
	// their own.
	type alias struct {
		list string
		node *menuNode
	}
	var aliases []alias
	for _, m := range anchorPattern.FindAllStringSubmatchIndex(region, -1) {
		attrs, inner := region[m[2]:m[3]], region[m[4]:m[5]]
		class := firstGroup(classAttr, attrs)
		top := hasClass(class, "top-category")
		if !top && !isMenuLink(class) {
			continue
		}
		label := strings.TrimSpace(html.UnescapeString(firstGroup(titleAttr, attrs)))
		if label == "" {
			label = plainText(inner)
		}
		if top {
			if id := firstGroup(topLevelID, attrs); id != "" && label != "" && depLabels[id] == "" {
				depLabels[id] = label
				depOrder = append(depOrder, id)
			}
			continue
		}
		path := strings.TrimPrefix(firstGroup(hrefAttr, attrs), "https://"+upstreamHost)
		if !categoryPath.MatchString(path) {
			continue
		}
		if _, ok := classify(path); !ok {
			continue
		}
		// "Ver todo" links repeat their parent's path: the path counts,
		// the text is not a name.
		if hasClass(class, "view-all-link") || hasClass(class, "third-level-category") {
			label = ""
		}
		g, grouped := groups.at(m[0])
		if list := groups.listAt(m[0]); grouped && list != "" && !strings.HasPrefix(path, list) {
			if label == "" {
				label = labelFromSlug(path)
			}
			aliases = append(aliases, alias{list, &menuNode{Path: path, Label: label, Group: g.title, GroupOpen: g.open, seq: m[0]}})
			continue
		}
		n, seen := nodes[path]
		if !seen {
			n = &menuNode{Path: path}
			nodes[path] = n
			order = append(order, path)
		}
		if n.Label == "" {
			n.Label = label
		}
		if grouped && n.Group == "" {
			n.Group, n.GroupOpen, n.seq = g.title, g.open, m[0]
		}
	}

	// Each department's section of the site is the one most of the links
	// in its blocks point to.
	var roots []*menuNode
	isRoot := map[string]bool{}
	for _, id := range depOrder {
		section := departmentSection(region, id)
		if section == "" {
			continue
		}
		path := "/es/" + section + "/"
		n, seen := nodes[path]
		if !seen {
			n = &menuNode{Path: path}
			nodes[path] = n
		}
		n.Label = depLabels[id]
		if !isRoot[path] {
			roots = append(roots, n)
			isRoot[path] = true
		}
	}

	for _, path := range order {
		n := nodes[path]
		if n.Label == "" {
			n.Label = labelFromSlug(path)
		}
		if isRoot[path] {
			continue
		}
		parent := nearestAncestor(path, nodes)
		if parent == nil {
			// A top-level category of its own, such as the gift ideas;
			// a missing section is created so its pages hang somewhere.
			section := "/es/" + strings.Split(path, "/")[2] + "/"
			if section == path {
				roots = append(roots, n)
				isRoot[path] = true
				continue
			}
			parent = &menuNode{Path: section, Label: labelFromSlug(section)}
			nodes[section] = parent
			roots = append(roots, parent)
			isRoot[section] = true
		}
		parent.Children = append(parent.Children, n)
	}

	for _, a := range aliases {
		if parent, ok := nodes[a.list]; ok {
			parent.Children = append(parent.Children, a.node)
		}
	}
	for _, n := range nodes {
		sortGrouped(n.Children)
	}

	if len(roots) == 0 {
		return nil, errNoMenu
	}
	return roots, nil
}

// sortGrouped keeps the ungrouped subcategories in their order and puts
// the grouped ones in menu order, so groups and their items read as on
// Tezenis.
func sortGrouped(children []*menuNode) {
	sort.SliceStable(children, func(i, j int) bool {
		gi, gj := children[i].Group != "", children[j].Group != ""
		if gi != gj {
			return !gi
		}
		return gi && children[i].seq < children[j].seq
	})
}

// menuGroup is a group heading and where it is in the menu region.
type menuGroup struct {
	pos   int
	title string
	open  bool
}

type menuGroups struct {
	groups []menuGroup
	// lists are where each category's own list starts: a group never
	// reaches past the list it is in. listPaths is the category each list
	// belongs to, from its "Ver todo" link.
	lists     []int
	listPaths []string
}

var listCategory = regexp.MustCompile(`href="(?:https://www\.tezenis\.com)?(/es/[a-z0-9_/-]+/)"[^>]*class="third-level-category`)

func findGroups(region string) menuGroups {
	var g menuGroups
	for _, m := range groupTitle.FindAllStringSubmatchIndex(region, -1) {
		item := strings.LastIndex(region[:m[0]], `class="accordion-item`)
		open := item >= 0 && strings.HasPrefix(region[item+len(`class="accordion-item`):], " active")
		title := strings.TrimSpace(html.UnescapeString(region[m[2]:m[3]]))
		if title != "" {
			g.groups = append(g.groups, menuGroup{pos: m[0], title: title, open: open})
		}
	}
	for rest, off := region, 0; ; {
		i := strings.Index(rest, `class="tab-subsubmenu"`)
		if i < 0 {
			break
		}
		g.lists = append(g.lists, off+i)
		next := len(rest)
		if j := strings.Index(rest[i+1:], `class="tab-subsubmenu"`); j >= 0 {
			next = i + 1 + j
		}
		path := ""
		if m := listCategory.FindStringSubmatch(rest[i:next]); m != nil {
			path = m[1]
		}
		g.listPaths = append(g.listPaths, path)
		rest, off = rest[i+1:], off+i+1
	}
	return g
}

// at is the group a link at pos belongs to: the last heading before it,
// if no new category list started in between.
func (g menuGroups) at(pos int) (menuGroup, bool) {
	var found menuGroup
	ok := false
	for _, gr := range g.groups {
		if gr.pos > pos {
			break
		}
		found, ok = gr, true
	}
	if !ok {
		return menuGroup{}, false
	}
	for _, l := range g.lists {
		if l > found.pos && l < pos {
			return menuGroup{}, false
		}
	}
	return found, true
}

// listAt is the category of the list a link at pos sits in, if known.
func (g menuGroups) listAt(pos int) string {
	path := ""
	for i, l := range g.lists {
		if l > pos {
			break
		}
		path = g.listPaths[i]
	}
	return path
}

// menuRegion cuts the menu out of a page: from the <a> of the first
// department tab to the breadcrumb.
func menuRegion(s string) (string, bool) {
	i := strings.Index(s, topLevelAttr)
	if i < 0 {
		return "", false
	}
	start := strings.LastIndex(s[:i], "<a")
	if start < 0 {
		return "", false
	}
	end := strings.Index(s[i:], menuEnd)
	if end < 0 {
		return "", false
	}
	return s[start : i+end], true
}

// departmentSection finds the section of the site a department's blocks
// link to most, such as "hombre" for Tezenis_Men.
func departmentSection(region, id string) string {
	marker := topLevelAttr + id + `"`
	counts := map[string]int{}
	for rest := region; ; {
		i := strings.Index(rest, marker)
		if i < 0 {
			break
		}
		rest = rest[i+len(marker):]
		block := rest
		if j := strings.Index(rest, topLevelAttr); j >= 0 {
			block = rest[:j]
		}
		for _, m := range sectionHref.FindAllStringSubmatch(block, -1) {
			counts[m[1]]++
		}
	}
	best, most := "", 0
	for section, n := range counts {
		if n > most || (n == most && section < best) {
			best, most = section, n
		}
	}
	return best
}

// nearestAncestor is the closest parent path that is in the menu, or nil
// for a path directly under /es/ or with no ancestor in it.
func nearestAncestor(path string, nodes map[string]*menuNode) *menuNode {
	for p := parentPath(path); p != "/es/"; p = parentPath(p) {
		if n, ok := nodes[p]; ok {
			return n
		}
	}
	return nil
}

func parentPath(p string) string {
	trimmed := strings.TrimSuffix(p, "/")
	return trimmed[:strings.LastIndex(trimmed, "/")+1]
}

// labelFromSlug names a path the menu gave no name to: its last segment
// with spaces, capitalised ("pantalones_largos" -> "Pantalones largos").
func labelFromSlug(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	s := strings.ReplaceAll(parts[len(parts)-1], "_", " ")
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

func firstGroup(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// findPath returns the node for path and its ancestors from the department
// down, or nil if the menu does not have it.
func findPath(roots []*menuNode, path string) []*menuNode {
	for _, n := range roots {
		if n.Path == path {
			return []*menuNode{n}
		}
		if trail := findPath(n.Children, path); trail != nil {
			return append([]*menuNode{n}, trail...)
		}
	}
	return nil
}
