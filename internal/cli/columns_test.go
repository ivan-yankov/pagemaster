package cli

import (
	"fmt"
	"image"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Tests for task 029: columns, {colbreak} and the keep rules of headings (doc 06,
// INV-PAGE-6 and INV-PAGE-7; D-55; backlog 004, S0.6).

// columnWidth is the width of one of n columns in an area of the given width. The gap
// between them is 1.5em of the body font size.
func columnWidth(area float64, n int, bodySize float64) float64 {
	return (area - float64(n-1)*1.5*bodySize) / float64(n)
}

// columnLines returns the lines of n columns between left and right. The columns are
// equally wide, so each is inside one n-th of the width, whatever the gap is.
func columnLines(lines []pdfLine, left, right float64, n int) [][]pdfLine {
	out := make([][]pdfLine, n)
	for _, l := range lines {
		parts := make([]pdfLine, n)
		for _, w := range l {
			i := min(max(int((w.from-left+0.1)/(right-left)*float64(n)), 0), n-1)
			parts[i] = append(parts[i], w)
		}
		for i, part := range parts {
			if len(part) > 0 {
				out[i] = append(out[i], part)
			}
		}
	}
	return out
}

// smallColumns returns the text of two columns of every page of smallPage. The page
// must have no header and footer.
func smallColumns(pages []printedPage) (texts [][2]string, lines [][][]pdfLine) {
	for _, p := range pages {
		columns := columnLines(p.lines, smallLeft, smallRight, 2)
		lines = append(lines, columns)
		texts = append(texts, [2]string{textOf(columns[0]), textOf(columns[1])})
	}
	return texts, lines
}

// redIn returns the box of the red pixels between two distances from the left edge.
func redIn(img image.Image, from, to float64) box {
	b := inkBox(img, isRed, from, to)
	return box{float64(b.Min.X) / renderScale, float64(b.Max.X) / renderScale, float64(b.Min.Y) / renderScale, float64(b.Max.Y) / renderScale}
}

// Acceptance: two columns for the document, for a page layout and for a .columns div.
// Figures and display equations are in the flow at their place in the source and span
// one column: an image of 100% is as wide as the column, and the number of an equation
// ends at the right edge of the column (backlog 004, S0.6). The configuration side is
// TestINV_PAGE_7_Config, the check of {colbreak} TestINV_PAGE_7_Colbreak.
func TestINV_PAGE_7(t *testing.T) {
	realTypst(t)
	const content = "alfa\n\n$$ \"bravo\" $$\n\n![charlie](fig.png){width=100%}\n\ndelta\n\n{colbreak}\n\n" +
		"echo\n\n$$ \"foxtrot\" $$\n\n![golf](fig.png){width=100%}\n\nhotel\n\n"
	base := smallPage + headerFooter(nil, nil)
	for _, tc := range []struct {
		name, src, layout string
		page              int      // of the columns, from 0
		texts             []string // of the pages without columns; "" for that of the columns
		around            bool     // text of one column stands above and below the columns
	}{
		{"document", content, base + "  columns: 2\n", 0, []string{""}, false},
		{"page layout", "before\n\n{layout two}\n\n" + content + "{layout default}\n\nafter\n", base + pageLayouts("two: { columns: 2 }"), 1,
			[]string{"before", "", "after"}, false},
		{"div", "before\n\n::: {.columns n=2}\n" + content + ":::\n\nafter\n", base, 0, []string{""}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, tc.src, tc.layout, nil)
			pages := smallPages(t, dir)
			if len(pages) != len(tc.texts) {
				t.Fatalf("%d pages, want %d", len(pages), len(tc.texts))
			}
			for i, want := range tc.texts {
				if i != tc.page && pages[i].body != want {
					t.Errorf("page %d has the text %q, want %q", i+1, pages[i].body, want)
				}
			}
			lines := pages[tc.page].lines
			if tc.around {
				n := len(lines)
				before, after := findText(t, lines, "before"), findText(t, lines, "after")
				if lineText(lines[0]) != "before" || lineText(lines[n-1]) != "after" {
					t.Fatalf("before and after are not above and below the columns:\n%s", textOf(lines))
				}
				wantPt(t, "start of the text above", before.from(), smallLeft)
				wantPt(t, "start of the text below", after.from(), smallLeft)
				lines = lines[1 : n-1]
			}
			columns := columnLines(lines, smallLeft, smallRight, 2)
			img := renderedPages(t, dir)[tc.page]
			const middle = (smallLeft + smallRight) / 2
			images := []box{redIn(img, 0, middle), redIn(img, middle, 400)}

			width := columnWidth(smallRight-smallLeft, 2, 10)
			for i, w := range []struct {
				texts       []string // above and below the elements
				formula     string
				number, cap string
				from, to    float64
			}{
				{[]string{"alfa", "delta"}, "bravo", "(0.1)", "Figure 0.1. charlie", smallLeft, smallLeft + width},
				{[]string{"echo", "hotel"}, "foxtrot", "(0.2)", "Figure 0.2. golf", smallRight - width, smallRight},
			} {
				name := fmt.Sprintf("column %d: ", i+1)
				first, last := findText(t, columns[i], w.texts[0]), findText(t, columns[i], w.texts[1])
				eq, caption, image := findEquation(t, columns[i], w.formula), findText(t, columns[i], w.cap), images[i]
				wantPixels(t, name+"start of the text", first.from(), w.from)
				wantPixels(t, name+"start of the last text", last.from(), w.from)
				if got := lineText(eq.number); got != w.number {
					t.Fatalf("%sthe number of the equation is %q, want %q", name, got, w.number)
				}
				wantPixels(t, name+"middle of the formula", middleOf(eq.formula), (w.from+w.to)/2)
				wantPixels(t, name+"right edge of the number", eq.number.to(), w.to)
				wantPixels(t, name+"left edge of the image", image.left, w.from)
				wantPixels(t, name+"right edge of the image", image.right, w.to)
				wantPixels(t, name+"middle of the caption", middleOf(caption), (w.from+w.to)/2)
				if y := []float64{first[0].bottom, eq.formula[0].bottom, image.top, image.bottom, caption[0].bottom, last[0].bottom}; !slices.IsSorted(y) {
					t.Errorf("%stext, formula, image (top, bottom), caption and text are at %.1f, want this order", name, y)
				}
			}
			wantPt(t, "first line of the second column", columns[1][0][0].bottom, columns[0][0][0].bottom)
		})
	}
}

