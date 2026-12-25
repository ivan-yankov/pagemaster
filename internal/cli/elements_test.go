package cli

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Tests for task 026: equations, figures, tables, appendices and references, as
// they are printed.

// noFooter is layout.yml without the page number of the base footer, for tests that
// read all of a page.
const noFooter = "layout: { footer: { center: \"\" } }\n"

// elementProject returns a project with 10pt left-aligned text and a small red
// image, fig.png. files are added to it or replace its files.
func elementProject(t *testing.T, src, layout string, files map[string]string) string {
	t.Helper()
	all := map[string]string{
		"pgm.yml":    "language: en\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n",
		"layout.yml": layout,
		"main.md":    src,
		"fig.png":    redPNG(t, 24, 10),
	}
	for name, data := range files {
		all[name] = data
	}
	return newProject(t, all)
}

func redPNG(t *testing.T, width, height int) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// printed builds a project without messages and returns the lines of its PDF.
func printed(t *testing.T, dir, pdf string) []pdfLine {
	t.Helper()
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	var lines []pdfLine
	for i, page := range pdfPages(t, filepath.Join(dir, "build", pdf)) {
		for _, l := range page {
			for j := range l {
				l[j].bottom += float64(i) * 10000 // pages are far from each other
			}
			lines = append(lines, l)
		}
	}
	return lines
}

// lineText is the text of a line with one space between words. Typst can print
// a no-break space, for example after a label word.
func lineText(l pdfLine) string { return strings.Join(strings.Fields(l.text()), " ") }

// wantLines checks that every text of want is a whole line, in this order.
func wantLines(t *testing.T, lines []pdfLine, want ...string) {
	t.Helper()
	rest := lines
	for _, w := range want {
		i := 0
		for i < len(rest) && lineText(rest[i]) != w {
			i++
		}
		if i == len(rest) {
			t.Fatalf("there is no line %q, or it is out of order:\n%s", w, textOf(lines))
		}
		rest = rest[i+1:]
	}
}

// equation is a formula and its number as they are printed; number is empty when
// nothing stands beside the formula. The number has another font, so it can be in
// another line of pdfLines.
type equation struct{ formula, number pdfLine }

func (e equation) String() string {
	if len(e.number) == 0 {
		return e.formula.text()
	}
	return e.formula.text() + " " + lineText(e.number)
}

// findEquation returns the equation whose formula is the word name.
func findEquation(t *testing.T, lines []pdfLine, name string) equation {
	t.Helper()
	const sameRow = 8 // pt; the rows of the tests are more than 20pt apart
	var e equation
	for _, l := range lines {
		for _, w := range l {
			if w.text == name {
				e.formula = append(e.formula, w)
			}
		}
	}
	if len(e.formula) != 1 {
		t.Fatalf("the formula %q is printed %d times, want once:\n%s", name, len(e.formula), textOf(lines))
	}
	for _, l := range lines {
		for _, w := range l {
			if w.from > e.formula.to() && math.Abs(w.bottom-e.formula[0].bottom) < sameRow {
				e.number = append(e.number, w)
			}
		}
	}
	return e
}

// wantEquations checks the formulas and their numbers, written "formula number".
func wantEquations(t *testing.T, lines []pdfLine, want ...string) {
	t.Helper()
	for _, w := range want {
		name, _, _ := strings.Cut(w, " ")
		if got := findEquation(t, lines, name).String(); got != w {
			t.Errorf("equation %q, want %q", got, w)
		}
	}
}

// Acceptance: the formats ({h1}.{n}) and ({n}); labelled and unlabelled equations
// are numbered; a reference shows the number with its enclosure once, also before
// the equation. The expected text is shared with TestGoldenEquations in
// internal/emit.
func TestIntegrationEquationFormats(t *testing.T) {
	realTypst(t)
	for _, name := range []string{"equations-by-chapter", "equations-continuous"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			golden, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "emit", name, "numbers.txt"))
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Split(strings.TrimSpace(string(golden)), "\n")
			lines := printed(t, copyProject(t, filepath.Join("..", "..", "testdata", "emit", name)), "equations.pdf")
			wantLines(t, lines, want[0]) // the paragraph with the references
			wantEquations(t, lines, want[1:]...)
		})
	}
}

// Acceptance: an equation without a label is numbered, but nothing can refer to
// it: it has no Typst label, and a reference to an undefined label stops the build.
func TestINV_REF_1(t *testing.T) {
	realTypst(t)
	const src = "$$ \"alfa\" $$\n\n$$ \"bravo\" $$ {#eq:b}\n\n$$ \"charlie\" $$\n\nSee {@eq:b}.\n"
	dir := elementProject(t, src, "", nil)
	lines := printed(t, dir, "document.pdf")
	wantEquations(t, lines, "alfa (0.1)", "bravo (0.2)", "charlie (0.3)")
	wantLines(t, lines, "See (0.2).")
	body := readTree(t, filepath.Join(dir, "build"))["body.typ"]
	for _, label := range regexp.MustCompile(`pm-eq-[\w-]*`).FindAllString(body, -1) {
		if label != "pm-eq-b" {
			t.Errorf("body.typ has the label %s, but only eq:b is defined", label)
		}
	}

	writeFile(t, filepath.Join(dir, "main.md"), src+"\nSee {@eq:a}.\n")
	if stderr := build(t, ExitUser, dir); !strings.HasPrefix(stderr, "main.md:9:5: error E-REF-UNKNOWN: ") {
		t.Errorf("stderr = %q, want E-REF-UNKNOWN at main.md:9:5", stderr)
	}
}

