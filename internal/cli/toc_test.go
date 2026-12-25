package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// afterTOC is a paragraph that separates the table of contents from the rest.
const afterTOC = "endofcontents"

const serifStyles = "styles:\n  body: { font: { family: \"Libertinus Serif\" } }\n"

// tocProject returns a project that starts with a table of contents. files are
// added to it or replace its files.
func tocProject(t *testing.T, language, src string, files map[string]string) string {
	t.Helper()
	all := map[string]string{
		"pgm.yml":    "language: " + language + "\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": serifStyles,
		"main.md":    "{toc}\n\n" + afterTOC + "\n\n" + src,
	}
	for name, data := range files {
		all[name] = data
	}
	return newProject(t, all)
}

// pdfTOC returns the text of a PDF before and after afterTOC, with one space
// between words. The test is skipped without pdftotext.
func pdfTOC(t *testing.T, pdf string) (toc, rest string) {
	t.Helper()
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the text of the PDF is not checked")
	}
	out, err := exec.Command(tool, "-layout", "-enc", "UTF-8", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	toc, rest, ok := strings.Cut(strings.Join(lines, "\n"), afterTOC)
	if !ok {
		t.Fatalf("the PDF does not contain %q:\n%s", afterTOC, out)
	}
	return toc, rest
}

// Acceptance: the entries show the same numbers as the headings, for all heading
// formats of doc 05. The numbers are those of TestGoldenHeadings in
// internal/emit.
func TestIntegrationTOCNumbers(t *testing.T) {
	realTypst(t)
	for _, name := range []string{"headings-flat-roman", "headings-flat-arabic", "headings-hierarchical"} {
		t.Run(name, func(t *testing.T) {
			dir := copyProject(t, filepath.Join("..", "..", "testdata", "emit", name))
			main := filepath.Join(dir, "main.md")
			src, err := os.ReadFile(main)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, main, "{toc}\n\n"+afterTOC+"\n\n"+string(src))
			golden, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "emit", name, "numbers.txt"))
			if err != nil {
				t.Fatal(err)
			}
			build(t, ExitOK, dir)
			toc, rest := pdfTOC(t, filepath.Join(dir, "build", "headings.pdf"))

			// The title and one entry for every heading, and nothing else. The
			// title has no entry; an unnumbered heading has one without a number.
			entries := strings.Split(strings.TrimSpace(toc), "\n")[1:]
			headings := strings.Split(strings.TrimSpace(string(golden)), "\n")
			if len(entries) != len(headings) {
				t.Fatalf("%d entries for %d headings:\n%s", len(entries), len(headings), toc)
			}
			for i, heading := range headings {
				// The entry ends with a leader and the page number.
				if !regexp.MustCompile(`^` + regexp.QuoteMeta(heading) + `[ .]*[0-9]+$`).MatchString(entries[i]) {
					t.Errorf("entry %d is %q, want that of %q", i+1, entries[i], heading)
				}
				at := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(heading) + `$`).FindStringIndex(rest)
				if at == nil {
					t.Fatalf("the document has no heading %q, or it is out of order:\n%s", heading, rest)
				}
				rest = rest[at[1]:]
			}
		})
	}
}

// Acceptance: the title comes from the locale file, also from that of the
// project. It is text, not markup.
func TestIntegrationTOCTitle(t *testing.T) {
	realTypst(t)
	const override = `Index *of* #x [1] $y$ _z_`
	for _, tc := range []struct {
		name, language string
		files          map[string]string
		want           string
	}{
		{"Bulgarian", "bg", nil, "Съдържание"},
		{"English", "en", nil, "Contents"},
		{"project locale", "en", map[string]string{"locales/en.yml": "names:\n  contents: '" + override + "'\n"}, override},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := tocProject(t, tc.language, "# Alfa\n", tc.files)
			build(t, ExitOK, dir)
			toc, rest := pdfTOC(t, filepath.Join(dir, "build", "document.pdf"))
			if title, _, _ := strings.Cut(toc, "\n"); title != tc.want {
				t.Errorf("the title is %q, want %q", title, tc.want)
			}
			// It is not an entry of its own and does not take a number.
			if n := strings.Count(toc+rest, tc.want); n != 1 {
				t.Errorf("%q is in the document %d times, want once", tc.want, n)
			}
			if !regexp.MustCompile(`(?m)^1\. Alfa$`).MatchString(rest) {
				t.Errorf("the first heading does not have the number 1.:\n%s", rest)
			}
		})
	}
}

