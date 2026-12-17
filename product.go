package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The product page. Its data comes from Tezenis's Product-Variation
// controller, which answers with about 6 KB of JSON for a product and
// colour (measured Dec 2026); velato never loads Tezenis's own product
// page.

// productRoute is a product page's path, as Tezenis's listings link it:
// /es/product/<slug>-<style>_color_<colour>.html.
var productRoute = regexp.MustCompile(`^/es/product/([a-z0-9_-]+)-([0-9A-Z]{4,16})_color_([0-9A-Z]{1,8})\.html$`)

// The parts of Product-Variation's answer velato uses.
type pvAnswer struct {
	Product pvProduct `json:"product"`
}

type pvProduct struct {
	ID          string `json:"id"`
	ProductName string `json:"productName"`
	Style       string `json:"style"`
	Price       struct {
		Sales *pvPrice `json:"sales"`
		List  *pvPrice `json:"list"`
	} `json:"price"`
	Images struct {
		Large []pvImage `json:"large"`
	} `json:"images"`
	VariationAttributes []pvAttribute `json:"variationAttributes"`
	LongDescription     string        `json:"longDescription"`
	Promotions          []struct {
		CalloutMsg string `json:"calloutMsg"`
		Enabled    bool   `json:"enabled"`
	} `json:"promotions"`
	Availability struct {
		Messages []string `json:"messages"`
	} `json:"availability"`
	PartTypes []struct {
		Type       string `json:"type"`
		Material   string `json:"material"`
		Percentage string `json:"percentage"`
	} `json:"partTypes"`
	New          bool   `json:"New"`
	ComingSoon   bool   `json:"comingSoon"`
	IsSoldout    bool   `json:"isSoldout"`
	CategoryName string `json:"categoryName"`
}

type pvPrice struct {
	Value float64 `json:"value"`
}

type pvImage struct {
	URL string `json:"url"`
}

type pvAttribute struct {
	AttributeID string    `json:"attributeId"`
	Values      []pvValue `json:"values"`
}

type pvValue struct {
	ID             string `json:"id"`
	DisplayValue   string `json:"displayValue"`
	Selectable     bool   `json:"selectable"`
	Selected       bool   `json:"selected"`
	IsLowStockSize bool   `json:"isLowStockSize"`
	IsComingSoon   bool   `json:"isComingSoon"`
	Images         struct {
		Swatch []pvImage `json:"swatch"`
	} `json:"images"`
}

// productPage is what the product template shows.
type productPage struct {
	Name         string
	Category     string
	Price        string
	ListPrice    string // only when Tezenis gives a higher list price
	Promo        string
	Availability string
	New          bool
	ComingSoon   bool
	Soldout      bool
	Images       []productImage
	Colors       []productColor
	Sizes        []productSize
	Description  string
	Composition  []compositionPart
	BuyURL       string
}

type productImage struct {
	Src    string
	Srcset string
}

type productColor struct {
	Label    string
	Path     string
	Swatch   string
	Selected bool
}

type productSize struct {
	Label      string
	Available  bool
	LowStock   bool
	ComingSoon bool
}

type compositionPart struct {
	Type      string
	Materials string
}

func product(w http.ResponseWriter, r *http.Request) {
	m := productRoute.FindStringSubmatch(r.URL.Path)
	if m == nil {
		renderError(w, http.StatusNotFound, ui.NotFoundTitle, ui.NotFoundMessage)
		return
	}
	slug, pid := m[1], m[2]+"_color_"+m[3]
	if !allow(w, r, pageLimit) {
		return
	}

	res, err := tezenis.fetch(r.Context(), productVariationPath+"?pid="+pid)
	if err == nil && unknownProduct(kindJSON, res.Status, res.Header) {
		renderError(w, http.StatusNotFound, ui.ProductNotFoundTitle, ui.ProductNotFoundMessage)
		return
	}
	if err == nil && res.Status != http.StatusOK {
		log.Printf("product data answered %d", res.Status)
		health.fail(areaProduct, fmt.Sprintf("product data answered %d", res.Status))
		renderError(w, http.StatusBadGateway, ui.UpstreamErrorTitle, ui.UpstreamErrorMessage)
		return
	}
	if err != nil {
		// The same error pages as any other page.
		fetchPageError(w, err)
		return
	}

	var answer pvAnswer
	if err := json.Unmarshal(res.Body, &answer); err != nil || answer.Product.ID != pid || answer.Product.ProductName == "" {
		log.Printf("product data unreadable: %v", err)
		health.fail(areaProduct, "product data unreadable")
		renderError(w, http.StatusBadGateway, ui.ReadErrorTitle, ui.ReadErrorMessage)
		return
	}
	health.ok(areaProduct)
	health.ok(areaUpstream)
	page := buildProduct(answer.Product, slug)
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "product", pageData{Title: page.Name, Product: &page})
}