// The number ends at the right margin. For a formula of one line it stands on the
// baseline of the formula, also when most of the formula is below it; for one of
// several lines it is vertically centred. By default the formula is centred on
// the line, with or without a number.
func TestINV_REF_2(t *testing.T) {
	realTypst(t)
	t.Run("horizontal", func(t *testing.T) {
		t.Parallel()
		lines := printed(t, elementProject(t, "$$ \"alfa\" $$\n\n$$ \"bravo\" $$ {#eq:b}\n\n$$ \"charlie\" $$ {-}\n", "", nil), "document.pdf")
		wantEquations(t, lines, "alfa (0.1)", "bravo (0.2)", "charlie")
		for _, name := range []string{"alfa", "bravo", "charlie"} {
			e := findEquation(t, lines, name)
			wantPt(t, "middle of "+name, middleOf(e.formula), (pageLeft+pageRight)/2)
			if len(e.number) > 0 {
				wantPt(t, "right edge of the number of "+name, e.number.to(), pageRight)
			}
		}
	})
	for _, tc := range []struct {
		name, formula string
		oneLine       bool
	}{
		{"several lines", `a \ b \ c \ d \ e`, false},
		{"one line", `"H" x / mat(a; b; c; d; e; f)`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Without parentheses the lower edge of the number is its baseline.
			dir := elementProject(t, "$$ "+tc.formula+" $$\n", "numbering: { equation: { pattern: \"{n}\" } }\n"+noFooter, nil)
			build(t, ExitOK, dir)
			img := renderBuild(t, dir)
			formula := inkBox(img, isDark, pageLeft, pageRight-40)
			number := inkBox(img, isDark, pageRight-40, pageRight+1)
			if formula.Empty() || number.Empty() {
				t.Fatalf("formula at %v and number at %v, want both", formula, number)
			}
			if h := float64(formula.Dy()) / renderScale; h < 50 {
				t.Fatalf("the formula is %.1fpt high, the test needs 50pt", h)
			}
			got, want := float64(number.Min.Y+number.Max.Y)/2, float64(formula.Min.Y+formula.Max.Y)/2
			if tc.oneLine {
				// The left part of the formula is a letter that stands on the baseline.
				from := float64(formula.Min.X) / renderScale
				got, want = float64(number.Max.Y), float64(inkBox(img, isDark, from, from+5).Max.Y)
			}
			if d := (got - want) / renderScale; math.Abs(d) > 0.5 && tc.oneLine || math.Abs(d) > 2 {
				t.Errorf("the number is %.1fpt too low", d)
			}
		})
	}
}

func middleOf(l pdfLine) float64 { return (l.from() + l.to()) / 2 }

// renderScale is the number of pixels per pt of renderBuild.
const renderScale = 4

func isDark(r, g, b uint32) bool { return r < 0xa000 && g < 0xa000 && b < 0xa000 }
func isRed(r, g, b uint32) bool  { return r > 0xd000 && g < 0x3000 && b < 0x3000 }

// inkBox returns the box of the matching pixels between two distances from the
// left edge of the page in pt.
func inkBox(img image.Image, match func(r, g, b uint32) bool, from, to float64) image.Rectangle {
	var box image.Rectangle
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := int(from * renderScale); x < int(to*renderScale); x++ {
			if r, g, b, _ := img.At(x, y).RGBA(); match(r, g, b) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// References are resolved by Typst: a new equation, figure and heading before the
// targets changes the printed numbers, but not the emitted line. Labels have the
// names pm-<kind>-<name>.
func TestINV_REF_4(t *testing.T) {
	realTypst(t)
	const targets = "# Alfa {#sec:a}\n\n$$ \"bravo\" $$ {#eq:b}\n\n![c](fig.png){#fig:c}\n\n![d](fig.png){#sch:d}\n\n" +
		"| x |\n|---|\n\n: e {#tbl:e}\n\n"
	const refs = "Refs {@eq:b} {@fig:c} {@sch:d} {@tbl:e} {@app:f} end.\n\n"
	const appendix = "{appendix}\n\n# Foxtrot {#app:f}\n"
	const layout = "numbering: { appendix: { pattern: \"{n:alpha_upper}\" } }\n"
	refLine := func(src, want string) string {
		dir := elementProject(t, src, layout, nil)
		wantLines(t, printed(t, dir, "document.pdf"), want)
		body := readTree(t, filepath.Join(dir, "build"))["body.typ"]
		for _, label := range []string{"pm-sec-a", "pm-eq-b", "pm-fig-c", "pm-sch-d", "pm-tbl-e", "pm-app-f"} {
			if !regexp.MustCompile(`\b` + label + `\b`).MatchString(body) {
				t.Errorf("body.typ has no label %s", label)
			}
		}
		for _, line := range strings.Split(body, "\n") {
			if strings.Contains(line, "Refs") {
				return line
			}
		}
		t.Fatalf("body.typ has no line with the references:\n%s", body)
		return ""
	}
	first := refLine(targets+refs+appendix, "Refs (1.1) Figure 1.1 Scheme 1.1 Table 1.1 Appendix A end.")
	second := refLine("# New\n\n"+strings.Replace(targets, "\n\n", "\n\n$$ n $$\n\n![n](fig.png)\n\n", 1)+refs+
		strings.Replace(appendix, "\n\n", "\n\n# New\n\n", 1),
		"Refs (2.2) Figure 2.2 Scheme 2.1 Table 2.1 Appendix B end.")
	if first != second {
		t.Errorf("the references are emitted as\n%s\nand after renumbering as\n%s", first, second)
	}
}

// Enclosures belong to the pattern, and a reference shows the displayed number as
// it is: the enclosure once, and also the last dot of a heading number.
func TestINV_NUM_4(t *testing.T) {
	realTypst(t)
	const src = "# Alfa\n\n## Bravo {#sec:b}\n\n$$ \"charlie\" $$ {#eq:c}\n\n![delta](fig.png){#fig:d}\n\n" +
		"Eq {@eq:c}(x) end.\n\nFig {@fig:d}, end.\n\nSec {@sec:b} end.\n"
	for _, tc := range []struct{ name, layout, equation, eqRef, figRef, number string }{
		{"default", "", "charlie (1.1)", "Eq (1.1)(x) end.", "Fig Figure 1.1, end.", "1.1."},
		{"other enclosures",
			`numbering: { heading: { levels: ["{h1}.", "§{h1}/{h2}:"] }, equation: { pattern: "[{h1}-{n}]" }, figure: { pattern: "<{n}>" } }` + "\n",
			"charlie [1-1]", "Eq [1-1](x) end.", "Fig Figure <1>, end.", "§1/1:"},
		{"literal text is not markup", `numbering: { equation: { pattern: "*{n}* #x $y$" }, figure: { pattern: "_{n}_@z" } }` + "\n",
			"charlie *1* #x $y$", "Eq *1* #x $y$(x) end.", "Fig Figure _1_@z, end.", "1.1."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, tc.layout, nil), "document.pdf")
			wantEquations(t, lines, tc.equation)
			wantLines(t, lines, tc.number+" Bravo", tc.eqRef, tc.figRef, "Sec Section "+tc.number+" end.")
		})
	}
}

