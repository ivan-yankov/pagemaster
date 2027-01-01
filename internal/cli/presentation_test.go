package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 070: the built-in type `presentation`, as its slides are printed (doc 11, The
// template `presentation`; D-77). The values of the template are tested in internal/config, its
// project structure in init_layout_test.go, and its example in examples_test.go.

// The size of a slide in pt: 254mm x 143mm. wantPt allows a difference of 0.1pt (0.035mm),
// because the PDF has rounded numbers.
const (
	slideWidth  = 254 / 25.4 * 72
	slideHeight = 143 / 25.4 * 72
)

const (
	deckFile = "presentation.md"
	deckDate = "YYYY-MM-DD" // the line that the user replaces
)

// deckTitle is a title slide with the text "deck".
var deckTitle = titlePage("deck")

// newDeck creates a presentation with the name document and the English words. With content it
// replaces the sample.
func newDeck(t *testing.T, content string) string {
	t.Helper()
	dir := filepath.Join(newRoot(t), "deck")
	initOK(t, "presentation", dir, "--name", "document", "--lang", "en", "--title", "Free fall", "--author", "A. Author")
	if content != "" {
		writeFiles(t, dir, map[string]string{deckFile: content, "fig.png": redPNG(t, 24, 10)})
	}
	return dir
}

// deckConfig returns the merged configuration of a project.
func deckConfig(t *testing.T, dir string) *config.Resolved {
	t.Helper()
	_, cfg, errs, err := loadConfig(dir)
	if err != nil || len(errs) > 0 {
		t.Fatalf("loadConfig: %v, %v", errs, err)
	}
	return cfg
}

// inPt returns a length of a merged configuration, which has no em (INV-CFG-3).
func inPt(t *testing.T, l *config.Length) float64 {
	t.Helper()
	perUnit := map[config.Unit]float64{config.UnitPt: 1, config.UnitMM: 72 / 25.4, config.UnitCM: 720 / 25.4, config.UnitIn: 72}
	if l == nil || perUnit[l.Unit] == 0 {
		t.Fatalf("the length is %v, want an absolute one", l)
	}
	return l.Value * perUnit[l.Unit]
}

// slides builds a presentation, which gives no message, and returns its pages. What holds for
// every page is checked here: the size, no header, and the number of the page at the bottom
// right, except on the title slide, which counts (D-77). The first page is a title slide when
// titled is set.
func slides(t *testing.T, dir string, titled bool) []printedPage {
	t.Helper()
	margins := deckConfig(t, dir).Layout.Margins
	pages := buildPages(t, dir, inPt(t, margins.Top), inPt(t, margins.Bottom))
	for i, p := range pages {
		name := fmt.Sprintf(" of page %d", i+1)
		wantPt(t, "width"+name, p.width, slideWidth)
		wantPt(t, "height"+name, p.height, slideHeight)
		if p.header != "" {
			t.Errorf("header%s = %q, want none", name, p.header)
		}
		want := fmt.Sprint(i + 1)
		if i == 0 && titled {
			want = ""
		}
		if p.footer != want {
			t.Errorf("footer%s = %q, want %q", name, p.footer, want)
		} else if want != "" {
			number := p.lines[len(p.lines)-1]
			wantPt(t, "right edge of the number"+name, number.to(), p.width-inPt(t, margins.Right))
		}
	}
	return pages
}

// slidesOf groups the blocks of a document by slide, as doc 11 counts them: a title slide, a
// heading of level 1 or 2 outside containers, and a {pagebreak} without a heading after it start
// one each.
func slidesOf(doc *ir.Document) (out [][]ir.Node) {
	startsSlide := func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Heading:
			return n.Level <= 2
		case *ir.Div:
			return slices.Contains(n.Attrs.Classes, "titlepage")
		}
		return false
	}
	for i, n := range doc.Children {
		d, _ := n.(*ir.Directive)
		isBreak := d != nil && d.Name == "pagebreak"
		if isBreak && i+1 < len(doc.Children) && startsSlide(doc.Children[i+1]) {
			continue
		}
		if len(out) == 0 || isBreak || startsSlide(n) {
			out = append(out, nil)
		}
		out[len(out)-1] = append(out[len(out)-1], n)
	}
	return out
}

