package md

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 012: Markdown core blocks (doc 03). Invariant tests are in
// inv_test.go.

// update rewrites the golden files: go test ./internal/md -update
var update = flag.Bool("update", false, "rewrite golden files in testdata/golden")

// check compares the dump of src (without positions) to want.
func check(t *testing.T, src, want string) {
	t.Helper()
	doc := mustParse(t, src, "t.md")
	if got := dump(doc, false); got != want {
		t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, want)
	}
}

// Acceptance: positions are correct on a multi-paragraph fixture. The golden
// file was written by hand from the fixture; do not regenerate it with
// -update unless the position rules in this comment change.
// Rules: 1-based line and byte column; a block starts at its first
// non-whitespace character (for a heading or list item: the marker; for a
// blockquote: the `>`; for a code block: the opening fence); inline nodes
// start at their first character (emphasis: the opening delimiter); the
// document is at file:1:1; Pos.File is the name passed to Parse.
func TestPositions(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "positions.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse(src, "positions.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := dump(doc, true)
	golden := filepath.Join("testdata", "golden", "positions.txt")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden file missing: %v", err)
	}
	if got != string(want) {
		t.Errorf("positions mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
	// Every node, including ones the dump merges, has a real position.
	ir.Walk(doc, func(n ir.Node) bool {
		p := n.Position()
		if p.File != "positions.md" || p.Line < 1 || p.Col < 1 {
			t.Errorf("%T has bad position %q", n, p.String())
		}
		return true
	})
}

func TestHeadings(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"# A", lines("Document", "  Heading level=1", "    Text \"A\"")},
		{"## B", lines("Document", "  Heading level=2", "    Text \"B\"")},
		{"### C", lines("Document", "  Heading level=3", "    Text \"C\"")},
		{"#### D", lines("Document", "  Heading level=4", "    Text \"D\"")},
		{"##### E", lines("Document", "  Heading level=5", "    Text \"E\"")},
		{"###### F", lines("Document", "  Heading level=6", "    Text \"F\"")},
		{"####### G", lines("Document", "  Paragraph", "    Text \"####### G\"")},
		{"#H", lines("Document", "  Paragraph", "    Text \"#H\"")},
		{"## Two *words*", lines("Document", "  Heading level=2", "    Text \"Two \"", "    Emphasis", "      Text \"words\"")},
		{"# Title\n\nBody", lines("Document", "  Heading level=1", "    Text \"Title\"", "  Paragraph", "    Text \"Body\"")},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) { check(t, tc.src, tc.want) })
	}
}

