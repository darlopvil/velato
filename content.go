package main

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Tezenis's own content pages: guides linked from the menu like any
// category, but without products to list (measured Dec 2026). Each is
// built its own way, so each has its own reader; both give a
// contentPage, which velato shows as plain sections of cards, without
// JavaScript, with their pictures through velato and their links to
// velato's pages. Videos are left out (#14's notes: the CDN that holds
// them fails for most), and so are the pages' own scripts.
//
//   - /es/la_guia_de_medias/ (tzg-...): sections in <section
//     class="tzg-..."> elements. Its scale of deniers is drawn by its
//     script from a JSON block (tzg-tights-data), read here as data.
//   - /es/guia_de_sujetadores/ (area01 to area06): a header with a video
//     and its poster, and areas of cards; the four "effect" cards show
//     pictures that a style rule swaps in (content: url(...)), and the
//     models carry the filters they belong to as classes. Its last area
//     links the guides of sizes and style, which velato's header links.

type contentPage struct {
	Title    string
	Intro    string
	Image    string
	Sections []contentSection
}

type contentSection struct {
	Eyebrow string
	Title   string
	Lead    string
	Link    *contentLink
	Cards   []contentCard
}

type contentLink struct {
	URL   string
	Label string
}

type contentCard struct {
	URL     string
	Image   string
	Number  string // the denier of a step of the scale
	Title   string
	Text    string
	Tip     string
	Tags    []string
	Items   []string
	CTA     string
	Product *contentLink // the step's sample product, with its price
	Price   string
}

// parseContentPage reads a content page velato knows, or returns nil.
func parseContentPage(page []byte) *contentPage {
	s := string(page)
	var c *contentPage
	switch {
	case strings.Contains(s, `<section class="tzg-`):
		c = parseTightsGuide(s)
	case strings.Contains(s, `newBraGuideLP`):
		c = parseBraGuide(s)
	}
	if c == nil || len(c.Sections) == 0 {
		return nil
	}
	if c.Title == "" {
		c.Title = pageTitle(s)
	}
	return c
}

var (
	pageTitleTag = regexp.MustCompile(`(?s)<title>\s*(.*?)\s*</title>`)
	firstH1      = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	anyHref      = regexp.MustCompile(`<a\s[^>]*\bhref="([^"]+)"`)
	anyImg       = regexp.MustCompile(`<img\s[^>]*\bsrc="\s*([^"]+?)\s*"`)
	anchorTag    = regexp.MustCompile(`(?s)(<a\s[^>]*>)(.*?)</a>`)
	productLink  = regexp.MustCompile(`^/es/product/([a-z0-9_-]+)-([0-9A-Z]{4,16})\.html$`)
)

// pageTitle is the page's own title without the shop's suffix ("Guía de
// sujetadores - Compra online en Tezenis").
func pageTitle(s string) string {
	m := pageTitleTag.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	t, _, _ := strings.Cut(plainText(m[1]), " - ")
	return strings.TrimSpace(t)
}

// text is an element's text on one line.
func text(s string) string {
	return oneLine(plainText(s))
}

// first returns the first group of re in s, as text.
func first(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return text(m[1])
	}
	return ""
}

// contentURL turns a link of a content page into velato's: a category
// (also by its id), a product, the size or style guide. Anything else
// (another market, "#") gets no link.
func contentURL(href string) string {
	u, err := url.Parse(html.UnescapeString(strings.TrimSpace(href)))
	if err != nil || (u.Host != "" && u.Host != upstreamHost) {
		return ""
	}
	p := u.Path
	switch {
	case p == sizeGuidePath:
		return p
	case styleGuidePages[p]:
		return p
	case p == searchPath:
		return cgidLink(u)
	case productRoute.MatchString(p):
		return p
	case productLink.MatchString(p):
		// Guides link a product by its style, with the colour in a
		// dwvar_<style>_Z_COL_TEZD parameter; velato's pages carry both.
		m := productLink.FindStringSubmatch(p)
		color := u.Query().Get("dwvar_" + m[2] + "_Z_COL_TEZD")
		if local := "/es/product/" + m[1] + "-" + m[2] + "_color_" + color + ".html"; productRoute.MatchString(local) {
			return local
		}
		return ""
	case categoryPath.MatchString(p):
		if _, ok := classify(p); ok {
			return p
		}
	}
	return ""
}

// contentImage is a picture of a content page as velato serves it.
func contentImage(src string) string {
	src = html.UnescapeString(src)
	if p := localLandingImage(src); p != "" {
		return p
	}
	return localImage(src, "600")
}

// ---------- the guide of tights ----------

