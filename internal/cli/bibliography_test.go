package cli

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 030: citations and {bibliography} as they are printed (doc 06,
// Bibliography; doc 07, Citations and bibliography; D-57). The files and the messages are
// tested in bibliography_files_test.go.

// The two families of citation styles: a numeric one numbers the entries in the order of
// the citations, an author-date one sorts them by author.
const (
	numericStyle    = "iso-690-numeric"
	authorDateStyle = "iso-690-author-date"
)

// threeBooks has the entries alfa, bravo and charlie, in another order.
const threeBooks = `@book{charlie, author = {Charlie, Carl}, title = {Third}, publisher = {Press}, address = {Sofia}, year = {2003}}
@book{alfa, author = {Alfa, Anna}, title = {First}, publisher = {Press}, address = {Sofia}, year = {2001}}
@book{bravo, author = {Bravo, Boris}, title = {Second}, publisher = {Press}, address = {Sofia}, year = {2002}}
`

// The beginning of the printed entries of threeBooks.
const (
	alfaEntry, bravoEntry, charlieEntry = "ALFA, Anna", "BRAVO, Boris", "CHARLIE, Carl"
)

// bibProject returns a project with threeBooks and 10pt text in all styles. style is
// bibliography_style, "" for the default. files are added to it or replace its files.
func bibProject(t *testing.T, language, style, src string, files map[string]string) string {
	t.Helper()
	pgm := "language: " + language + "\ncontent: [main.md]\nbibliography: refs.bib\nfonts: { ignore_system: true }\n"
	if style != "" {
		pgm += "bibliography_style: " + style + "\n"
	}
	all := map[string]string{
		"pgm.yml": pgm, "refs.bib": threeBooks, "main.md": src, "styles.yml": tocStyles(nil), "layout.yml": noFooter,
		"fig.png": redPNG(t, 24, 10),
	}
	for name, data := range files {
		all[name] = data
	}
	return newProject(t, all)
}

func bibTestdata(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "bibliography", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// bibliographyLines builds a project without messages. It returns the lines before the
// title and those after it.
func bibliographyLines(t *testing.T, dir, title string) (text, list []pdfLine) {
	t.Helper()
	lines := printed(t, dir, "document.pdf")
	at := slices.IndexFunc(lines, func(l pdfLine) bool { return lineText(l) == title })
	if at < 0 {
		t.Fatalf("there is no line %q:\n%s", title, textOf(lines))
	}
	return lines[:at], lines[at+1:]
}

// wantEntries checks the first words of the entries, each of which is on one line. A
// numeric style has the number before them.
func wantEntries(t *testing.T, list []pdfLine, want ...string) {
	t.Helper()
	if len(list) != len(want) {
		t.Fatalf("the list has %d lines, want %d:\n%s", len(list), len(want), textOf(list))
	}
	for i, w := range want {
		if !strings.HasPrefix(lineText(list[i]), w) {
			t.Errorf("entry %d is %q, want %q", i+1, lineText(list[i]), w)
		}
	}
}

// numbered puts the numbers of the default style before the entries.
func numbered(entries ...string) []string {
	for i := range entries {
		entries[i] = fmt.Sprintf("%d. %s", i+1, entries[i])
	}
	return entries
}

// Acceptance: citations with several keys are printed as one group, in every place where a
// citation can stand. The text after them is text.
func TestIntegrationCitations(t *testing.T) {
	realTypst(t)
	const src = "A [@alfa; @bravo](x) b.\n\nB [@charlie].c\n\n## C [@bravo; @charlie] {-}\n\n- D *[@alfa; @charlie]* d\n\n" +
		"| E [@alfa; @bravo] |\n|---|\n| F [@charlie] |\n\n: G [@bravo; @charlie]\n\n::: {.abstract}\nH [@alfa]\n:::\n\n{bibliography}\n"
	for _, tc := range []struct {
		style string
		want  []string
	}{
		{"", []string{"A (1, 2)(x) b.", "B (3).c", "C (2, 3)", "● D (1, 3) d", "Table 0.1. G (2, 3)", "E (1, 2)", "F (3)", "H (1)"}},
		{"ieee", []string{"A [1], [2](x) b.", "B [3].c", "C [2], [3]", "● D [1], [3] d", "Table 0.1. G [2], [3]", "E [1], [2]", "F [3]", "H [1]"}},
		{authorDateStyle, []string{"A (Alfa 2001; Bravo 2002)(x) b.", "B (Charlie 2003).c", "C (Bravo 2002; Charlie 2003)",
			"● D (Alfa 2001; Charlie 2003) d", "Table 0.1. G (Bravo 2002; Charlie 2003)", "E (Alfa 2001; Bravo 2002)", "F (Charlie 2003)", "H (Alfa 2001)"}},
	} {
		t.Run(tc.style, func(t *testing.T) {
			t.Parallel()
			text, _ := bibliographyLines(t, bibProject(t, "en", tc.style, src, nil), "References")
			var got []string
			for _, l := range text {
				got = append(got, lineText(l))
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("the text is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// Acceptance: the title comes from the locale file, also from that of the project. It is
// not a heading: it has no number and no entry in the table of contents. Only the cited
// entries are in the list.
func TestIntegrationBibliographyTitle(t *testing.T) {
	realTypst(t)
	const src = "{toc}\n\n" + afterTOC + "\n\n# One\n\nText [@bravo; @alfa].\n\n{bibliography}\n\n# Two\n"
	const override = `Books *of* #x [1] $y$ _z_`
	for _, tc := range []struct{ name, language, override, contents, title string }{
		{"Bulgarian", "bg", "", "Съдържание", "Литература"},
		{"English", "en", "", "Contents", "References"},
		{"project locale", "en", override, "Contents", override},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{}
			if tc.override != "" {
				files["locales/"+tc.language+".yml"] = "names: { bibliography: '" + tc.override + "' }\n"
			}
			dir := bibProject(t, tc.language, "", src, files)
			code, _, stderr := run([]string{"build", dir}, testVersion)
			if code != ExitOK {
				t.Fatalf("exit code = %d\n%s", code, stderr)
			}
			wantDocDiags(t, stderr, []docDiag{docWarn("refs.bib", 1, 1, "W-CITE-UNUSED", "charlie")})
			lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
			var got []string
			for _, l := range lines {
				got = append(got, regexp.MustCompile(`(?: ?\.){5,} ?`).ReplaceAllString(lineText(l), " "))
			}
			for i, w := range []string{tc.contents, "1. One 1", "2. Two 1", afterTOC, "1. One", "Text (1, 2).", tc.title,
				"1. " + bravoEntry, "2. " + alfaEntry, "2. Two"} {
				if i >= len(got) || got[i] != w && !(strings.Contains(w, ", ") && strings.HasPrefix(got[i], w)) {
					t.Fatalf("line %d is not %q:\n%s", i+1, w, strings.Join(got, "\n"))
				}
			}
			if len(got) != 10 {
				t.Errorf("%d lines, want 10:\n%s", len(got), strings.Join(got, "\n"))
			}
		})
	}
}

// Acceptance: author-date styles sort Cyrillic before Latin in Bulgarian and after it in
// English, with И before Й and Ъ after Щ (doc 07, Language). A numeric style keeps the
// order of the citations.
func TestIntegrationBibliographyOrder(t *testing.T) {
	realTypst(t)
	const src = "[@yankov; @adams; @shterev; @jovkov; @irecek; @angelova; @muller; @aglov; @petrov]\n\n{bibliography}\n"
	cyrillic := []string{"Ангелова", "Иречек", "Йовков", "Петров", "Щерев", "Ъгълов", "Янков"}
	latin := []string{"Adams", "Müller"}
	cited := []string{"Янков", "Adams", "Щерев", "Йовков", "Иречек", "Ангелова", "Müller", "Ъгълов", "Петров"}
	cyrillicFirst, latinFirst := slices.Concat(cyrillic, latin), slices.Concat(latin, cyrillic)
	for _, tc := range []struct {
		language, style string
		want            []string
	}{
		{"bg", authorDateStyle, cyrillicFirst},
		{"bg", "apa", cyrillicFirst},
		{"bg", "chicago-author-date", cyrillicFirst},
		{"bg", "own.csl", cyrillicFirst},
		{"en", authorDateStyle, latinFirst},
		{"en", "apa", latinFirst},
		{"bg", "", cited},
		{"bg", "ieee", cited},
	} {
		t.Run(tc.language+" "+tc.style, func(t *testing.T) {
			t.Parallel()
			title := map[string]string{"bg": "Литература", "en": "References"}[tc.language]
			_, list := bibliographyLines(t, bibProject(t, tc.language, tc.style, src, map[string]string{
				"refs.bib": bibTestdata(t, "cyrillic.bib"), "own.csl": bibTestdata(t, "own.csl"),
			}), title)
			var got []string
			for _, l := range list {
				for _, name := range cited {
					if strings.Contains(strings.ToLower(lineText(l)), strings.ToLower(name)) {
						got = append(got, name)
					}
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("the order is %q, want %q:\n%s", got, tc.want, textOf(list))
			}
		})
	}
}

// Acceptance: the default style is iso-690-numeric for every language, and another
// built-in name and a CSL file work, from every place that doc 11 allows. The .bib file
// can be outside the project too.
func TestIntegrationBibliographyStyle(t *testing.T) {
	realTypst(t)
	const src = "Text [@bravo; @alfa; @charlie].\n\n{bibliography}\n"
	numeric := numbered(bravoEntry, alfaEntry, charlieEntry)
	own := []string{"own Alfa, Anna: First.", "own Bravo, Boris: Second.", "own Charlie, Carl: Third."}
	const ownText = "Text <Bravo; Alfa; Charlie>."
	for _, tc := range []struct {
		name, language, style, bib string // {root} is the parent of the project
		text                       string
		want                       []string
	}{
		{"default, English", "en", "", "refs.bib", "Text (1–3).", numeric},
		{"default, Bulgarian", "bg", "", "refs.bib", "Text (1–3).", numeric},
		{"default by its name", "en", numericStyle, "refs.bib", "Text (1–3).", numeric},
		{"ieee", "en", "ieee", "refs.bib", "Text [1], [2], [3].", []string{"[1] B. Bravo", "[2] A. Alfa", "[3] C. Charlie"}},
		{"CSL file in the project", "en", "csl/own.csl", "refs.bib", ownText, own},
		{"CSL file outside the project", "en", "../shared/own.csl", "refs.bib", ownText, own},
		{"CSL file with an absolute path", "en", "'{root}/shared/own.csl'", "refs.bib", ownText, own},
		{".bib file outside the project", "en", "", "../shared/other.bib", "Text (1–3).", numeric},
		{".bib file with an absolute path", "en", "", "'{root}/shared/other.bib'", "Text (1–3).", numeric},
		{"both outside the project", "en", "../shared/own.csl", "../shared/other.bib", ownText, own},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			csl := bibTestdata(t, "own.csl")
			dir := bibProject(t, tc.language, "", src, map[string]string{"csl/own.csl": csl})
			root := filepath.Dir(dir)
			writeFile(t, filepath.Join(root, "shared", "own.csl"), csl)
			writeFile(t, filepath.Join(root, "shared", "other.bib"), threeBooks)
			pgm := "language: " + tc.language + "\ncontent: [main.md]\nbibliography: " + tc.bib + "\nfonts: { ignore_system: true }\n"
			if tc.style != "" {
				pgm += "bibliography_style: " + tc.style + "\n"
			}
			writeFile(t, filepath.Join(dir, "pgm.yml"), strings.ReplaceAll(pgm, "{root}", filepath.ToSlash(root)))

			title := map[string]string{"bg": "Литература", "en": "References"}[tc.language]
			text, list := bibliographyLines(t, dir, title)
			if got := textOf(text); got != tc.text {
				t.Errorf("the text is %q, want %q", got, tc.text)
			}
			wantEntries(t, list, tc.want...)
		})
	}
}

// Acceptance: a numeric style numbers in the order of the text, although the copies of a
// heading and of captions stand before it. The copies in {toc}, {lof}, {lot} and {chapter}
// show no citation. The heading is the first chapter title of page 2, so its copy in the
// header there stands before the citations in the text.
func TestIntegrationCitationsInCopies(t *testing.T) {
	realTypst(t)
	const src = "{toc}\n\n{lof}\n\n{lot}\n\n" + afterTOC + "\n\n" + pageBreak + "Text [@charlie].\n\n# One [@alfa] two\n\n" +
		"![Fig [@bravo]](fig.png)\n\n" + twoRows + ": Tab [@bravo; @alfa]\n\n{bibliography}\n"
	layout := headerFooter(map[string]string{"center": "{chapter}"}, nil) + "  toc: { leader: none }\n"
	pages := a4Pages(t, bibProject(t, "en", "", src, map[string]string{"layout.yml": layout}))
	wantPages(t, "header", pages, headerOf, "Contents", "One two")
	copies, rest, ok := strings.Cut(pages[0].body+"\n"+pages[1].body, "\n"+afterTOC+"\n")
	if want := "Contents\n1. One two 2\nList of Figures\nFigure 1.1 Fig 2\nList of Tables\nTable 1.1 Tab 2"; !ok || copies != want {
		t.Errorf("the copies are\n%s\nwant\n%s", copies, want)
	}
	lines := strings.Split(rest, "\n")
	for _, want := range []string{"Text (1).", "1. One (2) two", "Figure 1.1. Fig (3)", "Table 1.1. Tab (2, 3)"} {
		if !slices.Contains(lines, want) {
			t.Errorf("there is no line %q in\n%s", want, rest)
		}
	}
	var entries []string
	for _, l := range lines[slices.Index(lines, "References")+1:] {
		entries = append(entries, strings.Trim(strings.Join(strings.Fields(l)[:3], " "), "."))
	}
	if want := numbered(charlieEntry, alfaEntry, bravoEntry); !slices.Equal(entries, want) {
		t.Errorf("the entries are %q, want %q", entries, want)
	}
}

// Acceptance: the gaps around the title and the list, and between the entries, are those of
// style.Gap, with both families of styles. The lines of one entry are line_gap apart. The
// spacing of every style is different.
func TestINV_BE_3_Bibliography(t *testing.T) {
	realTypst(t)
	const lineGap = 6
	// before_same, before_other, after_same, after_other
	spacing := map[string][4]float64{
		"body": {0, 1, 0, 2}, "toc_title": {9, 3, 8, 5}, "toc_1": {0.5, 7, 1, 11}, "toc_2": {3, 10, 3.5, 16},
		"bibliography": {1.5, 8.5, 2, 13},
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
	styles := tocStyles(props) + fmt.Sprintf("  bibliography: { line_gap: %dpt, %s, font: { size: 10pt } }\n", lineGap, props["bibliography"])
	long := strings.Replace(threeBooks, "{First}", "{First "+strings.TrimSpace(strings.Repeat("word ", 40))+"}", 1)

	const cited = "\n\n[@alfa; @bravo; @charlie]\n"
	entries := []string{"bibliography", "bibliography", "bibliography"}
	for _, tc := range []struct {
		name, before, src, rest string
		styles                  []string // of the lines, without those that continue an entry
	}{
		{"entries", "first", "{bibliography}", "last" + cited, slices.Concat([]string{"body", "toc_title"}, entries, []string{"body"})},
		{"one entry", "first", "{bibliography}", "last\n\n[@bravo]\n", []string{"body", "toc_title", "bibliography", "body"}},
		{"no citations", "first", "{bibliography}", "last\n", []string{"body", "toc_title", "body"}},
		{"after {toc}", "first\n\n{toc}", "{bibliography}", "last\n\n# x" + cited, slices.Concat([]string{"body", "toc_title", "toc_1", "toc_title"}, entries, []string{"body"})},
		{"in columns", "first", "::: {.columns n=2}\n{bibliography}\n:::", "last\n\n[@bravo]\n", []string{"body", "toc_title", "bibliography", "body"}},
	} {
		for _, style := range []string{numericStyle, authorDateStyle, "ieee", "apa"} {
			t.Run(tc.name+", "+style, func(t *testing.T) {
				t.Parallel()
				dir := bibProject(t, "en", style, tc.before+"\n\n"+tc.src+"\n\n"+tc.rest, map[string]string{"styles.yml": styles, "refs.bib": long})
				build(t, ExitOK, dir)
				lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
				starts := regexp.MustCompile(`(?i)^(?:\[?[123][\].] )?(?:[ABC]\. )?(?:alfa|bravo|charlie)\b`)
				n, inList, continued := 0, false, 0
				for i, l := range lines {
					text := lineText(l)
					if i > 0 && inList && text != "last" && !starts.MatchString(text) {
						continued++
						wantPt(t, "gap in an entry before "+text, l[0].bottom-lines[i-1][0].bottom-lineHeight, lineGap)
						continue
					}
					if i > 0 {
						a, b := tc.styles[n-1], tc.styles[n]
						wantPt(t, fmt.Sprintf("gap %d, between %s and %s", n, a, b), l[0].bottom-lines[i-1][0].bottom-lineHeight, gap(a, b))
					}
					inList = tc.styles[n] == "bibliography"
					if n++; n == len(tc.styles) {
						if text != "last" {
							t.Errorf("line %d is %q, want last:\n%s", i+1, text, textOf(lines))
						}
						break
					}
				}
				if n != len(tc.styles) {
					t.Fatalf("%d blocks, want %d:\n%s", n, len(tc.styles), textOf(lines))
				}
				if len(tc.styles) > 4 && continued == 0 {
					t.Errorf("no entry has a second line; the test needs one:\n%s", textOf(lines))
				}
			})
		}
	}
}

// The title and the list start at offset 0, whatever the scope is, also in a list item, and
// in a div at the left edge of its content (doc 06, Bibliography).
func TestIntegrationBibliographyLayout(t *testing.T) {
	realTypst(t)
	const inset = 9 // border and padding of the div
	for _, tc := range []struct {
		name, src string
		left      float64
	}{
		{"under a heading", "### start {-}\n\n{bibliography}\n", pageLeft},
		{"in a list item", "## start {-}\n\n- item\n\n  {bibliography}\n", pageLeft},
		{"first block of a list item", "## start {-}\n\n- {bibliography}\n", pageLeft},
		{"in a div", "### start {-}\n\n::: {.panel}\n{bibliography}\n:::\n", pageLeft + 40 + inset},
	} {
		for _, style := range []string{numericStyle, authorDateStyle} {
			t.Run(tc.name+", "+style, func(t *testing.T) {
				t.Parallel()
				dir := bibProject(t, "en", style, "[@alfa; @bravo; @charlie]\n\n"+tc.src, map[string]string{
					"layout.yml": "layout: { indent_step: 2em, footer: { center: \"\" } }\n",
					"styles.yml": tocStyles(nil) + "  panel: { based_on: body, kind: box, border: { width: 2pt }, padding: 7pt, valign: top }\n",
				})
				text, list := bibliographyLines(t, dir, "References")
				if len(list) != 3 {
					t.Fatalf("the list has %d lines, want 3:\n%s", len(list), textOf(list))
				}
				for _, l := range list {
					wantPt(t, "start of "+lineText(l), l.from(), tc.left)
				}
				for _, l := range printed(t, dir, "document.pdf")[len(text) : len(text)+1] {
					wantPt(t, "start of the title", l.from(), tc.left)
				}
			})
		}
	}
}

// Acceptance: the title has the style toc_title and the list the style bibliography, also
// its background, which is behind the entries but not behind the title.
func TestIntegrationBibliographyLook(t *testing.T) {
	realTypst(t)
	for _, style := range []string{numericStyle, authorDateStyle} {
		t.Run(style, func(t *testing.T) {
			t.Parallel()
			dir := bibProject(t, "en", style, "[@alfa; @bravo; @charlie]\n\n{bibliography}\n", map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n" +
					"  toc_title: { font: { size: 10pt, color: \"#ff0000\" } }\n  toc_2: { font: { color: \"#0000ff\" } }\n" +
					"  bibliography: { font: { size: 10pt, color: \"#ff0000\", background: \"#ffff00\" } }\n",
			})
			text, list := bibliographyLines(t, dir, "References")
			if len(list) != 3 {
				t.Fatalf("the list has %d lines, want 3:\n%s", len(list), textOf(list))
			}
			title := printed(t, dir, "document.pdf")[len(text)]
			img := renderedPages(t, dir)[0]
			// The part of a line that has pixels of a colour.
			has := func(l pdfLine, match func(r, g, b uint32) bool) (from, to float64) {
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
			for i, l := range append([]pdfLine{title}, list...) {
				// Side bearings and thin strokes of the letters.
				if from, to := has(l, isRed); math.Abs(from-l.from()) > 1.5 || math.Abs(to-l.to()) > 1.5 {
					t.Errorf("%q: red is from %.1fpt to %.1fpt, want all of the line from %.1fpt to %.1fpt", lineText(l), from, to, l.from(), l.to())
				}
				from, to := has(l, isYellow)
				if i == 0 && !math.IsInf(from, 1) {
					t.Errorf("the title has the background of the list")
				}
				if i > 0 && (math.Abs(from-pageLeft) > 0.5 || math.Abs(to-pageRight) > 0.5) {
					t.Errorf("%q: the background is from %.1fpt to %.1fpt, want the whole width", lineText(l), from, to)
				}
			}
		})
	}
}

// A list that is higher than a page continues on the next one, at its top.
func TestIntegrationBibliographyOverPages(t *testing.T) {
	realTypst(t)
	const entries = 30
	var bib, src strings.Builder
	for i := 0; i < entries; i++ {
		fmt.Fprintf(&bib, "@book{k%d, author = {Name%02d, A.}, title = {T}, publisher = {P}, address = {S}, year = {2001}}\n", i, i)
		fmt.Fprintf(&src, "[@k%d] ", i)
	}
	for _, style := range []string{numericStyle, authorDateStyle} {
		t.Run(style, func(t *testing.T) {
			t.Parallel()
			pages := smallPages(t, bibProject(t, "en", style, src.String()+"\n\n{pagebreak}\n\n{bibliography}\n", map[string]string{
				"refs.bib": bib.String(), "layout.yml": smallPage + headerFooter(nil, nil),
			}))
			if len(pages) < 3 {
				t.Fatalf("%d pages, want 3 or more", len(pages))
			}
			n := 0
			for i, p := range pages[1:] {
				lines := p.lines
				if i == 0 {
					lines = lines[1:] // the title
				} else {
					wantPt(t, fmt.Sprintf("first line of page %d", i+2), lines[0][0].bottom, pages[1].lines[0][0].bottom)
				}
				for _, l := range lines {
					if want := fmt.Sprintf("NAME%02d,", n); !strings.Contains(lineText(l), want) {
						t.Errorf("page %d has %q, want %s", i+2, lineText(l), want)
					}
					n++
				}
			}
			if n != entries {
				t.Errorf("%d entries, want %d", n, entries)
			}
		})
	}
}

// An inherited field and a parent that is not cited itself reach the list (INV-REF-5).
func TestINV_REF_5_Printed(t *testing.T) {
	realTypst(t)
	const bib = "@inproceedings{paper, author = {Alfa, Anna}, title = {First}, crossref = {proc}}\n" +
		"@proceedings{proc, title = {Proceedings}, booktitle = {Collected Papers}, year = 2020, publisher = {Press}, address = {Sofia}}\n"
	_, list := bibliographyLines(t, bibProject(t, "en", "", "[@paper]\n\n{bibliography}\n", map[string]string{"refs.bib": bib}), "References")
	if got := strings.Join(strings.Fields(textOf(list)), " "); !strings.HasPrefix(got, "1. "+alfaEntry) || !strings.Contains(got, "2020") {
		t.Errorf("the list is %q, want the entry of Alfa with the year of its parent", got)
	}
}