// Acceptance: an unnumbered equation shows no number and does not advance the
// counter, with or without a label, in the main part and in an appendix.
func TestINV_NUM_5(t *testing.T) {
	realTypst(t)
	const src = "# x\n\n$$ \"alfa\" $$ {-}\n\n$$ \"bravo\" $$\n\n$$ \"charlie\" $$ {#eq:c -}\n\n$$ \"delta\" $$ {-}\n\n" +
		"$$ \"echo\" $$ {#eq:e}\n\n{appendix}\n\n# y\n\n$$ \"foxtrot\" $$ {-}\n\n$$ \"golf\" $$\n\n$$ \"hotel\" $$ {-}\n\n$$ \"india\" $$\n"
	for _, tc := range []struct {
		name, layout string
		want         []string
	}{
		{"by chapter", "numbering: { appendix: { pattern: \"{n:alpha_upper}\" } }\n",
			[]string{"alfa", "bravo (1.1)", "charlie", "delta", "echo (1.2)", "foxtrot", "golf (A.1)", "hotel", "india (A.2)"}},
		{"continuous", "numbering: { equation: { pattern: \"({n})\", reset_on: never } }\n",
			[]string{"alfa", "bravo (1)", "charlie", "delta", "echo (2)", "foxtrot", "golf (3)", "hotel", "india (4)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantEquations(t, printed(t, elementProject(t, src, tc.layout, nil), "document.pdf"), tc.want...)
		})
	}
}

// fourElements is an equation, a figure, a scheme and a table whose texts end
// with id.
func fourElements(id string) string {
	return strings.ReplaceAll("$$ \"eqID\" $$\n\n![figID](fig.png)\n\n![schID](fig.png){#sch:ID}\n\n| x |\n|---|\n\n: tblID\n\n", "ID", id)
}

// Acceptance: no element counter is reset before an unnumbered level-1 heading.
// Before a numbered one, and at the start of an appendix, exactly the counters
// with reset_on: h1 are. Every kind has a counter of its own.
func TestINV_NUM_2(t *testing.T) {
	realTypst(t)
	src := "# One\n\n" + fourElements("a") + "# Two {-}\n\n" + fourElements("b") + "## Three\n\n" + fourElements("c") +
		"# Four\n\n" + fourElements("d") + "{appendix}\n\n# Five {-}\n\n" + fourElements("e") + "# Six\n\n" + fourElements("f")
	for _, tc := range []struct {
		name, layout string
		// The numbers of the elements a to f.
		equation, figure, scheme, table [6]string
	}{
		{"all by chapter", `numbering: { appendix: { pattern: "{n:roman_lower}" } }` + "\n",
			[6]string{"(1.1)", "(1.2)", "(1.3)", "(2.1)", "(n.1)", "(i.1)"},
			[6]string{"1.1", "1.2", "1.3", "2.1", "n.1", "i.1"},
			[6]string{"1.1", "1.2", "1.3", "2.1", "n.1", "i.1"},
			[6]string{"1.1", "1.2", "1.3", "2.1", "n.1", "i.1"}},
		{"figures and equations continuous", `numbering: { appendix: { pattern: "{n:roman_lower}" }, ` +
			`figure: { pattern: "{n}", reset_on: never }, equation: { pattern: "({n:roman})", reset_on: never } }` + "\n",
			[6]string{"(I)", "(II)", "(III)", "(IV)", "(V)", "(VI)"},
			[6]string{"1", "2", "3", "4", "5", "6"},
			[6]string{"1.1", "1.2", "1.3", "2.1", "n.1", "i.1"},
			[6]string{"1.1", "1.2", "1.3", "2.1", "n.1", "i.1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, tc.layout, nil), "document.pdf")
			for i, id := range []string{"a", "b", "c", "d", "e", "f"} {
				wantEquations(t, lines, "eq"+id+" "+tc.equation[i])
				wantLines(t, lines, "Figure "+tc.figure[i]+". fig"+id)
				wantLines(t, lines, "Scheme "+tc.scheme[i]+". sch"+id)
				wantLines(t, lines, "Table "+tc.table[i]+". tbl"+id)
			}
		})
	}
}

