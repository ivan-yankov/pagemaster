package md

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 014: fenced divs (doc 03, Fenced divs, Attributes and
// Multi-file content; decision D-30). A line starting with three or more
// colons is a div fence or an error, never text; in a code block it is code.

// The error codes are written out so the tests pin the public codes.
const (
	codeDivSyntax   = "E-SRC-DIV-SYNTAX"
	codeDivUnclosed = "E-SRC-DIV-UNCLOSED"
	codeDivUnopened = "E-SRC-DIV-UNOPENED"
)

// dumpDivs is dump with ir.Div support: a div line is "Div {attrs}".
func dumpDivs(n ir.Node, withPos bool) string {
	var b strings.Builder
	var walk func(n ir.Node, depth int)
	walk = func(n ir.Node, depth int) {
		name, children := label(n), kids(n)
		if d, ok := n.(*ir.Div); ok {
			name, children = "Div "+fmtAttrs(d.Attrs), d.Children
		}
		b.WriteString(strings.Repeat("  ", depth) + name)
		if withPos {
			b.WriteString(" @" + n.Position().String())
		}
		b.WriteString("\n")
		for _, c := range mergeText(children) {
			walk(c, depth+1)
		}
	}
	walk(n, 0)
	return b.String()
}

// divCase is a source and its expected tree, without positions.
type divCase struct {
	name, src, want string
}

// checkDivs parses every case without errors and compares the trees.
func checkDivs(t *testing.T, tests []divCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := dumpDivs(mustParse(t, tc.src, "t.md"), false)
			if got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}
}

// divErrCase is a source and the errors it must give.
type divErrCase struct {
	name, src string
	want      []string // "code@line:col", sorted
}

// divErrors formats errs as sorted "code@line:col" strings and checks that
// each error names file.
func divErrors(t *testing.T, errs []*config.Error, file string) []string {
	t.Helper()
	var got []string
	for _, e := range errs {
		got = append(got, fmt.Sprintf("%s@%d:%d", e.Code, e.Line, e.Col))
		if e.File != file {
			t.Errorf("error file = %q, want %q", e.File, file)
		}
	}
	sort.Strings(got)
	return got
}

// checkDivErrors compares the errors of every case, and checks that no
// fence is left as text.
func checkDivErrors(t *testing.T, tests []divErrCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "ch1.md")
			got := divErrors(t, errs, "ch1.md")
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("source: %q\nerrors = %v, want %v", tc.src, got, tc.want)
			}
			ir.Walk(doc, func(n ir.Node) bool {
				if x, ok := n.(*ir.Text); ok && strings.Contains(x.Value, ":::") {
					t.Errorf("source: %q\nfence left as text %q at %s", tc.src, x.Value, x.Pos)
				}
				return true
			})
		})
	}
}

// Acceptance: class and attributes captured.
func TestDivAttrs(t *testing.T) {
	checkDivs(t, []divCase{
		{"class", "::: {.note}\nx\n:::\n", lines(
			"Document", "  Div {.note}", "    Paragraph", `      Text "x"`)},
		{"class and pair", "::: {.columns n=2}\nx\n:::\n", lines(
			"Document", "  Div {.columns n=2}", "    Paragraph", `      Text "x"`)},
		{"classes and pairs in source order", "::: {.b .a k=v j=w}\nx\n:::\n", lines(
			"Document", "  Div {.b .a k=v j=w}", "    Paragraph", `      Text "x"`)},
		{"no final newline", "::: {.note}\nx\n:::", lines(
			"Document", "  Div {.note}", "    Paragraph", `      Text "x"`)},
		{"siblings", "::: {.a}\nx\n:::\n::: {.b}\ny\n:::\n", lines(
			"Document",
			"  Div {.a}", "    Paragraph", `      Text "x"`,
			"  Div {.b}", "    Paragraph", `      Text "y"`)},
		{"text around stays outside", "p\n\n::: {.a}\nx\n:::\n\nq\n", lines(
			"Document",
			"  Paragraph", `    Text "p"`,
			"  Div {.a}", "    Paragraph", `      Text "x"`,
			"  Paragraph", `    Text "q"`)},
	})
}

