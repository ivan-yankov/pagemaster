package cli

import (
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Tests for task 029: {lof} and {lot} (doc 06, TOC, lists of figures and tables; D-55).

const (
	listsSrc = "{lof}\n\n{lot}\n\n" + afterTOC + "\n\n"
	twoRows  = "| h |\n|---|\n| c |\n\n"
)

// listProjectFiles adds the image fig.png and a layout.yml to files.
func listProjectFiles(t *testing.T, src, layout string) map[string]string {
	t.Helper()
	return map[string]string{"main.md": src, "fig.png": redPNG(t, 24, 10), "layout.yml": layout}
}

// wantLists checks the lists printed before afterTOC, line by line. An entry is written
// "label word, number and caption|page": the leader is between the two parts, and nothing
// else. The page is empty when it has no number. A line without "|" is a title.
func wantLists(t *testing.T, leader, toc string, want ...string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(toc), "\n")
	if len(lines) != len(want) {
		t.Fatalf("the lists have %d lines, want %d:\n%s\nwant:\n%s", len(lines), len(want), toc, strings.Join(want, "\n"))
	}
	for i, w := range want {
		pattern := regexp.QuoteMeta(w)
		if text, page, ok := strings.Cut(w, "|"); ok {
			pattern = regexp.QuoteMeta(text) + `(?: ?\.){5,}`
			if leader == "none" {
				pattern = regexp.QuoteMeta(text)
			}
			if page != "" {
				pattern += " ?" + page
			}
		}
		if !regexp.MustCompile(`^` + pattern + `$`).MatchString(lines[i]) {
			t.Errorf("line %d of the lists is %q, want %q with the leader %s", i+1, lines[i], w, leader)
		}
	}
}

// Acceptance: the entries of {lof} and {lot} list the captions with their numbers and
// pages, in document order. An entry is the label word, the number, the caption, the
// leader and the page number, without the caption_sep. A list has only the elements of its
// own kind, also those in containers and in the appendix, and captions are text, not markup.
func TestIntegrationLOFAndLOT(t *testing.T) {
	realTypst(t)
	const src = "# One\n\n![Alfa *it* #x \\[y\\] $z](fig.png)\n\n" + twoRows + ": Bravo\n\n" + pageBreak +
		"![Charlie](fig.png){#fig:c}\n\n# Two\n\n" + twoRows + ": Delta {#tbl:d}\n\n" + pageBreak +
		"::: {.abstract}\n![Echo](fig.png)\n:::\n\n- item\n\n  | h |\n  |---|\n\n  : Foxtrot\n\n" +
		"{appendix}\n\n# Three\n\n![Golf](fig.png)\n\nSee {@fig:c} and {@tbl:d}.\n"
	for _, tc := range []struct{ name, language, override, figures, tables, figure, table string }{
		{"English", "en", "", "List of Figures", "List of Tables", "Figure", "Table"},
		{"Bulgarian", "bg", "", "Списък на фигурите", "Списък на таблиците", "Фигура", "Таблица"},
		{"project locale", "en", "names: { list_of_figures: \"Pictures #x\", list_of_tables: \"Data *y*\", figure: \"Pic. #\" }\n",
			"Pictures #x", "Data *y*", "Pic. #", "Table"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := listProjectFiles(t, listsSrc+src, "numbering: { appendix: { pattern: \"{n:alpha_upper}\" } }\n")
			if tc.override != "" {
				files["locales/"+tc.language+".yml"] = tc.override
			}
			dir := tocProject(t, tc.language, "", files)
			if stderr := build(t, ExitOK, dir); stderr != "" {
				t.Errorf("messages:\n%s", stderr)
			}
			toc, rest := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
			f, l := tc.figure, tc.table
			wantLists(t, "dots", toc,
				tc.figures, f+" 1.1 Alfa it #x [y] $z|1", f+" 1.2 Charlie|2", f+" 2.1 Echo|3", f+" A.1 Golf|3",
				tc.tables, l+" 1.1 Bravo|1", l+" 2.1 Delta|2", l+" 2.2 Foxtrot|3")
			// The lists do not change the numbers of the elements.
			for _, caption := range []string{"1.1. Alfa", "1.2. Charlie", "2.1. Echo", "A.1. Golf", "1.1. Bravo", "2.1. Delta", "2.2. Foxtrot"} {
				if n := strings.Count(rest, caption); n != 1 {
					t.Errorf("the caption %q is in the text %d times, want once:\n%s", caption, n, rest)
				}
			}
		})
	}
}

