package cli

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Tests for task 029: figures and unbreakable blocks in columns and boxes, in particular
// in a .columns div that starts below the top of a page (doc 03, Figures; doc 05, Layout
// model; doc 06, INV-PAGE-6; doc 08, How blocks are drawn).

// inColumns is the source of a .columns div with two columns.
func inColumns(content string) string { return "::: {.columns n=2}\n" + content + ":::\n\n" }

// inPanel is the source of a div with the style panel of panelStyle.
func inPanel(content string) string { return "::: {.panel}\n" + content + ":::\n\n" }

const (
	panelStyle = "  panel: { based_on: body, kind: box, border: { width: 3pt }, padding: 7pt, valign: top }\n"
	panelInset = 10.0 // border and padding

	captionHeight = 4 + lineHeight // of a caption of one line, with the gap above it

	a5Entry    = "page: a5"
	smallEntry = "page: { width: 400pt, height: 300pt }, margins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }"
)

// textArea is the area of a page inside its margins, in pt.
type textArea struct{ left, top, width, height float64 }

var (
	a5Area    = textArea{pageLeft, pageTop, 98 / 25.4 * 72, 160 / 25.4 * 72}
	smallArea = textArea{smallLeft, smallTop, smallRight - smallLeft, smallBottom - smallTop}
)

func fillers(n int) string { return strings.Repeat("filler\n\n", n) }