// `__x__` is underline in this dialect, not bold (doc 03, Elements).
func TestEmphasis(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"star italic", "*it*", lines("Document", "  Paragraph", "    Emphasis", "      Text \"it\"")},
		{"underscore italic", "_it_", lines("Document", "  Paragraph", "    Emphasis", "      Text \"it\"")},
		{"bold", "**b**", lines("Document", "  Paragraph", "    Strong", "      Text \"b\"")},
		{"underline", "__u__", lines("Document", "  Paragraph", "    Underline", "      Text \"u\"")},
		{"underline in text", "a __u__ b", lines("Document", "  Paragraph",
			"    Text \"a \"", "    Underline", "      Text \"u\"", "    Text \" b\"")},
		{"bold and underline", "**b** and __u__", lines("Document", "  Paragraph",
			"    Strong", "      Text \"b\"", "    Text \" and \"", "    Underline", "      Text \"u\"")},
		{"italic inside underline", "__*x*__", lines("Document", "  Paragraph",
			"    Underline", "      Emphasis", "        Text \"x\"")},
		{"intraword underscores stay text", "snake__case__name", lines("Document", "  Paragraph",
			"    Text \"snake__case__name\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}
}

func TestNestedLists(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"dash", "- a\n- b", lines("Document", "  List bullet",
			"    ListItem", "      Paragraph", "        Text \"a\"",
			"    ListItem", "      Paragraph", "        Text \"b\"")},
		{"star", "* a", lines("Document", "  List bullet",
			"    ListItem", "      Paragraph", "        Text \"a\"")},
		{"ordered in bullet", "- a\n  1. b\n  2. c", lines("Document", "  List bullet",
			"    ListItem", "      Paragraph", "        Text \"a\"",
			"      List ordered start=1",
			"        ListItem", "          Paragraph", "            Text \"b\"",
			"        ListItem", "          Paragraph", "            Text \"c\"")},
		{"bullet in ordered", "1) a\n   - b", lines("Document", "  List ordered start=1",
			"    ListItem", "      Paragraph", "        Text \"a\"",
			"      List bullet",
			"        ListItem", "          Paragraph", "            Text \"b\"")},
		{"lazy continuation indented by a tab", "\t- a\n\tmore", docOf(item(pText("a\nmore")))},
		{"emphasis in item", "- *x*", lines("Document", "  List bullet",
			"    ListItem", "      Paragraph", "        Emphasis", "          Text \"x\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}
}

// Ordered list start number is kept (doc 05, Ordered lists).
func TestOrderedListStart(t *testing.T) {
	tests := []struct {
		src   string
		start int
	}{
		{"1. a", 1},
		{"3. a\n4. b", 3},
		{"0) a", 0},
		{"7) a", 7},
		{"12. a\n1. b", 12},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			if len(doc.Children) != 1 {
				t.Fatalf("got %d blocks, want 1\n%s", len(doc.Children), dump(doc, false))
			}
			l, ok := doc.Children[0].(*ir.List)
			if !ok || !l.Ordered {
				t.Fatalf("got %s, want an ordered list", dump(doc, false))
			}
			if l.Start != tc.start {
				t.Errorf("Start = %d, want %d", l.Start, tc.start)
			}
		})
	}
}