// Each directive prints its list where it stands, also after the elements. The title is
// not a heading: it has no number and no entry in the table of contents.
func TestIntegrationLOFPlace(t *testing.T) {
	realTypst(t)
	src := "{lot}\n\nmiddle\n\n![Alfa](fig.png)\n\n" + twoRows + ": Bravo\n\n{lof}\n\n{toc}\n\n" + afterTOC + "\n\n# Charlie\n"
	dir := tocProject(t, "en", "", listProjectFiles(t, src, ""))
	build(t, ExitOK, dir)
	text, rest := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
	before, after, ok := strings.Cut(text, "middle\n")
	_, figures, ok2 := strings.Cut(after, "List of Figures")
	if !ok || !ok2 {
		t.Fatalf("the document has no list of figures after the text:\n%s", text)
	}
	wantLists(t, "dots", before, "List of Tables", "Table 0.1 Bravo|1")
	wantLists(t, "dots", "List of Figures"+figures, "List of Figures", "Figure 0.1 Alfa|1", "Contents", "1. Charlie|1")
	if !strings.HasPrefix(strings.TrimSpace(rest), "1. Charlie") {
		t.Errorf("the first heading does not have the number 1.:\n%s", rest)
	}
}

// An element with {-} has no entry, a numbered one without a caption has an entry with
// the label word and the number, and schemes are in neither list. Without entries only the
// title is printed. layout.toc.leader applies to the lists, layout.toc.depth does not.
func TestIntegrationLOFEntries(t *testing.T) {
	realTypst(t)
	const src = "![](fig.png)\n\n![Alfa](fig.png){-}\n\n![Bravo](fig.png)\n\n![Charlie](fig.png){#sch:c}\n\n![](fig.png){#sch:d}\n\n" +
		twoRows + "\n" + twoRows + ": Delta {-}\n\n" + twoRows + ": Echo\n"
	const unlisted = "![Alfa](fig.png){-}\n\n![Charlie](fig.png){#sch:c}\n\n" + twoRows + ": Delta {-}\n"
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"all kinds", src, []string{"List of Figures", "Figure 0.1|1", "Figure 0.2 Bravo|1", "List of Tables", "Table 0.1|1", "Table 0.2 Echo|1"}},
		{"nothing to list", unlisted, []string{"List of Figures", "List of Tables"}},
		{"no elements", "", []string{"List of Figures", "List of Tables"}},
	} {
		for _, leader := range []string{"dots", "none"} {
			for _, depth := range []int{1, 3} {
				t.Run(fmt.Sprintf("%s, leader %s, depth %d", tc.name, leader, depth), func(t *testing.T) {
					t.Parallel()
					// Everything is on one page.
					layout := fmt.Sprintf("page: a3\nlayout: { toc: { leader: %s, depth: %d } }\n", leader, depth)
					dir := tocProject(t, "en", "", listProjectFiles(t, listsSrc+tc.src, layout))
					build(t, ExitOK, dir)
					toc, _ := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
					wantLists(t, leader, toc, tc.want...)
				})
			}
		}
	}
}