// The locale strings are in resolved.typ and not in the library or in body.typ
// (doc 08; INV-I18N-1). {toc} is one block of body.typ with a source position
// (INV-BE-7). This needs no Typst.
func TestBuildTOCFiles(t *testing.T) {
	onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
	for _, tc := range []struct{ name, language, override, want string }{
		{"Bulgarian", "bg", "", "Съдържание"},
		{"English", "en", "", "Contents"},
		{"project locale", "en", "What is inside", "What is inside"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"main.md": "Alfa.\n\n{toc}\n\n# Bravo\n"}
			if tc.override != "" {
				files["locales/en.yml"] = "names: { contents: \"" + tc.override + "\" }\n"
			}
			dir := tocProject(t, tc.language, "", files)
			build(t, ExitOK, dir)
			out := readTree(t, filepath.Join(dir, "build"))
			if !strings.Contains(out["resolved.typ"], `"`+tc.want+`"`) {
				t.Errorf("resolved.typ does not contain the label %q", tc.want)
			}
			for _, name := range []string{"body.typ", "pgm.typ"} {
				if strings.Contains(out[name], tc.want) {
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
				found = found || l.SourceLine == 3 && strings.Contains(body[l.Line-1], "#pm-toc")
			}
			if !found {
				t.Errorf("no line of body.typ with #pm-toc maps to line 3 of main.md:\n%s", out["body.typ"])
			}
		})
	}
}

// Acceptance: the defaults of layout.toc.depth and leader, and the effect of
// other values. The page number stays at the right edge without a leader.
func TestIntegrationTOCDepthAndLeader(t *testing.T) {
	realTypst(t)
	titles := []string{"Alfa", "Bravo", "Charlie", "Delta"} // of level 1 to 4
	for _, tc := range []struct {
		name, toc string
		depth     int
		leader    bool
	}{
		{"default", "{}", 3, true},
		{"depth 1", "{ depth: 1 }", 1, true},
		{"depth 2, no leader", "{ depth: 2, leader: none }", 2, false},
		{"explicit defaults", "{ depth: 3, leader: dots }", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := tocProject(t, "en", "# Alfa\n\n## Bravo\n\n### Charlie\n\n#### Delta\n", map[string]string{
				"layout.yml": "layout: { toc: " + tc.toc + " }\nnumbering: { heading: { levels: [\"{h1}.\", \"{h2}.\", \"{h3}.\", \"{h4}.\"] } }\n",
			})
			build(t, ExitOK, dir)
			lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
			for i, title := range titles {
				if got, want := strings.Contains(textOf(untilTOCEnd(t, lines)), title), i < tc.depth; got != want {
					t.Errorf("entry for %s: %t, want %t", title, got, want)
				}
			}
			for i, l := range untilTOCEnd(t, lines)[1:] {
				text := strings.ReplaceAll(l.text(), " ", "")
				if got := strings.Contains(text, "...."); got != tc.leader {
					t.Errorf("entry %q: leader = %t, want %t", l.text(), got, tc.leader)
				}
				if want := "1." + titles[i] + "1"; !tc.leader && text != want {
					t.Errorf("entry %q, want %q without spaces", l.text(), want)
				}
				wantPt(t, "right edge of "+titles[i], l.to(), pageRight)
			}
		})
	}
}