// Acceptance: the unedited project builds without any message with its own fonts, every page is a
// slide of 254mm x 143mm, the pages are those that the rule gives, and every slide, also the one
// with the figure and the one with the table, has all of its text, below its title.
func TestIntegrationPresentationSample(t *testing.T) {
	realTypst(t)
	dir := newDeck(t, "")
	pages := slides(t, dir, true)
	doc, _ := parsedProject(t, dir)
	want := slidesOf(doc)
	if len(pages) != len(want) {
		t.Fatalf("%d pages, want %d by the rule of doc 11: %q", len(pages), len(want), bodies(pages))
	}
	if len(pages) < 5 || len(pages) > 8 {
		t.Errorf("%d slides, want about 6", len(pages))
	}
	for i, blocks := range want {
		text := oneSpace(pages[i].body)
		if h, ok := blocks[0].(*ir.Heading); ok && !strings.HasPrefix(text, oneSpace(textBelow(h))) {
			t.Errorf("page %d does not start with its title %q: %q", i+1, textBelow(h), text)
		}
		for _, n := range blocks {
			for _, s := range nodesOf[*ir.Text](n) {
				for _, word := range strings.Fields(s.Value) {
					if !strings.Contains(text, word) {
						t.Errorf("page %d does not have %q of %s: %q", i+1, word, s.Pos, text)
					}
				}
			}
		}
	}

	pdf := readFile(t, filepath.Join(dir, buildDir, "document.pdf"))
	for _, family := range []string{"NotoSans", "NotoSansMono"} {
		if !regexp.MustCompile(`/FontName\s*/[A-Z]{6}\+` + family + `-`).MatchString(pdf) {
			t.Errorf("the PDF does not have the font %s", family)
		}
	}
}

// textBelow joins the text below n, without the markup.
func textBelow(n ir.Node) string {
	var b strings.Builder
	for _, s := range nodesOf[*ir.Text](n) {
		b.WriteString(s.Value)
	}
	return b.String()
}

// Acceptance: the title slide shows the title, the author and the date that the user typed, and no
// number (slides checks the number). The title and the author are those of the arguments.
func TestIntegrationPresentationTitleSlide(t *testing.T) {
	realTypst(t)
	dir := newDeck(t, "")
	file := filepath.Join(dir, deckFile)
	src := readFile(t, file)
	if strings.Count(src, "\n"+deckDate+"\n") != 1 {
		t.Fatalf("%s does not have the line %q once:\n%s", deckFile, deckDate, src)
	}
	writeFile(t, file, strings.Replace(src, deckDate, "15 March 2027", 1))
	if got, want := slides(t, dir, true)[0].body, "Free fall\nA. Author\n15 March 2027"; got != want {
		t.Errorf("the title slide is %q, want %q", got, want)
	}
}

// Acceptance: every heading of level 1 and 2 starts a slide and is its first text, without a
// number. {pagebreak} starts one without a heading. There is no blank page.
func TestIntegrationPresentationSlides(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, src string
		titled    bool
		want      []string // the text of every page
	}{
		{"only level 2", deckTitle + "## alfa\n\nbravo\n\n## charlie\n\ndelta\n", true, []string{"deck", "alfa\nbravo", "charlie\ndelta"}},
		{"only level 1", deckTitle + "# alfa\n\nbravo\n\n# charlie\n", true, []string{"deck", "alfa\nbravo", "charlie"}},
		{"both levels", deckTitle + "# alfa\n\nbravo\n\n## charlie\n\ndelta\n\n# echo\n\n## foxtrot\n\ngolf\n", true,
			[]string{"deck", "alfa\nbravo", "charlie\ndelta", "echo", "foxtrot\ngolf"}},
		{"deeper levels", deckTitle + "## alfa\n\n### bravo\n\ncharlie\n\n#### delta\n", true, []string{"deck", "alfa\nbravo\ncharlie\ndelta"}},
		{"slide without a heading", deckTitle + "## alfa\n\nbravo\n\n" + pageBreak + "charlie\n\n## delta\n", true,
			[]string{"deck", "alfa\nbravo", "charlie", "delta"}},
		{"slide without a heading after the title slide", deckTitle + pageBreak + "alfa\n\n## bravo\n", true, []string{"deck", "alfa", "bravo"}},
		{"{pagebreak} before a heading", deckTitle + pageBreak + "# alfa\n\n" + pageBreak + "## bravo\n\ncharlie\n\n" + pageBreak + "# delta\n", true,
			[]string{"deck", "alfa", "bravo\ncharlie", "delta"}},
		{"no title slide", "# alfa\n\n## bravo\n", false, []string{"alfa", "bravo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newDeck(t, tc.src)
			wantPages(t, "text", slides(t, dir, tc.titled), bodyOf, tc.want...)
			if doc, _ := parsedProject(t, dir); len(slidesOf(doc)) != len(tc.want) {
				t.Errorf("the rule of doc 11 gives %d slides, want %d", len(slidesOf(doc)), len(tc.want))
			}
		})
	}
}

