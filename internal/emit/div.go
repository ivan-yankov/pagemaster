package emit

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// The classes of a fenced div with a meaning of their own (doc 03, Classes and keys).
const (
	columnsClass   = "columns"
	titlePageClass = "titlepage"
)

// div writes a fenced div: one block of the style of its class for its neighbours,
// with a flow and offsets of its own inside (D-54). place is the argument for its
// offset; a .columns div has none. n is not empty.
func (b *bodyWriter) div(doc *ir.Document, n *ir.Div, place string) {
	class := n.Attrs.Classes[0] // resolve.Check has checked that there is one
	switch class {
	case columnsClass:
		b.columnsDiv(doc, n)
	case titlePageClass:
		// It has pages of its own and always the full text width (doc 06, Title page).
		b.freshPage()
		if b.columns > 1 {
			b.write("\n#set page(columns: 1)\n")
			b.oneColumn = true
		}
		b.divBlock(doc, n, class, "#pm-titlepage()[")
		b.prev = ""
		b.afterKept = false
		b.pageUsed = true
		b.pageEnded = true
	default:
		open := "#pm-box(" + quote(class) + place + b.keepArg(class) + ")["
		b.boundary(class)
		b.divBlock(doc, n, class, open)
		b.ended(class)
	}
}

// columnsDiv writes a .columns div. It has no style, so its neighbours see its first and
// its last block, and its blocks belong to the flow, the scope and the list around it
// (D-55). All its blocks start at the base of the scope, also below a marker alone on its
// line (doc 05, Layout model).
func (b *bodyWriter) columnsDiv(doc *ir.Document, n *ir.Div) {
	count, err := strconv.ParseInt(n.Attrs.Pairs[0].Value, 10, 64)
	if err != nil {
		panic("emit: number of columns was not checked: " + err.Error())
	}
	b.boundary(b.firstStyle(n.Children))
	b.prev = ""
	b.write("\n")
	b.mapped(n.Pos, fmt.Sprintf("#columns(%d)[", count))
	b.columnsDepth++
	b.afterKept = true
	b.blocks(doc, n.Children, "")
	b.columnsDepth--
	b.mapped(n.Pos, "]")
	b.prev = b.last // also after a {colbreak} at the end
}

// firstStyle returns the style that the block before nodes sees: that of the first
// block, also inside .columns divs.
func (b *bodyWriter) firstStyle(nodes []ir.Node) string {
	for _, n := range withoutEmptyDivs(nodes) {
		switch n := n.(type) {
		case *ir.Heading:
			return headingStyle(n.Level)
		case *ir.List:
			return itemStyle
		case *ir.MathDisplay:
			return equationStyle
		case *ir.Figure:
			return figureStyle
		case *ir.Table:
			return tableStyle
		case *ir.Div:
			if class := n.Attrs.Classes[0]; class != columnsClass {
				return class
			}
			return b.firstStyle(n.Children)
		case *ir.Directive:
			switch n.Name {
			case "toc", "lof", "lot", "index", "bibliography":
				return tocTitleStyle
			}
			// The others print nothing.
		default:
			return b.paragraphs // a paragraph, or a node that is reported as unsupported
		}
	}
	return b.paragraphs
}

// divBlock writes the call that starts with open, with the blocks of n as its
// content. The state of the container around it applies again afterwards.
func (b *bodyWriter) divBlock(doc *ir.Document, n *ir.Div, class, open string) {
	outer := b.container
	b.container = newContainer(class)
	b.inDiv = true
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

// isEmptyDiv reports whether n is a div that holds nothing but empty divs. In a .columns
// div a {colbreak} does not count either (D-55).
func isEmptyDiv(n ir.Node) bool {
	div, ok := n.(*ir.Div)
	if !ok {
		return false
	}
	columns := slices.Contains(div.Attrs.Classes, columnsClass)
	return !slices.ContainsFunc(div.Children, func(c ir.Node) bool {
		d, ok := c.(*ir.Directive)
		return !isEmptyDiv(c) && !(columns && ok && d.Name == "colbreak")
	})
}
