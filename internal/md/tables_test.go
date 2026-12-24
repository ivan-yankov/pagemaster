package md

import (
	"reflect"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 017: pipe tables and their captions (doc 03, Tables).

// Acceptance: a pipe table with alignment and caption; a table without a
// caption is valid.
func TestTable(t *testing.T) {
	ab := docOf(node("Table {}", row("a", "b"), row("c", "d")))
	checkDivs(t, []divCase{
		{"doc 03 example", "| Quantity | Value |\n|:---------|------:|\n| $|x|$    | 3     |\n\n: Measured values {#tbl:values}\n",
			docOf(node("Table {#tbl:values} [left right]", row("Quantity", "Value"),
				rowOf(node(`MathInline "|x|"`), txt("3")), caption("Measured values")))},
		{"no caption", "| a | b |\n|---|---|\n| c | d |", ab},
		{"no spaces", "|a|b|\n|-|-|\n|c|d|", ab},
		{"extra whitespace", "|\ta  |  b\t| \n| --- |\t-  |\t\n|  c |d | ", ab},
		{"CRLF", "| a | b |\r\n|---|---|\r\n| c | d |\r\n", ab},
		{"no body rows", "| a |\n|---|", docOf(node("Table {}", row("a")))},
		{"empty cells", "| | b |\n|---|---|\n| c ||", docOf(node("Table {}", row("", "b"), row("c", "")))},
		{"one empty cell", "||\n|-|\n||", docOf(node("Table {}", row(""), row("")))},
		{"row like a delimiter row", "| a |\n|---|\n|---|", docOf(node("Table {}", row("a"), row("---")))},
		{"inline content", "| *a* | [@k] {@eq:x} |\n|---|---|", docOf(node("Table {}", rowOf(
			node("Emphasis", txt("a")), joinNodes(node(`Citation ["k"]`), txt(" "), node(`Ref "eq:x"`)))))},
		{"block markers are text", "| # a | - b | $$ |\n|---|---|---|", docOf(node("Table {}", row("# a", "- b", "$$")))},
		{"attribute set is text", "| a {-} |\n|---|", docOf(node("Table {}", row("a {-}")))},
	})
	checkMathErrors(t, []mathErrCase{
		{"emphasis stays in its cell", "| *a | b* |\n|---|---|", docOf(node("Table {}", row("*a", "b*"))),
			[]string{codeEmphasis + "@1:3", codeEmphasis + "@1:9"}},
	})
}

// Each delimiter cell sets the alignment of its column.
func TestTableAlign(t *testing.T) {
	want := []ir.Align{ir.AlignLeft, ir.AlignRight, ir.AlignCenter, ir.AlignDefault}
	for _, delim := range []string{"|:--|--:|:-:|---|", "|:-|-:|:-:|-|", "| :----- | -----: | :---: | ----- |"} {
		t.Run(delim, func(t *testing.T) {
			ts := nodesOf[*ir.Table](mustParse(t, "| a | b | c | d |\n"+delim+"\n", "t.md"))
			if len(ts) != 1 || !reflect.DeepEqual(ts[0].Align, want) {
				t.Fatalf("got tables %+v, want one with alignment %v", ts, want)
			}
		})
	}
	if ir.AlignDefault != ir.Align(0) {
		t.Error("AlignDefault is not the zero value")
	}
}

// Code and math are read within one row, before cells are split; only an
// unescaped pipe outside them splits.
func TestTablePipes(t *testing.T) {
	tests := []struct {
		name, line string
		want       []string // the dump of the row
	}{
		{"escaped", `| a \| b |`, row("a | b")},
		{"escaped backslash", `| a \\| b |`, row(`a \`, "b")},
		{"odd backslashes", `| a \\\| b |`, row(`a \| b`)},
		{"math", "| $|x|$ | y |", rowOf(node(`MathInline "|x|"`), txt("y"))},
		{"math over cells", "| $a | b$ |", rowOf(node(`MathInline "a | b"`))},
		{"escaped pipe in math", `| $a \| b$ |`, rowOf(node(`MathInline "a \\| b"`))},
		{"escaped dollar in math", `| $a \$ | b$ |`, rowOf(node(`MathInline "a \\$ | b"`))},
		{"code", "| `a|b` | c |", rowOf(node(`Code "a|b"`), txt("c"))},
		{"escaped pipe in code", "| `a\\|b` | c |", rowOf(node(`Code "a\\|b"`), txt("c"))},
		{"longer code fence", "| ``a`|b`` | c |", rowOf(node("Code \"a`|b\""), txt("c"))},
		{"code hides dollar", "| `$` | $x|y$ |", rowOf(node(`Code "$"`), node(`MathInline "x|y"`))},
		{"math hides backtick", "| $`$ | `x|y` |", rowOf(node("MathInline \"`\""), node(`Code "x|y"`))},
		{"prices", "| $5 | $6 |", row("$5", "$6")},
		{"no math before a digit", "| $a|b$2 |", row("$a", "b$2")},
		{"no math after a space", "| $ a|b$ |", row("$ a", "b$")},
		{"escaped dollar", `| \$a | b$ |`, row("$a", "b$")},
		{"double dollars", "| $$x|y$$ |", row("$$x", "y$$")},
		{"unclosed backtick", "| `a | b |", row("`a", "b")},
		{"different backtick runs", "| ``a | b` |", row("``a", "b`")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delim := "|"
			for _, l := range tc.want {
				if l == "  TableCell" {
					delim += "---|"
				}
			}
			// As header and as body row.
			src := tc.line + "\n" + delim + "\n" + tc.line + "\n"
			if got, want := dumpDivs(mustParse(t, src, "t.md"), false), docOf(node("Table {}", tc.want, tc.want)); got != want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, want)
			}
		})
	}

	checkDivs(t, []divCase{
		{"math not over rows", "| $a | b |\n|---|---|\n| c$ | d |", docOf(node("Table {}", row("$a", "b"), row("c$", "d")))},
		{"code not over rows", "| `a | b |\n|---|---|\n| c` | d |", docOf(node("Table {}", row("`a", "b"), row("c`", "d")))},
	})
}