// Acceptance: a level-2 title, its text and the markers of its lists start at one indent_step, and
// nested lists one step further right. A level-1 title and its text start at the margin, and the
// title is larger.
func TestIntegrationPresentationEdges(t *testing.T) {
	realTypst(t)
	dir := newDeck(t, "# Measure\n\nalfa\n\n- bravo\n\n## Measure\n\ncharlie\n\n- delta\n  - echo\n\n{pagebreak}\n\nfoxtrot\n\n1. golf\n   1. hotel\n")
	layout := deckConfig(t, dir).Layout
	margin, step := inPt(t, layout.Margins.Left), inPt(t, layout.Layout.IndentStep)
	if step <= 0 {
		t.Fatalf("indent_step = %vpt, want more than 0", step)
	}
	pages := slides(t, dir, false)
	if len(pages) != 3 {
		t.Fatalf("%d pages, want 3: %q", len(pages), bodies(pages))
	}
	// The line that ends with the word; the line of a list item starts with its marker.
	startOf := func(page int, word string) float64 {
		for _, l := range pages[page].lines {
			if l[len(l)-1].text == word {
				return l.from()
			}
		}
		t.Fatalf("page %d has no line that ends with %q: %q", page+1, word, pages[page].body)
		return 0
	}
	for _, tc := range []struct {
		page  int
		word  string
		steps float64
	}{
		{0, "Measure", 0}, {0, "alfa", 0}, {0, "bravo", 0},
		{1, "Measure", 1}, {1, "charlie", 1}, {1, "delta", 1}, {1, "echo", 2},
		{2, "foxtrot", 1}, {2, "golf", 1}, {2, "hotel", 2},
	} {
		wantPt(t, fmt.Sprintf("left edge of the line with %s on page %d", tc.word, tc.page+1), startOf(tc.page, tc.word), margin+tc.steps*step)
	}
	first, second := pages[0].lines[0], pages[1].lines[0]
	if a, b := first.to()-first.from(), second.to()-second.from(); a <= b {
		t.Errorf("the same title is %.1fpt wide at level 1 and %.1fpt at level 2, want level 1 larger", a, b)
	}
}

// Acceptance: captions and formulas have plain numbers, which do not restart at a heading or in
// the appendix.
func TestIntegrationPresentationNumbers(t *testing.T) {
	realTypst(t)
	dir := newDeck(t, "# One\n\n"+fourElements("a")+"## Two\n\n"+fourElements("b")+"# Three\n\n"+fourElements("c")+
		"{appendix}\n\n# Four\n\n"+fourElements("d"))
	numbering := deckConfig(t, dir).Layout.Numbering
	lines := printed(t, dir, "document.pdf")
	for i, id := range []string{"a", "b", "c", "d"} {
		n := fmt.Sprint(i + 1)
		wantEquations(t, lines, "eq"+id+" ("+n+")")
		wantLines(t, lines, oneSpace("Figure "+n+*numbering.Figure.CaptionSep+"fig"+id))
		wantLines(t, lines, oneSpace("Scheme "+n+*numbering.Scheme.CaptionSep+"sch"+id))
		wantLines(t, lines, oneSpace("Table "+n+*numbering.Table.CaptionSep+"tbl"+id))
	}
}