// n of .columns is the number of columns, and they are equally wide. columns of a page
// layout that does not set it is that of the document, never that of the layout before
// it (doc 06, Page layouts).
func TestINV_PAGE_7_Count(t *testing.T) {
	realTypst(t)
	const full = smallRight - smallLeft
	image := "![](fig.png){- width=100%}\n\n"

	t.Run("n=3", func(t *testing.T) {
		t.Parallel()
		src := "::: {.columns n=3}\n" + image + "{colbreak}\n\n" + image + "{colbreak}\n\n" + image + ":::\n"
		dir := elementProject(t, src, smallPage+headerFooter(nil, nil), nil)
		smallPages(t, dir)
		images := renderedPages(t, dir)
		if len(images) != 1 {
			t.Fatalf("%d pages, want 1", len(images))
		}
		var got []box
		for i := 0; i < 3; i++ {
			got = append(got, redIn(images[0], smallLeft+float64(i)*full/3, smallLeft+float64(i+1)*full/3))
		}
		width := columnWidth(full, 3, 10)
		for i, b := range got {
			from := smallLeft + float64(i)*(width+15)
			wantPixels(t, fmt.Sprintf("left edge of column %d", i+1), b.left, from)
			wantPixels(t, fmt.Sprintf("right edge of column %d", i+1), b.right, from+width)
			wantPixels(t, fmt.Sprintf("top of column %d", i+1), b.top, smallTop)
		}
	})

	entries := pageLayouts("one: { columns: 1 }", "two: { columns: 2 }", "wide: { page: { width: 600pt } }")
	for _, tc := range []struct {
		document int
		columns  []int // by page: own, two, wide, one, wide, default
	}{{1, []int{1, 2, 1, 1, 1, 1}}, {2, []int{2, 2, 2, 1, 2, 2}}} {
		t.Run(fmt.Sprintf("document with %d columns", tc.document), func(t *testing.T) {
			t.Parallel()
			src := image
			for _, name := range []string{"two", "wide", "one", "wide", "default"} {
				src += "{layout " + name + "}\n\n" + image
			}
			dir := elementProject(t, src, smallPage+headerFooter(nil, nil)+fmt.Sprintf("  columns: %d\n", tc.document)+entries, nil)
			smallPages(t, dir)
			images := renderedImages(t, dir)
			if len(images) != len(tc.columns) {
				t.Fatalf("%d pages, want %d", len(images), len(tc.columns))
			}
			for i, boxes := range images {
				if len(boxes) != 1 {
					t.Fatalf("%d images on page %d, want 1", len(boxes), i+1)
				}
				area := full
				if i == 2 || i == 4 {
					area += 200
				}
				wantPixels(t, fmt.Sprintf("width of a column of page %d", i+1), boxes[0].right-boxes[0].left, columnWidth(area, tc.columns[i], 10))
			}
		})
	}
}

