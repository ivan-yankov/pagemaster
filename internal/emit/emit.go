// Package emit turns the document tree and the resolved configuration into
// Typst files (doc 08). It reads no files other than the embedded library.
package emit

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/numbering"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
	"github.com/ivan-yankov/pagemaster/internal/style"
)

// CodeUnsupported is the code of a node that cannot be emitted (INV-BE-8).
const CodeUnsupported = "E-EMIT-UNSUPPORTED"

const unsupportedHint = "remove it; this version of pgm cannot output it yet"

// paragraphStyle is the style of a plain paragraph outside of every div and block quote
// (doc 04, "Markdown element to style").
const paragraphStyle = "body"

// rawNeighbourStyle is the style that the neighbours of a raw Typst block see, also in a
// div or block quote. The block itself has none (doc 04, Spacing model).
const rawNeighbourStyle = paragraphStyle

// quoteStyle is the style of a block quote and of the plain paragraphs in it.
const quoteStyle = "quote"

// itemStyle is the style of the text of a list item and of a marker alone on its
// line. Later paragraphs of the item are plain paragraphs.
const itemStyle = "list_item"

// The styles of the title of {toc}, {lof}, {lot}, {index} and {bibliography}, and of the
// entries of {lof}, {lot} and {index} (doc 06).
const (
	tocTitleStyle  = "toc_title"
	listEntryStyle = "toc_2"
)

func headingStyle(level int) string  { return fmt.Sprintf("h%d", level) }
func tocEntryStyle(level int) string { return fmt.Sprintf("toc_%d", level) }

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

const mainBody = `#import "pgm.typ": pm-setup
#show: pm-setup
#include "body.typ"
`

// mainTyp returns main.typ. The metadata comes first.
func mainTyp(p *config.PGM) string { return metadata(p) + mainBody }

// metadata returns the line that sets the PDF metadata (doc 08, "PDF
// metadata"), or "" when none of its keys has a value.
func metadata(p *config.PGM) string {
	var args []string
	if p.Title != nil {
		args = append(args, "title: "+quote(*p.Title))
	}
	if len(p.Author) > 0 {
		args = append(args, "author: "+stringArray(p.Author))
	}
	if len(p.Keywords) > 0 {
		args = append(args, "keywords: "+stringArray(p.Keywords))
	}
	if len(args) == 0 {
		return ""
	}
	return "#set document(" + strings.Join(args, ", ") + ")\n"
}

// Typst generates the files of build/ in a fixed order. Nodes that cannot be
// emitted give config.Errors in document order and no output (INV-BE-8). res is
// the result of resolve.Check for doc; the list numbers and the index come from it.
func Typst(doc *ir.Document, cfg *config.Resolved, res *resolve.Result) (*Output, error) {
	b := bodyWriter{
		cfg: cfg, unnumbered: res.Unnumbered, listStart: res.ListStart, termNumber: res.TermNumber,
		indexEntries: res.Index, columns: *cfg.Layout.Layout.Columns,
	}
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
		Files: append([]File{
			{"resolved.typ", []byte(resolvedTyp(cfg))},
			{bodyFile, []byte(b.out.String())},
			{"main.typ", []byte(mainTyp(cfg.PGM))},
			{"pgm.typ", library},
			{"sourcemap.json", sourceMap},
		}, bibliographyFiles(cfg)...),
		SourceMap: &b.sourceMap,
	}, nil
}

// bodyWriter writes body.typ and collects the source map and the errors.
type bodyWriter struct {
	cfg          *config.Resolved
	unnumbered   map[*ir.Heading]bool
	listStart    map[*ir.List]int
	termNumber   map[*ir.IndexTerm]int
	indexEntries []resolve.IndexEntry
	container         // the innermost open one
	pageUsed     bool // the current page is not empty
	pageEnded    bool // after a title page: what follows starts on a new page
	columns      int  // number of columns of the active page layout
	oneColumn    bool // the current page has one column, for a title page
	// isCopy is for text that is also printed elsewhere: it leaves out footnotes, because
	// a copy takes a number (D-22), citations (D-57) and the marks of index terms.
	isCopy       bool
	notes        int // number of footnotes so far
	columnsDepth int // number of open .columns divs
	out          strings.Builder
	line         int // number of complete lines in out
	sourceMap    SourceMap
	errs         config.Errors
}