// Acceptance: content that is too long for a slide continues on the next page, without a title and
// without a message. No text is lost or printed twice, or printed over the slide number.
func TestIntegrationPresentationOverflow(t *testing.T) {
	realTypst(t)
	const n = 60
	var words []string
	for i := range n {
		words = append(words, fmt.Sprintf("word%02d", i))
	}
	for _, tc := range []struct{ name, src string }{
		{"paragraphs", strings.Join(words, "\n\n") + "\n\n"},
		{"one paragraph", strings.Join(words, " and a few more of them ") + "\n\n"},
		{"list", "- " + strings.Join(words, "\n- ") + "\n\n"},
		{"code", "```\n" + strings.Join(words, "\n") + "\n```\n\n"},
		{"table", "| head |\n|---|\n| " + strings.Join(words, " |\n| ") + " |\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pages := slides(t, newDeck(t, "## long\n\n"+tc.src+"## next\n"), false)
			if len(pages) < 3 {
				t.Fatalf("%d pages, want the long slide on two or more: %q", len(pages), bodies(pages))
			}
			text := strings.Join(bodies(pages), "\n")
			if got := regexp.MustCompile(`word\d\d`).FindAllString(text, -1); !slices.Equal(got, words) {
				t.Errorf("the words of the slide are %q, want each of the %d once and in order", got, n)
			}
			if got := regexp.MustCompile(`\blong\b`).FindAllString(text, -1); len(got) != 1 || !strings.HasPrefix(pages[0].body, "long\n") {
				t.Errorf("the title is printed %d times, want once, at the start of page 1", len(got))
			}
			if got := pages[len(pages)-1].body; got != "next" {
				t.Errorf("the last page is %q, want only the title of the next slide", got)
			}
		})
	}
}

// Acceptance: a figure, a table, a code block, a footnote, a formula, a citation and the
// bibliography work in a presentation. The title of {bibliography} starts no slide (doc 11).
func TestIntegrationPresentationElements(t *testing.T) {
	realTypst(t)
	const src = "## alfa\n\n![figcap](fig.png){#fig:a width=30%}\n\nbravo {@fig:a}\n\n" +
		"## charlie\n\n| cella | cellb |\n|---|---|\n| cellc | celld |\n\n: tblcap {#tbl:a}\n\n" +
		"## delta\n\n```python\ncodeword(1)\n```\n\nand `inline`\n\n" +
		"## echo\n\nfoxtrot[^n]\n\n[^n]: noteword\n\n" +
		"## golf\n\n$$ \"eqa\" $$ {#eq:a}\n\nhotel {@eq:a}\n\n" +
		"## india\n\njuliett [@knuth]\n\n"
	for _, tc := range []struct {
		name, before string
		onPage       int // the page with the bibliography
	}{
		{"{pagebreak} before the bibliography", pageBreak, 7},
		{"no {pagebreak}", "", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newDeck(t, src+tc.before+"{bibliography}\n")
			writeFile(t, filepath.Join(dir, "refs.bib"), "@book{knuth,\n  author = {Knuth, Donald},\n  title = {Literate Programming},\n  year = {1992},\n}\n")
			setKeys(t, dir, "bibliography: refs.bib\n")
			cfg := deckConfig(t, dir)
			pages := slides(t, dir, false)
			if len(pages) != tc.onPage {
				t.Fatalf("%d pages, want %d: %q", len(pages), tc.onPage, bodies(pages))
			}
			figure, table := *cfg.Layout.Numbering.Figure.CaptionSep, *cfg.Layout.Numbering.Table.CaptionSep
			for i, want := range [][]string{
				{"alfa", "Figure 1" + figure + "figcap", "bravo Figure 1"},
				{"charlie", "Table 1" + table + "tblcap", "cella cellb", "cellc celld"},
				{"delta", "codeword(1)", "and inline"},
				{"echo", "foxtrot", "noteword"},
				{"golf", "hotel (1)"},
				{"india", "juliett"},
			} {
				text := oneSpace(pages[i].body)
				if !strings.HasPrefix(text, want[0]) {
					t.Errorf("page %d does not start with %q: %q", i+1, want[0], text)
				}
				for _, s := range want {
					if !strings.Contains(text, oneSpace(s)) {
						t.Errorf("page %d does not have %q: %q", i+1, s, text)
					}
				}
			}
			wantEquations(t, pages[4].lines, "eqa (1)")
			last := pages[tc.onPage-1]
			title := cfg.Labels.Bibliography
			if !strings.Contains("\n"+last.body+"\n", "\n"+title+"\n") || !strings.Contains(last.body, "Literate Programming") {
				t.Errorf("page %d does not have the bibliography with the title %q: %q", tc.onPage, title, last.body)
			}
			if tc.before != "" && !strings.HasPrefix(last.body, title+"\n") {
				t.Errorf("page %d does not start with %q: %q", tc.onPage, title, last.body)
			}
		})
	}
}