// Page numbers in the lists are those that {page} prints on the page of the element, in
// the format of its section (INV-PAGE-3).
func TestINV_PAGE_3_Lists(t *testing.T) {
	realTypst(t)
	const src = "![Alfa](fig.png)\n\n{pages format=roman start=4}\n\n![Bravo](fig.png)\n\n" + twoRows + ": Charlie\n\n" + pageBreak +
		"![Delta](fig.png)\n\n{pages format=arabic start=1}\n\n" + twoRows + ": Echo\n"
	dir := tocProject(t, "en", "", listProjectFiles(t, listsSrc+src, "layout: { page_numbering: { start: 7 } }\n"))
	wantPages(t, "footer", a4Pages(t, dir), footerOf, "7", "IV", "V", "1")
	toc, _ := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
	wantLists(t, "dots", toc, "List of Figures", "Figure 0.1 Alfa|7", "Figure 0.2 Bravo|IV", "Figure 0.3 Delta|V",
		"List of Tables", "Table 0.1 Charlie|IV", "Table 0.2 Echo|1")
}

// The entry of an element on a title page that is not counted has a leader, but no page
// number, and the numbers after it skip the page (INV-PAGE-4).
func TestINV_PAGE_4_Lists(t *testing.T) {
	realTypst(t)
	src := "{lof}\n\n{lot}\n\n" + afterTOC + "\n\n" + titlePage("![Alfa](fig.png)\n\n"+twoRows+": Bravo") + "![Charlie](fig.png)\n\n" + twoRows + ": Delta\n"
	for _, counts := range bothCounts {
		title, next := "", "2"
		if counts {
			title, next = "2", "3"
		}
		for _, leader := range []string{"dots", "none"} {
			t.Run(fmt.Sprintf("counts %t, leader %s", counts, leader), func(t *testing.T) {
				t.Parallel()
				layout := "layout:\n  toc: { leader: " + leader + " }\n" + countsLayout(counts)
				dir := tocProject(t, "en", "", listProjectFiles(t, src, layout))
				wantPages(t, "footer", a4Pages(t, dir), footerOf, "1", "", next)
				toc, _ := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
				wantLists(t, leader, toc, "List of Figures", "Figure 0.1 Alfa|"+title, "Figure 0.2 Charlie|"+next,
					"List of Tables", "Table 0.1 Bravo|"+title, "Table 0.2 Delta|"+next)
			})
		}
	}
}

// An entry starts at offset 0, whatever the scope is, also in a list item, and in a div at
// the left edge of its content. The label word and the number stand in the place of the
// heading number: numbering.heading.gap and min_width apply, the other lines hang below the
// caption, and the page number is at the right edge.
func TestIntegrationLOFEntryLayout(t *testing.T) {
	realTypst(t)
	const gap, inset = 7, 9 // inset: border and padding of the div
	long := strings.TrimSpace(strings.Repeat("alfaalfa ", 25))
	for _, tc := range []struct {
		name, src   string
		left, right float64
	}{
		{"under a heading", "### start {-}\n\n%s\n\n", pageLeft, pageRight},
		{"in a list item", "## start {-}\n\n- item\n\n  %s\n\n", pageLeft, pageRight},
		{"first block of a list item", "## start {-}\n\n- %s\n\n", pageLeft, pageRight},
		{"in a div", "### start {-}\n\n::: {.panel}\n%s\n:::\n\n", pageLeft + 40 + inset, pageRight - inset},
	} {
		for _, list := range []string{"lof", "lot"} {
			for _, minWidth := range []float64{0, 80} {
				t.Run(fmt.Sprintf("%s, %s, min_width %g", tc.name, list, minWidth), func(t *testing.T) {
					t.Parallel()
					word, title := "Figure", "List of Figures"
					element := "![" + long + "](fig.png)\n"
					if list == "lot" {
						word, title, element = "Table", "List of Tables", twoRows+": "+long+"\n"
					}
					files := listProjectFiles(t, fmt.Sprintf(tc.src, "{"+list+"}")+afterTOC+"\n\n"+element,
						fmt.Sprintf("layout: { indent_step: 2em }\nnumbering: { heading: { gap: %dpt, min_width: %gpt } }\n", gap, minWidth))
					files["styles.yml"] = tocStyles(nil) + "  panel: { based_on: body, kind: box, border: { width: 2pt }, padding: 7pt, valign: top }\n"
					dir := tocProject(t, "en", "", files)
					build(t, ExitOK, dir)
					lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))
					for len(lines) > 0 && lineText(lines[0]) != title {
						lines = lines[1:]
					}
					if len(lines) < 3 || lineText(lines[1][:2]) != word+" 0.1" {
						t.Fatalf("want the title %s and an entry of 2 or more lines that starts with %s 0.1:\n%s", title, word, textOf(lines))
					}
					wantPt(t, "start of the title", lines[0].from(), tc.left)
					entry := lines[1:]
					number := entry[0][:2]
					wantPt(t, "start of the entry", number.from(), tc.left)
					captionX := tc.left + math.Max(minWidth, number.to()-number.from()+gap)
					wantPt(t, "start of the caption", entry[0][2].from, captionX)
					for i, l := range entry[1:] {
						wantPt(t, fmt.Sprintf("line %d", i+2), l.from(), captionX)
					}
					wantPt(t, "end of the page number", entry[len(entry)-1].to(), tc.right)
				})
			}
		}
	}
}

