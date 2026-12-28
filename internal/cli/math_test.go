package cli

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 056: inline math as it is printed (doc 07, Math; D-60). pdftotext gives the
// letters of a formula as mathematical italic ones, and x^2 as "𝑥2".

// textLines builds a project without messages and returns the lines of its PDF, with one
// space between words. pdftotext puts words on one line by their place on the page.
func textLines(t *testing.T, dir, pdf string) []string {
	t.Helper()
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the text of the PDF is not checked")
	}
	out, err := exec.Command(tool, "-layout", "-enc", "UTF-8", filepath.Join(dir, "build", pdf), "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func wantText(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("printed lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Acceptance: the project of TestGoldenInlineMath in internal/emit builds to a PDF. Each
// formula is on the line of its text, and the entry of {toc} shows that of the heading.
func TestIntegrationInlineMathPlaces(t *testing.T) {
	realTypst(t)
	dir := copyProject(t, filepath.Join("..", "..", "testdata", "emit", "inline-math"))
	writeFile(t, filepath.Join(dir, "fig.png"), redPNG(t, 24, 10))
	wantText(t, textLines(t, dir, "inline-math.pdf"),
		"Contents", "1. Alfa 𝑥2 + 𝛼 end 1",
		"1. Alfa 𝑥2 + 𝛼 end",
		"Bravo 𝑥 mid, 2𝑦 and 𝑛th (𝑎, 𝑏).",
		"Charlie it 𝑐 both 𝑑 under 𝑒 line end.",
		"● Delta 𝑓 one", "● Echo 𝑔 two",
		"Figure 1.1. Foxtrot ℎ cap",
		"Table 1.1. Juliet 𝑙 cap", "Golf 𝑖 head Hotel", "India 𝑗 cell 𝑘",
		"Kilo 𝑝 + 𝑞 over lines, 𝑟 after a no-break space.1", "1Lima 𝑠 note")
}

// Acceptance: {chapter} prints the formula of a level-1 heading as the heading does.
func TestIntegrationInlineMathChapter(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct{ heading, want string }{
		{"Alfa $x^2 + alpha$ end", "Alfa 𝑥2 + 𝛼 end"},
		{"$x$(b) *c $y // note$ **d $z$***", "𝑥(b) c 𝑦 d 𝑧"},
	} {
		t.Run(tc.heading, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, "# "+tc.heading+" {-}\n\ntext\n",
				headerFooter(map[string]string{"left": "ch: {chapter}"}, nil), nil)
			wantText(t, textLines(t, dir, "document.pdf"), "ch: "+tc.want, tc.want, "text")
		})
	}
}

// Acceptance: the entries of {lof} and {lot} print the formulas of the captions.
func TestIntegrationInlineMathLists(t *testing.T) {
	realTypst(t)
	const src = "{lof}\n\n{lot}\n\n![Alfa $x^2$ *a $y$*](fig.png)\n\n" + twoRows + ": Bravo $z // note$ end\n"
	dir := elementProject(t, src, "layout: { footer: { center: \"\" }, toc: { leader: none } }\n", nil)
	wantText(t, textLines(t, dir, "document.pdf"),
		"List of Figures", "Figure 0.1 Alfa 𝑥2 a 𝑦 1", "List of Tables", "Table 0.1 Bravo 𝑧 end 1",
		"Figure 0.1. Alfa 𝑥2 a 𝑦", "Table 0.1. Bravo 𝑧 end", "h", "c")
}

// Acceptance: the text after a formula that ends with a comment or a backslash is normal
// text, and the line end before the closing `$` adds no space.
func TestIntegrationInlineMathEnd(t *testing.T) {
	realTypst(t)
	const src = "alfa $x$ *one*\n\nbravo $x // note$ *two*\n\ncharlie $x \\\\$ three (3) \\#4\n\ndelta $x // a \"$[four] $\"b // c\"$; five\n"
	dir := elementProject(t, src, noFooter, nil)
	lines := printed(t, dir, "document.pdf")
	wantText(t, textLines(t, dir, "document.pdf"),
		"alfa 𝑥 one", "bravo 𝑥 two", `charlie 𝑥 \ three (3) #4`, "delta 𝑥[four] b // c; five")
	// The distance from the formula to the next word.
	after := func(line, word string) float64 {
		for _, l := range lines {
			for i, w := range l {
				if l[0].text == line && w.text == word {
					return w.from - l[i-1].to
				}
			}
		}
		t.Fatalf("there is no %q in the line of %q:\n%s", word, line, textOf(lines))
		return 0
	}
	wantPt(t, "space after a formula with a comment", after("bravo", "two"), after("alfa", "one"))
}

