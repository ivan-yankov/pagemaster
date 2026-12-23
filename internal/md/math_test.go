package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 016: math capture (doc 03, Math capture rules, Attributes
// and Labels; doc 07, Math; D-32). The dump shows the exact source of inline
// and display math.

// The error codes are written out so the tests pin the public codes.
const (
	codeMathUnclosed = "E-SRC-MATH-UNCLOSED"
	codeMathSyntax   = "E-SRC-MATH-SYNTAX"
)

// para is the dump of a document with one paragraph of the given inlines.
func para(inlines ...string) string {
	ls := []string{"Document", "  Paragraph"}
	for _, l := range inlines {
		ls = append(ls, "    "+l)
	}
	return lines(ls...)
}

// displays returns every display formula of the document in order.
func displays(doc *ir.Document) []*ir.MathDisplay {
	var out []*ir.MathDisplay
	ir.Walk(doc, func(n ir.Node) bool {
		if m, ok := n.(*ir.MathDisplay); ok {
			out = append(out, m)
		}
		return true
	})
	return out
}

// Acceptance: inline form with the whitespace and digit rules.
func TestMathInline(t *testing.T) {
	checkDivs(t, []divCase{
		{"alone", "$x$", para(`MathInline "x"`)},
		{"in text", "a $x$ b", para(`Text "a "`, `MathInline "x"`, `Text " b"`)},
		{"inner spaces", "$x + y$", para(`MathInline "x + y"`)},
		{"two spans", "$a$ and $b$", para(`MathInline "a"`, `Text " and "`, `MathInline "b"`)},
		{"before punctuation", "($x$, $y$).", para(`Text "("`, `MathInline "x"`, `Text ", "`, `MathInline "y"`, `Text ")."`)},
		{"before letter", "$n$th", para(`MathInline "n"`, `Text "th"`)},
		{"after digit", "2$x$", para(`Text "2"`, `MathInline "x"`)},
		{"starts and ends with digit", "$2 x + 1$", para(`MathInline "2 x + 1"`)},
		{"non-ASCII", "ъ $α + β$ ъ", para(`Text "ъ "`, `MathInline "α + β"`, `Text " ъ"`)},
		{"digit after a space", "$x$ 2", para(`MathInline "x"`, `Text " 2"`)},

		{"space after opening", "a $ x$ b", para(`Text "a $ x$ b"`)},
		{"tab after opening", "a $\tx$ b", para(`Text "a $\tx$ b"`)},
		{"space before closing", "a $x $ b", para(`Text "a $x $ b"`)},
		{"tab before closing", "a $x\t$ b", para(`Text "a $x\t$ b"`)},
		{"digit after closing", "a $x$2 b", para(`Text "a $x$2 b"`)},
		{"no closing", "a $x b", para(`Text "a $x b"`)},
		{"lone dollar", "a $ b", para(`Text "a $ b"`)},

		// The first unescaped dollar must close; if it cannot, the opening
		// one is text and reading continues right after it.
		{"no search past a dollar", "$x $ y$", para(`Text "$x $ y$"`)},
		{"failed closing opens", "$x $y$", para(`Text "$x "`, `MathInline "y"`)},
		{"failed closing before digit opens", "$x$2 y$", para(`Text "$x"`, `MathInline "2 y"`)},
		{"code after a failed opening", "$a `b $ c`", para(`Text "$a "`, `Code "b $ c"`)},

		{"double dollars in text", "a $$x$$ b", para(`Text "a $$x$$ b"`)},
		{"double dollars with spaces", "a $$ x $$ b", para(`Text "a $$ x $$ b"`)},
		{"double dollars alone in text", "a $$ b", para(`Text "a $$ b"`)},
		{"longer run", "a $$$x$$$ b", para(`Text "a $$$x$$$ b"`)},
		{"dollar after closing", "$x$$", para(`MathInline "x"`, `Text "$"`)},
		{"adjacent formulas", "$a$$b$", para(`MathInline "a"`, `MathInline "b"`)},
	})
}

// Inline math is an inline element of every block that holds text, and of
// emphasis.
func TestMathInlineContainers(t *testing.T) {
	checkDivs(t, []divCase{
		{"heading", "# On $x_1$ {#sec:a}", lines("Document",
			"  Heading level=1", `    Text "On "`, `    MathInline "x_1"`)},
		{"list item", "- $x$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", `        MathInline "x"`)},
		{"blockquote", "> $x$", lines("Document",
			"  Blockquote", "    Paragraph", `      MathInline "x"`)},
		{"div", "::: {.a}\n$x$\n:::", lines("Document",
			"  Div {.a}", "    Paragraph", `      MathInline "x"`)},
		{"emphasis", "*a $x$ b*", para("Emphasis", `  Text "a "`, `  MathInline "x"`, `  Text " b"`)},
	})
}