// {colbreak} goes to the top of the next column, and after the last column to the next
// page. {pagebreak} and {layout} start a page, not a column. There is no gap at the top
// of a column (doc 04, INV-STY-5).
func TestIntegrationColbreak(t *testing.T) {
	realTypst(t)
	const cb = "{colbreak}\n\n"
	const styles = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, spacing: { before_same: 30pt, after_same: 40pt } }\n"
	for _, tc := range []struct {
		name, src string
		columns   int
		want      [][2]string // the text of the columns of every page
	}{
		{"document", "alfa\n\n" + cb + "bravo\n", 2, [][2]string{{"alfa", "bravo"}}},
		{"no blank lines", "alfa\n{colbreak}\nbravo\n", 2, [][2]string{{"alfa", "bravo"}}},
		{"in the last column", "alfa\n\n" + cb + "bravo\n\n" + cb + "charlie\n", 2, [][2]string{{"alfa", "bravo"}, {"charlie", ""}}},
		{"before a heading", "alfa\n\n" + cb + "# bravo {-}\n\ncharlie\n", 2, [][2]string{{"alfa", "bravo\ncharlie"}}},
		{"in a list item", "- alfa\n\n  " + cb + "  bravo\n", 2, [][2]string{{"● alfa", "bravo"}}},
		{"page layout", "alfa\n\n{layout two}\n\nbravo\n\n" + cb + "charlie\n\n{layout default}\n\ndelta\n", 1,
			[][2]string{{"alfa", ""}, {"bravo", "charlie"}, {"delta", ""}}},
		{"div", "::: {.columns n=2}\nalfa\n\n" + cb + "bravo\n:::\n", 1, [][2]string{{"alfa", "bravo"}}},
		{"in a div in the columns", "::: {.columns n=2}\n::: {.abstract}\nalfa\n\n" + cb + "bravo\n:::\n:::\n", 1, [][2]string{{"alfa", "bravo"}}},
		{"{pagebreak} in columns", "alfa\n\n" + pageBreak + "bravo\n\n" + cb + "charlie\n", 2, [][2]string{{"alfa", ""}, {"bravo", "charlie"}}},
		// The page is not empty after {colbreak}, so what starts a page has a break.
		{"{layout} after it", "alfa\n\n" + cb + "{layout two}\n\nbravo\n", 2, [][2]string{{"alfa", ""}, {"bravo", ""}}},
		{"{pages} after it", "alfa\n\n" + cb + "{pages format=roman start=1}\n\nbravo\n", 2, [][2]string{{"alfa", ""}, {"bravo", ""}}},
		{"title page after it", "alfa\n\n" + cb + titlePage("bravo"), 2, [][2]string{{"alfa", ""}, {"bravo", ""}}},
		{"{pagebreak} after it", "alfa\n\n" + cb + pageBreak + "bravo\n", 2, [][2]string{{"alfa", ""}, {"bravo", ""}}},
		{"{pages} after a div that ends with it", "::: {.columns n=2}\nalfa\n\n" + cb + ":::\n\n{pages format=roman start=1}\n\nbravo\n", 1,
			[][2]string{{"alfa", ""}, {"bravo", ""}}},
		{"{layout} in columns", "alfa\n\n{layout two}\n\nbravo\n", 2, [][2]string{{"alfa", ""}, {"bravo", ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := smallPage + headerFooter(nil, nil) + fmt.Sprintf("  columns: %d\n", tc.columns) + pageLayouts("two: { columns: 2 }")
			// The heading has the size of the text, so that first lines can be compared.
			dir := elementProject(t, tc.src, layout, map[string]string{"styles.yml": styles +
				"  h1: { font: { size: 10pt } }\n  abstract: { font: { size: 10pt } }\n  titlepage: { valign: top }\n"})
			got, lines := smallColumns(smallPages(t, dir))
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the columns of the pages are %q, want %q", got, tc.want)
			}
			top := lines[0][0][0][0].bottom
			for i, columns := range lines {
				for j, column := range columns {
					if len(column) > 0 {
						wantPt(t, fmt.Sprintf("first line of page %d, column %d", i+1, j+1), column[0][0].bottom, top)
					}
				}
			}
		})
	}
}

