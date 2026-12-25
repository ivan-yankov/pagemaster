package md

import (
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 015: block directives (doc 03, Block directives and
// Attributes). They use only the public parse functions and ir.Directive,
// whose Args are the items after the name, in source order.

// codeDirective is written out so the tests pin the public code.
const codeDirective = "E-SRC-DIRECTIVE"

// directives returns every directive of the document in order.
func directives(doc *ir.Document) []*ir.Directive {
	var out []*ir.Directive
	ir.Walk(doc, func(n ir.Node) bool {
		if d, ok := n.(*ir.Directive); ok {
			out = append(out, d)
		}
		return true
	})
	return out
}

// oneError parses src and returns its only error, which must be
// E-SRC-DIRECTIVE at line:col of t.md.
func oneError(t *testing.T, src string, line, col int) *config.Error {
	t.Helper()
	_, _, errs := parseLabels(t, src, "t.md")
	if len(errs) != 1 {
		t.Fatalf("source: %q\ngot %d errors %v, want 1", src, len(errs), errs)
	}
	e := errs[0]
	if e.File != "t.md" || e.Line != line || e.Col != col {
		t.Errorf("error at %s:%d:%d, want t.md:%d:%d", e.File, e.Line, e.Col, line, col)
	}
	if e.Code != codeDirective {
		t.Errorf("error code = %q, want %q", e.Code, codeDirective)
	}
	return e
}

// Acceptance: each directive parses with valid arguments.
func TestDirectiveValid(t *testing.T) {
	tests := []struct {
		src, name, args string // args joined with one space
	}{
		{"{pagebreak}", "pagebreak", ""},
		{"{continue}", "continue", ""},
		{"{toc}", "toc", ""},
		{"{lof}", "lof", ""},
		{"{lot}", "lot", ""},
		{"{bibliography}", "bibliography", ""},
		{"{index}", "index", ""},
		{"{appendix}", "appendix", ""},
		{"{pages format=roman start=1}", "pages", "format=roman start=1"},
		{"{layout landscape}", "layout", "landscape"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, "p\n\n"+tc.src+"\n\nq\n", "t.md")
			ds := directives(doc)
			if len(ds) != 1 || len(doc.Children) != 3 || doc.Children[1] != ir.Node(ds[0]) {
				t.Fatalf("want one directive between two paragraphs, got:\n%s", dump(doc, true))
			}
			d := ds[0]
			if d.Name != tc.name || strings.Join(d.Args, " ") != tc.args {
				t.Errorf("got %s %q, want %s %q", d.Name, d.Args, tc.name, tc.args)
			}
			if want := (ir.Pos{File: "t.md", Line: 3, Col: 1}); d.Pos != want {
				t.Errorf("position = %s, want %s", d.Pos, want)
			}
		})
	}

	// {colbreak} belongs inside a columns div.
	checkDivs(t, []divCase{
		{"colbreak", "::: {.columns n=2}\nx\n\n{colbreak}\n\ny\n:::\n", lines(
			"Document",
			"  Div {.columns n=2}",
			"    Paragraph", `      Text "x"`,
			"    Directive colbreak []",
			"    Paragraph", `      Text "y"`)},
	})
}

// Acceptance: an unknown directive gives E-SRC-DIRECTIVE at its line,
// naming the directive.
func TestDirectiveUnknown(t *testing.T) {
	tests := []struct {
		name, src, word string
		line            int
	}{
		{"no args", "{foo}\n", "foo", 1},
		{"typo", "p\n\n{pagebrake}\n\nq\n", "pagebrake", 3},
		{"pair arg", "{foo k=v}\n", "foo", 1},
		{"word arg", "{foo bar}\n", "foo", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := oneError(t, tc.src, tc.line, 1)
			if !strings.Contains(e.Message, tc.word) {
				t.Errorf("message %q does not name %q", e.Message, tc.word)
			}
		})
	}

	// Errors are collected, not fail-fast.
	t.Run("two", func(t *testing.T) {
		_, _, errs := parseLabels(t, "{foo}\n\n{toc}\n\n{bar}\n", "t.md")
		got := strings.Join(divErrors(t, errs, "t.md"), ",")
		if want := codeDirective + "@1:1," + codeDirective + "@5:1"; got != want {
			t.Errorf("errors = %s, want %s", got, want)
		}
	})
}

