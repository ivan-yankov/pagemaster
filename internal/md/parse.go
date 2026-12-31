// Package md parses the Markdown dialect of doc 03 into the IR (doc 01,
// stage 3). It knows nothing about Typst. The package holds no global
// mutable state: every Parse call builds its own goldmark parser.
package md

import (
	"bytes"
	"errors"
	"sort"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeHeading is the error code of an attribute that is not allowed on a
// heading (doc 03, Attributes).
const CodeHeading = "E-SRC-HEADING"

// Parse parses one content file. file is the name used in every node
// position. Positions are 1-based lines and 1-based byte columns; a block
// starts at its first non-whitespace character (doc 03, Dialect rules).
// Attribute sets are attached and their labels registered in a fresh label
// table; use ParseWithLabels to share one table across content files.
func Parse(src []byte, file string) (*ir.Document, error) {
	return ParseWithLabels(src, file, ir.NewLabels())
}

// File is one content file. Name is used in every position.
type File struct {
	Name string
	Src  []byte
}

// Content is the document assembled from all content files.
type Content struct {
	Doc    *ir.Document
	Labels *ir.Labels
	// Warnings never stop a build; their codes start with "W-".
	Warnings config.Errors
}

// ParseFiles parses content files in order into one document (doc 03,
// Multi-file content). Front matter is checked in the first file; in
// any other file it is an error. Labels are global across the files. All errors
// are returned together as config.Errors, in file order and by position
// within a file; the content is still returned.
func ParseFiles(files []File) (*Content, error) {
	c := &Content{Doc: &ir.Document{}, Labels: ir.NewLabels()}
	var errs config.Errors
	for i, f := range files {
		start := ir.Pos{File: f.Name, Line: 1, Col: 1}
		if i == 0 {
			c.Doc.Pos = start
		}
		block, body, found, closed := splitFrontMatter(f.Src)
		switch {
		case found && !closed:
			errs = append(errs, frontMatterError(start, "front matter is not closed",
				`end it with a line "---", or write \--- for literal text`))
			continue
		case found && i > 0:
			errs = append(errs, frontMatterError(start, "front matter is allowed only in the first content file",
				`move it to the first file, or write \--- for literal text`))
		case found:
			fmErrs, warnings := checkFrontMatter(block, f.Name)
			errs = append(errs, fmErrs...)
			c.Warnings = append(c.Warnings, warnings...)
		}
		doc, err := ParseWithLabels(body, f.Name, c.Labels)
		var list config.Errors
		if errors.As(err, &list) {
			errs = append(errs, list...)
		} else if err != nil {
			return c, err
		}
		for _, b := range doc.Children {
			c.Doc.Children = appendBlock(c.Doc.Children, b)
		}
	}
	if len(errs) > 0 {
		return c, errs
	}
	return c, nil
}

// byteOrderMark is ignored at the start of a content file (doc 03).
const byteOrderMark = "\xEF\xBB\xBF"

// parse builds the IR of one content file without registering labels. It
// returns the syntax errors, not sorted, with the document. dropped are
// blocks that are not in the document but may define labels: the content of
// invalid footnote definitions. One leading byte order mark is ignored and
// not counted in positions (doc 03).
func parse(src []byte, file string) (doc *ir.Document, dropped []ir.Node, errs config.Errors) {
	src = bytes.TrimPrefix(src, []byte(byteOrderMark))
	st := &state{blockPos: map[ast.Node]int{}, fences: map[ast.Node]*fence{}, codeSpans: map[ast.Node]codeSpan{}}
	p := newParser(st)
	root := p.Parse(text.NewReader(src))
	c := &converter{src: src, file: file, lines: lineStarts(src), st: st}
	doc = &ir.Document{Pos: ir.Pos{File: file, Line: 1, Col: 1}}
	doc.Children = c.blocks(root)
	c.matchFootnotes()
	c.unpairedMarkers()
	return doc, c.dropped, c.errs
}

// state is filled by the block parser wrappers and the inline parsers during
// one parse.
type state struct {
	// blockPos is the byte offset of the first non-whitespace character
	// of the line where a block was opened (its marker, `>` or fence).
	blockPos map[ast.Node]int
	// fences has an entry for every fenced code block.
	fences map[ast.Node]*fence
	// codeSpans has an entry for every code span.
	codeSpans map[ast.Node]codeSpan
	// markers are the runs of `*` or `_`.
	markers []*parser.Delimiter
	// brackets are the open `[` of the current block, innermost last; nil is
	// the `[` of an invalid marker.
	brackets []*parser.Delimiter
}

// blockKind selects how a wrapped goldmark block parser treats leading
// whitespace.
type blockKind int

const (
	// kindIndented opens at any indentation; the wrapped parser already
	// reads its marker at the block offset (ATX headings, divs,
	// directives, display math, figures, tables, captions, footnote
	// definitions).
	kindIndented blockKind = iota
	// kindParagraph is kindIndented, and may also start a new paragraph
	// where a footnote definition cuts off the open one.
	kindParagraph
	// kindFence is kindIndented plus a closing fence at any indentation.
	kindFence
	// kindList, kindListItem and kindQuote read their marker from the
	// start of the line, so leading whitespace is skipped before them.
	kindList
	kindListItem
	kindQuote
)

// newParser builds the goldmark parser of the dialect:
//   - no indented code block parser (INV-SRC-1); paragraphs accept lines
//     indented by four or more columns instead;
//   - block markers open at any indentation (INV-SRC-8);
//   - no HTML block, raw HTML, link or autolink parsers: those elements are
//     not in the dialect, so their source stays literal text (doc 03,
//     CommonMark constructs not in the dialect);
//   - no thematic break and no setext heading parser (the line stays text);
//   - no link reference definitions, which would silently drop lines;
//   - code spans give ir.Code (doc 03, Elements: Inline code);
//   - math is captured before emphasis (INV-SRC-7);
//   - figures, tables, footnotes, citations, cross-references and index
//     terms have their own parsers (INV-SRC-9), not the goldmark ones;
//   - hard line breaks after an escaped backslash are read (doc 03);
//   - a trailing attribute set is read before emphasis is paired;
//   - emphasis markers without a partner are recorded (INV-SRC-9).
func newParser(st *state) parser.Parser {
	wrap := func(bp parser.BlockParser, prio int, kind blockKind) util.PrioritizedValue {
		return util.Prioritized(&trackingParser{BlockParser: bp, st: st, kind: kind}, prio)
	}
	return parser.NewParser(
		parser.WithBlockParsers(
			wrap(parser.NewListParser(), 300, kindList),
			wrap(parser.NewListItemParser(), 400, kindListItem),
			wrap(parser.NewATXHeadingParser(), 600, kindIndented),
			wrap(parser.NewFencedCodeBlockParser(), 700, kindFence),
			wrap(parser.NewBlockquoteParser(), 800, kindQuote),
			wrap(divParser{}, 900, kindIndented),
			wrap(directiveParser{}, 950, kindIndented),
			wrap(mathDisplayParser{}, 960, kindIndented),
			wrap(figureParser{}, 970, kindIndented),
			wrap(tableParser{}, 975, kindIndented),
			wrap(captionParser{}, 980, kindIndented),
			wrap(footnoteDefParser{}, 985, kindIndented),
			wrap(parser.NewParagraphParser(), 1000, kindParagraph),
		),
		parser.WithInlineParsers(
			util.Prioritized(codeSpanParser{st}, 100),
			util.Prioritized(mathInlineParser{}, 200),
			util.Prioritized(imageInlineParser{st}, 300),
			util.Prioritized(bracketInlineParser{st}, 310),
			util.Prioritized(refInlineParser{}, 320),
			util.Prioritized(attrsParser{}, 330),
			util.Prioritized(backslashParser{}, 340),
			util.Prioritized(&emphasisParser{st: st}, 500),
		),
	)
}

// trackingParser wraps a goldmark block parser. It records the source
// offset of each opened block and lets block markers open at any
// indentation (INV-SRC-8). Containment still follows CommonMark content
// columns: a line belongs to a list item when it is indented at least to
// the item's content column.
type trackingParser struct {
	parser.BlockParser
	st   *state
	kind blockKind
}

func (t *trackingParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := reader.PeekLine()
	w, ws := util.IndentWidth(line, reader.LineOffset())
	// line is seg.Padding spaces (the rest of a partly consumed tab)
	// followed by source[seg.Start:].
	off := seg.Start + ws - seg.Padding
	if ws < seg.Padding {
		off = seg.Start
	}

	var node ast.Node
	var st parser.State
	switch t.kind {
	case kindList:
		if _, ok := parent.(*ast.List); ok {
			// A list is never the direct child of a list. goldmark's list
			// parser keeps a "skip" flag that only this call clears, so
			// it still runs; its result is dropped.
			t.BlockParser.Open(parent, reader, pc)
			return nil, parser.NoChildren
		}
		restore := skipIndent(reader, line, w, ws, true)
		reader = listReader{reader}
		// goldmark limits which lists may interrupt a paragraph of the same
		// parent. The paragraph of a footnote definition continues like any
		// other, so it counts as one.
		asked := parent
		if p, ok := pc.LastOpenedBlock().Node.(*ast.Paragraph); ok {
			if def, ok := p.Parent().(*footnoteDefNode); ok && def.Parent() == parent {
				asked = def
			}
		}
		node, st = t.BlockParser.Open(asked, reader, pc)
		// The list item parser reads the same marker next, from the
		// original position, so it can add the skipped width.
		if restore != nil {
			restore()
		}
	case kindListItem, kindQuote:
		restore := skipIndent(reader, line, w, ws, t.kind == kindListItem)
		if t.kind == kindListItem {
			reader = listReader{reader}
		}
		node, st = t.BlockParser.Open(parent, reader, pc)
		if node == nil {
			if restore != nil {
				restore()
			}
		} else if li, ok := node.(*ast.ListItem); ok && restore != nil {
			// Offset is the content column relative to the container;
			// goldmark counted it from the marker.
			li.Offset += w
		}
	default:
		if t.kind == kindParagraph {
			if p, ok := pc.LastOpenedBlock().Node.(*ast.Paragraph); ok && !paragraphCut(p) {
				return nil, parser.NoChildren
			}
		}
		if pc.BlockOffset() < 0 && ws < len(line) && line[ws] != '\n' {
			// goldmark compares the indent width in columns with the
			// line length in bytes, so a short line after a tab ("\t# H")
			// looks blank. The block offset is where its marker is.
			pc.SetBlockOffset(ws)
			pc.SetBlockIndent(w)
		}
		node, st = t.BlockParser.Open(parent, reader, pc)
	}
	if node != nil {
		t.st.blockPos[node] = off
		if t.kind == kindFence {
			t.st.fences[node] = newFence(reader.Source(), off, w)
		}
	}
	return node, st
}

// skipIndent advances reader past the leading whitespace of line when the
// wrapped parser would reject it: more than three columns, or (for list
// markers, whose goldmark parser accepts spaces only) any tab. It returns
// a function that restores the reader, or nil when nothing was skipped.
func skipIndent(reader text.Reader, line []byte, w, ws int, tabs bool) func() {
	if ws >= len(line) || line[ws] == '\n' {
		return nil
	}
	if w <= 3 && !(tabs && bytes.IndexByte(line[:ws], '\t') >= 0) {
		return nil
	}
	l, seg := reader.Position()
	reader.Advance(ws)
	return func() {
		reader.SetPosition(l, seg)
		reader.Advance(0) // drops the line cached by PeekLine
	}
}

func (t *trackingParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	line, _ := reader.PeekLine()
	if t.kind == kindFence {
		return t.st.fences[node].next(line, reader)
	}
	if util.IsBlank(line) {
		if li, ok := node.(*ast.ListItem); ok && t.skipItemIndent(li, line, reader, pc) {
			return parser.Continue | parser.HasChildren
		}
	} else {
		w, ws := util.IndentWidth(line, reader.LineOffset())
		switch t.kind {
		case kindList, kindListItem:
			list := node
			if t.kind == kindListItem {
				list = node.Parent()
			}
			last, _ := list.LastChild().(*ast.ListItem)
			// goldmark only tests lines indented by up to three columns
			// for a new item; an item opened at a deeper indentation has
			// a content column beyond that.
			if last != nil && last.ChildCount() > 0 && w > 3 && w < last.Offset {
				if t.kind == kindListItem {
					return parser.Close
				}
				l := list.(*ast.List)
				if ordered, marker, ok := listMarker(line[ws:]); ok && l.CanContinue(marker, ordered) {
					return parser.Continue | parser.HasChildren
				}
				return parser.Close
			}
		case kindQuote:
			if w > 3 && line[ws] == '>' {
				reader.Advance(ws)
			}
		}
	}
	if t.kind == kindList || t.kind == kindListItem {
		reader = listReader{reader}
	}
	return t.BlockParser.Continue(node, reader, pc)
}

// listMarker reports whether line starts with a list marker: `-`, `*` or
// `+`, or one to nine digits followed by `.` or `)`; the marker must be
// followed by whitespace or the end of the line, and the line is not a
// spaced marker line. It must agree with goldmark's list item parser, which
// panics when a list goes on with a line that is not an item.
func listMarker(line []byte) (ordered bool, marker byte, ok bool) {
	if spacedMarkers(line) {
		return false, 0, false
	}
	i := 0
	switch {
	case len(line) > 0 && (line[0] == '-' || line[0] == '*' || line[0] == '+'):
		i = 1
	default:
		for i < len(line) && line[i] >= '0' && line[i] <= '9' {
			i++
		}
		if i == 0 || i > 9 || i >= len(line) || (line[i] != '.' && line[i] != ')') {
			return false, 0, false
		}
		i++
		ordered = true
	}
	if rest := line[i:]; len(rest) > 0 && bytes.IndexByte([]byte(" \t\n"), rest[0]) < 0 && !bytes.HasPrefix(rest, crlf) {
		return false, 0, false
	}
	return ordered, line[i-1], true
}

var crlf = []byte("\r\n")

// spacedMarkers reports whether line, after its leading whitespace, is three
// or more `*`, or three or more `-`, separated by spaces or tabs. Such a line
// is literal text (INV-SRC-8).
func spacedMarkers(line []byte) bool {
	line = bytes.TrimLeft(line, " \t")
	if len(line) == 0 || line[0] != '*' && line[0] != '-' {
		return false
	}
	marker, n := line[0], 0
	for len(line) > 0 && line[0] == marker {
		n++
		rest := bytes.TrimLeft(line[1:], " \t")
		if len(rest) == len(line)-1 {
			line = rest
			break // not separated from what follows
		}
		line = rest
	}
	return n >= 3 && (len(line) == 0 || line[0] == '\n' || bytes.Equal(line, crlf))
}

// listReader shows goldmark's list parsers a line as doc 03 reads it. They
// do not know CRLF directly after a marker, nor that a spaced marker line is
// text. Only the line they look at changes, never the source or a position.
type listReader struct{ text.Reader }

func (r listReader) PeekLine() ([]byte, text.Segment) {
	line, seg := r.Reader.PeekLine()
	_, ws := util.IndentWidth(line, 0)
	if spacedMarkers(line) {
		line = bytes.Clone(line)
		line[ws] = 'x' // any character that is not a marker
	} else if _, _, ok := listMarker(line[ws:]); ok && bytes.HasSuffix(line, crlf) {
		line = append(bytes.Clone(line[:len(line)-len(crlf)]), '\n')
	}
	return line, seg
}

func (t *trackingParser) CanInterruptParagraph() bool {
	return t.kind == kindParagraph || t.BlockParser.CanInterruptParagraph()
}

func (t *trackingParser) CanAcceptIndentedLine() bool {
	return true
}

// converter turns the goldmark tree into IR nodes.
type converter struct {
	src   []byte
	file  string
	lines []int // byte offset of the start of each line
	st    *state
	errs  config.Errors
	// defs and refs are the footnote definitions and references read so
	// far; inDef is set while the content of a definition is converted.
	defs  []*footnoteDef
	refs  []footnoteRef
	inDef bool
	// dropped are converted blocks that are not in the document.
	dropped []ir.Node
}

// lineStarts returns the byte offset of the start of every line.
func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// pos converts a byte offset to a position.
func (c *converter) pos(off int) ir.Pos {
	if off < 0 {
		off = 0
	}
	i := sort.Search(len(c.lines), func(i int) bool { return c.lines[i] > off }) - 1
	return ir.Pos{File: c.file, Line: i + 1, Col: off - c.lines[i] + 1}
}

// blockPos returns the recorded start offset of a block node.
func (c *converter) blockPos(n ast.Node) int {
	if off, ok := c.st.blockPos[n]; ok {
		return off
	}
	return n.Pos()
}

// blocks converts the block children of n.
func (c *converter) blocks(n ast.Node) []ir.Node {
	var out []ir.Node
	// table is the last block if it is a table, for its caption line.
	// Nodes without an IR block, such as footnote definitions, do not
	// separate them.
	var table *ir.Table
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if line, ok := ch.(*captionLineNode); ok {
			if line.ofTable() {
				c.caption(line, table)
			} else {
				out = append(out, c.looseCaption(line, table != nil))
			}
			continue
		}
		b := c.block(ch)
		if b == nil {
			continue
		}
		table, _ = b.(*ir.Table)
		out = appendBlock(out, b)
	}
	return out
}