// Columns are filled in order and not balanced, also at the end of a .columns div and on
// the last page: only the last column with text can be shorter than the others. Text that
// fits in the first column leaves the others empty.
func TestIntegrationColumnFlow(t *testing.T) {
	realTypst(t)
	const document, layout, div = "document", "page layout", "div"
	for _, scope := range []string{document, layout, div} {
		for _, n := range []int{4, 17, 40, 57} {
			t.Run(fmt.Sprintf("%s, %d paragraphs", scope, n), func(t *testing.T) {
				t.Parallel()
				want := captionWords("w", n)
				src, columns := strings.Join(want, "\n\n")+"\n\n", 1
				switch scope {
				case document:
					columns = 2
				case layout:
					src = "{layout two}\n\n" + src
				case div:
					src = "::: {.columns n=2}\n" + src + ":::\n\nafter\n"
				}
				dir := elementProject(t, src, smallPage+headerFooter(nil, nil)+fmt.Sprintf("  columns: %d\n", columns)+pageLayouts("two: { columns: 2 }"), nil)
				_, lines := smallColumns(smallPages(t, dir))
				if scope == div {
					last := lines[len(lines)-1][0]
					if lineText(last[len(last)-1]) != "after" {
						t.Fatalf("the last line of the first column is %q, want the text after the div", last[len(last)-1].text())
					}
					lines[len(lines)-1][0] = last[:len(last)-1]
				}
				var got []string
				var counts []int
				for _, page := range lines {
					for _, column := range page {
						got = append(got, strings.Fields(textOf(column))...)
						counts = append(counts, len(column))
					}
				}
				if !slices.Equal(got, want) {
					t.Errorf("the words, column by column, are %q, want them in the order of the source", got)
				}
				const full = 12 // lines of 10.96pt with gaps of 6pt in a column of 200pt
				rest := n
				for i, c := range counts {
					if want := min(rest, full); c != want {
						t.Errorf("the columns have %d lines; column %d has %d, want %d", counts, i+1, c, want)
						break
					}
					rest -= c
				}
				for i, page := range lines {
					for j, column := range page {
						if len(column) > 0 {
							wantPt(t, fmt.Sprintf("first line of page %d, column %d", i+1, j+1), column[0][0].bottom, lines[0][0][0][0].bottom)
						}
					}
				}
			})
		}
	}
}

// The gap between columns is 1.5em of the body font size, whatever the font of the div
// around them is and however wide the page is, and the columns are equally wide.
func TestINV_PAGE_7_Gap(t *testing.T) {
	realTypst(t)
	const image = "![](flat.png){- width=100%}\n\n"
	content := func(n int) string { return strings.Repeat(image+"{colbreak}\n\n", n-1) + image }
	for _, size := range []float64{10, 15} { // three columns of 5em fit at 15pt (D-64)
		for _, n := range []int{2, 3} {
			div := fmt.Sprintf("::: {.columns n=%d}\n%s:::\n\n", n, content(n))
			for _, tc := range []struct {
				name, src string
				columns   int // of the document
				area      float64
			}{
				{"document", content(n), n, smallRight - smallLeft},
				{"page layout", "{layout many}\n\n" + content(n), 1, 600 - 400 + smallRight - smallLeft},
				{"div", div, 1, smallRight - smallLeft},
				{"div in a div with a larger font", "::: {.large}\n" + div + ":::\n", 1, smallRight - smallLeft},
			} {
				t.Run(fmt.Sprintf("%s, %d columns, body %gpt", tc.name, n, size), func(t *testing.T) {
					t.Parallel()
					layout := smallPage + headerFooter(nil, nil) + fmt.Sprintf("  columns: %d\n", tc.columns) +
						pageLayouts(fmt.Sprintf("many: { columns: %d, page: { width: 600pt } }", n))
					dir := elementProject(t, tc.src, layout, map[string]string{
						"flat.png": redPNG(t, 100, 10),
						"styles.yml": fmt.Sprintf("styles:\n  body: { font: { family: \"Libertinus Serif\", size: %gpt }, align: left }\n", size) +
							"  large: { based_on: body, font: { size: 30pt } }\n",
					})
					smallPages(t, dir)
					pages := renderedPages(t, dir)
					if len(pages) != 1 {
						t.Fatalf("%d pages, want 1", len(pages))
					}
					width := columnWidth(tc.area, n, size)
					for i := 0; i < n; i++ {
						part := tc.area / float64(n)
						got := redIn(pages[0], smallLeft+float64(i)*part, smallLeft+float64(i+1)*part)
						from := smallLeft + float64(i)*(width+1.5*size)
						wantPixels(t, fmt.Sprintf("left edge of column %d", i+1), got.left, from)
						wantPixels(t, fmt.Sprintf("right edge of column %d", i+1), got.right, from+width)
						wantPixels(t, fmt.Sprintf("top of column %d", i+1), got.top, smallTop)
					}
				})
			}
		}
	}
}