// Acceptance: the numbers of an appendix and the counters that depend on it. In
// an appendix {h1} has the number style of the appendix pattern, not its own. A
// numbered level-1 heading shows the locale word before the number, also in the
// table of contents; the word is not a part of the displayed number.
func TestINV_NUM_3(t *testing.T) {
	realTypst(t)
	const src = "{toc}\n\nSee {@app:c}, {@sec:d}, {@eq:c}, {@fig:c} and {@tbl:c}.\n\n# Alfa\n\n## Bravo\n\n$$ \"eqa\" $$\n\n![figa](fig.png)\n\n" +
		"{appendix}\n\n# Charlie {#app:c}\n\n$$ \"eqc\" $$ {#eq:c}\n\n![figc](fig.png){#fig:c}\n\n| x |\n|---|\n\n: tblc {#tbl:c}\n\n" +
		"## Delta {#sec:d}\n\n$$ \"eqd\" $$\n\n# Echo {-}\n\n$$ \"eqe\" $$\n\n## Foxtrot\n\n# Golf\n\n$$ \"eqg\" $$\n\n![figg](fig.png)\n\nSee {@app:c}.\n"
	for _, tc := range []struct {
		name, language, numbering string
		equations                 []string
		refs, lastRef             string
		headings                  []string // with an entry in the table of contents each
		figures                   []string
	}{
		{"default", "en", "{}",
			[]string{"eqa (1.1)", "eqc (1.1)", "eqd (1.2)", "eqe (1.3)", "eqg (2.1)"},
			"See Appendix 1, Section 1.1., (1.1), Figure 1.1 and Table 1.1.", "See Appendix 1.",
			[]string{"1. Alfa", "1.1. Bravo", "Appendix 1 Charlie", "1.1. Delta", "Echo", "1.2. Foxtrot", "Appendix 2 Golf"},
			[]string{"Figure 1.1. figa", "Figure 1.1. figc", "Figure 2.1. figg"}},
		{"letters", "en", `{ appendix: { pattern: "{n:alpha_upper}" }, heading: { levels: ["{h1:roman}.", "{h1:roman}.{h2}."] }, ` +
			`equation: { pattern: "({h1:roman}.{n})" } }`,
			[]string{"eqa (I.1)", "eqc (A.1)", "eqd (A.2)", "eqe (A.3)", "eqg (B.1)"},
			"See Appendix A, Section A.1., (A.1), Figure A.1 and Table A.1.", "See Appendix A.",
			[]string{"I. Alfa", "I.1. Bravo", "Appendix A Charlie", "A.1. Delta", "Echo", "A.2. Foxtrot", "Appendix B Golf"},
			[]string{"Figure 1.1. figa", "Figure A.1. figc", "Figure B.1. figg"}},
		{"literals of the appendix pattern, Bulgarian", "bg", `{ appendix: { pattern: "[{n:roman_lower}]" } }`,
			[]string{"eqa (1.1)", "eqc (i.1)", "eqd (i.2)", "eqe (i.3)", "eqg (ii.1)"},
			"See Приложение [i], Раздел i.1., (i.1), Фигура i.1 and Таблица i.1.", "See Приложение [i].",
			[]string{"1. Alfa", "1.1. Bravo", "Приложение [i] Charlie", "i.1. Delta", "Echo", "i.2. Foxtrot", "Приложение [ii] Golf"},
			[]string{"Фигура 1.1. figa", "Фигура i.1. figc", "Фигура ii.1. figg"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, "layout: { toc: { leader: none } }\nnumbering: "+tc.numbering+"\n", map[string]string{
				"pgm.yml": "language: " + tc.language + "\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
			}), "document.pdf")
			wantEquations(t, lines, tc.equations...)
			// The title, one entry for every heading, then the document.
			for i, h := range tc.headings {
				if got := lineText(lines[i+1]); !regexp.MustCompile(`^` + regexp.QuoteMeta(h) + ` [0-9]$`).MatchString(got) {
					t.Errorf("entry %d is %q, want that of %q", i+1, got, h)
				}
			}
			wantLines(t, lines, append([]string{tc.refs}, tc.headings...)...)
			wantLines(t, lines, append(slices.Clone(tc.figures), tc.lastRef)...)

			// The word is a part of the number box, so the title starts one gap of
			// 0.5em of the body after the number.
			for _, l := range lines {
				if lineText(l) == tc.headings[2] && len(l) == 3 {
					wantPt(t, "gap between the number and the title of "+l.text(), l[2].from-l[1].to, 5)
				}
			}
		})
	}
}

// Scope: a caption is the label word of the locale, the number, caption_sep and
// the text. Without a caption only the word and the number are printed. The words
// and caption_sep are text, not markup.
func TestIntegrationCaptions(t *testing.T) {
	realTypst(t)
	const src = "![Alfa *bravo*](fig.png)\n\n![Charlie](fig.png){#sch:c}\n\n| x |\n|---|\n\n: Delta\n\n![](fig.png)\n\n![](fig.png){#sch:e}\n\n| y |\n|---|\n"
	const custom = "numbering: { figure: { pattern: \"{n}\", caption_sep: ' *a* #b ' }, table: { pattern: \"{n}\", caption_sep: \": \" }, " +
		"scheme: { pattern: \"{n}\", caption_sep: \" – \" } }\n"
	for _, tc := range []struct {
		name, language, layout string
		files                  map[string]string
		want                   []string
	}{
		{"English", "en", "", nil, []string{"Figure 0.1. Alfa bravo", "Scheme 0.1. Charlie", "Table 0.1. Delta", "Figure 0.2", "Scheme 0.2", "Table 0.2"}},
		{"Bulgarian", "bg", "", nil, []string{"Фигура 0.1. Alfa bravo", "Схема 0.1. Charlie", "Таблица 0.1. Delta", "Фигура 0.2", "Схема 0.2", "Таблица 0.2"}},
		{"caption_sep", "en", custom, nil,
			[]string{"Figure 1 *a* #b Alfa bravo", "Scheme 1 – Charlie", "Table 1: Delta", "Figure 2", "Scheme 2", "Table 2"}},
		{"project locale", "en", "", map[string]string{"locales/en.yml": "names: { figure: '#Fig *x*', table: 'Tab.' }\n"},
			[]string{"#Fig *x* 0.1. Alfa bravo", "Scheme 0.1. Charlie", "Tab. 0.1. Delta", "#Fig *x* 0.2", "Scheme 0.2", "Tab. 0.2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"pgm.yml": "language: " + tc.language + "\ncontent: [main.md]\nfonts: { ignore_system: true }\n"}
			for name, data := range tc.files {
				files[name] = data
			}
			lines := printed(t, elementProject(t, src, tc.layout, files), "document.pdf")
			wantLines(t, lines, tc.want...)
		})
	}
}

// A figure or table prints a label word, so it needs a language (doc 10). An
// equation does not. check and build report it alike.
func TestCaptionWithoutLanguage(t *testing.T) {
	noTypst(t)
	dir := elementProject(t, "$$ x $$\n\n![Alfa](fig.png)\n\n![](fig.png){#sch:a}\n\n| x |\n|---|\n", "",
		map[string]string{"pgm.yml": "content: [main.md]\n"})
	for _, command := range []string{"check", "build"} {
		t.Run(command, func(t *testing.T) {
			code, _, stderr := run([]string{command, dir}, testVersion)
			if code != ExitUser {
				t.Errorf("exit code = %d, want %d", code, ExitUser)
			}
			wantDocDiags(t, stderr, []docDiag{
				docErr("main.md", 3, 1, "E-I18N-LANG", "language"),
				docErr("main.md", 5, 1, "E-I18N-LANG", "language"),
				docErr("main.md", 7, 1, "E-I18N-LANG", "language"),
			})
		})
	}
}