// Acceptance: `\$` is a literal dollar; `costs $5 and $6` stays text.
func TestMathLiteralDollar(t *testing.T) {
	checkDivs(t, []divCase{
		{"prices", "costs $5 and $6", para(`Text "costs $5 and $6"`)},
		{"escaped", `a \$ b`, para(`Text "a $ b"`)},
		{"both escaped", `\$x\$`, para(`Text "$x$"`)},
		{"opening escaped", `\$x$`, para(`Text "$x$"`)},
		{"closing escaped", `$x\$`, para(`Text "$x$"`)},
		{"escaped then math", `\$5 is $x$`, para(`Text "$5 is "`, `MathInline "x"`)},
		{"escaped backslash then math", `\\$x$`, para(`Text "\\"`, `MathInline "x"`)},
		{"escaped display", `\$\$ x \$\$`, para(`Text "$$ x $$"`)},
		// An escaped dollar does not close, and the source is unaltered.
		{"escaped inside math", `$a \$ b$`, para(`MathInline "a \\$ b"`)},
		{"even backslashes close", `$a \\$ b`, para(`MathInline "a \\\\"`, `Text " b"`)},
		{"odd backslashes do not close", `$a \\\$ b$`, para(`MathInline "a \\\\\\$ b"`)},
		{"odd backslashes do not open", `\\\$x$`, para(`Text "\\$x$"`)},
		{"first of two escaped", `\$$ x $$`, para(`Text "$$ x $$"`)},
		{"backslash before double dollars", `\\$$ x $$`, para(`Text "\\$$ x $$"`)},
		{"escaped before display closing", `$$ a \$$$`, lines("Document", `  MathDisplay {} "a \\$"`)},
		{"even backslashes close display", `$$ a \\$$`, lines("Document", `  MathDisplay {} "a \\\\"`)},
		{"escaped inside display", `$$ a \$ b $$`, lines("Document", `  MathDisplay {} "a \\$ b"`)},
	})
}

