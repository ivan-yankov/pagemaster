package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Test helpers for task 012. The dump format is a stable, readable text
// form of the IR so tests can state the expected tree as a literal and
// compare two parses for structural equality.

// mustParse parses src as file name and fails the test on error.
func mustParse(t *testing.T, src, name string) *ir.Document {
	t.Helper()
	defer failOnPanic(t, src)
	doc, err := Parse([]byte(src), name)
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", src, err)
	}
	if doc == nil {
		t.Fatalf("Parse(%q) returned nil document", src)
	}
	return doc
}

// failOnPanic, when deferred, turns a panic of the parser into a failure of
// the current test, so the other cases still run.
func failOnPanic(t *testing.T, src string) {
	t.Helper()
	if r := recover(); r != nil {
		t.Fatalf("source: %q\nthe parser panicked: %v", src, r)
	}
}

// checkCRLF runs checkMathErrors on every case, and checks that the source
// with CRLF line ends gives the same tree, positions and errors.
func checkCRLF(t *testing.T, tests []mathErrCase) {
	t.Helper()
	checkMathErrors(t, tests)
	for _, tc := range tests {
		t.Run(tc.name+" with CRLF", func(t *testing.T) {
			src := strings.ReplaceAll(tc.src, "\n", "\r\n")
			lfDoc, _, lfErrs := parseLabels(t, tc.src, "t.md")
			doc, _, errs := parseLabels(t, src, "t.md")
			if got := dumpDivs(doc, false); tc.tree != "" && got != tc.tree {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, tc.tree)
			}
			if got, want := dumpDivs(doc, true), dumpDivs(lfDoc, true); got != want {
				t.Errorf("source: %q\ngot:\n%s\nwant, as with LF:\n%s", src, got, want)
			}
			if got, want := fmt.Sprint(errs), fmt.Sprint(lfErrs); got != want {
				t.Errorf("source: %q\nerrors = %s, want %s", src, got, want)
			}
		})
	}
}

// dump renders the tree, one node per line, two spaces per depth. With
// withPos each line ends in " @file:line:col". Adjacent Text siblings are
// merged (the parser may split text into several segments; the IR meaning
// is the same), keeping the position of the first.
func dump(n ir.Node, withPos bool) string {
	var b strings.Builder
	dumpNode(&b, n, 0, withPos)
	return b.String()
}

func dumpNode(b *strings.Builder, n ir.Node, depth int, withPos bool) {
	b.WriteString(strings.Repeat("  ", depth))
	b.WriteString(label(n))
	if withPos {
		b.WriteString(" @" + n.Position().String())
	}
	b.WriteString("\n")
	for _, c := range mergeText(kids(n)) {
		dumpNode(b, c, depth+1, withPos)
	}
}

// label is the node line without position.
func label(n ir.Node) string {
	switch n := n.(type) {
	case *ir.Document:
		return "Document"
	case *ir.Heading:
		return fmt.Sprintf("Heading level=%d", n.Level)
	case *ir.Paragraph:
		if n.Indent {
			return "Paragraph indent"
		}
		return "Paragraph"
	case *ir.Text:
		return fmt.Sprintf("Text %q", n.Value)
	case *ir.Code:
		return fmt.Sprintf("Code %q", n.Text)
	case *ir.LineBreak:
		return "LineBreak"
	case *ir.Emphasis:
		return "Emphasis"
	case *ir.Strong:
		return "Strong"
	case *ir.Underline:
		return "Underline"
	case *ir.List:
		if n.Ordered {
			return fmt.Sprintf("List ordered start=%d", n.Start)
		}
		return "List bullet"
	case *ir.ListItem:
		return "ListItem"
	case *ir.Blockquote:
		return "Blockquote"
	case *ir.CodeBlock:
		return fmt.Sprintf("CodeBlock lang=%q text=%q", n.Lang, n.Text)
	case *ir.Directive:
		return fmt.Sprintf("Directive %s %q", n.Name, n.Args)
	case *ir.MathInline:
		return fmt.Sprintf("MathInline %q", n.Source)
	case *ir.MathDisplay:
		return fmt.Sprintf("MathDisplay %s %q", fmtAttrs(n.Attrs), n.Source)
	case *ir.Figure:
		return fmt.Sprintf("Figure %q %s", n.Path, fmtAttrs(n.Attrs))
	case *ir.Table:
		s := "Table " + fmtAttrs(n.Attrs) + fmtAlign(n.Align)
		if n.Header == nil {
			s += " without header"
		} else if len(n.Align) != len(n.Header.Cells) {
			// A table has one alignment per header cell (doc 03, Tables).
			s += fmt.Sprintf(" with %d alignments for %d header cells", len(n.Align), len(n.Header.Cells))
		}
		return s
	case *ir.TableRow:
		return "TableRow"
	case *ir.TableCell:
		return "TableCell"
	case *ir.Caption:
		return "Caption"
	case *ir.Footnote:
		return fmt.Sprintf("Footnote %q", n.ID)
	case *ir.Citation:
		return fmt.Sprintf("Citation %q", n.Keys)
	case *ir.Ref:
		return fmt.Sprintf("Ref %q", n.Label)
	case *ir.IndexTerm:
		return "IndexTerm"
	case *ir.RawTypst:
		return fmt.Sprintf("RawTypst %q", n.Text)
	}
	return fmt.Sprintf("%T", n)
}