// The title has the style toc_title and the entries of level k the style toc_<k>.
// Each style has a colour of its own; the headings are black.
func TestIntegrationTOCStyles(t *testing.T) {
	realTypst(t)
	dir := tocProject(t, "en", "# Alfa\n\n## Bravo\n\n### Charlie\n", map[string]string{
		"styles.yml": serifStyles + `  toc_title: { font: { color: "#ff0000" } }
  toc_1: { font: { color: "#00ff00" } }
  toc_2: { font: { color: "#0000ff" } }
  toc_3: { font: { color: "#ff00ff" } }
`,
	})
	build(t, ExitOK, dir)
	img := renderBuild(t, dir)
	last := -1
	for _, c := range []struct {
		style   string
		r, g, b bool
	}{
		{"toc_title", true, false, false}, {"toc_1", false, true, false},
		{"toc_2", false, false, true}, {"toc_3", true, false, true},
	} {
		row := firstRow(img, c.r, c.g, c.b)
		if row < 0 {
			t.Errorf("no text has the colour of %s", c.style)
			continue
		}
		if row <= last {
			t.Errorf("the text of %s starts in row %d, want it below row %d", c.style, row, last)
		}
		last = row
	}
}

// renderBuild renders the first page of a project that was built.
func renderBuild(t *testing.T, dir string) image.Image {
	t.Helper()
	page := filepath.Join(t.TempDir(), "page-{p}.png")
	cmd := exec.Command("typst", "--color", "never", "compile", "--root", dir, "--ignore-system-fonts",
		"--ppi", "288", filepath.Join(dir, "build", "main.typ"), page)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, msg)
	}
	f, err := os.Open(strings.Replace(page, "{p}", "1", 1))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// firstRow returns the first pixel row with the colour whose channels are full
// or zero, or -1.
func firstRow(img image.Image, r, g, b bool) int {
	is := func(value uint32, full bool) bool {
		if full {
			return value > 0xd000
		}
		return value < 0x3000
	}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if cr, cg, cb, _ := img.At(x, y).RGBA(); is(cr, r) && is(cg, g) && is(cb, b) {
				return y
			}
		}
	}
	return -1
}

// The left and the right edge of the text in pt: A4 with margins of 25mm.
const (
	pageLeft  = 25 / 25.4 * 72
	pageRight = (210 - 25) / 25.4 * 72
)

// pdfWord is a word with its box in pt from the top left corner of the page.
type pdfWord struct {
	from, to, bottom float64
	text             string
}

type pdfLine []pdfWord

func (l pdfLine) from() float64 { return l[0].from }
func (l pdfLine) to() float64   { return l[len(l)-1].to }

func (l pdfLine) text() string {
	var words []string
	for _, w := range l {
		words = append(words, w.text)
	}
	return strings.Join(words, " ")
}

func textOf(lines []pdfLine) string {
	var all []string
	for _, l := range lines {
		all = append(all, l.text())
	}
	return strings.Join(all, "\n")
}

var bboxWord = regexp.MustCompile(`<word xMin="([-0-9.]+)" yMin="[-0-9.]+" xMax="([0-9.]+)" yMax="([0-9.]+)">(.*?)</word>`)

// pdfLines returns the lines of the first page of a PDF from top to bottom. The
// test is skipped without pdftotext.
func pdfLines(t *testing.T, pdf string) []pdfLine {
	t.Helper()
	return pdfPages(t, pdf)[0]
}

// pdfPages returns the lines of every page of a PDF, as pdfLines.
func pdfPages(t *testing.T, pdf string) [][]pdfLine {
	t.Helper()
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the layout of the PDF is not checked")
	}
	out, err := exec.Command(tool, "-bbox", "-enc", "UTF-8", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	var pages [][]pdfLine
	for _, page := range strings.Split(string(out), "<page ")[1:] {
		pages = append(pages, linesOf(t, page))
	}
	if len(pages) == 0 {
		t.Fatalf("pdftotext gives no pages:\n%s", out)
	}
	return pages
}