// Acceptance: nested divs work. A closing line closes the innermost open div.
func TestDivNested(t *testing.T) {
	checkDivs(t, []divCase{
		{"two levels", "::: {.a}\np\n\n::: {.b n=2}\nx\n:::\n\nq\n:::\n\nr\n", lines(
			"Document",
			"  Div {.a}",
			"    Paragraph", `      Text "p"`,
			"    Div {.b n=2}", "      Paragraph", `        Text "x"`,
			"    Paragraph", `      Text "q"`,
			"  Paragraph", `    Text "r"`)},
		{"three levels without blank lines", "::: {.a}\n::: {.b}\n::: {.c}\nx\n:::\n:::\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Div {.b}",
			"      Div {.c}", "        Paragraph", `          Text "x"`)},
		{"siblings in a div", "::: {.a}\n::: {.b}\nx\n:::\n::: {.c}\ny\n:::\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Div {.b}", "      Paragraph", `        Text "x"`,
			"    Div {.c}", "      Paragraph", `        Text "y"`)},
		{"in a list item", "- p\n\n  ::: {.a}\n  x\n  :::\n", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph", `        Text "p"`,
			"      Div {.a}", "        Paragraph", `          Text "x"`)},
		{"in a blockquote", "> ::: {.a}\n> x\n> :::\n", lines(
			"Document",
			"  Blockquote",
			"    Div {.a}", "      Paragraph", `        Text "x"`)},
	})
}

// A div starts at its opening fence; its content keeps its own positions
// (position rules: see TestPositions).
func TestDivPositions(t *testing.T) {
	src := "p\n\n::: {.a}\n# H\n\n::: {.b}\nx *y*\n:::\n:::\n\nq\n"
	want := lines(
		"Document @t.md:1:1",
		"  Paragraph @t.md:1:1",
		`    Text "p" @t.md:1:1`,
		"  Div {.a} @t.md:3:1",
		"    Heading level=1 @t.md:4:1",
		`      Text "H" @t.md:4:3`,
		"    Div {.b} @t.md:6:1",
		"      Paragraph @t.md:7:1",
		`        Text "x " @t.md:7:1`,
		"        Emphasis @t.md:7:3",
		`          Text "y" @t.md:7:4`,
		"  Paragraph @t.md:11:1",
		`    Text "q" @t.md:11:1`)
	if got := dumpDivs(mustParse(t, src, "t.md"), true); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Acceptance: an unclosed div is an error at its opening line. Every
// unclosed div is reported; the order of the errors is not checked.
func TestDivUnclosed(t *testing.T) {
	tests := []divErrCase{
		{"content to end of file", "::: {.a}\nx\n", []string{codeDivUnclosed + "@1:1"}},
		{"opener only", "::: {.a}", []string{codeDivUnclosed + "@1:1"}},
		{"not on the first line", "p\n\n::: {.a}\nx\n\ny\n", []string{codeDivUnclosed + "@3:1"}},
		{"second of two siblings", "::: {.a}\nx\n:::\n\n::: {.b}\ny\n", []string{codeDivUnclosed + "@5:1"}},
		// The only closing line belongs to the inner div.
		{"outer", "::: {.a}\np\n\n::: {.b}\nx\n:::\n", []string{codeDivUnclosed + "@1:1"}},
		// The blockquote ends before the closing line, which is therefore
		// outside the inner div and closes the outer one.
		{"inner", "::: {.a}\n> ::: {.b}\n> x\n>\n\n:::\n", []string{codeDivUnclosed + "@2:3"}},
		{"outer and inner", "::: {.a}\np\n\n::: {.b}\nx\n", []string{codeDivUnclosed + "@1:1", codeDivUnclosed + "@4:1"}},
		// The only `:::` line is code text.
		{"closing line inside a code fence", "::: {.a}\n```\n:::\n```\n", []string{codeDivUnclosed + "@1:1"}},
		// The container ends before the closing line, with no blank line.
		{"in a quote, closed outside", "::: {.a}\n> ::: {.b}\n> x\n:::\n", []string{codeDivUnclosed + "@2:3"}},
		{"in a list item that ends", "- ::: {.a}\n  x\n\ny\n", []string{codeDivUnclosed + "@1:3"}},
		// Errors are collected, not fail-fast.
		{"with a label error", "::: {.a}\n# T {#bad}\n", []string{codeDivUnclosed + "@1:1", ir.CodeLabelSyntax + "@2:1"}},
	}
	checkDivErrors(t, tests)
}

// Acceptance: content inside is parsed as normal blocks.
func TestDivContent(t *testing.T) {
	checkDivs(t, []divCase{
		{"doc 03 example", "::: {.titlepage}\n# Title\nAuthor\n:::\n", lines(
			"Document",
			"  Div {.titlepage}",
			"    Heading level=1", `      Text "Title"`,
			"    Paragraph", `      Text "Author"`)},
		{"paragraphs with inline markup", "::: {.a}\nx *y*\n\n`z`\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Paragraph", `      Text "x "`, "      Emphasis", `        Text "y"`,
			"    Paragraph", `      Code "z"`)},
		{"nested list", "::: {.a}\n1. x\n   - y\n2. z\n\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    List ordered start=1",
			"      ListItem",
			"        Paragraph", `          Text "x"`,
			"        List bullet",
			"          ListItem", "            Paragraph", `              Text "y"`,
			"      ListItem", "        Paragraph", `          Text "z"`)},
		{"blockquote", "::: {.a}\n> q\n\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Blockquote", "      Paragraph", `        Text "q"`)},
		{"code fence", "::: {.a}\n```go\nx := 1\n```\n:::\n", lines(
			"Document",
			"  Div {.a}",
			`    CodeBlock lang="go" text="x := 1\n"`)},
		{"closing line in a code fence is code", "::: {.a}\n```\n:::\n```\n\nx\n:::\n\ny\n", lines(
			"Document",
			"  Div {.a}",
			`    CodeBlock lang="" text=":::\n"`,
			"    Paragraph", `      Text "x"`,
			"  Paragraph", `    Text "y"`)},
		{"opening line in a code fence is code", "::: {.a}\n```\n::: {.b}\n```\n:::\n", lines(
			"Document",
			"  Div {.a}",
			`    CodeBlock lang="" text="::: {.b}\n"`)},
	})
}

