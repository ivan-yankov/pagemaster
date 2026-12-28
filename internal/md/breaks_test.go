package md

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for task 051: hard line breaks (doc 03, Hard line breaks and Index terms; D-62).

func br() []string { return node("LineBreak") }

// checkPositions compares the tree with positions, with LF and with CRLF line ends.
func checkPositions(t *testing.T, src, want string) {
	t.Helper()
	for _, s := range []string{src, strings.ReplaceAll(src, "\n", "\r\n")} {
		if got := dumpDivs(mustParse(t, s, "t.md"), true); got != want {
			t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", s, got, want)
		}
	}
}

// Acceptance: the rows of the table in doc 03 and their variants, between `a` and `b`. The
// position of a break is the first space of the run directly before the line end, or the
// backslash. A soft break stays a line end in the text.
func TestHardBreak(t *testing.T) {
	for _, tc := range []struct {
		name, before string // before the line end
		col          int    // of the line break, 0 for a soft break
		text         string // of the text before it
	}{
		{"nothing", `a`, 0, `a`},
		{"one space", `a `, 0, `a`},
		{"two spaces", `a  `, 2, `a`},
		{"three spaces", `a   `, 2, `a`},
		{"seven spaces", `a       `, 2, `a`},
		{"backslash", `a\`, 2, `a`},
		{"two backslashes", `a\\`, 0, `a\`},
		{"three backslashes", `a\\\`, 4, `a\`},
		{"four backslashes", `a\\\\`, 0, `a\\`},
		{"backslash and a space", `a\ `, 0, `a\`},
		{"backslash and two spaces", `a\  `, 3, `a\`},
		{"tab", "a\t", 0, `a`},
		{"two tabs", "a\t\t", 0, `a`},
		{"two spaces and a tab", "a  \t", 0, `a`},
		{"tab and a space", "a\t ", 0, `a`},
		{"space, tab and space", "a \t ", 0, `a`},
		{"tab and two spaces", "a\t  ", 3, `a`},
		{"space, tab and two spaces", "a \t  ", 4, `a`},
		{"escaped star and two spaces", `a\*  `, 4, `a*`},
		{"non-ASCII", `ж  `, 3, `ж`}, // columns count bytes
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := []string{"Document @t.md:1:1", "  Paragraph @t.md:1:1"}
			if tc.col == 0 {
				want = append(want, fmt.Sprintf("    Text %q @t.md:1:1", tc.text+"\nb"))
			} else {
				want = append(want, fmt.Sprintf("    Text %q @t.md:1:1", tc.text),
					fmt.Sprintf("    LineBreak @t.md:1:%d", tc.col), `    Text "b" @t.md:2:1`)
			}
			checkPositions(t, tc.before+"\nb", lines(want...))
		})
	}
}

// Acceptance: breaks in every place where a paragraph or its text can be, both forms alike.
func TestHardBreakPlaces(t *testing.T) {
	ab := [][]string{txt("a"), br(), txt("b")}
	p := pOf(ab...)
	for _, form := range []struct{ name, end string }{{"spaces", "  \n"}, {"backslash", "\\\n"}} {
		t.Run(form.name, func(t *testing.T) {
			var tests []mathErrCase
			add := func(name, src, tree string) {
				tests = append(tests, mathErrCase{name, strings.ReplaceAll(src, "|", form.end), tree, nil})
			}
			add("emphasis", "*a|b*", docOf(pOf(italic(ab...))))
			add("bold", "**a|b**", docOf(pOf(bold(ab...))))
			add("underline", "__a|b__", docOf(pOf(underlined(ab...))))
			add("nested emphasis", "**x *a|b***", docOf(pOf(bold(txt("x "), italic(ab...)))))
			add("after emphasis", "*a*|b", docOf(pOf(italic(txt("a")), br(), txt("b"))))
			add("before emphasis", "a|*b*", docOf(pOf(txt("a"), br(), italic(txt("b")))))
			add("after inline code", "`a`|b", docOf(pOf(node(`Code "a"`), br(), txt("b"))))
			add("before inline code", "a|`b`", docOf(pOf(txt("a"), br(), node(`Code "b"`))))
			add("after inline math", "$a$|b", docOf(pOf(node(`MathInline "a"`), br(), txt("b"))))
			add("before inline math", "a|$b$", docOf(pOf(txt("a"), br(), node(`MathInline "b"`))))
			add("after a citation", "[@k]|b", docOf(pOf(cite("k"), br(), txt("b"))))
			add("after a cross-reference", "{@eq:x}|b", docOf(pOf(node(`Ref "eq:x"`), br(), txt("b"))))
			add("after an index term", "[a]{.idx}|b", docOf(pOf(termT("a"), br(), txt("b"))))
			add("after a footnote reference", "a[^1]|b\n\n[^1]: n", docOf(pOf(txt("a"), fn("1", txt("n")), br(), txt("b"))))

			add("several", "a|b|c", docOf(pOf(txt("a"), br(), txt("b"), br(), txt("c"))))
			add("hard, then soft", "a|b\nc", docOf(pOf(txt("a"), br(), txt("b\nc"))))
			add("indented next line", "a|   b", docOf(p))
			add("tab before the next line", "a|\tb", docOf(p))
			add("next line looks like a thematic break", "a|***", docOf(pOf(txt("a"), br(), txt("***"))))

			add("list item", "- a|  b", docOf(item(p)))
			add("later paragraph of an item", "- x\n\n  a|  b", docOf(item(pText("x"), p)))
			add("lazy line in an item", "- a|b", docOf(item(p)))
			add("blockquote", "> a|> b", docOf(node("Blockquote", p)))
			add("lazy line in a blockquote", "> a|b", docOf(node("Blockquote", p)))
			add("list item in a blockquote", "> - a|>   b", docOf(node("Blockquote", item(p))))
			add("div", "::: {.n}\na|b\n:::", docOf(node("Div {.n}", p)))
			add("footnote definition", "x[^1]\n\n[^1]: a|  b", docOf(pOf(txt("x"), fn("1", ab...))))
			checkCRLF(t, tests)
		})
	}
}

// The position of a break in containers and after elements that are not text.
func TestHardBreakPositions(t *testing.T) {
	src := "- `a`   \n  *b\\\n  c*\n\n> $a$\\\n> [b  \n> c]{.idx}\n"
	checkPositions(t, src, lines(
		"Document @t.md:1:1",
		"  List bullet @t.md:1:1",
		"    ListItem @t.md:1:1",
		"      Paragraph @t.md:1:3",
		`        Code "a" @t.md:1:3`,
		"        LineBreak @t.md:1:6",
		"        Emphasis @t.md:2:3",
		`          Text "b" @t.md:2:4`,
		"          LineBreak @t.md:2:5",
		`          Text "c" @t.md:3:3`,
		"  Blockquote @t.md:5:1",
		"    Paragraph @t.md:5:3",
		`      MathInline "a" @t.md:5:3`,
		"      LineBreak @t.md:5:6",
		"      IndexTerm @t.md:6:3",
		`        Text "b" @t.md:6:4`,
		"        LineBreak @t.md:6:5",
		`        Text "c" @t.md:7:3`,
	))
}

// Acceptance: at the end of a paragraph neither form is a break: spaces are dropped, and a
// backslash is literal text. A heading is one line, so it has none either.
func TestHardBreakAtParagraphEnd(t *testing.T) {
	for _, form := range []struct{ name, end, text string }{{"spaces", "a  ", "a"}, {"backslash", `a\`, `a\`}} {
		t.Run(form.name, func(t *testing.T) {
			a, b := pText(form.text), pText("b")
			var tests []mathErrCase
			add := func(name, src, tree string) {
				tests = append(tests, mathErrCase{name, strings.ReplaceAll(src, "|", form.end), tree, nil})
			}
			add("end of file", "|", docOf(a))
			add("line end at the end of file", "|\n", docOf(a))
			add("blank line", "|\n\nb", docOf(a, b))
			add("before a heading", "|\n# b", docOf(a, h1(txt("b"))))
			add("before a list", "|\n- b", docOf(a, item(b)))
			add("before a blockquote", "|\n> b", docOf(a, node("Blockquote", b)))
			add("before code", "|\n```\n```", docOf(a, node(`CodeBlock lang="" text=""`)))
			add("before raw Typst", "|\n```{=typst}\n```", docOf(a, raw("")))
			add("before display math", "|\n$$ b $$", docOf(a, node(`MathDisplay {} "b"`)))
			add("before a directive", "|\n{toc}", docOf(a, node("Directive toc []")))
			add("before a div", "|\n::: {.n}\nb\n:::", docOf(a, node("Div {.n}", b)))
			add("end of a div", "::: {.n}\n|\n:::", docOf(node("Div {.n}", a)))
			add("end of an item", "- |\n- b", docOf(node("List bullet", node("ListItem", a), node("ListItem", b))))
			add("end of a footnote definition", "x[^1]\n\n[^1]: |\n\nb", docOf(pOf(txt("x"), fn("1", txt(form.text))), b))
			add("last line after a break", "x  \n|", docOf(pOf(txt("x"), br(), txt(form.text))))
			add("heading", "# |\nb", docOf(h1(txt(form.text)), b))
			checkCRLF(t, tests)
		})
	}
}

// Acceptance: a line end inside inline code, inline math or a citation follows the rules of
// that element.
func TestHardBreakInsideElements(t *testing.T) {
	checkDivs(t, []divCase{
		{"code, spaces", "`a  \nb`", docOf(pOf(node(`Code "a   b"`)))},
		{"code, backslash", "`a\\\nb`", docOf(pOf(node(`Code "a\\ b"`)))},
		{"math, spaces", "$a  \nb$", docOf(pOf(node(`MathInline "a  \nb"`)))},
		{"math, backslash", "$a \\\nb$", docOf(pOf(node(`MathInline "a \\\nb"`)))},
		{"citation, spaces", "[@a;  \n@b]", docOf(pOf(cite("a", "b")))},
		{"citation, spaces before the separator", "[@a  \n; @b]", docOf(pOf(cite("a", "b")))},
	})
}

// Acceptance: an index term may hold hard breaks. They are white space, so a term with
// nothing else is empty.
func TestIndexTermHardBreak(t *testing.T) {
	var tests []mathErrCase
	for _, form := range []struct{ name, end string }{{"spaces", "  \n"}, {"backslash", "\\\n"}} {
		add := func(name, src, tree string, want []string) {
			tests = append(tests, mathErrCase{name + ", " + form.name, strings.ReplaceAll(src, "|", form.end), tree, want})
		}
		add("between words", "[a|b]{.idx}", docOf(pOf(term(txt("a"), br(), txt("b")))), nil)
		add("in emphasis", "[*a|b*]{.idx}", docOf(pOf(term(italic(txt("a"), br(), txt("b"))))), nil)
		add("next to emphasis", "[*a*|**b**]{.idx}", docOf(pOf(term(italic(txt("a")), br(), bold(txt("b"))))), nil)
		add("at the start", "x [|a]{.idx}", docOf(pOf(txt("x "), term(br(), txt("a")))), nil)
		add("at the end", "x [a|]{.idx}", docOf(pOf(txt("x "), term(txt("a"), br()))), nil)
		add("only a break", "x [|]{.idx}", "", at(codeIndex, "1:3"))
		add("breaks and spaces", "x [|&#32;|]{.idx}", "", at(codeIndex, "1:3"))
	}
	checkTerms(t, tests)
	checkCRLF(t, tests)
}

// A backslash before a break escapes nothing on the next line, also when that line starts
// with an escape of its own.
func TestHardBreakBeforeEscape(t *testing.T) {
	var tests []mathErrCase
	for _, end := range []string{`\\\`, `\  `} {
		want := func(next []string) string { return docOf(pOf(txt(`a\`), br(), next)) }
		tests = append(tests,
			mathErrCase{end + " escaped star", "a" + end + "\n\\*b", want(txt("*b")), nil},
			mathErrCase{end + " emphasis", "a" + end + "\n*b*", want(italic(txt("b"))), nil})
	}
	checkCRLF(t, tests)
}