// Scope: refs.<kind> formats the references, {name} is the locale word and
// {number} the displayed number (doc 05). The rest of a format is text, and no
// no-break space is added.
func TestIntegrationReferenceFormats(t *testing.T) {
	realTypst(t)
	const src = "# Alfa {#sec:a}\n\n$$ x $$ {#eq:b}\n\n![c](fig.png){#fig:c}\n\n![d](fig.png){#sch:d}\n\n| x |\n|---|\n\n: e {#tbl:e}\n\n" +
		"Refs {@sec:a} | {@eq:b} | {@fig:c} | {@sch:d} | {@tbl:e} | {@app:f} end.\n\n{appendix}\n\n# Foxtrot {#app:f}\n"
	for _, tc := range []struct{ name, layout, want string }{
		{"default", "", "Refs Section 1. | (1.1) | Figure 1.1 | Scheme 1.1 | Table 1.1 | Appendix 1 end."},
		{"custom", "refs: { heading: \"§ {number}\", equation: \"*{name}* {number}\", figure: \"{number} ({name}) #x\", " +
			"scheme: \"{name}{number}\", table: \"{number}/{number}\", appendix: \"$ {name}: {number}\" }\n",
			"Refs § 1. | *Equation* (1.1) | 1.1 (Figure) #x | Scheme1.1 | 1.1/1.1 | $ Appendix: 1 end."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, tc.layout, nil), "document.pdf")
			wantLines(t, lines, tc.want)
			for _, l := range lines {
				if l[0].text == "Refs" && strings.Contains(l.text(), "\u00a0") {
					t.Errorf("there is a no-break space in %q", l.text())
				}
			}
		})
	}
}

// A reference works in every kind of text that this version prints.
func TestIntegrationReferencePlaces(t *testing.T) {
	realTypst(t)
	const src = "$$ x $$ {#eq:a}\n\n# Heading {@eq:a} {-}\n\n- item {@eq:a}\n\n*italic {@eq:a}* text\n\n" +
		"![figure {@eq:a}](fig.png)\n\n| head {@eq:a} |\n|---|\n| cell {@eq:a} |\n\n: table {@eq:a}\n"
	lines := printed(t, elementProject(t, src, "", nil), "document.pdf")
	for _, want := range []string{
		"Heading (0.1)", "● item (0.1)", "italic (0.1) text", "Figure 0.1. figure (0.1)", "head (0.1)", "cell (0.1)", "Table 0.1. table (0.1)",
	} {
		wantLines(t, lines, want)
	}
}

// A table prints all its cells, row by row. Cells are text, not markup.
func TestIntegrationTableCells(t *testing.T) {
	realTypst(t)
	const src = "| Alfa | Bravo | Charlie |\n|:--|:-:|--:|\n| a *b* | \\#x \\$y\\$ | c |\n|  | [d] | = e |\n\n: Delta\n"
	lines := printed(t, elementProject(t, src, "", nil), "document.pdf")
	wantLines(t, lines, "Table 0.1. Delta", "Alfa Bravo Charlie", "a b #x $y$ c", "[d] = e")
}

// Equations are drawn in the style equation and captions in the style caption.
func TestIntegrationElementStyles(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "$$ \"alfa\" $$\n\n| x |\n|---|\n\n: bravo\n", "", map[string]string{
		"styles.yml": serifStyles + "  equation: { font: { color: \"#0000ff\" } }\n  caption: { font: { color: \"#00ff00\" } }\n",
	})
	build(t, ExitOK, dir)
	img := renderBuild(t, dir)
	if firstRow(img, false, false, true) < 0 {
		t.Error("no text has the colour of the style equation")
	}
	if firstRow(img, false, true, false) < 0 {
		t.Error("no text has the colour of the style caption")
	}
}

// The source of display math cannot swallow the closing $ (doc 08): neither a
// comment nor a backslash at its end hides what follows.
func TestIntegrationDisplayMathEnd(t *testing.T) {
	realTypst(t)
	const src = "$$ \"alfa\" // note $$ {#eq:a}\n\nfirst {@eq:a}\n\n$$ \"bravo\" \\ $$ {#eq:b}\n\nsecond {@eq:b}\n\n$$\n\"charlie\" // note\n$$\n\nthird\n"
	lines := printed(t, elementProject(t, src, "", nil), "document.pdf")
	wantLines(t, lines, "first (0.1)", "second (0.2)", "third")
	for _, name := range []string{"alfa", "bravo", "charlie"} {
		findEquation(t, lines, name)
	}
	if text := textOf(lines); strings.Contains(text, "note") {
		t.Errorf("a comment is printed:\n%s", text)
	}
}

// redBoxes returns the boxes of the red images on a page from top to bottom, in
// pt. Images are never side by side in these tests.
func redBoxes(img image.Image) []box {
	var out []box
	last := -2
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		from, to := -1, -1
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if r, g, b, _ := img.At(x, y).RGBA(); isRed(r, g, b) {
				if from < 0 {
					from = x
				}
				to = x + 1
			}
		}
		if from < 0 {
			continue
		}
		if y != last+1 {
			out = append(out, box{left: float64(from) / renderScale, top: float64(y) / renderScale})
		}
		last = y
		out[len(out)-1].right = float64(to) / renderScale
		out[len(out)-1].bottom = float64(y+1) / renderScale
	}
	return out
}

type box struct{ left, right, top, bottom float64 }

// wantPixels compares positions measured on a rendered page.
func wantPixels(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.5 {
		t.Errorf("%s: %.2fpt, want %.2fpt", what, got, want)
	}
}