var (
	tzgSection     = regexp.MustCompile(`(?s)<section\s[^>]*\bclass="(tzg-[a-z]+)"[^>]*>(.*?)</section>`)
	tzgEyebrow     = regexp.MustCompile(`(?s)class="tzg-eyebrow"[^>]*>(.*?)</p>`)
	tzgTitle       = regexp.MustCompile(`(?s)<h2 class="[^"]*\btzg-(?:module|promoline)(?:-|__)title\b[^"]*"[^>]*>(.*?)</h2>`)
	tzgLead        = regexp.MustCompile(`(?s)<p class="[^"]*\btzg-(?:module|promoline)(?:-|__)lead\b[^"]*"[^>]*>(.*?)</p>`)
	tzgButton      = regexp.MustCompile(`(?s)(<a\s[^>]*\bclass="tzg-btn[^"]*"[^>]*>)(.*?)</a>`)
	tzgTrendCard   = regexp.MustCompile(`(?s)(<a\s[^>]*\bclass="tzg-multicat__card[^"]*"[^>]*>)(.*?)</a>`)
	tzgTrendLabel  = regexp.MustCompile(`(?s)class="tzg-multicat__label"[^>]*>(.*?)</span>`)
	tzgPromoCard   = regexp.MustCompile(`(?s)(<a\s[^>]*\bclass="tzg-promo__card[^"]*"[^>]*>)(.*?)</a>`)
	tzgPromoTitle  = regexp.MustCompile(`(?s)class="tzg-promo__title"[^>]*>(.*?)</span>`)
	tzgPromoText   = regexp.MustCompile(`(?s)class="tzg-promo__text"[^>]*>(.*?)</span>`)
	tzgTipTitle    = regexp.MustCompile(`(?s)class="tzg-tips__title"[^>]*>(.*?)</h3>`)
	tzgTipText     = regexp.MustCompile(`(?s)class="tzg-tips__text"[^>]*>(.*?)</p>`)
	tzgTipRule     = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	tzgData        = regexp.MustCompile(`(?s)<script type="application/json"\s+id="tzg-tights-data">(.*?)</script>`)
	tzgCutout      = regexp.MustCompile(`'([0-9A-Za-z_-]{1,60}\.webp)':\s*'(https://www\.tezenis\.com/on/demandware\.static/[^']+\.webp)'`)
	tzgCatalogShot = regexp.MustCompile(`019-FI\.jpg`)
)

// tightsData is what the guide's script reads to draw its scale: one
// page per denier (and others, from the Italian shop, without one).
type tightsData struct {
	Pages []struct {
		Denier    json.RawMessage `json:"denier"`
		URL       string          `json:"url"`
		LinkLabel string          `json:"linkLabel"`
		Prefooter struct {
			Title string `json:"title"`
			Intro string `json:"intro"`
		} `json:"prefooter"`
		Samples []tightsSample `json:"sampleProducts"`
	} `json:"pages"`
}

type tightsSample struct {
	Image      string `json:"image"`
	Name       string `json:"name"`
	PriceLabel string `json:"priceLabel"`
	URL        string `json:"url"`
}

func parseTightsGuide(s string) *contentPage {
	c := &contentPage{Title: first(firstH1, s)}
	for _, m := range tzgSection.FindAllStringSubmatch(s, -1) {
		kind, body := m[1], m[2]
		sec := contentSection{Eyebrow: first(tzgEyebrow, body), Title: first(tzgTitle, body), Lead: first(tzgLead, body)}
		switch kind {
		case "tzg-scrolly":
			sec.Cards = denierSteps(s)
		case "tzg-promoline":
			if b := tzgButton.FindStringSubmatch(body); b != nil {
				if u := contentURL(hrefOf(b[1])); u != "" {
					sec.Link = &contentLink{URL: u, Label: text(b[2])}
				}
			}
		case "tzg-multicat":
			for _, a := range tzgTrendCard.FindAllStringSubmatch(body, -1) {
				sec.Cards = append(sec.Cards, contentCard{URL: contentURL(hrefOf(a[1])), Image: imgOf(a[2]), Title: first(tzgTrendLabel, a[2])})
			}
			for _, a := range tzgPromoCard.FindAllStringSubmatch(body, -1) {
				sec.Cards = append(sec.Cards, contentCard{URL: contentURL(hrefOf(a[1])), Image: imgOf(a[2]), Title: first(tzgPromoTitle, a[2]), Text: first(tzgPromoText, a[2])})
			}
		case "tzg-tips":
			for _, item := range strings.Split(body, `class="tzg-tips__item"`)[1:] {
				card := contentCard{Title: first(tzgTipTitle, item), Text: first(tzgTipText, item)}
				for _, li := range tzgTipRule.FindAllStringSubmatch(item, -1) {
					card.Items = append(card.Items, text(li[1]))
				}
				if card.Title != "" {
					sec.Cards = append(sec.Cards, card)
				}
			}
		}
		if sec.Title != "" && (len(sec.Cards) > 0 || sec.Link != nil || sec.Lead != "") {
			c.Sections = append(c.Sections, sec)
		}
	}
	return c
}