// INV-SRC-7: math is captured before emphasis parsing and its content is
// never altered by Markdown rules. Acceptance: underscores and asterisks
// inside math are untouched.
func TestINV_SRC_7(t *testing.T) {
	// Every body is valid as inline and as one-line display math.
	bodies := []struct{ name, src string }{
		{"underscores", "a_1 + b_2"},
		{"asterisks", "a*b*c"},
		{"double underscores", "a __b__ c"},
		{"double asterisks", "a **b** c"},
		{"backslash escapes", `a \* b \_ c \\ d`},
		{"entities", "a &amp; b &#65; c"},
		{"attribute set", "a {#eq:in} b"},
		{"braces", "cal({x})"},
		{"backticks", "a `b` c"},
		{"link", "[a](b)"},
		{"html", "a <b> c"},
		{"quotes", `"if" x`},
		{"repeated spaces", "a   b"},
	}
	for _, b := range bodies {
		t.Run("inline "+b.name, func(t *testing.T) {
			doc := mustParse(t, "p $"+b.src+"$ q", "t.md")
			var got []string
			ir.Walk(doc, func(n ir.Node) bool {
				if m, ok := n.(*ir.MathInline); ok {
					got = append(got, m.Source)
				}
				return true
			})
			if len(got) != 1 || got[0] != b.src {
				t.Errorf("math = %q, want only %q\n%s", got, b.src, dump(doc, false))
			}
		})
		t.Run("display "+b.name, func(t *testing.T) {
			doc := mustParse(t, "$$ "+b.src+" $$", "t.md")
			ds := displays(doc)
			if len(ds) != 1 || ds[0].Source != b.src {
				t.Errorf("want one display formula %q, got:\n%s", b.src, dump(doc, false))
			}
		})
	}

	// Emphasis delimiters pair only outside math.
	checkDivs(t, []divCase{
		{"delimiter before and inside", "*a $x*y$ b*", para("Emphasis",
			`  Text "a "`, `  MathInline "x*y"`, `  Text " b"`)},
		{"delimiter only inside and after", "$x*y$ b*", para(`MathInline "x*y"`, `Text " b*"`)},
		{"underscores in two spans", "$a_b$ and $c_d$", para(`MathInline "a_b"`, `Text " and "`, `MathInline "c_d"`)},
		{"strong around", "**$a*b$**", para("Strong", `  MathInline "a*b"`)},
	})

	// Lines of display math that look like Markdown blocks are content
	// (doc 03, Block directives, for the directives).
	blocks := []struct{ name, line string }{
		{"known directive", "{toc}"},
		{"unknown directive", "{alpha}"},
		{"directive with bad args", "{layout {x}}"},
		{"div opening", "::: {.a}"},
		{"div closing", ":::"},
		{"heading", "# a"},
		{"bullet", "- a"},
		{"asterisk bullet", "* a"},
		{"plus bullet", "+ a"},
		{"ordered item", "1. a"},
		{"blockquote", "> a"},
		{"setext underline", "==="},
		{"dashes", "---"},
		{"code fence", "```"},
		{"deep indentation", "      a"},
		{"tab", "\ta"},
	}
	for _, b := range blocks {
		t.Run("display line "+b.name, func(t *testing.T) {
			body := "x\n" + b.line + "\ny"
			doc, _, errs := parseLabels(t, "$$\n"+body+"\n$$\n\nafter\n", "t.md")
			if len(errs) != 0 {
				t.Errorf("unexpected errors: %v", errs)
			}
			ds := displays(doc)
			if len(ds) != 1 || len(doc.Children) != 2 || ds[0].Source != body {
				t.Errorf("want display formula %q and a paragraph, got:\n%s", body, dump(doc, false))
			}
		})
	}
}

// Inline code and math are both verbatim: whichever opens first, reading
// left to right, wins (doc 03, Math capture rules).
func TestMathCodePrecedence(t *testing.T) {
	checkDivs(t, []divCase{
		{"math in code", "`$x$`", para(`Code "$x$"`)},
		{"code in math", "$`x`$", para("MathInline \"`x`\"")},
		{"code opens first", "`a $b` c$", para(`Code "a $b"`, `Text " c$"`)},
		{"math opens first", "$a `b$ c`", para("MathInline \"a `b\"", "Text \" c`\"")},
		{"display in code", "`$$ x $$`", para(`Code "$$ x $$"`)},
		{"side by side", "`a` $b$ `c`", para(`Code "a"`, `Text " "`, `MathInline "b"`, `Text " "`, `Code "c"`)},
		// A delimiter that cannot open does not win.
		{"dollar cannot open", "$ `x$`", para(`Text "$ "`, `Code "x$"`)},
		{"backtick without closing", "` $x$", para("Text \"` \"", `MathInline "x"`)},
		// Fenced code opens first.
		{"fenced code", "```\n$x$\n$$\ny\n$$\n```", lines("Document",
			`  CodeBlock lang="" text="$x$\n$$\ny\n$$\n"`)},
	})
}

// A brace inside math does not start the attribute set of a heading, as
// with code spans.
func TestMathHidesHeadingAttrs(t *testing.T) {
	doc := mustParse(t, "# T $f {k=a$}", "t.md")
	want := lines("Document", "  Heading level=1", `    Text "T "`, `    MathInline "f {k=a"`, `    Text "}"`)
	if got := dump(doc, false); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	for _, h := range headings(doc) {
		if got := fmtAttrs(h.Attrs); got != "{}" {
			t.Errorf("heading attrs = %s, want none", got)
		}
	}
}

