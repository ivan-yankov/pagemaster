package cli

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 069: heading numbers off (doc 05, Heading numbers off; D-75) and headings that
// start a page (doc 06, Headings that start a page; D-76), as they are printed. Footnotes next
// to a page start are tested in internal/emit, in heading_settings_test.go.

const numbersOff = "numbering: { heading: { enabled: false } }\n"

// startLayout is smallPage without header and footer, with these levels and more keys of
// `layout`.
func startLayout(levels, more string) string {
	return smallPage + headerFooter(nil, nil) + more + "  page_start_levels: " + levels + "\n"
}

// TestINV_PAGE_8: a heading of a listed level is the first text on its page, and a heading of
// another level starts no page. There is no blank page, and no message. smallPages fails for
// any message.
func TestINV_PAGE_8(t *testing.T) {
	realTypst(t)
	layouts := "  page_layouts:\n    two: { columns: 2 }\n    wide: { page: { width: 500pt } }\n"
	for _, tc := range []struct {
		name, levels, src string
		want              []string // the text of every page
	}{
		{"chosen level", "[1]", "alfa\n\n# bravo\n\ncharlie\n\n## delta\n\necho\n\n# foxtrot\n\ngolf\n",
			[]string{"alfa", "1. bravo\ncharlie\n1.1. delta\necho", "2. foxtrot\ngolf"}},
		{"deeper level only", "[2]", "# alfa\n\nbravo\n\n## charlie\n\n### delta\n\n# echo\n\n## foxtrot\n",
			[]string{"1. alfa\nbravo", "1.1. charlie\n1.1.1. delta\n2. echo", "2.1. foxtrot"}},
		{"unnumbered and appendix", "[1]", "alfa\n\n# bravo {-}\n\n{appendix}\n\n# charlie\n\n# delta {-}\n\n## echo\n",
			[]string{"alfa", "bravo", "Appendix 1 charlie", "delta\n1.1. echo"}},
		{"after a long text", "[1]", fillers(30) + "# alfa\n", []string{
			strings.TrimSpace(strings.Repeat("filler\n", 15)), strings.TrimSpace(strings.Repeat("filler\n", 15)), "1. alfa"}},

		{"start of the document", "[1]", "# alfa\n\nbravo\n", []string{"1. alfa\nbravo"}},
		{"only {appendix} before it", "[1]", "{appendix}\n\n# alfa\n\nbravo\n", []string{"Appendix 1 alfa\nbravo"}},
		{"after a title page", "[1]", titlePage("title") + "# alfa\n\nbravo\n", []string{"title", "1. alfa\nbravo"}},
		{"after a title page and {pagebreak}", "[1]", titlePage("title") + pageBreak + "# alfa\n", []string{"title", "1. alfa"}},
		{"after {pagebreak}", "[1]", "alfa\n\n" + pageBreak + "# bravo\n", []string{"alfa", "1. bravo"}},
		{"after two {pagebreak}", "[1]", "alfa\n\n" + pageBreak + pageBreak + "# bravo\n", []string{"alfa", "", "1. bravo"}},
		{"after {pages}", "[1]", "alfa\n\n{pages format=roman start=1}\n\n# bravo\n", []string{"alfa", "1. bravo"}},
		{"after {layout}", "[1]", "alfa\n\n{layout wide}\n\n# bravo\n\n# charlie\n", []string{"alfa", "1. bravo", "2. charlie"}},
		{"after {layout} and {pages}", "[1]", "alfa\n\n{layout wide}\n\n{pages format=roman start=1}\n\n# bravo\n", []string{"alfa", "1. bravo"}},
		{"directly after another one", "[1, 2]", "# alfa\n\n## bravo\n\n## charlie\n\ndelta\n\n# echo\n\n# foxtrot\n",
			[]string{"1. alfa", "1.1. bravo", "1.2. charlie\ndelta", "2. echo", "3. foxtrot"}},

		{"again after one column", "[1]", "# alfa\n\n{layout two}\n\n# bravo\n\ncharlie\n\n# delta\n\n{layout default}\n\necho\n\n# foxtrot\n",
			[]string{"1. alfa", "2. bravo\ncharlie\n3. delta", "echo", "4. foxtrot"}},
		{"after a container", "[1]", "alfa\n\n::: {.abstract}\n# bravo\n:::\n\n# charlie\n", []string{"alfa\n1. bravo", "2. charlie"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pages := smallPages(t, elementProject(t, tc.src, startLayout(tc.levels, layouts), map[string]string{"styles.yml": startStyles}))
			wantPages(t, "text", pages, bodyOf, tc.want...)
		})
	}
}