// appendBlock appends b to blocks. Adjacent lists of the same kind are one
// list (INV-SRC-4); the first keeps its start number and position.
func appendBlock(blocks []ir.Node, b ir.Node) []ir.Node {
	if l, ok := b.(*ir.List); ok && len(blocks) > 0 {
		if prev, ok := blocks[len(blocks)-1].(*ir.List); ok && prev.Ordered == l.Ordered {
			prev.Children = append(prev.Children, l.Children...)
			return blocks
		}
	}
	return append(blocks, b)
}

func (c *converter) block(n ast.Node) ir.Node {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		off := n.Pos()
		if off < 0 {
			off = c.blockPos(n)
		}
		return &ir.Paragraph{Pos: c.pos(off), Indent: c.indent(off), Children: c.inlines(n)}
	case *ast.Heading:
		return c.heading(n)
	case *ast.List:
		l := &ir.List{Pos: c.pos(c.blockPos(n)), Ordered: n.IsOrdered(), Children: c.blocks(n)}
		if l.Ordered {
			l.Start = n.Start
		}
		return l
	case *ast.ListItem:
		item := &ir.ListItem{Pos: c.pos(c.blockPos(n)), Children: c.blocks(n)}
		// A paragraph that is the first block of an item is the text of the
		// item and never gets the flag (INV-SRC-2).
		if len(item.Children) > 0 {
			if p, ok := item.Children[0].(*ir.Paragraph); ok {
				p.Indent = false
			}
		}
		return item
	case *ast.Blockquote:
		return &ir.Blockquote{Pos: c.pos(c.blockPos(n)), Children: c.blocks(n)}
	case *divNode:
		return c.div(n)
	case *divCloseNode:
		c.divClose(n)
		return nil
	case *directiveNode:
		return c.directive(n)
	case *mathDisplayNode:
		return c.mathDisplay(n)
	case *figureNode:
		return c.figure(n)
	case *tableNode:
		return c.table(n)
	case *footnoteDefNode:
		c.footnoteDef(n)
		return nil
	case *ast.FencedCodeBlock:
		return c.fenced(n)
	}
	// Every block parser of the dialect is handled above; an unknown
	// block keeps its source lines as a paragraph so no text is lost.
	return c.fallbackBlock(n)
}

