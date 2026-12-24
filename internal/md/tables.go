package md

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeTable is the error code of invalid table rows and caption lines
// (doc 03, Tables).
const CodeTable = "E-SRC-TABLE"

var (
	kindTable     = ast.NewNodeKind("PipeTable")
	kindTableRow  = ast.NewNodeKind("PipeTableRow")
	kindTableCell = ast.NewNodeKind("PipeTableCell")
	kindCaption   = ast.NewNodeKind("TableCaption")
)

// tableNode is a run of lines that start with `|`. Its children are the
// rows; a valid delimiter row is kept apart.
type tableNode struct {
	ast.BaseBlock
	lines int
	// delimStart is the source offset of the delimiter row, or -1 if it is
	// missing or malformed. aligns has one entry per delimiter cell.
	delimStart int
	aligns     []ir.Align
}

func (n *tableNode) Kind() ast.NodeKind { return kindTable }

func (n *tableNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// tableRowNode is the header or a body row.
type tableRowNode struct {
	ast.BaseBlock
	start  int
	closed bool // ends with an unescaped pipe
}

func (n *tableRowNode) Kind() ast.NodeKind { return kindTableRow }

func (n *tableRowNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// tableCellNode is a cell. It is a block of its own, so inline content never
// crosses a cell border.
type tableCellNode struct {
	ast.BaseBlock
	start int
}

func (n *tableCellNode) Kind() ast.NodeKind { return kindTableCell }

func (n *tableCellNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// tableParser is the block parser of pipe tables. Every line that starts
// with `|` belongs to a table; faults are reported at conversion.
type tableParser struct{}

func (tableParser) Trigger() []byte { return []byte{'|'} }

func (tableParser) Open(_ ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	n := &tableNode{delimStart: -1}
	if !n.read(reader) {
		return nil, parser.NoChildren
	}
	return n, parser.NoChildren
}

func (tableParser) Continue(node ast.Node, reader text.Reader, _ parser.Context) parser.State {
	if !node.(*tableNode).read(reader) {
		return parser.Close
	}
	reader.AdvanceToEOL()
	return parser.Continue | parser.NoChildren
}

func (tableParser) Close(ast.Node, text.Reader, parser.Context) {}

func (tableParser) CanInterruptParagraph() bool { return true }

func (tableParser) CanAcceptIndentedLine() bool { return true }

// read adds the current line to the table; it returns false if the line is
// not a table line.
func (n *tableNode) read(reader text.Reader) bool {
	off, line := restOfLine(reader)
	if len(line) == 0 || line[0] != '|' {
		return false
	}
	n.lines++
	cells, closed := splitRow(line)
	if n.lines == 2 && closed {
		if aligns, ok := delimiterAligns(line, cells); ok {
			n.delimStart, n.aligns = off, aligns
			return true
		}
	}
	row := &tableRowNode{start: off, closed: closed}
	for _, c := range cells {
		cell := &tableCellNode{start: off + c.start}
		content := setContent(cell, cell.start, line[c.start:c.stop])
		if cell.Lines().Len() > 0 {
			cell.start = content
		}
		row.AppendChild(row, cell)
	}
	n.AppendChild(n, row)
	return true
}

// splitRow returns the cells of a line that starts with `|`, as ranges
// between the pipes. closed is false if the line does not end with an
// unescaped pipe; the last cell then ends at the line end.
func splitRow(line []byte) (cells []span, closed bool) {
	start := 1
	for i := 1; i < len(line); {
		switch line[i] {
		case '\\':
			i += 2
		case '`', '$':
			i = skipVerbatim(line, i)
		case '|':
			cells = append(cells, span{start, i})
			i++
			start = i
		default:
			i++
		}
	}
	if start == len(line) && len(cells) > 0 {
		return cells, true
	}
	return append(cells, span{start, len(line)}), false
}

// delimiterAligns reads the cells of a delimiter row; ok is false if one is
// malformed.
func delimiterAligns(line []byte, cells []span) (aligns []ir.Align, ok bool) {
	for _, c := range cells {
		cell := bytes.Trim(line[c.start:c.stop], mathSpace)
		dashes := bytes.TrimPrefix(cell, []byte(":"))
		left := len(dashes) < len(cell)
		inner := bytes.TrimSuffix(dashes, []byte(":"))
		right := len(inner) < len(dashes)
		if len(inner) == 0 || len(bytes.Trim(inner, "-")) > 0 {
			return nil, false
		}
		align := ir.AlignDefault
		switch {
		case left && right:
			align = ir.AlignCenter
		case left:
			align = ir.AlignLeft
		case right:
			align = ir.AlignRight
		}
		aligns = append(aligns, align)
	}
	return aligns, true
}

// table converts a pipe table and reports at most one error per row.
func (c *converter) table(n *tableNode) ir.Node {
	t := &ir.Table{Pos: c.pos(c.blockPos(n))}
	header := n.FirstChild().(*tableRowNode)
	t.Header = c.tableRow(header)
	columns := len(t.Header.Cells)
	t.Align = make([]ir.Align, columns)
	copy(t.Align, n.aligns)

	valid := n.delimStart >= 0
	rowError := func(p ir.Pos, closed bool, cells int) {
		switch {
		case !valid:
			// Only the delimiter row is reported.
		case !closed:
			c.addError(p, CodeTable, `table row does not end with "|"`, `end the row with "|"`)
		case cells != columns:
			c.addError(p, CodeTable, fmt.Sprintf("table row has %d cells, the header has %d", cells, columns),
				`give every row the same number of cells; write "\|" for a literal pipe`)
		}
	}
	if !valid {
		c.addError(t.Pos, CodeTable, "the second line of the table is not a valid delimiter row",
			`add a line such as "|---|:-:|" after the header, or write "\|" at the line start for literal text`)
	}
	rowError(t.Header.Pos, header.closed, columns)
	if valid {
		rowError(c.pos(n.delimStart), true, len(n.aligns))
	}
	for ch := header.NextSibling(); ch != nil; ch = ch.NextSibling() {
		row := ch.(*tableRowNode)
		r := c.tableRow(row)
		t.Rows = append(t.Rows, r)
		rowError(r.Pos, row.closed, len(r.Cells))
	}
	return t
}

func (c *converter) tableRow(n *tableRowNode) *ir.TableRow {
	r := &ir.TableRow{Pos: c.pos(n.start)}
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		cell := ch.(*tableCellNode)
		r.Cells = append(r.Cells, &ir.TableCell{Pos: c.pos(cell.start), Children: c.inlines(cell)})
	}
	return r
}

// captionLineNode is a line that starts with `:` and whitespace.
type captionLineNode struct {
	ast.BaseBlock
	// lead is the colon and the whitespace after it.
	lead string
}

func (n *captionLineNode) Kind() ast.NodeKind { return kindCaption }

func (n *captionLineNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// ofTable reports whether n is the caption of the table before it. Only
// blocks without an IR node may stand between them. It is valid when all
// blocks are read, so also in the inline parsers.
func (n *captionLineNode) ofTable() bool {
	for prev := n.PreviousSibling(); prev != nil; prev = prev.PreviousSibling() {
		switch prev.(type) {
		case *footnoteDefNode, *divCloseNode:
			continue
		case *tableNode:
			return true
		}
		return false
	}
	return false
}

// captionParser is the block parser of table caption lines.
type captionParser struct{}

func (captionParser) Trigger() []byte { return []byte{':'} }

func (captionParser) Open(_ ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	off, line := restOfLine(reader)
	if len(line) == 0 || line[0] != ':' || len(line) > 1 && !util.IsSpace(line[1]) {
		return nil, parser.NoChildren
	}
	n := &captionLineNode{}
	n.lead = string(line[:setContent(n, off+1, line[1:])-off])
	return n, parser.NoChildren
}

func (captionParser) Continue(ast.Node, text.Reader, parser.Context) parser.State {
	return parser.Close
}

func (captionParser) Close(ast.Node, text.Reader, parser.Context) {}

func (captionParser) CanInterruptParagraph() bool { return true }

func (captionParser) CanAcceptIndentedLine() bool { return true }

// caption adds a caption line to its table and reports at most one error.
func (c *converter) caption(n *captionLineNode, t *ir.Table) {
	const hint = `write the caption as ": Caption {#tbl:name}"`
	pos := c.pos(c.blockPos(n))
	if n.Lines().Len() == 0 {
		c.addError(pos, CodeTable, "empty table caption", hint+", or remove the line")
		return
	}
	if a := blockAttrs(n); attrsFault(a) != "" {
		c.addError(pos, CodeTable, "invalid table caption: "+attrsFault(a), hint+`; only "#tbl:name" and "-" are allowed`)
	} else {
		t.Attrs = a
	}
	if kids := c.inlines(n); len(kids) > 0 {
		t.Caption = &ir.Caption{Pos: pos, Children: kids}
	}
}

// looseCaption converts a caption line without a table to a paragraph.
func (c *converter) looseCaption(n *captionLineNode, second bool) ir.Node {
	off := c.blockPos(n)
	pos := c.pos(off)
	msg := "table caption without a table before it"
	if second {
		msg = "the table already has a caption line"
	}
	c.addError(pos, CodeTable, msg, `put one caption line directly after its table, or write "\:" for literal text`)
	return &ir.Paragraph{Pos: pos, Indent: c.indent(off), Children: append(
		[]ir.Node{&ir.Text{Pos: pos, Value: n.lead}}, c.inlines(n)...)}
}