// startStyles has lines of 10pt with 5pt between them in every style of the tests, so that 15
// lines fill a page of smallPage.
var startStyles = func() string {
	s := "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, " + startSpacing + " }\n"
	for _, name := range []string{"h1", "h2", "h3"} {
		s += "  " + name + ": { font: { size: 10pt }, " + startSpacing + " }\n"
	}
	return s
}()

const startSpacing = "spacing: { before_same: 0pt, before_other: 0pt, after_same: 2pt, after_other: 2pt }"

// Acceptance: a heading in a container or in a layout with several columns ignores the setting:
// every word is printed where it is without the setting, and there is no message.
func TestINV_PAGE_8_Ignored(t *testing.T) {
	realTypst(t)
	const two = "  columns: 2\n"
	const content = "# alfa\n\nbravo\n\n## charlie\n\n# delta\n\necho\n"
	words := []string{"before", "alfa", "bravo", "charlie", "delta", "echo"}
	prefixed := func(first, other string) string {
		lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
		for i, l := range lines {
			if prefix := other; i == 0 || l != "" || strings.TrimSpace(other) != "" {
				if i == 0 {
					prefix = first
				}
				lines[i] = strings.TrimRight(prefix+l, " ")
			}
		}
		return strings.Join(lines, "\n") + "\n"
	}
	for _, tc := range []struct {
		name, src, layout string
		pages             int
	}{
		{"div", "before\n\n::: {.abstract}\n" + content + ":::\n", "", 1},
		{"title page", "before\n\n" + titlePage(content), "", 2},
		{"block quote", "before\n\n" + prefixed("> ", "> "), "", 1},
		{"list item", "before\n\n" + prefixed("- ", "  "), "", 1},
		{"div in a list item in a block quote", "before\n\n> - item\n>\n>   ::: {.abstract}\n" +
			strings.ReplaceAll(">   "+strings.ReplaceAll(content, "\n", "\n>   "), ">   \n", ">\n") + ":::\n", "", 1},
		{".columns div", "before\n\n" + inColumns(content), "", 1},
		{"columns of the document", "before\n\n" + content, two, 1},
		{"columns of a page layout", "before\n\n{layout two}\n\n" + content, "  page_layouts: { two: { columns: 2 } }\n", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"styles.yml": startStyles}
			want := smallPages(t, elementProject(t, tc.src, smallPage+headerFooter(nil, nil)+tc.layout, files))
			if len(want) != tc.pages {
				t.Fatalf("%d pages without the setting, want %d", len(want), tc.pages)
			}
			var got []string
			for _, p := range want {
				got = append(got, strings.Fields(p.body)...)
			}
			for _, w := range words {
				if n := len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return s != w })); n != 1 {
					t.Errorf("without the setting %q is printed %d times, want once", w, n)
				}
			}
			pages := smallPages(t, elementProject(t, tc.src, startLayout("[1, 2]", tc.layout), files))
			if !reflect.DeepEqual(pages, want) {
				t.Errorf("the setting changes the pages:\n%q\nwant:\n%q", bodies(pages), bodies(want))
			}
		})
	}
}

// bodies is the text of every page.
func bodies(pages []printedPage) (texts []string) {
	for _, p := range pages {
		texts = append(texts, p.body)
	}
	return texts
}

