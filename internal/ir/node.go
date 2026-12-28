// Package ir is the renderer-independent document tree produced by md.Parse
// (doc 01, stage 3) and consumed by resolve and emit. Every node carries its
// source position. The package holds no global mutable state.
package ir

import (
	"fmt"
	"strings"
)

// Pos is a 1-based source position.
type Pos struct {
	File string
	Line int
	Col  int
}

// String formats the position as "file:line:col" (doc 01, error policy).
func (p Pos) String() string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Node is any element of the document tree.
type Node interface {
	Position() Pos
}

// Attr is one key=value item of an attribute set (doc 03, Attributes).
type Attr struct {
	Key   string
	Value string
}

// Attrs is a parsed attribute set `{#id .class key=value -}` (doc 03).
// Pairs keep source order so output stays deterministic.
type Attrs struct {
	ID         string   // label from #id, for example "fig:plot"
	Classes    []string // .class items in source order
	Pairs      []Attr   // key=value items in source order
	Unnumbered bool     // "-" item: suppress the number
}

// Document is the root: the concatenated blocks of all content files.
type Document struct {
	Pos      Pos
	Children []Node
}

// Heading is an ATX heading; Level is 1..6. Attrs.ID holds its label.
type Heading struct {
	Pos      Pos
	Level    int
	Attrs    Attrs
	Children []Node
}

// Paragraph is a block of inline content. Indent is the first-line-indent
// flag; INV-SRC-2 defines when it is set.
type Paragraph struct {
	Pos      Pos
	Indent   bool
	Children []Node
}

// Text is literal text; it is never interpreted as markup (INV-SRC-5).
type Text struct {
	Pos   Pos
	Value string
}

// Emphasis is `*x*` (italic).
type Emphasis struct {
	Pos      Pos
	Children []Node
}

// Strong is `**x**` (bold).
type Strong struct {
	Pos      Pos
	Children []Node
}

// Underline is `__x__` in this dialect (doc 03).
type Underline struct {
	Pos      Pos
	Children []Node
}

// Code is an inline code span (doc 03, Elements: Inline code). Text is the
// verbatim span content after CommonMark code-span normalisation; no
// emphasis, math, attributes or escapes are read inside it.
type Code struct {
	Pos  Pos
	Text string
}

// LineBreak is a hard line break (doc 03, Hard line breaks). A soft break is part of a Text.
type LineBreak struct {
	Pos Pos
}

// List is a bullet or ordered list; its children are ListItem nodes. The
// source delimiter is not kept (INV-SRC-4). Start is the start number of an
// ordered list as typed in the source (doc 05, Ordered lists); it is 0 for
// bullet lists.
type List struct {
	Pos      Pos
	Ordered  bool
	Start    int
	Children []Node
}

// ListItem is one list item; nested lists are children (INV-SRC-3).
type ListItem struct {
	Pos      Pos
	Children []Node
}

// Blockquote is a `>` block quote; its children are blocks.
type Blockquote struct {
	Pos      Pos
	Children []Node
}

// MathInline is `$...$`; Source is the Typst math text, unaltered (INV-SRC-7).
type MathInline struct {
	Pos    Pos
	Source string
}

// MathDisplay is `$$...$$`; Source is the Typst math text, unaltered except
// that whitespace next to the delimiters is trimmed (INV-SRC-7).
type MathDisplay struct {
	Pos    Pos
	Source string
	Attrs  Attrs
}

// Figure is an image `![Caption](path){...}`. Caption may be nil. Path is as
// written, relative to the directory of the content file Pos.File, which is
// itself named as in pgm.yml.
type Figure struct {
	Pos     Pos
	Path    string
	Attrs   Attrs
	Caption *Caption
}

// Kind returns the element kind that selects the counter, caption word and
// reference format: "scheme" for a label of kind sch, otherwise "figure"
// (doc 03, Figures).
func (n *Figure) Kind() string {
	if strings.HasPrefix(n.Attrs.ID, "sch:") {
		return "scheme"
	}
	return "figure"
}