// Acceptance: display math on one line and across lines.
func TestMathDisplay(t *testing.T) {
	one := lines("Document", `  MathDisplay {} "x + y"`)
	checkDivs(t, []divCase{
		{"one line", "$$ x + y $$", one},
		{"one line, no inner spaces", "$$x + y$$", one},
		{"own lines", "$$\nx + y\n$$", one},
		{"trailing whitespace", "$$ x + y $$  \n", one},
		{"trailing whitespace on delimiters", "$$  \nx + y\n$$  \n", one},
		{"several lines", "$$\na &= b \\\n  &= c_1\n$$", lines("Document",
			`  MathDisplay {} "a &= b \\\n  &= c_1"`)},
		{"between paragraphs", "p\n\n$$ x $$\n\nq", lines("Document",
			"  Paragraph", `    Text "p"`, `  MathDisplay {} "x"`, "  Paragraph", `    Text "q"`)},
		{"two formulas", "$$ x $$\n\n$$\ny\n$$", lines("Document",
			`  MathDisplay {} "x"`, `  MathDisplay {} "y"`)},
		{"in div", "::: {.a}\n$$\nx\n$$\n:::", lines("Document",
			"  Div {.a}", `    MathDisplay {} "x"`)},
		{"in blockquote", "> $$\n> x\n> $$", lines("Document",
			"  Blockquote", `    MathDisplay {} "x"`)},
		{"in list item", "- p\n\n  $$\n  x\n  $$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "p"`, `      MathDisplay {} "x"`)},
	})
}

// Display math needs no blank line around it, is never a lazy continuation
// line, and opens at any indentation (INV-SRC-8). Container markers and the
// container's indentation are not part of the source; further indentation is.
func TestMathDisplayBlock(t *testing.T) {
	x := `MathDisplay {} "x"`
	checkDivs(t, []divCase{
		{"mixed layout", "$$ a\nb $$", lines("Document", `  MathDisplay {} "a\nb"`)},
		{"opening line only", "$$ a\nb\n$$", lines("Document", `  MathDisplay {} "a\nb"`)},
		{"closing line only", "$$\na\nb $$", lines("Document", `  MathDisplay {} "a\nb"`)},
		{"outer spaces and tabs", "$$ \t x \t $$", lines("Document", "  "+x)},
		{"CRLF", "$$\r\nx\r\n$$\r\n", lines("Document", "  "+x)},
		{"other outer whitespace kept", "$$ \u00a0x $$", lines("Document", "  MathDisplay {} \"\\u00a0x\"")},

		{"interrupts paragraph", "p\n$$ x $$\nq", lines("Document",
			"  Paragraph", `    Text "p"`, "  "+x, "  Paragraph", `    Text "q"`)},
		{"several lines interrupt paragraph", "p\n$$\nx\n$$\nq", lines("Document",
			"  Paragraph", `    Text "p"`, "  "+x, "  Paragraph", `    Text "q"`)},
		{"ends unclosed inline math", "$a\n$$ x $$", lines("Document",
			"  Paragraph", `    Text "$a"`, "  "+x)},
		{"not lazy after item", "- p\n$$ x $$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "p"`, "  "+x)},
		{"not lazy after quote", "> p\n$$ x $$", lines("Document",
			"  Blockquote", "    Paragraph", `      Text "p"`, "  "+x)},

		{"indented by spaces", "      $$ x $$", lines("Document", "  "+x)},
		{"indented by tab", "\t$$ x $$", lines("Document", "  "+x)},
		{"indented in item", "- p\n\n        $$ x $$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "p"`, "      "+x)},
		{"interrupts in item", "- p\n  $$ x $$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "p"`, "      "+x)},
		{"on item marker line", "- $$ x $$", lines("Document",
			"  List bullet", "    ListItem", "      "+x)},
		{"on quote marker line", "> $$ x $$", lines("Document",
			"  Blockquote", "    "+x)},

		{"inner indentation at top level", "  $$\n  x\n    y\n  $$", lines("Document",
			`  MathDisplay {} "x\n    y"`)},
		{"inner indentation in item", "1. $$\n   x\n     y\n   $$", lines("Document",
			"  List ordered start=1", "    ListItem", `      MathDisplay {} "x\n  y"`)},
		{"inner indentation in quote", "> $$\n> x\n>   y\n> $$", lines("Document",
			"  Blockquote", `    MathDisplay {} "x\n  y"`)},
		{"item in quote", "> - $$\n>   x\n>     y\n>   $$", lines("Document",
			"  Blockquote", "    List bullet", "      ListItem", `        MathDisplay {} "x\n  y"`)},
		{"marker in item", "- $$\n  x\n  - y\n  $$", lines("Document",
			"  List bullet", "    ListItem", `      MathDisplay {} "x\n- y"`)},
		{"marker in quote", "> $$\n> x\n> > y\n> $$", lines("Document",
			"  Blockquote", `    MathDisplay {} "x\n> y"`)},
	})
}

// Inline math may cross a line break within its paragraph. The break counts
// as whitespace and is kept as a newline; container markers and the leading
// whitespace of the next line are not part of the source.
func TestMathInlineLineBreak(t *testing.T) {
	m := `MathInline "x +\ny"`
	checkDivs(t, []divCase{
		{"paragraph", "a $x +\ny$ b", para(`Text "a "`, m, `Text " b"`)},
		{"indented next line", "$x +\n   y$", para(m)},
		{"next line indented by four spaces", "$x\n    y$", para(`MathInline "x\ny"`)},
		{"tab on next line", "$x +\n\ty$", para(m)},
		{"three lines", "$x\ny\nz$", para(`MathInline "x\ny\nz"`)},
		{"list item", "- $x +\n  y$", lines("Document",
			"  List bullet", "    ListItem", "      Paragraph", "        "+m)},
		{"blockquote", "> $x +\n> y$", lines("Document",
			"  Blockquote", "    Paragraph", "      "+m)},
		{"lazy line in blockquote", "> $x +\ny$", lines("Document",
			"  Blockquote", "    Paragraph", "      "+m)},
		{"div", "::: {.a}\n$x +\ny$\n:::", lines("Document",
			"  Div {.a}", "    Paragraph", "      "+m)},
		{"emphasis", "*$x +\ny$*", para("Emphasis", "  "+m)},
		{"delimiters across lines", "$a_1\nb_2$", para(`MathInline "a_1\nb_2"`)},

		{"break after opening", "$\nx$", para(`Text "$\nx$"`)},
		{"break before closing", "$x\n$", para(`Text "$x\n$"`)},
		{"digit on the line after", "$x$\n2", para(`MathInline "x"`, `Text "\n2"`)},
		{"blank line", "$x\n\ny$", lines("Document",
			"  Paragraph", `    Text "$x"`, "  Paragraph", `    Text "y$"`)},
	})
}

// mathErrCase is a source, its expected tree (empty: not compared) and its
// errors.
type mathErrCase struct {
	name, src, tree string
	want            []string // "code@line:col", sorted
}

// checkMathErrors parses every case and compares the tree and the errors.
func checkMathErrors(t *testing.T, tests []mathErrCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "t.md")
			if got := divErrors(t, errs, "t.md"); strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("source: %q\nerrors = %v, want %v", tc.src, got, tc.want)
			}
			for _, e := range errs {
				if e.Hint == "" {
					t.Errorf("error %q has no hint", e.Error())
				}
			}
			if got := dumpDivs(doc, false); tc.tree != "" && got != tc.tree {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.tree)
			}
		})
	}
}