// heading converts a heading. A set with an item that is not allowed is
// reported and dropped as a whole (doc 03, Attributes).
func (c *converter) heading(n *ast.Heading) ir.Node {
	h := &ir.Heading{Pos: c.pos(c.blockPos(n)), Level: n.Level, Attrs: blockAttrs(n)}
	if fault := attrsFault(h.Attrs); fault != "" {
		c.addError(h.Pos, CodeHeading, "invalid heading attributes: "+fault,
			`only "#sec:name" ("#app:name" for an appendix) and "-" are allowed after a heading, for example "# Title {#sec:name}"`)
		h.Attrs = ir.Attrs{}
	}
	h.Children = c.inlines(n)
	return h
}

// indent reports whether the paragraph whose first character is at off
// gets the first-line-indent flag (INV-SRC-2): the whitespace before it,
// counted from the line start or after the last blockquote marker and one
// optional space, ends in a TAB. Any other character before it (a list
// marker on the same line) means no flag. That the first paragraph of a list
// item never gets the flag is handled by the caller, block.
func (c *converter) indent(off int) bool {
	if off <= 0 || off > len(c.src) {
		return false
	}
	pre := c.src[bytes.LastIndexByte(c.src[:off], '\n')+1 : off]
	if i := bytes.LastIndexByte(pre, '>'); i >= 0 {
		pre = pre[i+1:]
		if len(pre) > 0 && pre[0] == ' ' {
			pre = pre[1:]
		}
	}
	if len(pre) == 0 || pre[len(pre)-1] != '\t' {
		return false
	}
	for _, b := range pre {
		if b != ' ' && b != '\t' {
			return false
		}
	}
	return true
}