// Acceptance: an empty div is allowed.
func TestDivEmpty(t *testing.T) {
	checkDivs(t, []divCase{
		{"no lines", "::: {.a}\n:::\n", lines("Document", "  Div {.a}")},
		{"blank lines", "::: {.a}\n\n\n:::\n", lines("Document", "  Div {.a}")},
		{"nested", "::: {.a}\n::: {.b}\n:::\n:::\n", lines("Document", "  Div {.a}", "    Div {.b}")},
		{"before a paragraph", "::: {.a}\n:::\n\nx\n", lines(
			"Document", "  Div {.a}", "  Paragraph", `    Text "x"`)},
	})
}

// INV-SRC-2 inside a div: a TAB sets the first-line-indent flag, spaces do
// not.
func TestINV_SRC_2_Div(t *testing.T) {
	checkDivs(t, []divCase{
		{"tab", "::: {.a}\n\tx\n\n\ty\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Paragraph indent", `      Text "x"`,
			"    Paragraph indent", `      Text "y"`)},
		{"spaces and none", "::: {.a}\n    x\n\ny\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Paragraph", `      Text "x"`,
			"    Paragraph", `      Text "y"`)},
	})
}

// INV-SRC-4 with divs: a div between two lists is another block, so they
// stay separate; adjacent lists inside one div are one list.
func TestINV_SRC_4_Div(t *testing.T) {
	item := func(indent, text string) string {
		return indent + "ListItem\n" + indent + "  Paragraph\n" + indent + "    Text \"" + text + "\""
	}
	checkDivs(t, []divCase{
		{"div between lists", "1. a\n\n::: {.x}\nb\n:::\n\n5. c\n", lines(
			"Document",
			"  List ordered start=1", item("    ", "a"),
			"  Div {.x}", "    Paragraph", `      Text "b"`,
			"  List ordered start=5", item("    ", "c"))},
		{"empty div between lists", "- a\n\n::: {.x}\n:::\n\n- c\n", lines(
			"Document",
			"  List bullet", item("    ", "a"),
			"  Div {.x}",
			"  List bullet", item("    ", "c"))},
		{"list inside is not joined to lists outside", "- a\n\n::: {.x}\n- b\n\n:::\n\n- c\n", lines(
			"Document",
			"  List bullet", item("    ", "a"),
			"  Div {.x}", "    List bullet", item("      ", "b"),
			"  List bullet", item("    ", "c"))},
		{"adjacent lists inside a div", "::: {.x}\n1. a\n\n1) b\n\n:::\n", lines(
			"Document",
			"  Div {.x}",
			"    List ordered start=1", item("      ", "a"), item("      ", "b"))},
	})
}

