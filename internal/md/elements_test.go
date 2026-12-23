package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Shared helpers for task 017 (doc 03, Figures to Raw Typst; INV-SRC-9), and
// the tests that cover several of its constructs. The tests of one construct
// are in figures_test.go, tables_test.go, footnotes_test.go, refs_test.go
// and raw_test.go.

// The error codes are written out so the tests pin the public codes.
const (
	codeFigure   = "E-SRC-FIGURE"
	codeTable    = "E-SRC-TABLE"
	codeFootnote = "E-SRC-FOOTNOTE"
	codeCitation = "E-SRC-CITATION"
	codeRaw      = "E-SRC-RAW"
)

// node is the dump of one node: its line, then its children, indented.
func node(name string, children ...[]string) []string {
	out := []string{name}
	for _, c := range children {
		for _, l := range c {
			out = append(out, "  "+l)
		}
	}
	return out
}

// docOf is the dump of a document with the given blocks.
func docOf(blocks ...[]string) string { return lines(node("Document", blocks...)...) }

// txt is a text node, pText a paragraph of one text, and pOf a paragraph.
func txt(s string) []string            { return node(fmt.Sprintf("Text %q", s)) }
func pText(s string) []string          { return pOf(txt(s)) }
func pOf(inlines ...[]string) []string { return node("Paragraph", inlines...) }

// item is a bullet list with one item.
func item(blocks ...[]string) []string {
	return node("List bullet", node("ListItem", blocks...))
}

// caption is a caption of one text.
func caption(s string) []string { return node("Caption", txt(s)) }

// row is a table row of text cells; an empty string is an empty cell. rowOf
// takes the content of each cell.
func row(cells ...string) []string {
	var out [][]string
	for _, c := range cells {
		if c == "" {
			out = append(out, nil)
		} else {
			out = append(out, txt(c))
		}
	}
	return rowOf(out...)
}

func rowOf(cells ...[]string) []string {
	var out [][]string
	for _, c := range cells {
		if c == nil {
			out = append(out, node("TableCell"))
		} else {
			out = append(out, node("TableCell", c))
		}
	}
	return node("TableRow", out...)
}

// joinNodes puts sibling nodes into one cell.
func joinNodes(ns ...[]string) []string {
	var out []string
	for _, n := range ns {
		out = append(out, n...)
	}
	return out
}

// at is a list with one expected error.
func at(code, pos string) []string { return []string{code + "@" + pos} }

// nodesOf returns every node of type T in document order. It does not use
// ir.Walk, so it also works for nodes the walker does not know.
func nodesOf[T ir.Node](n ir.Node) []T {
	var out []T
	if v, ok := n.(T); ok {
		out = append(out, v)
	}
	children := kids(n)
	if d, ok := n.(*ir.Div); ok {
		children = d.Children
	}
	for _, c := range children {
		out = append(out, nodesOf[T](c)...)
	}
	return out
}

// Acceptance: each construct parses into the right IR node with positions.
// The docs do not define the position of a cell or of a figure caption, so
// these are only checked to lie on the line of their row or figure.
func TestElementPositions(t *testing.T) {
	src := strings.Join([]string{
		"a [^n] [@k; @l] {@eq:e}", // 1
		"",
		"  ![Cap *x*](p.png){#fig:p}", // 3
		"",
		"> | H | I |", // 5
		"> |---|---|",
		"> | c |   |", // 7
		">",
		"> : Tab {#tbl:t}", // 9
		"",
		"[^n]: note $x$", // 11
		"",
		"- ```{=typst}", // 13
		"  #x",
		"  ```",
		"",
	}, "\n")
	want := lines(
		"Document @t.md:1:1",
		"  Paragraph @t.md:1:1",
		`    Text "a " @t.md:1:1`,
		`    Footnote "n" @t.md:1:3`,
		`      Text "note " @t.md:11:7`,
		`      MathInline "x" @t.md:11:12`,
		`    Text " " @t.md:1:7`,
		`    Citation ["k" "l"] @t.md:1:8`,
		`    Text " " @t.md:1:16`,
		`    Ref "eq:e" @t.md:1:17`,
		`  Figure "p.png" {#fig:p} @t.md:3:3`,
		`      Text "Cap " @t.md:3:5`,
		"      Emphasis @t.md:3:9",
		`        Text "x" @t.md:3:10`,
		"  Blockquote @t.md:5:1",
		"    Table {#tbl:t} @t.md:5:3",
		"      TableRow @t.md:5:3",
		`          Text "H" @t.md:5:5`,
		`          Text "I" @t.md:5:9`,
		"      TableRow @t.md:7:3",
		`          Text "c" @t.md:7:5`,
		"      Caption @t.md:9:3",
		`        Text "Tab" @t.md:9:5`,
		"  List bullet @t.md:13:1",
		"    ListItem @t.md:13:1",
		`      RawTypst "#x\n" @t.md:13:3`,
	)
	doc := mustParse(t, src, "t.md")
	var got []string
	for _, l := range strings.Split(strings.TrimSuffix(dumpDivs(doc, true), "\n"), "\n") {
		name := strings.TrimSpace(l)
		if strings.HasPrefix(name, "TableCell ") || strings.HasPrefix(name, "Caption @t.md:3:") {
			continue
		}
		got = append(got, l)
	}
	if g := lines(got...); g != want {
		t.Errorf("got:\n%s\nwant:\n%s", g, want)
	}

	for _, f := range nodesOf[*ir.Figure](doc) {
		if f.Caption == nil || f.Caption.Pos.File != "t.md" || f.Caption.Pos.Line != 3 || f.Caption.Pos.Col < 3 {
			t.Errorf("figure caption = %+v, want one on line 3", f.Caption)
		}
	}
	for _, r := range nodesOf[*ir.TableRow](doc) {
		prev := r.Pos.Col
		for i, c := range r.Cells {
			if c.Pos.File != "t.md" || c.Pos.Line != r.Pos.Line || c.Pos.Col < prev || i > 0 && c.Pos.Col == prev {
				t.Errorf("cell %d of the row at %s is at %s", i, r.Pos, c.Pos)
			}
			prev = c.Pos.Col
		}
	}
}

