package emit

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/project"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 056: inline math (doc 07, Math; doc 08, Emission rules and Generated
// files; D-60). What is printed is tested in internal/cli/math_test.go.

// wantParagraph checks that src is emitted as one paragraph with this markup.
func wantParagraph(t *testing.T, src, markup string) {
	t.Helper()
	body := generated(t, emitList(t, resolved(t, config.Layer{}), src+"\n"), "body.typ")
	if want := "\n#pm-p(\"body\")[" + markup + "]\n"; !strings.HasSuffix(body, want) || strings.Count(body, "#pm-p(") != 1 {
		t.Errorf("body.typ is\n%q\nwant one paragraph\n%q", body, want)
	}
}

// Acceptance: a formula in a paragraph is `$<source>$`.
func TestInlineMath(t *testing.T) {
	wantParagraph(t, "The value $x$ is small", "The value $x$ is small")
	wantParagraph(t, "$x$", "$x$")
}

// The source of a formula reaches Typst as it is, and is not escaped (doc 03).
func TestINV_SRC_7_InlineMath(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"dollar", `a \$ b`},
		{"star", `a * b * c`},
		{"underscore", `x_1 _ y_2`},
		{"less than", `a < b <c>`},
		{"at sign", `a @ b`},
		{"opening bracket", `[a, b`},
		{"closing bracket", `a, b]`},
		{"other markup", "~a -- b... = `c` 'd' /* e */"},
		{"quotes and backslashes", `"a\"b" \{ \\ c`},
		{"line break", "a +\nb"},
		{"CRLF", "a +\r\nb"},
		{"spaces", "a   b\u00a0c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantParagraph(t, "k $"+tc.source+"$ m", "k $"+tc.source+"$ m")
		})
	}
	// The line end before the closing `$` is not a change of the source (TestInlineMathEnd).
	t.Run("hash", func(t *testing.T) {
		wantParagraph(t, "k $#x + #h(1em)$ m", "k $#x + #h(1em)\n$ m")
	})
}

// Only the formula reaches Typst unescaped, not the text beside it.
func TestINV_SRC_5_InlineMath(t *testing.T) {
	wantParagraph(t, `#a $#b$ \*c\* $_d_$ \_e\_ $5`, "\\#a $#b\n$ \\*c\\* $_d_$ \\_e\\_ \\$5")
	out := emitList(t, resolved(t, config.Layer{}), "#panic(\"x\") $y$ #panic(\"z\") ] $5\n")
	checkWithTypst(t, typstBin(t), out, []string{`#panic("x") <equation> #panic("z") ] $5`})
}

// Acceptance: inline math in every place. TestIntegrationInlineMathPlaces in
// internal/cli builds the same project.
func TestGoldenInlineMath(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "emit", "inline-math")
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	styles, err := config.LoadStyles(filepath.Join(dir, "styles.yml"))
	if err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(filepath.Join(dir, "layout.yml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := resolved(t, config.Layer{PGM: p.Config, Layout: layout, Styles: styles})
	out := emitList(t, cfg, readTestFile(t, filepath.Join(dir, "main.md")))
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "inline-math", "body.typ"), generated(t, out, "body.typ"))
}

// typstMarkup is Markdown, its markup, and what Typst reads.
type typstMarkup struct{ src, markup, read string }

// checkMarkup checks the markup of each paragraph, and then with Typst that all of them
// are read as meant.
func checkMarkup(t *testing.T, cases []typstMarkup) {
	t.Helper()
	var src, read []string
	for _, tc := range cases {
		src, read = append(src, tc.src), append(read, tc.read)
		t.Run(tc.src, func(t *testing.T) { wantParagraph(t, tc.src, tc.markup) })
	}
	t.Run("typst", func(t *testing.T) {
		checkWithTypst(t, typstBin(t), emitList(t, resolved(t, config.Layer{}), strings.Join(src, "\n\n")+"\n"), read)
	})
}

