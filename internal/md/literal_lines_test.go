package md

import "testing"

// Tests for task 045: `---`, `===`, `* * *` and `- - -` lines are literal
// text (doc 03, CommonMark constructs not in the dialect; INV-SRC-8).

// A line of `=` or `-` under text is text of the same paragraph.
func TestSetextIsText(t *testing.T) {
	for _, u := range []string{"---", "===", "-", "=", "--------"} {
		p := pText("T\n" + u)
		checkCRLF(t, []mathErrCase{
			{u + " under text", "T\n" + u, docOf(p), nil},
			{u + " indented", "T\n   " + u, docOf(p), nil},
			{u + " with trailing whitespace", "T\n" + u + " \t\n", docOf(p), nil},
			{u + " between lines", "S\nT\n" + u + "\nU", docOf(pText("S\nT\n" + u + "\nU")), nil},
			{u + " in item", "- T\n  " + u, docOf(item(p)), nil},
			{u + " in quote", "> T\n> " + u, docOf(node("Blockquote", p)), nil},
			{u + " in div", "::: {.a}\nT\n" + u + "\n:::", docOf(node("Div {.a}", p)), nil},
			{u + " after a set", "T {#sec:a}\n" + u, docOf(pText("T {#sec:a}\n" + u)), nil},
		})
	}
	for _, u := range []string{"---", "==="} {
		p := pText("T\n" + u)
		checkCRLF(t, []mathErrCase{
			{u + " lazy after item", "- T\n" + u, docOf(item(p)), nil},
			{u + " lazy after quote", "> T\n" + u, docOf(node("Blockquote", p)), nil},
			{u + " after a blank line", "T\n\n" + u, docOf(pText("T"), pText(u)), nil},
		})
	}
}

// After a footnote definition a literal line continues its paragraph, if it
// has one; otherwise it is a paragraph of the body.
func TestLiteralLineAfterFootnote(t *testing.T) {
	none := pOf(txt("x"), fn("1"))
	for _, l := range []string{"---", "===", "* * *", "- - -"} {
		checkCRLF(t, []mathErrCase{
			{l + " after text", "x[^1]\n\n[^1]: a\n" + l, docOf(pOf(txt("x"), fn("1", txt("a\n"+l)))), nil},
			{l + " after an empty definition", "x[^1]\n\n[^1]:\n" + l, docOf(none, pText(l)), at(codeFootnote, "3:1")},
			{l + " after a list", "x[^1]\n\n[^1]: - x\n" + l, docOf(none, pText(l)), at(codeFootnote, "3:1")},
			{l + " as the text", "x[^1]\n\n[^1]: " + l, docOf(pOf(txt("x"), fn("1", txt(l)))), nil},
		})
	}
}

