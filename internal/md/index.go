package md

import (
	"bytes"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeIndex is the error code of an invalid index term (doc 03, Index terms).
const CodeIndex = "E-SRC-INDEX"

var (
	kindIndexTerm    = ast.NewNodeKind("IndexTerm")
	kindBadIndexTerm = ast.NewNodeKind("BadIndexTerm")
)

// indexTermNode is `[term]{.idx}`. Its children are the content of the term.
type indexTermNode struct {
	ast.BaseInline
	span
}

func (n *indexTermNode) Kind() ast.NodeKind { return kindIndexTerm }

func (n *indexTermNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// badIndexTermNode is the end of an invalid index term, from its `]`. It becomes
// literal text and an error at conversion; what is before it is read as usual.
type badIndexTermNode struct {
	ast.BaseInline
	span
	open int // source offset of the `[`
	msg  string
}

func (n *badIndexTermNode) Kind() ast.NodeKind { return kindBadIndexTerm }

func (n *badIndexTermNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Message": n.msg}, nil)
}

func (c *converter) badIndexTerm(n *badIndexTermNode) ir.Node {
	c.addError(c.pos(n.open), CodeIndex, n.msg,
		`write [term]{.idx} with plain or emphasized text, or a backslash before the "[" for literal text`)
	return &ir.Text{Pos: c.pos(n.start), Value: string(c.src[n.start:n.stop])}
}

// openBracket reads a `[` that may open an index term. It is a delimiter that never
// pairs, so goldmark turns it into text if it opens none, and pairing inside a term
// can stop at it.
func (s *state) openBracket(block text.Reader, pc parser.Context) ast.Node {
	_, seg := block.Position()
	d := parser.NewDelimiter(false, false, 1, '[', nil)
	d.Segment = seg.WithStop(seg.Start + 1)
	block.Advance(1)
	pc.PushDelimiter(d)
	s.brackets = append(s.brackets, d)
	return d
}

// openMarkerBracket records the `[` of an invalid marker. It opens no index term, but
// the `]` that matches it is not the end of one either.
func (s *state) openMarkerBracket() { s.brackets = append(s.brackets, nil) }

// closeBracket reads a `]`. It returns nil if the `]` does not end an index term.
func (s *state) closeBracket(block text.Reader, pc parser.Context) ast.Node {
	if len(s.brackets) == 0 {
		return nil
	}
	open := s.brackets[len(s.brackets)-1]
	s.brackets = s.brackets[:len(s.brackets)-1]
	line, seg := block.PeekLine()
	if open == nil || !bytes.HasPrefix(line, []byte("]{")) || bytes.HasPrefix(line, []byte("]{@")) {
		return nil
	}

	start, size, msg := open.Segment.Start, len("]{"), ""
	if i := bytes.IndexByte(line, '}'); i < 0 {
		msg = `the set after "]" has no closing "}" on its line`
	} else {
		size = i + 1
		if set := line[len("]{"):i]; string(bytes.Trim(set, " \t")) != ".idx" {
			msg = `the set directly after "]" is not {.idx}`
		}
	}
	if msg == "" && !isTermContent(open) {
		msg = "index term with content other than text and emphasis"
	}
	if msg == "" {
		s.pairInTerm(open, seg.Start, block.Source(), pc)
		if isBlank(open.NextSibling(), block.Source()) {
			msg = "index term without text"
		}
	}
	block.Advance(size)
	stop := seg.Start + size
	if msg != "" {
		return &badIndexTermNode{span: span{seg.Start, stop}, open: start, msg: msg}
	}

	n := &indexTermNode{span: span{start, stop}}
	for ch := open.NextSibling(); ch != nil; {
		next := ch.NextSibling()
		n.AppendChild(n, ch) // removes it from parent
		ch = next
	}
	open.Length = 0 // removed without leaving text
	pc.RemoveDelimiter(open)
	return n
}

// isTermContent reports whether only text, emphasis and line breaks follow open in its block.
// Emphasis is not paired yet, so there are no nested nodes to look at. An invalid
// marker or term is text.
func isTermContent(open ast.Node) bool {
	for n := open.NextSibling(); n != nil; n = n.NextSibling() {
		switch n.(type) {
		case *ast.CodeSpan, *mathInlineNode, *footnoteRefNode, *citationNode, *refNode, *indexTermNode:
			return false
		}
	}
	return true
}

// pairInTerm pairs the emphasis markers between open and the `]` at end. A term is a
// block of its own for them (doc 03, Emphasis markers), so its brackets do not count as
// the characters next to a marker.
func (s *state) pairInTerm(open *parser.Delimiter, end int, src []byte, pc parser.Context) {
	for d := pc.LastDelimiter(); d != open; d = d.PreviousDelimiter {
		if d.Char == '[' {
			continue
		}
		before := ' '
		if d.Segment.Start > open.Segment.Stop {
			before, _ = utf8.DecodeLastRune(src[:d.Segment.Start])
		}
		own := parser.ScanDelimiter(src[d.Segment.Start:end], before, 1, d.Processor)
		d.CanOpen, d.CanClose = own.CanOpen, own.CanClose
	}
	parser.ProcessDelimiters(open, pc)
}

// isBlank reports whether n and the nodes after it have only white space as text. A line
// break is a flag of a text node, so it counts as white space.
func isBlank(n ast.Node, src []byte) bool {
	for ; n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Text:
			if len(bytes.Trim([]byte(literal(n.Segment.Value(src))), mathSpace)) > 0 {
				return false
			}
		case *ast.Emphasis:
			if !isBlank(n.FirstChild(), src) {
				return false
			}
		default:
			return false
		}
	}
	return true
}