// A table spans one column too: its text wraps there.
func TestINV_PAGE_7_Table(t *testing.T) {
	realTypst(t)
	table := func(word string) string {
		return "| " + strings.Repeat(word+" ", 40) + "|\n|---|\n| x |\n\n: {-}\n\n"
	}
	content := table("alfa") + "{colbreak}\n\n" + table("bravo")
	width := columnWidth(smallRight-smallLeft, 2, 10)
	for name, tc := range map[string]struct {
		src     string
		columns int
	}{"document": {content, 2}, "div": {"::: {.columns n=2}\n" + content + ":::\n", 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pages := smallPages(t, elementProject(t, tc.src, smallPage+headerFooter(nil, nil)+fmt.Sprintf("  columns: %d\n", tc.columns), nil))
			if len(pages) != 1 {
				t.Fatalf("%d pages, want 1", len(pages))
			}
			for word, from := range map[string]float64{"alfa": smallLeft, "bravo": smallRight - width} {
				n, left, right := 0, 400.0, 0.0
				for _, l := range pages[0].lines {
					for _, w := range l {
						if w.text == word {
							n, left, right = n+1, min(left, w.from), max(right, w.to)
						}
					}
				}
				if n != 40 || left < from || right > from+width || right-left < width/2 {
					t.Errorf("%d words %s from %.1fpt to %.1fpt, want 40 that fill the column from %.1fpt to %.1fpt", n, word, left, right, from, from+width)
				}
			}
		})
	}
}

// The gaps around and in a .columns div as they are printed (D-55): the block before it
// sees its first block, the block after it its last one in source order. The gap after it
// starts below the longest column, and no column starts with a gap. The emitted gaps are
// in TestINV_BE_3_Columns in internal/emit.
func TestIntegrationColumnsSpacing(t *testing.T) {
	realTypst(t)
	const styles = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, spacing: { before_same: 1pt, before_other: 3pt, after_same: 2pt, after_other: 4pt } }\n" +
		"  note: { based_on: body, spacing: { before_same: 5pt, before_other: 11pt, after_same: 6pt, after_other: 13pt } }\n"
	const body, toNote, fromNote = 2 + 1, 4 + 11, 13 + 3
	note := func(s string) string { return "::: {.note}\n" + s + "\n:::\n\n" }
	const cb = "{colbreak}\n\n"
	type step struct {
		word, above string  // above: the word to which the gap is measured
		gap         float64 // -lineHeight: on the same line
	}
	for _, tc := range []struct {
		name, content string
		want          []step
	}{
		{"first column is longest", note("bravo") + "charlie\n\n" + cb + "delta\n\n",
			[]step{{"bravo", "alfa", toNote}, {"charlie", "bravo", fromNote}, {"delta", "bravo", -lineHeight}, {"echo", "charlie", body}}},
		{"last column is longest", "bravo\n\n" + cb + "charlie\n\n" + note("delta"),
			[]step{{"bravo", "alfa", body}, {"charlie", "bravo", -lineHeight}, {"delta", "charlie", toNote}, {"echo", "delta", fromNote}}},
		{"last block is not in the longest column", "bravo\n\ncharlie\n\n" + cb + note("delta"),
			[]step{{"bravo", "alfa", body}, {"charlie", "bravo", body}, {"delta", "bravo", -lineHeight}, {"echo", "charlie", fromNote}}},
		{"no {colbreak}", "bravo\n\ncharlie\n\n" + note("delta"),
			[]step{{"bravo", "alfa", body}, {"charlie", "bravo", body}, {"delta", "charlie", toNote}, {"echo", "delta", fromNote}}},
		{"empty first column", cb + "bravo\n\n", []step{{"bravo", "alfa", body}, {"echo", "bravo", body}}},
		{"{colbreak} at the end", note("bravo") + cb, []step{{"bravo", "alfa", toNote}, {"echo", "bravo", fromNote}}},
		{"only {colbreak}", cb, []step{{"echo", "alfa", body}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := "alfa\n\n::: {.columns n=2}\n" + tc.content + ":::\n\necho\n"
			pages := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": styles}))
			if len(pages) != 1 {
				t.Fatalf("%d pages, want 1", len(pages))
			}
			at := map[string]pdfWord{}
			for _, l := range pages[0].lines {
				for _, w := range l {
					at[w.text] = w
				}
			}
			if len(at) != len(tc.want)+1 {
				t.Fatalf("%d words, want %d:\n%s", len(at), len(tc.want)+1, textOf(pages[0].lines))
			}
			for _, w := range tc.want {
				wantPt(t, "gap between "+w.above+" and "+w.word, at[w.word].bottom-at[w.above].bottom-lineHeight, w.gap)
			}
			wantPt(t, "start of echo", at["echo"].from, smallLeft)
		})
	}
}

