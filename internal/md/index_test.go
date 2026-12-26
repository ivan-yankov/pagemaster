package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 032: index terms (doc 03, Index terms, Attributes and INV-SRC-9).

const (
	codeIndex = "E-SRC-INDEX"
	indexHint = `write [term]{.idx} with plain or emphasized text, or a backslash before the "[" for literal text`
)

// term is an index term; termT is one of plain text.
func term(in ...[]string) []string { return node("IndexTerm", in...) }
func termT(s string) []string      { return term(txt(s)) }

func h1(in ...[]string) []string { return node("Heading level=1", in...) }

// checkTerms is checkMathErrors that also checks the hint of every E-SRC-INDEX.
func checkTerms(t *testing.T, tests []mathErrCase) {
	t.Helper()
	checkMathErrors(t, tests)
	for _, tc := range tests {
		if !strings.Contains(strings.Join(tc.want, ","), codeIndex) {
			continue
		}
		t.Run(tc.name+", hint", func(t *testing.T) {
			_, _, errs := parseLabels(t, tc.src, "t.md")
			found := false
			for _, e := range errs {
				if e.Code != codeIndex {
					continue
				}
				found = true
				if e.Hint != indexHint {
					t.Errorf("source: %q\nhint = %q, want %q", tc.src, e.Hint, indexHint)
				}
			}
			if !found {
				t.Errorf("source: %q\nthere is no %s", tc.src, codeIndex)
			}
		})
	}
}

// A term may stand wherever inline content may, and takes no error.
func TestIndexTermPlaces(t *testing.T) {
	a := termT("a")
	checkDivs(t, []divCase{
		{"alone", "[a]{.idx}", docOf(pOf(a))},
		{"in text", "x [a b]{.idx}, y", docOf(pOf(txt("x "), termT("a b"), txt(", y")))},
		{"inside a word", "x[a]{.idx}y", docOf(pOf(txt("x"), a, txt("y")))},
		{"next to each other", "[a]{.idx}[b]{.idx}", docOf(pOf(a, termT("b")))},
		{"non-ASCII", "[матрица]{.idx}", docOf(pOf(termT("матрица")))},
		{"whitespace in the set", "[a]{ \t.idx }", docOf(pOf(a))},

		{"start of a heading", "# [a]{.idx} b", docOf(h1(a, txt(" b")))},
		{"end of a heading", "# A [t]{.idx}", docOf(h1(txt("A "), termT("t")))},
		{"list item", "- [a]{.idx}", docOf(item(pOf(a)))},
		{"quote", "> [a]{.idx}", docOf(node("Blockquote", pOf(a)))},
		{"div", "::: {.x}\n[a]{.idx}\n:::", docOf(node("Div {.x}", pOf(a)))},
		{"figure caption", "![x [a]{.idx}](p)", docOf(node(`Figure "p" {}`, node("Caption", txt("x "), a)))},
		{"figure caption with a set", "![[a]{.idx}](p){#fig:x}", docOf(node(`Figure "p" {#fig:x}`, node("Caption", a)))},
		{"header cell", "| [a]{.idx} | b |\n|---|---|", docOf(node("Table {}", rowOf(a, txt("b"))))},
		{"body cell", "| h |\n|---|\n| x [a]{.idx} |", docOf(node("Table {}", row("h"), rowOf(joinNodes(txt("x "), a))))},
		{"table caption", "| h |\n|---|\n\n: x [a]{.idx}", docOf(node("Table {}", row("h"), node("Caption", txt("x "), a)))},
		{"table caption with a set", "| h |\n|---|\n\n: [a]{.idx} {#tbl:x}", docOf(node("Table {#tbl:x}", row("h"), node("Caption", a)))},
		{"footnote", "x[^1]\n\n[^1]: n [a]{.idx}", docOf(pOf(txt("x"), node(`Footnote "1"`, txt("n "), a)))},

		{"line break in a term", "x [a\nb]{.idx}", docOf(pOf(txt("x "), termT("a\nb")))},
		{"line break in a quote", "> [a\n> b]{.idx}", docOf(node("Blockquote", pOf(termT("a\nb"))))},
		{"line break in an item", "- [a\n  b]{.idx}", docOf(item(pOf(termT("a\nb"))))},
	})
}

