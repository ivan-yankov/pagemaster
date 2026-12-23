package md

import (
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 017: footnotes (doc 03, Footnotes). All faults share one
// code, so the cases tell them apart by position and by what stays in the IR.

// fn is a footnote node with its content.
func fn(id string, inlines ...[]string) []string {
	return node(`Footnote "`+id+`"`, inlines...)
}

// Acceptance: `text[^id]` with `[^id]: note` gives a Footnote holding the
// inline content of its definition.
func TestFootnote(t *testing.T) {
	x := docOf(pOf(txt("x"), fn("1", txt("n"))))
	checkDivs(t, []divCase{
		{"after the reference", "x[^1]\n\n[^1]: n", x},
		{"before the reference", "[^1]: n\n\nx[^1]", x},
		{"no blank line", "x[^1]\n[^1]: n", x},
		{"no space after the colon", "x[^1]\n\n[^1]:n", x},
		{"whitespace", "x[^1]\n\n[^1]: \t n  \n", x},
		{"CRLF", "x[^1]\r\n\r\n[^1]: n\r\n", x},
		{"id characters", "x[^a-b_2] y\n\n[^a-b_2]: n", docOf(pOf(txt("x"), fn("a-b_2", txt("n")), txt(" y")))},
		{"inline content", "x[^1]\n\n[^1]: *a* $x$ `c` [@k] {@eq:e}", docOf(pOf(txt("x"), fn("1",
			node("Emphasis", txt("a")), txt(" "), node(`MathInline "x"`), txt(" "), node(`Code "c"`), txt(" "),
			node(`Citation ["k"]`), txt(" "), node(`Ref "eq:e"`))))},
		{"several, in any order", "x[^a] y[^b]\n\n[^b]: m\n[^a]: n", docOf(pOf(txt("x"), fn("a", txt("n")), txt(" y"), fn("b", txt("m"))))},
		{"adjacent references", "x[^a][^b]\n\n[^a]: n\n\n[^b]: m", docOf(pOf(txt("x"), fn("a", txt("n")), fn("b", txt("m"))))},

		// A definition is one paragraph.
		{"continues", "x[^1]\n\n[^1]: a\nb\n    c", docOf(pOf(txt("x"), fn("1", txt("a\nb\nc"))))},
		{"math over lines", "x[^1]\n\n[^1]: $a\n+ b$", docOf(pOf(txt("x"), fn("1", txt("$a"))), node("List bullet", node("ListItem", pText("b$"))))},
		{"math over text lines", "x[^1]\n\n[^1]: $a\nb$", docOf(pOf(txt("x"), fn("1", node(`MathInline "a\nb"`))))},
		{"ends at a blank line", "x[^1]\n\n[^1]: a\n\n    b", docOf(pOf(txt("x"), fn("1", txt("a"))), pText("b"))},
		{"ends at a heading", "x[^1]\n\n[^1]: a\n# H", docOf(pOf(txt("x"), fn("1", txt("a"))), node("Heading level=1", txt("H")))},
		{"ends at a list", "x[^1]\n\n[^1]: a\n- b", docOf(pOf(txt("x"), fn("1", txt("a"))), item(pText("b")))},
		{"ends at a figure", "x[^1]\n\n[^1]: a\n![](p)", docOf(pOf(txt("x"), fn("1", txt("a"))), node(`Figure "p" {}`))},
		{"not lazy after an item", "- x[^1]\n[^1]: n", docOf(item(pOf(txt("x"), fn("1", txt("n")))))},
		{"not lazy after a quote", "> x[^1]\n[^1]: n", docOf(node("Blockquote", pOf(txt("x"), fn("1", txt("n")))))},

		// References are inline elements of every block with text.
		{"in heading", "# H[^1] {#sec:a}\n\n[^1]: n", docOf(node("Heading level=1", txt("H"), fn("1", txt("n"))))},
		{"in emphasis", "*x[^1]*\n\n[^1]: n", docOf(pOf(node("Emphasis", txt("x"), fn("1", txt("n")))))},
		{"in table and caption", "| x[^a] |\n|---|\n\n: c[^b]\n\n[^a]: n\n[^b]: m", docOf(node("Table {}",
			rowOf(joinNodes(txt("x"), fn("a", txt("n")))), node("Caption", txt("c"), fn("b", txt("m")))))},
		{"in figure caption", "![c[^1]](p)\n\n[^1]: n", docOf(node(`Figure "p" {}`, node("Caption", txt("c"), fn("1", txt("n")))))},
		{"in div", "::: {.a}\nx[^1]\n:::\n\n[^1]: n", docOf(node("Div {.a}", pOf(txt("x"), fn("1", txt("n")))))},

		{"colon in running text", "x [^1]: y\n\n[^1]: n", docOf(pOf(txt("x "), fn("1", txt("n")), txt(": y")))},
		{"escaped definition", `\[^1]: n`, docOf(pText("[^1]: n"))},
		{"escaped reference", `x\[^1]`, docOf(pText("x[^1]"))},
		{"caret without bracket", "x^1]", docOf(pText("x^1]"))},
	})
}

// INV-SRC-4: a definition leaves no block, so it does not separate lists.
func TestINV_SRC_4_Footnote(t *testing.T) {
	checkDivs(t, []divCase{
		{"between bullets", "- a[^1]\n\n[^1]: n\n\n- b", docOf(node("List bullet",
			node("ListItem", pOf(txt("a"), fn("1", txt("n")))), node("ListItem", pText("b"))))},
		{"between ordered lists", "3. a[^1]\n[^1]: n\n1) b", docOf(node("List ordered start=3",
			node("ListItem", pOf(txt("a"), fn("1", txt("n")))), node("ListItem", pText("b"))))},
	})
}

// Ids are local to a content file.
func TestFootnoteFiles(t *testing.T) {
	labels := ir.NewLabels()
	for _, name := range []string{"a.md", "b.md"} {
		doc, err := ParseWithLabels([]byte("x[^1]\n\n[^1]: "+name+"\n"), name, labels)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if got, want := dump(doc, false), docOf(pOf(txt("x"), fn("1", txt(name)))); got != want {
			t.Errorf("%s: got:\n%s\nwant:\n%s", name, got, want)
		}
	}
	_, err := ParseWithLabels([]byte("y[^1]\n"), "c.md", labels)
	if got := strings.Join(divErrors(t, srcErrors(t, err), "c.md"), ","); got != codeFootnote+"@1:2" {
		t.Errorf("errors = %q, want an undefined footnote at 1:2", got)
	}
}

// Ids match [a-z0-9_-]+. A faulty definition leaves no block; a faulty
// reference stays as text and reading continues after its `[^`.
func TestFootnoteInvalidID(t *testing.T) {
	for _, id := range []string{"", " ", "A", "a b", "a.b", "é", "*a*", "a[b"} {
		t.Run("id "+id, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{
				{"definition", "x\n\n  [^" + id + "]: n\nm\n\ny", docOf(pText("x"), pText("y")), at(codeFootnote, "3:3")},
			})
			_, _, errs := parseLabels(t, "x [^"+id+"] y", "t.md")
			if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != codeFootnote+"@1:3" {
				t.Errorf("reference: errors = %q, want %s@1:3", got, codeFootnote)
			}
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"reference stays", "x [^A] y", docOf(pText("x [^A] y")), at(codeFootnote, "1:3")},
		{"reference at line start", "[^A] y", docOf(pText("[^A] y")), at(codeFootnote, "1:1")},
		{"not closed", "x [^a y", docOf(pText("x [^a y")), at(codeFootnote, "1:3")},
		{"not closed at the end", "x [^", docOf(pText("x [^")), at(codeFootnote, "1:3")},
		{"over a line break", "x [^a\nb]", docOf(pText("x [^a\nb]")), at(codeFootnote, "1:3")},
		{"reading continues", "x [^*a*] y", docOf(pOf(txt("x [^"), node("Emphasis", txt("a")), txt("] y"))), at(codeFootnote, "1:3")},
		{"valid one after", "x [^A[^b]\n\n[^b]: n", docOf(pOf(txt("x [^A"), fn("b", txt("n")))), at(codeFootnote, "1:3")},
	})
}

