package cli

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 032: the alphabetical index as it is printed (doc 06, Alphabetical
// index; D-56). The entries and their order are tested in internal/resolve.

// indexSrc is an index on the first page. The marked terms come after it.
const indexSrc = "{index}\n\n" + afterTOC + "\n\n"

const indexEmptyText = "(hint: mark terms as [term]{.idx}, or remove {index})"

// wantIndex checks the lines printed before afterTOC: the title and the entries.
func wantIndex(t *testing.T, dir string, want ...string) {
	t.Helper()
	index, _ := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
	if got := strings.Split(strings.TrimSpace(index), "\n"); !slices.Equal(got, want) {
		t.Errorf("the index is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Acceptance: the terms of all content files, sorted for the language, with their page
// numbers and the title from the locale file, also from that of the project.
func TestIntegrationIndex(t *testing.T) {
	realTypst(t)
	mark := func(terms ...string) string { return "[" + strings.Join(terms, "]{.idx} [") + "]{.idx}\n" }
	cyrillic := []string{"ангел, 3", "Ела, 2", "и, 4", "ѝ, 3", "икона, 4", "матрица, 2, 3, 4", "ящик, 4"}
	latin := []string{"alpha, 2", "Zeta, 4"}
	digits := []string{"10, 3", "2 тома, 4"}
	for _, tc := range []struct {
		name, language, override string
		want                     []string
	}{
		{"Bulgarian", "bg", "", slices.Concat([]string{"Азбучен указател"}, digits, cyrillic, latin)},
		{"English", "en", "", slices.Concat([]string{"Index"}, digits, latin, cyrillic)},
		{"project locale", "en", "names: { index: \"Words #x *y*\" }\n", slices.Concat([]string{"Words #x *y*"}, digits, latin, cyrillic)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{
				"pgm.yml": "language: " + tc.language + "\ncontent: [a.md, b.md, c.md]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n",
				"a.md":    indexSrc + pageBreak + mark("матрица", "Ела", "alpha"),
				"b.md":    pageBreak + mark("ангел", "матрица", "ѝ", "10"),
				"c.md":    pageBreak + mark("матрица", "икона", "2 тома", "и", "ящик", "Zeta"),
			}
			if tc.override != "" {
				files["locales/"+tc.language+".yml"] = tc.override
			}
			dir := tocProject(t, tc.language, "", files)
			if stderr := build(t, ExitOK, dir); stderr != "" {
				t.Errorf("messages:\n%s", stderr)
			}
			wantIndex(t, dir, tc.want...)
		})
	}
}

// Page numbers are those that {page} prints, in the format of their section, in document
// order. A page counts once for each entry, but two pages with the same number in
// different sections are both printed. There are no ranges (INV-PAGE-3).
func TestINV_PAGE_3_Index(t *testing.T) {
	realTypst(t)
	const a, b = "[alfa]{.idx} ", "[bravo]{.idx} "
	src := indexSrc + a + b + a + "\n\n" + a + "\n\n{pages format=roman start=4}\n\n" + a + "\n\n" + pageBreak + a + b + a + "\n\n" + pageBreak + a +
		"\n\n{pages format=arabic start=7}\n\n" + a + b + "\n"
	dir := tocProject(t, "en", "", map[string]string{"main.md": src, "layout.yml": "layout: { page_numbering: { start: 7 } }\n"})
	wantPages(t, "footer", a4Pages(t, dir), footerOf, "7", "IV", "V", "VI", "7")
	wantIndex(t, dir, "Index", "alfa, 7, IV, V, VI, 7", "bravo, 7, V, 7")
}

// A title page that is not counted is left out of an entry, and an entry with no other
// page shows only its text. The numbers after it skip the page (INV-PAGE-4).
func TestINV_PAGE_4_Index(t *testing.T) {
	realTypst(t)
	src := indexSrc + "[alfa]{.idx}\n\n" + titlePage("[alfa]{.idx} [bravo]{.idx}\n\n[bravo]{.idx}") + "[alfa]{.idx} [charlie]{.idx}\n"
	for _, counts := range bothCounts {
		t.Run(fmt.Sprintf("counts %t", counts), func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{"main.md": src, "layout.yml": "layout:\n  toc: { leader: dots }\n" + countsLayout(counts)})
			if counts {
				wantPages(t, "footer", a4Pages(t, dir), footerOf, "1", "", "3")
				wantIndex(t, dir, "Index", "alfa, 1, 2, 3", "bravo, 2", "charlie, 3")
			} else {
				wantPages(t, "footer", a4Pages(t, dir), footerOf, "1", "", "2")
				wantIndex(t, dir, "Index", "alfa, 1, 2", "bravo", "charlie, 2")
			}
		})
	}
}

// Copies of a term do not count: in {toc}, {lof}, {lot}, {chapter} in the header, and a
// table header that is repeated on the next pages. The title of the index is not a
// heading: it has no entry in {toc} and takes no number.
func TestIntegrationIndexCopies(t *testing.T) {
	realTypst(t)
	src := "{toc}\n\n{lof}\n\n{lot}\n\n" + indexSrc + pageBreak + "# One [alfa]{.idx}\n\n![Fig [bravo]{.idx}](fig.png)\n\n" + pageBreak +
		"| [charlie]{.idx} |\n|---|\n" + strings.Repeat("| cell |\n", 100) + "| [delta]{.idx} |\n\n: Tab [echo]{.idx}\n"
	layout := headerFooter(map[string]string{"center": "{chapter}"}, map[string]string{"center": "{page}"}) + "  toc: { leader: none }\n"
	pages := a4Pages(t, elementProject(t, src, layout, nil))
	last := len(pages)
	if last < 5 {
		t.Fatalf("%d pages, the test needs 5", last)
	}
	for i, p := range pages[2:] {
		lines := strings.Split(p.body, "\n")
		if p.header != "One alfa" || !slices.Contains(lines, "charlie") {
			t.Fatalf("page %d has the header %q and starts with %q; the test needs the chapter and the header row on it", i+3, p.header, lines[0])
		}
	}
	got, _, _ := strings.Cut(pages[0].body, "\n"+afterTOC)
	want := "Contents\n1. One alfa 2\nList of Figures\nFigure 1.1 Fig bravo 2\nList of Tables\nTable 1.1 Tab echo 3\n" +
		"Index\nalfa, 2\nbravo, 2\ncharlie, 3\ndelta, " + strconv.Itoa(last) + "\necho, 3"
	if got != want {
		t.Errorf("the first page is\n%s\nwant\n%s", got, want)
	}
}

// A term that goes on over a page break counts on the page where it ends.
func TestIntegrationIndexTermOverPages(t *testing.T) {
	realTypst(t)
	const words = 110 // more lines than the rest of the page has, and fewer than a page
	term := "first " + strings.Repeat("word ", words) + "last"
	src := indexSrc + pageBreak + fillers(7) + "[" + term + "]{.idx}\n"
	pages := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil), nil))
	if len(pages) != 3 || !strings.Contains(pages[1].body, "first word") || !strings.HasSuffix(pages[2].body, "word last") {
		t.Fatalf("%d pages, the term must start on page 2 and end on page 3 of 3", len(pages))
	}
	index, _, _ := strings.Cut(pages[0].body, "\n"+afterTOC)
	if want := "Index " + term + ", 3"; strings.ReplaceAll(index, "\n", " ") != want {
		t.Errorf("the index is\n%s\nwant the term and page 3", index)
	}
}