// buildProduct turns Tezenis's data into what the page shows. Tezenis
// text is always taken as text (#5).
func buildProduct(p pvProduct, slug string) productPage {
	page := productPage{
		Name:        strings.TrimSpace(p.ProductName),
		Category:    strings.TrimSpace(p.CategoryName),
		New:         p.New,
		ComingSoon:  p.ComingSoon,
		Soldout:     p.IsSoldout,
		Description: plainText(p.LongDescription),
		BuyURL:      "https://" + upstreamHost + "/es/product/" + slug + "-" + p.ID + ".html",
	}
	if s := p.Price.Sales; s != nil {
		page.Price = formatPrice(strconv.FormatFloat(s.Value, 'f', -1, 64))
		if l := p.Price.List; l != nil && l.Value > s.Value {
			page.ListPrice = formatPrice(strconv.FormatFloat(l.Value, 'f', -1, 64))
		}
	}
	for _, pr := range p.Promotions {
		if pr.Enabled && strings.TrimSpace(pr.CalloutMsg) != "" {
			page.Promo = plainText(pr.CalloutMsg)
			break
		}
	}
	if len(p.Availability.Messages) > 0 {
		page.Availability = plainText(p.Availability.Messages[0])
	}
	for _, img := range p.Images.Large {
		if src := localImage(img.URL, "600"); src != "" {
			page.Images = append(page.Images, productImage{
				Src:    src,
				Srcset: src + " 600w, " + localImage(img.URL, "800") + " 800w, " + localImage(img.URL, "1200") + " 1200w",
			})
		}
	}
	for _, a := range p.VariationAttributes {
		for _, v := range a.Values {
			switch a.AttributeID {
			case "color":
				// Colours that cannot be chosen are left out, as on the
				// listing ("11 Colores" for 12 values, one not selectable).
				if !v.Selectable && !v.Selected {
					continue
				}
				c := productColor{Label: strings.TrimSpace(v.DisplayValue), Selected: v.Selected,
					Path: "/es/product/" + slug + "-" + p.Style + "_color_" + v.ID + ".html"}
				if !productRoute.MatchString(c.Path) {
					continue
				}
				if len(v.Images.Swatch) > 0 {
					c.Swatch = localImage(v.Images.Swatch[0].URL, swatchWidth)
				}
				page.Colors = append(page.Colors, c)
			case "size":
				page.Sizes = append(page.Sizes, productSize{Label: strings.TrimSpace(v.DisplayValue),
					Available: v.Selectable, LowStock: v.IsLowStockSize, ComingSoon: v.IsComingSoon})
			}
		}
	}
	// Composition comes by part and material; parts are grouped:
	// "Encaje principal: 85 % Poliamídica, 15 % Elastano".
	for _, pt := range p.PartTypes {
		item := strings.TrimSpace(pt.Percentage) + " % " + strings.TrimSpace(pt.Material)
		if n := len(page.Composition); n > 0 && page.Composition[n-1].Type == pt.Type {
			page.Composition[n-1].Materials += ", " + item
			continue
		}
		page.Composition = append(page.Composition, compositionPart{Type: strings.TrimSpace(pt.Type), Materials: item})
	}
	return page
}
