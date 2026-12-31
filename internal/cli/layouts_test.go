package cli

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for task 029: named page layouts (doc 06, Page layouts). Columns are in
// columns_test.go, the lists of figures and tables in lof_test.go.

// pageLayouts adds entries of page_layouts to a layout.yml that ends inside `layout`.
func pageLayouts(entries ...string) string {
	return "  page_layouts:\n    " + strings.Join(entries, "\n    ") + "\n"
}

const wideEntry = "wide: { page: { width: 600pt } }"

// geometry is the size of a page and its margins in pt.
type geometry struct{ width, height, top, bottom, left, right float64 }

// Acceptance: a landscape layout starts a new page with the new size. The size and the
// margins that an entry does not set come from the document's own layout, never from
// the layout before it. The header and the footer follow the margins of the layout.
// The configuration side is TestPageLayoutsMergeAndFallback in internal/config.
func TestINV_PAGE_1_Layouts(t *testing.T) {
	realTypst(t)
	const mm = 72 / 25.4
	own := geometry{400, 300, 40, 60, 50, 70}
	layouts := map[string]geometry{
		"default":   own,
		"landscape": {640, 260, 55, 45, 30, 90},
		"narrow":    {350, 300, 40, 60, 50, 70},
		"low":       {400, 220, 40, 60, 50, 70},
		"shifted":   {400, 300, 40, 60, 110, 70},
		"named":     {148 * mm, 210 * mm, 40, 60, 50, 70},
		"empty":     own,
		"unset":     own,
	}
	layout := smallPage + headerFooter(map[string]string{"right": "HR"}, map[string]string{"center": "FC"}) + pageLayouts(
		"landscape: { page: { width: 640pt, height: 260pt }, margins: { top: 55pt, bottom: 45pt, left: 30pt, right: 90pt } }",
		"narrow: { page: { width: 350pt } }",
		"low: { page: { height: 220pt } }",
		"shifted: { margins: { left: 110pt } }",
		"named: { page: a5 }",
		"empty: {}",
		"unset:",
	)
	// The image is as wide as the text area, and flat enough for every page.
	const content = "alfa\n\n![](flat.png){- width=100%}\n\n"
	src, order := content, []string{"default"}
	// Every entry with unset values comes after one that sets other values.
	for _, name := range []string{"landscape", "narrow", "low", "landscape", "empty", "shifted", "named", "unset", "landscape", "default"} {
		src += "{layout " + name + "}\n\n" + content
		order = append(order, name)
	}
	dir := elementProject(t, src, layout, map[string]string{"flat.png": redPNG(t, 100, 10)})
	pages := buildPages(t, dir, 40, 45)
	if len(pages) != len(order) {
		t.Fatalf("%d pages, want %d: one for each layout", len(pages), len(order))
	}
	images := renderedImages(t, dir)
	first := pages[0]
	line := func(p printedPage, text string) pdfWord { return findText(t, p.lines, text)[0] }
	for i, name := range order {
		p, want := pages[i], layouts[name]
		what := fmt.Sprintf("page %d, layout %s: ", i+1, name)
		wantPt(t, what+"width", p.width, want.width)
		wantPt(t, what+"height", p.height, want.height)
		wantPt(t, what+"start of the text", line(p, "alfa").from, want.left)
		wantPt(t, what+"first line below the top margin", line(p, "alfa").bottom-want.top, line(first, "alfa").bottom-own.top)
		if len(images[i]) != 1 {
			t.Errorf("%s%d images, want 1", what, len(images[i]))
			continue
		}
		wantPixels(t, what+"left edge of the image", images[i][0].left, want.left)
		wantPixels(t, what+"right edge of the image", images[i][0].right, want.width-want.right)

		// The distance to the text area is 30% of the margin (doc 06, Placement).
		header, footer := line(p, "HR"), line(p, "FC")
		wantPt(t, what+"end of the header", header.to, want.width-want.right)
		wantPt(t, what+"line of the header", header.bottom-0.7*want.top, line(first, "HR").bottom-0.7*own.top)
		wantPt(t, what+"middle of the footer", (footer.from+footer.to)/2, (want.left+want.width-want.right)/2)
		wantPt(t, what+"line of the footer", footer.bottom-(want.height-0.7*want.bottom),
			line(first, "FC").bottom-(own.height-0.7*own.bottom))
	}
}