// container is the state of the document, a fenced div or a block quote: each is a flow
// and an area of its own (doc 05, Layout model).
type container struct {
	paragraphs string        // style of the plain paragraphs
	inDiv      bool          // in a div or block quote, false for the document
	base       config.Length // offset of the current scope
	listBase   config.Length // base where the outermost open list starts
	listDepth  int           // number of open lists
	prev       string        // style of the block that the next one gets a gap to, "" for none
	last       string        // style of the last block
	// afterKept tells that a block with keep_with_next stands directly before the next one.
	// The first block of a .columns div counts too, because it is always drawn like that.
	afterKept bool
	// endsPage tells that no block follows the next one on its page, because a heading starts
	// a page there. In a div or block quote it is false: a note stays with its heading less
	// often there without the reserve (doc 06, Footnotes, known limits).
	endsPage bool
}

func newContainer(paragraphs string) container {
	return container{paragraphs: paragraphs, base: config.Length{Unit: config.UnitPt}}
}

func (b *bodyWriter) document(doc *ir.Document) {
	b.container = newContainer(paragraphStyle)
	b.write("#import \"pgm.typ\": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout\n")
	b.blocks(doc, doc.Children, "")
}

// blocks writes the blocks of one parent. lead is the place argument of the first
// block when it stands below a marker alone on its line, otherwise "".
func (b *bodyWriter) blocks(doc *ir.Document, nodes []ir.Node, lead string) {
	nodes = withoutEmptyContainers(nodes)
	outerEndsPage := b.endsPage
	defer func() { b.endsPage = outerEndsPage }()
	for i, n := range nodes {
		b.endsPage = b.pageStartFollows(nodes[i+1:], outerEndsPage)
		place := b.place()
		startsItem := i == 0 && lead != ""
		if startsItem {
			place = lead
		}
		switch n := n.(type) {
		case *ir.Paragraph:
			b.paragraph(n)
		case *ir.Heading:
			b.heading(n, nodes[i+1:])
		case *ir.List:
			b.list(doc, n)
		case *ir.MathDisplay:
			b.equation(n, place)
		case *ir.Figure:
			b.figure(n, place, startsItem)
		case *ir.Table:
			b.table(n, place)
		case *ir.CodeBlock:
			b.codeBlock(n, place)
		case *ir.RawTypst:
			b.rawTypst(n)
		case *ir.Div:
			b.div(doc, n, place)
		case *ir.Blockquote:
			b.blockquote(doc, n, place)
		case *ir.Directive:
			switch n.Name {
			case "toc":
				b.flowBlock(tocTitleStyle, b.lastTOCStyle(doc), n.Pos, "#pm-toc()")
			case "lof", "lot":
				code, last := b.listing(doc, n.Name)
				b.flowBlock(tocTitleStyle, last, n.Pos, code)
			case "index":
				code, last := b.index()
				b.flowBlock(tocTitleStyle, last, n.Pos, code)
			case "bibliography":
				code, last := b.bibliography(doc)
				b.flowBlock(tocTitleStyle, last, n.Pos, code)
			case "appendix":
				// Not a block: it prints nothing and has no gap.
				b.write("\n#pm-appendix-start()\n")
			case "pagebreak":
				b.pageBreak()
			case "pages":
				b.pages(n)
			case "layout":
				b.layout(n)
			case "colbreak":
				b.columnBreak()
			case "continue":
				// Prints nothing: resolve.Check has applied it to the list numbers.
			default:
				b.unsupported(n)
			}
		default:
			b.unsupported(n)
		}
	}
}

// pageBreak starts a new page, also when the current one is empty (INV-PAGE-2). The
// next block is the first of its flow, so there is no gap before it.
func (b *bodyWriter) pageBreak() {
	b.write("\n#pagebreak()\n")
	b.prev = ""
	b.afterKept = false
	b.pageUsed = false
	b.pageEnded = false
	if b.oneColumn {
		b.write(fmt.Sprintf("#set page(columns: %d)\n", b.columns))
		b.oneColumn = false
	}
}

// freshPage starts a new page unless the current one is empty.
func (b *bodyWriter) freshPage() {
	if b.pageUsed {
		b.pageBreak()
	}
}

