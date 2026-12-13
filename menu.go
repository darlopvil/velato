package main

import (
	"errors"
	"html"
	"regexp"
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
// mirrors it), its name, and its subcategories in menu order.
type menuNode struct {
	Path     string
	Label    string
	Children []*menuNode
}

const (
	topLevelAttr = `data-menu-top-level-category-id="`
	menuEnd      = "breadcrumb"
)

// menuClasses are the classes of the menu's own links, from department
// tabs down to the fourth level. Other links in the region (services,
// account) carry none of them.
var menuClasses = []string{"top-category", "tab-name", "dropdown-link", "third-level-category", "fourth-level-category"}

var (
	anchorPattern = regexp.MustCompile(`(?s)<a\s([^>]*)>(.*?)</a>`)
	hrefAttr      = regexp.MustCompile(`\bhref="([^"]*)"`)
	titleAttr     = regexp.MustCompile(`\btitle="([^"]*)"`)
	classAttr     = regexp.MustCompile(`\bclass="([^"]*)"`)
	topLevelID    = regexp.MustCompile(`\bdata-menu-top-level-category-id="([^"]+)"`)
	sectionHref   = regexp.MustCompile(`href="(?:https://www\.tezenis\.com)?/es/([a-z0-9_]+)/`)
	categoryPath  = regexp.MustCompile(`^/es/[a-z0-9_]+(?:/[a-z0-9_]+)*/$`)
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
	for _, m := range anchorPattern.FindAllStringSubmatch(region, -1) {
		attrs, inner := m[1], m[2]
		class := firstGroup(classAttr, attrs)
		kind := menuClass(class)
		if kind == "" {
			continue
		}
		label := strings.TrimSpace(html.UnescapeString(firstGroup(titleAttr, attrs)))
		if label == "" {
			label = plainText(inner)
		}
		if kind == "top-category" {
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
		// "Ver todo" links repeat their parent's path: the path counts,
		// the text is not a name.
		if strings.Contains(class, "view-all-link") || kind == "third-level-category" {
			label = ""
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

	if len(roots) == 0 {
		return nil, errNoMenu
	}
	return roots, nil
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

func menuClass(class string) string {
	for _, c := range menuClasses {
		for _, f := range strings.Fields(class) {
			if f == c {
				return c
			}
		}
	}
	return ""
}

func firstGroup(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}