// The space that is left on the page does not count for the size of an image (doc 03,
// Figures, Height), also in a .columns div that starts in the middle of a page: a figure
// that does not fit there keeps the size that it has at the top of a page, and is on the
// next page together with its caption.
func TestIntegrationFigureInColumns(t *testing.T) {
	realTypst(t)
	// After the first number of lines the figure fits, after the others it does not.
	a5Lines, smallLines := []int{0, 22, 26}, []int{0, 6, 11}
	for _, tc := range []struct {
		name, layout string
		src          func(figure string) string // what stands after the lines
		area         textArea                   // of the page
		width        float64                    // of the innermost column
		inset        float64                    // of the boxes around the figure
		lines        []int
		// Where the figure is after the lines, if not at the left edge of the next page:
		// the distance of its column from the left edge on the same page.
		beside float64
	}{
		{name: "first column", src: inColumns, area: a5Area, width: columnWidth(a5Area.width, 2, 10), lines: a5Lines},
		{name: "second column", src: func(f string) string { return inColumns("alfa\n\n{colbreak}\n\n" + f) },
			area: a5Area, width: columnWidth(a5Area.width, 2, 10), lines: a5Lines},
		{name: "box in columns", src: func(f string) string { return inColumns(inPanel(f)) },
			area: a5Area, width: columnWidth(a5Area.width, 2, 10) - 2*panelInset, inset: panelInset, lines: a5Lines},
		{name: "columns in a box", src: func(f string) string { return inPanel(inColumns(f)) },
			area: a5Area, width: columnWidth(a5Area.width-2*panelInset, 2, 10), inset: panelInset, lines: a5Lines},
		{name: "box in columns in a box", src: func(f string) string { return inPanel(inColumns(inPanel(f))) },
			area: a5Area, width: columnWidth(a5Area.width-2*panelInset, 2, 10) - 2*panelInset, inset: 2 * panelInset, lines: a5Lines},
		{name: "columns in columns", src: func(f string) string { return inColumns(inColumns(f)) },
			area: a5Area, width: columnWidth(columnWidth(a5Area.width, 2, 10), 2, 10), lines: a5Lines},
		{name: "small page layout", layout: smallEntry, src: inColumns, area: smallArea, width: columnWidth(smallArea.width, 2, 10), lines: smallLines},
		{name: "document columns", layout: a5Entry + ", columns: 2", src: func(f string) string { return f }, area: a5Area,
			width: columnWidth(a5Area.width, 2, 10), lines: a5Lines, beside: columnWidth(a5Area.width, 2, 10) + 15},
		{name: "columns in document columns", layout: a5Entry + ", columns: 2", src: inColumns, area: a5Area,
			width: columnWidth(columnWidth(a5Area.width, 2, 10), 2, 10), lines: a5Lines, beside: columnWidth(a5Area.width, 2, 10) + 15},
	} {
		// The first image keeps its natural size, if the column is wide enough. The second
		// one is limited by the height of the page body.
		for _, natural := range [][2]float64{{93, 279}, {60, 900}} {
			for _, n := range tc.lines {
				t.Run(fmt.Sprintf("%s, image %gx%g, %d lines before", tc.name, natural[0], natural[1], n), func(t *testing.T) {
					t.Parallel()
					// Entries with other values than the document, so the height is that of the
					// active layout. Without an entry the document itself is a5.
					layout, src, first := "page: a5\n"+headerFooter(nil, nil), "", 0
					if tc.layout != "" {
						layout = "page: { width: 500pt, height: 350pt }\nmargins: { top: 20pt, bottom: 30pt }\n" + headerFooter(nil, nil) +
							pageLayouts("active: { "+strings.Replace(tc.layout, a5Entry, a5Entry+", margins: { top: 25mm, bottom: 25mm }", 1)+" }")
						src, first = "start\n\n{layout active}\n\n", 1
					}
					src += fillers(n) + tc.src("![Bx](tall.png)\n") + "omega\n"
					dir := elementProject(t, src, layout, map[string]string{
						"styles.yml": serif10 + panelStyle, "tall.png": redPNG(t, int(natural[0]), int(natural[1])),
						"locales/en.yml": "names: { figure: Fig }\n", // the caption is one line in the narrowest column too
					})
					pages := buildPages(t, dir, tc.area.top, 60)

					page, offset := first, 0.0
					switch {
					case n > 0 && tc.beside > 0:
						offset = tc.beside
					case n > 0:
						page++
					}
					second := 0.0 // the figure is in the second column at the top of the page
					if tc.name == "second column" && n == 0 {
						second = tc.width + 15
					}
					scale := min(1, tc.width/natural[0], (tc.area.height-2*tc.inset-captionHeight)/natural[1])
					width, height := natural[0]*scale, natural[1]*scale

					var images []box
					for i, boxes := range renderedImages(t, dir) {
						for _, b := range boxes {
							images = append(images, b)
							if i != page {
								t.Errorf("the image is on page %d, want page %d", i+1, page+1)
							}
						}
					}
					if len(images) != 1 {
						t.Fatalf("%d images, want 1", len(images))
					}
					got := images[0]
					wantPixels(t, "width of the image", got.right-got.left, width)
					wantPixels(t, "height of the image", got.bottom-got.top, height)
					wantPixels(t, "top of the image", got.top, tc.area.top+tc.inset)
					left := tc.area.left + offset + second + tc.inset
					wantPixels(t, "middle of the image", (got.left+got.right)/2, left+tc.width/2)

					captions := 0
					for i, p := range pages {
						for _, l := range p.lines {
							for j, w := range l {
								if w.text != "Bx" {
									continue
								}
								captions++
								if i != page || w.bottom < got.bottom || w.bottom > got.bottom+captionHeight+1 {
									t.Errorf("the caption is at %.1fpt on page %d, want it below the image, which ends at %.1fpt on page %d", w.bottom, i+1, got.bottom, page+1)
								}
								if j < 2 || lineText(l[j-2:j+1]) != "Fig 0.1. Bx" {
									t.Errorf("the line of the caption is %q", l.text())
								}
							}
						}
					}
					if captions != 1 {
						t.Errorf("the caption is printed %d times, want once", captions)
					}
				})
			}
		}
	}
}

