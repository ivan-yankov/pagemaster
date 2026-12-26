package cli

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 027: page size, margins, headers, footers, page numbering and
// page breaks (doc 06).

// headerFooter returns layout.yml with a header and a footer. A text that is not
// given is empty. The header is also on the first page, unless header has another
// first_page; with "" the key is left out.
func headerFooter(header, footer map[string]string) string {
	var b strings.Builder
	b.WriteString("layout:\n")
	write := func(name string, defaults, values map[string]string) {
		all := map[string]string{"left": "", "center": "", "right": ""}
		for _, m := range []map[string]string{defaults, values} {
			for key, v := range m {
				all[key] = v
			}
		}
		if all["first_page"] == "" {
			delete(all, "first_page")
		}
		data, err := json.Marshal(all) // JSON is also YAML
		if err != nil {
			panic(err)
		}
		b.WriteString("  " + name + ": " + string(data) + "\n")
	}
	write("header", map[string]string{"first_page": "same"}, header)
	write("footer", nil, footer)
	return b.String()
}

// printedPage is the text of a page. The header is above the text area, the footer
// below it. Lines are separated by "\n", words by one space.
type printedPage struct {
	width, height        float64
	header, body, footer string
	lines                []pdfLine
}

var bboxPage = regexp.MustCompile(`<page width="([0-9.]+)" height="([0-9.]+)">`)

// buildPages builds a project without messages and reads its PDF. top and bottom
// are the margins in pt.
func buildPages(t *testing.T, dir string, top, bottom float64) []printedPage {
	t.Helper()
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	pdf := filepath.Join(dir, "build", "document.pdf")
	text := pdfPages(t, pdf)
	out, err := exec.Command("pdftotext", "-bbox", "-enc", "UTF-8", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	sizes := bboxPage.FindAllStringSubmatch(string(out), -1)
	if len(sizes) != len(text) {
		t.Fatalf("%d page sizes for %d pages", len(sizes), len(text))
	}
	const tolerance = 2 // pt; pdftotext uses the descent of the font, not the text edges
	pages := make([]printedPage, len(text))
	for i := range pages {
		p := &pages[i]
		p.width, _ = strconv.ParseFloat(sizes[i][1], 64)
		p.height, _ = strconv.ParseFloat(sizes[i][2], 64)
		p.lines = text[i]
		for _, l := range text[i] {
			part := &p.body
			switch {
			case l[0].bottom < top+tolerance:
				part = &p.header
			case l[0].bottom > p.height-bottom+tolerance:
				part = &p.footer
			}
			if *part != "" {
				*part += "\n"
			}
			*part += lineText(l)
		}
	}
	return pages
}

// a4Pages is buildPages for the default margins of 25mm.
func a4Pages(t *testing.T, dir string) []printedPage {
	t.Helper()
	return buildPages(t, dir, pageTop, pageTop)
}

// wantPages compares one part of every page.
func wantPages(t *testing.T, what string, pages []printedPage, part func(printedPage) string, want ...string) {
	t.Helper()
	var got []string
	for _, p := range pages {
		got = append(got, part(p))
	}
	if len(got) != len(want) {
		t.Fatalf("%d pages with the %s %q, want %d: %q", len(got), what, got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("page %d: %s = %q, want %q", i+1, what, got[i], want[i])
		}
	}
}

func headerOf(p printedPage) string { return p.header }
func bodyOf(p printedPage) string   { return p.body }
func footerOf(p printedPage) string { return p.footer }

// Acceptance: named and custom page sizes, and the four margins. A wide image is as wide as the
// text area, and a high one is reduced to its height, so their edges are the
// margins. All names are tested in internal/config.
func TestIntegrationPageSizeAndMargins(t *testing.T) {
	realTypst(t)
	const mm = 72 / 25.4
	for _, tc := range []struct {
		name, layout                            string
		width, height, top, bottom, left, right float64
	}{
		{"default", "", 210 * mm, 297 * mm, 25 * mm, 25 * mm, 25 * mm, 25 * mm},
		{"a5", "page: a5\n", 148 * mm, 210 * mm, 25 * mm, 25 * mm, 25 * mm, 25 * mm},
		{"letter", "page: letter\nmargins: { left: 1in }\n", 612, 792, 25 * mm, 25 * mm, 72, 25 * mm},
		{"four different margins", "margins: { top: 10mm, bottom: 2cm, left: 1in, right: 40pt }\n",
			210 * mm, 297 * mm, 10 * mm, 20 * mm, 72, 40},
		{"custom size", "page: { width: 6in, height: 22.5cm }\nmargins: { top: 15mm, bottom: 22mm, left: 30mm, right: 12mm }\n",
			432, 225 * mm, 15 * mm, 22 * mm, 30 * mm, 12 * mm},
		{"wider than high, one margin", "page: { width: 297mm, height: 210mm }\nmargins: { left: 50mm }\n",
			297 * mm, 210 * mm, 25 * mm, 25 * mm, 50 * mm, 25 * mm},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, "![](wide.png){- width=100%}\n\n{pagebreak}\n\n![](high.png){- width=100%}\n",
				tc.layout+headerFooter(nil, nil), map[string]string{"wide.png": redPNG(t, 40, 10), "high.png": redPNG(t, 10, 40)})
			pages := buildPages(t, dir, tc.top, tc.bottom)
			if len(pages) != 2 {
				t.Fatalf("%d pages, want 2", len(pages))
			}
			for i, p := range pages {
				wantPt(t, fmt.Sprintf("width of page %d", i+1), p.width, tc.width)
				wantPt(t, fmt.Sprintf("height of page %d", i+1), p.height, tc.height)
			}
			images := renderedImages(t, dir)
			if len(images) != 2 || len(images[0]) != 1 || len(images[1]) != 1 {
				t.Fatalf("images by page: %v, want one on each of 2 pages", images)
			}
			wide, high := images[0][0], images[1][0]
			wantPixels(t, "left margin", wide.left, tc.left)
			wantPixels(t, "right margin", tc.width-wide.right, tc.right)
			wantPixels(t, "top margin", wide.top, tc.top)
			wantPixels(t, "top margin, high image", high.top, tc.top)
			wantPixels(t, "bottom margin", tc.height-high.bottom, tc.bottom)
		})
	}
}

