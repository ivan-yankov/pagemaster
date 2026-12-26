package md

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeCitation is the error code of an invalid `[@` (doc 03, Citations).
const CodeCitation = "E-SRC-CITATION"

var (
	kindBadMarker   = ast.NewNodeKind("BadMarker")
	kindFootnoteRef = ast.NewNodeKind("FootnoteRef")
	kindCitation    = ast.NewNodeKind("Citation")
	kindRef         = ast.NewNodeKind("CrossRef")
)

// span is the source range of an inline node, with its delimiters.
type span struct{ start, stop int }

func (s span) bounds() (start, stop int) { return s.start, s.stop }

// spanned is an inline node that knows its own source range.
type spanned interface {
	bounds() (start, stop int)
}

// markerLen is the length of every running-text marker of INV-SRC-9.
const markerLen = 2

// badMarkerNode is a running-text marker that starts no element. It becomes
// literal text and an error at conversion.
type badMarkerNode struct {
	ast.BaseInline
	span
	code, msg, hint string
}

func (n *badMarkerNode) Kind() ast.NodeKind { return kindBadMarker }

func (n *badMarkerNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Code": n.code}, nil)
}

// badMarker consumes only the marker at the reader, so reading continues
// right after it.
func badMarker(block text.Reader, code, msg, hint string) ast.Node {
	_, seg := block.Position()
	block.Advance(markerLen)
	return &badMarkerNode{span: span{seg.Start, seg.Start + markerLen}, code: code, msg: msg, hint: hint}
}

// footnoteRefNode is `[^id]` with a valid id.
type footnoteRefNode struct {
	ast.BaseInline
	span
	id string
}

func (n *footnoteRefNode) Kind() ast.NodeKind { return kindFootnoteRef }

func (n *footnoteRefNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"ID": n.id}, nil)
}

// citationNode is `[@a; @b]`.
type citationNode struct {
	ast.BaseInline
	span
	keys []string
}

func (n *citationNode) Kind() ast.NodeKind { return kindCitation }

func (n *citationNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Keys": strings.Join(n.keys, " ")}, nil)
}

// refNode is `{@kind:name}`.
type refNode struct {
	ast.BaseInline
	span
	label string
}

func (n *refNode) Kind() ast.NodeKind { return kindRef }

func (n *refNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Label": n.label}, nil)
}

// imageInlineParser reports `![` in running text. A figure line never gets
// here: its block parser takes it.
type imageInlineParser struct{ st *state }

func (imageInlineParser) Trigger() []byte { return []byte{'!'} }

func (p imageInlineParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if !startsImage(line) {
		return nil
	}
	p.st.openMarkerBracket()
	return badMarker(block, CodeFigure, "image inside running text",
		`put the figure on a line of its own, or write "\![" for literal text`)
}

// bracketInlineParser reads footnote references, citations and index terms.
type bracketInlineParser struct{ st *state }

func (bracketInlineParser) Trigger() []byte { return []byte{'[', ']'} }

// CloseBlock forgets the open brackets: a term does not cross blocks.
func (p bracketInlineParser) CloseBlock(ast.Node, text.Reader, parser.Context) {
	p.st.brackets = nil
}

func (p bracketInlineParser) Parse(_ ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, seg := block.PeekLine()
	switch {
	case line[0] == ']':
		return p.st.closeBracket(block, pc)
	case bytes.HasPrefix(line, []byte("[^")):
		n := markerLen
		for n < len(line) && isFootnoteIDByte(line[n]) {
			n++
		}
		if n == markerLen || n == len(line) || line[n] != ']' {
			p.st.openMarkerBracket()
			return badMarker(block, CodeFootnote, "invalid footnote reference",
				`write "[^id]" with lowercase letters a-z, digits, '_' and '-', or "\[^" for literal text`)
		}
		block.Advance(n + 1)
		return &footnoteRefNode{span: span{seg.Start, seg.Start + n + 1}, id: string(line[markerLen:n])}
	case bytes.HasPrefix(line, []byte("[@")):
		l, pos := block.Position()
		if n := parseCitation(block); n != nil {
			return n
		}
		block.SetPosition(l, pos)
		p.st.openMarkerBracket()
		return badMarker(block, CodeCitation, "invalid citation",
			`write "[@key]" or "[@a; @b]" without page numbers or other text, or "\[@" for literal text`)
	}
	return p.st.openBracket(block, pc)
}

// parseCitation reads a citation, which may cross line breaks. It returns
// nil if the source is not a valid one; the reader is then anywhere.
func parseCitation(block text.Reader) ast.Node {
	_, seg := block.Position()
	n := &citationNode{span: span{start: seg.Start}}
	block.Advance(1)
	for {
		line, _ := block.PeekLine()
		if len(line) == 0 || line[0] != '@' {
			return nil
		}
		size := citationKeyLen(line[1:])
		if size == 0 {
			return nil
		}
		n.keys = append(n.keys, string(line[1:1+size]))
		block.Advance(1 + size)
		skipSpace(block)
		switch block.Peek() {
		case ']':
			_, seg = block.Position()
			n.stop = seg.Start + 1
			block.Advance(1)
			return n
		case ';':
			block.Advance(1)
			skipSpace(block)
		default:
			return nil
		}
	}
}

