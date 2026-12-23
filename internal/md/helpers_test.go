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
	doc, err := Parse([]byte(src), name)
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", src, err)
	}
	if doc == nil {
		t.Fatalf("Parse(%q) returned nil document", src)
	}
	return doc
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
	}
	return fmt.Sprintf("%T", n)
}

// kids returns the children of the node types this task produces.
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
	}
	return nil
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
