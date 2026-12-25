package emit

import (
	"slices"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// The classes of a fenced div with a meaning of their own (doc 03, Classes and keys).
const (
	columnsClass   = "columns"
	titlePageClass = "titlepage"
)

// div writes a fenced div: one block of the style of its class for its neighbours,
// with a flow and offsets of its own inside (D-54). place is the argument for its
// offset. n is not empty.
func (b *bodyWriter) div(doc *ir.Document, n *ir.Div, place string) {
	class := n.Attrs.Classes[0] // resolve.Check has checked that there is one
	switch class {
	case columnsClass:
		b.unsupported(n)
	case titlePageClass:
		// It has pages of its own and always the full text width (doc 06, Title page).
		b.freshPage()
		b.divBlock(doc, n, class, "#pm-titlepage()[")
		b.prev = ""
		b.pageEnded = true
	default:
		b.boundary(class)
		b.divBlock(doc, n, class, "#pm-box("+quote(class)+place+")[")
		b.prev = class
	}
}

// divBlock writes the call that starts with open, with the blocks of n as its
// content. The state of the container around it applies again afterwards.
func (b *bodyWriter) divBlock(doc *ir.Document, n *ir.Div, class, open string) {
	outer := b.container
	b.container = newContainer(class)
	b.write("\n")
	b.mapped(n.Pos, open)
	b.blocks(doc, n.Children, "")
	b.mapped(n.Pos, "]")
	b.container = outer
}

// withoutEmptyDivs returns nodes without the divs that print nothing, so the blocks
// around them are neighbours (doc 04, Spacing model).
func withoutEmptyDivs(nodes []ir.Node) []ir.Node {
	return slices.DeleteFunc(slices.Clone(nodes), isEmptyDiv)
}

// isEmptyDiv reports whether n is a div that holds nothing but empty divs.
func isEmptyDiv(n ir.Node) bool {
	div, ok := n.(*ir.Div)
	return ok && !slices.ContainsFunc(div.Children, func(c ir.Node) bool { return !isEmptyDiv(c) })
}