// skipSpace advances over whitespace and line breaks.
func skipSpace(block text.Reader) {
	for isMathSpace(block.Peek()) {
		block.Advance(1)
	}
}

// citationKeyLen returns the length in bytes of the key at the start of b.
func citationKeyLen(b []byte) int {
	i := 0
	for i < len(b) {
		r, size := utf8.DecodeRune(b[i:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-:.+/", r) {
			break
		}
		i += size
	}
	return i
}

// refInlineParser reads cross-references.
type refInlineParser struct{}

func (refInlineParser) Trigger() []byte { return []byte{'{'} }

func (refInlineParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, seg := block.PeekLine()
	if !bytes.HasPrefix(line, []byte("{@")) {
		return nil
	}
	const hint = `write "{@kind:name}", for example "{@sec:intro}", or "\{@" for literal text`
	size := bytes.IndexAny(line[markerLen:], "{}\r\n")
	if size < 0 || line[markerLen+size] != '}' {
		return badMarker(block, ir.CodeLabelSyntax, `cross-reference has no closing "}"`, hint)
	}
	label := string(line[markerLen : markerLen+size])
	if err := ir.NewLabels().Add(label, ir.Pos{}); err != nil {
		msg := err.Error()
		var ce *config.Error
		if errors.As(err, &ce) {
			msg = ce.Message
		}
		return badMarker(block, ir.CodeLabelSyntax, "invalid cross-reference: "+msg, hint)
	}
	stop := markerLen + size + 1
	block.Advance(stop)
	return &refNode{span: span{seg.Start, seg.Start + stop}, label: label}
}

// badMarker converts an invalid marker to literal text and reports it.
func (c *converter) badMarker(n *badMarkerNode) ir.Node {
	p := c.pos(n.start)
	c.addError(p, n.code, n.msg, n.hint)
	return &ir.Text{Pos: p, Value: string(c.src[n.start:n.stop])}
}

// skipVerbatim returns the offset after the inline code or math that starts
// at line[i], which is a backtick or `$`. If none starts there, it returns
// the offset after the literal delimiter run. It must agree with the inline
// parsers of code and math: it decides which `|` and `]` they will hide.
func skipVerbatim(line []byte, i int) int {
	run := delimRun(line, i)
	if line[i] == '`' {
		for j := i + run; j < len(line); {
			if line[j] != '`' {
				j++
				continue
			}
			end := j + delimRun(line, j)
			if end-j == run {
				return end
			}
			j = end
		}
		return i + run
	}
	if run > 1 || i+1 == len(line) || isMathSpace(line[i+1]) {
		return i + run
	}
	j := unescapedDollar(line[i+1:])
	if j < 0 {
		return i + 1
	}
	end := i + 1 + j
	if isMathSpace(line[end-1]) || end+1 < len(line) && line[end+1] >= '0' && line[end+1] <= '9' {
		return i + 1
	}
	return end + 1
}

// delimRun returns how often the byte line[i] is repeated from i on.
func delimRun(line []byte, i int) int {
	n := 1
	for i+n < len(line) && line[i+n] == line[i] {
		n++
	}
	return n
}

// restOfLine returns the current line from its first non-blank character,
// without trailing whitespace, and the source offset of that character.
func restOfLine(reader text.Reader) (off int, line []byte) {
	peeked, seg := reader.PeekLine()
	// The first seg.Padding bytes of peeked are not in the source.
	off = seg.Start + max(0, len(peeked)-len(bytes.TrimLeft(peeked, " \t"))-seg.Padding)
	return off, bytes.TrimRight(reader.Source()[off:seg.Stop], mathSpace)
}

// setContent makes the source range [start, start+len(b)), without outer
// whitespace, the inline content of block n. It returns where it starts.
func setContent(n ast.Node, start int, b []byte) int {
	trimmed := bytes.TrimLeft(b, mathSpace)
	start += len(b) - len(trimmed)
	trimmed = bytes.TrimRight(trimmed, mathSpace)
	if len(trimmed) > 0 {
		n.Lines().Append(text.NewSegment(start, start+len(trimmed)))
	}
	return start
}

// attrsFault describes the first item of a that is not allowed where only
// `#id` and `-` are; it is empty if there is none.
func attrsFault(a ir.Attrs) string {
	switch {
	case len(a.Classes) > 0:
		return fmt.Sprintf("class %q is not allowed here", "."+a.Classes[0])
	case len(a.Pairs) > 0:
		return fmt.Sprintf("attribute %q is not allowed here", a.Pairs[0].Key)
	}
	return ""
}
