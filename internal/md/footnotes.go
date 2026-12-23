package md

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeFootnote is the error code of all footnote faults (doc 03, Footnotes).
const CodeFootnote = "E-SRC-FOOTNOTE"

var kindFootnoteDef = ast.NewNodeKind("FootnoteDef")

// footnoteDefNode is a definition `[^id]: ...`; its child is the block that
// follows the colon, if any.
type footnoteDefNode struct {
	ast.BaseBlock
	id string // as written, may be invalid
}

func (n *footnoteDefNode) Kind() ast.NodeKind { return kindFootnoteDef }

func (n *footnoteDefNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"ID": n.id}, nil)
}

// footnoteDefParser is the block parser of footnote definitions. A
// definition is a container that holds only its first line: further lines
// can only be lazy continuation lines of its paragraph, so any block after
// it opens outside. paragraphCut stops lazy lines for the other contents.
type footnoteDefParser struct{}

func (footnoteDefParser) Trigger() []byte { return []byte{'['} }

func (footnoteDefParser) Open(_ ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || !bytes.HasPrefix(line[pos:], []byte("[^")) {
		return nil, parser.NoChildren
	}
	idStart := pos + markerLen
	idLen := bytes.IndexByte(line[idStart:], ']')
	if idLen < 0 || !bytes.HasPrefix(line[idStart+idLen:], []byte("]:")) {
		return nil, parser.NoChildren
	}
	n := &footnoteDefNode{id: string(line[idStart : idStart+idLen])}
	rest := idStart + idLen + len("]:")
	if util.IsBlank(line[rest:]) {
		return n, parser.NoChildren
	}
	_, ws := util.IndentWidth(line[rest:], 0)
	reader.Advance(rest + ws)
	return n, parser.HasChildren
}

func (footnoteDefParser) Continue(ast.Node, text.Reader, parser.Context) parser.State {
	return parser.Close
}

func (footnoteDefParser) Close(ast.Node, text.Reader, parser.Context) {}

func (footnoteDefParser) CanInterruptParagraph() bool { return true }

func (footnoteDefParser) CanAcceptIndentedLine() bool { return true }

// paragraphCut reports whether the open paragraph p lies in a block opened
// on a footnote definition line. Such a block ends with its line, so p takes
// no further lines.
func paragraphCut(p ast.Node) bool {
	for n := p.Parent(); n != nil; n = n.Parent() {
		if _, ok := n.(*footnoteDefNode); ok {
			return n != p.Parent()
		}
	}
	return false
}

func isFootnoteIDByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '-'
}

func isFootnoteID(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isFootnoteIDByte(s[i]) {
			return false
		}
	}
	return s != ""
}

// footnoteDef is a converted definition. content is its paragraph.
type footnoteDef struct {
	pos       ir.Pos
	id        string
	misplaced bool
	empty     bool
	paragraph bool
	content   []ir.Node
}

// footnoteRef is a footnote node in the IR and where it stands.
type footnoteRef struct {
	node  *ir.Footnote
	inDef bool // inside a definition
}

// footnoteDef converts the content of a definition, also if it will not be
// used, so that its errors are reported.
func (c *converter) footnoteDef(n *footnoteDefNode) {
	_, top := n.Parent().(*ast.Document)
	d := &footnoteDef{pos: c.pos(c.blockPos(n)), id: n.id, misplaced: !top}
	c.defs = append(c.defs, d)

	outer := c.inDef
	c.inDef = true
	switch ch := n.FirstChild(); ch.(type) {
	case nil:
		d.empty = true
	case *ast.Paragraph, *ast.TextBlock:
		d.paragraph = true
		d.content = c.inlines(ch)
	default:
		c.dropped = append(c.dropped, c.blocks(n)...)
	}
	c.inDef = outer
}

func (c *converter) footnoteRef(n *footnoteRefNode) ir.Node {
	f := &ir.Footnote{Pos: c.pos(n.start), ID: n.id}
	c.refs = append(c.refs, footnoteRef{node: f, inDef: c.inDef})
	return f
}

// matchFootnotes gives every reference the content of its definition and
// reports the faults of both. It runs after the whole file is converted,
// because a definition may stand before or after its reference.
func (c *converter) matchFootnotes() {
	first := map[string]*footnoteDef{}
	for _, d := range c.defs {
		if isFootnoteID(d.id) && first[d.id] == nil {
			first[d.id] = d
		}
	}

	// The first reference in source order gets the content.
	sort.SliceStable(c.refs, func(i, j int) bool { return posLess(c.refs[i].node.Pos, c.refs[j].node.Pos) })
	used := map[string]bool{}  // by a reference outside definitions
	named := map[string]bool{} // by a reference inside a definition
	for _, r := range c.refs {
		id, p := r.node.ID, r.node.Pos
		d := first[id]
		switch {
		case r.inDef:
			named[id] = true
			c.addError(p, CodeFootnote, fmt.Sprintf("footnote reference %q inside a footnote", id),
				"remove it; a footnote cannot contain another footnote")
		case d == nil:
			c.addError(p, CodeFootnote, fmt.Sprintf("footnote %q is not defined in this file", id),
				fmt.Sprintf(`add a line "[^%s]: text" at the top level of the file`, id))
		case used[id]:
			c.addError(p, CodeFootnote, fmt.Sprintf("second reference to footnote %q", id),
				"use a new id with its own definition")
		default:
			used[id] = true
			r.node.Children = d.content
		}
	}

	for _, d := range c.defs {
		msg, hint := "", ""
		switch {
		case !isFootnoteID(d.id):
			msg, hint = fmt.Sprintf("invalid footnote id %q", d.id),
				"use only lowercase letters a-z, digits, '_' and '-'"
		case d.misplaced:
			msg, hint = fmt.Sprintf("definition of footnote %q is inside another block", d.id),
				"move it out of the list item, blockquote, div or footnote, to the top level of the file"
		case first[d.id] != d:
			msg, hint = fmt.Sprintf("footnote %q is already defined at %s", d.id, first[d.id].pos),
				"remove this definition or give it another id"
		case d.empty:
			msg, hint = fmt.Sprintf("definition of footnote %q is empty", d.id),
				fmt.Sprintf(`write the text on the same line, as "[^%s]: text"`, d.id)
		case !d.paragraph:
			msg, hint = fmt.Sprintf("definition of footnote %q is not a paragraph", d.id),
				"a footnote holds one paragraph of text; put a backslash before the block marker for literal text"
		case !used[d.id] && !named[d.id]:
			msg, hint = fmt.Sprintf("footnote %q is never referenced", d.id),
				fmt.Sprintf(`add "[^%s]" to the text, or remove the definition`, d.id)
		default:
			continue
		}
		c.addError(d.pos, CodeFootnote, msg, hint)
	}
}

// posLess orders positions of one file.
func posLess(a, b ir.Pos) bool {
	return a.Line < b.Line || a.Line == b.Line && a.Col < b.Col
}