// {index} may be used more than once. Each one prints the whole index, also before and
// after the terms.
func TestIntegrationIndexTwice(t *testing.T) {
	realTypst(t)
	src := "{index}\n\n" + pageBreak + "[bravo]{.idx} [alfa]{.idx}\n\n" + pageBreak + "[alfa]{.idx}\n\n" + pageBreak + "{index}\n"
	pages := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil), nil))
	const index = "Index\nalfa, 2, 3\nbravo, 2"
	wantPages(t, "text", pages, bodyOf, index, "bravo alfa", "alfa", index)
}

// The index uses the columns around it: those of a .columns div, of the document and of a
// page layout.
func TestIntegrationIndexInColumns(t *testing.T) {
	realTypst(t)
	const terms = 26
	want := []string{"Index"}
	var marked strings.Builder
	for i := 0; i < terms; i++ {
		word := fmt.Sprintf("term%c", 'a'+i)
		fmt.Fprintf(&marked, "[%s]{.idx} ", word)
		want = append(want, word+", 2")
	}
	base := smallPage + headerFooter(nil, nil)
	for _, tc := range []struct{ name, src, layout string }{
		{"div", inColumns("{index}\n") + "{pagebreak}\n\n" + marked.String() + "\n", base},
		{"document", "{index}\n\n{pagebreak}\n\n" + marked.String() + "\n", base + "  columns: 2\n"},
		{"page layout", "{layout two}\n\n{index}\n\n{layout default}\n\n" + marked.String() + "\n", base + pageLayouts("two: { columns: 2 }")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pages := smallPages(t, elementProject(t, tc.src, tc.layout, nil))
			if len(pages) != 2 {
				t.Fatalf("%d pages, want 2", len(pages))
			}
			_, lines := smallColumns(pages[:1])
			var got []string
			for i, column := range lines[0] {
				if len(column) < 5 {
					t.Fatalf("column %d has %d lines, the test needs some in both:\n%s", i+1, len(column), textOf(column))
				}
				x := smallLeft
				if i == 1 {
					x = smallRight - columnWidth(smallRight-smallLeft, 2, 10)
				}
				for _, l := range column {
					got = append(got, lineText(l))
					wantPt(t, "start of "+lineText(l), l.from(), x)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("the index is %q, want %q", got, want)
			}
		})
	}
}