// A figure that is too tall for a page fits into a box with keep_together: the image is as
// high as the page body without the borders and the padding of the boxes and without the
// caption (doc 03, Figures, Height), whatever the margins are.
func TestIntegrationTallFigureInKeptBox(t *testing.T) {
	realTypst(t)
	for _, margins := range []struct {
		name                     string
		top, bottom, left, right float64
	}{
		{"four different margins", 40, 60, 50, 70}, {"all margins equal", 50, 50, 50, 50}, {"margins equal in pairs", 40, 40, 70, 70},
	} {
		for _, tc := range []struct {
			name  string
			src   func(figure string) string
			inset float64
			width func(area float64) float64
		}{
			{"box", inPanel, panelInset, func(w float64) float64 { return w }},
			{"box in a box", func(f string) string { return inPanel(inPanel(f)) }, 2 * panelInset, func(w float64) float64 { return w }},
			{"box in columns", func(f string) string { return inColumns(inPanel(f)) }, panelInset, func(w float64) float64 { return columnWidth(w, 2, 10) }},
		} {
			for _, n := range []int{0, 5} {
				t.Run(fmt.Sprintf("%s, %s, %d lines before", margins.name, tc.name, n), func(t *testing.T) {
					t.Parallel()
					layout := fmt.Sprintf("page: { width: 400pt, height: 300pt }\nmargins: { top: %gpt, bottom: %gpt, left: %gpt, right: %gpt }\n",
						margins.top, margins.bottom, margins.left, margins.right) + headerFooter(nil, nil)
					dir := elementProject(t, fillers(n)+tc.src("![Bravo](tall.png)\n")+"omega\n", layout, map[string]string{
						"styles.yml": serif10 + strings.Replace(panelStyle, "valign: top", "valign: top, keep_together: true", 1),
						"tall.png":   redPNG(t, 60, 900),
					})
					pages := buildPages(t, dir, margins.top, margins.bottom)
					page := min(n, 1)
					var found []box
					for i, boxes := range renderedImages(t, dir) {
						if len(boxes) > 0 && i != page {
							t.Errorf("an image is on page %d, want page %d", i+1, page+1)
						}
						found = append(found, boxes...)
					}
					if len(found) != 1 {
						t.Fatalf("%d images, want 1", len(found))
					}
					got, body := found[0], 300-margins.top-margins.bottom
					wantPixels(t, "top of the image", got.top, margins.top+tc.inset)
					wantPixels(t, "height of the image", got.bottom-got.top, body-2*tc.inset-captionHeight)
					wantPixels(t, "width of the image", got.right-got.left, (body-2*tc.inset-captionHeight)/15)
					wantPixels(t, "middle of the image", (got.left+got.right)/2, margins.left+tc.width(400-margins.left-margins.right)/2)
					caption := findText(t, pages[page].lines, "Figure 0.1. Bravo")
					if b := caption[0].bottom; b < got.bottom || b > got.bottom+captionHeight+1 {
						t.Errorf("the caption is at %.1fpt, want it directly below the image, which ends at %.1fpt", b, got.bottom)
					}
				})
			}
		}
	}
}

// mark is a word of a test block, with its page from 0.
type mark struct {
	page int
	pdfWord
}

// marksOf returns the words that start with prefix, in the order of their numbers from 1.
// Each must be printed at most once; it returns those before the first missing one, and
// how many are printed in all.
func marksOf(t *testing.T, pages []printedPage, prefix string) (marks []mark, printed int) {
	t.Helper()
	found := map[string]mark{}
	for i, p := range pages {
		for _, l := range p.lines {
			for _, w := range l {
				if strings.HasPrefix(w.text, prefix) {
					if _, ok := found[w.text]; ok {
						t.Errorf("%s is printed twice", w.text)
					}
					found[w.text] = mark{i, w}
				}
			}
		}
	}
	for {
		m, ok := found[fmt.Sprintf("%s%d", prefix, len(marks)+1)]
		if !ok {
			return marks, len(found)
		}
		marks = append(marks, m)
	}
}

// wantInOrder checks that every word is on the line of the one before it, to its right, or
// on a line below that does not overlap it, on one page and inside the text area.
func wantInOrder(t *testing.T, what string, marks []mark, bottom float64) {
	t.Helper()
	outside, overlap := false, false // only the first word of each problem is reported
	for i, m := range marks {
		if m.bottom > bottom+2 && !outside {
			outside = true
			t.Errorf("%s: %s ends at %.1fpt, below the text area, which ends at %.1fpt", what, m.text, m.bottom, bottom)
		}
		if i == 0 {
			continue
		}
		before := marks[i-1]
		down := m.bottom - before.bottom
		if m.page != before.page {
			t.Errorf("%s: %s is on page %d and %s on page %d, want one page", what, before.text, before.page+1, m.text, m.page+1)
		} else if sameLine := math.Abs(down) < 0.1 && m.from > before.to; !sameLine && down < lineHeight-0.1 && !overlap {
			overlap = true
			t.Errorf("%s: %s is %.1fpt below %s, so the lines overlap", what, m.text, down, before.text)
		}
	}
}

