package md

import (
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 017: figures (doc 03, Figures).

// Acceptance: a figure line parses into a Figure with caption and attributes.
func TestFigure(t *testing.T) {
	plain := docOf(node(`Figure "p" {}`, caption("a")))
	checkDivs(t, []divCase{
		{"doc 03 example", "![Caption](path){#fig:name width=60%}",
			docOf(node(`Figure "path" {#fig:name width=60%}`, caption("Caption")))},
		{"no attributes", "![a](p)", plain},
		{"trailing whitespace", "![a](p) \t\n", plain},
		{"CRLF", "![a](p)\r\nq\r\n", docOf(node(`Figure "p" {}`, caption("a")), pText("q"))},
		{"space before the set", "![a](p) \t{-} ", docOf(node(`Figure "p" {-}`, caption("a")))},
		{"all items", "![a](p){- width=5cm #sch:x}", docOf(node(`Figure "p" {#sch:x width=5cm -}`, caption("a")))},
		{"empty caption", "![](p)", docOf(node(`Figure "p" {}`))},
		{"empty caption, set", "![](p){#fig:a}", docOf(node(`Figure "p" {#fig:a}`))},

		{"inline content", "![a *b* $x$ `c`](p)", docOf(node(`Figure "p" {}`, node("Caption",
			txt("a "), node("Emphasis", txt("b")), txt(" "), node(`MathInline "x"`), txt(" "), node(`Code "c"`))))},
		{"citation and reference", "![[@k] {@eq:x}](p)", docOf(node(`Figure "p" {}`, node("Caption",
			node(`Citation ["k"]`), txt(" "), node(`Ref "eq:x"`))))},
		{"balanced brackets", "![a [b [c]] d](p)", docOf(node(`Figure "p" {}`, caption("a [b [c]] d")))},
		{"link in caption", "![a [t](u) b](p)", docOf(node(`Figure "p" {}`, caption("a [t](u) b")))},
		{"escaped brackets", `![a \] \[ b](p)`, docOf(node(`Figure "p" {}`, caption("a ] [ b")))},
		{"bracket in code", "![a `]` b](p)", docOf(node(`Figure "p" {}`,
			node("Caption", txt("a "), node(`Code "]"`), txt(" b"))))},
		{"bracket in math", "![a $]$ b](p)", docOf(node(`Figure "p" {}`,
			node("Caption", txt("a "), node(`MathInline "]"`), txt(" b"))))},
		{"attribute set in caption is text", "![a {-}](p)", docOf(node(`Figure "p" {}`, caption("a {-}")))},

		{"path with spaces", "![a](my plots/a b.png)", docOf(node(`Figure "my plots/a b.png" {}`, caption("a")))},
		{"path trimmed", "![a]( \tp )", plain},
		{"balanced parentheses", "![a](a(1)(b(2)).png)", docOf(node(`Figure "a(1)(b(2)).png" {}`, caption("a")))},
		{"path verbatim", "![a](a_b_*c*&amp;`$[]{x}.png)", docOf(node("Figure \"a_b_*c*&amp;`$[]{x}.png\" {}", caption("a")))},
		{"non-ASCII", "![план](чертежи/план.png)", docOf(node(`Figure "чертежи/план.png" {}`, caption("план")))},
	})

	for _, w := range []string{"1pt", "80mm", "12.5cm", "3in", "0.5%", "100%"} {
		t.Run("width "+w, func(t *testing.T) {
			got := dumpDivs(mustParse(t, "![a](p){width="+w+"}", "t.md"), false)
			if want := docOf(node(`Figure "p" {width=`+w+`}`, caption("a"))); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// Figures stand in any container, need no blank line and are never lazy
// continuation lines.
func TestFigureBlock(t *testing.T) {
	fig := node(`Figure "p" {}`, caption("a"))
	checkDivs(t, []divCase{
		{"interrupts paragraph", "x\n![a](p)\ny", docOf(pText("x"), fig, pText("y"))},
		{"two lines", "![a](p)\n![a](p)", docOf(fig, fig)},
		{"no setext heading", "![a](p)\n---", docOf(fig, pText("---"))},
		{"on item marker line", "- ![a](p)", docOf(item(fig))},
		{"in item", "- x\n  ![a](p)\n  y", docOf(item(pText("x"), fig, pText("y")))},
		{"indented in item", "- x\n\n\t\t![a](p)", docOf(item(pText("x"), fig))},
		{"not lazy after item", "- x\n![a](p)", docOf(item(pText("x")), fig)},
		{"in quote", "> x\n> ![a](p)", docOf(node("Blockquote", pText("x"), fig))},
		{"not lazy after quote", "> x\n![a](p)", docOf(node("Blockquote", pText("x")), fig)},
		{"in div", "::: {.c}\n![a](p)\n:::", docOf(node("Div {.c}", fig))},
		{"item in quote", "> - ![a](p)", docOf(node("Blockquote", item(fig)))},
	})
}

// If only the part after the path is invalid, the figure stays and all of
// that part is dropped, including a valid label.
func TestFigureInvalidAfterPath(t *testing.T) {
	for _, rest := range []string{
		" text", ".", "{}", "{toc}", "{@fig:a}", "{#fig:a word}", "{#fig:a", "{#fig:a} text", "{#fig:a} {-}", "{#fig:a}{-}",
		"{#fig:a .c}", "{#fig:a height=1cm}", "{#fig:a width=5cm width=5cm}", " ![b](q)",
		"{#fig:a width=0%}", "{#fig:a width=0cm}", "{#fig:a width=-1cm}", "{#fig:a width=100.1%}",
		"{#fig:a width=60}", "{#fig:a width=2em}", "{#fig:a width=cm}", "{#fig:a width=}",
		"{#fig:a width=NaN%}", "{#fig:a width=Infcm}", "{#fig:a Width=5cm}",
	} {
		t.Run(rest, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{{"tree", "x\n\n  ![a](p)" + rest + "\ny",
				docOf(pText("x"), node(`Figure "p" {}`, caption("a")), pText("y")), at(codeFigure, "3:3")}})
			_, labels, _ := parseLabels(t, "![a](p)"+rest, "t.md")
			if _, ok := labels.Lookup("fig:a"); ok {
				t.Error("a dropped attribute set registered its label")
			}
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"no label error for a dropped set", "![a](p){#bad .c}", "", at(codeFigure, "1:1")},
		{"caption is still read", "![[@]](p) x", "", []string{codeCitation + "@1:3", codeFigure + "@1:1"}},
	})
}

// A figure line that cannot be read stays as literal text with one error;
// nothing inside it is read or reported.
func TestFigureUnreadable(t *testing.T) {
	for _, src := range []string{
		"![", "![a", "![a]", "![a] text", "![a] (p)", "![a][p]", "![a [b](p)",
		"![a](", "![a](p", "![a](a(b)", "![a]()", "![a](  )", "![a](){#fig:a}",
		`![a](p "title")`, "![a](<p>)", "![a](a>b)", `![a](a\b)`,
		"![*b* `c` $x$ [@] [@k] {@bad} {@eq:x} [^A]", "![a ![b",
	} {
		t.Run(src, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{{"tree", src, docOf(pText(src)), at(codeFigure, "1:1")}})
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"in item", "- x\n  ![a", docOf(item(pText("x"), pText("![a"))), at(codeFigure, "2:3")},
		{"a paragraph of its own", "x\n![a\ny\nz", docOf(pText("x"), pText("![a"), pText("y\nz")), at(codeFigure, "2:1")},
		{"every line", "![a\n![b", docOf(pText("![a"), pText("![b")), []string{codeFigure + "@1:1", codeFigure + "@2:1"}},
		{"own paragraph in item", "- ![a\n  y", docOf(item(pText("![a"), pText("y"))), at(codeFigure, "1:3")},
		{"reference inside is not read", "![a[^1]\n\n[^1]: n", docOf(pText("![a[^1]")),
			[]string{codeFigure + "@1:1", codeFootnote + "@3:1"}},
	})
}

// An image in running text is an error at its `!`. The marker stays as
// text and reading continues after it.
func TestFigureInRunningText(t *testing.T) {
	tab := func(cell string) []string { return node("Table {}", row(cell)) }
	checkMathErrors(t, []mathErrCase{
		{"in text", "see ![a](p) now", docOf(pText("see ![a](p) now")), at(codeFigure, "1:5")},
		{"not closed", "see ![ now", docOf(pText("see ![ now")), at(codeFigure, "1:5")},
		{"reading continues", "x ![*a*](p)", docOf(pOf(txt("x !["), node("Emphasis", txt("a")), txt("](p)"))), at(codeFigure, "1:3")},
		{"every line is reported", "x ![a](p)\ny ![b](q)", docOf(pText("x ![a](p)\ny ![b](q)")),
			[]string{codeFigure + "@1:3", codeFigure + "@2:3"}},
		{"every one on a line", "x ![a](p) ![b](q)", docOf(pText("x ![a](p) ![b](q)")),
			[]string{codeFigure + "@1:11", codeFigure + "@1:3"}},
		{"in emphasis", "*![a](p)*", docOf(pOf(node("Emphasis", txt("![a](p)")))), at(codeFigure, "1:2")},
		{"after an escaped backslash", `\\![a](p)`, docOf(pText(`\![a](p)`)), at(codeFigure, "1:3")},
		{"in heading", "# ![a](p)", docOf(node("Heading level=1", txt("![a](p)"))), at(codeFigure, "1:3")},
		{"in table cell", "| ![a](p) |\n|---|", docOf(tab("![a](p)")), at(codeFigure, "1:3")},
		{"in table caption", "| h |\n|---|\n\n: c ![a](p)", docOf(node("Table {}", row("h"), caption("c ![a](p)"))), at(codeFigure, "4:5")},
		{"in figure caption", "![x ![a](q) y](p)", docOf(node(`Figure "p" {}`, caption("x ![a](q) y"))), at(codeFigure, "1:5")},
		{"two in a figure caption", "![![a](q) ![b](r)](p)", docOf(node(`Figure "p" {}`, caption("![a](q) ![b](r)"))),
			[]string{codeFigure + "@1:11", codeFigure + "@1:3"}},
		{"in a caption, label of the figure kept", "![x ![a](q)](p){#fig:a}", docOf(node(`Figure "p" {#fig:a}`, caption("x ![a](q)"))), at(codeFigure, "1:5")},
		{"in a caption, text after the path", "![a ![b](c)](d) x", docOf(node(`Figure "d" {}`, caption("a ![b](c)"))),
			[]string{codeFigure + "@1:1", codeFigure + "@1:5"}},
		{"in footnote", "x[^1]\n\n[^1]: n ![a](p)", docOf(pOf(txt("x"), node(`Footnote "1"`, txt("n ![a](p)")))), at(codeFigure, "3:9")},
	})
}

// A backslash makes the marker literal, and `!` before a footnote or a
// citation is text.
func TestFigureLiteral(t *testing.T) {
	checkDivs(t, []divCase{
		{"escaped at line start", `\![a](p)`, docOf(pText("![a](p)"))},
		{"escaped in text", `x \![a](p)`, docOf(pText("x ![a](p)"))},
		{"escaped bracket", `x !\[a](p)`, docOf(pText("x ![a](p)"))},
		{"in code", "x `![a](p)`", docOf(pOf(txt("x "), node(`Code "![a](p)"`)))},
		{"in math", "x $![a]$", docOf(pOf(txt("x "), node(`MathInline "![a]"`)))},
		{"exclamation mark", "x! [a](p)", docOf(pText("x! [a](p)"))},
	})
	if fs := nodesOf[*ir.Figure](mustParse(t, "![a](p)", "t.md")); len(fs) != 1 {
		t.Errorf("control: got %d figures, want 1", len(fs))
	}
}
