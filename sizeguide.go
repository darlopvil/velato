package main

import (
	"html"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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
//   - Most steps come with an illustration (a JPG of the content library,
//     right before the step), which velato serves (see landingImagePath).
//     The bra steps have videos on another host instead, which velato
//     leaves out: their text says the same.
//   - The bra section has a calculator (see braSize).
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
	// Calc is the bra size calculator, in the block that has it.
	Calc *braCalc
}

type guideStep struct {
	Title string
	Text  string
	Image string // velato path of its illustration, if any
}

type guideCell struct {
	Text   string
	Header bool
	Span   int
	Hit    bool // the size the calculator found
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
	guideImage     = regexp.MustCompile(`<img\s[^>]*\bsrc="\s*([^"\s]+)\s*"`)
	calcInput      = regexp.MustCompile(`<input class="value-1"`)
	calcShopLink   = regexp.MustCompile(`<a href="([^"]+)" class="[^"]*\bbutton-step-final-link\b`)
	calcStep       = regexp.MustCompile(`class="container-wrapper step-[0-9a-z]+[^"]*"`)
	calcStepVideo  = regexp.MustCompile(`<video\b[^>]*\bdata-mobile-video="([^"]+)"`)
	calcStepTitle  = regexp.MustCompile(`>\s*([1-9]\.\s[^<]{3,80}?)\s*<`)
	calcStepText   = regexp.MustCompile(`(?s)<p\b[^>]*>\s*([^<]{30,}?)\s*</p>`)
)

// maxGuideSpan is the widest joined cell velato draws: the bra table's
// "Busto (cm)" spans its six columns.
const maxGuideSpan = 12