// align of toc_2 works as in the table of contents (doc 05, INV-NUM-7).
func TestIntegrationLOFAlign(t *testing.T) {
	realTypst(t)
	caption := strings.TrimSpace(strings.Repeat("lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod ", 4))
	for _, align := range []string{"center", "right"} {
		t.Run(align, func(t *testing.T) {
			t.Parallel()
			files := listProjectFiles(t, "{lof}\n\n"+afterTOC+"\n\n!["+caption+"](fig.png)\n", "layout: { toc: { leader: none } }\n")
			files["styles.yml"] = tocStyles(map[string]string{"toc_2": "align: " + align})
			dir := tocProject(t, "en", "", files)
			build(t, ExitOK, dir)
			lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))[1:]
			if len(lines) < 3 {
				t.Fatalf("the entry has %d lines, want 3 or more:\n%s", len(lines), textOf(lines))
			}
			for i, l := range lines[:len(lines)-1] {
				if align == "center" {
					wantPt(t, fmt.Sprintf("middle of line %d", i+1), middleOf(l), (pageLeft+pageRight)/2)
				} else {
					wantPt(t, fmt.Sprintf("end of line %d", i+1), l.to(), pageRight)
				}
			}
			last := lines[len(lines)-1]
			wantPt(t, "start of the last line", last.from(), pageLeft)
			wantPt(t, "end of the page number", last.to(), pageRight)
		})
	}
}

// The titles have the style toc_title and the entries toc_2, with the leader and the page
// number; toc_1 and toc_3 are not used. The other styles are blue.
func TestIntegrationLOFStyles(t *testing.T) {
	realTypst(t)
	files := listProjectFiles(t, listsSrc+"![Alfa]("+"blue.png"+")\n\n"+twoRows+": Bravo\n", "")
	files["styles.yml"] = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt, color: \"#0000ff\" } }\n" +
		"  toc_title: { font: { size: 10pt, color: \"#ff0000\" } }\n  toc_1: { font: { color: \"#0000ff\" } }\n" +
		"  toc_2: { font: { color: \"#ffff00\" } }\n  toc_3: { font: { color: \"#0000ff\" } }\n"
	delete(files, "fig.png")
	files["blue.png"] = redPNG(t, 24, 10)
	dir := tocProject(t, "en", "", files)
	build(t, ExitOK, dir)
	lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))
	if len(lines) != 4 {
		t.Fatalf("the lists have %d lines, want 4:\n%s", len(lines), textOf(lines))
	}
	img := renderedPages(t, dir)[0]
	// Whether a colour is used in the row of pixels at y, and from where to where.
	span := func(l pdfLine, match func(r, g, b uint32) bool) (from, to float64) {
		from, to = math.Inf(1), math.Inf(-1)
		for y := int((l[0].bottom - 9) * renderScale); y < int(l[0].bottom*renderScale); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if r, g, b, _ := img.At(x, y).RGBA(); match(r, g, b) {
					from, to = min(from, float64(x)/renderScale), max(to, float64(x+1)/renderScale)
				}
			}
		}
		return from, to
	}
	isBlue := func(r, g, b uint32) bool { return r < 0x3000 && g < 0x3000 && b > 0xd000 }
	for i, l := range lines {
		match, other := isRed, isYellow
		if i%2 == 1 {
			match, other = isYellow, isRed
		}
		// Side bearings and thin strokes of the letters.
		if from, to := span(l, match); math.Abs(from-l.from()) > 1.5 || math.Abs(to-l.to()) > 1.5 {
			t.Errorf("%q: its colour is from %.1fpt to %.1fpt, want all of the line from %.1fpt to %.1fpt", l.text(), from, to, l.from(), l.to())
		}
		for _, wrong := range []func(r, g, b uint32) bool{other, isBlue} {
			if from, _ := span(l, wrong); !math.IsInf(from, 1) {
				t.Errorf("%q has the colour of another style at %.1fpt", l.text(), from)
			}
		}
	}
}

