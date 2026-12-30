package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 062: the titles of {toc}, {lof}, {lot}, {index} and {bibliography} set
// {chapter} like a level-1 heading, but are no headings (doc 06, Placeholders; D-69).

// titledDirectives are the directives that print a title, the key of its label in names,
// and the English label.
var titledDirectives = []struct{ name, key, label string }{
	{"toc", "contents", "Contents"},
	{"lof", "list_of_figures", "List of Figures"},
	{"lot", "list_of_tables", "List of Tables"},
	{"index", "index", "Index"},
	{"bibliography", "bibliography", "References"},
}

// chapterLayout prints {chapter} in the header and in the footer.
var chapterLayout = headerFooter(map[string]string{"left": "ch: {chapter}"}, map[string]string{"right": "in {chapter}"})

// chapterProject returns a project with chapterLayout. A bibliography is configured only
// for a source with {bibliography}, so that there is no message.
func chapterProject(t *testing.T, src, layout string, files map[string]string) string {
	t.Helper()
	all := map[string]string{"refs.bib": "@book{alfa, author = {Alfa, Anna}, title = {First}, publisher = {Press}, year = {2001}}\n"}
	if strings.Contains(src, "{bibliography}") {
		all["pgm.yml"] = "language: en\ncontent: [main.md]\nbibliography: refs.bib\nfonts: { ignore_system: true }\n"
	}
	for name, data := range files {
		all[name] = data
	}
	return elementProject(t, src, layout+chapterLayout, all)
}

// wantChapters checks {chapter} in the header and in the footer of every page.
func wantChapters(t *testing.T, pages []printedPage, want ...string) {
	t.Helper()
	var headers, footers []string
	for _, chapter := range want {
		headers = append(headers, strings.TrimSpace("ch: "+chapter))
		footers = append(footers, strings.TrimSpace("in "+chapter))
	}
	wantPages(t, "header", pages, headerOf, headers...)
	wantPages(t, "footer", pages, footerOf, footers...)
}

// chapterPage is the source of one page and the {chapter} expected on it.
type chapterPage struct{ src, want string }

func checkChapterPages(t *testing.T, files map[string]string, pages ...chapterPage) {
	t.Helper()
	var src, want []string
	for _, p := range pages {
		src = append(src, strings.TrimSpace(p.src))
		want = append(want, p.want)
	}
	wantChapters(t, a4Pages(t, chapterProject(t, strings.Join(src, "\n\n"+pageBreak)+"\n", "", files)), want...)
}

// listedBy is a paragraph with what the directive needs to build without a message.
func listedBy(directive string) string {
	switch directive {
	case "index":
		return "alfa [term]{.idx}"
	case "bibliography":
		return "alfa [@alfa]"
	}
	return "alfa"
}

// Acceptance: a directive on a new page after a chapter: {chapter} is its label, also on
// the page of text after it, until the next chapter. The label can come from the locale
// file of the project, where it is text and not markup, and the directive can be in a div.
func TestIntegrationChapterOfDirectives(t *testing.T) {
	realTypst(t)
	const override = "Own #x *y* [1]"
	for _, d := range titledDirectives {
		directive := "{" + d.name + "}"
		for _, tc := range []struct{ name, src, label string }{
			{"plain", directive, d.label},
			{"project locale", directive, override},
			{"in a div", "::: {.abstract}\n" + directive + "\n:::", d.label},
			{"in columns", "::: {.columns n=2}\n" + directive + "\n:::", d.label},
		} {
			t.Run(d.name+", "+tc.name, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{}
				if tc.label == override {
					files["locales/en.yml"] = "names: { " + d.key + ": '" + override + "' }\n"
				}
				checkChapterPages(t, files,
					chapterPage{"# Alfa\n\n" + listedBy(d.name), "Alfa"},
					chapterPage{tc.src, tc.label},
					chapterPage{"text", tc.label},
					chapterPage{"# Bravo", "Bravo"})
			})
		}
	}
}