// Acceptance: `{pagebreak odd}` is an E-SRC-DIRECTIVE error saying that it
// is reserved.
func TestDirectivePagebreakOddReserved(t *testing.T) {
	e := oneError(t, "p\n\n{pagebreak odd}\n", 3, 1)
	if !strings.Contains(e.Error(), "reserved for future use") {
		t.Errorf("error %q does not say 'reserved for future use'", e.Error())
	}
}

// Acceptance: `{pages ...}` validates format (arabic or roman) and start (a
// whole number from 1 to 9999). Both are required, once each, in any order.
func TestDirectivePagesArgs(t *testing.T) {
	valid := []string{
		"format=roman start=1",
		"format=arabic start=1",
		"format=arabic start=12",
		"start=1 format=roman",
		"format=roman start=9999",
		"format=roman start=007",
		"format=arabic start=0009999",
	}
	for _, args := range valid {
		t.Run("valid "+args, func(t *testing.T) {
			ds := directives(mustParse(t, "{pages "+args+"}\n", "t.md"))
			if len(ds) != 1 || ds[0].Name != "pages" || strings.Join(ds[0].Args, " ") != args {
				t.Errorf("directives = %v, want one pages with args %q", ds, args)
			}
		})
	}

	invalid := []struct {
		name, args, key string // key is the argument whose value is at fault, if any
	}{
		{"unknown format", "format=greek start=1", "format"},
		{"empty format", "format= start=1", "format"},
		{"word start", "format=roman start=abc", "start"},
		{"fractional start", "format=roman start=1.5", "start"},
		{"trailing text in start", "format=roman start=1x", "start"},
		{"empty start", "format=roman start=", "start"},
		{"format in capitals", "format=Roman start=1", "format"},
		{"zero start", "format=roman start=0", "start"},
		{"negative start", "format=roman start=-1", "start"},
		{"signed start", "format=roman start=+1", "start"},
		{"start above the limit", "format=roman start=10000", "start"},
		{"start above the limit, zeros", "format=arabic start=00010000", "start"},
		{"64-bit limit", "format=roman start=9223372036854775807", "start"},
		{"overflowing start", "format=roman start=99999999999999999999999999", "start"},
		{"no arguments", "", ""},
		{"only format", "format=roman", ""},
		{"only start", "start=1", ""},
		{"repeated format", "format=roman format=roman start=1", ""},
		{"repeated start", "format=roman start=1 start=2", ""},
		{"unknown key", "format=roman start=1 step=2", ""},
		{"key in capitals", "Format=roman start=1", ""},
		{"bare word", "format=roman start=1 x", ""},
		{"only bare words", "roman 1", ""},
	}
	for _, tc := range invalid {
		t.Run("invalid "+tc.name, func(t *testing.T) {
			e := oneError(t, "{"+strings.TrimSpace("pages "+tc.args)+"}\n", 1, 1)
			if !strings.Contains(e.Message, tc.key) {
				t.Errorf("message %q does not name %q", e.Message, tc.key)
			}
			if want := "use a whole number from 1 to 9999"; tc.key == "start" && !strings.HasPrefix(e.Hint, want) {
				t.Errorf("hint = %q, want %q", e.Hint, want)
			}
		})
	}
}

// Acceptance: `{-}` and `{#a}` on their own line are not directives. They
// have no element on their line to attach to, so they stay text; so does
// any other `{...}` whose first item is not a bare word.
func TestDirectiveNotAttributeSet(t *testing.T) {
	for _, set := range []string{
		"{-}", "{#a}", "{#sec:a}", "{.note}", "{k=v}", "{#a .b k=v -}",
		"{#a word}", "{k=v word}", "{}",
	} {
		t.Run(set, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, "p\n\n"+set+"\n\nq\n", "t.md")
			if len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			want := lines("Document",
				"  Paragraph", `    Text "p"`,
				"  Paragraph", `    Text "`+set+`"`,
				"  Paragraph", `    Text "q"`)
			if got := dump(doc, false); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if _, ok := labels.Lookup("sec:a"); ok {
				t.Error("a set on its own line registered a label")
			}
		})
	}

	// Attributes attach on the same line only.
	t.Run("line after a heading", func(t *testing.T) {
		doc, _, errs := parseLabels(t, "# T\n{-}\n", "t.md")
		if len(errs) != 0 || len(directives(doc)) != 0 {
			t.Fatalf("errors %v, tree:\n%s", errs, dump(doc, false))
		}
		if hs := headings(doc); len(hs) != 1 || hs[0].Attrs.Unnumbered {
			t.Errorf("want one numbered heading, got:\n%s", dump(doc, false))
		}
	})
}