// Tables stand in any container, need no blank line, are never lazy
// continuation lines, and end at the first line without a leading pipe.
func TestTableBlock(t *testing.T) {
	tab := node("Table {}", row("a"), row("b"))
	checkDivs(t, []divCase{
		{"between text lines", "x\n| a |\n|---|\n| b |\ny | z |", docOf(pText("x"), tab, pText("y | z |"))},
		{"then a heading", "| a |\n|---|\n| b |\n# H", docOf(tab, node("Heading level=1", txt("H")))},
		{"blank line ends it", "| a |\n|---|\n| b |\n\n| a |\n|---|\n| b |", docOf(tab, tab)},
		{"on item marker line", "- | a |\n  |---|\n  | b |", docOf(item(tab))},
		{"in item", "- x\n  | a |\n  |---|\n  | b |\n  y", docOf(item(pText("x"), tab, pText("y")))},
		{"rows indented differently", "| a |\n   |---|\n\t| b |", docOf(tab)},
		{"not lazy after item", "- x\n| a |\n|---|\n| b |", docOf(item(pText("x")), tab)},
		{"ends with its item", "- | a |\n  |---|\n  | b |\n| a |\n|---|\n| b |", docOf(item(tab), tab)},
		{"in quote", "> | a |\n> |---|\n> | b |", docOf(node("Blockquote", tab))},
		{"ends with its quote", "> | a |\n> |---|\n> | b |\n| a |\n|---|\n| b |", docOf(node("Blockquote", tab), tab)},
		{"in div", "::: {.c}\n| a |\n|---|\n| b |\n:::", docOf(node("Div {.c}", tab))},
		{"escaped pipe", `\| a |`, docOf(pText("| a |"))},
		{"pipe in text", "a | b", docOf(pText("a | b"))},
	})
}