// A block with keep_together in a .columns div that starts below the top of a page moves
// as a whole when it does not fit, also from the last column: it is on one page, its lines
// do not overlap and nothing is lost (doc 08, How blocks are drawn).
func TestINV_PAGE_6_ColumnsBlocks(t *testing.T) {
	realTypst(t)
	const words, first, last = 24, 1, 11 // a page has 12 lines
	for _, tc := range []struct {
		name, style string
		block       func(words []string) string
	}{
		{"div with paragraphs", "  solid: { based_on: body, keep_together: true }\n",
			func(w []string) string { return "::: {.solid}\n" + strings.Join(w[:6], "\n\n") + "\n:::" }},
		{"div with a long paragraph", "  solid: { based_on: body, keep_together: true }\n",
			func(w []string) string { return "::: {.solid}\n" + strings.Join(w, " ") + "\n:::" }},
		{"box", "  solid: { based_on: body, keep_together: true, kind: box, border: { width: 1pt }, padding: 2pt, valign: top }\n",
			func(w []string) string { return "::: {.solid}\n" + strings.Join(w, " ") + "\n:::" }},
		{"paragraph", "  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, keep_together: true }\n",
			func(w []string) string { return strings.Join(w, " ") }},
		{"heading", "  h2: { font: { size: 10pt }, keep_together: true }\n",
			func(w []string) string { return "## " + strings.Join(w, " ") + " {-}" }},
		{"list item", "  list_item: { keep_together: true }\n", func(w []string) string { return "- " + strings.Join(w, " ") }},
	} {
		for _, column := range []string{"first", "last"} {
			t.Run(tc.name+", "+column+" column", func(t *testing.T) {
				t.Parallel()
				var src strings.Builder
				for n := first; n <= last; n++ {
					if n > first {
						src.WriteString(pageBreak)
					}
					var w []string
					for i := 1; i <= words; i++ {
						w = append(w, fmt.Sprintf("k%dw%d", n, i))
					}
					content := tc.block(w) + "\n\n"
					if column == "last" {
						content = "alfa\n\n{colbreak}\n\n" + content
					}
					fmt.Fprintf(&src, "%s%s\n\nk%dz1\n\n", fillers(n), inColumns(content), n)
				}
				styles := serif10 + tc.style
				if strings.HasPrefix(tc.style, "  body:") {
					styles = "styles:\n" + tc.style
				}
				pages := smallPages(t, elementProject(t, src.String(), smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": styles}))
				want := words
				if tc.name == "div with paragraphs" {
					want = 6
				}
				moved := 0
				for n := first; n <= last; n++ {
					what := fmt.Sprintf("after %d lines", n)
					marks, printed := marksOf(t, pages, fmt.Sprintf("k%dw", n))
					if len(marks) != want || printed != want {
						t.Errorf("%s: %d words are printed, %d without a gap from the first one; want %d", what, printed, len(marks), want)
						continue
					}
					wantInOrder(t, what, marks, smallBottom)
					after, _ := marksOf(t, pages, fmt.Sprintf("k%dz", n))
					if len(after) != 1 {
						t.Errorf("%s: the text after the div is lost", what)
						continue
					}
					end := marks[len(marks)-1]
					if after[0].page < end.page || after[0].page == end.page && after[0].bottom < end.bottom+lineHeight-0.1 {
						t.Errorf("%s: the text after the div is at %.1fpt on page %d, want it below the block, which ends at %.1fpt on page %d",
							what, after[0].bottom, after[0].page+1, end.bottom, end.page+1)
					}
					if marks[0].bottom < smallTop+20 {
						moved++
					}
				}
				if !t.Failed() && (moved == 0 || moved == last-first+1) {
					t.Errorf("%d of %d blocks are at the top of a page; the test needs some that move and some that do not", moved, last-first+1)
				}
			})
		}
	}
}

// Known limit (doc 06, Open point): a keep_together block that is taller than the page body
// starts on a new page, and the part below the end of the page is lost without a message.
// buildPages checks that there is no message.
func TestIntegrationKeptBlockTooTall(t *testing.T) {
	realTypst(t)
	const words = 40 // paragraphs; a page has 12
	for _, kind := range []string{"paragraph", "box"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			style, inset := "  solid: { based_on: body, keep_together: true }\n", 0.0
			if kind == "box" {
				style, inset = "  solid: { based_on: body, keep_together: true, kind: box, border: { width: 1pt }, padding: 2pt, valign: top }\n", 3
			}
			src := "alfa\n\n::: {.solid}\n"
			for i := 1; i <= words; i++ {
				src += fmt.Sprintf("w%d\n\n", i)
			}
			pages := smallPages(t, elementProject(t, src+":::\n", smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": serif10 + style}))
			marks, printed := marksOf(t, pages, "w")
			t.Logf("%d pages, %d words, the first %d without a gap", len(pages), printed, len(marks))
			if len(marks) == 0 {
				t.Fatal("nothing of the block is printed")
			}
			if first := marks[0]; first.page != 1 {
				t.Errorf("the block starts on page %d, want page 2", first.page+1)
			}
			wantPt(t, "first line of the block", marks[0].bottom, findText(t, pages[0].lines, "alfa")[0].bottom+inset)
			visible := 0
			for _, m := range marks {
				if m.page == 1 && m.bottom <= 300 {
					visible++
				}
			}
			if visible < 11 || visible >= words {
				t.Errorf("%d paragraphs of the block are visible, want those of one page", visible)
			}
			wantInOrder(t, "block", marks[:visible], 300)
			for _, m := range marks[visible:] {
				if m.bottom <= 300 {
					t.Errorf("%s is printed on page %d, but the part below the end of the page is lost", m.text, m.page+1)
				}
			}
		})
	}
}

// A .columns div as first block of a list item stands below the marker, and all its
// blocks, also the first one, start at the offset of the item, not at its text (doc 05,
// Layout model). So blocks side by side and one below the other are aligned.
func TestIntegrationColumnsFirstInItem(t *testing.T) {
	realTypst(t)
	const styles = serif10 + "  figure: { align: left }\n  table: { align: left }\n  equation: { align: left }\n  caption: { align: left }\n  note: { based_on: body }\n"
	const cb = "{colbreak}\n\n"
	const image = "![](fig.png){-}\n\n"
	second := columnWidth(smallRight-smallLeft, 2, 10) + 15 // start of the second column
	for _, tc := range []struct {
		name, content string
		// The words of the two columns that start a line; img is the image, cell the table.
		columns [2][]string
	}{
		{"two figures side by side", image + cb + image, [2][]string{{"img"}, {"img"}}},
		{"figure, then paragraph", image + "alfa\n\n", [2][]string{{"img", "alfa"}, nil}},
		{"paragraph, then figure", "alfa\n\n" + image, [2][]string{{"alfa", "img"}, nil}},
		{"paragraphs side by side", "alfa\n\n" + cb + "bravo\n\n", [2][]string{{"alfa"}, {"bravo"}}},
		{"two equations side by side", "$$ \"alfa\" $$ {-}\n\n" + cb + "$$ \"bravo\" $$ {-}\n\n", [2][]string{{"alfa"}, {"bravo"}}},
		{"styled divs, one below the other", "::: {.note}\nalfa\n:::\n\n::: {.note}\nbravo\n:::\n\n", [2][]string{{"alfa", "bravo"}, nil}},
		{"figure in columns in the columns", inColumns(image) + "alfa\n\n", [2][]string{{"img", "alfa"}, nil}},
		{"{colbreak} first", cb + image + "alfa\n\n", [2][]string{nil, {"img", "alfa"}}},
	} {
		for _, depth := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s, depth %d", tc.name, depth), func(t *testing.T) {
				t.Parallel()
				src, base, marker := "- ", 0.0, "●"
				indent := "  "
				if depth == 2 {
					src, base, marker, indent = "- outer\n\n  - ", 20, "○", "    "
				}
				content := strings.TrimSpace(inColumns(tc.content))
				src += strings.ReplaceAll(content, "\n", "\n"+indent) + "\n\nomega\n"
				dir := elementProject(t, src, smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n", map[string]string{"styles.yml": styles})
				pages := smallPages(t, dir)
				if len(pages) != 1 {
					t.Fatalf("%d pages, want 1", len(pages))
				}
				img := renderedPages(t, dir)[0]
				var below pdfWord
				for _, l := range pages[0].lines {
					if l[0].text == marker {
						below = l[0]
						if len(l) != 1 {
							t.Errorf("the line of the marker is %q, want the marker alone", l.text())
						}
					}
				}
				if below.text == "" {
					t.Fatalf("there is no marker:\n%s", textOf(pages[0].lines))
				}
				wantPt(t, "start of the marker", below.from, smallLeft+base)
				columns := columnLines(pages[0].lines, smallLeft, smallRight, 2)
				for i, starts := range tc.columns {
					x := smallLeft + base + float64(i)*second
					for _, start := range starts {
						what := fmt.Sprintf("start of %s in column %d", start, i+1)
						if start == "img" {
							got := redIn(img, smallLeft+float64(i)*140, smallLeft+float64(i+1)*140)
							wantPixels(t, what, got.left, x)
							if got.top < below.bottom-3 {
								t.Errorf("the image starts at %.1fpt, above the end of the marker line at %.1fpt", got.top, below.bottom)
							}
							continue
						}
						l := findText(t, columns[i], start)
						wantPixels(t, what, l.from(), x)
						if l[0].bottom < below.bottom+lineHeight-0.1 {
							t.Errorf("%s is not below the marker line", start)
						}
					}
				}
			})
		}
	}
}

