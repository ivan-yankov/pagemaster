package cli

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Tests for task 028: title pages (doc 06, Title page and Page invariants; D-54). The
// divs that are not title pages are in divs_test.go.

// smallPage is layout.yml for a page of 400pt x 300pt with four different margins, so
// that the pages of a test fill quickly. The text area is given by the constants.
const (
	smallPage = "page: { width: 400pt, height: 300pt }\nmargins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }\n"

	smallTop, smallBottom = 40.0, 240.0
	smallLeft, smallRight = 50.0, 330.0
)

// smallPages is buildPages for smallPage.
func smallPages(t *testing.T, dir string) []printedPage {
	t.Helper()
	return buildPages(t, dir, smallTop, 300-smallBottom)
}

// serif10 is styles.yml with 10pt left-aligned text; more styles can follow.
const serif10 = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n"

// titlePage is the source of a title page with the given content.
func titlePage(content string) string { return "::: {.titlepage}\n" + content + "\n:::\n\n" }

const pageBreak = "{pagebreak}\n\n"

// bothCounts are the values of layout.titlepage.counts. The first is the default.
var bothCounts = []bool{false, true}

// countsLayout sets layout.titlepage.counts in a layout.yml that ends inside `layout`.
func countsLayout(counts bool) string {
	if !counts {
		return "" // the default
	}
	return "  titlepage: { counts: true }\n"
}

// Acceptance: a title page does not consume a page number unless configured. It has no
// header and no footer. The rows of the table in doc 06, Page numbering, are the first
// cases. Every page prints {page} and {pages} in the header and in the footer.
func TestINV_PAGE_4(t *testing.T) {
	realTypst(t)
	title := titlePage("title")
	for _, tc := range []struct {
		name, src, numbering string
		// The text of every page, its number and the last number of the section; "title"
		// is a page without header and footer.
		skipped, counted []string
	}{
		{"on page 1", title + "alfa\n\n" + pageBreak + "bravo\n", "",
			[]string{"title", "alfa 1 2", "bravo 2 2"}, []string{"title", "alfa 2 3", "bravo 3 3"}},
		{"on page 1, start 5", title + "alfa\n\n" + pageBreak + "bravo\n", "start: 5",
			[]string{"title", "alfa 5 6", "bravo 6 6"}, []string{"title", "alfa 6 7", "bravo 7 7"}},
		{"{pages} directly before", "alfa\n\n{pages format=roman start=1}\n\n" + title + "bravo\n", "",
			[]string{"alfa 1 1", "title", "bravo I I"}, []string{"alfa 1 1", "title", "bravo II II"}},
		// {pages} of the section before is the last counted number.
		{"{pages} directly after", "alfa\n\n" + title + "{pages format=roman start=1}\n\nbravo\n", "",
			[]string{"alfa 1 1", "title", "bravo I I"}, []string{"alfa 1 2", "title", "bravo I I"}},
		{"after page 3 of a section", "alfa\n\n" + pageBreak + "bravo\n\n" + pageBreak + "charlie\n\n" + title + "delta\n", "",
			[]string{"alfa 1 4", "bravo 2 4", "charlie 3 4", "title", "delta 4 4"},
			[]string{"alfa 1 5", "bravo 2 5", "charlie 3 5", "title", "delta 5 5"}},

		{"on page 1, then {pages}", title + "{pages format=arabic start=4}\n\nalfa\n", "format: roman",
			[]string{"title", "alfa 4 4"}, []string{"title", "alfa 4 4"}},
		{"{pages} at the start", "{pages format=roman start=3}\n\n" + title + "alfa\n", "",
			[]string{"title", "alfa III III"}, []string{"title", "alfa IV IV"}},
		{"at the end", "alfa\n\n" + title, "", []string{"alfa 1 1", "title"}, []string{"alfa 1 2", "title"}},
		{"several in two sections", title + title + "alfa\n\n" + title + "bravo\n\n{pages format=roman start=1}\n\ncharlie\n\n" + title + "delta\n\n" + title, "",
			[]string{"title", "title", "alfa 1 2", "title", "bravo 2 2", "charlie I II", "title", "delta II II", "title"},
			[]string{"title", "title", "alfa 3 5", "title", "bravo 5 5", "charlie I IV", "title", "delta III IV", "title"}},
	} {
		for _, counts := range bothCounts {
			t.Run(fmt.Sprintf("%s/counts %t", tc.name, counts), func(t *testing.T) {
				t.Parallel()
				const text = "{page} of {pages}"
				layout := smallPage + headerFooter(map[string]string{"right": text}, map[string]string{"center": text}) +
					"  page_numbering: { " + tc.numbering + " }\n" + countsLayout(counts)
				want := tc.skipped
				if counts {
					want = tc.counted
				}
				pages := smallPages(t, elementProject(t, tc.src, layout, nil))
				var texts, numbers []string
				for _, w := range want {
					f, number := strings.Fields(w), ""
					if len(f) == 3 {
						number = f[1] + " of " + f[2]
					}
					texts, numbers = append(texts, f[0]), append(numbers, number)
				}
				wantPages(t, "text", pages, bodyOf, texts...)
				wantPages(t, "header", pages, headerOf, numbers...)
				wantPages(t, "footer", pages, footerOf, numbers...)
			})
		}
	}
}