// Page size and margins come only from the active layout: {pagebreak} and {pages}
// keep them, and an entry of page_layouts that is not selected has no effect.
// {layout name} itself is in TestINV_PAGE_1_Layouts.
func TestINV_PAGE_1(t *testing.T) {
	const layout = "page: { width: 400pt, height: 300pt }\nmargins: { top: 50pt, bottom: 60pt, left: 70pt, right: 80pt }\n"
	const src = "alfa\n\n{pagebreak}\n\nbravo\n\n{pages format=roman start=3}\n\ncharlie\n\n{pages format=arabic start=1}\n\ndelta\n"
	withEntry := layout + headerFooter(nil, nil) + "  page_layouts: { wide: { page: { width: 700pt }, margins: { left: 5pt, top: 5pt } } }\n"

	t.Run("body.typ", func(t *testing.T) {
		onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
		dir := elementProject(t, src, withEntry, nil)
		build(t, ExitOK, dir)
		body := readTree(t, filepath.Join(dir, "build"))["body.typ"]
		if m := regexp.MustCompile(`\b(?:width|height|margin|margins|paper|flipped)\s*:.*`).FindString(body); m != "" {
			t.Errorf("body.typ sets the page itself: %q", m)
		}
	})
	t.Run("PDF", func(t *testing.T) {
		realTypst(t)
		pages := buildPages(t, elementProject(t, src, withEntry, nil), 50, 60)
		wantPages(t, "text", pages, bodyOf, "alfa", "bravo", "charlie", "delta")
		for i, p := range pages {
			name := fmt.Sprintf(" of page %d", i+1)
			wantPt(t, "width"+name, p.width, 400)
			wantPt(t, "height"+name, p.height, 300)
			wantPt(t, "start of the text"+name, p.lines[0].from(), 70)
			wantPt(t, "first line"+name, p.lines[0][0].bottom, pages[0].lines[0][0].bottom)
		}
	})
}

// Acceptance: {pagebreak} starts a new page every time, also when the current page
// is empty. The text after it starts at the top of the page, without a gap.
func TestINV_PAGE_2(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, src string
		want      []string // the text of every page
	}{
		{"between paragraphs", "alfa\n\n{pagebreak}\n\nbravo\n", []string{"alfa", "bravo"}},
		{"no blank lines", "alfa\n{pagebreak}\nbravo\n", []string{"alfa", "bravo"}},
		{"on an empty page", "alfa\n\n{pagebreak}\n\n{pagebreak}\n\nbravo\n", []string{"alfa", "", "bravo"}},
		{"three times", "alfa\n\n{pagebreak}\n{pagebreak}\n{pagebreak}\n\nbravo\n", []string{"alfa", "", "", "bravo"}},
		{"at the start", "{pagebreak}\n\nalfa\n", []string{"", "alfa"}},
		{"at the end", "alfa\n\n{pagebreak}\n", []string{"alfa", ""}},
		{"after {pages}", "alfa\n\n{pages format=arabic start=5}\n\n{pagebreak}\n\nbravo\n", []string{"alfa", "", "bravo"}},
		{"{pages} at the start, then a break", "{pages format=arabic start=5}\n\n{pagebreak}\n\nalfa\n", []string{"", "alfa"}},
		{"before a heading", "alfa\n\n{pagebreak}\n\n# bravo {-}\n\ncharlie\n", []string{"alfa", "bravo\ncharlie"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pages := a4Pages(t, elementProject(t, tc.src, headerFooter(nil, nil), nil))
			wantPages(t, "text", pages, bodyOf, tc.want...)
		})
	}

	t.Run("no gap at the top", func(t *testing.T) {
		t.Parallel()
		dir := elementProject(t, "alfa\n\n{pagebreak}\n\nbravo\n\n{pagebreak}\n\n{pagebreak}\n\ncharlie\n", headerFooter(nil, nil), map[string]string{
			"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, spacing: { before_same: 30pt, after_same: 40pt } }\n",
		})
		pages := a4Pages(t, dir)
		wantPages(t, "text", pages, bodyOf, "alfa", "bravo", "", "charlie")
		for _, i := range []int{1, 3} {
			wantPt(t, fmt.Sprintf("first line of page %d", i+1), pages[i].lines[0][0].bottom, pages[0].lines[0][0].bottom)
		}
	})
}