// A .columns div keeps the offset of the scope around it, which counts from the left edge
// of each column, and a heading in it opens a scope that goes on after it (doc 05, Layout
// model; D-55).
func TestIntegrationColumnsOffsets(t *testing.T) {
	realTypst(t)
	const src = "## start {-}\n\n::: {.columns n=2}\nalfa\n\n- bravo\n\n{colbreak}\n\ncharlie\n\n- delta\n\n### echo {-}\n\nfoxtrot\n:::\n\ngolf\n"
	pages := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n", nil))
	if len(pages) != 1 {
		t.Fatalf("%d pages, want 1", len(pages))
	}
	columns := columnLines(pages[0].lines, smallLeft, smallRight, 2)
	second := smallRight - columnWidth(smallRight-smallLeft, 2, 10)
	for _, w := range []struct {
		text   string
		column int
		x      float64
	}{
		{"start", 0, smallLeft + 20}, {"alfa", 0, smallLeft + 20}, {"● bravo", 0, smallLeft + 20},
		{"charlie", 1, second + 20}, {"● delta", 1, second + 20}, {"echo", 1, second + 40}, {"foxtrot", 1, second + 40},
		{"golf", 0, smallLeft + 40},
	} {
		wantPt(t, "start of "+w.text, findText(t, columns[w.column], w.text).from(), w.x)
	}
}

// Columns divide the text area only: the header, the footer and a title page have the
// full text width. The title page has a page of its own.
func TestIntegrationColumnsFullWidth(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct{ name, layout, before string }{
		{"document", "  columns: 2\n", ""},
		{"page layout", pageLayouts("two: { columns: 2 }"), "{layout two}\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := smallPage + headerFooter(map[string]string{"left": "HL", "right": "HR"}, map[string]string{"center": "{page} of {pages}"}) + tc.layout
			src := "start\n\n" + tc.before + "alfa\n\n{colbreak}\n\nbravo\n\n" + titlePage("![](fig.png){- width=100%}") + "charlie\n\n{colbreak}\n\ndelta\n"
			if tc.before == "" {
				src = strings.TrimPrefix(src, "start\n\n")
			}
			dir := elementProject(t, src, layout, nil)
			pages, images := smallPages(t, dir), renderedImages(t, dir)
			if tc.before != "" {
				pages, images = pages[1:], images[1:]
			}
			if len(pages) != 3 {
				t.Fatalf("%d pages, want 3", len(pages))
			}
			for i, body := range []string{"alfa bravo", "", "charlie delta"} {
				p := pages[i]
				if p.body != body {
					t.Errorf("page %d of the columns has %q, want %q", i+1, p.body, body)
				}
				if body == "" {
					if p.header != "" || p.footer != "" {
						t.Errorf("the title page has the header %q and the footer %q", p.header, p.footer)
					}
					continue
				}
				second := columnLines(p.lines[1:len(p.lines)-1], smallLeft, smallRight, 2)[1]
				if len(second) != 1 {
					t.Fatalf("the second column of page %d has %d lines, want 1", i+1, len(second))
				}
				wantPt(t, "start of the second column", second[0].from(), smallRight-columnWidth(smallRight-smallLeft, 2, 10))
				header, footer := findText(t, p.lines, "HL HR"), p.lines[len(p.lines)-1]
				wantPt(t, "start of the header", header.from(), smallLeft)
				wantPt(t, "end of the header", header.to(), smallRight)
				wantPt(t, "middle of the footer", middleOf(footer), (smallLeft+smallRight)/2)
			}
			if len(images[1]) != 1 {
				t.Fatalf("%d images on the title page, want 1", len(images[1]))
			}
			wantPixels(t, "left edge of the title page", images[1][0].left, smallLeft)
			wantPixels(t, "right edge of the title page", images[1][0].right, smallRight)
		})
	}
}