func TestFencedCode(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"backticks with lang", "```go\nfmt.Println(1)\n```",
			lines("Document", `  CodeBlock lang="go" text="fmt.Println(1)\n"`)},
		{"tildes no lang", "~~~\nplain\n~~~",
			lines("Document", `  CodeBlock lang="" text="plain\n"`)},
		{"lang is first word of info", "```python extra\nx\n```",
			lines("Document", `  CodeBlock lang="python" text="x\n"`)},
		{"whitespace kept", "```\n    indented\n\tTab\n```",
			lines("Document", `  CodeBlock lang="" text="    indented\n\tTab\n"`)},
		{"markdown not parsed", "```\n# not a heading\n*x* __y__\n```",
			lines("Document", `  CodeBlock lang="" text="# not a heading\n*x* __y__\n"`)},
		{"empty", "```\n```",
			lines("Document", `  CodeBlock lang="" text=""`)},
		{"indented fence", "  ```\n  a\n  ```",
			lines("Document", `  CodeBlock lang="" text="a\n"`)},
		// Only the fence's own indentation is removed.
		{"content deeper and shallower than the fence", "  ```\n    a\n  b\n c\nd\n  ```",
			docOf(node(`CodeBlock lang="" text="  a\nb\nc\nd\n"`))},
		{"fence indented by four spaces", "    ```\n      a\n    b\n    ```",
			docOf(node(`CodeBlock lang="" text="  a\nb\n"`))},
		{"indented fence in item", "- x\n\n    ```\n      a\n    b\n    ```",
			docOf(item(pText("x"), node(`CodeBlock lang="" text="  a\nb\n"`)))},
		{"between paragraphs", "p\n\n```\nc\n```\n\nq",
			lines("Document", "  Paragraph", "    Text \"p\"",
				`  CodeBlock lang="" text="c\n"`,
				"  Paragraph", "    Text \"q\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}
}

// codeCodeUnclosed is written out so the tests pin the public code.
const codeCodeUnclosed = "E-SRC-CODE-UNCLOSED"

// A code block still open at the end of its container or file is an error at
// its opening fence, and stays in the IR with its content (doc 03, Elements).
// Unclosed raw blocks are in raw_test.go, a code block in a div in
// divs_test.go.
func TestFencedCodeUnclosed(t *testing.T) {
	code := func(lang, text string) []string {
		return node(fmt.Sprintf("CodeBlock lang=%q text=%q", lang, text))
	}
	checkMathErrors(t, []mathErrCase{
		{"end of file", "x\n\n  ```go\n  a\n\n  b\n", docOf(pText("x"), code("go", "a\n\nb\n")), at(codeCodeUnclosed, "3:3")},
		{"tildes", "~~~\na\n", docOf(code("", "a\n")), at(codeCodeUnclosed, "1:1")},
		{"opening line only", "```", docOf(code("", "")), at(codeCodeUnclosed, "1:1")},
		{"opening line only, with language", "```go\n", docOf(code("go", "")), at(codeCodeUnclosed, "1:1")},
		{"closing line too short", "````\na\n```\n", docOf(code("", "a\n```\n")), at(codeCodeUnclosed, "1:1")},
		{"closing line of tildes", "```\na\n~~~\n", docOf(code("", "a\n~~~\n")), at(codeCodeUnclosed, "1:1")},
		{"closing line of backticks", "~~~\na\n```\n", docOf(code("", "a\n```\n")), at(codeCodeUnclosed, "1:1")},
		{"text after the closing run", "```\na\n``` b\n", docOf(code("", "a\n``` b\n")), at(codeCodeUnclosed, "1:1")},
		{"end of item", "- ```\n  a\nb", docOf(item(code("", "a\n")), pText("b")), at(codeCodeUnclosed, "1:3")},
		{"next item", "- ```\n  a\n- b", docOf(node("List bullet",
			node("ListItem", code("", "a\n")), node("ListItem", pText("b")))), at(codeCodeUnclosed, "1:3")},
		{"end of quote", "> ```\n> a\nb", docOf(node("Blockquote", code("", "a\n")), pText("b")), at(codeCodeUnclosed, "1:3")},
		// The second fence is outside the item, so it opens a new block.
		{"closing line outside the item", "- ```\n  a\n```\n", docOf(item(code("", "a\n")), code("", "")),
			[]string{codeCodeUnclosed + "@1:3", codeCodeUnclosed + "@3:1"}},

		{"closed", "```go\na\n```\n", docOf(code("go", "a\n")), nil},
		{"closed without a final newline", "~~~\na\n~~~", docOf(code("", "a\n")), nil},
		{"closed by a longer run", "```\na\n`````\n", docOf(code("", "a\n")), nil},
		{"closed, empty", "```\n```\n", docOf(code("", "")), nil},
		{"closed in item", "- ```\n  a\n  ```\n", docOf(item(code("", "a\n"))), nil},
		{"closed in quote", "> ```\n> a\n> ```\n", docOf(node("Blockquote", code("", "a\n"))), nil},
	})
}

func TestBlockquote(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"one paragraph", "> a", lines("Document", "  Blockquote",
			"    Paragraph", "      Text \"a\"")},
		{"two paragraphs", "> a\n>\n> b", lines("Document", "  Blockquote",
			"    Paragraph", "      Text \"a\"",
			"    Paragraph", "      Text \"b\"")},
		{"indented by four spaces", "    > a\n    > b", docOf(node("Blockquote", pText("a\nb")))},
		{"heading inside", "> # H", lines("Document", "  Blockquote",
			"    Heading level=1", "      Text \"H\"")},
		{"list inside", "> - x", lines("Document", "  Blockquote",
			"    List bullet", "      ListItem", "        Paragraph", "          Text \"x\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}

	// ir.Walk must descend into a blockquote.
	doc := mustParse(t, "> a", "t.md")
	found := false
	ir.Walk(doc, func(n ir.Node) bool {
		if txt, ok := n.(*ir.Text); ok && txt.Value == "a" {
			found = true
		}
		return true
	})
	if !found {
		t.Error("ir.Walk did not visit the text inside a blockquote")
	}
}

func TestEmptyInput(t *testing.T) {
	doc := mustParse(t, "", "empty.md")
	if len(doc.Children) != 0 {
		t.Errorf("got %d blocks, want 0", len(doc.Children))
	}
	if want := (ir.Pos{File: "empty.md", Line: 1, Col: 1}); doc.Pos != want {
		t.Errorf("document Pos = %v, want %v", doc.Pos, want)
	}
}

// Inline code (doc 03, Elements): a CommonMark code span becomes ir.Code
// with its verbatim text; no emphasis, math, attributes or escapes are read
// inside it. Its position is the opening backtick.
func TestInlineCode(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"simple", "`x`", lines("Document", "  Paragraph", "    Code \"x\"")},
		{"emphasis not parsed", "`*x*`", lines("Document", "  Paragraph", "    Code \"*x*\"")},
		{"underline not parsed", "`__x__`", lines("Document", "  Paragraph", "    Code \"__x__\"")},
		{"double backticks", "``a ` b``", lines("Document", "  Paragraph", "    Code \"a ` b\"")},
		{"one space stripped each side", "`` `x` ``", lines("Document", "  Paragraph", "    Code \"`x`\"")},
		{"backslash kept", "`a\\*b`", lines("Document", "  Paragraph", "    Code \"a\\\\*b\"")},
		{"entity kept", "`&amp;`", lines("Document", "  Paragraph", "    Code \"&amp;\"")},
		{"dollars kept", "`$x$`", lines("Document", "  Paragraph", "    Code \"$x$\"")},
		{"braces kept", "`{#sec:x}`", lines("Document", "  Paragraph", "    Code \"{#sec:x}\"")},
		{"line ending becomes space", "`a\nb`", lines("Document", "  Paragraph", "    Code \"a b\"")},
		{"in text", "a `x` b", lines("Document", "  Paragraph",
			"    Text \"a \"", "    Code \"x\"", "    Text \" b\"")},
		{"inside emphasis", "*a `b` c*", lines("Document", "  Paragraph",
			"    Emphasis", "      Text \"a \"", "      Code \"b\"", "      Text \" c\"")},
		{"in list item", "- `x`", lines("Document", "  List bullet",
			"    ListItem", "      Paragraph", "        Code \"x\"")},
		{"in heading", "# `x`", lines("Document", "  Heading level=1", "    Code \"x\"")},
		{"unmatched backtick is text", "a `x", lines("Document", "  Paragraph", "    Text \"a `x\"")},
		{"unequal runs are text", "``x`", lines("Document", "  Paragraph", "    Text \"``x`\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}

	t.Run("positions", func(t *testing.T) {
		doc := mustParse(t, "ab `x` *c*\n``y``", "t.md")
		want := lines(
			"Document @t.md:1:1",
			"  Paragraph @t.md:1:1",
			"    Text \"ab \" @t.md:1:1",
			"    Code \"x\" @t.md:1:4",
			"    Text \" \" @t.md:1:7",
			"    Emphasis @t.md:1:8",
			"      Text \"c\" @t.md:1:9",
			"    Text \"\\n\" @t.md:1:11",
			"    Code \"y\" @t.md:2:1")
		if got := dump(doc, true); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

// CommonMark constructs not in the dialect (doc 03): thematic breaks, setext
// headings, HTML blocks, inline HTML, links, autolinks and link reference
// definitions are not recognised; their source characters stay literal
// paragraph text. More setext and `* * *` cases are in literal_lines_test.go.
func TestDisabledConstructs(t *testing.T) {
	para := func(texts ...string) string {
		ls := []string{"Document"}
		for _, s := range texts {
			ls = append(ls, "  Paragraph", fmt.Sprintf("    Text %q", s))
		}
		return lines(ls...)
	}
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"thematic break dashes", "a\n\n---", para("a", "---")},
		{"thematic break stars", "***", para("***")},
		{"thematic break underscores", "___", para("___")},
		{"thematic break long", "a\n\n-----", para("a", "-----")},
		{"thematic break spaced stars", "* * *", para("* * *")},
		{"thematic break spaced dashes", "- - -", para("- - -")},
		{"setext heading level 2", "T\n---", para("T\n---")},
		{"setext heading level 1", "T\n===", para("T\n===")},
		{"html block", "<div>x</div>", para("<div>x</div>")},
		{"html block multi-line", "<div>\nx\n</div>", para("<div>\nx\n</div>")},
		{"html comment", "<!-- c -->", para("<!-- c -->")},
		{"inline html", "a <b>x</b>", para("a <b>x</b>")},
		{"inline link", "[t](url)", para("[t](url)")},
		{"inline link with title", "see [t](/u \"T\") now", para("see [t](/u \"T\") now")},
		{"autolink", "<https://x.org>", para("<https://x.org>")},
		{"email autolink", "<a@b.org>", para("<a@b.org>")},
		{"link reference definition", "[r]: /u", para("[r]: /u")},
		{"reference link and definition", "[t][r]\n\n[r]: /u", para("[t][r]", "[r]: /u")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.src, tc.want) })
	}
}

// bom is a UTF-8 byte order mark.
const bom = "\ufeff"

// A byte order mark at the start of a content file is ignored: the tree,
// the positions and the errors are as if it were not there (doc 03).
func TestByteOrderMarkIgnored(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"directive", "{pages format=roman start=1}\n"},
		{"heading", "# H\n"},
		{"div", "::: {.a}\nx\n:::\n"},
		{"list", "- a\n"},
		{"paragraph", "p\n"},
		{"invalid directive", "{foo}\n"},
		{"only a mark", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantDoc, _, wantErrs := parseLabels(t, tc.src, "t.md")
			gotDoc, _, gotErrs := parseLabels(t, bom+tc.src, "t.md")
			if got, want := dumpDivs(gotDoc, true), dumpDivs(wantDoc, true); got != want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", bom+tc.src, got, want)
			}
			if got, want := fmt.Sprint(gotErrs), fmt.Sprint(wantErrs); got != want {
				t.Errorf("source: %q\nerrors = %s, want %s", bom+tc.src, got, want)
			}
		})
	}

	// Literal expectations, independent of the parse without the mark.
	t.Run("error position", func(t *testing.T) {
		oneError(t, bom+"{foo}\n", 1, 1)
	})
	t.Run("column after a tab", func(t *testing.T) {
		doc := mustParse(t, bom+"\t{toc}\n", "t.md")
		want := lines("Document @t.md:1:1", "  Directive toc [] @t.md:1:2")
		if got := dump(doc, true); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

// Only one mark, and only at the start of the file, is ignored. Anywhere
// else U+FEFF is an ordinary character, so it also keeps a marker literal.
func TestByteOrderMarkElsewhereIsText(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"second mark", bom + bom + "# H\n", lines(
			"Document @t.md:1:1",
			"  Paragraph @t.md:1:1", "    Text "+fmt.Sprintf("%q", bom+"# H")+" @t.md:1:1")},
		{"later line", "p\n\n" + bom + "{toc}\n", lines(
			"Document @t.md:1:1",
			"  Paragraph @t.md:1:1", `    Text "p" @t.md:1:1`,
			"  Paragraph @t.md:3:1", "    Text "+fmt.Sprintf("%q", bom+"{toc}")+" @t.md:3:1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := dump(mustParse(t, tc.src, "t.md"), true); got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}
}