// numberedCase is a document with {page} and {pages} on every page.
type numberedCase struct {
	name, src, numbering string   // numbering: the value of page_numbering
	want                 []string // text, page number and last number of the section, by page
}

func runNumberedCases(t *testing.T, cases []numberedCase, part func(text, page, last string) string, header, footer string) {
	t.Helper()
	realTypst(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := headerFooter(map[string]string{"right": header}, map[string]string{"center": footer}) +
				"  page_numbering: { " + tc.numbering + " }\n"
			pages := a4Pages(t, elementProject(t, tc.src, layout, nil))
			var texts, numbers []string
			for _, w := range tc.want {
				f := strings.Split(w, " ")
				texts, numbers = append(texts, f[0]), append(numbers, part(f[0], f[1], f[2]))
			}
			wantPages(t, "text", pages, bodyOf, texts...)
			wantPages(t, "header", pages, headerOf, numbers...)
			wantPages(t, "footer", pages, footerOf, numbers...)
		})
	}
}

// numberedCases: every {pages} starts a section. It uses an empty page, so there is
// no blank page at the start of the document or after {pagebreak}.
var numberedCases = []numberedCase{
	{"arabic from 1 by default", "alfa\n\n{pagebreak}\n\nbravo\n", "", []string{"alfa 1 2", "bravo 2 2"}},
	{"page_numbering", "alfa\n\n{pagebreak}\n\nbravo\n", "format: roman, start: 3", []string{"alfa III IV", "bravo IV IV"}},
	{"roman, then arabic with restart",
		"alfa\n\n{pages format=roman start=1}\n\nbravo\n\n{pagebreak}\n\ncharlie\n\n{pagebreak}\n\ndelta\n\n" +
			"{pages format=arabic start=1}\n\necho\n\n{pagebreak}\n\nfoxtrot\n", "",
		[]string{"alfa 1 1", "bravo I III", "charlie II III", "delta III III", "echo 1 2", "foxtrot 2 2"}},
	{"other starts", "alfa\n\n{pages format=roman start=9}\n\nbravo\n\n{pagebreak}\n\ncharlie\n\n{pages start=007 format=arabic}\n\ndelta\n\n{pagebreak}\n\necho\n",
		"start: 4", []string{"alfa 4 4", "bravo IX X", "charlie X X", "delta 7 8", "echo 8 8"}},
	{"the same format restarts", "alfa\n\n{pagebreak}\n\nbravo\n\n{pages format=arabic start=1}\n\ncharlie\n", "",
		[]string{"alfa 1 2", "bravo 2 2", "charlie 1 1"}},
	{"at the start of the document", "{pages format=roman start=2}\n\nalfa\n\n{pages format=arabic start=1}\n\nbravo\n", "",
		[]string{"alfa II II", "bravo 1 1"}},
	{"after {pagebreak}", "alfa\n\n{pagebreak}\n\n{pages format=roman start=1}\n\nbravo\n", "",
		[]string{"alfa 1 1", "bravo I I"}},
	{"after two {pagebreak}", "alfa\n\n{pagebreak}\n{pagebreak}\n{pages format=roman start=1}\n\nbravo\n", "",
		[]string{"alfa 1 2", " 2 2", "bravo I I"}},
	{"{pagebreak} after it", "alfa\n\n{pages format=roman start=1}\n\n{pagebreak}\n\nbravo\n", "",
		[]string{"alfa 1 1", " I II", "bravo II II"}},
	{"two in a row", "alfa\n\n{pages format=roman start=1}\n{pages format=arabic start=5}\n\nbravo\n", "",
		[]string{"alfa 1 1", "bravo 5 5"}},
	{"before a heading", "alfa\n\n{pages format=roman start=1}\n\n# bravo {-}\n", "", []string{"alfa 1 1", "bravo I I"}},
}

// Acceptance: roman, then arabic sections with restart. The first page of a section
// already has the new number and format, in the header and in the footer. Roman
// numbers are upper-case.
func TestINV_PAGE_3(t *testing.T) {
	runNumberedCases(t, numberedCases, func(_, page, _ string) string { return "N " + page }, "N {page}", "N {page}")
}

// {pages} is the number of the last page of the section, in the format of the
// section. Without sections and with start 1 it is the number of pages.
func TestIntegrationPageCount(t *testing.T) {
	runNumberedCases(t, numberedCases, func(_, page, last string) string { return page + " of " + last }, "{page} of {pages}", "{page} of {pages}")
}

// The table of contents shows the page numbers as {page} prints them on the page of
// the heading.
func TestIntegrationTOCSectionNumbers(t *testing.T) {
	realTypst(t)
	dir := tocProject(t, "en", "# Alfa {-}\n\n{pages format=roman start=4}\n\n# Bravo {-}\n\n{pagebreak}\n\n# Charlie {-}\n\n"+
		"{pages format=arabic start=1}\n\n# Delta {-}\n", map[string]string{
		"layout.yml": headerFooter(nil, map[string]string{"center": "{page}"}) + "  page_numbering: { start: 7 }\n  toc: { leader: none }\n",
	})
	pages := a4Pages(t, dir)
	wantPages(t, "footer", pages, footerOf, "7", "IV", "V", "1")
	toc, _, _ := strings.Cut(pages[0].body, "\n"+afterTOC)
	if want := "Contents\nAlfa 7\nBravo IV\nCharlie V\nDelta 1"; toc != want {
		t.Errorf("table of contents:\n%s\nwant:\n%s", toc, want)
	}
}