// The page after a title page is not a first page, so it has a header and a footer
// also with first_page: none. When the title page is not first, the first page is as
// configured (doc 06, Headers and footers).
func TestINV_PAGE_4_FirstPage(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, src     string
		header        []string // with first_page: none
		text, headers []string // headers: with first_page: same
	}{
		{"title page first", titlePage("title") + "alfa\n\n" + pageBreak + "bravo\n",
			[]string{"", "H", "H"}, []string{"title", "alfa", "bravo"}, []string{"", "H", "H"}},
		{"title page second", "alfa\n\n" + titlePage("title") + "bravo\n",
			[]string{"", "", "H"}, []string{"alfa", "title", "bravo"}, []string{"H", "", "H"}},
	} {
		for firstPage, want := range map[string][]string{"none": tc.header, "same": tc.headers} {
			t.Run(tc.name+", first_page "+firstPage, func(t *testing.T) {
				t.Parallel()
				text := map[string]string{"left": "H", "first_page": firstPage}
				pages := smallPages(t, elementProject(t, tc.src, smallPage+headerFooter(text, text), nil))
				wantPages(t, "text", pages, bodyOf, tc.text...)
				wantPages(t, "header", pages, headerOf, want...)
				wantPages(t, "footer", pages, footerOf, want...)
			})
		}
	}
}

// A heading on a title page is an ordinary heading (D-54): it takes a number, has an
// entry in the table of contents and sets {chapter}. On a page that is not counted the
// entry has no page number, but the leader stays.
func TestINV_PAGE_4_TOC(t *testing.T) {
	realTypst(t)
	src := "{toc}\n\n# Alfa\n\n" + titlePage("# Bravo\n\ntitle\n\n## Charlie {-}") + "delta\n\n" + pageBreak + "# Echo\n"
	for _, tc := range []struct {
		counts        bool
		bravo, charly string // the ends of the entries
		echo          string
	}{{false, "", "", "3"}, {true, "2", "2", "4"}} {
		for _, leader := range []string{"none", "dots"} {
			t.Run(fmt.Sprintf("counts %t, leader %s", tc.counts, leader), func(t *testing.T) {
				t.Parallel()
				layout := smallPage + headerFooter(map[string]string{"left": "ch: {chapter}"}, map[string]string{"center": "{page}"}) +
					"  toc: { leader: " + leader + " }\n" + countsLayout(tc.counts)
				pages := smallPages(t, elementProject(t, src, layout, nil))
				if len(pages) != 4 {
					t.Fatalf("%d pages, want 4", len(pages))
				}
				lines := strings.Split(pages[0].body, "\n")
				want := []struct{ title, page string }{{"1. Alfa", "1"}, {"2. Bravo", tc.bravo}, {"Charlie", tc.charly}, {"3. Echo", tc.echo}}
				if len(lines) != len(want)+2 || lines[0] != "Contents" || lines[len(lines)-1] != "1. Alfa" {
					t.Fatalf("the first page is\n%s\nwant the title, 4 entries and the heading 1. Alfa", pages[0].body)
				}
				for i, w := range want {
					rest, ok := strings.CutPrefix(lines[i+1], w.title)
					if hasLeader := strings.Count(rest, ".") > 3; !ok || hasLeader != (leader == "dots") || strings.Trim(rest, " .") != w.page {
						t.Errorf("entry %d is %q, want %q, the leader (%s) and the page number %q", i+1, lines[i+1], w.title, leader, w.page)
					}
				}
				if got := pages[1].body; got != "2. Bravo\ntitle\nCharlie" {
					t.Errorf("the title page is\n%s", got)
				}
				wantPages(t, "header", pages, headerOf, "ch: Contents", "", "ch: Bravo", "ch: Echo")
			})
		}
	}
}