// fallbackBlock renders an unexpected block as a literal paragraph.
func (c *converter) fallbackBlock(n ast.Node) ir.Node {
	lines := n.Lines()
	if lines.Len() == 0 {
		return nil
	}
	start := lines.At(0).Start
	var v []byte
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		v = append(v, seg.Value(c.src)...)
	}
	return &ir.Paragraph{Pos: c.pos(start), Children: []ir.Node{&ir.Text{Pos: c.pos(start), Value: string(v)}}}
}

// inlines converts the inline children of n.
func (c *converter) inlines(n ast.Node) []ir.Node {
	var out []ir.Node
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if t, ok := ch.(*ast.Text); ok {
			nodes, last := c.text(t)
			out = append(out, nodes...)
			ch = last
			continue
		}
		out = append(out, c.inline(ch)...)
	}
	return out
}

// inline converts an inline node that is not text; see text.
func (c *converter) inline(n ast.Node) []ir.Node {
	switch n := n.(type) {
	case *ast.CodeSpan:
		code := c.st.codeSpans[n]
		return []ir.Node{&ir.Code{Pos: c.pos(code.start), Text: code.text}}
	case *mathInlineNode:
		if fault := unclosedDelimiter(n.body); fault != nil {
			c.addError(c.pos(n.start), CodeMathDelimiter, fault.message, fault.hint)
		}
		return []ir.Node{&ir.MathInline{Pos: c.pos(n.start), Source: string(n.body)}}
	case *attrsNode:
		return nil // see blockAttrs
	case *badMarkerNode:
		return []ir.Node{c.badMarker(n)}
	case *footnoteRefNode:
		return []ir.Node{c.footnoteRef(n)}
	case *citationNode:
		return []ir.Node{&ir.Citation{Pos: c.pos(n.start), Keys: n.keys}}
	case *indexTermNode:
		return []ir.Node{&ir.IndexTerm{Pos: c.pos(n.start), Children: c.inlines(n)}}
	case *badIndexTermNode:
		return []ir.Node{c.badIndexTerm(n)}
	case *refNode:
		return []ir.Node{&ir.Ref{Pos: c.pos(n.start), Label: n.label}}
	case *ast.Emphasis:
		off := c.inlineStart(n)
		p := c.pos(off)
		kids := c.inlines(n)
		switch {
		case n.Level == 1:
			return []ir.Node{&ir.Emphasis{Pos: p, Children: kids}}
		case off < len(c.src) && c.src[off] == '_':
			// `__x__` is underline in this dialect (doc 03, Elements).
			return []ir.Node{&ir.Underline{Pos: p, Children: kids}}
		default:
			return []ir.Node{&ir.Strong{Pos: p, Children: kids}}
		}
	}
	// No other inline parser is enabled; keep any content as is.
	return c.inlines(n)
}

