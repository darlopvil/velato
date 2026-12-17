package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

// uiText holds every piece of velato's own interface text, so another
// market only needs another set (#15). Text coming from Tezenis is shown as
// it comes.
type uiText struct {
	Lang              string
	SkipToContent     string
	SearchLabel       string
	SearchPlaceholder string
	SearchButton      string
	About             string
	NotFoundTitle     string
	NotFoundMessage   string
	NotAffiliated     string
	ServerError       string
	SourceCode        string
	TooManyTitle      string
	// TooManyMessage takes the seconds to wait.
	TooManyMessage string
	PausedTitle    string
	// PausedMessage takes the minutes to wait.
	PausedMessage        string
	UpstreamErrorTitle   string
	UpstreamErrorMessage string
	ReadErrorTitle       string
	ReadErrorMessage     string
	SeeAll               string
	BadRequestTitle      string
	BadRequestMessage    string
	CrumbsLabel          string
	// ProductsCountFormat takes the number of products.
	ProductsCountFormat    string
	SortTitle              string
	SortButton             string
	SortLabels             map[string]string
	NewLabel               string
	NoProducts             string
	FiltersTitle           string
	SizeGuideTitle         string
	StyleGuideTitle        string
	StyleGuideAll          string
	SizeGuideSections      string
	HowToMeasure           string
	SizeGuideNote          string
	CalcTitle              string
	CalcUnderbust          string
	CalcBust               string
	CalcButton             string
	CalcResult             string
	CalcShop               string
	CalcEmpty              string
	CalcNumber             string
	CalcRange              string
	CalcPrivacy            string
	GuidesLabel            string
	Guides                 []navLink
	DenierUnit             string
	ContentNote            string
	ClearFilters           string
	PagesLabel             string
	Previous               string
	Next                   string
	ProductNotFoundTitle   string
	ProductNotFoundMessage string
	ColorsTitle            string
	SizesTitle             string
	SizeUnavailable        string
	SizeLowStock           string
	SizeComingSoon         string
	ComingSoonLabel        string
	SoldoutLabel           string
	DescriptionTitle       string
	CompositionTitle       string
	BuyOnTezenis           string
	BuyNote                string
	SearchTitleFormat      string
	NoResultsFormat        string
	AboutSections          []aboutSection
}

func (t uiText) tooManyMessage(secs int) string {
	return fmt.Sprintf(t.TooManyMessage, secs)
}

// ProductsCount is exported so templates can call it.
func (t uiText) ProductsCount(n int) string {
	return fmt.Sprintf(t.ProductsCountFormat, n)
}

func (t uiText) searchTitle(q string) string {
	return fmt.Sprintf(t.SearchTitleFormat, q)
}

// NoResults is exported so templates can call it.
func (t uiText) NoResults(q string) string {
	return fmt.Sprintf(t.NoResultsFormat, q)
}

func (t uiText) pausedMessage(mins int) string {
	return fmt.Sprintf(t.PausedMessage, max(mins, 1))
}

// aboutSection is one block of the /about page: a heading, a list if it
// has one, then its paragraphs.
type aboutSection struct {
	Title      string
	Items      []string
	Paragraphs []string
}

// pageData is what every template receives. Each new page adds its own
// fields here.
type pageData struct {
	Title   string
	Message string
	// Query is the search, to keep it in the search box.
	Query string
	// Menu is the category tree, on pages that show it.
	Menu []*menuNode
	// Category is a category page's listing.
	Category *categoryPage
	// Product is a product page.
	Product *productPage
	// Guide is the size guide, by tab, and Calc its bra size calculator.
	Guide []guideTab
	Calc  *braCalc
	// Content is a guide of Tezenis's (tights, bras).
	Content *contentPage
}

var templateFuncs = template.FuncMap{
	"ui": func() uiText { return ui },
}

// Each page is parsed into its own set together with the base template,
// because every page defines the same "content" block.
func loadTemplate(page string) *template.Template {
	files := []string{"templates/base.html", "templates/menu.html", "templates/" + page + ".html"}
	return template.Must(template.New("base.html").Funcs(templateFuncs).ParseFS(templatesFS, files...))
}

var templates = map[string]*template.Template{
	"home":      loadTemplate("home"),
	"category":  loadTemplate("category"),
	"product":   loadTemplate("product"),
	"about":     loadTemplate("about"),
	"sizeguide": loadTemplate("sizeguide"),
	"content":   loadTemplate("content"),
	"error":     loadTemplate("error"),
}

// render executes the template into a buffer before writing anything, so a
// failure halfway through the page becomes a clean 500 instead of half a
// page served with a 200.
func render(w http.ResponseWriter, status int, page string, data pageData) {
	var buf bytes.Buffer
	if err := templates[page].ExecuteTemplate(&buf, "base.html", data); err != nil {
		log.Printf("error rendering %s: %v", page, err)
		http.Error(w, ui.ServerError, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// navLink is a link of the header's row of guides.
type navLink struct {
	Label string
	Path  string
}
