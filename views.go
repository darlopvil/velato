package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

// uiText holds every piece of velato's own interface text, so another
// market only needs another set (#15). Text coming from Tezenis is shown as
// it comes.
type uiText struct {
	Lang              string
	Tagline           string
	SearchLabel       string
	SearchPlaceholder string
	SearchButton      string
	About             string
	AboutIntro        string
	NotFoundTitle     string
	NotFoundMessage   string
	NotAffiliated     string
	ServerError       string
}

// ui is the text for the only market served so far, /es/.
var ui = uiText{
	Lang:              "es",
	Tagline:           "Tezenis, ligero y sin rastreadores",
	SearchLabel:       "Buscar en Tezenis",
	SearchPlaceholder: "pijama, sujetador, calcetines…",
	SearchButton:      "Buscar",
	About:             "Acerca de",
	AboutIntro:        "velato es un frontend ligero y sin rastreadores para tezenis.com. Funciona sin JavaScript y tu navegador solo se conecta a velato.",
	NotFoundTitle:     "Página no encontrada",
	NotFoundMessage:   "Esta dirección no existe.",
	NotAffiliated:     "velato no tiene relación con Tezenis ni con Calzedonia.",
	ServerError:       "Error interno",
}

// pageData is what every template receives. Each new page adds its own
// fields here.
type pageData struct {
	Title   string
	Message string
	// Home hides the header search box on the home page, which has its
	// own big one.
	Home bool
}

var templateFuncs = template.FuncMap{
	"ui": func() uiText { return ui },
}

// Each page is parsed into its own set together with the base template,
// because every page defines the same "content" block.
func loadTemplate(page string) *template.Template {
	files := []string{"templates/base.html", "templates/" + page + ".html"}
	return template.Must(template.New("base.html").Funcs(templateFuncs).ParseFS(templatesFS, files...))
}

var templates = map[string]*template.Template{
	"home":  loadTemplate("home"),
	"about": loadTemplate("about"),
	"error": loadTemplate("error"),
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