// Acceptance: a title page starts a new page unless the current one is empty, and what
// follows starts on the next page. There is no blank page around it. An empty title
// page prints nothing.
func TestIntegrationTitlePagePlacement(t *testing.T) {
	realTypst(t)
	title := titlePage("title")
	const empty, pages = "::: {.titlepage}\n:::\n\n", "{pages format=arabic start=7}\n\n"
	for _, tc := range []struct {
		name, src string
		want      []string // the text of every page
	}{
		{"alone", title, []string{"title"}},
		{"at the start", title + "alfa\n", []string{"title", "alfa"}},
		{"in the middle", "alfa\n\n" + title + "bravo\n", []string{"alfa", "title", "bravo"}},
		{"at the end", "alfa\n\n" + title, []string{"alfa", "title"}},
		{"two in a row", "alfa\n\n" + title + title + "bravo\n", []string{"alfa", "title", "title", "bravo"}},
		{"before a heading and a list", title + "# bravo {-}\n\n- charlie\n\n" + title + "- delta\n", []string{"title", "bravo\n● charlie", "title", "● delta"}},

		{"{pagebreak} before", "alfa\n\n" + pageBreak + title, []string{"alfa", "title"}},
		{"{pagebreak} after", title + pageBreak + "alfa\n", []string{"title", "alfa"}},
		{"{pagebreak} before, between and after", "alfa\n\n" + pageBreak + title + pageBreak + title + pageBreak + "bravo\n",
			[]string{"alfa", "title", "title", "bravo"}},
		// Only the break directly after the title page is the one of the title page.
		{"two {pagebreak} after", title + pageBreak + pageBreak + "alfa\n", []string{"title", "", "alfa"}},
		{"{pagebreak} at the start", pageBreak + title, []string{"", "title"}},

		{"{pages} before", "alfa\n\n" + pages + title + "bravo\n", []string{"alfa", "title", "bravo"}},
		{"{pages} at the start", pages + title + "alfa\n", []string{"title", "alfa"}},
		{"{pages} after", "alfa\n\n" + title + pages + "bravo\n", []string{"alfa", "title", "bravo"}},
		{"{pages} and {pagebreak} after", title + pages + pageBreak + "alfa\n", []string{"title", "", "alfa"}},
		{"{pagebreak} and {pages} after", title + pageBreak + pages + "alfa\n", []string{"title", "alfa"}},
		// A directive that ends the document starts a page (INV-PAGE-2), as after text.
		{"{pagebreak} after, at the end", title + pageBreak, []string{"title", ""}},
		{"{pages} after, at the end", title + pages, []string{"title", ""}},

		{"empty", "alfa\n\n" + empty + "bravo\n", []string{"alfa\nbravo"}},
		{"empty at the start and at the end", empty + "alfa\n\n" + empty, []string{"alfa"}},
		{"only empty divs in it", "alfa\n\n" + titlePage("::: {.abstract}\n::: {.quote}\n:::\n:::\n\n::: {.abstract}\n:::") + "bravo\n", []string{"alfa\nbravo"}},
		{"empty div after it", title + "::: {.abstract}\n:::\n\n" + pageBreak + "alfa\n", []string{"title", "alfa"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := smallPages(t, elementProject(t, tc.src, smallPage+headerFooter(nil, nil), nil))
			wantPages(t, "text", got, bodyOf, tc.want...)
		})
	}

	t.Run("the text after it has no gap and keeps its offset", func(t *testing.T) {
		t.Parallel()
		// The title page has the full text width under a level-2 heading too, and the
		// base of the heading applies again after it, whatever heading is in it.
		src := "alfa\n\n## x {-}\n\nbravo\n\n" + titlePage("charlie\n\n### delta {-}\n\necho") + "foxtrot\n\n- golf\n"
		dir := elementProject(t, src, smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n", map[string]string{
			"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, " +
				"spacing: { before_same: 11pt, before_other: 12pt, after_same: 13pt, after_other: 14pt } }\n  titlepage: { valign: top }\n",
		})
		got := smallPages(t, dir)
		wantPages(t, "text", got, bodyOf, "alfa\nx\nbravo", "charlie\ndelta\necho", "foxtrot\n● golf")
		for i, offsets := range [][]float64{{0, 20, 20}, {0, 40, 40}, {20, 20}} {
			wantPt(t, fmt.Sprintf("first line of page %d", i+1), got[i].lines[0][0].bottom, got[0].lines[0][0].bottom)
			for j, x := range offsets {
				wantPt(t, "start of "+got[i].lines[j].text(), got[i].lines[j].from(), smallLeft+x)
			}
		}
	})
}