// A term starts at its `[`; columns count bytes.
func TestIndexTermPositions(t *testing.T) {
	src := "ж [a *b*]{.idx}\n\n# A [t]{.idx}\n"
	want := lines(
		"Document @t.md:1:1",
		"  Paragraph @t.md:1:1",
		`    Text "ж " @t.md:1:1`,
		"    IndexTerm @t.md:1:4",
		`      Text "a " @t.md:1:5`,
		"      Emphasis @t.md:1:7",
		`        Text "b" @t.md:1:8`,
		"  Heading level=1 @t.md:3:1",
		`    Text "A " @t.md:3:3`,
		"    IndexTerm @t.md:3:5",
		`      Text "t" @t.md:3:6`,
	)
	if got := dump(mustParse(t, src, "t.md"), true); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Emphasis may stand inside and around a term.
func TestIndexTermEmphasis(t *testing.T) {
	checkDivs(t, []divCase{
		{"inside", "[a *b* __c__]{.idx}", docOf(pOf(term(txt("a "), italic(txt("b")), txt(" "), underlined(txt("c")))))},
		{"all of the term", "[**a**]{.idx}", docOf(pOf(term(bold(txt("a")))))},
		{"nested", "[**a _b_**]{.idx}", docOf(pOf(term(bold(txt("a "), italic(txt("b"))))))},
		{"around", "*[a]{.idx}*", docOf(pOf(italic(termT("a"))))},
		{"around, with text", "**x [a]{.idx} y**", docOf(pOf(bold(txt("x "), termT("a"), txt(" y"))))},
		{"inside and around", "_x [**a**]{.idx}_", docOf(pOf(italic(txt("x "), term(bold(txt("a"))))))},
		{"escaped marker", `[a\*]{.idx}`, docOf(pOf(termT("a*")))},
	})
	// A term is a block of its own for emphasis markers, and these errors are reported
	// separately: the term stays valid.
	checkEmphasis(t, []emphasisCase{
		{"no partner in the term", "[a *b]{.idx}", docOf(pOf(termT("a *b"))), one("1:4", "*")},
		{"partner before the term", "*a [b*]{.idx}", docOf(pOf(txt("*a "), termT("b*"))), []noPartner{{"1:1", "*"}, {"1:6", "*"}}},
		{"partner after the term", "[*a]{.idx} b*", docOf(pOf(termT("*a"), txt(" b*"))), []noPartner{{"1:2", "*"}, {"1:13", "*"}}},
	})
}

// Balanced brackets belong to the term. Escaped ones, and those in code and math, do
// not count.
func TestIndexTermBrackets(t *testing.T) {
	checkDivs(t, []divCase{
		{"balanced", "[a [b [c]] d]{.idx}", docOf(pOf(termT("a [b [c]] d")))},
		{"link in the term", "[a [b](c)]{.idx}", docOf(pOf(termT("a [b](c)")))},
		{"escaped closing bracket", `[a \] b]{.idx}`, docOf(pOf(termT("a ] b")))},
		{"escaped opening bracket", `[a \[ b]{.idx}`, docOf(pOf(termT("a [ b")))},
		{"open bracket before", "[x [a]{.idx}", docOf(pOf(txt("[x "), termT("a")))},
		{"in brackets", "[x [a]{.idx}]", docOf(pOf(txt("[x "), termT("a"), txt("]")))},
		{"literal backtick", "[a ` b]{.idx}", docOf(pOf(termT("a ` b")))},
		{"end in code", "[a `]{.idx}`", docOf(pOf(txt("[a "), node(`Code "]{.idx}"`)))},
		{"end in math", "[a $]{.idx}$", docOf(pOf(txt("[a "), node(`MathInline "]{.idx}"`)))},
	})
	// The first pair of brackets is around the code or math, which a term may not hold.
	checkTerms(t, []mathErrCase{
		{"bracket in code", "[a `]` b]{.idx}", docOf(pOf(txt("[a "), node(`Code "]"`), txt(" b]{.idx}"))), at(codeIndex, "1:1")},
		{"bracket in math", "[a $]$ b]{.idx}", docOf(pOf(txt("[a "), node(`MathInline "]"`), txt(" b]{.idx}"))), at(codeIndex, "1:1")},
	})
}

// Source that is not a term and not an error.
func TestIndexTermLiteral(t *testing.T) {
	for _, s := range []string{
		"[a]", "[a](b)", "[a][b]", "[a] {.idx}", "[a]\n{.idx}", "a]{.idx}", "[a", "{.idx}", "[a](b){.idx}",
	} {
		checkDivs(t, []divCase{{s, "x " + s, docOf(pText("x " + s))}})
	}
	checkDivs(t, []divCase{
		{"over a blank line", "[a\n\nb]{.idx}", docOf(pText("[a"), pText("b]{.idx}"))},
		{"over a block", "[a\n- b]{.idx}", docOf(pText("[a"), item(pText("b]{.idx}")))},
		{"over cells", "| [a | b]{.idx} |\n|---|---|", docOf(node("Table {}", row("[a", "b]{.idx}")))},
		{"second set", "[a]{.idx}{.idx}", docOf(pOf(termT("a"), txt("{.idx}")))},
	})
}

// The set is wrong or not closed. The error is at the `[`, and the brackets and the set
// stay as text, which is not read as content.
func TestIndexTermWrongSet(t *testing.T) {
	for _, set := range []string{
		"{}", "{ }", "{.}", "{idx}", "{.x}", "{.IDX}", "{.idx .idx}", "{.idx .x}", "{.idx -}", "{-}", "{.idx k=v}",
		"{#sec:a}", "{.idx #sec:a}", "{.idx x}", "{toc}", "{ @eq:x}",
		"{*b*}", "{_b}", "{$b$}", "{`b`}", "{[@k]}", "{[^A]}", "{x [b]{.idx}",
	} {
		checkTerms(t, []mathErrCase{{set, "x [a]" + set + " y", docOf(pText("x [a]" + set + " y")), at(codeIndex, "1:3")}})
	}
	b := termT("b")
	checkTerms(t, []mathErrCase{
		// Without a "}" on the line reading continues after the "{".
		{"not closed", "[a]{", docOf(pText("[a]{")), at(codeIndex, "1:1")},
		{"not closed, a class", "[a]{.idx", docOf(pText("[a]{.idx")), at(codeIndex, "1:1")},
		{"closed on the next line", "[a]{.idx\n}", docOf(pText("[a]{.idx\n}")), at(codeIndex, "1:1")},
		{"not closed, content", "[a]{*b*", docOf(pOf(txt("[a]{"), italic(txt("b")))), at(codeIndex, "1:1")},
		{"not closed, term on the next line", "[a]{\n[b]{.idx}", docOf(pOf(txt("[a]{\n"), b)), at(codeIndex, "1:1")},

		// The content between the brackets is read normally.
		{"content", "[*a* [@k]]{.x}", docOf(pOf(txt("["), italic(txt("a")), txt(" "), cite("k"), txt("]{.x}"))), at(codeIndex, "1:1")},
		{"term inside", "[a [b]{.idx}]{.x}", docOf(pOf(txt("[a "), b, txt("]{.x}"))), at(codeIndex, "1:1")},
		{"each is reported", "[a]{.x} [b]{.idx} [c]{}", docOf(pOf(txt("[a]{.x} "), b, txt(" [c]{}"))),
			[]string{codeIndex + "@1:1", codeIndex + "@1:19"}},
		{"over a line break", "x\ny [a\nb]{.x}", docOf(pText("x\ny [a\nb]{.x}")), at(codeIndex, "2:3")},
		{"columns are bytes", "ж [a]{.x}", docOf(pText("ж [a]{.x}")), at(codeIndex, "1:4")},

		{"in a cell", "| [a]{.x} |\n|---|", docOf(node("Table {}", row("[a]{.x}"))), at(codeIndex, "1:3")},
		{"in a figure caption", "![[a]{.x}](p){#fig:a}", docOf(node(`Figure "p" {#fig:a}`, caption("[a]{.x}"))), at(codeIndex, "1:3")},
		{"in a footnote", "x[^1]\n\n[^1]: [a]{.x}", docOf(pOf(txt("x"), node(`Footnote "1"`, txt("[a]{.x}")))), at(codeIndex, "3:7")},
		{"in emphasis", "*[a]{.x}*", docOf(pOf(italic(txt("[a]{.x}")))), at(codeIndex, "1:2")},
	})
}

// The term has no text, or content other than text and emphasis.
func TestIndexTermWrongContent(t *testing.T) {
	for _, s := range []string{"[]{.idx}", "[ ]{.idx}", "[ \t ]{.idx}", "[\n]{.idx}"} {
		checkTerms(t, []mathErrCase{{fmt.Sprintf("empty %q", s), "x " + s, "", at(codeIndex, "1:3")}})
	}
	bad := func(before string, n []string, after string) string {
		return docOf(pOf(txt("["+before), n, txt(after+"]{.idx}")))
	}
	checkTerms(t, []mathErrCase{
		{"empty stays as text", "x []{.idx} y", docOf(pText("x []{.idx} y")), at(codeIndex, "1:3")},
		{"code", "[a `b` c]{.idx}", bad("a ", node(`Code "b"`), " c"), at(codeIndex, "1:1")},
		{"math", "[$b$]{.idx}", bad("", node(`MathInline "b"`), ""), at(codeIndex, "1:1")},
		{"citation", "[a [@k]]{.idx}", bad("a ", cite("k"), ""), at(codeIndex, "1:1")},
		{"cross-reference", "[a {@eq:x}]{.idx}", bad("a ", node(`Ref "eq:x"`), ""), at(codeIndex, "1:1")},
		{"cross-reference after brackets", "[a [b]{@eq:x} c]{.idx}", bad("a [b]", node(`Ref "eq:x"`), " c"), at(codeIndex, "1:1")},
		{"footnote", "[a[^1]]{.idx}\n\n[^1]: n", bad("a", node(`Footnote "1"`, txt("n")), ""), at(codeIndex, "1:1")},
		{"another term", "[a [b]{.idx}]{.idx}", bad("a ", termT("b"), ""), at(codeIndex, "1:1")},
		{"in emphasis", "[*`b`*]{.idx}", bad("", italic(node(`Code "b"`)), ""), at(codeIndex, "1:1")},
		{"several, one error", "[`b` $c$ [@k]]{.idx}", "", at(codeIndex, "1:1")},
		{"with an error in the content", "[`b` *c]{.idx}", "", []string{codeEmphasis + "@1:6", codeIndex + "@1:1"}},
	})
}

// At most one error per term, the first of: wrong set, empty term, content that is not
// allowed. The order shows in the message, which is not the same for each of them.
func TestIndexTermErrorPriority(t *testing.T) {
	message := func(src string) string {
		_, _, errs := parseLabels(t, src, "t.md")
		if len(errs) != 1 || errs[0].Code != codeIndex || errs[0].Line != 1 || errs[0].Col != 1 {
			t.Fatalf("%q: errors = %v, want one %s at 1:1", src, errs, codeIndex)
		}
		return errs[0].Message
	}
	empty, content := message("[]{.idx}"), message("[`a`]{.idx}")
	if empty == content {
		t.Errorf("an empty term and a term with code have the same message %q", empty)
	}
	for _, set := range []string{"{.x}", "{}", "{"} {
		for _, src := range []string{"[]", "[`a`]"} {
			if m := message(src + set); m == empty || m == content {
				t.Errorf("%q: message = %q, want one about the set", src+set, m)
			}
		}
	}
}

// A set after the `]` of a term is that of the term, never of the heading or caption.
// The set of a heading needs a space before it there, but not after a citation or a
// footnote reference, valid or not.
func TestIndexTermAndLabels(t *testing.T) {
	const tab = "| h |\n|---|\n\n"
	n := node(`Footnote "1"`, txt("n"))
	for _, tc := range []struct {
		mathErrCase
		attrs string // of the heading or table
	}{
		{mathErrCase{"term at the end", "# A [t]{.idx}", docOf(h1(txt("A "), termT("t"))), nil}, "{}"},
		{mathErrCase{"term and set", "# A [t]{.idx} {#sec:a}", docOf(h1(txt("A "), termT("t"))), nil}, "{#sec:a}"},
		{mathErrCase{"term and set without a space", "# A [t]{.idx}{#sec:a}", docOf(h1(txt("A "), termT("t"))), nil}, "{#sec:a}"},
		{mathErrCase{"term and dash", "# [t]{.idx} {-}", docOf(h1(termT("t"))), nil}, "{-}"},
		{mathErrCase{"brackets and set", "# T [x] {#sec:a}", docOf(h1(txt("T [x]"))), nil}, "{#sec:a}"},
		{mathErrCase{"brackets and set without a space", "# T [x]{#sec:a}", docOf(h1(txt("T [x]{#sec:a}"))), at(codeIndex, "1:5")}, "{}"},
		{mathErrCase{"brackets and dash without a space", "# T [x]{-}", docOf(h1(txt("T [x]{-}"))), at(codeIndex, "1:5")}, "{}"},
		{mathErrCase{"content that is not allowed", "# T [`x`]{.idx}", docOf(h1(txt("T ["), node(`Code "x"`), txt("]{.idx}"))), at(codeIndex, "1:5")}, "{}"},
		{mathErrCase{"no bracket before", "# T x]{#sec:a}", docOf(h1(txt("T x]"))), nil}, "{#sec:a}"},

		{mathErrCase{"citation", "# T [@key]{#sec:a}", docOf(h1(txt("T "), cite("key"))), nil}, "{#sec:a}"},
		{mathErrCase{"footnote", "# T [^1]{#sec:a}\n\n[^1]: n", docOf(h1(txt("T "), n)), nil}, "{#sec:a}"},
		{mathErrCase{"invalid citation", "# T [@]{#sec:a}", docOf(h1(txt("T [@]"))), at(codeCitation, "1:5")}, "{#sec:a}"},
		{mathErrCase{"invalid footnote", "# T [^A]{#sec:a}", docOf(h1(txt("T [^A]"))), at(codeFootnote, "1:5")}, "{#sec:a}"},
		{mathErrCase{"image", "# T ![x]{#sec:a}", docOf(h1(txt("T ![x]"))), at(codeFigure, "1:5")}, "{#sec:a}"},
		{mathErrCase{"cross-reference", "# T [x]{@sec:b}", docOf(h1(txt("T [x]"), node(`Ref "sec:b"`))), nil}, "{}"},

		{mathErrCase{"caption, brackets and set", tab + ": c [x]{#tbl:a}", docOf(node("Table {}", row("h"), caption("c [x]{#tbl:a}"))), at(codeIndex, "4:5")}, "{}"},
		{mathErrCase{"caption, term and set", tab + ": c [x]{.idx} {#tbl:a}", docOf(node("Table {#tbl:a}", row("h"), node("Caption", txt("c "), termT("x")))), nil}, "{#tbl:a}"},
		{mathErrCase{"caption, citation", tab + ": c [@k]{#tbl:a}", docOf(node("Table {#tbl:a}", row("h"), node("Caption", txt("c "), cite("k")))), nil}, "{#tbl:a}"},
	} {
		checkTerms(t, []mathErrCase{tc.mathErrCase})
		t.Run(tc.name+", set", func(t *testing.T) {
			doc, labels, _ := parseLabels(t, tc.src, "t.md")
			var attrs ir.Attrs
			switch b := firstBlock(doc).(type) {
			case *ir.Heading:
				attrs = b.Attrs
			case *ir.Table:
				attrs = b.Attrs
			}
			if got := fmtAttrs(attrs); got != tc.attrs {
				t.Errorf("source: %q\nset = %s, want %s", tc.src, got, tc.attrs)
			}
			for _, l := range []string{"sec:a", "tbl:a"} {
				if _, ok := labels.Lookup(l); ok != strings.Contains(tc.attrs, l) {
					t.Errorf("source: %q\nlabel %s is registered: %t", tc.src, l, ok)
				}
			}
		})
	}
}

// CRLF line ends change nothing.
func TestIndexTermCRLF(t *testing.T) {
	checkCRLF(t, []mathErrCase{
		{"term over a line break", "[a\nb]{.idx}\nc", docOf(pOf(termT("a\nb"), txt("\nc"))), nil},
		{"set not closed on its line", "[a]{.idx\n}", docOf(pText("[a]{.idx\n}")), at(codeIndex, "1:1")},
	})
}

// INV-SRC-9 for `]{`: a term, the error E-SRC-INDEX, or one of the exceptions; never
// silent text.
func TestINV_SRC_9_IndexTerm(t *testing.T) {
	for _, c := range []struct{ before, after, pos string }{
		{"", "", "1:1"}, {"x ", " y", "1:3"}, {"# x ", "", "1:5"}, {"x\ny ", "", "2:3"}, {"- x ", "", "1:5"}, {"**x ", "**", "1:5"},
	} {
		t.Run(fmt.Sprintf("%q", c.before), func(t *testing.T) {
			src := c.before + "[a]{.idx}" + c.after
			doc, _, errs := parseLabels(t, src, "t.md")
			if len(errs) != 0 || len(nodesOf[*ir.IndexTerm](doc)) != 1 {
				t.Errorf("%q: errors = %v, want a term, tree:\n%s", src, errs, dumpDivs(doc, false))
			}
			src = c.before + "[a]{.x}" + c.after
			_, _, errs = parseLabels(t, src, "t.md")
			if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != codeIndex+"@"+c.pos {
				t.Errorf("%q: errors = %q, want %s@%s", src, got, codeIndex, c.pos)
			}
		})
	}

	// A backslash before the "[", the "]" or the "{" makes it literal.
	for _, set := range []string{"{.idx}", "{.x}", "{"} {
		checkDivs(t, []divCase{
			{"escaped [ " + set, `x \[a]` + set + " y", docOf(pText("x [a]" + set + " y"))},
			{"escaped ] " + set, `x [a\]` + set + " y", docOf(pText("x [a]" + set + " y"))},
			{"escaped { " + set, `x [a]\` + set + " y", docOf(pText("x [a]" + set + " y"))},
		})
	}

	// It is content in code and math.
	for _, s := range []string{"[a]{.idx}", "[a]{.x}", "[a]{"} {
		q := fmt.Sprintf("%q", s)
		checkDivs(t, []divCase{
			{"code block " + s, "```\n" + s + "\n```", docOf(node(`CodeBlock lang="" text=` + strings.TrimSuffix(q, `"`) + `\n"`))},
			{"display math " + s, "$$\n" + s + "\n$$", docOf(node("MathDisplay {} " + q))},
			{"inline code " + s, "x `" + s + "`", docOf(pOf(txt("x "), node("Code "+q)))},
			{"inline math " + s, "x $" + s + "$", docOf(pOf(txt("x "), node("MathInline "+q)))},
		})
	}

	// `{@` after a `]` is a cross-reference, whatever the bracket belongs to.
	ref := node(`Ref "eq:x"`)
	checkMathErrors(t, []mathErrCase{
		{"reference after brackets", "[a]{@eq:x}", docOf(pOf(txt("[a]"), ref)), nil},
		{"reference after a citation", "[@k]{@eq:x}", docOf(pOf(cite("k"), ref)), nil},
		{"reference after a footnote", "x[^1]{@eq:x}\n\n[^1]: n", docOf(pOf(txt("x"), node(`Footnote "1"`, txt("n")), ref)), nil},
		{"reference after an image", "x ![a]{@eq:x}", docOf(pOf(txt("x ![a]"), ref)), at(codeFigure, "1:3")},
		{"invalid reference after brackets", "[a]{@bad}", docOf(pText("[a]{@bad}")), at(ir.CodeLabelSyntax, "1:4")},
	})

	// The "[" of another marker does not open a term, whether it is valid or not, and a
	// set after its "]" is literal text.
	checkMathErrors(t, []mathErrCase{
		{"set after a citation", "[@k]{.idx}", docOf(pOf(cite("k"), txt("{.idx}"))), nil},
		{"wrong set after a citation", "[@k]{.x}", docOf(pOf(cite("k"), txt("{.x}"))), nil},
		{"set after a footnote", "x[^1]{.idx}\n\n[^1]: n", docOf(pOf(txt("x"), node(`Footnote "1"`, txt("n")), txt("{.idx}"))), nil},
		{"set after an invalid citation", "[@]{.idx}", docOf(pText("[@]{.idx}")), at(codeCitation, "1:1")},
		{"set after an invalid footnote", "x [^A]{.idx}", docOf(pText("x [^A]{.idx}")), at(codeFootnote, "1:3")},
		{"set after an image", "x ![a]{.idx}", docOf(pText("x ![a]{.idx}")), at(codeFigure, "1:3")},
		{"set after an image at line start", "![a]{.idx}", docOf(pText("![a]{.idx}")), at(codeFigure, "1:1")},
		{"image in a term", "[a ![b] c]{.idx}", docOf(pOf(termT("a ![b] c"))), at(codeFigure, "1:4")},
		{"escaped image", `x !\[a]{.idx}`, docOf(pText("x ![a]{.idx}")), nil},
		{"escaped exclamation mark", `x \![a]{.idx}`, docOf(pOf(txt("x !"), termT("a"))), nil},
	})
}