// INV-SRC-6 with divs: a heading label inside a div is registered at the
// heading and takes part in duplicate detection.
func TestINV_SRC_6_Div(t *testing.T) {
	const inDiv = "::: {.a}\n# One {#sec:x}\n:::\n"
	tests := []struct {
		name, src string
		first     ir.Pos
		dup       *ir.Pos // nil: no error
	}{
		{"registered", inDiv, ir.Pos{File: "t.md", Line: 2, Col: 1}, nil},
		{"repeat after the div", inDiv + "\n# Two {#sec:x}\n",
			ir.Pos{File: "t.md", Line: 2, Col: 1}, &ir.Pos{File: "t.md", Line: 5, Col: 1}},
		{"repeat inside a div", "# Zero {#sec:x}\n\n" + inDiv,
			ir.Pos{File: "t.md", Line: 1, Col: 1}, &ir.Pos{File: "t.md", Line: 4, Col: 1}},
		{"repeat in another div", inDiv + "\n" + inDiv,
			ir.Pos{File: "t.md", Line: 2, Col: 1}, &ir.Pos{File: "t.md", Line: 6, Col: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")

			// Without this check the test would pass on headings that
			// are not inside a div at all.
			inside := false
			for _, b := range doc.Children {
				if d, ok := b.(*ir.Div); ok {
					for _, c := range d.Children {
						h, ok := c.(*ir.Heading)
						inside = inside || ok && h.Attrs.ID == "sec:x"
					}
				}
			}
			if !inside {
				t.Errorf("no heading labelled sec:x inside a div:\n%s", dumpDivs(doc, false))
			}

			if l, ok := labels.Lookup("sec:x"); !ok || l.Pos != tc.first {
				t.Errorf("label sec:x: found=%v at %s, want %s", ok, l.Pos, tc.first)
			}
			if tc.dup == nil {
				if len(errs) != 0 {
					t.Errorf("unexpected errors: %v", errs)
				}
				return
			}
			if len(errs) != 1 {
				t.Fatalf("got %d errors %v, want 1", len(errs), errs)
			}
			e := errs[0]
			if got := (ir.Pos{File: e.File, Line: e.Line, Col: e.Col}); e.Code != ir.CodeLabelDuplicate || got != *tc.dup {
				t.Errorf("error %s at %s, want %s at %s", e.Code, got, ir.CodeLabelDuplicate, *tc.dup)
			}
			if !strings.Contains(e.Error(), tc.first.String()) {
				t.Errorf("error %q does not name the first definition %s", e.Error(), tc.first)
			}
		})
	}
}

// Acceptance: an invalid opening fence is E-SRC-DIV-SYNTAX at the fence and
// still opens a div, so its closing fence is not reported as well. The
// attributes of such a div are not checked.
func TestDivSyntaxError(t *testing.T) {
	tests := []struct {
		name, fence string
	}{
		{"bare word", "::: note"},
		{"bare word in set", "::: {.a word}"},
		{"directive-like set", "::: {pagebreak}"},
		{"empty set", "::: {}"},
		{"blank set", "::: {  }"},
		{"empty class", "::: {.}"},
		{"unclosed set", "::: {.a"},
		{"text after set", "::: {.a} x"},
		{"text joined to set", "::: {.a}x"},
		{"text before set", "::: x {.a}"},
		{"two sets", "::: {.a} {.b}"},
		{"trailing colons", "::: {.a} :::"},
		{"id", "::: {#sec:d}"},
		{"id with class", "::: {.a #sec:d}"},
		{"dash", "::: {-}"},
		{"dash with class", "::: {.a -}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := "p\n\n  " + tc.fence + "\nx\n:::\n\nq\n"
			doc, labels, errs := parseLabels(t, src, "ch1.md")
			if got := divErrors(t, errs, "ch1.md"); len(got) != 1 || got[0] != codeDivSyntax+"@3:3" {
				t.Errorf("source: %q\nerrors = %v, want [%s@3:3]", src, got, codeDivSyntax)
			}
			if _, ok := labels.Lookup("sec:d"); ok {
				t.Error("the #id of a div was registered as a label")
			}
			// Tree: p, a div holding x, q.
			var d *ir.Div
			if len(doc.Children) == 3 {
				d, _ = doc.Children[1].(*ir.Div)
			}
			if d == nil {
				t.Fatalf("source: %q\nwant paragraph, div, paragraph; got:\n%s", src, dumpDivs(doc, false))
			}
			want := lines("Document", "  Paragraph", `    Text "x"`)
			if got := dumpDivs(&ir.Document{Children: d.Children}, false); got != want {
				t.Errorf("source: %q\ndiv content:\n%s\nwant:\n%s", src, got, want)
			}
		})
	}

	// The id of a div does not take the label from a heading.
	t.Run("id does not clash with a heading label", func(t *testing.T) {
		_, labels, errs := parseLabels(t, "::: {#sec:d}\n# T {#sec:d}\n:::\n", "ch1.md")
		if got := divErrors(t, errs, "ch1.md"); len(got) != 1 || got[0] != codeDivSyntax+"@1:1" {
			t.Errorf("errors = %v, want [%s@1:1]", got, codeDivSyntax)
		}
		if l, ok := labels.Lookup("sec:d"); !ok || l.Pos.Line != 2 {
			t.Errorf("label sec:d: found=%v at %s, want the heading on line 2", ok, l.Pos)
		}
	})

	checkDivErrors(t, []divErrCase{
		{"also unclosed", "::: note\nx\n", []string{codeDivSyntax + "@1:1", codeDivUnclosed + "@1:1"}},
		{"in a list item", "- ::: note\n  x\n  :::\n", []string{codeDivSyntax + "@1:3"}},
		{"nested", "::: {.a}\n::: note\nx\n:::\n:::\n", []string{codeDivSyntax + "@2:1"}},
	})
}