// Acceptance: first_page of the header and of the footer. It is the first page of
// the document, not of a section, whatever its number is. The text does not move.
func TestIntegrationFirstPageHeader(t *testing.T) {
	realTypst(t)
	const src = "alfa\n\n{pages format=roman start=1}\n\nbravo\n\n{pages format=arabic start=1}\n\ncharlie\n"
	for _, tc := range []struct {
		header, footer string // "": the default
		first          [2]string
	}{
		{"", "", [2]string{"", "F 5"}},
		{"none", "none", [2]string{"", ""}},
		{"none", "same", [2]string{"", "F 5"}},
		{"same", "none", [2]string{"H 5", ""}},
		{"same", "same", [2]string{"H 5", "F 5"}},
	} {
		t.Run("header "+tc.header+", footer "+tc.footer, func(t *testing.T) {
			t.Parallel()
			layout := headerFooter(map[string]string{"center": "H {page}", "first_page": tc.header},
				map[string]string{"center": "F {page}", "first_page": tc.footer}) + "  page_numbering: { start: 5 }\n"
			pages := a4Pages(t, elementProject(t, src, layout, nil))
			wantPages(t, "text", pages, bodyOf, "alfa", "bravo", "charlie")
			wantPages(t, "header", pages, headerOf, tc.first[0], "H I", "H 1")
			wantPages(t, "footer", pages, footerOf, tc.first[1], "F I", "F 1")
			alfa, bravo := findText(t, pages[0].lines, "alfa"), findText(t, pages[1].lines, "bravo")
			wantPt(t, "text of the first page", alfa[0].bottom, bravo[0].bottom)
		})
	}
}

// Base prints only the page number, in the centre of the footer.
func TestIntegrationBaseHeaderFooter(t *testing.T) {
	realTypst(t)
	pages := a4Pages(t, elementProject(t, "alfa\n\n{pagebreak}\n\nbravo\n", "", nil))
	wantPages(t, "text", pages, bodyOf, "alfa", "bravo")
	wantPages(t, "header", pages, headerOf, "", "")
	wantPages(t, "footer", pages, footerOf, "1", "2")
	for _, p := range pages {
		number := p.lines[len(p.lines)-1]
		wantPt(t, "middle of the page number", middleOf(number), (pageLeft+pageRight)/2)
	}
}

// left starts at the left margin, center is in the middle of the text area and
// right ends at the right margin, in the header and in the footer. The align of the
// style has no effect.
func TestIntegrationHeaderFooterPlaces(t *testing.T) {
	realTypst(t)
	for _, align := range []string{"left", "center", "right", "justify"} {
		t.Run("align "+align, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, "alfa\n", "margins: { left: 30mm, right: 50mm }\n"+headerFooter(
				map[string]string{"left": "HL", "center": "HC", "right": "HR"},
				map[string]string{"left": "FLL", "center": "FC", "right": "FR"}), map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n  header: { align: " + align + " }\n",
			})
			page := a4Pages(t, dir)[0]
			if page.header != "HL HC HR" || page.body != "alfa" || page.footer != "FLL FC FR" {
				t.Fatalf("header %q, text %q, footer %q; want three words on one line in the header and in the footer", page.header, page.body, page.footer)
			}
			const left, right = 30 / 25.4 * 72, (210 - 50) / 25.4 * 72
			for _, l := range []pdfLine{page.lines[0], page.lines[2]} {
				wantPt(t, "start of "+l[0].text, l[0].from, left)
				wantPt(t, "middle of "+l[1].text, (l[1].from+l[1].to)/2, (left+right)/2)
				wantPt(t, "end of "+l[2].text, l[2].to, right)
			}
		})
	}
}