// The single column of a title page adds no page and takes none away: the breaks around
// it are those of a document with one column. A title page that is too tall continues in
// one column.
func TestIntegrationTitlePageInColumns(t *testing.T) {
	realTypst(t)
	title := titlePage("title")
	const long = 30 // paragraphs, more than two pages
	const numbers = "{pages format=roman start=1}\n\n"
	type page = [2]string
	for _, tc := range []struct {
		name, src string
		want      []page
	}{
		{"alone", title, []page{{"title", ""}}},
		{"at the start", title + "alfa\n\n{colbreak}\n\nbravo\n", []page{{"title", ""}, {"alfa", "bravo"}}},
		{"at the end", "alfa\n\n" + title, []page{{"alfa", ""}, {"title", ""}}},
		{"two in a row", "alfa\n\n" + title + title + "bravo\n", []page{{"alfa", ""}, {"title", ""}, {"title", ""}, {"bravo", ""}}},
		{"{pagebreak} around it", "alfa\n\n" + pageBreak + title + pageBreak + "bravo\n", []page{{"alfa", ""}, {"title", ""}, {"bravo", ""}}},
		{"{pagebreak} at the end", title + pageBreak, []page{{"title", ""}, {"", ""}}},
		{"{pages} around it", "alfa\n\n" + numbers + title + numbers + "bravo\n", []page{{"alfa", ""}, {"title", ""}, {"bravo", ""}}},
		{"{layout} around it", "alfa\n\n{layout one}\n\n" + title + "{layout default}\n\nbravo\n\n{colbreak}\n\ncharlie\n",
			[]page{{"alfa", ""}, {"title", ""}, {"bravo", "charlie"}}},
		{"too tall", titlePage(strings.TrimSpace(strings.Repeat("title\n\n", long))) + "alfa\n\n{colbreak}\n\nbravo\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := smallPage + headerFooter(nil, nil) + "  columns: 2\n" + pageLayouts("one: { columns: 1 }")
			got, _ := smallColumns(smallPages(t, elementProject(t, tc.src, layout, map[string]string{"styles.yml": serif10 + "  titlepage: { valign: top }\n"})))
			if tc.want != nil {
				if !slices.Equal(got, tc.want) {
					t.Errorf("the columns of the pages are %q, want %q", got, tc.want)
				}
				return
			}
			words := 0
			for i, p := range got[:len(got)-1] {
				words += len(strings.Fields(p[0]))
				if p[1] != "" {
					t.Errorf("page %d of the title page has the second column %q", i+1, p[1])
				}
			}
			if words != long || len(got) != 4 || got[3] != (page{"alfa", "bravo"}) {
				t.Errorf("the title page has %d paragraphs, want %d on 3 pages; the pages are %q", words, long, got)
			}
		})
	}
}

// keepWord matches the marks of the tests below: k, the number of lines before the
// heading, and a letter.
var keepWord = regexp.MustCompile(`k([0-9]+)([a-z])`)

// keepPlaces builds one document in which heading(n) stands after n lines on a page of
// its own, for all n from first to last, so that the page or column ends at each line of
// the heading and of the block after it. It returns the page and column of the mark
// k<n><letter>.
func keepPlaces(t *testing.T, columns int, styles string, block func(n int) string) (place func(n int, letter string) int) {
	t.Helper()
	return sectionPlaces(t, columns, columns, styles, func(n int) string { return strings.Repeat("filler\n\n", n) + block(n) })
}

// sectionPlaces is keepPlaces for any content of the pages: section(n) is all of it for
// n. pageColumns is the columns of the document, columns those that places are counted in.
func sectionPlaces(t *testing.T, pageColumns, columns int, styles string, section func(n int) string) (place func(n int, letter string) int) {
	t.Helper()
	var src strings.Builder
	for n := firstKeep; n <= lastKeep; n++ {
		if n > firstKeep {
			src.WriteString(pageBreak)
		}
		src.WriteString(section(n) + "\n\n")
	}
	layout := smallPage + headerFooter(nil, nil) + fmt.Sprintf("  columns: %d\n", pageColumns)
	on := map[string]int{}
	for i, p := range smallPages(t, elementProject(t, src.String(), layout, map[string]string{"styles.yml": serif10 + styles})) {
		for j, lines := range columnLines(p.lines, smallLeft, smallRight, columns) {
			for _, mark := range keepWord.FindAllString(textOf(lines), -1) {
				on[mark] = 1 + i*columns + j
			}
		}
	}
	return func(n int, letter string) int {
		t.Helper()
		mark := "k" + strconv.Itoa(n) + letter
		if on[mark] == 0 {
			t.Fatalf("%s is not printed", mark)
		}
		return on[mark]
	}
}