// Acceptance: spaces around a formula are kept, and none is added.
func TestInlineMathSpaces(t *testing.T) {
	const eq = "<equation>"
	checkMarkup(t, []typstMarkup{
		{"a $x$ b", "a $x$ b", "a " + eq + " b"},
		{"a\n$x$\nb", "a\n$x$\nb", "a " + eq + " b"},
		{"2$x$", "2$x$", "2" + eq},
		{"$n$th", "$n$th", eq + "th"},
		{"($x$, $y$).", `($x$, $y$)\.`, "(" + eq + ", " + eq + ")."},
		{"$a$$b$", "$a$$b$", eq + eq},
		{"$a$ $b$", "$a$ $b$", eq + " " + eq},
		{"a $x$*b* $y$", `a $x$#text(style: "italic")[b]; $y$`, markedText(plain("a "+eq), part{italic, "b"}, plain(" "+eq))},
	})
}

// Acceptance: text directly after a formula is text, whatever it starts with.
func TestINV_BE_1_InlineMath(t *testing.T) {
	const eq = "<equation>"
	checkMarkup(t, []typstMarkup{
		{"$x$(y)", "$x$(y)", eq + "(y)"},
		{"$x$[y]", `$x$\[y\]`, eq + "[y]"},
		{"$x$.y", `$x$\.y`, eq + ".y"},
		{"$x$; y", "$x$; y", eq + "; y"},
		{"$x$#y", `$x$\#y`, eq + "#y"},
		{"$x$$", `$x$\$`, eq + "$"},
		{"$x$<y>", `$x$\<y>`, eq + "<y>"},
	})

	t.Run("random text", func(t *testing.T) {
		rnd := rand.New(rand.NewSource(56))
		doc := &ir.Document{Pos: srcPos("main.md", 1, 1)}
		// A source that ends in "#" is a Typst error (TestIntegrationInlineMathHash in internal/cli).
		sources := []string{"x", "#sym.alpha", `x \#`, "x // y", `x \`, "\u00a0x", "[", `"]"`}
		var want []string
		for i := 0; i < 1000; i++ {
			pos := srcPos("main.md", 1+10*i, 1)
			before, after := randomText(rnd), randomText(rnd)
			doc.Children = append(doc.Children, &ir.Paragraph{Pos: pos, Children: []ir.Node{
				&ir.Text{Pos: pos, Value: before},
				&ir.MathInline{Pos: pos, Source: sources[rnd.Intn(len(sources))]},
				&ir.Text{Pos: pos, Value: after},
			}})
			want = append(want, before+eq+after)
		}
		checkWithTypst(t, typstBin(t), emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{}), want)
	})
}

// Acceptance: a comment, a backslash or a "#" cannot hide the closing `$`. The line end
// before it is written only for these.
func TestInlineMathEnd(t *testing.T) {
	const eq = "<equation>"
	checkMarkup(t, []typstMarkup{
		{"a $x // note$ b", "a $x // note\n$ b", "a " + eq + " b"},
		{"a $x //$(b)", "a $x //\n$(b)", "a " + eq + "(b)"},
		{`a $"x // y"$ b`, "a $\"x // y\"\n$ b", "a " + eq + " b"},
		{"a $x // note\ny$ b", "a $x // note\ny\n$ b", "a " + eq + " b"},
		{`a $x \\$ b`, "a $x \\\\\n$ b", "a " + eq + " b"},
		{"a $#sym.alpha$ b", "a $#sym.alpha\n$ b", "a " + eq + " b"},
		{"a $x + #h(1em) y$(b)", "a $x + #h(1em) y\n$(b)", "a " + eq + "(b)"},
		{"a $#context [x]$ b", "a $#context [x]\n$ b", "a " + eq + " b"},
		{`a $x \#$ b`, "a $x \\#\n$ b", "a " + eq + " b"},
		{"a $x \"#\" // y$ b", "a $x \"#\" // y\n$ b", "a " + eq + " b"},
		{"a $\u00a0#sym.alpha$ b", "a $/**/\u00a0#sym.alpha\n$ b", "a " + eq + " b"},
		{"a $x / y$ b", "a $x / y$ b", "a " + eq + " b"},
		{`a $x \ y$ b`, `a $x \ y$ b`, "a " + eq + " b"},
		{"a $x /* y */$ b", "a $x /* y */$ b", "a " + eq + " b"},
	})
	// These are errors in Typst, so only the form is checked here.
	for _, source := range []string{"#", "x #", "#context", "x + #context"} {
		t.Run("not valid, "+source, func(t *testing.T) {
			wantParagraph(t, "a $"+source+"$ b $c$ d", "a $"+source+"\n$ b $c$ d")
		})
	}
	// `\$` is a dollar sign in Markdown, so only the tree can have a single backslash here.
	t.Run("single backslash", func(t *testing.T) {
		pos := srcPos("main.md", 1, 1)
		doc := &ir.Document{Children: []ir.Node{&ir.Paragraph{Pos: pos, Children: []ir.Node{
			&ir.MathInline{Pos: pos, Source: `x \`}, &ir.Text{Pos: pos, Value: " b"},
		}}}}
		out := emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{})
		if body, want := generated(t, out, "body.typ"), "[$x \\\n$ b]"; !strings.Contains(body, want) {
			t.Errorf("body.typ has no %q:\n%s", want, body)
		}
		checkWithTypst(t, typstBin(t), out, []string{eq + " b"})
	})
}

// whiteSpace has every Unicode White_Space character that is not white space in the math
// capture rules (doc 03), so a formula can start and end with it.
const whiteSpace = "\v\f\u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a" +
	"\u2028\u2029\u202f\u205f\u3000"

// `/**/` stands after the opening `$` only when the source starts with white space.
func TestInlineMathStart(t *testing.T) {
	for _, c := range whiteSpace {
		t.Run(fmt.Sprintf("U+%04X", c), func(t *testing.T) {
			s := string(c)
			wantParagraph(t, "a $"+s+"x"+s+"$ b", "a $/**/"+s+"x"+s+"$ b")
			wantParagraph(t, "a $"+s+"x // note$ b", "a $/**/"+s+"x // note\n$ b")
			wantParagraph(t, "a $x"+s+"$ b", "a $x"+s+"$ b")
		})
	}
	for _, c := range "\u200b\u2060\ufeff" { // not white space
		t.Run(fmt.Sprintf("U+%04X", c), func(t *testing.T) {
			wantParagraph(t, "a $"+string(c)+"x$ b", "a $"+string(c)+"x$ b")
		})
	}
}

// Acceptance: Typst reads no inline formula as display math.
func TestInlineMathIsNotDisplay(t *testing.T) {
	src := []string{"$x$", "$x // note$", "$#sym.alpha$", "$\u00a0#sym.alpha$", `$x \\$`, "$x\ny // note$"}
	for _, c := range whiteSpace {
		s := string(c)
		src = append(src, "a $"+s+"x"+s+"$ b", "a $"+s+"x // note$ b", "a $"+s+`x \\$ b`, "a $x"+s+"$ b")
	}
	out := emitList(t, resolved(t, config.Layer{}), strings.Join(src, "\n\n")+"\n\n$$ x $$\n")
	got := queryStrings(t, out, generated(t, out, "body.typ"), "query(math.equation).map(e => repr(e.block))")
	if len(got) != len(src)+1 {
		t.Fatalf("Typst reads %d formulas, want %d", len(got), len(src)+1)
	}
	for i, s := range src {
		if got[i] != "false" {
			t.Errorf("%q is display math", s)
		}
	}
	if got[len(src)] != "true" {
		t.Error("the display formula is not display math; the test cannot tell them apart")
	}
}

// Acceptance: a node that cannot be emitted is reported at its own position, and the
// formulas next to it are not. No inline node of the parser is unsupported any more.
func TestINV_BE_8_InlineMath(t *testing.T) {
	outer, first, second := srcPos("main.md", 1, 1), srcPos("main.md", 1, 5), srcPos("main.md", 2, 3)
	formula := func() ir.Node { return &ir.MathInline{Pos: outer, Source: "x"} }
	wantUnsupported(t, []ir.Node{
		&ir.Paragraph{Pos: outer, Children: []ir.Node{formula(), unknownNode{first}, formula()}},
		&ir.Heading{Pos: outer, Level: 1, Children: []ir.Node{
			&ir.Strong{Pos: outer, Children: []ir.Node{formula(), unknownNode{second}}}, formula(),
		}},
	}, first, second)
}

// typstLineEnd is a line end as Typst counts lines (doc 08, Generated files).
var typstLineEnd = regexp.MustCompile("\r\n|[\n\r\v\f\u0085\u2028\u2029]")

// wantBlockLines checks the source map of a document whose blocks start at the source lines
// want: every line of a block, as Typst counts them, maps to it, and no other line to any.
// The blocks must have no empty lines.
func wantBlockLines(t *testing.T, out *Output, want ...int) {
	t.Helper()
	lines := typstLineEnd.Split(generated(t, out, "body.typ"), -1)
	block, inside := -1, false
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "#pm-"):
			block, inside = block+1, true
		case line == "":
			inside = false
		}
		if block >= len(want) {
			t.Fatalf("body.typ has more than %d blocks", len(want))
		}
		pos, ok := out.SourceMap.Lookup(i + 1)
		if ok != inside || ok && (pos.File != "main.md" || pos.Line != want[block]) {
			if inside {
				t.Errorf("line %d of body.typ, %q, maps to %v, %t; want main.md:%d", i+1, line, pos, ok, want[block])
			} else {
				t.Errorf("line %d of body.typ, %q, maps to %v, want no position", i+1, line, pos)
			}
		}
	}
	if block+1 != len(want) {
		t.Errorf("body.typ has %d blocks, want %d", block+1, len(want))
	}
}

// Acceptance: every line of a block with a formula maps to the first source line of the
// block, also a line that the source does not have.
func TestINV_BE_7_InlineMath(t *testing.T) {
	const src = "first\n\nalfa\nbravo $x +\ny +\nz$ charlie\ndelta\n\necho $x // note$ foxtrot $y \\\\$ golf\n\n" +
		"# Hotel $x // note$ india\n\n- juliet $a\n  // b$ kilo\n\nlast\n"
	out := emitList(t, resolved(t, config.Layer{}), src)
	wantBlockLines(t, out, 1, 3, 9, 11, 13, 16)
	if n := len(typstLineEnd.Split(generated(t, out, "body.typ"), -1)); n < 25 {
		t.Errorf("body.typ has only %d lines; the formulas have no line ends", n)
	}
}

// Acceptance: lines are counted as Typst counts them, for inline and display math. The
// blocks after the formula show it. TestIntegrationMathLineEnds in internal/cli compares
// this with Typst.
func TestINV_BE_7_MathLineEnds(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		sourceEnd int // the number of line ends that it is in the source
	}{
		{"LF", "\n", 1}, {"CR", "\r", 0}, {"CRLF", "\r\n", 1}, {"U+000B", "\v", 0}, {"U+000C", "\f", 0},
		{"U+0085", "\u0085", 0}, {"U+2028", "\u2028", 0}, {"U+2029", "\u2029", 0},
	} {
		for _, m := range []struct{ name, open, close string }{{"inline", "alfa $", "$ bravo"}, {"display", "$$", "$$"}} {
			t.Run(tc.name+" "+m.name, func(t *testing.T) {
				src := m.open + "a" + tc.end + "b" + tc.end + "c" + m.close + "\n\ndelta\n\n$$ d $$\n"
				out := emitList(t, resolved(t, config.Layer{}), src)
				if body := generated(t, out, "body.typ"); !strings.Contains(body, "a"+tc.end+"b"+tc.end+"c") {
					t.Fatalf("the formula is changed in body.typ:\n%q", body)
				}
				wantBlockLines(t, out, 1, 3+2*tc.sourceEnd, 5+2*tc.sourceEnd)
			})
		}
	}
	// In a string of a formula too.
	out := emitList(t, resolved(t, config.Layer{}), "$$ \"a\u2028b\" $$\n\n$\"c\vd\"$\n\nlast\n")
	wantBlockLines(t, out, 1, 3, 5)
}