// The text of an entry is text, not markup, and text.smart_quotes applies as in the text.
func TestIntegrationIndexText(t *testing.T) {
	realTypst(t)
	const marked = `["a" *b* #x \[y\] $z \*s\* <t> a_b c@d // e]{.idx}`
	for smart, want := range map[string]string{
		"true":  `“a” b #x [y] $z *s* <t> a_b c@d // e`,
		"false": `"a" b #x [y] $z *s* <t> a_b c@d // e`,
	} {
		t.Run("smart_quotes "+smart, func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{
				"main.md": indexSrc + marked + "\n",
				"pgm.yml": "language: en\ncontent: [main.md]\ntext: { smart_quotes: " + smart + " }\nfonts: { ignore_system: true }\n",
			})
			build(t, ExitOK, dir)
			wantIndex(t, dir, "Index", want+", 1")
		})
	}
}

// An entry starts at offset 0, whatever the scope is, also in a list item, and in a div at
// the left edge of its content. The other lines are indented by layout.indent_step.
func TestIntegrationIndexEntryLayout(t *testing.T) {
	realTypst(t)
	const step, inset = 20, 9 // inset: border and padding of the div
	term := strings.TrimSpace(strings.Repeat("alfaalfa ", 25))
	for _, tc := range []struct {
		name, src string
		left      float64
	}{
		{"under a heading", "### start {-}\n\n{index}\n\n", pageLeft},
		{"in a list item", "## start {-}\n\n- item\n\n  {index}\n\n", pageLeft},
		{"first block of a list item", "## start {-}\n\n- {index}\n\n", pageLeft},
		{"in a div", "### start {-}\n\n::: {.panel}\n{index}\n:::\n\n", pageLeft + 40 + inset},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{
				"main.md":    tc.src + afterTOC + "\n\n[" + term + "]{.idx}\n",
				"layout.yml": "layout: { indent_step: 2em }\n",
				"styles.yml": tocStyles(nil) + "  panel: { based_on: body, kind: box, border: { width: 2pt }, padding: 7pt, valign: top }\n",
			})
			build(t, ExitOK, dir)
			lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))
			for len(lines) > 0 && lineText(lines[0]) != "Index" {
				lines = lines[1:]
			}
			if len(lines) < 3 {
				t.Fatalf("want the title Index and an entry of 2 or more lines:\n%s", textOf(lines))
			}
			wantPt(t, "start of the title", lines[0].from(), tc.left)
			entry := lines[1:]
			wantPt(t, "start of the entry", entry[0].from(), tc.left)
			for i, l := range entry[1:] {
				wantPt(t, fmt.Sprintf("start of line %d", i+2), l.from(), tc.left+step)
			}
			if got := strings.Join(strings.Fields(textOf(entry)), " "); got != term+", 1" {
				t.Errorf("the entry is %q, want the term and page 1", got)
			}
		})
	}
}