// There is no gap above a heading that starts a page, whatever the spacing of the styles is, and
// its offset, its scope and the page layout do not change.
func TestIntegrationPageStartPlace(t *testing.T) {
	realTypst(t)
	const heading = "{ font: { size: 10pt }, spacing: { before_same: 30pt, before_other: 30pt, after_other: 40pt } }\n"
	layout := startLayout("[1, 2]", "  indent_step: 20pt\n  page_layouts:\n    wide: { page: { width: 500pt }, margins: { left: 90pt } }\n")
	dir := elementProject(t, "## top {-}\n\nalfa\n\n# bravo {-}\n\ncharlie\n\n## delta {-}\n\necho\n\n{layout wide}\n\nfoxtrot\n\n## golf {-}\n\nhotel\n", layout,
		map[string]string{"styles.yml": serif10 + "  h1: " + heading + "  h2: " + heading})
	pages := smallPages(t, dir)
	wantPages(t, "text", pages, bodyOf, "top\nalfa", "bravo\ncharlie", "delta\necho", "foxtrot", "golf\nhotel")
	top, below := pages[0].lines[0][0].bottom, pages[0].lines[1][0].bottom
	for i, want := range []struct{ width, left float64 }{
		{400, smallLeft + 20}, {400, smallLeft}, {400, smallLeft + 20}, {500, 90}, {500, 90 + 20},
	} {
		p, name := pages[i], fmt.Sprintf(" of page %d", i+1)
		wantPt(t, "width"+name, p.width, want.width)
		wantPt(t, "first line"+name, p.lines[0][0].bottom, top)
		if len(p.lines) > 1 {
			wantPt(t, "start of the heading"+name, p.lines[0].from(), want.left)
			wantPt(t, "start of the text"+name, p.lines[1].from(), want.left)
			wantPt(t, "text below the heading"+name, p.lines[1][0].bottom, below)
		}
	}
}

// Acceptance: {page}, {pages} and {chapter} are correct on a page that a heading starts. The
// break starts no section, so the numbers go on. On a page started by a level-2 heading, also
// the second one of a chapter, {chapter} is that of the level-1 heading before it.
func TestIntegrationPageStartRunningTexts(t *testing.T) {
	realTypst(t)
	layout := func(more string) string {
		return smallPage + headerFooter(map[string]string{"left": "ch: {chapter}"}, map[string]string{"center": "{page} of {pages}"}) +
			"  page_start_levels: [1, 2]\n" + more
	}
	for _, tc := range []struct {
		name, src, more, config  string
		texts, chapters, numbers []string
	}{
		{"chapters and sections", "alfa\n\n# Bravo\n\ntext\n\n## Charlie\n\n## Delta\n\n# Echo\n\n## Foxtrot\n", "", "",
			[]string{"alfa", "1. Bravo\ntext", "1.1. Charlie", "1.2. Delta", "2. Echo", "2.1. Foxtrot"},
			[]string{"", "Bravo", "Bravo", "Bravo", "Echo", "Echo"},
			[]string{"1 of 6", "2 of 6", "3 of 6", "4 of 6", "5 of 6", "6 of 6"}},
		{"numbers off", "# Alfa\n\n## Bravo\n\n## Charlie\n\n# Delta\n", "", numbersOff,
			[]string{"Alfa", "Bravo", "Charlie", "Delta"}, []string{"Alfa", "Alfa", "Alfa", "Delta"},
			[]string{"1 of 4", "2 of 4", "3 of 4", "4 of 4"}},
		{"in sections of page numbers", "# Alfa {-}\n\n# Bravo {-}\n\n{pages format=roman start=3}\n\n# Charlie {-}\n\n## Delta {-}\n\n{pages format=arabic start=1}\n\necho\n\n## Foxtrot {-}\n",
			"", "", []string{"Alfa", "Bravo", "Charlie", "Delta", "echo", "Foxtrot"},
			[]string{"Alfa", "Bravo", "Charlie", "Charlie", "Charlie", "Charlie"},
			[]string{"1 of 2", "2 of 2", "III of IV", "IV of IV", "1 of 2", "2 of 2"}},
		{"first number of the document", "# Alfa {-}\n\n# Bravo {-}\n", "  page_numbering: { format: roman, start: 9 }\n", "",
			[]string{"Alfa", "Bravo"}, []string{"Alfa", "Bravo"}, []string{"IX of X", "X of X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pages := smallPages(t, elementProject(t, tc.src, layout(tc.more)+tc.config, nil))
			wantPages(t, "text", pages, bodyOf, tc.texts...)
			wantPages(t, "footer", pages, footerOf, tc.numbers...)
			var headers []string
			for _, chapter := range tc.chapters {
				headers = append(headers, strings.TrimSpace("ch: "+chapter))
			}
			wantPages(t, "header", pages, headerOf, headers...)
		})
	}

	t.Run("after a title page that is not counted", func(t *testing.T) {
		t.Parallel()
		pages := smallPages(t, elementProject(t, titlePage("title")+"# Alfa {-}\n\n# Bravo {-}\n", layout(""), nil))
		wantPages(t, "text", pages, bodyOf, "title", "Alfa", "Bravo")
		wantPages(t, "footer", pages, footerOf, "", "1 of 2", "2 of 2")
		wantPages(t, "header", pages, headerOf, "", "ch: Alfa", "ch: Bravo")
	})
}