// pages starts a section of page numbers, on a new page unless the current one is
// empty (INV-PAGE-3). A weak page break would not do: Typst drops it at the end of
// the document, and drops the empty page between it and a {pagebreak}
// (spike/027-page-sections).
func (b *bodyWriter) pages(n *ir.Directive) {
	b.freshPage()
	var format, start string
	for _, arg := range n.Args {
		switch key, value, _ := strings.Cut(arg, "="); key {
		case "format":
			format = value
		case "start":
			start = value
		}
	}
	number, err := strconv.Atoi(start)
	if err != nil {
		panic("emit: page number " + strconv.Quote(start) + " was not checked")
	}
	b.write(fmt.Sprintf("\n#pm-pages(%s, %d)\n", pageFormat(format), number))
}

// layout makes a page layout the active one, on a new page unless the current one is
// empty. The page break comes before `set page`: in the other order Typst makes one
// break of the two (spike/029-layouts).
func (b *bodyWriter) layout(n *ir.Directive) {
	b.freshPage()
	name, own := n.Args[0], b.cfg.Layout.Layout
	b.columns = *own.Columns
	if name != config.DefaultPageLayout {
		b.columns = *own.PageLayouts[name].Columns
	}
	b.write("\n#set page(..pm-page-layout(" + quote(name) + "))\n")
}

// columnBreak goes to the next column. There is no gap before the next block, but the
// page is not empty.
func (b *bodyWriter) columnBreak() {
	if b.pageEnded {
		b.pageBreak()
	}
	b.write("\n#colbreak()\n")
	b.prev = ""
	b.afterKept = false
	b.pageUsed = true
}

// place returns the argument for the offset of a block in the current scope. It
// follows other arguments.
func (b *bodyWriter) place() string {
	if b.base.Value == 0 {
		return ""
	}
	return ", base: " + length(b.base)
}

// keepArg returns the argument that selects how the library keeps the next block together. It
// is of the named style, and a figure has none (doc 08, How blocks are drawn).
func (b *bodyWriter) keepArg(name string) string {
	if *b.cfg.Styles[name].KeepTogether && (b.columnsDepth > 0 || b.afterKept) {
		return ", cell: true"
	}
	return ""
}

// textArgs returns the arguments that select how the library draws a paragraph or list item
// with this content: whether it has a footnote, and those that depend on the block before it.
// They follow other arguments.
func (b *bodyWriter) textArgs(name string, content []ir.Node) string {
	args := ""
	if hasFootnote(content) {
		args = ", noted: true"
	}
	if b.afterKept {
		args += ", after-kept: true"
	}
	return args + b.keepArg(name)
}

func (b *bodyWriter) paragraph(n *ir.Paragraph) {
	args := quote(b.paragraphs) + b.place()
	if n.Indent {
		args += ", indent: true"
	}
	args += b.textArgs(b.paragraphs, n.Children)
	b.block(b.paragraphs, n.Pos, fmt.Sprintf("#pm-p(%s)[%s]", args, b.text(n.Children)))
	if b.inDiv {
		b.afterKept = false // the flags of the style are those of the div or quote
	}
}

// rawTypst writes a raw Typst block unchanged, in a scope of its own (doc 08, Emission
// rules). A source line can be several lines for Typst; all of them map to it.
func (b *bodyWriter) rawTypst(n *ir.RawTypst) {
	b.boundary(rawNeighbourStyle)
	b.write("\n")
	b.mapped(n.Pos, "#[")
	if n.Text != "" {
		pos := n.Pos
		for _, line := range strings.Split(strings.TrimSuffix(n.Text, "\n"), "\n") {
			pos.Line++
			b.mapped(pos, line)
		}
	}
	b.mapped(n.Pos, "]")
	b.ended(rawNeighbourStyle)
	b.afterKept = false // the flags of the style are not those of the block
}

