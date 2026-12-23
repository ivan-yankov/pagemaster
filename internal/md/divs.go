package md

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Fenced div error codes (doc 03, Fenced divs).
const (
	CodeDivSyntax   = "E-SRC-DIV-SYNTAX"
	CodeDivUnclosed = "E-SRC-DIV-UNCLOSED"
	CodeDivUnopened = "E-SRC-DIV-UNOPENED"
)

// minDivColons is the shortest run of colons that is a div fence.
const minDivColons = 3

// divSpace is the whitespace of a div fence line (doc 03, Fenced divs).
const divSpace = " \t"

var (
	kindDiv      = ast.NewNodeKind("FencedDiv")
	kindDivClose = ast.NewNodeKind("FencedDivClose")
)

// divNode is an open or closed fenced div in the goldmark tree.
type divNode struct {
	ast.BaseBlock
	// rest is the opening line after the colons, without surrounding
	// whitespace.
	rest string
	// closed is set when the closing fence is read.
	closed bool
}

func (n *divNode) Kind() ast.NodeKind { return kindDiv }

func (n *divNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Rest": n.rest}, nil)
}

// divCloseNode stands for a closing fence line. It has no IR node; it keeps
// the line from being read as text and remembers a fence without a div.
type divCloseNode struct {
	ast.BaseBlock
	unopened bool
}

func (n *divCloseNode) Kind() ast.NodeKind { return kindDivClose }

func (n *divCloseNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// divParser is the block parser of fenced divs.
//
// goldmark asks the outermost open block first whether it continues, so a
// div cannot tell in Continue whether a closing fence is meant for it, for
// an inner div, or is code. Closing is therefore decided in Open: goldmark
// calls it only for lines no open code block has taken, and passes as
// parent the innermost open container that holds the line. The fence closes
// a div exactly when that container is a div.
type divParser struct{}

func (divParser) Trigger() []byte { return []byte{':'} }

func (divParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 {
		return nil, parser.NoChildren
	}
	rest := bytes.TrimLeft(line[pos:], ":")
	if len(line)-pos-len(rest) < minDivColons {
		return nil, parser.NoChildren
	}
	rest = bytes.Trim(trimLineEnd(rest), divSpace)
	// NoChildren only means that the rest of this line opens no blocks.
	if len(rest) > 0 {
		return &divNode{rest: string(rest)}, parser.NoChildren
	}
	div, ok := parent.(*divNode)
	if ok {
		div.closed = true
	}
	return &divCloseNode{unopened: !ok}, parser.NoChildren
}

// trimLineEnd removes the LF or CRLF at the end of line. A lone CR is an
// ordinary character (doc 03).
func trimLineEnd(line []byte) []byte {
	if s, ok := bytes.CutSuffix(line, []byte("\r\n")); ok {
		return s
	}
	return bytes.TrimSuffix(line, []byte("\n"))
}

func (divParser) Continue(node ast.Node, _ text.Reader, _ parser.Context) parser.State {
	if div, ok := node.(*divNode); ok && !div.closed {
		return parser.Continue | parser.HasChildren
	}
	return parser.Close
}

func (divParser) Close(ast.Node, text.Reader, parser.Context) {}

func (divParser) CanInterruptParagraph() bool { return true }

func (divParser) CanAcceptIndentedLine() bool { return true }

// div converts a fenced div and collects its errors. The attributes of an
// invalid opening fence are dropped.
func (c *converter) div(n *divNode) ir.Node {
	d := &ir.Div{Pos: c.pos(c.blockPos(n))}
	attrs, msg, hint := parseDivAttrs(n.rest)
	if msg == "" {
		d.Attrs = attrs
	} else {
		c.addError(d.Pos, CodeDivSyntax, msg, hint)
	}
	if !n.closed {
		c.addError(d.Pos, CodeDivUnclosed, "fenced div is never closed",
			`add a line ":::" after its content, in the same file and in the same list item or blockquote`)
	}
	d.Children = c.blocks(n)
	return d
}

// divClose reports a closing fence that closes no div.
func (c *converter) divClose(n *divCloseNode) {
	if n.unopened {
		c.addError(c.pos(c.blockPos(n)), CodeDivUnopened, "closing fence without an open div",
			"remove the line, or indent it like the list item or blockquote that holds the opening fence")
	}
}

func (c *converter) addError(p ir.Pos, code, msg, hint string) {
	c.errs = append(c.errs, &config.Error{File: p.File, Line: p.Line, Col: p.Col,
		Code: code, Message: msg, Hint: hint})
}

// parseDivAttrs parses what follows the colons of an opening fence: one
// attribute set of `.class` and `key=value` items. msg is empty when rest
// is valid.
func parseDivAttrs(rest string) (a ir.Attrs, msg, hint string) {
	const example = `write the opening fence as "::: {.class key=value}"`
	a, ok := ParseAttrs(rest)
	switch {
	case ok && a.ID != "":
		return ir.Attrs{}, fmt.Sprintf("a fenced div cannot have a label (%q)", "#"+a.ID),
			"remove the label; put it on a heading, figure, table or equation"
	case ok && a.Unnumbered:
		return ir.Attrs{}, `a fenced div cannot have "-": it has no number to suppress`, `remove the "-"`
	case ok:
		return a, "", ""
	case isWord(rest):
		return ir.Attrs{}, fmt.Sprintf("invalid opening fence: %q is not an attribute set", rest),
			fmt.Sprintf(`write "::: {.%s}"`, rest)
	case rest[0] != '{':
		return ir.Attrs{}, fmt.Sprintf("invalid opening fence: %q is not an attribute set", rest), example
	}
	end := strings.IndexByte(rest, '}')
	if end < 0 {
		return ir.Attrs{}, `invalid opening fence: the attribute set has no closing "}"`, example
	}
	if after := strings.Trim(rest[end+1:], divSpace); after != "" {
		return ir.Attrs{}, fmt.Sprintf("invalid opening fence: unexpected %q after the attribute set", after),
			"put the content of the div on the next line"
	}
	return ir.Attrs{}, fmt.Sprintf("invalid opening fence: %s is not a valid attribute set", rest), example
}

// isWord reports whether s could be a class name typed without `{.}`.
func isWord(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return s != ""
}