// Acceptance: display math without a closing `$$` before a blank line or the
// end of its container or file is E-SRC-MATH-UNCLOSED at the opening `$$`.
// The formula ends there and what follows is parsed as usual.
func TestMathDisplayUnclosed(t *testing.T) {
	x := `MathDisplay {} "x"`
	after := []string{"  Paragraph", `    Text "after"`}
	doc := func(ls ...string) string { return lines(append([]string{"Document"}, ls...)...) }
	at := func(pos string) []string { return []string{codeMathUnclosed + "@" + pos} }
	checkMathErrors(t, []mathErrCase{
		{"end of file", "$$ x", doc("  " + x), at("1:1")},
		{"end of file, own lines", "p\n\n$$\nx\n", doc("  Paragraph", `    Text "p"`, "  "+x), at("3:1")},
		{"blank line", "$$\nx\n\nafter\n", doc(append([]string{"  " + x}, after...)...), at("1:1")},
		{"blank line with whitespace", "$$\nx\n \t\nafter\n", doc(append([]string{"  " + x}, after...)...), at("1:1")},
		{"blocks after", "  $$ x\n\n# H\n\n{toc}\n\n$$ y $$\n", doc("  "+x,
			"  Heading level=1", `    Text "H"`, "  Directive toc []", `  MathDisplay {} "y"`), at("1:3")},
		{"end of item", "- $$\n  x\nafter\n",
			doc(append([]string{"  List bullet", "    ListItem", "      " + x}, after...)...), at("1:3")},
		{"next item", "- $$ x\n- b\n", doc("  List bullet", "    ListItem", "      "+x,
			"    ListItem", "      Paragraph", `        Text "b"`), at("1:3")},
		{"end of quote", "> $$\n> x\nafter\n",
			doc(append([]string{"  Blockquote", "    " + x}, after...)...), at("1:3")},
		{"closing outside quote", "> $$ x\n$$ y $$\n",
			doc("  Blockquote", "    "+x, `  MathDisplay {} "y"`), at("1:3")},
		{"blank line in div", "::: {.a}\n$$ x\n\n:::\n\nafter\n",
			doc(append([]string{"  Div {.a}", "    " + x}, after...)...), at("2:1")},
		// A div fence inside display math is content, so it does not end
		// the div.
		{"div fence is content", "::: {.a}\n$$ x\n:::\n", doc("  Div {.a}", `    MathDisplay {} "x\n:::"`),
			[]string{codeDivUnclosed + "@1:1", codeMathUnclosed + "@2:1"}},
		{"two formulas", "$$ x\n\n$$ y\n", doc("  "+x, `  MathDisplay {} "y"`),
			[]string{codeMathUnclosed + "@1:1", codeMathUnclosed + "@3:1"}},
	})
}