// Acceptance: each setting works without the other, and both work together.
func TestIntegrationHeadingSettingsTogether(t *testing.T) {
	realTypst(t)
	const src = "alfa\n\n# bravo\n\n## charlie\n\n# delta\n\necho\n"
	for _, tc := range []struct {
		name, levels, config string
		want                 []string
	}{
		{"none", "[]", "", []string{"alfa\n1. bravo\n1.1. charlie\n2. delta\necho"}},
		{"numbers off", "[]", numbersOff, []string{"alfa\nbravo\ncharlie\ndelta\necho"}},
		{"page starts", "[1]", "", []string{"alfa", "1. bravo\n1.1. charlie", "2. delta\necho"}},
		{"both", "[1]", numbersOff, []string{"alfa", "bravo\ncharlie", "delta\necho"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantPages(t, "text", smallPages(t, elementProject(t, src, startLayout(tc.levels, "")+tc.config, nil)), bodyOf, tc.want...)
		})
	}
}

// offProject is a project with a table of contents without leaders, and with heading numbers
// off.
func offProject(t *testing.T, files map[string]string) string {
	t.Helper()
	all := map[string]string{"layout.yml": "layout: { toc: { leader: none }, footer: { center: \"\" } }\n" +
		"numbering:\n  heading: { enabled: false }\n  appendix: { pattern: \"{n:alpha_upper}\" }\n"}
	for name, data := range files {
		all[name] = data
	}
	return tocProject(t, "en", "", all)
}

// wantHeadings checks the entries of the table of contents and the text after it.
func wantHeadings(t *testing.T, dir string, entries []string, text ...string) {
	t.Helper()
	if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
		t.Errorf("pgm check: exit code %d, want %d without a message:\n%s", code, ExitOK, stderr)
	}
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	toc, rest := pdfTOC(t, dir+"/build/document.pdf")
	got := strings.Split(strings.TrimSpace(toc), "\n")[1:] // without the title
	number := regexp.MustCompile(` [0-9]+$`)               // of the page
	for i, e := range got {
		if !number.MatchString(e) {
			t.Errorf("entry %q has no page number", e)
		}
		got[i] = number.ReplaceAllString(e, "")
	}
	if !slices.Equal(got, entries) {
		t.Errorf("the entries are\n%q\nwant\n%q", got, entries)
	}
	if lines := strings.Split(strings.TrimSpace(rest), "\n"); !slices.Equal(lines, text) {
		t.Errorf("the text is\n%q\nwant\n%q", lines, text)
	}
}

