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

// CodeFigure is the error code of an invalid figure line or an image in
// running text (doc 03, Figures).
const CodeFigure = "E-SRC-FIGURE"

const figureHint = `write the figure as "![Caption](path){#fig:name width=60%}" on a line of its own`

var kindFigure = ast.NewNodeKind("Figure")

// figureNode is a line that starts with `![`. Its inline content is the
// caption.
type figureNode struct {
	ast.BaseBlock
	line []byte
	// fault says why the caption or path cannot be read; the line is then
	// literal text.
	fault        string
	captionStart int
	path, rest   string
}

func (n *figureNode) Kind() ast.NodeKind { return kindFigure }

func (n *figureNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Path": n.path, "Rest": n.rest}, nil)
}

// startsImage reports whether b starts with `![`, but not with `![^` or
// `![@`, where the `!` is text (INV-SRC-9).
func startsImage(b []byte) bool {
	return bytes.HasPrefix(b, []byte("![")) && (len(b) == markerLen || b[markerLen] != '^' && b[markerLen] != '@')
}

// figureParser is the block parser of figure lines. Faults are reported at
// conversion.
type figureParser struct{}

func (figureParser) Trigger() []byte { return []byte{'!'} }

func (figureParser) Open(_ ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	off, line := restOfLine(reader)
	if !startsImage(line) {
		return nil, parser.NoChildren
	}
	n := &figureNode{line: line}
	var captionEnd int
	captionEnd, n.path, n.rest, n.fault = splitFigure(line)
	if n.fault == "" {
		n.captionStart = setContent(n, off+markerLen, line[markerLen:captionEnd])
	}
	return n, parser.NoChildren
}

func (figureParser) Continue(ast.Node, text.Reader, parser.Context) parser.State {
	return parser.Close
}

func (figureParser) Close(ast.Node, text.Reader, parser.Context) {}

func (figureParser) CanInterruptParagraph() bool { return true }

func (figureParser) CanAcceptIndentedLine() bool { return true }

// splitFigure splits `![caption](path)rest`. captionEnd is the offset of the
// closing `]`. fault is empty if caption and path can be read.
func splitFigure(line []byte) (captionEnd int, path, rest, fault string) {
	i := markerLen
	for depth := 1; ; {
		if i >= len(line) {
			return 0, "", "", `the figure caption has no closing "]"`
		}
		switch line[i] {
		case '\\':
			i += 2
			continue
		case '`', '$':
			i = skipVerbatim(line, i)
			continue
		case '[':
			depth++
		case ']':
			depth--
		}
		if depth == 0 {
			break
		}
		i++
	}
	captionEnd = i
	i++
	if i >= len(line) || line[i] != '(' {
		return 0, "", "", `the figure caption is not followed by "(path)"`
	}
	start := i + 1
	for depth := 0; ; i++ {
		if i >= len(line) {
			return 0, "", "", `the figure path has no closing ")"`
		}
		if line[i] == '(' {
			depth++
		} else if line[i] == ')' {
			depth--
		}
		if depth == 0 {
			break
		}
	}
	path = string(bytes.Trim(line[start:i], mathSpace))
	if path == "" {
		return 0, "", "", "the figure path is empty"
	}
	if j := strings.IndexAny(path, `"<>\`); j >= 0 {
		return 0, "", "", fmt.Sprintf("the figure path has the invalid character '%c'", path[j])
	}
	return captionEnd, path, string(bytes.Trim(line[i+1:], mathSpace)), ""
}

// figure converts a figure line. Text after the path that is not one valid
// attribute set is dropped as a whole.
func (c *converter) figure(n *figureNode) ir.Node {
	off := c.blockPos(n)
	pos := c.pos(off)
	if n.fault != "" {
		c.addError(pos, CodeFigure, n.fault, figureHint+`, or "\![" for literal text`)
		return &ir.Paragraph{Pos: pos, Indent: c.indent(off),
			Children: []ir.Node{&ir.Text{Pos: pos, Value: string(n.line)}}}
	}
	f := &ir.Figure{Pos: pos, Path: n.path}
	if kids := c.inlines(n); len(kids) > 0 {
		f.Caption = &ir.Caption{Pos: c.pos(n.captionStart), Children: kids}
	}
	if n.rest != "" {
		a, fault := parseFigureAttrs(n.rest)
		if fault == "" {
			f.Attrs = a
		} else {
			c.addError(pos, CodeFigure, fault, figureHint)
		}
	}
	return f
}

// parseFigureAttrs parses what follows the path of a figure.
func parseFigureAttrs(rest string) (a ir.Attrs, fault string) {
	a, ok := ParseAttrs(rest)
	if !ok {
		return ir.Attrs{}, fmt.Sprintf("unexpected %q after the figure path", rest)
	}
	others := a
	others.Pairs = nil
	widths := 0
	for _, p := range a.Pairs {
		if p.Key != "width" {
			others.Pairs = append(others.Pairs, p)
			continue
		}
		if widths++; widths > 1 {
			return ir.Attrs{}, "the figure width is repeated"
		}
		if !isFigureWidth(p.Value) {
			return ir.Attrs{}, fmt.Sprintf("invalid figure width %q: want more than 0 in pt, mm, cm or in, or up to 100%%", p.Value)
		}
	}
	if fault := attrsFault(others); fault != "" {
		return ir.Attrs{}, fault
	}
	return a, ""
}

// isFigureWidth reports whether s is a positive absolute length or a
// percentage up to 100%.
func isFigureWidth(s string) bool {
	if num, ok := strings.CutSuffix(s, "%"); ok {
		// Percentages use the number syntax of lengths.
		l, err := config.ParseLength(num + string(config.UnitPt))
		return err == nil && l.Value > 0 && l.Value <= 100
	}
	l, err := config.ParseLength(s)
	return err == nil && l.Value > 0 && l.Unit != config.UnitEm
}