// A directive takes the whole line, and only a line of its own: text next
// to it keeps it literal, and in a code block it is code.
func TestDirectiveWholeLine(t *testing.T) {
	checkDivs(t, []divCase{
		{"text before", "see {pagebreak}\n", lines(
			"Document", "  Paragraph", `    Text "see {pagebreak}"`)},
		{"text after", "{pagebreak} now\n", lines(
			"Document", "  Paragraph", `    Text "{pagebreak} now"`)},
		{"unknown name in text", "a {foo} b\n", lines(
			"Document", "  Paragraph", `    Text "a {foo} b"`)},
		{"escaped brace", "\\{pagebreak}\n", lines(
			"Document", "  Paragraph", `    Text "{pagebreak}"`)},
		{"code block", "```\n{pagebreak}\n{foo}\n```\n", lines(
			"Document", `  CodeBlock lang="" text="{pagebreak}\n{foo}\n"`)},
		{"between text lines", "p\n{pagebreak}\nq\n", lines(
			"Document",
			"  Paragraph", `    Text "p"`,
			"  Directive pagebreak []",
			"  Paragraph", `    Text "q"`)},
		{"consecutive lines", "{toc}\n{lof}\n{lot}\n", lines(
			"Document",
			"  Directive toc []", "  Directive lof []", "  Directive lot []")},
	})
}

// INV-SRC-4 with directives: a directive between two lists is another
// block, so they stay separate ({continue} relies on this, doc 03).
func TestINV_SRC_4_Directive(t *testing.T) {
	checkDivs(t, []divCase{
		{"continue", "1. a\n\n{continue}\n\n1. b\n", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem", "      Paragraph", `        Text "a"`,
			"  Directive continue []",
			"  List ordered start=1",
			"    ListItem", "      Paragraph", `        Text "b"`)},
	})
}

// checkDirectiveErrors compares the errors ("code@line:col", sorted) and the
// tree of every case: an invalid directive stays in the IR as written.
func checkDirectiveErrors(t *testing.T, tests []directiveErrCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "t.md")
			var want []string
			for _, at := range tc.at {
				want = append(want, codeDirective+"@"+at)
			}
			if got := divErrors(t, errs, "t.md"); strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("source: %q\nerrors = %v, want %v", tc.src, got, want)
			}
			if got := dumpDivs(doc, false); got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}
}

// directiveErrCase is a source, the "line:col" of each E-SRC-DIRECTIVE it
// must give, and its tree.
type directiveErrCase struct {
	name, src string
	at        []string
	want      string
}

// Missing, extra and malformed arguments ({pages} has its own test).
func TestDirectiveArgsInvalid(t *testing.T) {
	var tests []directiveErrCase
	for _, tc := range []struct{ src, want string }{
		{"{toc x}", `toc ["x"]`},
		{"{toc #a}", `toc ["#a"]`},
		{"{toc .a}", `toc [".a"]`},
		{"{toc -}", `toc ["-"]`},
		{"{toc k=v}", `toc ["k=v"]`},
		{"{pagebreak even}", `pagebreak ["even"]`},
		{"{layout}", `layout []`},
		{"{layout a b}", `layout ["a" "b"]`},
		{"{layout a=b}", `layout ["a=b"]`},
	} {
		tests = append(tests, directiveErrCase{tc.src, tc.src + "\n", []string{"1:1"},
			lines("Document", "  Directive "+tc.want)})
	}
	checkDirectiveErrors(t, tests)
}