// findText returns the words of text, which are the start of exactly one line.
func findText(t *testing.T, lines []pdfLine, text string) pdfLine {
	t.Helper()
	var found []pdfLine
	n := len(strings.Fields(text))
	for _, l := range lines {
		if len(l) >= n && lineText(l[:n]) == text {
			found = append(found, l[:n])
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d lines start with %q, want one:\n%s", len(found), text, textOf(lines))
	}
	return found[0]
}

// Acceptance: a display equation, figure or table as the first block of an item.
// The marker stands alone at marker_x; the block follows below in the area that
// starts at text_x (doc 05), so its middle is that of text_x and the right edge.
func TestIntegrationMarkerAloneElements(t *testing.T) {
	realTypst(t)
	const width = 60 // marker_min_width
	for _, level := range []struct {
		name, start, indent string
		marker              string
		markerX             float64
	}{
		{"level 1", "", "", "●", 0},
		{"level 2", "- before\n\n", "  ", "○", 20},
	} {
		t.Run(level.name, func(t *testing.T) {
			t.Parallel()
			src := level.start
			for _, block := range []string{
				"$$ \"eqa\" $$", "$$ \"eqb\" $$ {-}", "![figa](fig.png)", "![scha](fig.png){#sch:a}",
				"| cella |\n|:-:|\n| cellb |\n\n: tbla",
			} {
				src += level.indent + "- " + strings.ReplaceAll(block, "\n", "\n"+level.indent+"  ") + "\n\n"
			}
			dir := elementProject(t, src, "layout: { indent_step: 2em }\nnumbering: { list: { gap: 5pt, marker_min_width: 60pt } }\n", nil)
			lines := printed(t, dir, "document.pdf")
			images := redBoxes(renderBuild(t, dir))
			if len(images) != 2 {
				t.Fatalf("%d images, want 2", len(images))
			}
			middle := (pageLeft + level.markerX + width + pageRight) / 2
			var bottoms []float64 // of the markers
			for i, l := range lines {
				if l.text() == level.marker {
					bottoms = append(bottoms, l[0].bottom)
					wantPt(t, "marker", l.from()-pageLeft, level.markerX)
					if i+1 == len(lines) {
						t.Error("there is nothing below the last marker")
					}
				}
			}
			items := [][]string{{"eqa"}, {"eqb"}, {"Figure 0.1. figa"}, {"Scheme 0.1. scha"}, {"Table 0.1. tbla", "cella", "cellb"}}
			if len(bottoms) != len(items) {
				t.Fatalf("%d markers are alone on a line, want %d:\n%s", len(bottoms), len(items), textOf(lines))
			}
			for i, texts := range items {
				for _, text := range texts {
					l := findText(t, lines, text)
					wantPt(t, "middle of "+text, middleOf(l), middle)
					if l[0].bottom < bottoms[i]+8 || i+1 < len(items) && l[0].bottom > bottoms[i+1] {
						t.Errorf("%q is not between its marker and the next one", text)
					}
				}
			}
			for i, b := range images {
				wantPixels(t, fmt.Sprintf("middle of image %d", i+1), (b.left+b.right)/2, middle)
				if b.top < bottoms[2+i]-3 {
					t.Errorf("image %d starts at %.1fpt, above the end of its marker at %.1fpt", i+1, b.top, bottoms[2+i])
				}
			}
		})
	}
}

// An equation, figure or table is placed between base and the right margin (doc
// 05, Layout model): under a heading of level 2, and as a later block of an item
// at the marker_x of that item. Without scope_indent base is 0 everywhere. The
// number of an equation is at the right margin in every case.
func TestIntegrationElementPlacement(t *testing.T) {
	realTypst(t)
	const src = "## x {-}\n\n$$ \"eqa\" $$\n\n![figa](fig.png)\n\n| cella |\n|:-:|\n\n: tbla\n\n" +
		"- before\n\n  $$ \"eqb\" $$\n\n  ![figb](fig.png)\n\n  | cellb |\n  |:-:|\n\n  : tblb\n\n" +
		"  - before\n\n    $$ \"eqc\" $$\n\n    ![figc](fig.png)\n\n    | cellc |\n    |:-:|\n\n    : tblc\n"
	for _, tc := range []struct {
		name        string
		scopeIndent bool
		base        [3]float64 // of the groups a, b and c
	}{
		{"scope_indent", true, [3]float64{20, 20, 40}},
		{"no scope_indent", false, [3]float64{0, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, src, fmt.Sprintf("layout: { indent_step: 2em, scope_indent: %t }\n", tc.scopeIndent), nil)
			lines := printed(t, dir, "document.pdf")
			images := redBoxes(renderBuild(t, dir))
			if len(images) != 3 {
				t.Fatalf("%d images, want 3", len(images))
			}
			for i, id := range []string{"a", "b", "c"} {
				middle := (pageLeft + tc.base[i] + pageRight) / 2
				n := strconv.Itoa(i + 1)
				e := findEquation(t, lines, "eq"+id)
				wantPt(t, "middle of eq"+id, middleOf(e.formula), middle)
				if e.String() != "eq"+id+" (0."+n+")" {
					t.Fatalf("equation %q, want the number %s", e, n)
				}
				wantPt(t, "right edge of the number of eq"+id, e.number.to(), pageRight)
				for _, text := range []string{"Figure 0." + n + ". fig" + id, "Table 0." + n + ". tbl" + id, "cell" + id} {
					wantPt(t, "middle of "+text, middleOf(findText(t, lines, text)), middle)
				}
				wantPixels(t, "middle of the image of fig"+id, (images[i].left+images[i].right)/2, middle)
			}
		})
	}
}