// Row errors: at most one per row; the rows stay as written.
func TestTableRowErrors(t *testing.T) {
	tab := func(rows ...[]string) string { return docOf(node("Table {}", rows...)) }
	checkMathErrors(t, []mathErrCase{
		{"header only", "| a |", tab(row("a")), at(codeTable, "1:1")},
		{"missing delimiter row", "x\n\n  | a |\n  | b |", docOf(pText("x"), node("Table {}", row("a"), row("b"))), at(codeTable, "3:3")},
		{"next line without a pipe", "| a |\n---", docOf(node("Table {}", row("a")), pText("---")), at(codeTable, "1:1")},
		{"nothing else for the rows", "| a |\n| x |\n| b | c |\n| d", tab(row("a"), row("x"), row("b", "c"), row("d")), at(codeTable, "1:1")},
		{"header not closed either", "| a\n| x |", tab(row("a"), row("x")), at(codeTable, "1:1")},
		{"in item", "- | a |", docOf(item(node("Table {}", row("a")))), at(codeTable, "1:3")},

		{"more cells", "| a |\n|---|\n| b | c |", tab(row("a"), row("b", "c")), at(codeTable, "3:1")},
		{"fewer cells", "| a | b |\n|---|---|\n| c |", tab(row("a", "b"), row("c")), at(codeTable, "3:1")},
		{"every row", "| a | b |\n|---|---|\n| c |\n| d | e |\n| f |", tab(row("a", "b"), row("c"), row("d", "e"), row("f")),
			[]string{codeTable + "@3:1", codeTable + "@5:1"}},
		{"pipes in math do not count", "| a | b |\n|---|---|\n| $c | d$ |", tab(row("a", "b"), rowOf(node(`MathInline "c | d"`))), at(codeTable, "3:1")},

		{"header not closed", "| a\n|---|", tab(row("a")), at(codeTable, "1:1")},
		{"body row not closed", "| a | b |\n|---|---|\n| c | d", tab(row("a", "b"), row("c", "d")), at(codeTable, "3:1")},
		{"not closed, count not reported", "| a | b |\n|---|---|\n| c", tab(row("a", "b"), row("c")), at(codeTable, "3:1")},
		{"text after the last pipe", "| a |\n|---|\n| b | c", tab(row("a"), row("b", "c")), at(codeTable, "3:1")},
		{"single pipe", "| a |\n|---|\n|", tab(row("a"), row("")), at(codeTable, "3:1")},
		{"closing pipe escaped", "| a |\n|---|\n| b \\|", tab(row("a"), row("b |")), at(codeTable, "3:1")},
		{"closing pipe in math", "| a |\n|---|\n| $b|$", tab(row("a"), rowOf(node(`MathInline "b|"`))), at(codeTable, "3:1")},
		{"closing pipe in code", "| a |\n|---|\n| `b|`", tab(row("a"), rowOf(node(`Code "b|"`))), at(codeTable, "3:1")},
	})

	// Line 2 stays as the first body row, and nothing else is reported.
	for _, tc := range []struct{ delim, cell string }{
		{"| x |", "x"}, {"| -x |", "-x"}, {"|---", "---"}, {"|:--", ":--"}, {"|--- x", "--- x"}, {"|:|", ":"}, {"|::-|", "::-"},
		{"|-:-|", "-:-"}, {"| - - |", "- -"}, {"||", ""}, {"|", ""}, {`|---\|`, "---|"}, {"|===|", "==="}, {"|\u2014|", "\u2014"},
	} {
		checkMathErrors(t, []mathErrCase{
			{"malformed " + tc.delim, "| a |\n" + tc.delim + "\n| b | c |\n", tab(row("a"), row(tc.cell), row("b", "c")), at(codeTable, "1:1")},
			{"malformed, header not closed " + tc.delim, "| a\n" + tc.delim + "\n| b\n", tab(row("a"), row(tc.cell), row("b")), at(codeTable, "1:1")},
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"one malformed cell drops every alignment", "| a | b |\n|:--|x|", tab(row("a", "b"), row(":--", "x")), at(codeTable, "1:1")},
	})

	// One alignment per header cell: extra delimiter cells are ignored,
	// missing ones are default. Body rows are compared with the header.
	aligned := func(aligns string, rows ...[]string) string { return docOf(node("Table {} ["+aligns+"]", rows...)) }
	both := []string{codeTable + "@1:1", codeTable + "@2:1"}
	checkMathErrors(t, []mathErrCase{
		{"fewer delimiter cells", "| a | b | e |\n|:--|--:|\n| c | d | f |", aligned("left right -", row("a", "b", "e"), row("c", "d", "f")), at(codeTable, "2:1")},
		{"more delimiter cells", "| a |\n|:-:|--:|\n| c |", aligned("center", row("a"), row("c")), at(codeTable, "2:1")},
		{"delimiter and body", "| a | b |\n|--:|\n| c |", aligned("right -", row("a", "b"), row("c")), []string{codeTable + "@2:1", codeTable + "@3:1"}},
		{"header not closed, more delimiter cells", "| a\n|:--|---|", aligned("left", row("a")), both},
		{"header not closed, fewer delimiter cells", "| a | b\n|:--|\n| c | d |", aligned("left -", row("a", "b"), row("c", "d")), both},
		{"header not closed, counts equal as read", "| a | b\n|:--|---|", aligned("left -", row("a", "b")), at(codeTable, "1:1")},
		{"every row", "| a\n|:--|---|\n| c | d |\n| e", aligned("left", row("a"), row("c", "d"), row("e")),
			[]string{codeTable + "@1:1", codeTable + "@2:1", codeTable + "@3:1", codeTable + "@4:1"}},
	})
}