// Acceptance: a closing fence with no open div is E-SRC-DIV-UNOPENED.
func TestDivUnopened(t *testing.T) {
	checkDivErrors(t, []divErrCase{
		{"only line", ":::\n", []string{codeDivUnopened + "@1:1"}},
		{"long run", ":::::\n", []string{codeDivUnopened + "@1:1"}},
		{"four spaces", "    :::\n", []string{codeDivUnopened + "@1:5"}},
		{"tab", "\t:::\n", []string{codeDivUnopened + "@1:2"}},
		{"every one is reported", ":::\n\nx\n\n:::\n", []string{codeDivUnopened + "@1:1", codeDivUnopened + "@5:1"}},
		{"after a closed div", "::: {.a}\nx\n:::\n:::\n", []string{codeDivUnopened + "@4:1"}},
		{"after a paragraph line", "p\n:::\n", []string{codeDivUnopened + "@2:1"}},
		{"after a list item line", "- a\n:::\n", []string{codeDivUnopened + "@2:1"}},
		{"after a quote line", "> q\n:::\n", []string{codeDivUnopened + "@2:1"}},
		{"in a blockquote", "> :::\n", []string{codeDivUnopened + "@1:3"}},
		{"in a blockquote after text", "> q\n> :::\n", []string{codeDivUnopened + "@2:3"}},
		{"in a list item", "- :::\n", []string{codeDivUnopened + "@1:3"}},
		{"in a list item after text", "- a\n  :::\n", []string{codeDivUnopened + "@2:3"}},
		// A fence that belongs to an item or quote cannot close a div
		// opened outside it, and the reverse.
		{"outer div, fence in item", "::: {.a}\n- x\n  :::\n", []string{codeDivUnclosed + "@1:1", codeDivUnopened + "@3:3"}},
		{"outer div, fence in quote", "::: {.a}\n> x\n> :::\n", []string{codeDivUnclosed + "@1:1", codeDivUnopened + "@3:3"}},
		{"div in item, fence outside", "- ::: {.a}\n  x\n:::\n", []string{codeDivUnclosed + "@1:3", codeDivUnopened + "@3:1"}},
		{"div in quote, fence outside", "> ::: {.a}\n> x\n:::\n", []string{codeDivUnclosed + "@1:3", codeDivUnopened + "@3:1"}},
	})
}

// A div must be closed in the file that opens it (doc 03, Multi-file
// content), even when the files share one label table.
func TestDivAcrossFiles(t *testing.T) {
	labels := ir.NewLabels()
	for _, f := range []struct{ name, src, want string }{
		{"a.md", "::: {.a}\nx\n", codeDivUnclosed + "@1:1"},
		{"b.md", "y\n\n:::\n", codeDivUnopened + "@3:1"},
	} {
		_, err := ParseWithLabels([]byte(f.src), f.name, labels)
		if got := divErrors(t, srcErrors(t, err), f.name); len(got) != 1 || got[0] != f.want {
			t.Errorf("%s: errors = %v, want [%s]", f.name, got, f.want)
		}
	}
}

// Accepted spellings of a fence.
func TestDivFenceForms(t *testing.T) {
	one := lines("Document", "  Div {.a}", "    Paragraph", `      Text "x"`)
	checkDivs(t, []divCase{
		{"longer opening", "::::: {.a}\nx\n:::\n", one},
		{"longer closing", "::: {.a}\nx\n:::::\n", one},
		{"no space", ":::{.a}\nx\n:::\n", one},
		{"no space, longer", "::::{.a}\nx\n::::\n", one},
		{"tab before the set", ":::\t{.a}\nx\n:::\n", one},
		{"trailing whitespace", "::: {.a} \t\nx\n::: \t\n", one},
		// The innermost div is closed first, whatever the lengths.
		{"lengths do not pair fences", ":::: {.a}\n::: {.b}\nx\n::::\ny\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Div {.b}", "      Paragraph", `        Text "x"`,
			"    Paragraph", `      Text "y"`)},
	})
}