// INV-SRC-8, exception: three or more `*`, or three or more `-`, separated
// by spaces or tabs are literal text, not list markers.
func TestINV_SRC_8_SpacedMarkers(t *testing.T) {
	for _, l := range []string{"* * *", "- - -", "* * * *", "- - - -", "*  *\t*", "-\t-   -"} {
		p := pText(l)
		a := pText("a\n" + l)
		checkCRLF(t, []mathErrCase{
			{l + " alone", l, docOf(p), nil},
			{l + " with a line end", l + "\n", docOf(p), nil},
			{l + " with trailing whitespace", l + " \t\n", docOf(p), nil},
			{l + " indented by two spaces", "  " + l, docOf(p), nil},
			{l + " indented by four spaces", "    " + l, docOf(p), nil},
			// It starts a paragraph, so INV-SRC-2 applies.
			{l + " indented by a tab", "\t" + l, docOf(node("Paragraph indent", txt(l))), nil},
			{l + " starts a paragraph", l + "\nb", docOf(pText(l + "\nb")), nil},
			{l + " twice", l + "\n" + l, docOf(pText(l + "\n" + l)), nil},
			{l + " between paragraphs", "a\n\n" + l + "\n\nb", docOf(pText("a"), p, pText("b")), nil},

			{l + " after a paragraph line", "a\n" + l + "\nb", docOf(pText("a\n" + l + "\nb")), nil},
			{l + " indented after a paragraph line", "a\n    " + l, docOf(a), nil},
			{l + " after a heading", "# H\n" + l, docOf(node("Heading level=1", txt("H")), p), nil},

			{l + " lazy after an item", "- a\n" + l, docOf(item(a)), nil},
			{l + " lazy after a star item", "* a\n" + l, docOf(item(a)), nil},
			{l + " lazy after an ordered item", "1. a\n" + l, docOf(node("List ordered start=1", node("ListItem", a))), nil},
			{l + " lazy after a nested item", "- x\n  - a\n" + l, docOf(item(pText("x"), item(a))), nil},
			{l + " between items", "- a\n" + l + "\n- b", docOf(node("List bullet",
				node("ListItem", a), node("ListItem", pText("b")))), nil},
			{l + " in an item", "- a\n  " + l, docOf(item(a)), nil},
			{l + " in an item after a blank line", "- a\n\n  " + l, docOf(item(pText("a"), p)), nil},
			{l + " after an item and a blank line", "- a\n\n" + l, docOf(item(pText("a")), p), nil},
			{l + " after an item without a paragraph", "- # H\n" + l,
				docOf(item(node("Heading level=1", txt("H"))), p), nil},

			{l + " in quote", "> " + l, docOf(node("Blockquote", p)), nil},
			{l + " in quote after a line", "> a\n> " + l, docOf(node("Blockquote", a)), nil},
			{l + " lazy after a quote", "> a\n" + l, docOf(node("Blockquote", a)), nil},
			{l + " in div", "::: {.a}\n" + l + "\n:::", docOf(node("Div {.a}", p)), nil},
		})
	}

	stars, dashes := pText("* * *"), pText("- - -")
	checkCRLF(t, []mathErrCase{
		{"stars after a dash marker", "- * * *", docOf(item(stars)), nil},
		{"dashes after a star marker", "* - - -", docOf(item(dashes)), nil},
		{"stars after a plus marker", "+ * * *", docOf(item(stars)), nil},
		{"dashes after an ordered marker", "1. - - -", docOf(node("List ordered start=1", node("ListItem", dashes))), nil},
		{"after two markers", "- - * * *", docOf(item(item(stars))), nil},
		{"after an indented marker", "    - * * *", docOf(item(stars)), nil},
		{"in items", "- * * *\n- b", docOf(node("List bullet", node("ListItem", stars), node("ListItem", pText("b")))), nil},
		{"after a quote and a marker", "> - * * *", docOf(node("Blockquote", item(stars))), nil},
	})

	t.Run("positions", func(t *testing.T) {
		want := lines("Document @t.md:1:1",
			"  Paragraph @t.md:1:3", `    Text "- - -" @t.md:1:3`,
			"  List bullet @t.md:3:1", "    ListItem @t.md:3:1",
			"      Paragraph @t.md:3:3", `        Text "* * *" @t.md:3:3`)
		if got := dump(mustParse(t, "  - - -\n\n- * * *\n", "t.md"), true); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	// Verbatim content keeps its line ends, so these are not run with CRLF.
	checkDivs(t, []divCase{
		// The line is paragraph text, so open inline math goes on over it.
		{"inline math over the line", "$a\n* * *\nb$", para(`MathInline "a\n* * *\nb"`)},
		{"in code", "```\n* * *\n```", docOf(node(`CodeBlock lang="" text="* * *\n"`))},
	})
}

// INV-SRC-8: every other line of markers is read by the usual rules.
func TestINV_SRC_8_NotSpacedMarkers(t *testing.T) {
	checkCRLF(t, []mathErrCase{
		{"one marker", "* a", docOf(item(pText("a"))), nil},
		{"two dashes and text", "- - a", docOf(item(item(pText("a")))), nil},
		{"three dashes and text", "- - - a", docOf(item(item(item(pText("a"))))), nil},
		{"three stars and text", "* * * a", docOf(item(item(item(pText("a"))))), nil},
		{"only two dashes", "- -", docOf(item(item())), nil},
		{"only two stars", "* *", docOf(item(item())), nil},
		{"mixed characters", "- * -", docOf(item(item(item()))), nil},
		{"plus signs", "+ + +", docOf(item(item(item()))), nil},
		{"dashes not separated", "- ---", docOf(item(pText("---"))), nil},
		{"last dashes not separated", "- - --", docOf(item(item(pText("--")))), nil},
		{"last stars not separated", "* * **", docOf(item(item(pText("**")))), nil},
		{"first stars not separated", "** *", docOf(pText("** *")), nil},
		{"escaped", `\* * *`, docOf(pText("* * *")), nil},
	})
}