// hrefOf is an element's href, wherever it sits among its attributes.
func hrefOf(tag string) string {
	if m := anyHref.FindStringSubmatch(tag); m != nil {
		return m[1]
	}
	return ""
}

// ctaOf is the text of the last link of s that leads to a page of
// velato's: a card's button, never a link elsewhere ("#", a video).
func ctaOf(s string) string {
	links := anchorTag.FindAllStringSubmatch(s, -1)
	for i := len(links) - 1; i >= 0; i-- {
		if t := text(links[i][2]); t != "" && contentURL(hrefOf(links[i][1])) != "" {
			return t
		}
	}
	return ""
}

func imgOf(s string) string {
	if m := anyImg.FindStringSubmatch(s); m != nil {
		return contentImage(m[1])
	}
	return ""
}

// denierSteps are the steps of the scale, as the guide's script draws
// them: each page with a denier, its number, title, intro and link, and
// one sample: a photo (the script's cut-out if it has one), the
// product's name, price and link.
func denierSteps(s string) []contentCard {
	m := tzgData.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	var data tightsData
	if err := json.Unmarshal([]byte(m[1]), &data); err != nil {
		return nil
	}
	cutouts := map[string]string{}
	for _, c := range tzgCutout.FindAllStringSubmatch(s, -1) {
		cutouts[c[1]] = c[2]
	}
	var steps []contentCard
	for _, p := range data.Pages {
		n, err := strconv.Atoi(strings.TrimSpace(string(p.Denier)))
		if err != nil || n <= 0 {
			continue
		}
		card := contentCard{
			Number: strconv.Itoa(n),
			Title:  text(p.Prefooter.Title),
			Text:   text(p.Prefooter.Intro),
			URL:    contentURL(p.URL),
			CTA:    text(p.LinkLabel),
		}
		var shot *tightsSample
		for i := range p.Samples {
			if p.Samples[i].Image == "" {
				continue
			}
			if shot == nil || (tzgCatalogShot.MatchString(p.Samples[i].Image) && !tzgCatalogShot.MatchString(shot.Image)) {
				shot = &p.Samples[i]
			}
		}
		if shot != nil {
			file := shot.Image
			if i := strings.IndexAny(file, "?#"); i >= 0 {
				file = file[:i]
			}
			file = strings.TrimSuffix(file[strings.LastIndex(file, "/")+1:], ".jpg") + ".webp"
			if cut, ok := cutouts[file]; ok {
				card.Image = contentImage(cut)
			}
			if card.Image == "" {
				card.Image = contentImage(shot.Image)
			}
			if u := contentURL(shot.URL); u != "" && shot.Name != "" {
				card.Product = &contentLink{URL: u, Label: text(shot.Name)}
				card.Price = text(shot.PriceLabel)
			}
		}
		steps = append(steps, card)
	}
	return steps
}

// ---------- the guide of bras ----------

var (
	braIntro      = regexp.MustCompile(`(?s)<div class="bottomCopy">\s*<p>(.*?)</p>`)
	braPoster     = regexp.MustCompile(`\bposter="([^"]+)"`)
	braHeadline   = regexp.MustCompile(`(?s)class="artist-headline[^"]*"[^>]*>.*?<p[^>]*>(.*?)</p>`)
	braEffectCard = regexp.MustCompile(`class="artist-block[" ]`)
	braEffectImg  = regexp.MustCompile(`artist-block:nth-child\((\d)\) img\.img-responsive\s*\{\s*content:\s*url\("([^"]+)"\)`)
	braH4Class    = regexp.MustCompile(`(?s)<p[^>]*class="[^"]*\bh4\b[^"]*"[^>]*>(.*?)</p>`)
	braPClass     = regexp.MustCompile(`(?s)<p[^>]*class="[^"]*\bp\b[^"]*"[^>]*>(.*?)</p>`)
	braSlide      = regexp.MustCompile(`(?s)<div\s+class="swiper-slide">\s*<a\s[^>]*\bhref="([^"]+)"[^>]*>(.*?)</a>`)
	braGallery    = regexp.MustCompile(`(?s)<h5 class="galleryTitle">(.*?)</h5>`)
	braH3         = regexp.MustCompile(`(?s)<h3>(.*?)</h3>`)
	braH4         = regexp.MustCompile(`(?s)<h4>(.*?)</h4>`)
	braP          = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	braFilterName = regexp.MustCompile(`(?s)<a\s[^>]*\bdata-filter="([a-z]+)"[^>]*>(.*?)</a>`)
	braFilterBox  = regexp.MustCompile(`<div\s+class="filterBox\s+([a-z ]+)">`)
)