// fmtAlign is the alignment part of a table line, such as " [left -]". It is
// empty when every column has the default alignment.
func fmtAlign(as []ir.Align) string {
	names := map[ir.Align]string{ir.AlignDefault: "-", ir.AlignLeft: "left",
		ir.AlignCenter: "center", ir.AlignRight: "right"}
	var out []string
	set := false
	for _, a := range as {
		out = append(out, names[a])
		set = set || a != ir.AlignDefault
	}
	if !set {
		return ""
	}
	return " [" + strings.Join(out, " ") + "]"
}

// kids returns the children of a node, except those of a div (see dumpDivs).
// It does not use ir.Walk, so a gap in the walker cannot hide a node. An
// empty caption counts as no caption: the docs do not tell them apart.
func kids(n ir.Node) []ir.Node {
	switch n := n.(type) {
	case *ir.Document:
		return n.Children
	case *ir.Heading:
		return n.Children
	case *ir.Paragraph:
		return n.Children
	case *ir.Emphasis:
		return n.Children
	case *ir.Strong:
		return n.Children
	case *ir.Underline:
		return n.Children
	case *ir.List:
		return n.Children
	case *ir.ListItem:
		return n.Children
	case *ir.Blockquote:
		return n.Children
	case *ir.TableCell:
		return n.Children
	case *ir.Caption:
		return n.Children
	case *ir.Footnote:
		return n.Children
	case *ir.IndexTerm:
		return n.Children
	case *ir.TableRow:
		var out []ir.Node
		for _, c := range n.Cells {
			out = append(out, c)
		}
		return out
	case *ir.Figure:
		return captionNode(n.Caption)
	case *ir.Table:
		var out []ir.Node
		if n.Header != nil {
			out = append(out, n.Header)
		}
		for _, r := range n.Rows {
			out = append(out, r)
		}
		return append(out, captionNode(n.Caption)...)
	}
	return nil
}

// captionNode returns the caption as a child list, empty without content.
func captionNode(c *ir.Caption) []ir.Node {
	if c == nil || len(c.Children) == 0 {
		return nil
	}
	return []ir.Node{c}
}

// mergeText joins runs of adjacent Text nodes into one.
func mergeText(in []ir.Node) []ir.Node {
	var out []ir.Node
	for _, n := range in {
		t, ok := n.(*ir.Text)
		if ok && len(out) > 0 {
			if prev, ok := out[len(out)-1].(*ir.Text); ok {
				out[len(out)-1] = &ir.Text{Pos: prev.Pos, Value: prev.Value + t.Value}
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

// lines joins expected dump lines and adds the final newline.
func lines(ls ...string) string {
	return strings.Join(ls, "\n") + "\n"
}

// countCode returns the number of CodeBlock nodes in the tree, found with
// ir.Walk so the walker must know every container type.
func countCode(doc *ir.Document) int {
	n := 0
	ir.Walk(doc, func(x ir.Node) bool {
		if _, ok := x.(*ir.CodeBlock); ok {
			n++
		}
		return true
	})
	return n
}

// firstBlock returns the first top-level block, or nil.
func firstBlock(doc *ir.Document) ir.Node {
	if len(doc.Children) == 0 {
		return nil
	}
	return doc.Children[0]
}