// keep_with_next works only towards the next block of the same flow (doc 06, INV-PAGE-6).
// Known limit: a heading that is the last block of a .columns div or of a styled div can
// end a page alone. In the same flow it is kept with the next block in these divs too, also
// at the end of a column.
func TestINV_PAGE_6_DivEnd(t *testing.T) {
	realTypst(t)
	const off = "  h1: { keep_with_next: false }\n"
	const cb = "{colbreak}\n\n"
	mark := func(format string) func(n int) string {
		return func(n int) string { return fmt.Sprintf(strings.ReplaceAll(format, "FILL", fillers(n)), n) }
	}
	for _, tc := range []struct {
		name    string
		section func(n int) string
		columns int
		kept    bool
	}{
		{"last in columns", mark("FILL" + inColumns("alfa\n\n## k%[1]dh\n") + "k%[1]dn"), 1, false},
		{"alone in columns", mark("FILL" + inColumns("## k%[1]dh\n") + "k%[1]dn"), 1, false},
		{"last in a styled div", mark("FILL::: {.abstract}\nalfa\n\n## k%[1]dh\n:::\n\nk%[1]dn"), 1, false},

		{"in columns", mark("FILL" + inColumns("alfa\n\n## k%[1]dh\n\nk%[1]dn\n")), 2, true},
		{"in a styled div", mark("FILL::: {.abstract}\nalfa\n\n## k%[1]dh\n\nk%[1]dn\n:::"), 1, true},
		// The div starts below the top of the page, and the heading is at the column end.
		{"end of the first column", mark("alfa\n\n" + inColumns("FILL## k%[1]dh\n\nk%[1]dn\n")), 2, true},
		{"end of the last column", mark("alfa\n\n" + inColumns("bravo\n\n"+cb+"FILL## k%[1]dh\n\nk%[1]dn\n")), 2, true},
	} {
		for _, keep := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, keep_with_next %t", tc.name, keep), func(t *testing.T) {
				t.Parallel()
				styles := ""
				if !keep {
					styles = off
				}
				place := sectionPlaces(t, 1, tc.columns, styles, tc.section)
				var alone []int
				for n := firstKeep; n <= lastKeep; n++ {
					if place(n, "h") != place(n, "n") {
						alone = append(alone, n)
					}
				}
				switch {
				case keep && tc.kept && len(alone) > 0:
					t.Errorf("after %v lines the heading ends the page or column", alone)
				case keep && !tc.kept && len(alone) == 0:
					t.Error("no heading ends the page, but doc 06 says that it can; if it is kept now, change the doc and this test")
				case !keep && len(alone) == 0:
					t.Error("no heading ends the page or column, so the test shows nothing")
				}
			})
		}
	}
}