// With align center or right in toc_2 there is no hanging indent: every line is aligned
// in the full width.
func TestIntegrationIndexAlign(t *testing.T) {
	realTypst(t)
	term := strings.TrimSpace(strings.Repeat("lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod ", 4))
	for _, align := range []string{"center", "right"} {
		t.Run(align, func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{
				"main.md":    indexSrc + "[" + term + "]{.idx}\n",
				"styles.yml": tocStyles(map[string]string{"toc_2": "align: " + align}),
			})
			build(t, ExitOK, dir)
			lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))[1:]
			if len(lines) < 3 {
				t.Fatalf("the entry has %d lines, want 3 or more:\n%s", len(lines), textOf(lines))
			}
			for i, l := range lines {
				if align == "center" {
					wantPt(t, fmt.Sprintf("middle of line %d", i+1), middleOf(l), (pageLeft+pageRight)/2)
				} else {
					wantPt(t, fmt.Sprintf("end of line %d", i+1), l.to(), pageRight)
				}
			}
		})
	}
}

// The title has the style toc_title and the entries toc_2, with the page numbers;
// toc_1 and toc_3 are not used. underline applies to the whole entry, also between the
// term and the page numbers.
func TestIntegrationIndexStyles(t *testing.T) {
	realTypst(t)
	for _, underline := range []bool{false, true} {
		t.Run(fmt.Sprintf("underline %t", underline), func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{
				"main.md": indexSrc + "[alfa]{.idx}\n\n" + pageBreak + "[alfa]{.idx}\n",
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n" +
					"  toc_title: { font: { size: 10pt, color: \"#ffff00\" } }\n  toc_1: { font: { color: \"#0000ff\" } }\n" +
					fmt.Sprintf("  toc_2: { underline: %t, font: { size: 10pt, color: \"#ff0000\" } }\n", underline) +
					"  toc_3: { font: { color: \"#0000ff\" } }\n",
			})
			build(t, ExitOK, dir)
			lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))
			if len(lines) != 2 || lineText(lines[0]) != "Index" || lineText(lines[1]) != "alfa, 1, 2" {
				t.Fatalf("the index is\n%s\nwant Index and alfa, 1, 2", textOf(lines))
			}
			img := renderedPages(t, dir)[0]
			// Whether the box around a part of a line has a pixel of a colour.
			has := func(l pdfLine, from, to float64, match func(r, g, b uint32) bool) bool {
				for y := int((l[0].bottom - 9) * renderScale); y < int(l[0].bottom*renderScale); y++ {
					for x := int(from * renderScale); x < int(to*renderScale); x++ {
						if r, g, b, _ := img.At(x, y).RGBA(); match(r, g, b) {
							return true
						}
					}
				}
				return false
			}
			isBlue := func(r, g, b uint32) bool { return r < 0x3000 && g < 0x3000 && b > 0xd000 }
			for i, l := range lines {
				match, other := isYellow, isRed
				if i == 1 {
					match, other = isRed, isYellow
				}
				for _, w := range l {
					if !has(l, w.from, w.to, match) {
						t.Errorf("%q in %q does not have the colour of its style", w.text, lineText(l))
					}
				}
				if has(l, l.from(), l.to(), other) || has(l, l.from(), l.to(), isBlue) || has(l, l.from(), l.to(), isDark) {
					t.Errorf("%q has the colour of another style", lineText(l))
				}
			}
			if got := underlined(img, lines[1]); got != underline {
				t.Errorf("a red line goes from the start to the end of the entry: %t, want %t", got, underline)
			}
		})
	}
}