// align of the styles equation, figure and table applies in the same area. With
// right, a numbered formula ends before its number.
func TestIntegrationElementAlign(t *testing.T) {
	realTypst(t)
	const src = "## x {-}\n\n$$ \"eqa\" $$\n\n$$ \"eqb\" $$ {-}\n\n![](fig.png){-}\n\n| cella |\n|:-:|\n\n: {-}\n"
	const left = pageLeft + 20
	const cellEdge = 5.25 // the cell padding and half of the line
	for _, align := range []string{"left", "right"} {
		t.Run(align, func(t *testing.T) {
			t.Parallel()
			style := "{ align: " + align + " }"
			dir := elementProject(t, src, "layout: { indent_step: 2em }\n", map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n" +
					"  equation: " + style + "\n  figure: " + style + "\n  table: " + style + "\n",
			})
			lines := printed(t, dir, "document.pdf")
			wantEquations(t, lines, "eqa (0.1)", "eqb")
			a, b, cell := findEquation(t, lines, "eqa"), findEquation(t, lines, "eqb").formula, findText(t, lines, "cella")
			wantPt(t, "right edge of the number", a.number.to(), pageRight)
			images := redBoxes(renderBuild(t, dir))
			if len(images) != 1 {
				t.Fatalf("%d images, want 1", len(images))
			}
			if align == "left" {
				wantPt(t, "start of the numbered formula", a.formula.from(), left)
				wantPt(t, "start of the unnumbered formula", b.from(), left)
				wantPixels(t, "start of the image", images[0].left, left)
				wantPixels(t, "start of the table text", cell.from(), left+cellEdge)
				return
			}
			if gap := a.number.from() - a.formula.to(); gap < 1 || gap > 15 {
				t.Errorf("the numbered formula ends %.1fpt before its number, want it next to the number", gap)
			}
			wantPt(t, "end of the unnumbered formula", b.to(), pageRight)
			wantPixels(t, "end of the image", images[0].right, pageRight)
			wantPixels(t, "end of the table text", cell.to(), pageRight-cellEdge)
		})
	}
}

// lineHeight is the height of a line of 10pt Libertinus Serif (doc 04, Text edges).
const lineHeight = (0.858 + 0.238) * 10

// The caption stands below a figure and a scheme and above a table, whose
// caption line follows it in the source. Inside the block the gap is
// caption.before_other or caption.after_other; the spacing of the style figure or
// table is outside. Without a caption there is no gap for it (doc 05, Captions).
func TestIntegrationCaptionGaps(t *testing.T) {
	realTypst(t)
	const src = "one\n\n![figa](fig.png)\n\ntwo\n\n![scha](fig.png){#sch:a}\n\nthree\n\n| head |\n|---|\n| cell |\n\n: tbla\n\nfour\n\n![](fig.png){-}\n\nfive\n"
	spacing := func(before, after int) string {
		return fmt.Sprintf("spacing: { before_same: 0pt, before_other: %dpt, after_same: 0pt, after_other: %dpt }", before, after)
	}
	const font = "font: { family: \"Libertinus Serif\", size: 10pt }"
	lines := printed(t, elementProject(t, src, "", map[string]string{
		"styles.yml": "styles:\n  body: { " + font + ", align: left, " + spacing(0, 0) + " }\n" +
			"  caption: { " + font + ", " + spacing(7, 13) + " }\n  figure: { " + spacing(17, 19) + " }\n  table: { " + spacing(23, 29) + " }\n",
	}), "document.pdf")
	const image = 10            // height of fig.png
	const cell = 0.25 + 5       // from the edge of the table to the text
	const row = lineHeight + 10 // from line to line of the table
	for _, w := range []struct {
		from, to string
		space    float64 // between the lines of text
	}{
		{"one", "Figure 0.1. figa", 17 + image + 7},
		{"Figure 0.1. figa", "two", 19},
		{"two", "Scheme 0.1. scha", 17 + image + 7},
		{"Scheme 0.1. scha", "three", 19},
		{"three", "Table 0.1. tbla", 23},
		{"Table 0.1. tbla", "head", 13 + cell},
		{"head", "cell", row - lineHeight},
		{"cell", "four", cell + 29},
		{"four", "five", 17 + image + 19},
	} {
		wantPt(t, "space between "+w.from+" and "+w.to,
			findText(t, lines, w.to)[0].bottom-findText(t, lines, w.from)[0].bottom-lineHeight, w.space)
	}
}

// The caption of a table is never alone at the end of a page, because
// caption.keep_with_next is true in the base style. Without it some caption is, so
// the test shows the rule.
func TestIntegrationCaptionKeep(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, style string
		keep        bool
	}{{"base style", "", true}, {"without keep_with_next", "  caption: { keep_with_next: false }\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, strings.Repeat("| head |\n|---|\n| cell |\n\n: caption\n\n", 100), noFooter, map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n" + tc.style,
			})
			build(t, ExitOK, dir)
			pages := pdfPages(t, filepath.Join(dir, "build", "document.pdf"))
			if len(pages) < 8 {
				t.Fatalf("%d pages, the test needs 8", len(pages))
			}
			alone := 0
			for _, page := range pages[:len(pages)-1] {
				if strings.HasSuffix(page[len(page)-1].text(), "caption") {
					alone++
				}
			}
			if tc.keep && alone > 0 {
				t.Errorf("%d captions are the last line of a page", alone)
			}
			if !tc.keep && alone == 0 {
				t.Error("no caption is the last line of a page, so the test shows nothing")
			}
		})
	}
}