// braArea is the HTML of one area of the guide: from its opening
// element to the next area's.
func braArea(s, name, next string) string {
	i := strings.Index(s, `class="`+name)
	if i < 0 {
		return ""
	}
	j := strings.Index(s[i:], `class="`+next)
	if next == "" || j < 0 {
		j = min(len(s)-i, 20000)
	}
	return s[i : i+j]
}

func parseBraGuide(s string) *contentPage {
	head := braArea(s, "area01", "area02Swipe")
	c := &contentPage{Title: pageTitle(s), Intro: first(braIntro, head)}
	for _, p := range braPoster.FindAllStringSubmatch(head, -1) {
		if !strings.Contains(p[1], "_m_") {
			c.Image = contentImage(p[1])
			break
		}
	}

	// The effects: the pictures the style rule shows on a computer (the
	// first of each, without _m_), else the element's own.
	swapped := map[string]string{}
	for _, m := range braEffectImg.FindAllStringSubmatch(s, -1) {
		if _, seen := swapped[m[1]]; !seen && !strings.Contains(m[2], "_m_") {
			swapped[m[1]] = m[2]
		}
	}
	effects := contentSection{Title: first(braHeadline, head)}
	for i, block := range braEffectCard.Split(head, -1)[1:] {
		card := contentCard{Title: first(braH4Class, block), Text: first(braPClass, block)}
		if m := anyHref.FindStringSubmatch(block); m != nil {
			card.URL = contentURL(m[1])
		}
		if src, ok := swapped[strconv.Itoa(i+1)]; ok {
			card.Image = contentImage(src)
		}
		if card.Image == "" {
			card.Image = imgOf(block)
		}
		card.CTA = ctaOf(block)
		if card.Title != "" {
			effects.Cards = append(effects.Cards, card)
		}
	}
	c.addSection(effects)

	kinds := contentSection{}
	for _, m := range braSlide.FindAllStringSubmatch(braArea(s, "area02Swipe", "area03"), -1) {
		kinds.Cards = append(kinds.Cards, contentCard{URL: contentURL(m[1]), Image: imgOf(m[2]), Title: first(braGallery, m[2])})
	}
	c.addSection(kinds)

	// The models: Tezenis filters them with a script; velato writes each
	// one's filters under it instead.
	area := braArea(s, "area03", "area04")
	models := contentSection{Title: first(braH3, area)}
	names := map[string]string{}
	var order []string
	for _, m := range braFilterName.FindAllStringSubmatch(area, -1) {
		names[m[1]] = text(m[2])
		order = append(order, m[1])
	}
	boxes := braFilterBox.FindAllStringSubmatchIndex(area, -1)
	for i, b := range boxes {
		end := len(area)
		if i+1 < len(boxes) {
			end = boxes[i+1][0]
		}
		box := area[b[1]:end]
		card := contentCard{Image: imgOf(box), Title: first(braH4, box)}
		if m := anyHref.FindStringSubmatch(box); m != nil {
			card.URL = contentURL(m[1])
		}
		classes := " " + area[b[2]:b[3]] + " "
		for _, f := range order {
			if strings.Contains(classes, " "+f+" ") {
				card.Tags = append(card.Tags, names[f])
			}
		}
		card.CTA = ctaOf(box)
		if card.Title != "" {
			models.Cards = append(models.Cards, card)
		}
	}
	c.addSection(models)

	area = braArea(s, "area04", "area05")
	fabrics := contentSection{Title: first(braH3, area)}
	for _, card := range strings.Split(area, `class="area04-card"`)[1:] {
		fabrics.Cards = append(fabrics.Cards, braCard(card))
	}
	c.addSection(fabrics)

	area = braArea(s, "area05", "area06")
	inspo := contentSection{Title: first(braH3, area)}
	for _, card := range strings.Split(area, `class="area05-card"`)[1:] {
		cc := braCard(card)
		if cc.Title == "" {
			if links := anchorTag.FindAllStringSubmatch(card, -1); len(links) > 0 {
				cc.Title = text(links[len(links)-1][2])
			}
			cc.CTA = ""
		}
		inspo.Cards = append(inspo.Cards, cc)
	}
	c.addSection(inspo)

	// Area 06 only links the guides of sizes and style, which velato's
	// header already links on every page.
	return c
}

// braCard reads a card of the fabrics or inspiration areas: a picture
// (the computer one, not the phone <source>), a title, a text and a link.
func braCard(s string) contentCard {
	card := contentCard{Image: imgOf(s), Title: first(braH4, s), Text: first(braP, s)}
	if m := anyHref.FindStringSubmatch(s); m != nil {
		card.URL = contentURL(m[1])
	}
	card.CTA = ctaOf(s)
	return card
}

func (c *contentPage) addSection(sec contentSection) {
	if len(sec.Cards) > 0 {
		c.Sections = append(c.Sections, sec)
	}
}