// The gaps around and in the lists: each starts with toc_title and ends with toc_2, or
// with toc_title when it has no entries. The spacing of every style is different.
func TestINV_BE_3_Lists(t *testing.T) {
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
	const figures, tables = "![x](fig.png)\n\n![](fig.png)\n\n![x](fig.png)\n\n", twoRows + ": x\n\n" + twoRows + ": x\n\n"
	const unlisted = "![x](fig.png){-}\n\n![x](fig.png){#sch:x}\n\n" + twoRows + ": x {-}\n\n"
	for _, tc := range []struct {
		name, lists, rest string
		styles            []string // of the lines, from the one before the lists to the one after them
	}{
		{"lof", "{lof}", figures + tables, []string{"body", "toc_title", "toc_2", "toc_2", "toc_2", "body"}},
		{"lot", "{lot}", figures + tables, []string{"body", "toc_title", "toc_2", "toc_2", "body"}},
		{"both", "{lof}\n\n{lot}", figures + tables, []string{"body", "toc_title", "toc_2", "toc_2", "toc_2", "toc_title", "toc_2", "toc_2", "body"}},
		{"no figures", "{lof}\n\n{lot}", tables, []string{"body", "toc_title", "toc_title", "toc_2", "toc_2", "body"}},
		{"no tables", "{lof}\n\n{lot}", figures, []string{"body", "toc_title", "toc_2", "toc_2", "toc_2", "toc_title", "body"}},
		{"only unlisted elements", "{lof}\n\n{lot}", unlisted, []string{"body", "toc_title", "toc_title", "body"}},
		{"elements in containers", "{lof}\n\n{lot}", "::: {.abstract}\n![x](fig.png)\n:::\n\n- a\n\n  | h |\n  |---|\n",
			[]string{"body", "toc_title", "toc_2", "toc_title", "toc_2", "body"}},
		{"after {toc}", "{toc}\n\n{lof}", "# x\n\n" + figures, []string{"body", "toc_title", "toc_1", "toc_title", "toc_2", "toc_2", "toc_2", "body"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := listProjectFiles(t, "first\n\n"+tc.lists+"\n\nlast\n\n"+tc.rest, "")
			files["styles.yml"] = tocStyles(props)
			dir := tocProject(t, "en", "", files)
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

// The titles are locale labels, so {lof} and {lot} need a language, like {toc} (doc 10),
// also in a container and without entries. check and build report it alike.
func TestListsWithoutLanguage(t *testing.T) {
	noTypst(t)
	dir := newProject(t, map[string]string{"pgm.yml": "content: [main.md]\n", "main.md": "{lof}\n\nalfa\n\n{lot}\n\n::: {.abstract}\n{lof}\n:::\n"})
	for _, command := range []string{"check", "build"} {
		t.Run(command, func(t *testing.T) {
			code, _, stderr := run([]string{command, dir}, testVersion)
			if code != ExitUser {
				t.Errorf("exit code = %d, want %d", code, ExitUser)
			}
			wantDocDiags(t, stderr, []docDiag{
				docErr("main.md", 1, 1, "E-I18N-LANG", "language"),
				docErr("main.md", 5, 1, "E-I18N-LANG", "language"),
				docErr("main.md", 8, 1, "E-I18N-LANG", "language"),
			})
		})
	}
}