// The width of a column depends only on which texts are configured: all of the width
// for one text, halves for left and right, thirds with center. The gap is 1em of the
// style of the header or footer. A long text wraps inside its column.
func TestIntegrationHeaderFooterColumns(t *testing.T) {
	realTypst(t)
	const size, step = 8, 20 // pt; a word is narrower than step
	width := pageRight - pageLeft
	half, third := (width-size)/2, (width-2*size)/3
	column := func(n int, w float64) [2]float64 {
		from := pageLeft + float64(n)*(w+size)
		return [2]float64{from, from + w}
	}
	const long = 90 // words; more than a line in every column
	for _, tc := range []struct {
		name    string
		slots   map[string]int // number of words by slot
		columns map[string][2]float64
	}{
		{"left", map[string]int{"left": long}, map[string][2]float64{"left": column(0, width)}},
		{"center", map[string]int{"center": long}, map[string][2]float64{"center": column(0, width)}},
		{"right", map[string]int{"right": long}, map[string][2]float64{"right": column(0, width)}},
		{"left and right", map[string]int{"left": long, "right": long},
			map[string][2]float64{"left": column(0, half), "right": column(1, half)}},
		{"left and a short right", map[string]int{"left": long, "right": 1},
			map[string][2]float64{"left": column(0, half), "right": column(1, half)}},
		// 0 words: a placeholder without a value, which is still configured.
		{"left and an unset right", map[string]int{"left": long, "right": 0}, map[string][2]float64{"left": column(0, half)}},
		{"left and center", map[string]int{"left": long, "center": long},
			map[string][2]float64{"left": column(0, third), "center": column(1, third)}},
		{"center and right", map[string]int{"center": long, "right": long},
			map[string][2]float64{"center": column(1, third), "right": column(2, third)}},
		{"all", map[string]int{"left": long, "center": long, "right": long},
			map[string][2]float64{"left": column(0, third), "center": column(1, third), "right": column(2, third)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			prefix := map[string]string{"left": "la", "center": "ce", "right": "ri"}
			texts := map[string]string{}
			for slot, n := range tc.slots {
				texts[slot] = strings.TrimSpace(strings.Repeat(prefix[slot]+" ", n))
				if n == 0 {
					texts[slot] = "{title}"
				}
			}
			dir := elementProject(t, "alfa\n", "margins: { top: 60mm, bottom: 60mm }\n"+headerFooter(texts, texts), map[string]string{
				"styles.yml": fmt.Sprintf("styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n  header: { font: { size: %dpt } }\n", size),
			})
			page := buildPages(t, dir, 60/25.4*72, 60/25.4*72)[0]
			if page.body != "alfa" {
				t.Fatalf("text = %q, want alfa", page.body)
			}
			for _, part := range []struct {
				name string
				in   func(bottom float64) bool
			}{
				{"header", func(bottom float64) bool { return bottom < 60/25.4*72 }},
				{"footer", func(bottom float64) bool { return bottom > page.height-60/25.4*72 }},
			} {
				for slot, col := range tc.columns {
					from, to, words := page.width, 0.0, 0
					lines := map[float64]pdfLine{}
					for _, l := range page.lines {
						for _, w := range l {
							if w.text == prefix[slot] && part.in(w.bottom) {
								from, to, words = min(from, w.from), max(to, w.to), words+1
								lines[w.bottom] = append(lines[w.bottom], w)
							}
						}
					}
					name := part.name + ", " + slot
					if words != tc.slots[slot] {
						t.Errorf("%s: %d words, want %d", name, words, tc.slots[slot])
						continue
					}
					if from < col[0]-0.1 || to > col[1]+0.1 {
						t.Errorf("%s: the text is from %.2fpt to %.2fpt, outside of its column from %.2fpt to %.2fpt", name, from, to, col[0], col[1])
					}
					if words == long && (len(lines) < 2 || to-from < col[1]-col[0]-step) {
						t.Errorf("%s: %d lines of up to %.2fpt, want some that fill the column of %.2fpt", name, len(lines), to-from, col[1]-col[0])
					}
					for _, l := range lines {
						switch slot {
						case "left":
							wantPt(t, name+", start of a line", l.from(), col[0])
						case "center":
							wantPt(t, name+", middle of a line", middleOf(l), (col[0]+col[1])/2)
						case "right":
							wantPt(t, name+", end of a line", l.to(), col[1])
						}
					}
				}
			}
		})
	}
}

// The header ends 30% of the top margin above the text area, whatever its height is,
// and the footer starts 30% of the bottom margin below it. All text has the same
// font and size, so the first line of the page, which starts at the top margin, shows
// where a line is in relation to its box.
func TestIntegrationHeaderFooterDistance(t *testing.T) {
	realTypst(t)
	const lineHeight = (0.858 + 0.238) * 10 // of Libertinus Serif (doc 04, Text edges)
	for _, tc := range []struct {
		name        string
		top, bottom float64 // margins in pt
		words       int
	}{
		{"one line", 100, 60, 1}, {"other margins", 50, 120, 1}, {"several lines", 150, 130, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			text := strings.TrimSpace(strings.Repeat("lorem ", tc.words))
			dir := elementProject(t, "alfa\n", fmt.Sprintf("margins: { top: %gpt, bottom: %gpt }\n", tc.top, tc.bottom)+
				headerFooter(map[string]string{"left": text}, map[string]string{"left": text}), map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n" +
					// The spacing of the style has no effect.
					"  header: { font: { size: 10pt }, spacing: { before_other: 7pt, after_other: 9pt } }\n",
			})
			page := buildPages(t, dir, tc.top, tc.bottom)[0]
			header := strings.Count(page.header, "\n") + 1
			if tc.words > 1 && header < 2 || len(page.lines) != 2*header+1 {
				t.Fatalf("header:\n%s\ntext:\n%s\nfooter:\n%s", page.header, page.body, page.footer)
			}
			below := page.lines[header][0].bottom - tc.top - lineHeight // of the box of a line to the end of its words
			wantPt(t, "end of the header", page.lines[header-1][0].bottom-below, 0.7*tc.top)
			wantPt(t, "start of the footer", page.lines[header+1][0].bottom-below-lineHeight, page.height-0.7*tc.bottom)
		})
	}
}