// codeSpan is the source range of a code span, with its backticks, and its
// text.
type codeSpan struct {
	span
	text string
}

// codeSpanParser is the inline parser of code spans. goldmark's own parser
// does not know CRLF when it strips the content.
type codeSpanParser struct{ st *state }

func (codeSpanParser) Trigger() []byte { return []byte{'`'} }

func (p codeSpanParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, seg := block.PeekLine()
	start, run := seg.Start, delimRun(line, 0)
	block.Advance(run)
	l, pos := block.Position()
	var body []byte
	for {
		line, seg = block.PeekLine()
		if line == nil {
			// Not closed: the whole run is text.
			block.SetPosition(l, pos)
			return ast.NewTextSegment(text.NewSegment(start, start+run))
		}
		for i := 0; i < len(line); i++ {
			if line[i] != '`' {
				continue
			}
			n := delimRun(line, i)
			if n == run {
				n := ast.NewCodeSpan()
				p.st.codeSpans[n] = codeSpan{
					span: span{start: start, stop: seg.Start + i + run},
					text: codeSpanText(append(body, line[:i]...)),
				}
				block.Advance(i + run)
				return n
			}
			i += n - 1
		}
		body = append(body, line...)
		block.AdvanceLine()
	}
}

// codeSpanText applies the CommonMark rules to the content of a code span:
// a line end is a space, and one space is stripped at both ends if both have
// one and there is other content.
func codeSpanText(body []byte) string {
	body = bytes.ReplaceAll(body, crlf, []byte("\n"))
	body = bytes.ReplaceAll(body, []byte("\n"), []byte(" "))
	if !util.IsBlank(body) && body[0] == ' ' && body[len(body)-1] == ' ' {
		body = body[1 : len(body)-1]
	}
	return string(body)
}

