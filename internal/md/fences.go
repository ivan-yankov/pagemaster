package md

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Fenced block error codes (doc 03, Elements, Code blocks and Raw Typst).
const (
	CodeRaw          = "E-SRC-RAW"
	CodeCodeUnclosed = "E-SRC-CODE-UNCLOSED"
	CodeCodeInfo     = "E-SRC-CODE-INFO"
)

const rawInfo = "{=typst}"

// fence is what goldmark does not keep of a fenced code block.
type fence struct {
	char   byte
	length int
	indent int    // columns before the opening fence, inside its container
	info   string // trimmed info string
	closed bool
	// body is the content without container markers and indentation.
	// goldmark's own lines keep a fence indentation that is a tab.
	body []byte
}

// newFence reads the opening fence at source offset off.
func newFence(src []byte, off, indent int) *fence {
	line := src[off:]
	if i := bytes.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	n := delimRun(line, 0)
	return &fence{char: line[0], length: n, indent: indent, info: string(bytes.Trim(line[n:], mathSpace))}
}

func (f *fence) raw() bool { return f.info == rawInfo }

// closedBy reports whether rest (a line without its leading whitespace)
// closes the block: a run of the fence character at least as long as the
// opening run, followed by whitespace only.
func (f *fence) closedBy(rest []byte) bool {
	n := 0
	for n < len(rest) && rest[n] == f.char {
		n++
	}
	return n >= f.length && util.IsBlank(rest[n:])
}

// next reads one line after the opening fence: the closing fence or content.
func (f *fence) next(line []byte, reader text.Reader) parser.State {
	if f.closedBy(bytes.TrimLeft(line, " \t")) {
		f.closed = true
		reader.AdvanceToEOL()
		return parser.Close
	}
	f.read(reader)
	reader.AdvanceToEOL()
	return parser.Continue | parser.NoChildren
}

// read adds the current line to the content, without the indentation of the
// opening fence (INV-SRC-8).
func (f *fence) read(reader text.Reader) {
	line, _ := reader.PeekLine()
	pos, padding := indentPosition(line, reader.LineOffset(), f.indent)
	f.body = append(f.body, strings.Repeat(" ", padding)...)
	f.body = append(f.body, line[pos:]...)
}

// indentPosition is util.IndentPosition, but a line indented by less than
// width loses all its indentation.
func indentPosition(line []byte, column, width int) (pos, padding int) {
	pos, padding = util.IndentPosition(line, column, width)
	if pos < 0 {
		_, pos = util.IndentWidth(line, column)
		padding = 0
	}
	return pos, padding
}

// skipItemIndent consumes the indentation of list item li on a blank line of
// a fenced block. goldmark would drop the whole line except its line feed.
func (t *trackingParser) skipItemIndent(li *ast.ListItem, line []byte, reader text.Reader, pc parser.Context) bool {
	if t.st.fences[pc.LastOpenedBlock().Node] == nil {
		return false
	}
	reader.AdvanceAndSetPadding(indentPosition(line, reader.LineOffset(), li.Offset))
	return true
}

// language splits the info string of a code block into its first word, the
// language, and the text after it. Only spaces and tabs separate words.
func (f *fence) language() (lang, extra string) {
	i := strings.IndexAny(f.info, " \t")
	if i < 0 {
		return f.info, ""
	}
	return f.info[:i], strings.TrimLeft(f.info[i:], " \t")
}

// fenced converts a fenced code block or a raw Typst block and reports at
// most one error.
func (c *converter) fenced(n *ast.FencedCodeBlock) ir.Node {
	pos := c.pos(c.blockPos(n))
	f := c.st.fences[n]
	if f.raw() {
		if !f.closed {
			c.addError(pos, CodeRaw, "raw Typst block is never closed",
				"add a closing fence after its content, in the same list item, blockquote or div")
		}
		return &ir.RawTypst{Pos: pos, Text: string(f.body)}
	}
	lang, extra := f.language()
	switch {
	case strings.HasPrefix(f.info, "{"):
		lang = f.info
		c.addError(pos, CodeRaw, fmt.Sprintf("invalid info string %q of a fenced block", f.info),
			`write "{=typst}" for raw Typst, or a language name without braces for code`)
	case !f.closed:
		c.addError(pos, CodeCodeUnclosed, "fenced code block is never closed",
			"add a closing fence after its content, in the same list item, blockquote or div")
	case extra != "":
		c.addError(pos, CodeCodeInfo, fmt.Sprintf("unexpected %q after the language of a code block", extra),
			`write only the language name after the opening fence, for example "python"`)
	}
	return &ir.CodeBlock{Pos: pos, Lang: lang, Text: string(f.body)}
}