// Align is the column alignment set by a table's delimiter row (doc 03,
// Tables).
type Align int

const (
	AlignDefault Align = iota // `---`: the default from the style
	AlignLeft                 // `:--`
	AlignCenter               // `:-:`
	AlignRight                // `--:`
)

// Table is a pipe table with an optional caption line `: Caption {...}`.
// Caption may be nil. Attrs come from the caption line. Align holds the
// column alignments; Rows are the body rows.
type Table struct {
	Pos     Pos
	Attrs   Attrs
	Align   []Align
	Header  *TableRow
	Rows    []*TableRow
	Caption *Caption
}

// TableRow is the header row or one body row of a table.
type TableRow struct {
	Pos   Pos
	Cells []*TableCell
}

// TableCell is one table cell; its children are inline content.
type TableCell struct {
	Pos      Pos
	Children []Node
}

// Caption is the inline content of a figure or table caption.
type Caption struct {
	Pos      Pos
	Children []Node
}

// Footnote is a footnote reference `[^id]`. Children are the inline content
// of its definition.
type Footnote struct {
	Pos      Pos
	ID       string
	Children []Node
}

// Citation is `[@a; @b]`; Keys are the bibliography keys in source order.
type Citation struct {
	Pos  Pos
	Keys []string
}

// Ref is a cross-reference `{@kind:name}`; Label is "kind:name".
type Ref struct {
	Pos   Pos
	Label string
}

// IndexTerm is an index term `[term]{.idx}` (doc 03, Index terms). Children are the
// text, emphasis and hard line breaks of the term.
type IndexTerm struct {
	Pos      Pos
	Children []Node
}

// Div is a fenced div `::: {.class key=value}`.
type Div struct {
	Pos      Pos
	Attrs    Attrs
	Children []Node
}

// Directive is a block directive line `{name args}` (doc 03). Args are the
// whitespace-separated items after the name, in source order.
type Directive struct {
	Pos  Pos
	Name string
	Args []string
}

// CodeBlock is a fenced code block; Lang is the info-string language.
type CodeBlock struct {
	Pos  Pos
	Lang string
	Text string
}

// RawTypst is a fenced block with info string `{=typst}` (escape hatch).
type RawTypst struct {
	Pos  Pos
	Text string
}

// Position implementations.

func (n *Document) Position() Pos    { return n.Pos }
func (n *Heading) Position() Pos     { return n.Pos }
func (n *Paragraph) Position() Pos   { return n.Pos }
func (n *Text) Position() Pos        { return n.Pos }
func (n *Emphasis) Position() Pos    { return n.Pos }
func (n *Strong) Position() Pos      { return n.Pos }
func (n *Underline) Position() Pos   { return n.Pos }
func (n *Code) Position() Pos        { return n.Pos }
func (n *LineBreak) Position() Pos   { return n.Pos }
func (n *List) Position() Pos        { return n.Pos }
func (n *ListItem) Position() Pos    { return n.Pos }
func (n *Blockquote) Position() Pos  { return n.Pos }
func (n *MathInline) Position() Pos  { return n.Pos }
func (n *MathDisplay) Position() Pos { return n.Pos }
func (n *Figure) Position() Pos      { return n.Pos }
func (n *Table) Position() Pos       { return n.Pos }
func (n *TableRow) Position() Pos    { return n.Pos }
func (n *TableCell) Position() Pos   { return n.Pos }
func (n *Caption) Position() Pos     { return n.Pos }
func (n *Footnote) Position() Pos    { return n.Pos }
func (n *Citation) Position() Pos    { return n.Pos }
func (n *Ref) Position() Pos         { return n.Pos }
func (n *IndexTerm) Position() Pos   { return n.Pos }
func (n *Div) Position() Pos         { return n.Pos }
func (n *Directive) Position() Pos   { return n.Pos }
func (n *CodeBlock) Position() Pos   { return n.Pos }
func (n *RawTypst) Position() Pos    { return n.Pos }