// underlined reports whether a row of pixels at the line l is red in the middle of every
// gap between two words and in the middle of the last word.
func underlined(img image.Image, l pdfLine) bool {
	last := l[len(l)-1]
	at := []float64{(last.from + last.to) / 2}
	for i := range l[1:] {
		at = append(at, (l[i].to+l[i+1].from)/2)
	}
	for y := int((l[0].bottom - 9) * renderScale); y < int((l[0].bottom+2)*renderScale); y++ {
		if !slices.ContainsFunc(at, func(x float64) bool {
			r, g, b, _ := img.At(int(x*renderScale), y).RGBA()
			return !isRed(r, g, b)
		}) {
			return true
		}
	}
	return false
}

// Each page number links to the place of the term on that page; the text of the entry is
// not a link. Typst writes the link annotations and their destinations uncompressed.
func TestIntegrationIndexLinks(t *testing.T) {
	realTypst(t)
	const pageHeight = 297 / 25.4 * 72
	src := indexSrc + "[alfa]{.idx}\n\n" + pageBreak + fillers(3) + "x [alfa]{.idx}\n"
	dir := tocProject(t, "en", "", map[string]string{"main.md": src, "layout.yml": noFooter})
	build(t, ExitOK, dir)
	path := filepath.Join(dir, "build", "document.pdf")
	pages := pdfPages(t, path)
	entry := untilTOCEnd(t, pages[0])[1]
	if len(pages) != 2 || lineText(entry) != "alfa, 1, 2" {
		t.Fatalf("%d pages and the entry %q, want 2 pages and alfa, 1, 2", len(pages), lineText(entry))
	}
	pdf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	number := func(s []byte) float64 {
		f, err := strconv.ParseFloat(string(s), 64)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	type target struct {
		page string  // the page object
		y    float64 // from the top of the page
	}
	targets := map[int]target{} // by the word of the entry
	link := regexp.MustCompile(`/Subtype\s*/Link\s*/Rect\s*\[(\S+) \S+ (\S+) [^\]\s]+\][^>]*/Dest (\d+) 0 R`)
	links := link.FindAllSubmatch(pdf, -1)
	for _, m := range links {
		dest := regexp.MustCompile(`(?m)^` + string(m[3]) + ` 0 obj\s*\[(\d+) 0 R\s*/XYZ \S+ (\S+) `).FindSubmatch(pdf)
		if dest == nil {
			t.Fatalf("the target %s of a link is not in the PDF", m[3])
		}
		for i, w := range entry {
			if x := (w.from + w.to) / 2; x > number(m[1]) && x < number(m[2]) {
				targets[i] = target{string(dest[1]), pageHeight - number(dest[2])}
			}
		}
	}
	if len(links) != 2 || len(targets) != 2 {
		t.Fatalf("%d links on the words %v of the entry, want one on each page number", len(links), targets)
	}
	for i, p := range pages {
		term := p[len(p)-1] // the last line of the page
		got, ok := targets[i+1]
		if !ok || got.y > term[0].bottom || got.y < term[0].bottom-30 {
			t.Errorf("page number %d links to %.1fpt (link: %t), want the term, which ends at %.1fpt", i+1, got.y, ok, term[0].bottom)
		}
	}
	if targets[1].page == targets[2].page {
		t.Error("both page numbers link to the same page")
	}
}

// The gaps around and in the index: it starts with toc_title and ends with toc_2, or with
// toc_title when it has no entries. The spacing of every style is different.
func TestINV_BE_3_Index(t *testing.T) {
	realTypst(t)
	// before_same, before_other, after_same, after_other
	spacing := map[string][4]float64{
		"body": {0, 1, 0, 2}, "h1": {0, 1.5, 0, 2.5},
		"toc_title": {9, 3, 8, 5}, "toc_1": {0.5, 7, 1, 11}, "toc_2": {1.5, 8.5, 2, 13}, "toc_3": {3, 10, 3.5, 16},
	}
	props := map[string]string{}
	for name, s := range spacing {
		props[name] = fmt.Sprintf("spacing: { before_same: %gpt, before_other: %gpt, after_same: %gpt, after_other: %gpt }", s[0], s[1], s[2], s[3])
	}
	gap := func(a, b string) float64 {
		if a == b {
			return spacing[a][2] + spacing[b][0]
		}
		return spacing[a][3] + spacing[b][1]
	}
	const terms = "[x]{.idx} [y]{.idx} [z]{.idx} [x]{.idx}\n"
	for _, tc := range []struct {
		name, index, rest string
		styles            []string // of the lines, from the one before the index to the one after it
	}{
		{"entries", "{index}", terms, []string{"body", "toc_title", "toc_2", "toc_2", "toc_2", "body"}},
		{"no entries", "{index}", "x\n", []string{"body", "toc_title", "body"}},
		{"two", "{index}\n\n{index}", "[x]{.idx}\n", []string{"body", "toc_title", "toc_2", "toc_title", "toc_2", "body"}},
		{"two, no entries", "{index}\n\n{index}", "x\n", []string{"body", "toc_title", "toc_title", "body"}},
		{"after {toc}", "{toc}\n\n{index}", "# [x]{.idx}\n", []string{"body", "toc_title", "toc_1", "toc_title", "toc_2", "body"}},
		{"in columns", "::: {.columns n=2}\n{index}\n:::", terms, []string{"body", "toc_title", "toc_2", "toc_2", "toc_2", "body"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := tocProject(t, "en", "", map[string]string{
				"main.md": "first\n\n" + tc.index + "\n\nlast\n\n" + tc.rest, "styles.yml": tocStyles(props),
			})
			build(t, ExitOK, dir)
			lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
			n := len(tc.styles)
			if len(lines) < n || lineText(lines[0]) != "first" || lineText(lines[n-1]) != "last" {
				t.Fatalf("want first, %d lines and last:\n%s", n-2, textOf(lines))
			}
			for i := 1; i < n; i++ {
				a, b := tc.styles[i-1], tc.styles[i]
				wantPt(t, fmt.Sprintf("gap %d, between %s and %s", i, a, b), lines[i][0].bottom-lines[i-1][0].bottom-lineHeight, gap(a, b))
			}
		})
	}
}

// Without terms only the title is printed.
func TestIntegrationIndexWithoutTerms(t *testing.T) {
	realTypst(t)
	dir := tocProject(t, "en", "", map[string]string{"main.md": indexSrc + "alfa\n"})
	wantDocDiags(t, build(t, ExitOK, dir), []docDiag{docWarn("main.md", 1, 1, "W-SRC-INDEX-EMPTY", indexEmptyText)})
	wantIndex(t, dir, "Index")
}

// The label is in resolved.typ and not in the library or in body.typ (INV-I18N-1), and
// {index} maps to its source line (INV-BE-7). This needs no Typst.
func TestBuildIndexFiles(t *testing.T) {
	onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
	for _, tc := range []struct{ name, language, override, want string }{
		{"Bulgarian", "bg", "", "Азбучен указател"},
		{"English", "en", "", "Index"},
		{"project locale", "en", "All the words", "All the words"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"main.md": "[alfa]{.idx}\n\n{index}\n\nbravo\n"}
			if tc.override != "" {
				files["locales/en.yml"] = "names: { index: \"" + tc.override + "\" }\n"
			}
			dir := tocProject(t, tc.language, "", files)
			build(t, ExitOK, dir)
			out := readTree(t, filepath.Join(dir, "build"))
			if !strings.Contains(out["resolved.typ"], `"`+tc.want+`"`) {
				t.Errorf("resolved.typ does not contain the label %q", tc.want)
			}
			for _, name := range []string{"body.typ", "pgm.typ"} {
				if strings.Contains(out[name], `"`+tc.want+`"`) {
					t.Errorf("%s contains the label %q", name, tc.want)
				}
			}
			var sourceMap struct {
				Lines []struct {
					Line       int `json:"line"`
					SourceLine int `json:"source_line"`
				} `json:"lines"`
			}
			if err := json.Unmarshal([]byte(out["sourcemap.json"]), &sourceMap); err != nil {
				t.Fatal(err)
			}
			body := strings.Split(out["body.typ"], "\n")
			found := false
			for _, l := range sourceMap.Lines {
				found = found || l.SourceLine == 3 && strings.Contains(body[l.Line-1], "#pm-index(")
			}
			if !found {
				t.Errorf("no line of body.typ with #pm-index( maps to line 3 of main.md:\n%s", out["body.typ"])
			}
		})
	}
}