// linesOf returns the lines of one page of the output of pdftotext -bbox.
func linesOf(t *testing.T, page string) []pdfLine {
	t.Helper()
	var words []pdfWord
	for _, m := range bboxWord.FindAllStringSubmatch(page, -1) {
		var n [3]float64
		for i := range n {
			var err error
			if n[i], err = strconv.ParseFloat(m[i+1], 64); err != nil {
				t.Fatal(err)
			}
		}
		words = append(words, pdfWord{n[0], n[1], n[2], html.UnescapeString(m[4])})
	}
	slices.SortStableFunc(words, func(a, b pdfWord) int {
		if math.Abs(a.bottom-b.bottom) > 2 {
			return cmp.Compare(a.bottom, b.bottom)
		}
		return cmp.Compare(a.from, b.from)
	})
	var lines []pdfLine
	for _, w := range words {
		if n := len(lines); n > 0 && math.Abs(lines[n-1][0].bottom-w.bottom) <= 2 {
			lines[n-1] = append(lines[n-1], w)
		} else {
			lines = append(lines, pdfLine{w})
		}
	}
	return lines
}

// untilTOCEnd returns the lines before the one with afterTOC.
func untilTOCEnd(t *testing.T, lines []pdfLine) []pdfLine {
	t.Helper()
	for i, l := range lines {
		if l.text() == afterTOC && i > 0 {
			return lines[:i]
		}
	}
	t.Fatalf("the first page has no line %q after a table of contents:\n%s", afterTOC, textOf(lines))
	return nil
}

func wantPt(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.1 {
		t.Errorf("%s: %.2fpt, want %.2fpt", what, got, want)
	}
}

// tocStyles returns styles.yml in which every style of the tests is regular
// 10pt Libertinus Serif, so that lines of different styles can be compared.
// props are added to a style.
func tocStyles(props map[string]string) string {
	var b strings.Builder
	b.WriteString("styles:\n")
	for _, name := range []string{"body", "h1", "h2", "h3", "toc_title", "toc_1", "toc_2", "toc_3"} {
		fmt.Fprintf(&b, "  %s:\n    bold: false\n    keep_with_next: false\n", name)
		if p, ok := props[name]; ok {
			b.WriteString("    " + p + "\n")
		}
		if !strings.Contains(props[name], "font:") {
			b.WriteString("    font: { family: \"Libertinus Serif\", size: 10pt }\n")
		}
	}
	return b.String()
}