// Acceptance: {layout name} starts a new page, and the layout stays active until the next
// {layout}, also over {pagebreak}, {pages}, title pages and content files. An empty page
// is used, so there is no blank page, except the one that {pagebreak} asks for and the one
// of a {layout} that ends the document (D-55).
func TestIntegrationLayoutPlacement(t *testing.T) {
	realTypst(t)
	const wide, back = "{layout wide}\n\n", "{layout default}\n\n"
	const pages = "{pages format=roman start=1}\n\n"
	title := titlePage("title")
	for _, tc := range []struct {
		name, src, next string   // next: a second content file, if not empty
		want            []string // the text of every page and its width
	}{
		{"between paragraphs", "alfa\n\n" + wide + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"no blank lines", "alfa\n{layout wide}\nbravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"and back", "alfa\n\n" + wide + "bravo\n\n" + back + "charlie\n", "", []string{"alfa 400", "bravo 600", "charlie 400"}},
		{"before a heading", "alfa\n\n" + wide + "# bravo {-}\n", "", []string{"alfa 400", "bravo 600"}},
		{"the active layout again", "alfa\n\n" + wide + "bravo\n\n" + wide + "charlie\n", "", []string{"alfa 400", "bravo 600", "charlie 600"}},
		{"default while it is active", "alfa\n\n" + back + "bravo\n", "", []string{"alfa 400", "bravo 400"}},
		{"entry equal to the document's layout", "alfa\n\n{layout same}\n\nbravo\n", "", []string{"alfa 400", "bravo 400"}},

		{"{pagebreak} keeps it", "alfa\n\n" + wide + "bravo\n\n" + pageBreak + "charlie\n", "", []string{"alfa 400", "bravo 600", "charlie 600"}},
		{"{pages} keeps it", "alfa\n\n" + wide + "bravo\n\n" + pages + "charlie\n", "", []string{"alfa 400", "bravo 600", "charlie 600"}},
		// {pages} uses the empty page (INV-PAGE-3), {pagebreak} does not (INV-PAGE-2).
		{"{pages} directly after", "alfa\n\n" + wide + pages + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"{pagebreak} directly after", "alfa\n\n" + wide + pageBreak + "bravo\n", "", []string{"alfa 400", " 600", "bravo 600"}},

		// The page is empty, so it gets the new layout.
		{"at the start", wide + "alfa\n", "", []string{"alfa 600"}},
		{"after {pagebreak}", "alfa\n\n" + pageBreak + wide + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"after two {pagebreak}", "alfa\n\n" + pageBreak + pageBreak + wide + "bravo\n", "", []string{"alfa 400", " 400", "bravo 600"}},
		{"after {pagebreak} at the start", pageBreak + wide + "alfa\n", "", []string{" 400", "alfa 600"}},
		{"after {pages}", "alfa\n\n" + pages + wide + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"after {pages} at the start", pages + wide + "alfa\n", "", []string{"alfa 600"}},
		{"after another one", "alfa\n\n{layout low}\n\n" + wide + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"after another one at the start", "{layout low}\n\n" + wide + "alfa\n", "", []string{"alfa 600"}},
		{"there and back", "alfa\n\n" + wide + back + "bravo\n", "", []string{"alfa 400", "bravo 400"}},
		{"twice the same", "alfa\n\n" + wide + wide + "bravo\n", "", []string{"alfa 400", "bravo 600"}},
		{"at the start, then {pagebreak}", wide + pageBreak + "alfa\n", "", []string{" 600", "alfa 600"}},
		{"after an empty div", "::: {.abstract}\n:::\n\n" + wide + "alfa\n", "", []string{"alfa 600"}},

		{"at the end", "alfa\n\n" + wide, "", []string{"alfa 400", " 600"}},
		{"at the end after {pagebreak}", "alfa\n\n" + pageBreak + wide, "", []string{"alfa 400", " 600"}},
		{"at the end with {pages}", "alfa\n\n" + wide + pages, "", []string{"alfa 400", " 600"}},
		{"at the end after a title page", title + wide, "", []string{"title 400", " 600"}},
		{"the active layout at the end", "alfa\n\n" + back, "", []string{"alfa 400", " 400"}},

		{"title page at the start", wide + title + back + "alfa\n", "", []string{"title 600", "alfa 400"}},
		{"title page, then two", title + "{layout low}\n\n" + wide + "alfa\n", "", []string{"title 400", "alfa 600"}},
		{"title page, then {pagebreak}", title + pageBreak + wide + "alfa\n", "", []string{"title 400", "alfa 600"}},
		{"title page, then {pagebreak} after it", title + wide + pageBreak + "alfa\n", "", []string{"title 400", " 600", "alfa 600"}},
		{"title page before", title + wide + "bravo\n", "", []string{"title 400", "bravo 600"}},
		{"title page after", "alfa\n\n" + wide + title + "bravo\n", "", []string{"alfa 400", "title 600", "bravo 600"}},
		{"title page between", "alfa\n\n" + wide + title + back + "bravo\n", "", []string{"alfa 400", "title 600", "bravo 400"}},

		{"in the next file", "alfa\n\n" + wide + "bravo\n", "charlie\n\n" + back + "delta\n", []string{"alfa 400", "bravo\ncharlie 600", "delta 400"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			content, files := "main.md", map[string]string{}
			if tc.next != "" {
				content, files["next.md"] = "main.md, next.md", tc.next
			}
			files["pgm.yml"] = "language: en\ncontent: [" + content + "]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n"
			dir := elementProject(t, tc.src, smallPage+headerFooter(nil, nil)+pageLayouts(wideEntry, "same: {}", "low: { page: { height: 220pt } }"), files)
			got := smallPages(t, dir)
			wantPages(t, "text and width", got, func(p printedPage) string { return fmt.Sprintf("%s %.0f", p.body, p.width) }, tc.want...)
		})
	}

	t.Run("text over several pages", func(t *testing.T) {
		t.Parallel()
		src := "alfa\n\n" + wide + strings.Repeat("bravo\n\n", 30) + back + "charlie\n"
		got := smallPages(t, elementProject(t, src, smallPage+headerFooter(nil, nil)+pageLayouts(wideEntry), nil))
		if len(got) < 4 {
			t.Fatalf("%d pages, the test needs 4", len(got))
		}
		for i, p := range got {
			word, width := "bravo", 600.0
			switch i {
			case 0:
				word, width = "alfa", 400
			case len(got) - 1:
				word, width = "charlie", 400
			}
			if !strings.HasPrefix(p.body, word) || p.width != width {
				t.Errorf("page %d starts with %.10q and is %gpt wide, want %s and %gpt", i+1, p.body, p.width, word, width)
			}
		}
	})
}

// A layout change is not a section of page numbers and not a first page: {page}, {pages}
// and {chapter} go on over it, in the text and in the table of contents.
func TestIntegrationLayoutNumbers(t *testing.T) {
	realTypst(t)
	const src = "{toc}\n\n{layout wide}\n\n# Alfa {-}\n\n" + pageBreak + "bravo\n\n" +
		"{pages format=roman start=4}\n\n# Charlie {-}\n\n{layout default}\n\n# Delta {-}\n\n{layout wide}\n\necho\n"
	for _, firstPage := range []string{"none", "same"} {
		t.Run("first_page "+firstPage, func(t *testing.T) {
			t.Parallel()
			layout := smallPage + headerFooter(map[string]string{"left": "ch: {chapter}", "first_page": firstPage},
				map[string]string{"center": "{page} of {pages}", "first_page": firstPage}) + "  toc: { leader: none }\n" + pageLayouts(wideEntry)
			pages := smallPages(t, elementProject(t, src, layout, nil))
			first, number := "", ""
			if firstPage == "same" {
				first, number = "ch: Contents", "1 of 3"
			}
			wantPages(t, "header", pages, headerOf, first, "ch: Alfa", "ch: Alfa", "ch: Charlie", "ch: Delta", "ch: Delta")
			wantPages(t, "footer", pages, footerOf, number, "2 of 3", "3 of 3", "IV of VI", "V of VI", "VI of VI")
			wantPages(t, "text", pages, bodyOf, "Contents\nAlfa 2\nCharlie IV\nDelta V", "Alfa", "bravo", "Charlie", "Delta", "echo")
		})
	}
}

// {layout} on the empty page of {pages} keeps the section that starts there, and on the
// first page it is still the first page.
func TestIntegrationLayoutOnEmptyPage(t *testing.T) {
	realTypst(t)
	const src = "{layout wide}\n\nalfa\n\n{pages format=roman start=4}\n\n{layout default}\n\nbravo\n\n{layout wide}\n\n{pages format=arabic start=8}\n\ncharlie\n"
	layout := smallPage + headerFooter(map[string]string{"left": "H {page}", "first_page": "none"}, map[string]string{"center": "{page} of {pages}"}) + pageLayouts(wideEntry)
	pages := smallPages(t, elementProject(t, src, layout, nil))
	wantPages(t, "text", pages, bodyOf, "alfa", "bravo", "charlie")
	wantPages(t, "header", pages, headerOf, "", "H IV", "H 8")
	wantPages(t, "footer", pages, footerOf, "1 of 1", "IV of IV", "8 of 8")
}