// The caption line belongs to the table before it in the same container.
func TestTableCaption(t *testing.T) {
	const tab = "| a |\n|---|\n"
	with := func(attrs string, inlines ...[]string) string {
		return docOf(node("Table "+attrs, row("a"), node("Caption", inlines...)))
	}
	c := with("{}", txt("c"))
	bare := node("Table {}", row("a"))
	capt := node("Table {}", row("a"), caption("c"))
	checkDivs(t, []divCase{
		{"next line", tab + ": c", c},
		{"after blank lines", tab + "\n\n \t\n: c", c},
		{"whitespace", tab + ":\t c \t", c},
		{"CRLF", "| a |\r\n|---|\r\n\r\n: c\r\n", c},
		{"text after it", tab + ": c\nq", docOf(capt, pText("q"))},
		{"label", tab + ": c {#tbl:x}", with("{#tbl:x}", txt("c"))},
		{"label and dash", tab + ": c {#tbl:x -}  ", with("{#tbl:x -}", txt("c"))},
		{"dash", tab + ": c {-}", with("{-}", txt("c"))},
		{"set only", tab + ": {#tbl:x}", docOf(node("Table {#tbl:x}", row("a")))},
		{"inline content", tab + ": *b* $x$ [@k]", with("{}", node("Emphasis", txt("b")), txt(" "), node(`MathInline "x"`), txt(" "), node(`Citation ["k"]`))},
		{"reference at the end", tab + ": c {@tbl:x}", with("{}", txt("c "), node(`Ref "tbl:x"`))},
		// As for headings, these are not attribute sets.
		{"bare word", tab + ": c {#tbl:x word}", with("{}", txt("c {#tbl:x word}"))},
		{"text after the set", tab + ": c {-} d", with("{}", txt("c {-} d"))},
		{"escaped set", tab + `: c \{-}`, with("{}", txt("c {-}"))},
		{"set in code", tab + ": c `{-}`", with("{}", txt("c "), node(`Code "{-}"`))},

		{"last of two tables", tab + "\n" + tab + "\n: c", docOf(bare, capt)},
		{"each of two tables", tab + "\n: c\n\n" + tab + "\n: c", docOf(capt, capt)},
		{"in item", "- | a |\n  |---|\n\n  : c", docOf(item(capt))},
		{"in quote", "> | a |\n> |---|\n>\n> : c", docOf(node("Blockquote", capt))},
		{"in div", "::: {.x}\n" + tab + "\n: c\n:::", docOf(node("Div {.x}", capt))},

		// Footnote definitions are not blocks.
		{"after a definition", tab + "\n[^1]: n\n\n: c\n\nx[^1]", docOf(capt, pOf(txt("x"), node(`Footnote "1"`, txt("n"))))},
		{"after a definition, no blank lines", tab + "[^1]: n\n: c\n\nx[^1]", docOf(capt, pOf(txt("x"), node(`Footnote "1"`, txt("n"))))},
		{"after two definitions", tab + "\n[^1]: n\n[^2]: m\n\n: c\n\nx[^1][^2]", docOf(capt,
			pOf(txt("x"), node(`Footnote "1"`, txt("n")), node(`Footnote "2"`, txt("m"))))},

		// Not caption lines.
		{"no whitespace after the colon", tab + ":c", docOf(bare, pText(":c"))},
		{"two colons", tab + ":: c", docOf(bare, pText(":: c"))},
		{"escaped colon", tab + `\: c`, docOf(bare, pText(": c"))},
		{"colon in text", "x : c", docOf(pText("x : c"))},
	})
}