// A figure, scheme or table with {-} prints only the caption text, and nothing
// without a caption; its counter does not change (doc 05, INV-NUM-5).
func TestINV_NUM_5_Elements(t *testing.T) {
	realTypst(t)
	const table = "| x |\n|---|\n\n"
	const src = "![alfa](fig.png){-}\n\n![bravo](fig.png){#sch:b -}\n\n" + table + ": charlie {#tbl:c -}\n\n" +
		"![](fig.png){-}\n\n![](fig.png){#sch:e -}\n\n" + table + ": {-}\n\n" +
		"![delta](fig.png)\n\n![echo](fig.png){#sch:echo}\n\n" + table + ": foxtrot\n"
	dir := elementProject(t, src, noFooter, nil)
	lines := printed(t, dir, "document.pdf")
	want := []string{"alfa", "bravo", "charlie", "x", "x", "Figure 0.1. delta", "Scheme 0.1. echo", "Table 0.1. foxtrot", "x"}
	var got []string
	for _, l := range lines {
		got = append(got, lineText(l))
	}
	if !slices.Equal(got, want) {
		t.Errorf("printed lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if n := len(redBoxes(renderBuild(t, dir))); n != 6 {
		t.Errorf("%d images, want 6", n)
	}
}

// The width of an image: a percentage of the area it is placed in, an absolute
// length, or the natural size reduced to fit. The ratio of the sides stays. The
// path is relative to the content file (doc 03, Figures).
func TestIntegrationImages(t *testing.T) {
	realTypst(t)
	const area = pageRight - pageLeft
	const main = "![](long.png){- width=50%}\n\n![](long.png){- width=3cm}\n\n![](long.png){- width=5.cm}\n\n![](long.png){-}\n\n![](big.png){-}\n\n" +
		"## x {-}\n\n![](long.png){- width=50%}\n\n![](big.png){-}\n\n- ![](long.png){- width=100.%}\n"
	const chapter = "# x {-}\n\n![](img/pic.png){-}\n\n![](../long.png){-}\n"
	dir := elementProject(t, main, "layout: { indent_step: 2em }\nnumbering: { list: { gap: 5pt, marker_min_width: 60pt } }\n", map[string]string{
		"pgm.yml":              "language: en\ncontent: [main.md, chapters/01.md]\nfonts: { ignore_system: true }\n",
		"chapters/01.md":       chapter,
		"long.png":             redPNG(t, 240, 20),
		"big.png":              redPNG(t, 1200, 60),
		"chapters/img/pic.png": redPNG(t, 100, 10),
		"img/pic.png":          redPNG(t, 50, 10), // not this one
	})
	printed(t, dir, "document.pdf")
	images := redBoxes(renderBuild(t, dir))
	const cm = 72 / 2.54
	for i, w := range []struct {
		name         string
		width, ratio float64
	}{
		{"50%", area / 2, 12}, {"3cm", 3 * cm, 12}, {"5.cm", 5 * cm, 12}, {"natural size", 240, 12}, {"too wide", area, 20},
		{"50% under a level-2 heading", (area - 20) / 2, 12}, {"too wide under a level-2 heading", area - 20, 20},
		{"100.% in an item", area - 20 - 60, 12},
		{"in the folder of the content file", 100, 10}, {"in the parent folder", 240, 12},
	} {
		if i >= len(images) {
			t.Fatalf("%d images, want at least %d", len(images), i+1)
		}
		b := images[i]
		wantPixels(t, "width of the image "+w.name, b.right-b.left, w.width)
		wantPixels(t, "height of the image "+w.name, b.bottom-b.top, w.width/w.ratio)
	}
}

// The look of a table (doc 05, Captions): lines of 0.5pt inside the frame, and
// 5pt from a line to the text.
func TestIntegrationTableLook(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "| x | y |\n|---|---|\n| a | b |\n\n: {-}\n", noFooter, map[string]string{
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n  table: { align: left }\n",
	})
	lines := printed(t, dir, "document.pdf")
	img := renderBuild(t, dir)
	anyInk := func(r, g, b uint32) bool { return r < 0xf000 }
	table := inkBox(img, anyInk, 0, pageLeft+pageRight-1)
	// Pixels are 0.25pt; the area starts inside pixel 283.
	if edge := int(math.Floor(pageLeft * renderScale)); table.Min.X != edge || table.Min.Y != edge {
		t.Errorf("the lines start at pixel (%d, %d), want them inside the frame, which starts in (%d, %d)", table.Min.X, table.Min.Y, edge, edge)
	}

	// lineWidths returns the widths in pt of the lines that cross n pixels. Partly
	// covered pixels count by their darkness.
	lineWidths := func(n int, at func(i int) color.Color) []float64 {
		var widths []float64
		inside := false
		for i := 0; i < n; i++ {
			r, _, _, _ := at(i).RGBA()
			if r > 0xf000 {
				inside = false
				continue
			}
			if !inside {
				widths = append(widths, 0)
			}
			inside = true
			widths[len(widths)-1] += (1 - float64(r)/0xffff) / renderScale
		}
		return widths
	}
	const padding = 3 * renderScale // from the outer edge into the free padding
	for name, widths := range map[string][]float64{
		"horizontal": lineWidths(img.Bounds().Dy(), func(y int) color.Color { return img.At(table.Min.X+padding, y) }),
		"vertical":   lineWidths(img.Bounds().Dx(), func(x int) color.Color { return img.At(x, table.Min.Y+padding) }),
	} {
		if len(widths) != 3 {
			t.Errorf("%d %s lines, want 3", len(widths), name)
		}
		for _, w := range widths {
			if math.Abs(w-0.5) > 0.12 {
				t.Errorf("a %s line is %.2fpt wide, want 0.5pt", name, w)
			}
		}
	}

	x, a := findText(t, lines, "x y"), findText(t, lines, "a b")
	wantPt(t, "from the line to the text", x[0].from-pageLeft-0.25, 5)
	wantPt(t, "from row to row", a[0].bottom-x[0].bottom, lineHeight+10)
	wantPixels(t, "height of the table", float64(table.Dy())/renderScale, 2*(lineHeight+10)+0.5)
}

// The header row is printed again on every page of a table, the caption is not.
func TestIntegrationTableHeaderRepeats(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "| head |\n|---|\n"+strings.Repeat("| cell |\n", 80)+"\n: caption\n", noFooter, nil)
	build(t, ExitOK, dir)
	pages := pdfPages(t, filepath.Join(dir, "build", "document.pdf"))
	if len(pages) < 3 {
		t.Fatalf("%d pages, the test needs 3", len(pages))
	}
	cells := 0
	for i, page := range pages {
		if i == 0 {
			wantLines(t, page[:1], "Table 0.1. caption")
			page = page[1:]
		}
		if page[0].text() != "head" {
			t.Errorf("page %d starts with %q, want the header row", i+1, page[0].text())
		}
		for _, l := range page[1:] {
			if l.text() != "cell" {
				t.Errorf("page %d has the line %q, want only cells below the header", i+1, l.text())
			}
			cells++
		}
	}
	if cells != 80 {
		t.Errorf("%d rows are printed, want 80", cells)
	}
}