// Acceptance: an empty formula, a single unescaped `$` inside, or anything
// but one attribute set after the closing `$$` is E-SRC-MATH-SYNTAX at the
// opening `$$`, once per formula. The formula stays, the text is dropped.
func TestMathDisplaySyntax(t *testing.T) {
	syntax := []string{codeMathSyntax + "@1:1"}
	tree := func(source string) string { return lines("Document", "  MathDisplay {} "+source) }
	x, empty := tree(`"x"`), tree(`""`)
	checkMathErrors(t, []mathErrCase{
		{"empty", "$$$$", empty, syntax},
		{"empty with space", "$$ $$", empty, syntax},
		{"empty on two lines", "$$\n$$", empty, syntax},
		{"empty in item", "- $$ $$", lines("Document", "  List bullet", "    ListItem", `      MathDisplay {} ""`),
			[]string{codeMathSyntax + "@1:3"}},

		{"single dollar", "$$ a $ b $$", tree(`"a $ b"`), syntax},
		{"inline math inside", "$$ a $b$ c $$", tree(`"a $b$ c"`), syntax},
		{"single dollar on its own line", "$$\na\n$\nb\n$$", tree(`"a\n$\nb"`), syntax},
		{"single dollar after an escaped one", `$$ a \$$ b $$`, tree(`"a \\$$ b"`), syntax},
		{"three dollars", "$$$ x $$$", "", syntax},

		{"text after", "$$ x $$ text", x, syntax},
		{"punctuation after", "$$ x $$.", x, syntax},
		{"text after closing line", "$$\nx\n$$ text", x, syntax},
		{"second formula after", "$$ x $$ $$ y $$", x, syntax},
		{"malformed set", "$$ x $$ {#eq:a word}", x, syntax},
		{"empty set", "$$ x $$ {}", x, syntax},
		{"directive", "$$ x $$ {toc}", x, syntax},
		{"dash before hash", "$$ x $$ {-#eq:a}", x, syntax},
		// Whether the first set still attaches is not defined.
		{"second set", "$$ x $$ {#eq:a} {.b}", "", syntax},
		{"text after set", "$$ x $$ {#eq:a} text", "", syntax},

		{"content after is parsed", "$$ x $$ text\nq", lines("Document",
			`  MathDisplay {} "x"`, "  Paragraph", `    Text "q"`), syntax},
		{"several faults, one error", "$$ a $ b $ c $$ text", tree(`"a $ b $ c"`), syntax},
		{"one error per formula", "$$ $$\n\n$$ x $$ text\n", lines("Document",
			`  MathDisplay {} ""`, `  MathDisplay {} "x"`), []string{codeMathSyntax + "@1:1", codeMathSyntax + "@3:1"}},
		{"label error as well", "$$ $$ {#bad}", "", []string{ir.CodeLabelSyntax + "@1:1", codeMathSyntax + "@1:1"}},
	})

	// These break two rules. The docs do not rank them, so only the number
	// and the position of the errors are checked.
	for _, src := range []string{"$$", "$$ a $ b"} {
		t.Run("unclosed and invalid "+src, func(t *testing.T) {
			_, _, errs := parseLabels(t, src, "t.md")
			if len(errs) != 1 || errs[0].Line != 1 || errs[0].Col != 1 ||
				errs[0].Code != codeMathUnclosed && errs[0].Code != codeMathSyntax {
				t.Errorf("errors = %v, want one math error at 1:1", errs)
			}
		})
	}
}