// INV-SRC-8 for the line-start forms of this task: they open their block at
// any indentation, and the block starts at its marker.
func TestINV_SRC_8_Elements(t *testing.T) {
	forms := []struct {
		name, before string
		lines        []string // the lines to indent
		after        string
		want         string
	}{
		{"figure", "", []string{"![a](p)"}, "", docOf(node(`Figure "p" {}`, caption("a")))},
		{"table", "", []string{"| a |", "|---|", "| b |"}, "", docOf(node("Table {}", row("a"), row("b")))},
		{"caption", "| a |\n|---|\n\n", []string{": c"}, "", docOf(node("Table {}", row("a"), caption("c")))},
		{"footnote definition", "x[^1]\n\n", []string{"[^1]: n"}, "",
			docOf(pOf(txt("x"), node(`Footnote "1"`, txt("n"))))},
		{"raw block", "", []string{"```{=typst}", "a", "```"}, "", docOf(node(`RawTypst "a\n"`))},
	}
	for _, f := range forms {
		for _, ws := range []string{"", " ", "   ", "    ", "        ", "\t", " \t", "\t\t"} {
			t.Run(fmt.Sprintf("%s %q", f.name, ws), func(t *testing.T) {
				src := f.before + ws + strings.Join(f.lines, "\n"+ws) + "\n" + f.after
				if got := dumpDivs(mustParse(t, src, "t.md"), false); got != f.want {
					t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, f.want)
				}
			})
		}
	}
}

// labelCarriers are the elements of this task that define labels. Each has a
// two-line lead, so the element starts at 3:1.
var labelCarriers = []struct{ name, format, kind string }{
	{"figure", "p\n\n![a](p){#%s}\n", "fig"},
	{"scheme", "p\n\n![a](p){#%s}\n", "sch"},
	{"table", "p\n\n| a |\n|---|\n\n: c {#%s}\n", "tbl"},
	{"table, label only", "p\n\n| a |\n|---|\n: {#%s}\n", "tbl"},
}

// Labels of figures and tables are registered at the start of the element
// (doc 03, Labels). A known kind that does not fit is left to resolve.
func TestElementLabels(t *testing.T) {
	for _, c := range labelCarriers {
		for _, kind := range []string{c.kind, "sec"} {
			t.Run(c.name+" "+kind, func(t *testing.T) {
				_, labels, errs := parseLabels(t, fmt.Sprintf(c.format, kind+":a_b-1"), "t.md")
				if len(errs) != 0 {
					t.Errorf("unexpected errors: %v", errs)
				}
				want := ir.Label{Kind: kind, Name: "a_b-1", Pos: ir.Pos{File: "t.md", Line: 3, Col: 1}}
				if got, ok := labels.Lookup(kind + ":a_b-1"); !ok || got != want {
					t.Errorf("label = %+v (found %v), want %+v", got, ok, want)
				}
			})
		}
		for _, bad := range []string{"a", "foo:a", c.kind + ":A", c.kind + ":"} {
			t.Run(c.name+" invalid "+bad, func(t *testing.T) {
				_, _, errs := parseLabels(t, fmt.Sprintf(c.format, bad), "t.md")
				if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != ir.CodeLabelSyntax+"@3:1" {
					t.Errorf("errors = %q, want %s@3:1", got, ir.CodeLabelSyntax)
				}
			})
		}
		// INV-SRC-6, across elements and files.
		t.Run(c.name+" duplicate", func(t *testing.T) {
			label := c.kind + ":a"
			labels := ir.NewLabels()
			if _, err := ParseWithLabels([]byte("# T {#"+label+"}\n"), "a.md", labels); err != nil {
				t.Fatal(err)
			}
			_, err := ParseWithLabels([]byte(fmt.Sprintf(c.format, label)), "b.md", labels)
			errs := srcErrors(t, err)
			if got := strings.Join(divErrors(t, errs, "b.md"), ","); got != ir.CodeLabelDuplicate+"@3:1" {
				t.Fatalf("errors = %q, want %s@3:1", got, ir.CodeLabelDuplicate)
			}
			if !strings.Contains(errs[0].Error(), "a.md:1:1") {
				t.Errorf("error %q does not name the first definition", errs[0].Error())
			}
		})
	}
	t.Run("figure and table", func(t *testing.T) {
		_, _, errs := parseLabels(t, "| a |\n|---|\n\n: c {#tbl:a}\n\n![a](p){#tbl:a}\n", "t.md")
		if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != ir.CodeLabelDuplicate+"@6:1" {
			t.Errorf("errors = %q, want %s@6:1", got, ir.CodeLabelDuplicate)
		}
	})
}