// Acceptance: inline formulas have no number and do not change those of the equations
// around them, nor the references.
func TestINV_NUM_5_InlineMath(t *testing.T) {
	realTypst(t)
	const src = "# x $a$\n\nSee {@eq:b}, {@eq:c} and {@eq:d}, $a$.\n\n$$ \"bravo\" $$ {#eq:b}\n\n$a$ and $a // note$, $\u00a0a$\n\n" +
		"$$ \"charlie\" $$ {#eq:c}\n\n- $a$\n\n$$ \"unnumbered\" $$ {-}\n\n$a$\n\n$$ \"delta\" $$ {#eq:d}\n"
	for _, tc := range []struct {
		name, layout, refs string
		want               []string
	}{
		{"by chapter", "", "See (1.1), (1.2) and (1.3),", []string{"bravo (1.1)", "charlie (1.2)", "unnumbered", "delta (1.3)"}},
		{"continuous", "numbering: { equation: { pattern: \"({n})\", reset_on: never } }\n", "See (1), (2) and (3),",
			[]string{"bravo (1)", "charlie (2)", "unnumbered", "delta (3)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines := printed(t, elementProject(t, src, tc.layout, nil), "document.pdf")
			wantEquations(t, lines, tc.want...)
			findText(t, lines, tc.refs)
			if n := strings.Count(textOf(lines), "("); n != 6 {
				t.Errorf("%d numbers in parentheses, want 3 equations and 3 references:\n%s", n, textOf(lines))
			}
		})
	}
}

// Acceptance: the distance between baselines (doc 04, Text edges and line_gap). A formula
// may reach over each text edge by up to 0.7 x line_gap; what is higher makes its line grow.
func TestIntegrationInlineMathLineHeight(t *testing.T) {
	realTypst(t)
	const textHeight = (0.858 + 0.238) * 11 // of Libertinus Serif (doc 04)
	// How far the formulas reach over the upper and the lower text edge at 11pt, measured
	// in step 1 of the task, with line_gap 0pt.
	for _, tc := range []struct {
		formula      string
		upper, lower float64
	}{
		{"x", 0, 0},
		{"x^2", 0, 0},
		{"a/b", 1.25, 0},
		{"sum_(i=0)^n i", 2.48, 0},
		{"display(sum_(i=0)^n i)", 9.43, 6.69},
		{"mat(a;b;c)", 10.415, 10.415},
	} {
		for _, lineGap := range []float64{0, 1.87, 10} { // 1.87pt is the default
			t.Run(fmt.Sprintf("%s, line_gap %gpt", tc.formula, lineGap), func(t *testing.T) {
				t.Parallel()
				// The long words are nearly as wide as the page, so each starts a line.
				long := strings.Repeat("n", 65)
				dir := elementProject(t, "One"+long+" Two"+long+" $"+tc.formula+"$ Three"+long+"\n", noFooter, map[string]string{
					"styles.yml": fmt.Sprintf("styles:\n  body: { font: { family: \"Libertinus Serif\", size: 11pt }, align: left, line_gap: %gpt }\n", lineGap),
				})
				lines := printed(t, dir, "document.pdf")
				baseline := func(word string) float64 { return findText(t, lines, word+long)[0].bottom }
				grown := func(reach float64) float64 { return max(0, reach-0.7*lineGap) }
				one, two, three := baseline("One"), baseline("Two"), baseline("Three")
				// Which edge a formula reaches over is not a rule of doc 04, only the sum is.
				wantPt(t, "distance of the lines around the formula", three-one,
					2*(textHeight+lineGap)+grown(tc.upper)+grown(tc.lower))
				for _, d := range []float64{two - one, three - two} {
					if d < textHeight+lineGap-0.1 {
						t.Errorf("two lines are %.2fpt apart, want at least %.2fpt", d, textHeight+lineGap)
					}
				}
			})
		}
	}
}

// unknownVariable is the message for the variable nosuch in a formula.
func unknownVariable(line int) string {
	return fmt.Sprintf(`main\.md:%d: error E-TYPST-COMPILE: unknown variable: nosuch\b.*\n`, line)
}