// Acceptance: the first chapter title of a page wins on it, and the last one is in force
// on the next page, for a heading and a title in both orders and for two titles. Before
// the first title {chapter} is empty.
func TestIntegrationChapterOfTitlesOnOnePage(t *testing.T) {
	realTypst(t)
	checkChapterPages(t, nil,
		chapterPage{"text", ""},
		chapterPage{"text\n\n## Sub {-}", ""},
		chapterPage{"text\n\n{toc}", "Contents"}, // before the first level-1 heading
		chapterPage{"text", "Contents"},
		chapterPage{"{toc}\n\n# Alfa", "Contents"},
		chapterPage{"text", "Alfa"},
		chapterPage{"# Bravo\n\n[@alfa]\n\n{bibliography}", "Bravo"},
		chapterPage{"text", "References"},
		chapterPage{"text\n\n{lof}\n\n{lot}", "List of Figures"},
		chapterPage{"text", "List of Tables"})
}

// Acceptance: the title stays in force on the next pages of a long table of contents and
// of a long bibliography, and in the text after them, until the next chapter.
func TestIntegrationChapterOfLongLists(t *testing.T) {
	realTypst(t)
	const entries = 40
	var bib, cites strings.Builder
	for i := 0; i < entries; i++ {
		fmt.Fprintf(&bib, "@book{k%d, author = {Name%02d, A.}, title = {T}, publisher = {P}, year = {2001}}\n", i, i)
		fmt.Fprintf(&cites, "[@k%d] ", i)
	}
	src := "# Alfa\n\n" + pageBreak + "{toc}\n\n" + pageBreak + "after\n\n" + pageBreak +
		"# Bravo\n\n" + cites.String() + "\n\n" + strings.Repeat("## Sub\n\n", entries) + pageBreak +
		"{bibliography}\n\n" + pageBreak + "after\n\n" + pageBreak + "# Charlie\n"
	pages := smallPages(t, chapterProject(t, src, smallPage, map[string]string{"refs.bib": bib.String()}))

	// Every chapter title of this document is the first line of its page.
	titles := map[string]string{"1. Alfa": "Alfa", "Contents": "Contents", "2. Bravo": "Bravo", "References": "References", "3. Charlie": "Charlie"}
	var want []string
	current, count := "", map[string]int{}
	for _, p := range pages {
		first, _, _ := strings.Cut(p.body, "\n")
		if title, ok := titles[first]; ok {
			current = title
		}
		want = append(want, current)
		count[current]++
	}
	// Two or more pages of the list, and the text after it.
	if count["Contents"] < 3 || count["References"] < 3 || count["Alfa"] != 1 || count["Bravo"] == 0 || count["Charlie"] != 1 {
		t.Fatalf("pages by chapter: %v; the test needs 3 or more for each list", count)
	}
	wantChapters(t, pages, want...)
}

// Acceptance: a title that would be the last line of a page moves to the next page with its
// first entry (keep_with_next), and {chapter} follows it. Without keep_with_next it stays,
// and {chapter} is the title on that page. The number of lines before the title varies, so
// that this happens. The chapter heading is on the page before those lines, so {chapter}
// shows on which page the title counts.
func TestIntegrationChapterOfMovedTitle(t *testing.T) {
	realTypst(t)
	const first, last = 34, 50
	for _, d := range titledDirectives[:4] { // {bibliography} can be used only once
		for _, keep := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, keep_with_next %t", d.name, keep), func(t *testing.T) {
				t.Parallel()
				var sections []string
				for n := first; n <= last; n++ {
					sections = append(sections, fmt.Sprintf("# Chapter%d {-}\n\n", n)+pageBreak+strings.Repeat("filler\n\n", n)+"{"+d.name+"}\n\n")
				}
				src := strings.Join(sections, pageBreak) + pageBreak + "# End {-}\n\n[term]{.idx}\n\n![](fig.png)\n\n" + twoRows
				pages := a4Pages(t, chapterProject(t, src, "", map[string]string{
					"styles.yml": serif10 + fmt.Sprintf("  toc_title: { keep_with_next: %t }\n", keep),
				}))

				title := regexp.MustCompile(`^(?:Chapter[0-9]+|End|` + d.label + `)$`)
				var want []string
				before, inside, moved, atEnd := "", 0, 0, 0
				for _, p := range pages {
					lines := strings.Split(p.body, "\n")
					chapter := before
					if at := slices.IndexFunc(lines, title.MatchString); at >= 0 {
						chapter, before = lines[at], lines[at]
						switch {
						case chapter != d.label:
						case at == 0:
							moved++
						case at == len(lines)-1:
							atEnd++
						default:
							inside++
						}
					}
					want = append(want, chapter)
				}
				if inside == 0 || moved == 0 || (atEnd == 0) != keep {
					t.Errorf("%d titles inside, %d at the top and %d at the end of a page; the test needs the first two, and the last only without keep_with_next",
						inside, moved, atEnd)
				}
				wantChapters(t, pages, want...)
			})
		}
	}
}

