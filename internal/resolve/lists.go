package resolve

import (
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// numberLists returns the number of the first item of every ordered list
// and the errors of {continue} (doc 05, Ordered lists and {continue}).
func numberLists(doc *ir.Document) (map[*ir.List]int, config.Errors) {
	n := &listNumberer{starts: map[*ir.List]int{}}
	n.blocks(doc.Children)
	return n.starts, n.errs
}

type listNumberer struct {
	starts map[*ir.List]int
	// headings counts the headings read so far, in any container. A list can
	// be continued only while it is the same as when the list started
	// (INV-NUM-11).
	headings int
	errs     config.Errors
}

// predecessor is the last ordered list of one parent.
type predecessor struct {
	next     int // the number after its last item
	headings int // listNumberer.headings when it started
}

// blocks numbers the lists among the children of one parent. The history is
// local to the call, so only lists with the same parent are continued.
func (n *listNumberer) blocks(blocks []ir.Node) {
	var prev *predecessor
	var cont *ir.Directive // a {continue} directly before the current block
	for _, b := range blocks {
		list, _ := b.(*ir.List)
		ordered := list != nil && list.Ordered
		if cont != nil && !ordered {
			n.notBeforeList(cont)
			cont = nil
		}
		switch b := b.(type) {
		case *ir.Heading:
			n.headings++
		case *ir.Directive:
			if b.Name == "continue" {
				cont = b
			}
		case *ir.Blockquote:
			n.blocks(b.Children)
		case *ir.Div:
			n.blocks(b.Children)
		case *ir.List:
			if ordered {
				start := b.Start
				if cont != nil {
					if prev != nil && prev.headings == n.headings {
						start = prev.next
					} else {
						n.noPredecessor(cont)
					}
					cont = nil
				}
				n.starts[b] = start
				// Recorded before the items: a heading inside the list
				// comes after its start.
				prev = &predecessor{next: start + len(b.Children), headings: n.headings}
			}
			for _, item := range b.Children {
				if li, ok := item.(*ir.ListItem); ok {
					n.blocks(li.Children)
				}
			}
		}
	}
	if cont != nil {
		n.notBeforeList(cont)
	}
}

func (n *listNumberer) notBeforeList(d *ir.Directive) {
	n.errs = append(n.errs, newError(d.Pos, CodeContinue,
		"{continue} is not directly before an ordered list",
		"put it directly before the list it applies to, or remove it"))
}

func (n *listNumberer) noPredecessor(d *ir.Directive) {
	n.errs = append(n.errs, newError(d.Pos, CodeContinue,
		"{continue} has no earlier ordered list to continue in the same block and after the last heading",
		"remove it and type the start number of the list"))
}