// References and definitions match one to one.
func TestFootnoteMatching(t *testing.T) {
	x := docOf(pOf(txt("x"), fn("1", txt("n"))))
	none := docOf(pOf(txt("x"), fn("1")))
	checkMathErrors(t, []mathErrCase{
		{"undefined", "x[^1]", none, at(codeFootnote, "1:2")},
		{"undefined, ids are exact", "x[^1]\n\n[^01]: n", none, []string{codeFootnote + "@1:2", codeFootnote + "@3:1"}},
		{"second reference", "x[^1] y[^1]\n\n[^1]: n", docOf(pOf(txt("x"), fn("1", txt("n")), txt(" y"), fn("1"))), at(codeFootnote, "1:8")},
		{"third reference", "x[^1][^1][^1]\n\n[^1]: n", docOf(pOf(txt("x"), fn("1", txt("n")), fn("1"), fn("1"))),
			[]string{codeFootnote + "@1:10", codeFootnote + "@1:6"}},
		{"second in a caption", "| x[^1] |\n|---|\n\n: c[^1]\n\n[^1]: n", docOf(node("Table {}",
			rowOf(joinNodes(txt("x"), fn("1", txt("n")))), node("Caption", txt("c"), fn("1")))), at(codeFootnote, "4:4")},
		{"unused", "[^1]: n", docOf(), at(codeFootnote, "1:1")},
		{"reference in code does not count", "`[^1]`\n\n[^1]: n", docOf(pOf(node(`Code "[^1]"`))), at(codeFootnote, "3:1")},

		{"duplicate", "x[^1]\n\n[^1]: n\n\n[^1]: m", x, at(codeFootnote, "5:1")},
		{"duplicates before the reference", "[^1]: n\n[^1]: m\n\nx[^1]", x, at(codeFootnote, "2:1")},
		{"every duplicate", "x[^1]\n\n[^1]: n\n[^1]: m\n[^1]: o", x, []string{codeFootnote + "@4:1", codeFootnote + "@5:1"}},
		{"duplicate and unused", "[^1]: n\n\n[^1]: m", docOf(), []string{codeFootnote + "@1:1", codeFootnote + "@3:1"}},
		{"duplicate of an empty one", "x[^1]\n\n[^1]:\n\n[^1]: m", none, []string{codeFootnote + "@3:1", codeFootnote + "@5:1"}},
		{"duplicate of a list", "x[^1]\n\n[^1]: - n\n\n[^1]: m", none, []string{codeFootnote + "@3:1", codeFootnote + "@5:1"}},
		{"duplicate of a misplaced one", "x[^1]\n\n> [^1]: n\n\n[^1]: m", docOf(pOf(txt("x"), fn("1", txt("n"))), node("Blockquote")),
			[]string{codeFootnote + "@3:3", codeFootnote + "@5:1"}},
		{"misplaced duplicate, one error", "x[^1]\n\n[^1]: n\n\n> [^1]: m", docOf(pOf(txt("x"), fn("1", txt("n"))), node("Blockquote")), at(codeFootnote, "5:3")},
		{"empty duplicate, one error", "x[^1]\n\n[^1]: n\n\n[^1]:", x, at(codeFootnote, "5:1")},

		{"empty", "x[^1]\n\n[^1]:", none, at(codeFootnote, "3:1")},
		{"empty with whitespace", "x[^1]\n\n[^1]: \t\n\ny", docOf(pOf(txt("x"), fn("1")), pText("y")), at(codeFootnote, "3:1")},
		{"empty, text on the next line", "x[^1]\n\n[^1]:\ny", docOf(pOf(txt("x"), fn("1")), pText("y")), at(codeFootnote, "3:1")},
		{"empty, indented text on the next line", "x[^1]\n\n[^1]: \t\n    y\nz", docOf(pOf(txt("x"), fn("1")), pText("y\nz")), at(codeFootnote, "3:1")},
		{"empty, block on the next line", "x[^1]\n\n[^1]:\n- y", docOf(pOf(txt("x"), fn("1")), item(pText("y"))), at(codeFootnote, "3:1")},
		{"empty and unused, one error", "[^1]:", docOf(), at(codeFootnote, "1:1")},

		{"misplaced in item", "- x[^1]\n\n  [^1]: n", docOf(item(pOf(txt("x"), fn("1", txt("n"))))), at(codeFootnote, "3:3")},
		{"misplaced on item marker line", "x[^1]\n\n- [^1]: n", "", at(codeFootnote, "3:3")},
		{"misplaced in div", "x[^1]\n\n::: {.a}\n[^1]: n\n:::", docOf(pOf(txt("x"), fn("1", txt("n"))), node("Div {.a}")), at(codeFootnote, "4:1")},
		{"misplaced and unused, one error", "::: {.a}\n[^1]: n\n:::", docOf(node("Div {.a}")), at(codeFootnote, "2:1")},
		{"misplaced with invalid id, one error", "::: {.a}\n[^A]: n\n:::", docOf(node("Div {.a}")), at(codeFootnote, "2:1")},
	})
}

