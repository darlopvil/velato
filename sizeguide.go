package main

import (
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// The size guide (#14): one page for the whole shop, linked from the menu
// and from every product (measured Dec 2026). Tezenis's page weighs 833 KB
// and switches between Mujer, Hombre and Niños with JavaScript, but all
// three come complete in the HTML:
//
//   - <ul class="tabs js-tab-selector"> names them (data-target="tab-1"
//     ...), and each one's content starts at an element carrying that same
//     name ("tab-1") in another attribute.
//   - Each garment is a size-block titled by an <h4 class=
//     "size-block-header-title">, with the steps to measure oneself
//     (<p class="h6"> and its <p class="cnt-text">) and its tables
//     (class guide-type__table).
//   - The tables are text. Only the bra and bikini top ones join cells
//     (colspan, two in all; no rowspan). One of the Medias tables is
//     empty.
//   - The bra section also has a JavaScript calculator and the steps come
//     with illustrations; velato shows neither: the bra table gives the
//     same answer, and the steps are text.
//
// The page also carries two tables of the privacy policy, which are not
// guide-type__table and are left out.
const sizeGuidePath = "/es/size-guide.html"

type guideTab struct {
	ID     string
	Label  string
	Blocks []guideBlock
}

type guideBlock struct {
	ID     string
	Title  string
	Steps  []guideStep
	Tables [][][]guideCell
}

type guideStep struct {
	Title string
	Text  string
}

type guideCell struct {
	Text   string
	Header bool
	Span   int
}

var (
	guideTabList   = regexp.MustCompile(`(?s)<ul class="tabs js-tab-selector">(.*?)</ul>`)
	guideTabName   = regexp.MustCompile(`<li[^>]*\bdata-target="(tab-[0-9]+)"[^>]*>\s*([^<]*?)\s*</li>`)
	guideTabStart  = regexp.MustCompile(`\s([\w-]+)="(tab-[0-9]+)"`)
	guideBlockHead = regexp.MustCompile(`<h4 class="size-block-header-title">\s*([^<]*?)\s*</h4>`)
	guideStepPair  = regexp.MustCompile(`(?s)<p class="h6">\s*(.*?)\s*</p>\s*<p class="cnt-text">\s*(.*?)\s*</p>`)
	guideTable     = regexp.MustCompile(`(?s)<table[^>]*\bguide-type__table\b[^>]*>(.*?)</table>`)
	guideRow       = regexp.MustCompile(`(?s)<tr\b[^>]*>(.*?)</tr>`)
	guideCellTag   = regexp.MustCompile(`(?s)<(t[hd])\b([^>]*)>(.*?)</t[hd]>`)
	guideColspan   = regexp.MustCompile(`\bcolspan="([0-9]{1,2})"`)
)

// maxGuideSpan is the widest joined cell velato draws: the bra table's
// "Busto (cm)" spans its six columns.
const maxGuideSpan = 12

func sizeGuide(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, pageLimit) {
		return
	}
	res, ok := fetchPage(w, r, sizeGuidePath)
	if !ok {
		return
	}
	tabs := parseSizeGuide(res.Body)
	if len(tabs) == 0 {
		log.Print("size guide: no table could be read")
		renderError(w, http.StatusBadGateway, ui.ReadErrorTitle, ui.ReadErrorMessage)
		return
	}
	w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	render(w, http.StatusOK, "sizeguide", pageData{Title: ui.SizeGuideTitle, Guide: tabs})
}

// parseSizeGuide reads the tabs of the guide with their garments; tabs
// and garments without any table are left out.
func parseSizeGuide(page []byte) []guideTab {
	s := string(page)
	list := guideTabList.FindStringSubmatch(s)
	if list == nil {
		return nil
	}
	end := strings.Index(s, list[0]) + len(list[0])

	// Where each tab's content starts: the first element after the list
	// that carries its name in an attribute other than data-target.
	type span struct {
		tab   guideTab
		start int
	}
	var spans []span
	for _, n := range guideTabName.FindAllStringSubmatch(list[1], -1) {
		label := plainText(n[2])
		for _, m := range guideTabStart.FindAllStringSubmatchIndex(s[end:], -1) {
			if s[end+m[2]:end+m[3]] != "data-target" && s[end+m[4]:end+m[5]] == n[1] {
				spans = append(spans, span{guideTab{ID: slug(label), Label: label}, end + m[0]})
				break
			}
		}
	}

	var tabs []guideTab
	for _, sp := range spans {
		stop := len(s)
		for _, other := range spans {
			if other.start > sp.start && other.start < stop {
				stop = other.start
			}
		}
		tab := sp.tab
		tab.Blocks = parseGuideBlocks(s[sp.start:stop], tab.ID)
		if len(tab.Blocks) > 0 {
			tabs = append(tabs, tab)
		}
	}
	return tabs
}

func parseGuideBlocks(s, tabID string) []guideBlock {
	heads := guideBlockHead.FindAllStringSubmatchIndex(s, -1)
	var blocks []guideBlock
	for i, h := range heads {
		stop := len(s)
		if i+1 < len(heads) {
			stop = heads[i+1][0]
		}
		body := s[h[1]:stop]
		title := plainText(s[h[2]:h[3]])
		b := guideBlock{ID: tabID + "-" + slug(title), Title: title}
		for _, st := range guideStepPair.FindAllStringSubmatch(body, -1) {
			if t, x := plainText(st[1]), oneLine(plainText(st[2])); t != "" && x != "" {
				b.Steps = append(b.Steps, guideStep{t, x})
			}
		}
		for _, t := range guideTable.FindAllStringSubmatch(body, -1) {
			if rows := parseGuideTable(t[1]); len(rows) > 0 {
				b.Tables = append(b.Tables, rows)
			}
		}
		if len(b.Tables) > 0 {
			blocks = append(blocks, b)
		}
	}
	return blocks
}

func parseGuideTable(s string) [][]guideCell {
	var rows [][]guideCell
	for _, r := range guideRow.FindAllStringSubmatch(s, -1) {
		var row []guideCell
		for _, c := range guideCellTag.FindAllStringSubmatch(r[1], -1) {
			cell := guideCell{Text: oneLine(plainText(c[3])), Header: c[1] == "th", Span: 1}
			if m := guideColspan.FindStringSubmatch(c[2]); m != nil {
				if n, _ := strconv.Atoi(m[1]); n > 1 && n <= maxGuideSpan {
					cell.Span = n
				}
			}
			row = append(row, cell)
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}
	return rows
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// unaccent folds the accented letters of the market's language.
var unaccent = strings.NewReplacer("á", "a", "à", "a", "ä", "a", "é", "e", "è", "e", "ë", "e",
	"í", "i", "ì", "i", "ï", "i", "ó", "o", "ò", "o", "ö", "o", "ú", "u", "ù", "u", "ü", "u", "ñ", "n", "ç", "c")

// slug makes an anchor out of a label: "Calzoncillos/Bóxer" becomes
// "calzoncillos-boxer", "Niños" "ninos".
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range unaccent.Replace(strings.ToLower(s)) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		default:
			dash = true
		}
	}
	return b.String()
}