package main

import (
	"html"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Tezenis's style guide (measured Dec 2026): /es/style-guide.html and one
// page for each of the women's categories, /es/style-guide-woman-<x>.html.
// All have the same tabs (Women, Men, Kids) and its script only shows one
// tab at a time, so velato shows them one after another. On the front
// page the women's tab is five pictures leading to those pages; the
// others, and the women's pages, are cards with a picture, a title, a
// text, sometimes a tip, and a link to the category. On a women's page
// the other two tabs are empty and link back to the front page. Some
// tips, left in Italian, are inside HTML comments: Tezenis does not show
// them, nor does velato.

const styleGuidePath = "/es/style-guide.html"

// styleGuidePages are the pages of the guide velato serves.
var styleGuidePages = map[string]bool{
	styleGuidePath:                        true,
	"/es/style-guide-woman-bras.html":     true,
	"/es/style-guide-woman-panties.html":  true,
	"/es/style-guide-woman-knitwear.html": true,
	"/es/style-guide-woman-pyjamas.html":  true,
	"/es/style-guide-woman-swimwear.html": true,
}

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	sgTabList   = regexp.MustCompile(`(?s)<ul[^>]*\bjs-tab-selector\b[^>]*>(.*?)</ul>`)
	sgTabItem   = regexp.MustCompile(`(?s)<li\b([^>]*)>(.*?)</li>`)
	sgTarget    = regexp.MustCompile(`\bdata-target="([^"]+)"`)
	sgTabOpen   = regexp.MustCompile(`<[a-z]+\s[^>]*\bclass="[^"]*\bjs-tab-content\b[^"]*"[^>]*>`)
	sgID        = regexp.MustCompile(`\bid="([^"]+)"`)
	sgIntro     = regexp.MustCompile(`(?s)class="cnt-title[^"]*"[^>]*>(.*?)</`)
	sgBlockH2   = regexp.MustCompile(`(?s)class="similar-guide__h2[^"]*"[^>]*>(.*?)</`)
	sgItemStart = regexp.MustCompile(`<div class="similar-guide__item[" ]`)
	sgItemTitle = regexp.MustCompile(`(?s)class="similar-guide__title[^"]*"[^>]*>(.*?)</`)
	sgItemInfo  = regexp.MustCompile(`(?s)class="similar-guide__info[^"]*"[^>]*>(.*?)</p>`)
	sgItemTip   = regexp.MustCompile(`(?s)class="similar-guide__tip[^"]*"[^>]*>(.*?)</p>`)
	sgItemLink  = regexp.MustCompile(`(?s)(<a\s[^>]*\bclass="similar-guide__link[^"]*"[^>]*>)(.*?)</a\s*>`) // "</a\n >" too
	sgCategory  = regexp.MustCompile(`(?s)(<a\s[^>]*>)\s*<div class="dona_style_guide_01_cnt">(.*?)</a>`)
	sgCatTitle  = regexp.MustCompile(`(?s)class="cnt-text[^"]*"[^>]*>(.*?)</`)
)

// parseStyleGuide reads a page of the guide, or returns nil.
func parseStyleGuide(page []byte) *contentPage {
	s := htmlComment.ReplaceAllString(string(page), "")
	labels, active := styleGuideTabs(s)
	opens := sgTabOpen.FindAllStringIndex(s, -1)
	if len(opens) == 0 {
		return nil
	}
	c := &contentPage{Title: ui.StyleGuideTitle, Intro: first(sgIntro, s[:opens[0][0]])}
	for i, o := range opens {
		end := len(s)
		if i+1 < len(opens) {
			end = opens[i+1][0]
		}
		body := s[o[1]:end]
		label := active
		if id := sgID.FindStringSubmatch(s[o[0]:o[1]]); id != nil && labels[id[1]] != "" {
			label = labels[id[1]]
		}
		// The front page's tabs repeat the page's intro as their heading:
		// the tab's name says more. A women's page has the category.
		sec := contentSection{Eyebrow: label, Title: first(sgBlockH2, body)}
		if sec.Title == "" || sec.Title == c.Intro || sec.Title == label {
			sec.Eyebrow, sec.Title = "", label
		}
		sec.Cards = append(styleCategories(body), styleItems(body)...)
		c.addSection(sec)
	}
	return c
}

// styleGuideTabs maps each tab's target to its name ("tab-2": "Hombre"),
// and gives the name of the tab shown first.
func styleGuideTabs(s string) (map[string]string, string) {
	labels := map[string]string{}
	var active string
	m := sgTabList.FindStringSubmatch(s)
	if m == nil {
		return labels, ""
	}
	for _, li := range sgTabItem.FindAllStringSubmatch(m[1], -1) {
		name := text(li[2])
		if t := sgTarget.FindStringSubmatch(li[1]); t != nil {
			labels[t[1]] = name
		}
		if active == "" && strings.Contains(li[1], "active") {
			active = name
		}
	}
	return labels, active
}