// Lines that are not fences stay text.
func TestDivNotAFence(t *testing.T) {
	checkDivs(t, []divCase{
		{"two colons", ":: {.a}\nx\n::\n", lines(
			"Document", "  Paragraph", `    Text ":: {.a}\nx\n::"`)},
		{"colons inside a line", "a ::: b\n", lines(
			"Document", "  Paragraph", `    Text "a ::: b"`)},
		{"escaped closing", "\\:::\n", lines(
			"Document", "  Paragraph", `    Text ":::"`)},
		{"escaped opening", "\\::: {.a}\n", lines(
			"Document", "  Paragraph", `    Text "::: {.a}"`)},
		{"escaped and two colons in a div", "::: {.a}\nx\n\\:::\n::\n:::\n", lines(
			"Document", "  Div {.a}", "    Paragraph", `      Text "x\n:::\n::"`)},
	})
}

// Acceptance: a fence interrupts a paragraph, list item or quote line; it is
// never a lazy continuation line.
func TestDivInterrupts(t *testing.T) {
	div := []string{"  Div {.b}", "    Paragraph", `      Text "x"`}
	doc := func(ls ...string) string { return lines(append([]string{"Document"}, ls...)...) }
	checkDivs(t, []divCase{
		{"opening after paragraph", "p\n::: {.b}\nx\n:::\nq\n", doc(append(append(
			[]string{"  Paragraph", `    Text "p"`}, div...),
			"  Paragraph", `    Text "q"`)...)},
		{"opening after list item", "- a\n::: {.b}\nx\n:::\n", doc(append(
			[]string{"  List bullet", "    ListItem", "      Paragraph", `        Text "a"`}, div...)...)},
		{"opening after quote", "> q\n::: {.b}\nx\n:::\n", doc(append(
			[]string{"  Blockquote", "    Paragraph", `      Text "q"`}, div...)...)},
		{"opening inside list item", "- a\n  ::: {.b}\n  x\n  :::\n", doc(
			"  List bullet", "    ListItem",
			"      Paragraph", `        Text "a"`,
			"      Div {.b}", "        Paragraph", `          Text "x"`)},
		{"closing after paragraph", "::: {.b}\nx\n:::\n", doc(div...)},
		{"closing after list item", "::: {.b}\n- a\n:::\nq\n", doc(
			"  Div {.b}", "    List bullet", "      ListItem", "        Paragraph", `          Text "a"`,
			"  Paragraph", `    Text "q"`)},
		{"closing after nested list item", "::: {.b}\n- a\n  - c\n:::\n", doc(
			"  Div {.b}", "    List bullet", "      ListItem",
			"        Paragraph", `          Text "a"`,
			"        List bullet", "          ListItem", "            Paragraph", `              Text "c"`)},
		{"closing after quote", "::: {.b}\n> q\n:::\n", doc(
			"  Div {.b}", "    Blockquote", "      Paragraph", `        Text "q"`)},
	})
}

// A fence line in a code block is code at any nesting.
func TestDivFenceInNestedCode(t *testing.T) {
	checkDivs(t, []divCase{
		{"code in a list item in a div", "::: {.a}\n- x\n\n  ```\n  ::: {.b}\n  :::\n  ```\n:::\n\ny\n", lines(
			"Document",
			"  Div {.a}",
			"    List bullet", "      ListItem",
			"        Paragraph", `          Text "x"`,
			`        CodeBlock lang="" text="::: {.b}\n:::\n"`,
			"  Paragraph", `    Text "y"`)},
		{"code in a nested div", "::: {.a}\n::: {.b}\n```\n:::\n```\n:::\nx\n:::\n", lines(
			"Document",
			"  Div {.a}",
			"    Div {.b}", `      CodeBlock lang="" text=":::\n"`,
			"    Paragraph", `      Text "x"`)},
	})
}

