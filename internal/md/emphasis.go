package md

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// CodeEmphasis is the error code of an emphasis marker without a partner
// (doc 03, Emphasis markers).
const CodeEmphasis = "E-SRC-EMPHASIS"

// emphasisParser is the inline parser of `*` and `_`. goldmark pairs the
// runs; as their delimiter processor, this type observes the pairs, because
// goldmark turns what is left of a run into ordinary text.
type emphasisParser struct {
	st *state
	// closer is the closing run goldmark tried last. When a pair matches,
	// it is the closer of that pair.
	closer *parser.Delimiter
}

func (*emphasisParser) Trigger() []byte { return []byte{'*', '_'} }

func (p *emphasisParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, seg := block.PeekLine()
	run := delimRun(line, 0)
	if _, ok := trailingAttrs(parent, line[run:]); ok {
		// The set is not content, so the run is the end of its block.
		line = line[:run]
	}
	d := parser.ScanDelimiter(line, before, 1, p)
	d.Segment = seg.WithStop(seg.Start + run)
	block.Advance(run)
	pc.PushDelimiter(d)
	p.st.markers = append(p.st.markers, d)
	return d
}

func (*emphasisParser) IsDelimiter(b byte) bool { return b == '*' || b == '_' }

func (p *emphasisParser) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	p.closer = closer
	return opener.Char == closer.Char
}

// OnMatch is called after n characters of both runs are consumed. goldmark
// always cuts a run at its end, but a closer loses its first characters.
func (p *emphasisParser) OnMatch(n int) ast.Node {
	seg := &p.closer.Segment
	seg.Start += n
	seg.Stop += n
	return ast.NewEmphasis(n)
}

// unpairedMarkers reports every marker that has characters left without a
// partner. The segment of a marker is what pairing has left of it. A run that can
// neither open nor close emphasis is not a marker.
func (c *converter) unpairedMarkers() {
	for _, d := range c.st.markers {
		if d.Length > 0 && (d.CanOpen || d.CanClose) {
			c.addError(c.pos(d.Segment.Start), CodeEmphasis,
				fmt.Sprintf(`emphasis marker "%s" has no partner in this block`, d.Segment.Value(c.src)),
				"add the matching marker, or write a backslash before each character for literal text")
		}
	}
}