// Owner decision of 2026-12-30: a directive whose label is empty prints no title, so it
// does not count for {chapter}. The chapter before it stays in force, also when that is a
// heading of the user directly before {toc}, and on the second page of the table.
func TestIntegrationChapterOfEmptyLabel(t *testing.T) {
	realTypst(t)
	for _, d := range titledDirectives {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			checkChapterPages(t, map[string]string{"locales/en.yml": "names: { " + d.key + ": \"\" }\n"},
				chapterPage{"# Alfa\n\n" + listedBy(d.name), "Alfa"},
				chapterPage{"text\n\n{" + d.name + "}", "Alfa"},
				chapterPage{"text", "Alfa"},
				chapterPage{"# Bravo", "Bravo"})
		})
	}
	t.Run("own heading before a long table", func(t *testing.T) {
		t.Parallel()
		src := "# Alfa\n\n" + pageBreak + "# Contents {-}\n\n{toc}\n\n" + pageBreak + "# Bravo\n\n" + strings.Repeat("## Sub\n\n", 40)
		pages := smallPages(t, chapterProject(t, src, smallPage, map[string]string{"locales/en.yml": "names: { contents: \"\" }\n"}))
		end := slices.IndexFunc(pages, func(p printedPage) bool { return strings.HasPrefix(p.body, "2. Bravo\n") })
		if end < 3 {
			t.Fatalf("the chapter after the table is on page %d; the table needs 2 or more pages", end+1)
		}
		want := []string{"Alfa"}
		for i := 1; i < len(pages); i++ {
			want = append(want, map[bool]string{true: "Contents", false: "Bravo"}[i < end])
		}
		wantChapters(t, pages, want...)
	})
}

// The titles are not headings (doc 06): they have no number and no entry in the table of
// contents, the text after them keeps the scope of the heading before them, and a list
// continues over them.
func TestIntegrationDirectiveTitlesAreNoHeadings(t *testing.T) {
	realTypst(t)
	const step = 20
	for _, d := range titledDirectives {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			src := "# One\n\n## Two\n\n" + listedBy(d.name) + "\n\n1) first\n\n{" + d.name + "}\n\nbravo\n\n{continue}\n1) second\n\n### Three\n\n# Four\n\n" +
				pageBreak + "{toc}\n"
			dir := chapterProject(t, src, "", nil)
			layout := strings.Replace(chapterLayout, "layout:\n", "layout:\n  indent_step: 2em\n", 1)
			writeFile(t, filepath.Join(dir, "layout.yml"), layout)
			pages := a4Pages(t, dir)
			if len(pages) != 2 {
				t.Fatalf("%d pages, want 2", len(pages))
			}
			from := map[string]float64{}
			for _, l := range pages[0].lines {
				from[lineText(l)] = l.from()
			}
			for line, want := range map[string]float64{
				d.label: pageLeft, "bravo": pageLeft + step, "1) first": from["bravo"], "2) second": from["1) first"],
				"1.1.1. Three": pageLeft + 2*step, "2. Four": pageLeft,
			} {
				if got, ok := from[line]; !ok {
					t.Errorf("there is no line %q:\n%s", line, pages[0].body)
				} else {
					wantPt(t, "start of "+line, got, want)
				}
			}
			var got []string
			for _, l := range strings.Split(pages[1].body, "\n") {
				got = append(got, regexp.MustCompile(`(?: ?\.){5,} ?`).ReplaceAllString(l, " "))
			}
			if want := []string{"Contents", "1. One 1", "1.1. Two 1", "1.1.1. Three 1", "2. Four 1"}; !slices.Equal(got, want) {
				t.Errorf("the table of contents is %q, want %q", got, want)
			}
		})
	}
}