// The header and the footer have the styles that their style keys name. Each
// style has a colour of its own.
func TestIntegrationHeaderFooterStyles(t *testing.T) {
	realTypst(t)
	const styles = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n" +
		"  header: { font: { color: \"#ff0000\" } }\n  footer: { font: { color: \"#0000ff\" } }\n" +
		"  running: { based_on: body, font: { color: \"#00ff00\" } }\n"
	const top, bottom = 283, 3084 // rows of renderBuild at the edges of the text area
	for _, tc := range []struct {
		name           string
		header, footer string  // styles, "" for the default
		headerColor    [3]bool // channels that are full
		footerColor    [3]bool
	}{
		{"default styles", "", "", [3]bool{true, false, false}, [3]bool{false, false, true}},
		{"other styles", "running", "header", [3]bool{false, true, false}, [3]bool{true, false, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := func(style string) map[string]string {
				m := map[string]string{"center": "XXX"}
				if style != "" {
					m["style"] = style
				}
				return m
			}
			dir := elementProject(t, "alfa\n", headerFooter(text(tc.header), text(tc.footer)), map[string]string{"styles.yml": styles})
			build(t, ExitOK, dir)
			img := renderBuild(t, dir)
			if row := firstRow(img, tc.headerColor[0], tc.headerColor[1], tc.headerColor[2]); row < 0 || row > top {
				t.Errorf("the colour of the header starts in row %d, want it above row %d", row, top)
			}
			if row := firstRow(img, tc.footerColor[0], tc.footerColor[1], tc.footerColor[2]); row < bottom {
				t.Errorf("the colour of the footer starts in row %d, want it below row %d", row, bottom)
			}
		})
	}
}

// {title}, {author} and {date} are the values of pgm.yml. A list of authors is
// joined with ", ", and the date is the text as written. A value that is not set
// prints nothing, without a message, and the text around it stays.
func TestIntegrationMetadataPlaceholders(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct{ name, metadata, header, footer string }{
		{"list of authors", "title: Енергия\nauthor: [Б. Петров, A. Author, C. Third]\ndate: 2026-12-23\n",
			"Енергия", "Б. Петров, A. Author, C. Third | 2026-12-23"},
		{"nothing is set", "", "", "|"},
		{"only the author is set", "author: A. Author\n", "", "A. Author |"},
		{"one author", "title: Energy\nauthor: A. Author\ndate: 23 December 2026\n", "Energy", "A. Author | 23 December 2026"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := elementProject(t, "alfa\n", headerFooter(map[string]string{"left": "{title}"}, map[string]string{"center": "{author} | {date}"}),
				map[string]string{"pgm.yml": tc.metadata + "language: en\ncontent: [main.md]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n"})
			pages := a4Pages(t, dir)
			wantPages(t, "header", pages, headerOf, tc.header)
			wantPages(t, "footer", pages, footerOf, tc.footer)
		})
	}
}

// The texts of the header and the footer, the metadata and the heading text are
// text, never Typst markup or code (INV-BE-1). A placeholder in a value is text
// too.
func TestIntegrationHeaderEscaping(t *testing.T) {
	realTypst(t)
	const special = `A "q" #b [c] $d$ *e* _f_ \g <h> @i // j ~k = 'l' ` + "`m`"
	pgm := func(title string) map[string]string {
		data, err := json.Marshal(title)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"pgm.yml": "title: " + string(data) + "\nlanguage: en\ncontent: [main.md]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n"}
	}
	for _, tc := range []struct{ name, src, title, template, want string }{
		{"template", "alfa\n", "T", special + " {title} ]", special + " T ]"},
		{"title", "alfa\n", special, "{title}", special},
		{"comment and code at the start", "alfa\n", "T", "/* #( // {title}", "/* #( // T"},
		{"placeholders in the title", "alfa\n", "{page} {chapter} {title}", "{title}!", "{page} {chapter} {title}!"},
		{"heading", "# A {page} #b [c] \\*d\\* \"q\" // e\n", "T", "{chapter}", `A {page} #b [c] *d* "q" // e`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := headerFooter(map[string]string{"left": tc.template}, map[string]string{"left": tc.template})
			pages := a4Pages(t, elementProject(t, tc.src, layout, pgm(tc.title)))
			wantPages(t, "header", pages, headerOf, tc.want)
			wantPages(t, "footer", pages, footerOf, tc.want)
		})
	}
}

// With text.smart_quotes the quotes in {chapter} are those of the heading, in the form
// of the language. The metadata and the literal text of the header and footer keep the
// quotes as written (doc 06, Placeholders).
func TestIntegrationSmartQuotes(t *testing.T) {
	realTypst(t)
	const template = `a "b" 'c' {title}, {author}, {date}`
	const straight = `a "b" 'c' The "T" 'x', A "B" C, "now"`
	for _, tc := range []struct{ language, smart, heading, want string }{
		{"en", "true", `He said "hi"`, "He said “hi”"},
		{"bg", "true", `He said "hi"`, "He said „hi“"},
		{"en", "true", `"*Hi*" it's **"b"** \#x`, "“Hi” it’s “b” #x"},
		{"en", "false", `He said "hi"`, `He said "hi"`},
	} {
		t.Run(tc.language+" "+tc.smart+" "+tc.heading, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, "# "+tc.heading+" {-}\n", headerFooter(map[string]string{"left": template}, map[string]string{"left": `"d" {chapter}`}), map[string]string{
				"pgm.yml": "title: The \"T\" 'x'\nauthor: A \"B\" C\ndate: '\"now\"'\nlanguage: " + tc.language +
					"\ncontent: [main.md]\noutput: { file: document.pdf }\ntext: { smart_quotes: " + tc.smart + " }\nfonts: { ignore_system: true }\n",
			})
			pages := a4Pages(t, dir)
			wantPages(t, "heading", pages, bodyOf, tc.want)
			wantPages(t, "header", pages, headerOf, straight)
			wantPages(t, "footer", pages, footerOf, `"d" `+tc.want)
		})
	}
}