// list writes the items of a list and the blocks in them as siblings with
// absolute offsets (doc 05, Layout model).
func (b *bodyWriter) list(doc *ir.Document, n *ir.List) {
	offsets := b.cfg.Layout.Layout
	if b.listDepth == 0 {
		b.listBase = b.base
	}
	markerX := b.listBase
	markerX.Value += float64(b.listDepth) * offsets.IndentStep.Value
	markers := b.markers(n)
	// Every item gets the markers of the whole list (INV-NUM-8). Equal neighbours,
	// such as bullets, are passed once.
	var all []string
	for _, m := range slices.Compact(slices.Clone(markers)) {
		all = append(all, quote(m))
	}

	b.listDepth++
	outerEndsPage := b.endsPage
	for i, child := range n.Children {
		b.endsPage = outerEndsPage && i == len(n.Children)-1
		item, ok := child.(*ir.ListItem)
		if !ok {
			b.unsupported(child)
			continue
		}
		// An item that does not start with text has its marker alone on a line.
		// An element below it starts at the text of the item, which only Typst can
		// measure.
		var content []ir.Node
		text, rest := "", withoutEmptyContainers(item.Children)
		lead := fmt.Sprintf(", base: %s, markers: %s", length(markerX), array(all))
		if len(rest) > 0 {
			if p, ok := rest[0].(*ir.Paragraph); ok {
				content, rest, lead = p.Children, rest[1:], ""
				text = b.text(content)
			}
		}
		b.block(itemStyle, item.Pos, fmt.Sprintf("#pm-item(%s, %s, %s%s)[%s]",
			quote(markers[i]), array(all), length(markerX), b.textArgs(itemStyle, content), text))

		// The item is a scope until it ends, also for a heading in it (INV-NUM-10).
		outer := b.base
		if *offsets.ScopeIndent {
			b.base = markerX
		}
		b.blocks(doc, rest, lead)
		b.base = outer
	}
	b.listDepth--
}

// markers returns the marker of every item of n. The nesting depth selects the
// pattern, of which the last one repeats, or the bullet, which cycle.
func (b *bodyWriter) markers(n *ir.List) []string {
	markers := make([]string, len(n.Children))
	for i := range markers {
		if n.Ordered {
			patterns := b.cfg.OrderedPatterns
			pattern := patterns[min(b.listDepth, len(patterns)-1)]
			markers[i] = pattern.Format(numbering.Values{N: b.listStart[n] + i})
		} else {
			bullets := b.cfg.Layout.Numbering.List.Bullets
			markers[i] = bullets[b.listDepth%len(bullets)]
		}
	}
	return markers
}

// heading writes a heading and opens its scope. The library derives the style
// name and the offset of the heading from the level. next are the blocks after it.
func (b *bodyWriter) heading(n *ir.Heading, next []ir.Node) {
	if b.startsPage(n) {
		b.freshPage()
	}
	args := strconv.Itoa(n.Level)
	if n.Attrs.Unnumbered || b.unnumbered[n] {
		args += ", numbered: false"
	}
	args += labelArg(n.Attrs)
	name := headingStyle(n.Level)
	switch {
	case b.columnsDepth > 0 || !hasFootnote(n.Children):
		args += b.keepArg(name)
	case b.endsPage:
		args += ", reserve: false"
	default:
		args += ", reserve: " + length(b.gapAfter(name, next))
	}
	code := fmt.Sprintf("#pm-heading(%s)[%s]", args, b.text(n.Children))
	// After an error there is no output, and chapterText would report it again.
	if n.Level == 1 && len(b.errs) == 0 {
		code += "\n#metadata(" + b.chapterText(n.Children) + ")<pm-chapter>"
	}
	b.block(name, n.Pos, code)
	if offsets := b.cfg.Layout.Layout; *offsets.ScopeIndent {
		b.base.Value = float64(n.Level-1) * offsets.IndentStep.Value
	}
}

// startsPage reports whether the heading n, the next block, is the first one on its page
// because of its level. Only a heading of the document itself is, in a page layout with one
// column (INV-PAGE-8).
func (b *bodyWriter) startsPage(n *ir.Heading) bool {
	topLevel := !b.inDiv && b.listDepth == 0 && b.columnsDepth == 0
	return topLevel && b.columns == 1 && slices.Contains(b.cfg.Layout.Layout.PageStartLevels, n.Level)
}

// pageStartFollows reports whether the first block of next is a heading that starts a page.
// outer is the answer when next has no block.
func (b *bodyWriter) pageStartFollows(next []ir.Node, outer bool) bool {
	for _, n := range next {
		switch n := n.(type) {
		case *ir.Heading:
			return b.startsPage(n)
		case *ir.Directive:
			if n.Name == "appendix" || n.Name == "continue" {
				continue // prints nothing
			}
		}
		return false
	}
	return outer
}

// gapAfter returns the gap between a block of the named style and next, the nodes after it: 0
// if there are none.
func (b *bodyWriter) gapAfter(name string, next []ir.Node) config.Length {
	if len(next) == 0 {
		return config.Length{Unit: config.UnitPt}
	}
	return style.Gap(b.named(name), b.named(b.firstStyle(next)))
}