// Acceptance: an entry starts at (k-1) * indent_step, also when {toc} is under a
// deeper heading; continuation lines hang; the page number is at the right edge
// of the last line. The number is measured in the style of the entry, and
// numbering.heading.gap and min_width apply, but not without a number.
func TestIntegrationTOCEntryLayout(t *testing.T) {
	realTypst(t)
	const step, gap = 20, 7
	long := func(word string) string { return strings.TrimSpace(strings.Repeat(word+" ", 25)) }
	src := "### start {-}\n\n{toc}\n\n" + afterTOC + "\n\n# " + long("alfaalfa") + "\n\n## " + long("bravobravo") +
		"\n\n### " + long("charlie") + "\n\n## " + long("deltadelta") + " {-}\n"
	entries := []struct {
		word, number string
		level        int
	}{
		{"start", "", 3}, {"alfaalfa", "1.", 1}, {"bravobravo", "1.1.", 2}, {"charlie", "1.1.1.", 3}, {"deltadelta", "", 2},
	}
	for _, minWidth := range []float64{0, 60} {
		t.Run(fmt.Sprintf("min_width %gpt", minWidth), func(t *testing.T) {
			dir := tocProject(t, "en", "", map[string]string{
				"main.md": src,
				// 2em of the body are 20pt; in toc_1 they would be 32pt.
				"styles.yml": tocStyles(map[string]string{"toc_1": `font: { family: "Libertinus Serif", size: 16pt }`}),
				"layout.yml": fmt.Sprintf("layout: { indent_step: 2em }\nnumbering: { heading: { gap: %dpt, min_width: %gpt } }\n", gap, minWidth),
			})
			build(t, ExitOK, dir)
			// The first line is the heading "start".
			lines := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))[1:]
			if lines[0].text() != "Contents" {
				t.Fatalf("the first line of the table is %q, want the title", lines[0].text())
			}
			wantPt(t, "start of the title", lines[0].from(), pageLeft)
			lines = lines[1:]
			for _, e := range entries {
				// The lines up to the next one that starts with another word.
				n := 0
				for n < len(lines) && strings.Contains(lines[n].text(), e.word) {
					n++
				}
				if n == 0 || n == 1 && e.word != "start" {
					t.Fatalf("%d lines for the entry %s, want 2 or more:\n%s", n, e.word, textOf(lines))
				}
				entry := lines[:n]
				lines = lines[n:]

				textX := pageLeft + float64(e.level-1)*step
				wantPt(t, "start of "+e.word, entry[0].from(), textX)
				first := entry[0][0]
				if e.number != "" {
					if first.text != e.number {
						t.Fatalf("the entry %s starts with %q, want its number %s", e.word, first.text, e.number)
					}
					textX += math.Max(minWidth, first.to-first.from+gap)
					first = entry[0][1]
				}
				// The leader can directly follow a title of one word.
				if strings.TrimRight(first.text, ".0123456789") != e.word {
					t.Errorf("the title of %s starts with %q", e.word, first.text)
				}
				wantPt(t, "title of "+e.word, first.from, textX)
				for i, l := range entry[1:] {
					wantPt(t, fmt.Sprintf("line %d of %s", i+2, e.word), l.from(), textX)
				}
				for i, l := range entry {
					if hasPage, last := regexp.MustCompile(`[0-9]$`).MatchString(l.text()), i == n-1; hasPage != last {
						t.Errorf("line %d of %d of %s ends with a page number: %t, want %t", i+1, n, e.word, hasPage, last)
					}
				}
				wantPt(t, "right edge of "+e.word, entry[n-1].to(), pageRight)
			}
			if len(lines) != 0 {
				t.Errorf("there is more in the table:\n%s", textOf(lines))
			}
		})
	}
}