// literal applies the CommonMark text rules goldmark leaves to its
// renderer: a backslash before ASCII punctuation is removed, and an entity
// or numeric character reference is replaced by its character. One pass, so
// an escaped `\&` or a decoded `&amp;` is never decoded again.
func literal(v []byte) string {
	out := make([]byte, 0, len(v))
	for i := 0; i < len(v); i++ {
		b := v[i]
		if b == '\\' && i+1 < len(v) && util.IsPunct(v[i+1]) {
			out = append(out, v[i+1])
			i++
			continue
		}
		if b == '&' {
			if end := bytes.IndexByte(v[i:min(len(v), i+maxRefLen)], ';'); end > 1 {
				ref := v[i : i+end+1]
				if r := util.ResolveNumericReferences(util.ResolveEntityNames(ref)); !bytes.Equal(r, ref) {
					out = append(out, r...)
					i += end
					continue
				}
			}
		}
		out = append(out, b)
	}
	return string(out)
}

// maxRefLen bounds the length of a character reference such as
// "&CounterClockwiseContourIntegral;".
const maxRefLen = 40

// inlineStart returns the byte offset where an inline node starts. For
// emphasis that is the opening delimiter, Level bytes before its content.
func (c *converter) inlineStart(n ast.Node) int {
	switch n := n.(type) {
	case *ast.Text:
		return n.Segment.Start
	case *mathInlineNode:
		return n.start
	case spanned:
		start, _ := n.bounds()
		return start
	case *ast.Emphasis:
		if f := n.FirstChild(); f != nil {
			return c.inlineStart(f) - n.Level
		}
	case *ast.CodeSpan:
		return c.st.codeSpans[n].start
	}
	if p := n.Pos(); p >= 0 {
		return p
	}
	if prev := n.PreviousSibling(); prev != nil {
		return c.inlineEnd(prev)
	}
	if parent := n.Parent(); parent != nil && parent.Pos() >= 0 {
		return parent.Pos()
	}
	return 0
}

// inlineEnd returns the byte offset just after an inline node.
func (c *converter) inlineEnd(n ast.Node) int {
	switch n := n.(type) {
	case *ast.Text:
		return n.Segment.Stop
	case *mathInlineNode:
		return n.stop
	case spanned:
		_, stop := n.bounds()
		return stop
	case *ast.Emphasis:
		if l := n.LastChild(); l != nil {
			return c.inlineEnd(l) + n.Level
		}
	case *ast.CodeSpan:
		return c.st.codeSpans[n].stop
	}
	return c.inlineStart(n)
}