// Acceptance: the title page is a box as high as the page body, and valign places its
// content in it: at the top, in the middle (the default of base) or at the bottom,
// between the border and the padding. Border and background are those of the page body.
func TestINV_PAGE_5(t *testing.T) {
	realTypst(t)
	const border, padding, gap = 3, 7, 6
	const height = 2*lineHeight + gap // of the content
	for _, tc := range []struct {
		valign string
		top    float64 // of the content
	}{
		{"top", smallTop + border + padding},
		{"center", (smallTop + smallBottom - height) / 2},
		{"", (smallTop + smallBottom - height) / 2},
		{"bottom", smallBottom - border - padding - height},
	} {
		t.Run("title page, valign "+tc.valign, func(t *testing.T) {
			t.Parallel()
			style := fmt.Sprintf("  titlepage: { border: { width: %dpt }, padding: %dpt, font: { background: \"#ffff00\" }, spacing: { after_same: %dpt }", border, padding, gap)
			if tc.valign != "" {
				style += ", valign: " + tc.valign
			}
			dir := elementProject(t, "alfa\n\n"+titlePage("bravo\n\ncharlie")+"delta\n", smallPage+headerFooter(nil, nil),
				map[string]string{"styles.yml": serif10 + style + " }\n"})
			pages := smallPages(t, dir)
			wantPages(t, "text", pages, bodyOf, "alfa", "bravo\ncharlie", "delta")
			// From the bottom of a line box to the lower edge of its words.
			below := pages[0].lines[0][0].bottom - smallTop - lineHeight
			bravo, charlie := pages[1].lines[0], pages[1].lines[1]
			wantPt(t, "top of the content", bravo[0].bottom-below-lineHeight, tc.top)
			wantPt(t, "bottom of the content", charlie[0].bottom-below, tc.top+height)
			wantPt(t, "start of the content", bravo.from(), smallLeft+border+padding)
			wantPt(t, "start of the page after it", pages[2].lines[0].from(), smallLeft)

			img := renderedPages(t, dir)[1]
			wantRules(t, img, smallRules(border, smallTop, smallBottom-border))
			fill := pixelBox(img, isYellow)
			wantBox(t, "background", fill, box{smallLeft + border, smallRight - border, smallTop + border, smallBottom - border})
		})
	}

	// A box that is not a title page is as high as its content, so valign changes
	// nothing. Its values are accepted.
	t.Run("box", func(t *testing.T) {
		t.Parallel()
		src := "alfa\n\n"
		styles := serif10
		for _, valign := range []string{"top", "center", "bottom"} {
			styles += "  " + valign + ": { based_on: body, kind: box, border: { width: 2pt }, padding: 5pt, valign: " + valign + " }\n"
			src += "::: {." + valign + "}\nbravo\n:::\n\ncharlie\n\n"
		}
		pages := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": styles}))
		wantPages(t, "text", pages, bodyOf, "alfa"+strings.Repeat("\nbravo\ncharlie", 3))
		const step = lineHeight + 6 // the gap of the base styles
		y := pages[0].lines[0][0].bottom
		for i, l := range pages[0].lines[1:] {
			y += step + 7 // border and padding, above the content and then below it
			wantPt(t, fmt.Sprintf("line %d, %s", i+2, l.text()), l[0].bottom, y)
		}
	})
}