// Acceptance: a Typst error in an inline formula is reported at the first source line of
// its block, also when the formula is on a later line.
func TestIntegrationInlineMathError(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, src string
		line      int
	}{
		{"paragraph", "alfa\n\nbravo\ncharlie $x +\nnosuch$ delta\n", 3},
		{"after a comment", "alfa $x // note$\n\nbravo $x // note$ and\n$nosuch$\n", 3},
		{"list item", "alfa\n\n- bravo\n- charlie\n  $nosuch$\n", 4},
		{"table", "alfa\n\n| b |\n|---|\n| $nosuch$ |\n\n: c\n", 3},
		{"display equation in a quote", "alfa\n\n> bravo\n>\n> $$\n> nosuch\n> $$\n", 5}, // task 057
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantOutput(t, build(t, ExitUser, elementProject(t, tc.src, "", nil)), unknownVariable(tc.line))
		})
	}
}

// Acceptance: a formula that ends in "#" or "#context" is an error of Typst. Without the
// line end before the closing `$`, the text after it would silently become math.
func TestIntegrationInlineMathHash(t *testing.T) {
	realTypst(t)
	for _, src := range []string{"# H $x #$ and $y$ z", "a $#context$ b $c$ d"} {
		t.Run(src, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, "first\n\n"+src+"\n\nlast\n", "", nil)
			// Typst can report several errors, and those of a heading also for {chapter}.
			wantOutput(t, build(t, ExitUser, dir), `(?:main\.md:3: error E-TYPST-COMPILE: .+\n)+`)
			if isFile(filepath.Join(dir, "build", "document.pdf")) {
				t.Error("there is a PDF")
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		const src = "# H $#sym.alpha$ and $y$ z {-}\n\nk $#sym.alpha$ and $y$ z\n\nm $x \\#$ and $y$ z\n"
		wantText(t, textLines(t, elementProject(t, src, noFooter, nil), "document.pdf"),
			"H 𝛼 and 𝑦 z", "k 𝛼 and 𝑦 z", "m 𝑥# and 𝑦 z")
	})
}

// Acceptance: the line that Typst reports maps to the right block after a formula with each
// kind of line end that Typst counts (doc 08, Generated files), for inline and display math.
func TestIntegrationMathLineEnds(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, end string
		line      int // of the wrong formula in the source
	}{
		{"LF", "\n", 6}, {"CR", "\r", 3}, {"CRLF", "\r\n", 6}, {"U+000B", "\v", 3}, {"U+000C", "\f", 3},
		{"U+0085", "\u0085", 3}, {"U+2028", "\u2028", 3}, {"U+2029", "\u2029", 3},
	} {
		for _, m := range []struct{ name, open, close string }{{"inline", "alfa $", "$"}, {"display", "$$ ", " $$"}} {
			t.Run(tc.name+" "+m.name, func(t *testing.T) {
				t.Parallel()
				// Three line ends, so that a wrong count leaves the lines of the wrong formula.
				src := m.open + strings.Join([]string{"a", "b", "c", "d"}, tc.end) + m.close + "\n\n$$ nosuch $$\n\nlast\n"
				wantOutput(t, build(t, ExitUser, elementProject(t, src, "", nil)), unknownVariable(tc.line))
			})
		}
	}
}

// The font of formulas is the one embedded in Typst (doc 07, Math; doc 10, Fonts).
func TestIntegrationInlineMathFont(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "alfa $x$\n", "", nil)
	build(t, ExitOK, dir)
	pdf := readTree(t, filepath.Join(dir, "build"))["document.pdf"]
	if !regexp.MustCompile(`/FontName\s*/[A-Z]{6}\+NewCMMath-Book\b`).MatchString(pdf) {
		t.Error("the PDF does not embed NewCMMath-Book")
	}
}