// Math nodes start at their opening delimiter.
func TestMathPositions(t *testing.T) {
	src := "ab $x$ *$y$*\n\n$$ z $$\n\n> $$\n> w\n> $$\n"
	want := lines(
		"Document @t.md:1:1",
		"  Paragraph @t.md:1:1",
		`    Text "ab " @t.md:1:1`,
		`    MathInline "x" @t.md:1:4`,
		`    Text " " @t.md:1:7`,
		"    Emphasis @t.md:1:8",
		`      MathInline "y" @t.md:1:9`,
		`  MathDisplay {} "z" @t.md:3:1`,
		"  Blockquote @t.md:5:1",
		`    MathDisplay {} "w" @t.md:5:3`,
	)
	if got := dump(mustParse(t, src, "t.md"), true); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Acceptance: `$$ x $$ {#eq:a}` registers a label; `{-}` marks unnumbered.
func TestMathDisplayAttrs(t *testing.T) {
	tests := []struct {
		name, src, attrs string
		label            string // registered label, or empty
		line, col        int    // position of the formula and its label
	}{
		{"label", "$$ x $$ {#eq:a}", "{#eq:a}", "eq:a", 1, 1},
		{"label, no space", "$$ x $${#eq:a}", "{#eq:a}", "eq:a", 1, 1},
		{"label, trailing whitespace", "$$ x $$ {#eq:a}  ", "{#eq:a}", "eq:a", 1, 1},
		{"label on closing line", "p\n\n$$\nx\n$$ {#eq:a}\n", "{#eq:a}", "eq:a", 3, 1},
		{"label in blockquote", "> $$ x $$ {#eq:a}", "{#eq:a}", "eq:a", 1, 3},
		{"unnumbered", "$$ x $$ {-}", "{-}", "", 1, 1},
		{"unnumbered on closing line", "$$\nx\n$$ {-}", "{-}", "", 1, 1},
		{"label and unnumbered", "$$ x $$ {#eq:a -}", "{#eq:a -}", "eq:a", 1, 1},
		{"class and pair", "$$ x $$ {.c k=v}", "{.c k=v}", "", 1, 1},
		{"none", "$$ x $$", "{}", "", 1, 1},
		// The kind is checked by resolve (doc 07, Math; INV-REF-3).
		{"label of another kind", "$$ x $$ {#sec:a}", "{#sec:a}", "sec:a", 1, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")
			if len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			ds := displays(doc)
			if len(ds) != 1 {
				t.Fatalf("got %d display formulas, want 1\n%s", len(ds), dump(doc, false))
			}
			pos := ir.Pos{File: "t.md", Line: tc.line, Col: tc.col}
			if got := fmtAttrs(ds[0].Attrs); got != tc.attrs {
				t.Errorf("attrs = %s, want %s", got, tc.attrs)
			}
			if got := ds[0].Source; got != "x" {
				t.Errorf("source = %q, want %q", got, "x")
			}
			if ds[0].Pos != pos {
				t.Errorf("formula at %s, want %s", ds[0].Pos, pos)
			}
			if tc.label == "" {
				return
			}
			l, ok := labels.Lookup(tc.label)
			if !ok {
				t.Fatalf("label %q not registered", tc.label)
			}
			if l.Kind+":"+l.Name != tc.label || l.Pos != pos {
				t.Errorf("label = {%s %s %s}, want %s at %s", l.Kind, l.Name, l.Pos, tc.label, pos)
			}
		})
	}
}

