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

// Math error codes (doc 03, Math capture rules).
const (
	CodeMathUnclosed  = "E-SRC-MATH-UNCLOSED"
	CodeMathDelimiter = "E-SRC-MATH-DELIMITER"
	CodeMathSyntax    = "E-SRC-MATH-SYNTAX"
)

// mathSpace is the whitespace of the math capture rules. Other Unicode
// spaces are content.
const mathSpace = " \t\r\n"

var (
	kindMathDisplay = ast.NewNodeKind("MathDisplay")
	kindMathInline  = ast.NewNodeKind("MathInline")
)

// unescapedDollar returns the index of the first `$` in b that is not
// escaped by a backslash, or -1.
func unescapedDollar(b []byte) int {
	for i := 0; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '$':
			return i
		}
	}
	return -1
}

// mathFault is the message and hint of a math error.
type mathFault struct{ message, hint string }

// unclosedDelimiter returns the fault of a formula with a string, block
// comment or raw text that is never closed, or nil. The formula is read with
// raw text and then without it, because a quote or comment opening in raw
// text is an error too; the first fault wins (doc 03, Math capture rules).
func unclosedDelimiter(b []byte) *mathFault {
	if fault := scanDelimiters(b, true); fault != nil {
		return fault
	}
	return scanDelimiters(b, false)
}

// scanDelimiters is one reading of unclosedDelimiter. Without raw, backticks
// are ordinary characters.
func scanDelimiters(b []byte, raw bool) *mathFault {
	// Before the first "#" the formula is in math mode, where a backtick
	// opens nothing.
	hash := false
	for i := 0; i < len(b); {
		rest := b[i:]
		n := 1
		switch {
		case rest[0] == '\\':
			n = 2
		case rest[0] == '#':
			hash = true
		case raw && hash && rest[0] == '`':
			if n = rawLen(rest); n < 0 {
				return &mathFault{"raw text is never closed inside the math",
					"close the raw text where it ends, inside its brackets, with the same number of backticks, or write \\` for each backtick character"}
			}
		case rest[0] == '"':
			if n = stringLen(rest); n < 0 {
				return &mathFault{"string is never closed inside the math",
					`add the closing quote before the closing "$", or write \" for a quote sign; a dollar sign goes outside the string: "a" \$ "b"`}
			}
		case bytes.HasPrefix(rest, []byte("*/")):
			// Typst reads an unmatched end as one token, so its slash
			// opens no comment.
			n = 2
		case bytes.HasPrefix(rest, []byte("//")):
			n = lineCommentLen(rest)
		case bytes.HasPrefix(rest, []byte("/*")):
			if n = blockCommentLen(rest); n < 0 {
				return &mathFault{`comment "/*" is never closed inside the math`,
					`add "*/" before the closing "$", or write \/* for the characters`}
			}
		}
		i += n
	}
	return nil
}

// stringLen returns the length of the string at the start of b, or -1 if it
// is not closed.
func stringLen(b []byte) int {
	for i := 1; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return -1
}

// rawLen returns the length of the raw text at the start of b, or -1 if it is
// not closed. Two backticks are empty raw text.
func rawLen(b []byte) int {
	run := len(b) - len(bytes.TrimLeft(b, "`"))
	if run == 2 {
		return run
	}
	end := bytes.Index(b[run:], b[:run])
	if end < 0 {
		return -1
	}
	return run + end + run
}

// blockCommentLen returns the length of the comment at the start of b with
// the comments nested in it, or -1 if it is not closed.
func blockCommentLen(b []byte) int {
	depth := 0
	for i := 0; i+1 < len(b); i++ {
		switch string(b[i : i+2]) {
		case "/*":
			depth++
			i++
		case "*/":
			depth--
			i++
		}
		if depth == 0 {
			return i + 1
		}
	}
	return -1
}

// lineCommentLen returns the length of the `//` comment at the start of b,
// without its line end.
func lineCommentLen(b []byte) int {
	if i := bytes.IndexAny(b, "\n\r\v\f\u0085\u2028\u2029"); i >= 0 {
		return i
	}
	return len(b)
}

// mathDisplayNode is a display formula in the goldmark tree. It keeps its
// text itself, not as source segments, so goldmark never reads it as inline
// content.
type mathDisplayNode struct {
	ast.BaseBlock
	// body is the text between the delimiters, without container markers
	// and container indentation.
	body []byte
	// rest is what follows the closing delimiter on its line, without
	// surrounding whitespace.
	rest string
	// closed is set when the closing delimiter is read.
	closed bool
	// single is set when body has an unescaped `$`.
	single bool
}

func (n *mathDisplayNode) Kind() ast.NodeKind { return kindMathDisplay }

func (n *mathDisplayNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Body": string(n.body), "Rest": n.rest}, nil)
}

// read adds one line, or the part of it after the opening delimiter, to the
// formula, up to the closing delimiter.
func (n *mathDisplayNode) read(line []byte) {
	for i := 0; ; {
		j := unescapedDollar(line[i:])
		if j < 0 {
			n.body = append(n.body, line...)
			return
		}
		i += j + 1
		if i < len(line) && line[i] == '$' {
			n.body = append(n.body, line[:i-1]...)
			n.rest = string(bytes.Trim(line[i+1:], mathSpace))
			n.closed = true
			return
		}
		n.single = true
	}
}