const firstKeep, lastKeep = 4, 14 // a page has 11 or 12 lines

// Acceptance: a heading with keep_with_next, which is the default of the heading styles,
// never ends a page or a column alone, whatever the level and the next block are. The
// cases without the flag show that the page does end there. The other blocks of
// INV-PAGE-6 are in TestINV_PAGE_6_Divs, _TOC and TestIntegrationCaptionKeep.
func TestINV_PAGE_6(t *testing.T) {
	realTypst(t)
	const off = "  h1: { keep_with_next: false }\n"
	for _, tc := range []struct {
		name    string
		marks   string // the letters of the headings, then that of the next block
		block   string // %[1]d is the number of lines before it
		columns int
	}{
		{"level 1", "hn", "# k%[1]dh\n\nk%[1]dn", 1},
		{"level 2", "hn", "## k%[1]dh\n\nk%[1]dn", 1},
		{"level 3", "hn", "### k%[1]dh\n\nk%[1]dn", 1},
		{"unnumbered", "hn", "# k%[1]dh {-}\n\nk%[1]dn", 1},
		{"heading and paragraph", "hin", "# k%[1]dh\n\n## k%[1]di\n\nk%[1]dn", 1},
		{"list", "hn", "## k%[1]dh\n\n- k%[1]dn", 1},
		{"equation", "hn", "## k%[1]dh\n\n$$ \"k%[1]dn\" $$", 1},
		{"figure", "hn", "## k%[1]dh\n\n![k%[1]dn](fig.png)", 1},
		{"table", "hn", "## k%[1]dh\n\n| k%[1]dn |\n|---|\n| cell |", 1},
		{"div", "hn", "## k%[1]dh\n\n::: {.abstract}\nk%[1]dn\n:::", 1},
		{"quote", "hn", "## k%[1]dh\n\n> k%[1]dn", 1},
		{"columns div", "hn", "## k%[1]dh\n\n::: {.columns n=2}\nk%[1]dn\n:::", 1},
		{"in a document with two columns", "hn", "## k%[1]dh\n\nk%[1]dn", 2},
	} {
		for _, keep := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, keep_with_next %t", tc.name, keep), func(t *testing.T) {
				t.Parallel()
				styles := ""
				if !keep {
					styles = off // the other levels are based on h1
				}
				place := keepPlaces(t, tc.columns, styles, func(n int) string { return fmt.Sprintf(tc.block, n) })
				var alone []int
				for n := firstKeep; n <= lastKeep; n++ {
					for i := 1; i < len(tc.marks); i++ {
						if place(n, tc.marks[i-1:i]) != place(n, tc.marks[i:i+1]) {
							alone = append(alone, n)
						}
					}
				}
				if keep && len(alone) > 0 {
					t.Errorf("after %v lines the heading ends the page or column", alone)
				}
				if !keep && len(alone) == 0 {
					t.Error("no heading ends the page or column, so the test shows nothing")
				}
			})
		}
	}
}

// Both keep flags of a heading of several lines: with keep_together its lines are on one
// page, with keep_with_next its end is on the page of the next block. Nothing is said
// about page breaks in a heading with only keep_with_next, see TestINV_PAGE_6_Divs.
func TestINV_PAGE_6_LongHeading(t *testing.T) {
	realTypst(t)
	words := strings.Repeat("lorem ", 30) // three lines
	for _, together := range bothCounts {
		for _, next := range bothCounts {
			t.Run(fmt.Sprintf("keep_together %t, keep_with_next %t", together, next), func(t *testing.T) {
				t.Parallel()
				styles := fmt.Sprintf("  h2: { font: { size: 10pt }, keep_together: %t, keep_with_next: %t }\n", together, next)
				place := keepPlaces(t, 1, styles, func(n int) string { return fmt.Sprintf("## k%[1]da %[2]sk%[1]db\n\nk%[1]dn", n, words) })
				split, left := 0, 0
				for n := firstKeep; n <= lastKeep; n++ {
					if place(n, "a") != place(n, "b") {
						split++
					}
					if place(n, "b") != place(n, "n") {
						left++
					}
				}
				if together != (split == 0) && !(next && !together) {
					t.Errorf("%d headings are split; keep_together is %t", split, together)
				}
				if next != (left == 0) {
					t.Errorf("%d headings are on the page before the next block; keep_with_next is %t", left, next)
				}
			})
		}
	}
}