// A reference inside a definition is only reported itself: it does not use
// up the definition it names, nor leave it unused.
func TestFootnoteNested(t *testing.T) {
	checkMathErrors(t, []mathErrCase{
		{"named definition not unused", "x[^1]\n\n[^1]: n[^2]\n\n[^2]: m",
			docOf(pOf(txt("x"), fn("1", txt("n"), fn("2")))), at(codeFootnote, "3:8")},
		{"not a first reference", "[^1]: n[^2]\n\n[^2]: m\n\nx[^1] y[^2]",
			docOf(pOf(txt("x"), fn("1", txt("n"), fn("2")), txt(" y"), fn("2", txt("m")))), at(codeFootnote, "1:8")},
		{"itself", "x[^1]\n\n[^1]: n[^1]", docOf(pOf(txt("x"), fn("1", txt("n"), fn("1")))), at(codeFootnote, "3:8")},
		{"undefined, one error", "x[^1]\n\n[^1]: n[^9]", docOf(pOf(txt("x"), fn("1", txt("n"), fn("9")))), at(codeFootnote, "3:8")},
		{"each other", "[^1]: n[^2]\n\n[^2]: m[^1]", docOf(), []string{codeFootnote + "@1:8", codeFootnote + "@3:8"}},
		{"in an unused definition", "[^1]: n[^2]", docOf(), []string{codeFootnote + "@1:1", codeFootnote + "@1:8"}},
		{"in a duplicate", "x[^1]\n\n[^1]: n\n\n[^1]: m[^2]\n\n[^2]: o", docOf(pOf(txt("x"), fn("1", txt("n")))),
			[]string{codeFootnote + "@5:1", codeFootnote + "@5:8"}},
	})
}