// sizeGuide shows the guide (GET) and, with the two measurements of the
// bra calculator (POST), the size they give. The measurements come in the
// request's body, so they stay out of addresses, history and logs, and
// they never reach Tezenis: velato asks it for the guide alone.
func sizeGuide(w http.ResponseWriter, r *http.Request) {
	var underbust, bust string
	calculate := r.Method == http.MethodPost
	if calculate {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
		if err := r.ParseForm(); err != nil {
			renderError(w, http.StatusBadRequest, ui.BadRequestTitle, ui.BadRequestMessage)
			return
		}
		underbust, bust = r.PostForm.Get("underbust"), r.PostForm.Get("bust")
	}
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
	// The calculator goes at the top of the page, where the header's link
	// lands, rather than inside the bra section.
	var calc *braCalc
	for i := range tabs {
		for j := range tabs[i].Blocks {
			if b := &tabs[i].Blocks[j]; b.Calc != nil && len(b.Tables) > 0 && calc == nil {
				calc = b.Calc
				if calculate {
					calc.run(b.Tables[0], underbust, bust)
				}
			}
		}
	}
	if calculate {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", browserCacheControl(res.Header, time.Now()))
	}
	render(w, http.StatusOK, "sizeguide", pageData{Title: ui.SizeGuideTitle, Guide: tabs, Calc: calc})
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
		// Each step's illustration is the last one between it and the step
		// before.
		after := 0
		for _, st := range guideStepPair.FindAllStringSubmatchIndex(body, -1) {
			step := guideStep{Title: plainText(body[st[2]:st[3]]), Text: oneLine(plainText(body[st[4]:st[5]]))}
			for _, im := range guideImage.FindAllStringSubmatch(body[after:st[0]], -1) {
				if local := localLandingImage(im[1]); local != "" {
					step.Image = local
				}
			}
			after = st[1]
			if step.Title != "" && step.Text != "" {
				b.Steps = append(b.Steps, step)
			}
		}
		if calcInput.MatchString(body) {
			b.Calc = &braCalc{Videos: calcVideos(body)}
			if m := calcShopLink.FindStringSubmatch(body); m != nil {
				if p := strings.TrimPrefix(m[1], "https://"+upstreamHost); categoryPath.MatchString(p) {
					b.Calc.shop = p
				}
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

// braCalc is the bra size calculator, worked out the way Tezenis's own
// (measured Dec 2026 in TZN_20221215_Size_guide_restyle_04_EU_2.js, read,
// not copied): two measurements in cm, the under-bust one between 68 and
// 92 and the bust one between 78 and 108; each picks the first row or
// column whose upper bound is not below it (72.5 falls in 73-77); an
// empty cell, like a measurement out of range, has no size. Its answer
// links to the bras with that size as a filter (prefn1=size&prefv1=85C),
// as Tezenis's does. velato also takes a decimal comma ("75,5"), which
// Tezenis's script turns down as not a number, and reads the bounds and
// sizes from the guide's own table, which today has the script's values,
// so what the table shows and what the calculator says never differ.
type braCalc struct {
	Videos    []calcVideo
	Underbust string
	Bust      string
	Size      string
	ShopURL   string
	Error     string
	shop      string // the bras' category, from the guide's own link
}

// calcVideo is the video of one of the calculator's steps, with the
// step's title and text.
type calcVideo struct {
	Src   string
	Title string
	Text  string
}

// calcVideos reads the calculator's steps (measured Dec 2026): each is a
// container-wrapper step-N with its video first, then its title ("1. Mide
// el contorno bajo pecho") and text. The last step repeats the third
// one's video and is left out with it. Only the phone versions, the ones
// that play (see videoHost).
func calcVideos(s string) []calcVideo {
	marks := calcStep.FindAllStringIndex(s, -1)
	seen := map[string]bool{}
	var out []calcVideo
	for i, m := range marks {
		end := len(s)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		step := s[m[1]:end]
		v := calcStepVideo.FindStringSubmatch(step)
		if v == nil {
			continue
		}
		src := localVideo(html.UnescapeString(v[1]))
		if src == "" || seen[src] {
			continue
		}
		seen[src] = true
		cv := calcVideo{Src: src}
		if t := calcStepTitle.FindStringSubmatchIndex(step); t != nil {
			cv.Title = oneLine(plainText(step[t[2]:t[3]]))
			if x := calcStepText.FindStringSubmatch(step[t[1]:]); x != nil {
				cv.Text = oneLine(plainText(x[1]))
			}
		}
		out = append(out, cv)
	}
	return out
}

var guideRange = regexp.MustCompile(`^([0-9]{1,3})\s*-\s*([0-9]{1,3})$`)

// maxMeasureRunes fits "103,25" and little else.
const maxMeasureRunes = 8

func (c *braCalc) run(table [][]guideCell, underbust, bust string) {
	c.Underbust, c.Bust = strings.TrimSpace(underbust), strings.TrimSpace(bust)
	if c.Underbust == "" || c.Bust == "" {
		c.Error = ui.CalcEmpty
		return
	}
	u, okU := measure(c.Underbust)
	b, okB := measure(c.Bust)
	if !okU || !okB {
		c.Error = ui.CalcNumber
		return
	}
	row, col, ok := braSize(table, u, b)
	if !ok {
		c.Error = ui.CalcRange
		return
	}
	table[row][col].Hit = true
	c.Size = table[row][col].Text
	if c.shop != "" {
		c.ShopURL = listingURL(c.shop, "", []filter{{Attr: "size", Values: []string{c.Size}}}, "", 0)
	}
}

// measure reads a measurement in cm, with a decimal point or comma.
func measure(s string) (float64, bool) {
	if utf8.RuneCountInString(s) > maxMeasureRunes {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return v, err == nil && v > 0 && v < 1000
}

// braSize finds the cell of the bra table for two measurements. The table
// has a row of bust ranges (the columns) and, below it, rows that start
// with an under-bust range.
func braSize(table [][]guideCell, underbust, bust float64) (row, col int, ok bool) {
	type bound struct {
		index    int
		low, top float64
	}
	parse := func(c guideCell) (float64, float64, bool) {
		m := guideRange.FindStringSubmatch(strings.TrimSpace(c.Text))
		if m == nil {
			return 0, 0, false
		}
		lo, _ := strconv.Atoi(m[1])
		hi, _ := strconv.Atoi(m[2])
		return float64(lo), float64(hi), lo <= hi
	}
	pick := func(bounds []bound, v float64) (int, bool) {
		if len(bounds) == 0 || v < bounds[0].low || v > bounds[len(bounds)-1].top {
			return 0, false
		}
		for _, b := range bounds {
			if v <= b.top {
				return b.index, true
			}
		}
		return 0, false
	}

	var cols, rows []bound
	head := -1
	for i, r := range table {
		var found []bound
		for j, c := range r {
			if lo, hi, ok := parse(c); ok && !c.Header {
				found = append(found, bound{j, lo, hi})
			}
		}
		if len(found) >= 2 {
			cols, head = found, i
			break
		}
	}
	if head < 0 {
		return 0, 0, false
	}
	for i := head + 1; i < len(table); i++ {
		if len(table[i]) > 0 && table[i][0].Header {
			if lo, hi, ok := parse(table[i][0]); ok {
				rows = append(rows, bound{i, lo, hi})
			}
		}
	}
	col, okC := pick(cols, bust)
	row, okR := pick(rows, underbust)
	if !okC || !okR || col >= len(table[row]) || table[row][col].Text == "" {
		return 0, 0, false
	}
	return row, col, true
}
