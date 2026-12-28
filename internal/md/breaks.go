package md

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// backslashParser reads the hard line breaks that goldmark does not handle (doc 03,
// Hard line breaks). A backslash gets here only if it is not itself escaped.
//   - After an escaped backslash goldmark reads the last one of `\\\` as text.
//   - goldmark takes a backslash at the end of its text, in `\\\` and before two
//     spaces, as the escape of the first character of the next line.
type backslashParser struct{}

func (backslashParser) Trigger() []byte { return []byte{'\\'} }

func (backslashParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, seg := block.PeekLine()
	rest, ok := bytes.CutSuffix(line[1:], []byte("\n"))
	if !ok {
		return nil // the last line of the block
	}
	size := 0 // of the text before the break
	switch string(bytes.TrimSuffix(rest, []byte("\r"))) {
	case "":
	case "  ":
		size = 1 // the spaces are the break, the backslash is text
	default:
		return nil
	}
	t := ast.NewTextSegment(text.NewSegment(seg.Start, seg.Start+size))
	t.SetHardLineBreak(true)
	block.AdvanceLine()
	return t
}

// text converts n and the text nodes after it that continue it, and the line end after
// them. goldmark cuts a text before a backslash, because backslashParser looks at it. It
// returns the last node it has read.
func (c *converter) text(n *ast.Text) (out []ir.Node, last *ast.Text) {
	start := n.Segment.Start
	for !n.SoftLineBreak() && !n.HardLineBreak() {
		next, ok := n.NextSibling().(*ast.Text)
		if !ok || next.Segment.Start != n.Segment.Stop || !bytes.HasPrefix(c.src[next.Segment.Start:], []byte(`\`)) {
			break
		}
		n = next
	}
	v := literal(c.src[start:n.Segment.Stop])
	if n.SoftLineBreak() {
		v += "\n"
	}
	if v != "" || !n.HardLineBreak() {
		out = append(out, &ir.Text{Pos: c.pos(start), Value: v})
	}
	if n.HardLineBreak() {
		out = append(out, &ir.LineBreak{Pos: c.pos(c.breakStart(n.Segment.Stop))})
	}
	return out, n
}

// breakStart returns the offset of the hard line break at the end of the line of off: its
// backslash, or the first of the spaces directly before the line end.
func (c *converter) breakStart(off int) int {
	rest := c.src[off:]
	if i := bytes.IndexByte(rest, '\n'); i >= 0 {
		rest = bytes.TrimSuffix(rest[:i], []byte("\r"))
	}
	if bytes.HasSuffix(rest, []byte(`\`)) {
		return off + len(rest) - 1
	}
	return off + len(bytes.TrimRight(rest, " "))
}