// mathDisplayParser is the block parser of display math. Any line that
// starts with `$$` opens a formula; faults are reported at conversion.
type mathDisplayParser struct{}

func (mathDisplayParser) Trigger() []byte { return []byte{'$'} }

func (mathDisplayParser) Open(_ ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || !bytes.HasPrefix(line[pos:], []byte("$$")) {
		return nil, parser.NoChildren
	}
	n := &mathDisplayNode{}
	n.read(line[pos+2:])
	return n, parser.NoChildren
}

func (mathDisplayParser) Continue(node ast.Node, reader text.Reader, _ parser.Context) parser.State {
	n := node.(*mathDisplayNode)
	line, _ := reader.PeekLine()
	if n.closed || util.IsBlank(line) {
		return parser.Close
	}
	n.read(line)
	// goldmark tries to open a block on what is left of a closing line.
	reader.AdvanceToEOL()
	if n.closed {
		return parser.Close
	}
	return parser.Continue | parser.NoChildren
}

func (mathDisplayParser) Close(ast.Node, text.Reader, parser.Context) {}

func (mathDisplayParser) CanInterruptParagraph() bool { return true }

func (mathDisplayParser) CanAcceptIndentedLine() bool { return true }

// mathDisplay converts a display formula and reports at most one math
// error. Text after the formula that is not one attribute set, or a set with
// an item that is not allowed, is dropped as a whole, whichever error is
// reported.
func (c *converter) mathDisplay(n *mathDisplayNode) ir.Node {
	m := &ir.MathDisplay{Pos: c.pos(c.blockPos(n)), Source: string(bytes.Trim(n.body, mathSpace))}
	attrsOK := true
	if n.rest != "" {
		m.Attrs, attrsOK = ParseAttrs(n.rest)
	}
	itemFault := attrsFault(m.Attrs)
	if itemFault != "" {
		m.Attrs = ir.Attrs{}
	}
	fault := unclosedDelimiter(n.body)
	switch {
	case !n.closed:
		c.addError(m.Pos, CodeMathUnclosed, "display math is never closed",
			`add "$$" after the formula, before any blank line and in the same list item, blockquote or div`)
	case fault != nil:
		c.addError(m.Pos, CodeMathDelimiter, fault.message, fault.hint)
	case n.single:
		c.addError(m.Pos, CodeMathSyntax, `single "$" inside display math`,
			`write \$ for a dollar sign, outside any string, as in "a" \$ "b"; or remove the "$"`)
	case m.Source == "":
		c.addError(m.Pos, CodeMathSyntax, "display math is empty",
			`write the formula between "$$" and "$$", or remove both`)
	case !attrsOK:
		c.addError(m.Pos, CodeMathSyntax, fmt.Sprintf("unexpected %q after display math", n.rest),
			`only one attribute set may follow, for example "$$ x $$ {#eq:name}"; put other text on the next line`)
	case itemFault != "":
		c.addError(m.Pos, CodeMathSyntax, "invalid attributes of display math: "+itemFault,
			`only "#eq:name" and "-" are allowed, for example "$$ x $$ {#eq:name}"`)
	}
	return m
}

// mathInlineNode is an inline formula in the goldmark tree. start and stop
// are the source offsets of the formula with its delimiters.
type mathInlineNode struct {
	ast.BaseInline
	body        []byte
	start, stop int
}

func (n *mathInlineNode) Kind() ast.NodeKind { return kindMathInline }

func (n *mathInlineNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Body": string(n.body)}, nil)
}

// mathInlineParser is the inline parser of `$...$`. goldmark does not call
// it for an escaped `$`.
type mathInlineParser struct{}

func (mathInlineParser) Trigger() []byte { return []byte{'$'} }

// Parse returns nil when the `$` is literal text; goldmark then restores
// the reader and goes on after it.
func (mathInlineParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, seg := block.PeekLine()
	run := len(line) - len(bytes.TrimLeft(line, "$"))
	if run > 1 {
		// The run is consumed as one text, so its last `$` cannot open.
		block.Advance(run)
		return ast.NewTextSegment(seg.WithStop(seg.Start + run))
	}
	if len(line) == 1 || isMathSpace(line[1]) {
		return nil
	}
	n := &mathInlineNode{start: seg.Start}
	block.Advance(1)
	for {
		line, seg = block.PeekLine()
		if line == nil {
			return nil
		}
		i := unescapedDollar(line)
		if i < 0 {
			n.body = append(n.body, line...)
			block.AdvanceLine()
			continue
		}
		n.body = append(n.body, line[:i]...)
		if isMathSpace(n.body[len(n.body)-1]) || i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9' {
			return nil
		}
		n.stop = seg.Start + i + 1
		block.Advance(i + 1)
		return n
	}
}

func isMathSpace(b byte) bool { return bytes.IndexByte([]byte(mathSpace), b) >= 0 }