// chapterText returns the value of {chapter} for a level-1 heading (doc 08, Chapter
// text): the content of the heading without emphasis, footnotes, citations and marks of index
// terms. Inline code is a string, so it is plain text and its quotes stay as written.
func (b *bodyWriter) chapterText(nodes []ir.Node) string {
	var w markupWriter
	var add func(nodes []ir.Node)
	add = func(nodes []ir.Node) {
		for _, n := range nodes {
			switch n := n.(type) {
			case *ir.Emphasis:
				add(n.Children)
			case *ir.Strong:
				add(n.Children)
			case *ir.Underline:
				add(n.Children)
			case *ir.IndexTerm:
				add(n.Children)
			case *ir.Footnote, *ir.Citation:
				// Only the heading itself shows them.
			case *ir.Code:
				w.call(quote(n.Text))
			default:
				b.inline(&w, []ir.Node{n})
			}
		}
	}
	add(nodes)
	return "[" + w.String() + "]"
}

// lastTOCStyle returns the style of the last block of {toc}: that of its last
// entry, or of the title if there is none (INV-BE-3).
func (b *bodyWriter) lastTOCStyle(doc *ir.Document) string {
	last := tocTitleStyle
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok && h.Level <= *b.cfg.Layout.Layout.TOC.Depth {
			last = tocEntryStyle(h.Level)
		}
		return true
	})
	return last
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
		case *ir.Ref:
			kind, _, _ := strings.Cut(n.Label, ":")
			w.call(fmt.Sprintf("pm-ref(%s, %s)", quote(config.RefKind(kind)), typstLabel(n.Label)))
		case *ir.IndexTerm:
			// The mark stands after the term: Typst can put one before it on the page
			// before (doc 08, Index terms).
			b.inline(w, n.Children)
			if !b.isCopy {
				w.mark(fmt.Sprintf("pm-idx(%d)", b.termNumber[n]))
			}
		case *ir.Citation:
			if !b.isCopy {
				b.citation(w, n)
			}
		case *ir.Footnote:
			if !b.isCopy {
				b.footnote(w, n)
			}
		case *ir.Code:
			w.call("raw(" + quote(n.Text) + ")")
		case *ir.LineBreak:
			w.call("linebreak()")
		case *ir.MathInline:
			w.raw(inlineMath(n.Source))
		default:
			b.unsupported(n)
		}
	}
}

// block writes the code of one block of the named style, see flowBlock.
func (b *bodyWriter) block(name string, pos ir.Pos, code string) {
	b.flowBlock(name, name, pos, code)
}

// flowBlock writes code that draws one or more blocks after a blank line, and
// maps its lines to pos (INV-BE-7). first and last are the styles its neighbours
// see. Between two blocks it first writes their gap on a line of its own
// (INV-BE-3).
func (b *bodyWriter) flowBlock(first, last string, pos ir.Pos, code string) {
	b.boundary(first)
	b.ended(last)
	b.write("\n")
	b.mapped(pos, code)
}

// ended records that a block of the named style is the last one of its flow.
func (b *bodyWriter) ended(name string) {
	b.prev, b.last = name, name
	b.afterKept = *b.cfg.Styles[name].KeepWithNext
}

// boundary writes what stands between the last block and one of the named style: the
// gap, or the page break after a title page. The page is not empty afterwards.
func (b *bodyWriter) boundary(next string) {
	if b.pageEnded {
		b.pageBreak()
	}
	if b.prev != "" {
		gap := style.Gap(b.named(b.prev), b.named(next))
		b.write(fmt.Sprintf("\n#v(%s, weak: true)\n", length(gap)))
	}
	b.pageUsed = true
}

// mapped writes lines of code and maps them to pos.
func (b *bodyWriter) mapped(pos ir.Pos, code string) {
	start := b.line + 1
	b.write(code + "\n")
	b.sourceMap.add(start, b.line, pos)
}

func (b *bodyWriter) named(name string) style.Named {
	return style.Named{Name: name, Style: b.cfg.Styles[name]}
}

// write adds s to body.typ. s ends in "\n", so no "\r\n" is split over two calls.
func (b *bodyWriter) write(s string) {
	b.out.WriteString(s)
	b.line += countLines(s)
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
	case *ir.Div:
		return "a fenced div"
	case *ir.Directive:
		return "the directive {" + n.Name + "}"
	}
	return fmt.Sprintf("an element of type %T", n)
}