// valign of table_header and table_cell in rows of unequal height: the short cell is
// aligned with the first line of the long one, its middle or its last line. The look
// of the table stays the same when the styles are boxes (doc 04, Spacing model).
func TestINV_PAGE_5_TableCells(t *testing.T) {
	realTypst(t)
	const words = 65 // of a long cell
	long := func(word string) string { return strings.TrimSpace(strings.Repeat(word+" ", words)) }
	src := "| ha | " + long("hb") + " |\n|---|---|\n| ca | " + long("cb") + " |\n\n: {-}\n"
	for _, tc := range []struct{ header, cell string }{{"top", "center"}, {"center", "bottom"}, {"bottom", "top"}} {
		t.Run("header "+tc.header+", cells "+tc.cell, func(t *testing.T) {
			t.Parallel()
			var first []pdfLine
			for _, boxed := range []string{"", ", kind: box, border: { width: 5pt }, padding: 20pt"} {
				dir := elementProject(t, src, smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": serif10 +
					"  table_cell: { font: { size: 10pt }, valign: " + tc.cell + boxed + " }\n  table_header: { valign: " + tc.header + " }\n"})
				lines := smallPages(t, dir)[0].lines
				found := map[string][]pdfWord{}
				for _, l := range lines {
					for _, w := range l {
						found[w.text] = append(found[w.text], w)
					}
				}
				for _, row := range []struct{ short, long, valign string }{{"ha", "hb", tc.header}, {"ca", "cb", tc.cell}} {
					short, long := found[row.short], found[row.long]
					if len(short) != 1 || len(long) != words || long[words-1].bottom-long[0].bottom < 2*lineHeight {
						t.Fatalf("the row of %s needs one word next to three lines:\n%s", row.short, textOf(lines))
					}
					from, to := long[0].bottom, long[words-1].bottom
					want := map[string]float64{"top": from, "center": (from + to) / 2, "bottom": to}
					wantPt(t, row.short+", valign "+row.valign, short[0].bottom, want[row.valign])
				}
				if first == nil {
					first = lines
				} else if fmt.Sprint(lines) != fmt.Sprint(first) {
					t.Errorf("a table_cell of kind box changes the table:\n%v\nwant:\n%v", lines, first)
				}
			}
		})
	}
}

// Content that is too tall for one page continues on the next ones, all without header
// and footer. valign has no effect, and each of the pages counts or is skipped.
func TestIntegrationTallTitlePage(t *testing.T) {
	realTypst(t)
	const paragraphs = 30
	var words []string
	for i := 1; i <= paragraphs; i++ {
		words = append(words, fmt.Sprintf("word%02d", i))
	}
	for _, counts := range bothCounts {
		for _, valign := range []string{"center", "bottom"} {
			t.Run(fmt.Sprintf("counts %t, valign %s", counts, valign), func(t *testing.T) {
				t.Parallel()
				text := map[string]string{"center": "{page} of {pages}"}
				dir := elementProject(t, "alfa\n\n"+titlePage(strings.Join(words, "\n\n"))+"omega\n",
					smallPage+headerFooter(text, text)+countsLayout(counts),
					map[string]string{"styles.yml": serif10 + "  titlepage: { valign: " + valign + " }\n"})
				pages := smallPages(t, dir)
				n := len(pages)
				if n < 5 {
					t.Fatalf("%d pages, the test needs a title page of 3", n)
				}
				last := "2"
				if counts {
					last = fmt.Sprint(n)
				}
				numbers := make([]string, n)
				numbers[0], numbers[n-1] = "1 of "+last, last+" of "+last
				wantPages(t, "header", pages, headerOf, numbers...)
				wantPages(t, "footer", pages, footerOf, numbers...)
				var got []string
				for i, p := range pages[1 : n-1] {
					got = append(got, strings.Split(p.body, "\n")...)
					wantPt(t, fmt.Sprintf("first line of page %d", i+2), p.lines[0][0].bottom, findText(t, pages[0].lines, "alfa")[0].bottom)
				}
				if strings.Join(got, " ") != strings.Join(words, " ") || pages[0].body != "alfa" || pages[n-1].body != "omega" {
					t.Errorf("the title page has %q; page 1 has %q and the last one %q", got, pages[0].body, pages[n-1].body)
				}
			})
		}
	}
}