// INV-SRC-8 for div fences: leading whitespace before a fence is not
// significant; it only decides containment.
func TestINV_SRC_8_Div(t *testing.T) {
	one := lines("Document", "  Div {.a}", "    Paragraph", `      Text "x"`)
	inItem := lines("Document", "  List bullet", "    ListItem",
		"      Paragraph", `        Text "p"`,
		"      Div {.a}", "        Paragraph", `          Text "x"`)
	checkDivs(t, []divCase{
		{"two spaces", "  ::: {.a}\nx\n  :::\n", one},
		{"four spaces", "    ::: {.a}\nx\n    :::\n", one},
		{"eight spaces", "        ::: {.a}\nx\n        :::\n", one},
		{"tab", "\t::: {.a}\nx\n\t:::\n", one},
		{"only opening", "\t::: {.a}\nx\n:::\n", one},
		{"only closing", "::: {.a}\nx\n    :::\n", one},
		{"in a blockquote", ">     ::: {.a}\n> x\n> \t:::\n", lines(
			"Document", "  Blockquote", "    Div {.a}", "      Paragraph", `        Text "x"`)},
		{"at the content column of an item", "- p\n\n  ::: {.a}\n  x\n  :::\n", inItem},
		{"deeper than the content column", "- p\n\n        ::: {.a}\n  x\n      :::\n", inItem},
	})

	t.Run("position is the first colon", func(t *testing.T) {
		doc := mustParse(t, "\t::: {.a}\nx\n:::\n", "t.md")
		d, ok := firstBlock(doc).(*ir.Div)
		if !ok {
			t.Fatalf("first block is not a div:\n%s", dumpDivs(doc, false))
		}
		if want := (ir.Pos{File: "t.md", Line: 1, Col: 2}); d.Pos != want {
			t.Errorf("div at %s, want %s", d.Pos, want)
		}
	})
}

// Only spaces and tabs are whitespace around a fence. Any other character
// after the colons or the set is E-SRC-DIV-SYNTAX and the line still opens a
// div; before the colons it makes the line paragraph text.
func TestDivWhitespace(t *testing.T) {
	x, y := pText("x"), pText("y")
	for _, c := range []struct{ name, char string }{
		{"U+00A0", "\u00a0"}, {"U+2003", "\u2003"}, {"form feed", "\f"},
	} {
		checkMathErrors(t, []mathErrCase{
			{c.name + " after the colons", ":::" + c.char + "\nx\n:::\n",
				docOf(node("Div {}", x)), at(codeDivSyntax, "1:1")},
			{c.name + " after the set", "::: {.a}" + c.char + "\nx\n:::\n",
				docOf(node("Div {}", x)), at(codeDivSyntax, "1:1")},
			{c.name + " before the set", ":::" + c.char + "{.a}\nx\n:::\n",
				docOf(node("Div {}", x)), at(codeDivSyntax, "1:1")},
			// The line opens a second div instead of closing the first.
			{c.name + " in an open div", "::: {.a}\nx\n:::" + c.char + "\ny\n",
				docOf(node("Div {.a}", x, node("Div {}", y))),
				[]string{codeDivSyntax + "@3:1", codeDivUnclosed + "@1:1", codeDivUnclosed + "@3:1"}},
			{c.name + " in an open div, one closing fence", "::: {.a}\nx\n  ::: \t" + c.char + " \ny\n:::\n",
				docOf(node("Div {.a}", x, node("Div {}", y))),
				[]string{codeDivSyntax + "@3:3", codeDivUnclosed + "@1:1"}},
		})
	}

	one := docOf(node("Div {.a}", x))
	checkDivs(t, []divCase{
		{"U+00A0 before an opening fence", "\u00a0::: {.a}\n", docOf(pText("\u00a0::: {.a}"))},
		{"spaces and U+00A0 before an opening fence", "  \u00a0::: {.a}\n", docOf(pText("\u00a0::: {.a}"))},
		{"U+00A0 before a closing fence", "::: {.a}\nx\n\u00a0:::\n:::\n",
			docOf(node("Div {.a}", pText("x\n\u00a0:::")))},
		{"spaces and tabs", " \t::: \t{.a} \t\nx\n \t::: \t\n", one},
		{"line end CRLF", "::: {.a}\r\nx\r\n:::\r\n", one},
		{"spaces and tabs, line end CRLF", " \t::: \t{.a} \t\r\nx\r\n \t::: \t\r\n", one},
	})
}