// Attributes attach to display math on the same line only; inline math
// takes none, and `{-#...}` is not valid (doc 07, Math).
func TestMathAttrsNotAttached(t *testing.T) {
	tests := []struct {
		name, src string
		displays  int    // number of display formulas
		errs      string // expected "code@line:col", or empty
	}{
		{"next line", "$$ x $$\n{#eq:a}", 1, ""},
		{"after blank line", "$$ x $$\n\n{#eq:a}", 1, ""},
		{"inside the formula", "$$ x {#eq:a} $$", 1, ""},
		{"inline math", "$x$ {#eq:a}", 0, ""},
		{"dash before hash", "$$ x $$ {-#eq:a}", 1, codeMathSyntax + "@1:1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")
			if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != tc.errs {
				t.Errorf("errors = %q, want %q", got, tc.errs)
			}
			ds := displays(doc)
			if len(ds) != tc.displays {
				t.Errorf("got %d display formulas, want %d\n%s", len(ds), tc.displays, dump(doc, false))
			}
			for _, d := range ds {
				if got := fmtAttrs(d.Attrs); got != "{}" {
					t.Errorf("formula got attrs %s, want none", got)
				}
			}
			if _, ok := labels.Lookup("eq:a"); ok {
				t.Error("label eq:a was registered")
			}
		})
	}
}

// Duplicate and invalid labels on display math are reported at the formula,
// in source order together with heading labels (doc 03, Labels, INV-SRC-6).
func TestMathLabelErrors(t *testing.T) {
	tests := []struct {
		name, src string
		want      string // comma-separated code@line:col, in source order
		message   string // text that the first error must contain
	}{
		{"duplicate", "$$ x $$ {#eq:a}\n\n$$\ny\n$$ {#eq:a}\n", ir.CodeLabelDuplicate + "@3:1", "t.md:1:1"},
		{"duplicate of a heading label", "# T {#sec:a}\n\n$$ x $$ {#sec:a}\n", ir.CodeLabelDuplicate + "@3:1", "t.md:1:1"},
		{"no kind", "$$ x $$ {#energy}", ir.CodeLabelSyntax + "@1:1", "energy"},
		{"unknown kind", "$$ x $$ {#foo:a}", ir.CodeLabelSyntax + "@1:1", "foo:a"},
		{"uppercase name", "p\n\n$$ x $$ {#eq:Energy}", ir.CodeLabelSyntax + "@3:1", "eq:Energy"},
		{"collected", "$$ x $$ {#bad}\n\n# T {#worse}\n\n$$ y $$ {#eq:B}\n",
			ir.CodeLabelSyntax + "@1:1," + ir.CodeLabelSyntax + "@3:1," + ir.CodeLabelSyntax + "@5:1", "bad"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := parseLabels(t, tc.src, "t.md")
			var got []string
			for _, e := range errs {
				got = append(got, fmt.Sprintf("%s@%d:%d", e.Code, e.Line, e.Col))
				if e.Hint == "" {
					t.Errorf("error %q has no hint", e.Error())
				}
			}
			if strings.Join(got, ",") != tc.want {
				t.Fatalf("errors = %v, want %s", got, tc.want)
			}
			if !strings.Contains(errs[0].Error(), tc.message) {
				t.Errorf("error %q does not contain %q", errs[0].Error(), tc.message)
			}
		})
	}

	t.Run("duplicate across files", func(t *testing.T) {
		labels := ir.NewLabels()
		if _, err := ParseWithLabels([]byte("$$ x $$ {#eq:a}\n"), "a.md", labels); err != nil {
			t.Fatalf("a.md: %v", err)
		}
		_, err := ParseWithLabels([]byte("p\n\n$$ y $$ {#eq:a}\n"), "b.md", labels)
		errs := srcErrors(t, err)
		if got, want := strings.Join(divErrors(t, errs, "b.md"), ","), ir.CodeLabelDuplicate+"@3:1"; got != want {
			t.Fatalf("errors = %s, want %s", got, want)
		}
		if !strings.Contains(errs[0].Error(), "a.md:1:1") {
			t.Errorf("error %q does not name the first definition", errs[0].Error())
		}
	})
}