// An image in a title page or in another box is reduced to the height of the page
// inside the border and the padding, like outside of it (doc 03, Figures). Content that
// is measured without a height limit would leave it too tall.
//
// The same holds for a block quote (doc 06, Open point): without keep_together also after
// other text, with keep_together when the image is its only block.
func TestIntegrationTallImageInDiv(t *testing.T) {
	realTypst(t)
	const area = smallBottom - smallTop
	const boxed = "  titlepage: { border: { width: 3pt }, padding: 7pt }\n"
	const panel = "  panel: { based_on: body, kind: box, border: { width: 3pt }, padding: 7pt, valign: top }\n"
	const keptQuote = "  quote: { keep_together: true }\n"
	for _, tc := range []struct {
		name, div, styles, content string
		texts                      []string // of the pages of the div
		inset, height              float64  // height of the image; 0: less than the page, because of the caption
	}{
		{"title page", "titlepage", "", "![](tall.png){-}", []string{""}, 0, area},
		{"title page with border and padding", "titlepage", boxed, "![](tall.png){-}", []string{""}, 10, area - 20},
		{"title page, given width", "titlepage", boxed, "![](tall.png){- width=100%}", []string{""}, 10, area - 20},
		{"title page, caption", "titlepage", boxed, "![bravo](tall.png)", []string{"Figure 0.1. bravo"}, 10, 0},
		// The figure is not reduced for the text before it, so the page continues.
		{"title page, text before", "titlepage", "", "bravo\n\n![](tall.png){-}", []string{"bravo", ""}, 0, area},
		{"box", "panel", panel, "![](tall.png){-}", []string{""}, 10, area - 20},
		{"box, caption", "panel", panel, "![bravo](tall.png)", []string{"Figure 0.1. bravo"}, 10, 0},
		{"quote, text before", "quote", "", "bravo\n\n![](tall.png){-}", []string{"bravo", ""}, 0, area},
		{"quote, keep_together", "quote", keptQuote, "![](tall.png){-}", []string{""}, 0, area},
		{"quote, keep_together, caption", "quote", keptQuote, "![bravo](tall.png)", []string{"Figure 0.1. bravo"}, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			block, left := "::: {."+tc.div+"}\n"+tc.content+"\n:::\n", smallLeft
			if tc.div == "quote" {
				block, left = quoted(tc.content), smallLeft+20
			}
			dir := elementProject(t, "alfa\n\n"+pageBreak+block+"\nomega\n", smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n",
				map[string]string{"styles.yml": serif10 + tc.styles, "tall.png": redPNG(t, 300, 900)})
			pages := smallPages(t, dir)
			wantPages(t, "text", pages, bodyOf, append(append([]string{"alfa"}, tc.texts...), "omega")...)
			last := len(pages) - 2 // of the div
			var images []box
			for i, img := range renderedPages(t, dir) {
				boxes := redBoxes(img)
				if len(boxes) > 0 && i != last {
					t.Errorf("an image on page %d, want it on page %d", i+1, last+1)
				}
				images = append(images, boxes...)
			}
			if len(images) != 1 {
				t.Fatalf("%d images, want 1", len(images))
			}
			img := images[0]
			height := img.bottom - img.top
			wantPixels(t, "width of the image", img.right-img.left, height/3)
			wantPixels(t, "middle of the image", (img.left+img.right)/2, (left+smallRight)/2)
			if tc.height > 0 {
				wantPixels(t, "top of the image", img.top, smallTop+tc.inset)
				wantPixels(t, "height of the image", height, tc.height)
				return
			}
			// The image and its caption fill the page.
			caption := pages[last].lines[0]
			below := pages[0].lines[0][0].bottom - smallTop - lineHeight
			wantPixels(t, "top of the image", img.top, smallTop+tc.inset)
			if end := caption[0].bottom - below; caption[0].bottom < img.bottom || math.Abs(end-(smallBottom-tc.inset)) > 1 {
				t.Errorf("the caption ends at %.1fpt, want it below the image, at %.1fpt", end, smallBottom-tc.inset)
			}
		})
	}
}
