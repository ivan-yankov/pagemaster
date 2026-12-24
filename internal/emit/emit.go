// Package emit turns the document tree and the resolved configuration into
// Typst files (doc 08). It reads no files other than the embedded library.
package emit

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
	"github.com/ivan-yankov/pagemaster/internal/style"
)

// CodeUnsupported is the code of a node that cannot be emitted (INV-BE-8).
const CodeUnsupported = "E-EMIT-UNSUPPORTED"

const unsupportedHint = "remove it; this version of pgm cannot output it yet"

// paragraphStyle is the style of a plain paragraph (doc 04, "Markdown element
// to style").
const paragraphStyle = "body"

// File is one generated file. Name is relative to build/.
type File struct {
	Name string
	Data []byte
}

// Output is the result of Typst. SourceMap has the same data as the file
// sourcemap.json.
type Output struct {
	Files     []File
	SourceMap *SourceMap
}

const mainTyp = `#import "pgm.typ": pm-setup
#show: pm-setup
#include "body.typ"
`

// Typst generates the files of build/ in a fixed order. Nodes that cannot be
// emitted give config.Errors in document order and no output (INV-BE-8).
//
// The result of resolve.Check is not used yet: it has the list numbers.
func Typst(doc *ir.Document, cfg *config.Resolved, _ *resolve.Result) (*Output, error) {
	b := bodyWriter{styles: cfg.Styles}
	b.document(doc)
	if len(b.errs) > 0 {
		return nil, b.errs
	}
	library, err := fs.ReadFile(assets.FS, "typst/pgm.typ")
	if err != nil {
		return nil, fmt.Errorf("emit: embedded library: %w", err)
	}
	sourceMap, err := b.sourceMap.json()
	if err != nil {
		return nil, fmt.Errorf("emit: source map: %w", err)
	}
	return &Output{
		Files: []File{
			{"resolved.typ", []byte(resolvedTyp(cfg))},
			{bodyFile, []byte(b.out.String())},
			{"main.typ", []byte(mainTyp)},
			{"pgm.typ", library},
			{"sourcemap.json", sourceMap},
		},
		SourceMap: &b.sourceMap,
	}, nil
}

// bodyWriter writes body.typ and collects the source map and the errors.
type bodyWriter struct {
	styles    map[string]*config.Style
	prev      string // style of the last block, "" at the start of the flow
	out       strings.Builder
	line      int // number of complete lines in out
	sourceMap SourceMap
	errs      config.Errors
}

func (b *bodyWriter) document(doc *ir.Document) {
	b.write("#import \"pgm.typ\": pm-p, pm-heading\n")
	for _, n := range doc.Children {
		switch n := n.(type) {
		case *ir.Paragraph:
			if n.Indent {
				b.unsupported(n)
				continue
			}
			b.block(paragraphStyle, n.Pos, fmt.Sprintf("#pm-p(%s)[%s]", quote(paragraphStyle), b.text(n.Children)))
		case *ir.Heading:
			// The library derives the style name from the level. The attributes
			// print nothing; they are used from backlog 024 and 026 on.
			b.block(fmt.Sprintf("h%d", n.Level), n.Pos, fmt.Sprintf("#pm-heading(%d)[%s]", n.Level, b.text(n.Children)))
		default:
			b.unsupported(n)
		}
	}
}

// text returns the markup of the inline content of one block.
func (b *bodyWriter) text(nodes []ir.Node) string {
	var w markupWriter
	b.inline(&w, nodes)
	return w.String()
}

// inline writes inline content to w. Emphasis is not emitted as `strong` and
// `emph`, because their effect depends on the style around them (doc 08).
func (b *bodyWriter) inline(w *markupWriter, nodes []ir.Node) {
	emphasized := func(call string, children []ir.Node) {
		w.open(call)
		b.inline(w, children)
		w.close()
	}
	for _, n := range nodes {
		switch n := n.(type) {
		case *ir.Text:
			w.text(n.Value)
		case *ir.Emphasis:
			emphasized(`text(style: "italic")`, n.Children)
		case *ir.Strong:
			emphasized(`text(weight: "bold")`, n.Children)
		case *ir.Underline:
			emphasized("underline", n.Children)
		default:
			b.unsupported(n)
		}
	}
}

// block writes the code of one block of the named style after a blank line, and
// maps its lines to pos (INV-BE-7). Between two blocks it first writes their gap
// on a line of its own (INV-BE-3).
func (b *bodyWriter) block(name string, pos ir.Pos, code string) {
	if b.prev != "" {
		gap := style.Gap(b.named(b.prev), b.named(name))
		b.write(fmt.Sprintf("\n#v(%s, weak: true)\n", length(gap)))
	}
	b.prev = name
	b.write("\n")
	first := b.line + 1
	b.write(code + "\n")
	b.sourceMap.add(first, b.line, pos)
}

func (b *bodyWriter) named(name string) style.Named {
	return style.Named{Name: name, Style: b.styles[name]}
}

func (b *bodyWriter) write(s string) {
	b.out.WriteString(s)
	b.line += strings.Count(s, "\n")
}

func (b *bodyWriter) unsupported(n ir.Node) {
	pos := n.Position()
	b.errs = append(b.errs, &config.Error{
		File: pos.File, Line: pos.Line, Col: pos.Col,
		Code: CodeUnsupported, Message: "cannot output " + describe(n), Hint: unsupportedHint,
	})
}

// describe names a node in the words of the user documentation.
func describe(n ir.Node) string {
	switch n := n.(type) {
	case *ir.Paragraph:
		if n.Indent {
			return "a paragraph indented with a TAB"
		}
		return "a paragraph here"
	case *ir.Code:
		return "inline code"
	case *ir.List:
		return "a list"
	case *ir.Blockquote:
		return "a block quote"
	case *ir.MathInline:
		return "inline math"
	case *ir.MathDisplay:
		return "display math"
	case *ir.Figure:
		return "a figure"
	case *ir.Table:
		return "a table"
	case *ir.Footnote:
		return "a footnote"
	case *ir.Citation:
		return "a citation"
	case *ir.Ref:
		return "a cross-reference"
	case *ir.Div:
		return "a fenced div"
	case *ir.Directive:
		return "the directive {" + n.Name + "}"
	case *ir.CodeBlock:
		return "a code block"
	case *ir.RawTypst:
		return "a raw Typst block"
	}
	return fmt.Sprintf("an element of type %T", n)
}