// Task 055: raw text that is not closed in a formula would run over the closing `$`, and the
// next formula would close it, so that Typst prints the generated code between them. The fake
// Typst accepts everything, so only pgm can stop the build.
func TestMathUnclosedRawText(t *testing.T) {
	const code = "E-SRC-MATH-DELIMITER"
	for _, tc := range []struct {
		name, src string
		want      []diagPos
	}{
		{"display", "alfa\n\n$$ a #[`] b $$\n\nbravo *one*\n\n$$ c #[`] d $$\n\ncharlie\n",
			[]diagPos{{"main.md", 3, 1, code}, {"main.md", 7, 1, code}}},
		{"inline", "alfa $a #[`] b$ bravo\n\ncharlie $c #[`] d$ delta\n",
			[]diagPos{{"main.md", 1, 6, code}, {"main.md", 3, 9, code}}},
		{"inline, one paragraph", "alfa $a #[`] b$ bravo $c #[`] d$ charlie\n",
			[]diagPos{{"main.md", 1, 6, code}, {"main.md", 1, 23, code}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			for _, args := range [][]string{{"check"}, {"build", "--typst-path", bin}} {
				t.Run(args[0], func(t *testing.T) {
					dir := newProject(t, map[string]string{
						"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": tc.src,
					})
					exit, _, stderr := run(append(args, dir), testVersion)
					if exit != ExitUser {
						t.Errorf("exit code = %d, want %d", exit, ExitUser)
					}
					if got := parseDiags(t, stderr); !slices.Equal(got, tc.want) {
						t.Errorf("messages = %v, want %v\nstderr:\n%s", got, tc.want, stderr)
					}
					if isFile(filepath.Join(dir, "build", "document.pdf")) {
						t.Error("there is a PDF")
					}
				})
			}
			if args := compileArgs(t, bin); args != nil {
				t.Errorf("Typst was run: %q", args)
			}
		})
	}
}

// Formulas with closed raw text, or with a backtick that opens none, compile, and the text
// around them is printed as normal text. The numbers show that they are display math.
func TestIntegrationMathClosedRawText(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct{ name, src, printed string }{
		{"one backtick", "a #[`c`] b", "𝑎 c 𝑏"},
		{"empty raw text", "a #[``] b", "𝑎𝑏"},
		// The first word after three or more backticks is the language.
		{"three backticks", "a #[```txt c```] b", "𝑎 c 𝑏"},
		{"four backticks", "a #[````txt c````] b", "𝑎 c 𝑏"},
		{"shorter run in a longer one", "a #[````txt c ``` d````] b", "𝑎 c ``` d 𝑏"},
		{"three backticks closed by five", "a #[```txt c`````] b", "𝑎 c 𝑏"},
		{"directly after the hash", "a #`c` b", "𝑎 c 𝑏"},
		{"backslash before the closing backtick", "a #[`c\\`] b", "𝑎 c\\ 𝑏"},
		{"escaped backtick", "a #[c\\`d] b", "𝑎 c`d 𝑏"},
		{"three escaped backticks", "a #[\\`\\`\\`c] b", "𝑎 ```c 𝑏"},
		{"string", "a #\"`\" b", "𝑎 ` 𝑏"},
		{"block comment", "a #[c /* ` */ d] b", "𝑎 c d 𝑏"},
		{"line comment", "a #[c // `\nd] b", "𝑎 c d 𝑏"},
		{"math mode", "a ` b #[c]", "𝑎 ` 𝑏 c"},
		{"after an escaped hash", "a \\# ` b", "𝑎 # ` 𝑏"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := "alfa\n\n$$ " + tc.src + " $$\n\nbravo *one*\n\n$$ " + tc.src + " $$\n\ncharlie\n\ndelta $" + tc.src + "$ echo\n"
			got := textLines(t, elementProject(t, src, noFooter, nil), "document.pdf")
			wantText(t, withoutSpaces(got...), withoutSpaces("alfa", tc.printed+" (0.1)", "bravo one",
				tc.printed+" (0.2)", "charlie", "delta "+tc.printed+" echo")...)
		})
	}
	// Raw text prints its line break, so the formula has two lines.
	t.Run("over lines", func(t *testing.T) {
		t.Parallel()
		const src = "alfa\n\n$$ a #[`c\nd`] b $$ {-}\n\nbravo *one*\n\n$$ a #[`c\nd`] b $$ {-}\n\ncharlie\n"
		got := textLines(t, elementProject(t, src, noFooter, nil), "document.pdf")
		wantText(t, withoutSpaces(got...), "alfa", "𝑎c", "d𝑏", "bravoone", "𝑎c", "d𝑏", "charlie")
	})
}

// withoutSpaces removes the spaces of each line. Those that pdftotext finds next to a
// formula depend on the glyphs.
func withoutSpaces(lines ...string) []string {
	var out []string
	for _, l := range lines {
		out = append(out, strings.ReplaceAll(l, " ", ""))
	}
	return out
}