// Caption errors, at the `:`, at most one per caption line.
func TestTableCaptionErrors(t *testing.T) {
	const tab = "| a |\n|---|\n"
	bare := node("Table {}", row("a"))
	capt := node("Table {}", row("a"), caption("c"))
	loose := pText(": c")
	checkMathErrors(t, []mathErrCase{
		{"no table", ": c", docOf(loose), at(codeTable, "1:1")},
		{"no table, colon only", ":", docOf(pText(":")), at(codeTable, "1:1")},
		{"no table, disallowed set", ": c {.k}", docOf(pText(": c {.k}")), at(codeTable, "1:1")},
		{"content is read", ": *c* [@]", docOf(pOf(txt(": "), node("Emphasis", txt("c")), txt(" [@]"))),
			[]string{codeCitation + "@1:7", codeTable + "@1:1"}},
		{"interrupts paragraph", "x\n  : c", docOf(pText("x"), loose), at(codeTable, "2:3")},
		{"a paragraph of its own", ": c\ny\nz", docOf(loose, pText("y\nz")), at(codeTable, "1:1")},
		{"second caption, own paragraph", tab + ": c\n: c\ny", docOf(capt, loose, pText("y")), at(codeTable, "4:1")},
		{"own paragraph in item", "- : c\n  y", docOf(item(loose, pText("y"))), at(codeTable, "1:3")},
		{"open math ends with the line", ": $a\nb$", docOf(pText(": $a"), pText("b$")), at(codeTable, "1:1")},
		{"before the table", ": c\n\n" + tab, docOf(loose, bare), at(codeTable, "1:1")},
		{"on item marker line", "- : c", docOf(item(loose)), at(codeTable, "1:3")},

		{"paragraph between", tab + "\nx\n\n: c", docOf(bare, pText("x"), loose), at(codeTable, "6:1")},
		{"directive between", tab + "{toc}\n: c", docOf(bare, node("Directive toc []"), loose), at(codeTable, "4:1")},
		{"figure between", tab + "![](p)\n: c", docOf(bare, node(`Figure "p" {}`), loose), at(codeTable, "4:1")},
		{"table in an item", "- | a |\n  |---|\n\n: c", docOf(item(bare), loose), at(codeTable, "4:1")},
		{"table in a quote", "> | a |\n> |---|\n: c", docOf(node("Blockquote", bare), loose), at(codeTable, "3:1")},
		{"table in a div", "::: {.x}\n" + tab + ":::\n: c", docOf(node("Div {.x}", bare), loose), at(codeTable, "5:1")},
		{"caption in an item", tab + "\n- : c", docOf(bare, item(loose)), at(codeTable, "4:3")},

		{"second caption", tab + ": c\n\n: c", docOf(capt, loose), at(codeTable, "5:1")},
		{"third caption", tab + ": c\n: c\n\n: c", docOf(capt, loose, loose), []string{codeTable + "@4:1", codeTable + "@6:1"}},

		{"empty", tab + "\n:\n\nq", docOf(bare, pText("q")), at(codeTable, "4:1")},
		{"empty with whitespace", tab + ": \t \n", docOf(bare), at(codeTable, "3:1")},
		{"second after an empty one", tab + ":\n\n: c", docOf(bare, loose), []string{codeTable + "@3:1", codeTable + "@5:1"}},

		{"class", tab + ": c {#tbl:x .k}", docOf(capt), at(codeTable, "3:1")},
		{"pair", tab + ": c {- width=50%}", docOf(capt), at(codeTable, "3:1")},
		{"class only, no text", tab + ": {.k}", docOf(bare), at(codeTable, "3:1")},
		{"label error of a dropped set", tab + ": c {#bad .k}", docOf(capt), at(codeTable, "3:1")},
		{"second after a disallowed set", tab + ": c {.k}\n\n: c", docOf(capt, loose), []string{codeTable + "@3:1", codeTable + "@5:1"}},

		{"row error as well", "| a |\n\n: c", docOf(capt), at(codeTable, "1:1")},
	})

	_, labels, _ := parseLabels(t, tab+": c {#tbl:x .k}", "t.md")
	if _, ok := labels.Lookup("tbl:x"); ok {
		t.Error("a dropped attribute set registered its label")
	}
}
