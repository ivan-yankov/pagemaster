package md

import "testing"

// Tests for task 045: CRLF sources parse like LF sources (doc 03). CRLF with
// divs is in divs_test.go; math and raw Typst keep their line ends.

// An empty list item is an empty item whatever its line end is.
func TestCRLFEmptyItem(t *testing.T) {
	a, y := node("ListItem", pText("a")), pText("y")
	empty := node("ListItem")
	h := node("ListItem", node("Heading level=1", txt("H")))
	checkCRLF(t, []mathErrCase{
		// These two made goldmark panic.
		{"indented, after a heading", "    - # H\n    -\n    y\n", docOf(node("List bullet", h, empty), y), nil},
		{"indented, after a closed div", "    - ::: {.a}\n      x\n      :::\n    -\n    y\n",
			docOf(node("List bullet", node("ListItem", node("Div {.a}", pText("x"))), empty), y), nil},
		{"tab-indented, after a heading", "\t- # H\n\t-\n\ty\n",
			docOf(node("List bullet", h, empty), node("Paragraph indent", txt("y"))), nil},
		{"indented, after a blank line", "    - a\n\n    -\n    y\n", docOf(node("List bullet", a, empty), y), nil},

		{"alone", "-\n", docOf(item()), nil},
		{"star", "*\n", docOf(item()), nil},
		{"plus", "+\n", docOf(item()), nil},
		{"ordered", "1.\n", docOf(node("List ordered start=1", empty)), nil},
		{"trailing space", "- \n", docOf(item()), nil},
		{"after a blank line", "y\n\n-\n", docOf(y, item()), nil},
		{"between items", "- a\n-\n- a\n", docOf(node("List bullet", a, empty, a)), nil},
		{"after an item and a blank line", "- a\n\n-\n", docOf(node("List bullet", a, empty)), nil},
		{"text on the next line", "-\n  a\n", docOf(item(pText("a"))), nil},
		{"in quote", "> -\n", docOf(node("Blockquote", item())), nil},
		{"nested", "- -\n", docOf(item(item())), nil},
		// An empty item does not interrupt a paragraph (INV-SRC-8).
		{"after a paragraph line", "a\n*\ny\n", docOf(pText("a\n*\ny")), nil},
	})
}

// A line end inside inline code is a space, also next to a backtick, where
// the CommonMark stripping of one space at each end applies to it.
func TestCRLFInlineCode(t *testing.T) {
	code := func(s string) string { return docOf(pOf(node("Code \"" + s + "\""))) }
	checkCRLF(t, []mathErrCase{
		{"between letters", "`a\nb`", code("a b"), nil},
		{"next to both backticks", "`\na\n`", code("a"), nil},
		{"after the opening backtick", "`\na`", code(" a"), nil},
		{"before the closing backtick", "`a\n`", code("a "), nil},
		{"line end and space", "`\na `", code("a"), nil},
		{"space and line end", "` a\n`", code("a"), nil},
		{"longer run", "``\na`b\n``", code("a`b"), nil},
		{"only a line end", "`\n`", code(" "), nil},
		{"three lines", "`a\nb\nc`", code("a b c"), nil},
		{"in quote", "> `a\n> b`", docOf(node("Blockquote", pOf(node(`Code "a b"`)))), nil},
		{"positions after it", "x `\na\n` *b*\n`c`", docOf(pOf(txt("x "), node(`Code "a"`), txt(" "),
			node("Emphasis", txt("b")), txt("\n"), node(`Code "c"`))), nil},
	})
}

// A lone carriage return is an ordinary character (doc 03).
func TestLoneCRInInlineCode(t *testing.T) {
	checkDivs(t, []divCase{
		{"inside", "`a\rb`", docOf(pOf(node(`Code "a\rb"`)))},
		{"next to the backticks", "`\ra\r`", docOf(pOf(node(`Code "\ra\r"`)))},
		{"before a CRLF", "`a\r\r\nb`", docOf(pOf(node(`Code "a\r b"`)))},
	})
}