// styleCategories are the front page's women's categories: a picture and
// a name, leading to the category's page of the guide.
func styleCategories(s string) []contentCard {
	var cards []contentCard
	for _, m := range sgCategory.FindAllStringSubmatch(s, -1) {
		card := contentCard{
			URL:   contentURL(hrefOf(m[1])),
			Image: imgOf(m[2]),
			Title: first(sgCatTitle, m[2]),
		}
		if card.Title != "" {
			cards = append(cards, card)
		}
	}
	return cards
}

// styleItems are the cards of a tab: picture, title, text and the link to
// what they describe.
func styleItems(s string) []contentCard {
	marks := sgItemStart.FindAllStringIndex(s, -1)
	var cards []contentCard
	for i, m := range marks {
		end := len(s)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		item := s[m[0]:end]
		card := contentCard{
			Image: imgOf(item),
			Title: first(sgItemTitle, item),
			Text:  first(sgItemInfo, item),
			Tip:   first(sgItemTip, item),
		}
		if l := sgItemLink.FindStringSubmatch(item); l != nil {
			card.URL = contentURL(hrefOf(l[1]))
			card.CTA = text(l[2])
		} else {
			card.URL = contentURL(hrefOf(item))
		}
		if card.Title != "" {
			cards = append(cards, card)
		}
	}
	return cards
}

// styleGuide serves the guide's pages.
func styleGuide(w http.ResponseWriter, r *http.Request) {
	if !styleGuidePages[r.URL.Path] {
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
		return
	}
	if !allow(w, r, pageLimit) {
		return
	}
	res, ok := fetchPage(w, r, r.URL.Path)
	if !ok {
		return
	}
	c := parseStyleGuide(res.Body)
	if c == nil {
		log.Print("style guide: no tab could be read")
		renderError(w, http.StatusBadGateway, ui.ReadErrorTitle, ui.ReadErrorMessage)
		return
	}
	title := c.Title
	if r.URL.Path != styleGuidePath {
		// A women's page: its category in the title, and the way back to
		// the whole guide, as Tezenis's tabs do.
		title = c.Sections[0].Title + " · " + c.Title
		c.Sections[0].Link = &contentLink{URL: styleGuidePath, Label: ui.StyleGuideAll}
	}
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "content", pageData{Title: title, Content: c})
}

// ---------- links by category id ----------

// Some of Tezenis's own links name a category by its id
// (/es/search/?cgid=Tezenis_Women_Knitwear_Sweatshirts), and Tezenis
// redirects them, in one or two steps, to the category's page. An id
// that names no category is not redirected: Tezenis lists its whole
// catalogue instead (measured Dec 2026 with a made-up id, and with
// Tezenis_Kids_Girls_Knitwear, which its style guide links). velato
// follows the redirects without reading the pages on the way and sends
// the visitor to its own page of that category, or says it does not
// exist.

var cgidValue = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

// cgidLink is velato's address for one of those links, or "".
func cgidLink(u *url.URL) string {
	q := u.Query()
	if u.Path != searchPath || len(q) != 1 || len(q["cgid"]) != 1 || !cgidValue.MatchString(q.Get("cgid")) {
		return ""
	}
	return searchPath + "?cgid=" + q.Get("cgid")
}

// byCategoryID answers /es/search/?cgid=<id>.
func byCategoryID(w http.ResponseWriter, r *http.Request) {
	raw := cgidLink(r.URL)
	if raw == "" {
		renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
		return
	}
	if !allow(w, r, pageLimit) {
		return
	}
	ctx := withoutRedirects(r.Context())
	for range maxRedirects {
		res, err := tezenis.fetch(ctx, raw)
		if err != nil {
			fetchPageError(w, err)
			return
		}
		switch res.Status {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
			http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		case http.StatusOK, http.StatusNotFound:
			renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
			return
		default:
			log.Printf("category id answered %d", res.Status)
			renderError(w, http.StatusBadGateway, ui.UpstreamErrorTitle, ui.UpstreamErrorMessage)
			return
		}
		next, err := url.Parse(html.UnescapeString(res.Header.Get("Location")))
		if err != nil || (next.Host != "" && next.Host != upstreamHost) {
			renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
			return
		}
		if categoryPath.MatchString(next.Path) && next.RawQuery == "" {
			if _, ok := classify(next.Path); ok {
				http.Redirect(w, r, next.Path, http.StatusFound)
				return
			}
		}
		if raw = cgidLink(next); raw == "" {
			renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
			return
		}
	}
	renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
}
