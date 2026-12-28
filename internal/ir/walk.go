package ir

// Walk visits n and its descendants depth-first, children in order. If
// visit returns false, the children of that node are skipped (siblings are
// still visited). A nil node is ignored. Walk never changes the tree.
func Walk(n Node, visit func(Node) bool) {
	if isNil(n) || !visit(n) {
		return
	}
	for _, c := range children(n) {
		Walk(c, visit)
	}
}

// children returns the child nodes of n in source order.
func children(n Node) []Node {
	switch n := n.(type) {
	case *Document:
		return n.Children
	case *Heading:
		return n.Children
	case *Paragraph:
		return n.Children
	case *Emphasis:
		return n.Children
	case *Strong:
		return n.Children
	case *Underline:
		return n.Children
	case *List:
		return n.Children
	case *ListItem:
		return n.Children
	case *Blockquote:
		return n.Children
	case *Caption:
		return n.Children
	case *Footnote:
		return n.Children
	case *IndexTerm:
		return n.Children
	case *Div:
		return n.Children
	case *Figure:
		if n.Caption != nil {
			return []Node{n.Caption}
		}
	case *Table:
		// A missing header, row or caption is a typed nil, which Walk skips.
		out := []Node{n.Header}
		for _, r := range n.Rows {
			out = append(out, r)
		}
		return append(out, n.Caption)
	case *TableRow:
		var out []Node
		for _, c := range n.Cells {
			out = append(out, c)
		}
		return out
	case *TableCell:
		return n.Children
	}
	return nil
}

// isNil reports whether n is nil or a typed nil pointer of a known node type.
func isNil(n Node) bool {
	if n == nil {
		return true
	}
	switch n := n.(type) {
	case *Document:
		return n == nil
	case *Heading:
		return n == nil
	case *Paragraph:
		return n == nil
	case *Text:
		return n == nil
	case *Emphasis:
		return n == nil
	case *Strong:
		return n == nil
	case *Underline:
		return n == nil
	case *List:
		return n == nil
	case *ListItem:
		return n == nil
	case *Blockquote:
		return n == nil
	case *Code:
		return n == nil
	case *LineBreak:
		return n == nil
	case *MathInline:
		return n == nil
	case *MathDisplay:
		return n == nil
	case *Figure:
		return n == nil
	case *Table:
		return n == nil
	case *TableRow:
		return n == nil
	case *TableCell:
		return n == nil
	case *Caption:
		return n == nil
	case *Footnote:
		return n == nil
	case *Citation:
		return n == nil
	case *Ref:
		return n == nil
	case *IndexTerm:
		return n == nil
	case *Div:
		return n == nil
	case *Directive:
		return n == nil
	case *CodeBlock:
		return n == nil
	case *RawTypst:
		return n == nil
	}
	return false
}