// Errors come back by position, whatever stage finds them. Unlike the tests
// that use divErrors, this one compares the order as returned.
func TestErrorOrder(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string
	}{
		{"label error before div error", "# A {#bad}\n\n::: {.a}\n",
			[]string{ir.CodeLabelSyntax + "@1:1", codeDivUnclosed + "@3:1"}},
		{"interleaved", ":::\n\n# A {#bad}\n\n::: note\n:::\n\n# B {#worse}\n",
			[]string{codeDivUnopened + "@1:1", ir.CodeLabelSyntax + "@3:1", codeDivSyntax + "@5:1", ir.CodeLabelSyntax + "@8:1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := parseLabels(t, tc.src, "t.md")
			var got []string
			for _, e := range errs {
				got = append(got, fmt.Sprintf("%s@%d:%d", e.Code, e.Line, e.Col))
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("source: %q\nerrors = %v, want %v", tc.src, got, tc.want)
			}
		})
	}
}

// CRLF sources give the same tree, positions and errors as LF sources.
func TestDivCRLF(t *testing.T) {
	x, y := pText("x"), pText("y")
	tests := []mathErrCase{
		{"valid", "p\n\n::: {.a n=2}\n# x\n\ny\n:::\n\nq\n",
			docOf(pText("p"), node("Div {.a n=2}", node("Heading level=1", txt("x")), y), pText("q")), nil},
		{"nested", "::: {.a}\n::: {.b}\nx\n:::\ny\n:::\n",
			docOf(node("Div {.a}", node("Div {.b}", x), y)), nil},
		{"in item", "- p\n\n  ::: {.a}\n  x\n  :::\n",
			docOf(item(pText("p"), node("Div {.a}", x))), nil},
		{"unclosed", "::: {.a}\nx\n\n::: {.b}\ny\n",
			docOf(node("Div {.a}", x, node("Div {.b}", y))),
			[]string{codeDivUnclosed + "@1:1", codeDivUnclosed + "@4:1"}},
		{"unopened", "x\n:::\n\n  :::\ny\n", docOf(x, y),
			[]string{codeDivUnopened + "@2:1", codeDivUnopened + "@4:3"}},
		{"invalid opening fence", "::: note\nx\n:::\n", docOf(node("Div {}", x)), at(codeDivSyntax, "1:1")},
	}
	checkMathErrors(t, tests)
	for _, tc := range tests {
		t.Run(tc.name+" with CRLF", func(t *testing.T) {
			src := strings.ReplaceAll(tc.src, "\n", "\r\n")
			lfDoc, _, lfErrs := parseLabels(t, tc.src, "t.md")
			doc, _, errs := parseLabels(t, src, "t.md")
			if got, want := dumpDivs(doc, true), dumpDivs(lfDoc, true); got != want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, want)
			}
			if got, want := fmt.Sprint(errs), fmt.Sprint(lfErrs); got != want {
				t.Errorf("source: %q\nerrors = %s, want %s", src, got, want)
			}
		})
	}
}

// A line of `-` or `=` directly after a fence has no text to underline, so
// it is paragraph text and makes no heading.
func TestDivUnderlineAfterFence(t *testing.T) {
	for _, u := range []string{"---", "==="} {
		checkDivs(t, []divCase{
			{u + " after the opening fence", "::: {.a}\n" + u + "\n:::\n", docOf(node("Div {.a}", pText(u)))},
			{u + " after the closing fence", "::: {.a}\nx\n:::\n" + u + "\n", docOf(node("Div {.a}", pText("x")), pText(u))},
			{u + " after a fence that interrupts a paragraph", "p\n::: {.a}\n" + u + "\n:::\n",
				docOf(pText("p"), node("Div {.a}", pText(u)))},
		})
	}
}

// The closing fence of the div is content of the unclosed code block, so
// both blocks are reported.
func TestDivWithUnclosedCode(t *testing.T) {
	checkMathErrors(t, []mathErrCase{
		{"code in div", "::: {.a}\nx\n\n  ```go\n  y\n:::\n",
			docOf(node("Div {.a}", pText("x"), node(`CodeBlock lang="go" text="y\n:::\n"`))),
			[]string{codeCodeUnclosed + "@4:3", codeDivUnclosed + "@1:1"}},
	})
}

// A div in a list item in a blockquote.
func TestDivInListInQuote(t *testing.T) {
	checkDivs(t, []divCase{
		{"after a paragraph", "> - p\n>\n>   ::: {.a}\n>   x\n>   :::\n>\n> q\n", docOf(node("Blockquote",
			item(pText("p"), node("Div {.a}", pText("x"))), pText("q")))},
		{"on the marker line", "> - ::: {.a}\n>   x\n>   :::\n> - y\n", docOf(node("Blockquote", node("List bullet",
			node("ListItem", node("Div {.a}", pText("x"))), node("ListItem", pText("y")))))},
	})
}