// `[^...]:` is a container marker for the block after it. Such a definition
// is not a paragraph: one error, no children, and the block ends with its
// line. Errors inside the content are reported even if it is not used.
func TestFootnoteNotParagraph(t *testing.T) {
	tests := []struct {
		name, content string
		inner         []string // errors of the content, before "@3:7"
	}{
		{"list", "- n", nil},
		{"ordered list", "1. n", nil},
		{"heading", "# n", nil},
		{"quote", "> n", nil},
		{"code fence", "```", []string{codeCodeUnclosed}},
		{"display math", "$$ x $$", nil},
		{"directive", "{toc}", nil},
		{"figure", "![a](p)", nil},
		{"unreadable figure", "![a", []string{codeFigure}},
		{"table", "| a |", []string{codeTable}},
		{"caption", ": c", []string{codeTable}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var want []string
			for _, code := range tc.inner {
				want = append(want, code+"@3:7")
			}
			want = append(want, codeFootnote+"@3:1")
			if len(want) == 2 && want[0] > want[1] {
				want[0], want[1] = want[1], want[0]
			}
			checkMathErrors(t, []mathErrCase{{"tree", "x[^1]\n\n[^1]: " + tc.content + "\n  y\n",
				docOf(pOf(txt("x"), fn("1")), pText("y")), want}})
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"next item is outside", "x[^1]\n\n[^1]: - n\n- y", docOf(pOf(txt("x"), fn("1")), item(pText("y"))), at(codeFootnote, "3:1")},
		{"unused, one error", "[^1]: - n", docOf(), at(codeFootnote, "1:1")},
		{"errors in unused content", "[^1]: n [@]", docOf(), []string{codeCitation + "@1:9", codeFootnote + "@1:1"}},
		{"errors in duplicate content", "x[^1]\n\n[^1]: n\n\n[^1]: {@bad}", docOf(pOf(txt("x"), fn("1", txt("n")))),
			[]string{codeFootnote + "@5:1", ir.CodeLabelSyntax + "@5:7"}},
		{"errors in invalid id content", "[^A]: n [@]", docOf(), []string{codeCitation + "@1:9", codeFootnote + "@1:1"}},
	})
}