// Acceptance: the gaps before, inside and after the table are those of
// INV-BE-3. For its neighbours it starts with toc_title and ends with the style
// of its last entry, or toc_title. Every value is different, so a wrong pair
// shows. The headings below contain every pair of levels.
func TestINV_BE_3_TOC(t *testing.T) {
	realTypst(t)
	// before_same, before_other, after_same, after_other
	spacing := map[string][4]float64{
		"body": {0, 1, 0, 2}, "h1": {0, 1.5, 0, 2.5}, "h2": {0, 1, 0, 1}, "h3": {0, 1, 0, 1},
		"toc_title": {9, 3, 9, 5}, "toc_1": {0.5, 7, 1, 11}, "toc_2": {1.5, 8.5, 2, 13}, "toc_3": {3, 10, 3.5, 16},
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
	const lineHeight = (0.858 + 0.238) * 10 // of Libertinus Serif (doc 04, Text edges)

	var allPairs string
	for _, level := range []int{3, 1, 3, 2, 1, 1, 2, 2, 3, 3} {
		allPairs += "\n" + strings.Repeat("#", level) + " x\n"
	}
	for _, tc := range []struct {
		name          string
		depth         int
		before, after string // the blocks around {toc}
		rest          string
		styles        []string // of the lines, from the one before the table to the one after it
	}{
		{"depth 3", 3, "first", "last", allPairs, []string{"body", "toc_title",
			"toc_3", "toc_1", "toc_3", "toc_2", "toc_1", "toc_1", "toc_2", "toc_2", "toc_3", "toc_3", "body"}},
		{"the last headings are too deep", 2, "first", "last", allPairs, []string{"body", "toc_title",
			"toc_1", "toc_2", "toc_1", "toc_1", "toc_2", "toc_2", "body"}},
		{"depth 1", 1, "first", "last", allPairs, []string{"body", "toc_title", "toc_1", "toc_1", "toc_1", "body"}},
		{"no headings", 3, "first", "last", "", []string{"body", "toc_title", "body"}},
		{"all headings are too deep", 1, "first", "last", "\n### x\n", []string{"body", "toc_title", "body"}},
		{"the last heading is in a list item", 3, "first", "last", "\n# x\n\n- a\n\n  ## x\n", []string{"body", "toc_title", "toc_1", "toc_2", "body"}},
		{"the last heading is in a div", 3, "first", "last", "\n# x\n\n::: {.abstract}\n## x\n:::\n", []string{"body", "toc_title", "toc_1", "toc_2", "body"}},
		{"between headings", 1, "## x", "# x", "", []string{"h2", "toc_title", "toc_1", "h1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := tocProject(t, "en", "", map[string]string{
				"main.md":    tc.before + "\n\n{toc}\n\n" + tc.after + "\n" + tc.rest,
				"styles.yml": tocStyles(props),
				"layout.yml": fmt.Sprintf("layout: { toc: { depth: %d } }\n", tc.depth),
			})
			build(t, ExitOK, dir)
			lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
			if len(lines) < len(tc.styles) {
				t.Fatalf("%d lines, want at least %d:\n%s", len(lines), len(tc.styles), textOf(lines))
			}
			for i, l := range lines[:len(tc.styles)] {
				if entry := regexp.MustCompile(`x.*[0-9]$`).MatchString(l.text()); entry != (i > 1 && i < len(tc.styles)-1) {
					t.Fatalf("line %d, %q, is an entry: %t, but its style must be %s", i+1, l.text(), entry, tc.styles[i])
				}
				if i > 0 {
					a, b := tc.styles[i-1], tc.styles[i]
					wantPt(t, fmt.Sprintf("gap %d, between %s and %s", i, a, b), l[0].bottom-lines[i-1][0].bottom-lineHeight, gap(a, b))
				}
			}
		})
	}
}

// Acceptance: {toc} without language is E-I18N-LANG at the directive, and a
// numbered heading without a pattern is E-NUM-LEVEL at the heading, one error
// for each. check and build report them alike, and build does not need Typst.
func TestTOCAndHeadingErrors(t *testing.T) {
	noTypst(t)
	const src = "{toc}\n\n# Alfa\n\n#### Bravo\n\n#### Charlie {-}\n\n##### Delta\n"
	for _, tc := range []struct {
		name, pgm, src string
		want           []docDiag
	}{
		{"no language", "content: [main.md]\n", src, []docDiag{
			docErr("main.md", 1, 1, "E-I18N-LANG", "language"),
			docErr("main.md", 5, 1, "E-NUM-LEVEL", "numbering.heading.levels"),
			docErr("main.md", 9, 1, "E-NUM-LEVEL", "numbering.heading.levels"),
		}},
		{"language", "language: en\ncontent: [main.md]\n", src, []docDiag{
			docErr("main.md", 5, 1, "E-NUM-LEVEL", "numbering.heading.levels"),
			docErr("main.md", 9, 1, "E-NUM-LEVEL", "numbering.heading.levels"),
		}},
	} {
		dir := newProject(t, map[string]string{"pgm.yml": tc.pgm, "main.md": tc.src})
		for _, command := range []string{"check", "build"} {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				code, _, stderr := run([]string{command, dir}, testVersion)
				if code != ExitUser {
					t.Errorf("exit code = %d, want %d", code, ExitUser)
				}
				wantDocDiags(t, stderr, tc.want)
			})
		}
	}
	t.Run("no language and no toc", func(t *testing.T) {
		dir := newProject(t, map[string]string{"pgm.yml": "content: [main.md]\n", "main.md": "# Alfa\n"})
		if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
			t.Errorf("exit code = %d, want %d without messages:\n%s", code, ExitOK, stderr)
		}
	})
}