// TestINV_NUM_1_NumbersOff: without numbers no heading outside the appendix shows one, in the
// text and in the table of contents, where its entry stays. This holds at every level, also
// deeper than `levels`, and in containers.
func TestINV_NUM_1_NumbersOff(t *testing.T) {
	realTypst(t)
	dir := offProject(t, map[string]string{"main.md": "{toc}\n\n" + afterTOC + "\n\n# Alfa\n\n## Bravo\n\n### Charlie\n\n#### Delta\n\n###### Echo\n\n" +
		"# Foxtrot {-}\n\n::: {.abstract}\n## Golf\n:::\n\n> # Hotel\n\n- india\n\n  ## Juliett\n"})
	wantHeadings(t, dir, []string{"Alfa", "Bravo", "Charlie", "Foxtrot", "Golf", "Hotel", "Juliett"},
		"Alfa", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel", "● india", "Juliett")
}

// TestINV_NUM_3_NumbersOff: numbers off has no effect in the appendix. Headings of every level
// keep their numbers there, level 1 also its word, in later content files too, and references
// show them.
func TestINV_NUM_3_NumbersOff(t *testing.T) {
	realTypst(t)
	dir := offProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [a.md, b.md]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n",
		"a.md": "{toc}\n\n" + afterTOC + "\n\n# Alfa\n\n## Bravo\n\nSee {@app:c}, {@sec:d} and {@sec:e}.\n\n{appendix}\n\n" +
			"# Charlie {#app:c}\n\n## Delta {#sec:d}\n\n### Echo {#sec:e}\n\n# Foxtrot {-}\n\n::: {.abstract}\n## Golf\n:::\n",
		"b.md": "# Hotel\n\n## India\n",
	})
	appendix := []string{"Appendix A Charlie", "A.1. Delta", "A.1.1. Echo", "Foxtrot", "A.2. Golf", "Appendix B Hotel", "B.1. India"}
	wantHeadings(t, dir, append([]string{"Alfa", "Bravo"}, appendix...),
		append([]string{"Alfa", "Bravo", "See Appendix A, Section A.1. and Section A.1.1.."}, appendix...)...)
}

// TestINV_NUM_2_NumbersOff: elements keep their numbers without heading numbers. Outside the
// appendix {h1} stays 0 and reset_on: h1 never resets; the resets at the start of the appendix
// and at its level-1 headings stay. With the settings that doc 05 recommends, the elements are
// numbered 1, 2, 3 through the whole document.
func TestINV_NUM_2_NumbersOff(t *testing.T) {
	realTypst(t)
	src := "# One\n\n" + fourElements("a") + "# Two\n\n" + fourElements("b") + "{appendix}\n\n# Three\n\n" + fourElements("c") + "# Four\n\n" + fourElements("d")
	element := func(pattern, reset string) string {
		s := fmt.Sprintf("  equation: { pattern: \"(%s)\", reset_on: %s }\n", pattern, reset)
		for _, kind := range []string{"figure", "table", "scheme"} {
			s += fmt.Sprintf("  %s: { pattern: %q, reset_on: %s }\n", kind, pattern, reset)
		}
		return s
	}
	for _, tc := range []struct {
		name, elements string
		want           [4]string // the numbers of the elements a to d
	}{
		{"base patterns", "", [4]string{"0.1", "0.2", "1.1", "2.1"}},
		{"recommended settings", element("{n}", "never"), [4]string{"1", "2", "3", "4"}},
		{"{n} with reset_on: h1", element("{n}", "h1"), [4]string{"1", "2", "1", "1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, "numbering:\n  heading: { enabled: false }\n"+tc.elements, nil), "document.pdf")
			for i, id := range []string{"a", "b", "c", "d"} {
				wantEquations(t, lines, "eq"+id+" ("+tc.want[i]+")")
				wantLines(t, lines, "Figure "+tc.want[i]+". fig"+id)
				wantLines(t, lines, "Scheme "+tc.want[i]+". sch"+id)
				wantLines(t, lines, "Table "+tc.want[i]+". tbl"+id)
			}
		})
	}
}