// A name is a Unicode letter followed by letters, digits, `-` or `_`, and
// is case-sensitive. Any other first item leaves the line literal text.
func TestDirectiveNames(t *testing.T) {
	var unknown []directiveErrCase
	for _, name := range []string{
		"page-break", "page_break", "page2", "TOC", "Toc",
		"t\u043e\u0441", // Cyrillic look-alikes of o and c
	} {
		unknown = append(unknown, directiveErrCase{name, "{" + name + "}\n", []string{"1:1"},
			lines("Document", "  Directive "+name+" []")})
	}
	checkDirectiveErrors(t, unknown)

	var text []divCase
	for _, src := range []string{"{1}", "{2page}", "{-toc}", "{a, b}", "\\{toc}", "\\{foo}"} {
		text = append(text, divCase{"text " + src, src + "\n", lines(
			"Document", "  Paragraph", `    Text "`+strings.TrimPrefix(src, "\\")+`"`)})
	}
	checkDivs(t, text)
	// The line is text, so its emphasis marker is read (doc 03).
	checkMathErrors(t, []mathErrCase{
		{"text {_toc}", "{_toc}\n", docOf(pText("{_toc}")), at(codeEmphasis, "1:2")},
	})
}

// Spaces and tabs around the directive, just inside the braces and between
// the arguments are not significant; neither is the line ending.
func TestDirectiveWhitespace(t *testing.T) {
	toc := lines("Document", "  Directive toc []")
	pages := lines("Document", `  Directive pages ["format=roman" "start=1"]`)
	checkDivs(t, []divCase{
		{"spaces inside braces", "{ toc }\n", toc},
		{"tabs inside braces", "{\ttoc\t}\n", toc},
		{"tabs between args", "{pages\tformat=roman\tstart=1}\n", pages},
		{"mixed runs between args", "{ pages \t format=roman  \tstart=1 }\n", pages},
		{"trailing spaces", "{toc}   \n", toc},
		{"trailing tab", "{toc}\t\n", toc},
		{"no final newline", "{toc}", toc},
		{"trailing space, no final newline", "{toc} ", toc},
		{"CRLF", "{toc}\r\n{pages format=roman start=1}\r\n{layout a} \r\n", lines(
			"Document",
			"  Directive toc []",
			`  Directive pages ["format=roman" "start=1"]`,
			`  Directive layout ["a"]`)},
	})
	checkDirectiveErrors(t, []directiveErrCase{
		{"CRLF error", "{toc}\r\n{foo x}\r\n", []string{"2:1"}, lines(
			"Document", "  Directive toc []", `  Directive foo ["x"]`)},
		{"error inside padded braces", "{ foo\tx }\n", []string{"1:1"}, lines(
			"Document", `  Directive foo ["x"]`)},
	})
}

// INV-SRC-8 for directives: leading whitespace is not significant, and the
// directive is positioned at its `{`.
func TestINV_SRC_8_Directive(t *testing.T) {
	for _, tc := range []struct {
		name, indent string
		col          int
	}{
		{"none", "", 1},
		{"two spaces", "  ", 3},
		{"four spaces", "    ", 5},
		{"eight spaces", "        ", 9},
		{"tab", "\t", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, "p\n\n"+tc.indent+"{toc}\n\nq\n", "t.md")
			want := lines("Document",
				"  Paragraph", `    Text "p"`,
				"  Directive toc []",
				"  Paragraph", `    Text "q"`)
			if got := dump(doc, false); got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
			if got, want := directives(doc)[0].Pos, (ir.Pos{File: "t.md", Line: 3, Col: tc.col}); got != want {
				t.Errorf("directive at %s, want %s", got, want)
			}
		})
		t.Run(tc.name+", invalid", func(t *testing.T) {
			oneError(t, tc.indent+"{foo}\n", 1, tc.col)
		})
	}

	checkDivs(t, []divCase{
		{"indented after a paragraph line", "p\n    {toc}\n", lines(
			"Document", "  Paragraph", `    Text "p"`, "  Directive toc []")},
		{"in a blockquote", ">     {toc}\n> \t{lof}\n", lines(
			"Document", "  Blockquote", "    Directive toc []", "    Directive lof []")},
	})
}