// Acceptance: {index} without terms is a warning for each directive, in check and in
// build, and an error with --strict. Without language E-I18N-LANG comes first, also when
// there are no terms (doc 03, Block directives).
func TestIndexMessages(t *testing.T) {
	const src = "{index}\n\nalfa\n\n::: {.abstract}\n{index}\n:::\n"
	const lang = "language"
	noLanguage := func(line int) docDiag { return docErr("main.md", line, 1, "E-I18N-LANG", lang) }
	empty := func(line int) docDiag { return docWarn("main.md", line, 1, "W-SRC-INDEX-EMPTY", indexEmptyText) }
	for _, tc := range []struct {
		name, language, src string
		code                int
		want                []docDiag
	}{
		{"no terms", "language: en\n", src, ExitOK, []docDiag{empty(1), empty(6)}},
		{"no language", "", src + "\n[a]{.idx}\n", ExitUser, []docDiag{noLanguage(1), noLanguage(6)}},
		{"no terms and no language", "", src, ExitUser, []docDiag{noLanguage(1), empty(1), noLanguage(6), empty(6)}},
		{"terms without {index}", "", "[a]{.idx}\n", ExitOK, nil},
	} {
		for _, command := range []string{"check", "check --strict", "build"} {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				if command == "build" {
					onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
				} else {
					noTypst(t)
				}
				dir := newProject(t, map[string]string{"pgm.yml": tc.language + "content: [main.md]\n", "main.md": tc.src})
				want, wantCode := slices.Clone(tc.want), tc.code
				if command == "check --strict" {
					for i := range want {
						want[i].severity, wantCode = "error", ExitUser
					}
				}
				code, _, stderr := run(append(strings.Fields(command), dir), testVersion)
				if code != wantCode {
					t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, wantCode, stderr)
				}
				wantDocDiags(t, stderr, want)
			})
		}
	}
}

// Acceptance: E-SRC-INDEX stops check and build at the "[" of the term.
func TestIndexTermErrors(t *testing.T) {
	noTypst(t)
	dir := newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": "# T [x]{#sec:a}\n\nx [a]{.idx} [`b`]{.idx}\n"})
	for _, command := range []string{"check", "build"} {
		t.Run(command, func(t *testing.T) {
			code, _, stderr := run([]string{command, dir}, testVersion)
			if code != ExitUser {
				t.Errorf("exit code = %d, want %d", code, ExitUser)
			}
			const hint = `write [term]{.idx} with plain or emphasized text, or a backslash before the "[" for literal text`
			wantDocDiags(t, stderr, []docDiag{docErr("main.md", 1, 5, "E-SRC-INDEX", hint), docErr("main.md", 3, 13, "E-SRC-INDEX", hint)})
		})
	}
}