// {chapter} (D-22) is the first level-1 heading that starts on the page, else the
// last one before the page, and empty before the first one. It has neither the
// number nor the appendix word, and emphasis is dropped. A reference is printed as in
// the heading. Inline code and footnotes are tested by TestIntegrationFootnoteCopies, and
// math by TestIntegrationInlineMathChapter.
func TestIntegrationChapter(t *testing.T) {
	realTypst(t)
	pages := []struct{ src, want string }{
		{"text\n\n## Sub", ""},
		{"text\n\n# Alfa one\n\ntext", "Alfa one"}, // starts in the middle of the page
		{"text\n\n## Sub", "Alfa one"},             // a page inside the chapter
		{"# Bravo {#sec:b}\n\ntext", "Bravo"},      // starts at the top of the page
		{"text\n\n# Charlie\n\ntext\n\n# Delta\n\ntext", "Charlie"},
		{"text", "Delta"},
		{"", "Delta"}, // an empty page
		{"# Echo *two* **three** {-}\n\ntext", "Echo two three"},
		{"# Golf {@sec:b} *x* end\n\ntext", "Golf Section 2. x end"},
		{"{appendix}\n\n# Foxtrot", "Foxtrot"},
	}
	var src, headers, footers []string
	for _, p := range pages {
		src = append(src, p.src)
		headers = append(headers, strings.TrimSpace("ch: "+p.want))
		footers = append(footers, strings.TrimSpace("in "+p.want))
	}
	got := a4Pages(t, elementProject(t, strings.Join(src, "\n\n{pagebreak}\n\n")+"\n",
		headerFooter(map[string]string{"left": "ch: {chapter}"}, map[string]string{"right": "in {chapter}"}), nil))
	wantPages(t, "header", got, headerOf, headers...)
	wantPages(t, "footer", got, footerOf, footers...)
}

// A heading that would be the last line of a page moves to the next page with its
// text (keep_with_next). {chapter} then follows the page of the heading. The number
// of lines before the heading varies, so that this happens.
func TestIntegrationChapterOfMovedHeading(t *testing.T) {
	realTypst(t)
	const first, last = 34, 46
	var src strings.Builder
	for n := first; n <= last; n++ {
		if n > first {
			src.WriteString("{pagebreak}\n\n")
		}
		src.WriteString(strings.Repeat("filler\n\n", n) + fmt.Sprintf("# Chapter%d {-}\n\ntext\n\n", n))
	}
	pages := a4Pages(t, elementProject(t, src.String(), headerFooter(map[string]string{"left": "ch: {chapter}"}, nil), nil))

	heading := regexp.MustCompile(`Chapter[0-9]+`)
	before, inside, moved := "", 0, 0
	for i, p := range pages {
		want := before
		if on := heading.FindAllString(p.body, -1); len(on) > 0 {
			want, before = on[0], on[len(on)-1]
			if strings.HasPrefix(p.body, on[0]) {
				moved++
			} else {
				inside++
			}
		}
		if got := strings.TrimSpace(strings.TrimPrefix(p.header, "ch:")); got != want {
			t.Errorf("page %d: {chapter} = %q, want %q", i+1, got, want)
		}
	}
	if inside == 0 || moved == 0 {
		t.Errorf("%d headings in the middle and %d at the top of a page; the test needs both", inside, moved)
	}
}

// Acceptance: an unknown placeholder or an unbalanced brace is E-CFG-PATTERN of `pgm
// check` at the value, one for each text, and all known placeholders are accepted.
// build reports the same, and neither needs Typst. More cases are in
// internal/config.
func TestCheckPlaceholders(t *testing.T) {
	noTypst(t)
	both := func(t *testing.T, dir string, want ...docDiag) {
		t.Helper()
		for _, command := range []string{"check", "build"} {
			code, _, stderr := run([]string{command, dir}, testVersion)
			if code != ExitUser {
				t.Errorf("%s: exit code = %d, want %d", command, code, ExitUser)
			}
			wantDocDiags(t, stderr, want)
			if strings.Count(stderr, "(hint: ") != len(want) {
				t.Errorf("%s: stderr = %q, want a hint in every message", command, stderr)
			}
		}
	}
	for _, place := range []struct{ group, key string }{
		{"header", "left"}, {"header", "center"}, {"header", "right"}, {"footer", "left"}, {"footer", "center"}, {"footer", "right"},
	} {
		t.Run(place.group+"."+place.key, func(t *testing.T) {
			project := func(text string) string {
				return elementProject(t, "alfa\n", "layout:\n  "+place.group+":\n    "+place.key+": \""+text+"\"\n", nil)
			}
			dir := project("a {page} {pages} {title} {author} {date} {chapter} b")
			if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
				t.Errorf("known placeholders: exit code = %d, want %d without messages:\n%s", code, ExitOK, stderr)
			}
			for _, bad := range []struct {
				text string
				char int
			}{{"{page} {foo} {bar}", 8}, {"a {Page}", 3}, {"{page", 1}, {"{page} }", 8}} {
				both(t, project(bad.text), docErr("layout.yml", 3, 7+len(place.key), "E-CFG-PATTERN", fmt.Sprintf("character %d", bad.char)))
			}
		})
	}
	t.Run("two texts", func(t *testing.T) {
		both(t, elementProject(t, "alfa\n", "layout:\n  header: { left: \"{a}{b}\" }\n  footer: { center: \"}\" }\n", nil),
			docErr("layout.yml", 2, 19, "E-CFG-PATTERN", "{a}{b}"), docErr("layout.yml", 3, 21, "E-CFG-PATTERN", "}"))
	})
	t.Run("box style in styles.yml", func(t *testing.T) {
		both(t, elementProject(t, "alfa\n", "", map[string]string{"styles.yml": "styles:\n  header: { kind: box, border: { width: 1pt }, padding: 2pt, valign: top }\n"}),
			docErr("styles.yml", 2, 13, "E-CFG-VALUE", "layout.header.style"), docErr("styles.yml", 2, 13, "E-CFG-VALUE", "layout.footer.style"))
	})
	t.Run("style", func(t *testing.T) {
		both(t, elementProject(t, "alfa\n", "layout:\n  header: { style: heder }\n  footer:\n    style: code\n", nil),
			docErr("layout.yml", 2, 13, "E-CFG-VALUE", `did you mean "header"`), docErr("layout.yml", 4, 5, "E-CFG-VALUE", "code"))
	})
}