// Containment follows INV-SRC-8: the content column decides whether a
// directive belongs to a list item, and it is never a lazy continuation.
func TestDirectiveContainers(t *testing.T) {
	list := []string{"  List bullet", "    ListItem", "      Paragraph", `        Text "a"`}
	doc := func(head []string, tail ...string) string {
		return lines(append(append([]string{"Document"}, head...), tail...)...)
	}
	inItem := doc(list, "      Directive toc []")
	afterList := doc(list, "  Directive toc []")
	quote := []string{"  Blockquote", "    Paragraph", `      Text "q"`}
	checkDivs(t, []divCase{
		{"list item", "- a\n\n  {toc}\n", inItem},
		{"list item, no blank line", "- a\n  {toc}\n", inItem},
		{"list item, deeper", "- a\n        {toc}\n", inItem},
		{"list item, tab", "- a\n\t{toc}\n", inItem},
		{"text after it in the item", "- a\n  {toc}\n  b\n", doc(list,
			"      Directive toc []", "      Paragraph", `        Text "b"`)},
		{"bullet marker line", "- {toc}\n", doc(nil,
			"  List bullet", "    ListItem", "      Directive toc []")},
		{"ordered marker line", "1. {toc}\n", doc(nil,
			"  List ordered start=1", "    ListItem", "      Directive toc []")},
		{"unindented after an item", "- a\n{toc}\n", afterList},
		{"one space after an item", "- a\n {toc}\n", afterList},
		{"unindented after a blank line", "- a\n\n{toc}\n", afterList},
		{"back in the outer item", "- a\n  - b\n  {toc}\n", doc(list,
			"      List bullet", "        ListItem", "          Paragraph", `            Text "b"`,
			"      Directive toc []")},
		{"blockquote", "> {toc}\n", doc(nil, "  Blockquote", "    Directive toc []")},
		{"blockquote, after text", "> q\n> {toc}\n", doc(quote, "    Directive toc []")},
		{"after a quote line", "> q\n{toc}\n", doc(quote, "  Directive toc []")},
		{"indented after a quote line", "> q\n    {toc}\n", doc(quote, "  Directive toc []")},
		{"div", "::: {.a}\n{toc}\n:::\n", doc(nil, "  Div {.a}", "    Directive toc []")},
		{"div, after text", "::: {.a}\nx\n{toc}\n:::\ny\n", doc(nil,
			"  Div {.a}", "    Paragraph", `      Text "x"`, "    Directive toc []",
			"  Paragraph", `    Text "y"`)},
	})

	t.Run("positions", func(t *testing.T) {
		for _, tc := range []struct {
			src       string
			line, col int
		}{
			{"- {toc}\n", 1, 3},
			{"- a\n\t{toc}\n", 2, 2},
			{"> {toc}\n", 1, 3},
			{"::: {.a}\n  {toc}\n:::\n", 2, 3},
		} {
			ds := directives(mustParse(t, tc.src, "t.md"))
			if len(ds) != 1 {
				t.Errorf("source: %q\ngot %d directives, want 1", tc.src, len(ds))
				continue
			}
			if want := (ir.Pos{File: "t.md", Line: tc.line, Col: tc.col}); ds[0].Pos != want {
				t.Errorf("source: %q\ndirective at %s, want %s", tc.src, ds[0].Pos, want)
			}
		}
	})
}

// No blank line is needed around a directive, but any other text on its
// line keeps the paragraph whole.
func TestDirectiveInterrupts(t *testing.T) {
	checkDivs(t, []divCase{
		{"several text lines", "a\nb\n{toc}\nc\nd\n", lines(
			"Document",
			"  Paragraph", `    Text "a\nb"`,
			"  Directive toc []",
			"  Paragraph", `    Text "c\nd"`)},
		{"consecutive in a paragraph", "p\n{toc}\n{lof}\nq\n", lines(
			"Document",
			"  Paragraph", `    Text "p"`,
			"  Directive toc []", "  Directive lof []",
			"  Paragraph", `    Text "q"`)},
		{"tab paragraph after it", "{toc}\n\tq\n", lines(
			"Document",
			"  Directive toc []",
			"  Paragraph indent", `    Text "q"`)},
		{"between headings", "# A\n{toc}\n# B\n", lines(
			"Document",
			"  Heading level=1", `    Text "A"`,
			"  Directive toc []",
			"  Heading level=1", `    Text "B"`)},
		{"other text on the line", "a\n{toc} b\nc\n", lines(
			"Document", "  Paragraph", `    Text "a\n{toc} b\nc"`)},
		{"two on one line", "{toc} {lof}\n", lines(
			"Document", "  Paragraph", `    Text "{toc} {lof}"`)},
		{"no closing brace", "{toc\n", lines(
			"Document", "  Paragraph", `    Text "{toc"`)},
	})
}