// {pages} at the end of the document starts a page, so it does not change the number
// of the page before it.
func TestIntegrationPagesAtTheEnd(t *testing.T) {
	runNumberedCases(t, []numberedCase{
		{"at the end", "alfa\n\n{pages format=roman start=4}\n", "", []string{"alfa 1 1", " IV IV"}},
	}, func(_, page, last string) string { return page + " of " + last }, "{page} of {pages}", "{page} of {pages}")
}

// Without keep_with_next a heading can be the last line of a page. {chapter} is then
// its text on that page, although Typst puts the metadata after it on the next one.
func TestIntegrationChapterAtTheEndOfAPage(t *testing.T) {
	realTypst(t)
	const first, last = 34, 46
	var src strings.Builder
	for n := first; n <= last; n++ {
		if n > first {
			src.WriteString("{pagebreak}\n\n")
		}
		src.WriteString(strings.Repeat("filler\n\n", n) + fmt.Sprintf("# Chapter%d {-}\n\ntext\n\n", n))
	}
	pages := a4Pages(t, elementProject(t, src.String(), headerFooter(map[string]string{"left": "{chapter}"}, nil), map[string]string{
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n  h1: { keep_with_next: false }\n",
	}))
	heading := regexp.MustCompile(`Chapter[0-9]+`)
	before, atEnd := "", 0
	for i, p := range pages {
		if on := heading.FindString(p.body); on != "" {
			before = on
			if strings.HasSuffix(p.body, on) {
				atEnd++
			}
		}
		if p.header != before {
			t.Errorf("page %d: {chapter} = %q, want %q", i+1, p.header, before)
		}
	}
	if atEnd == 0 {
		t.Error("no heading at the end of a page; the test needs one")
	}
}

// A page number start is 1 to 9999, in {pages} and in every layer of the
// configuration. The errors are tested only with check: Typst needs minutes and
// gigabytes for a huge roman number, so a build must never get one.
func TestCheckPageStart(t *testing.T) {
	noTypst(t)
	const hint = "(hint: use a whole number from 1 to 9999"
	check := func(t *testing.T, dir string, want ...docDiag) {
		t.Helper()
		wantCode := ExitOK
		if len(want) > 0 {
			wantCode = ExitUser
		}
		code, _, stderr := run([]string{"check", dir}, testVersion)
		if code != wantCode {
			t.Errorf("exit code = %d, want %d", code, wantCode)
		}
		wantDocDiags(t, stderr, want)
	}
	layout := func(start string) string {
		return "layout:\n  page_numbering: { format: roman, start: " + start + " }\n"
	}
	for _, tc := range []struct {
		start string
		ok    bool
	}{{"9999", true}, {"10000", false}, {"9223372036854775807", false}, {"99999999999999999999999999", false}} {
		t.Run(tc.start, func(t *testing.T) {
			var directive, project, template []docDiag
			if !tc.ok {
				directive = []docDiag{docErr("main.md", 3, 1, "E-SRC-DIRECTIVE", hint)}
				project = []docDiag{docErr("layout.yml", 2, 43, "E-CFG-VALUE", hint)}
				template = []docDiag{docErr("templates/own/layout.yml", 2, 43, "E-CFG-VALUE", hint)}
			}
			check(t, elementProject(t, "alfa\n\n{pages format=roman start="+tc.start+"}\n", "", nil), directive...)
			check(t, elementProject(t, "alfa\n", layout(tc.start), nil), project...)
			check(t, elementProject(t, "alfa\n", "", map[string]string{
				"pgm.yml":                  "language: en\ntemplate: own\ncontent: [main.md]\n",
				"templates/own/layout.yml": layout(tc.start), "templates/own/styles.yml": "styles: {}\n",
			}), template...)
		})
	}
}