// A directive line in a fenced code block is code at any nesting, and an
// invalid one there is no error.
func TestDirectiveInCode(t *testing.T) {
	checkDivs(t, []divCase{
		{"tilde fence, indented line", "~~~\n  {toc}\n{foo}\n~~~\n", lines(
			"Document", `  CodeBlock lang="" text="  {toc}\n{foo}\n"`)},
		{"list item", "- a\n\n  ```\n  {foo}\n  ```\n  {toc}\n", lines(
			"Document",
			"  List bullet", "    ListItem",
			"      Paragraph", `        Text "a"`,
			`      CodeBlock lang="" text="{foo}\n"`,
			"      Directive toc []")},
		{"blockquote", "> ```\n> {foo}\n> ```\n", lines(
			"Document", "  Blockquote", `    CodeBlock lang="" text="{foo}\n"`)},
		{"div", "::: {.a}\n```\n{foo}\n```\n:::\n", lines(
			"Document", "  Div {.a}", `    CodeBlock lang="" text="{foo}\n"`)},
	})
}

// An invalid directive is still a block of its own with its name and
// arguments as written, so it separates its neighbours like a valid one.
func TestDirectiveInvalidStaysInTree(t *testing.T) {
	checkDirectiveErrors(t, []directiveErrCase{
		{"unknown with args", "p\n{Foo  Bar\tk=V #x}\nq\n", []string{"2:1"}, lines(
			"Document",
			"  Paragraph", `    Text "p"`,
			`  Directive Foo ["Bar" "k=V" "#x"]`,
			"  Paragraph", `    Text "q"`)},
		{"reserved", "{pagebreak odd}\n", []string{"1:1"}, lines(
			"Document", `  Directive pagebreak ["odd"]`)},
		{"bad pages", "{pages start=0 format=roman}\n", []string{"1:1"}, lines(
			"Document", `  Directive pages ["start=0" "format=roman"]`)},
		{"between two lists", "- a\n{foo}\n- b\n", []string{"2:1"}, lines(
			"Document",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "a"`,
			"  Directive foo []",
			"  List bullet", "    ListItem", "      Paragraph", `        Text "b"`)},
		{"in containers", "- {foo}\n\n> {bar}\n", []string{"1:3", "3:3"}, lines(
			"Document",
			"  List bullet", "    ListItem", "      Directive foo []",
			"  Blockquote", "    Directive bar []")},
	})
}

// A directive ends at the `}` matching its opening `{`. Braces inside its
// args are never valid, but the args stay in the IR as written.
func TestDirectiveBracesInArgs(t *testing.T) {
	var tests []directiveErrCase
	for _, tc := range []struct{ src, want string }{
		{"{layout {x}}", `layout ["{x}"]`},
		{"{toc {x}}", `toc ["{x}"]`},
		{"{pages format={roman} start=1}", `pages ["format={roman}" "start=1"]`},
		{"{layout a{b}}", `layout ["a{b}"]`},
		{"{layout {a b}}", `layout ["{a" "b}"]`},
		{"{foo {x}}", `foo ["{x}"]`},
		{"{layout {x}} \t", `layout ["{x}"]`},
	} {
		tests = append(tests, directiveErrCase{tc.src, tc.src + "\n", []string{"1:1"},
			lines("Document", "  Directive "+tc.want)})
	}
	checkDirectiveErrors(t, tests)
}

// Text after the matching `}` (even another `}`), a missing match, or a
// first item that is not a name makes the whole line ordinary text.
func TestDirectiveBracesText(t *testing.T) {
	var tests []divCase
	for _, src := range []string{
		"{layout a}}", "{toc}}", "{toc} text {x}", "{x} and {y}", "{a}b}",
		"{layout {a}", "{toc{x}}", "{{toc}}",
	} {
		tests = append(tests, divCase{src, src + "\n", lines(
			"Document", "  Paragraph", `    Text "`+src+`"`)})
	}
	checkDivs(t, tests)
}
