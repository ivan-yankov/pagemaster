package emit

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// The styles of the block of a figure or scheme and of a table. The caption is
// part of the block (doc 05, Captions).
const (
	figureStyle = "figure"
	tableStyle  = "table"
)

// figure writes an image with its caption. place is the argument for its offset, and
// startsItem tells that the figure is the first block of a list item. The library keeps a
// figure with a note in one piece where Typst can handle it (doc 08, How blocks are drawn).
func (b *bodyWriter) figure(n *ir.Figure, place string, startsItem bool) {
	args := quote(n.Kind()) + ", image(" + quote(b.imagePath(n)) + ")"
	for _, p := range n.Attrs.Pairs {
		if p.Key == "width" {
			args += ", width: " + imageWidth(p.Value)
		}
	}
	args += numberArgs(n.Attrs) + place
	inFlow := !b.inDiv && b.columnsDepth == 0 && !startsItem && !b.afterKept
	if inFlow && n.Caption != nil && hasFootnote(n.Caption.Children) {
		args += ", whole: true"
	}
	b.block(figureStyle, n.Pos, "#pm-figure("+args+b.captionArg(n.Caption)+")")
}

// imagePath returns the path of the image for body.typ. The path in the source is
// relative to the content file; body.typ is in a folder of the project. A path that
// leaves the project keeps its "..", so Typst rejects it.
func (b *bodyWriter) imagePath(n *ir.Figure) string {
	dir, ok := b.cfg.ContentDirs[n.Pos.File]
	if !ok {
		dir = path.Dir(n.Pos.File)
	}
	return path.Join("..", dir, n.Path)
}

// ptPerUnit are the units of an image width (doc 03, Figures).
var ptPerUnit = map[config.Unit]float64{
	config.UnitPt: 1, config.UnitMM: 72 / 25.4, config.UnitCM: 72 / 2.54, config.UnitIn: 72,
}

// imageWidth returns a width that internal/md has checked: a length in pt, or a
// percentage of the area the figure is placed in.
func imageWidth(s string) string {
	percent, isPercent := strings.CutSuffix(s, "%")
	if isPercent {
		s = percent + string(config.UnitPt)
	}
	l, err := config.ParseLength(s)
	if err != nil || ptPerUnit[l.Unit] == 0 {
		panic("emit: figure width " + strconv.Quote(s) + " was not checked")
	}
	pt := length(config.Length{Value: l.Value * ptPerUnit[l.Unit], Unit: config.UnitPt})
	if isPercent {
		return strings.TrimSuffix(pt, "pt") + "%"
	}
	return pt
}

// typstAlign maps the alignment of a column. The default is that of the style.
var typstAlign = map[ir.Align]string{
	ir.AlignDefault: "auto", ir.AlignLeft: `"left"`, ir.AlignCenter: `"center"`, ir.AlignRight: `"right"`,
}

// table writes a table with one row on a line, and its caption. place is the
// argument for its offset.
func (b *bodyWriter) table(n *ir.Table, place string) {
	aligns := make([]string, len(n.Header.Cells))
	for i := range aligns {
		aligns[i] = typstAlign[n.Align[i]]
	}
	var code strings.Builder
	code.WriteString("#pm-table(" + array(aligns) + ",\n  " + b.row(n.Header) + ",\n  (")
	for _, r := range n.Rows {
		code.WriteString("\n    " + b.row(r) + ",")
	}
	if len(n.Rows) > 0 {
		code.WriteString("\n  ")
	}
	code.WriteString(")" + numberArgs(n.Attrs) + place + b.keepArg(tableStyle) + b.captionArg(n.Caption) + ")")
	b.block(tableStyle, n.Pos, code.String())
}

// codeStyle is the style of a code block. Inline code takes only its font.
const codeStyle = "code"

// tabStop is the distance of the tab stops in a code block (doc 03, Code blocks).
const tabStop = 4

// codeBlock writes a code block. place is the argument for its offset. A language that is
// not in the list is left out (doc 03, Code blocks).
func (b *bodyWriter) codeBlock(n *ir.CodeBlock, place string) {
	args := quote(expandTabs(codeText(n.Text)))
	if resolve.KnownCodeLanguage(n.Lang) {
		args += ", lang: " + quote(n.Lang)
	}
	b.block(codeStyle, n.Pos, "#pm-code("+args+place+b.keepArg(codeStyle)+")")
}

// codeText returns the text of a code block for Typst, with LF line ends and without the final
// one. Typst ignores one line end at the end of the text, so after a blank line it stays.
func codeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	text := strings.TrimSuffix(s, "\n")
	if text == "" || strings.HasSuffix(text, "\n") {
		return s
	}
	return text
}

// expandTabs replaces every tab by spaces up to the next tab stop.
func expandTabs(s string) string {
	var out strings.Builder
	column := 0
	for _, r := range s {
		switch r {
		case '\t':
			n := tabStop - column%tabStop
			out.WriteString(strings.Repeat(" ", n))
			column += n
		case '\n':
			out.WriteByte('\n')
			column = 0
		default:
			out.WriteRune(r)
			column++
		}
	}
	return out.String()
}

// footnoteStyle is the style of the text of a footnote.
const footnoteStyle = "footnote"

// footnote writes the call for a note at its marker. The number identifies the note, so that
// the library knows the copies in a repeated table header (doc 08, Footnotes).
func (b *bodyWriter) footnote(w *markupWriter, n *ir.Footnote) {
	b.notes++
	w.call(fmt.Sprintf("pm-note(%d)[%s]", b.notes, b.text(n.Children)))
}

// hasFootnote reports whether there is a footnote in inline content.
func hasFootnote(nodes []ir.Node) bool {
	found := false
	for _, n := range nodes {
		ir.Walk(n, func(n ir.Node) bool {
			_, ok := n.(*ir.Footnote)
			found = found || ok
			return !found
		})
	}
	return found
}

func (b *bodyWriter) row(r *ir.TableRow) string {
	cells := make([]string, len(r.Cells))
	for i, c := range r.Cells {
		cells[i] = "[" + b.text(c.Children) + "]"
	}
	return array(cells)
}

// captionArg returns the argument for the text of a caption, if there is any.
func (b *bodyWriter) captionArg(c *ir.Caption) string {
	if c == nil {
		return ""
	}
	text := b.text(c.Children)
	if text == "" {
		return ""
	}
	return ", caption: [" + text + "]"
}

// listing returns the code of {lof} or {lot}, and the style of its last block (INV-BE-3).
// name is lof or lot. The code has the caption of every numbered figure or table, in
// document order, or none for one without a caption. They are written as copies, see
// bodyWriter.isCopy.
func (b *bodyWriter) listing(doc *ir.Document, name string) (code, last string) {
	kind := map[string]string{"lof": "figure", "lot": "table"}[name]
	// An error in a caption is reported at the element.
	copier := bodyWriter{cfg: b.cfg, isCopy: true}
	last = tocTitleStyle
	var captions []string
	add := func(a ir.Attrs, c *ir.Caption) {
		if a.Unnumbered {
			return
		}
		last = listEntryStyle
		text := ""
		if c != nil {
			text = copier.text(c.Children)
		}
		if text == "" {
			captions = append(captions, "none")
		} else {
			captions = append(captions, "["+text+"]")
		}
	}
	ir.Walk(doc, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Figure:
			if n.Kind() == kind {
				add(n.Attrs, n.Caption)
			}
		case *ir.Table:
			if kind == "table" {
				add(n.Attrs, n.Caption)
			}
		}
		return true
	})
	return fmt.Sprintf("#pm-%s(%s)", name, array(captions)), last
}

// index returns the code of {index}, with one entry on a line, and the style of its last
// block (INV-BE-3).
func (b *bodyWriter) index() (code, last string) {
	if len(b.indexEntries) == 0 {
		return "#pm-index(())", tocTitleStyle
	}
	var entries strings.Builder
	for _, e := range b.indexEntries {
		terms := make([]string, len(e.Terms))
		for i, n := range e.Terms {
			terms[i] = strconv.Itoa(n)
		}
		text := b.text([]ir.Node{&ir.Text{Value: e.Text}})
		entries.WriteString("\n  ([" + text + "], " + array(terms) + "),")
	}
	return "#pm-index((" + entries.String() + "\n))", listEntryStyle
}

// bibliographyStyle is the style of the list of {bibliography}.
const bibliographyStyle = "bibliography"

// The names of the copies of the files that pgm.yml names (doc 08, Generated files).
const (
	bibCopy = "bibliography.bib"
	cslCopy = "bibliography.csl"
)

// bibliographyFiles returns the copies of the .bib and the CSL file, if there are any.
func bibliographyFiles(cfg *config.Resolved) []File {
	var files []File
	if cfg.BibFile != nil {
		files = append(files, File{bibCopy, cfg.BibFile})
	}
	if cfg.CSLFile != nil {
		files = append(files, File{cslCopy, cfg.CSLFile})
	}
	return files
}

// bibliography returns the code of {bibliography}, and the style of its last block
// (INV-BE-3). The native call is part of it, so that Typst reports an unknown style there.
func (b *bodyWriter) bibliography(doc *ir.Document) (code, last string) {
	styleName := *b.cfg.PGM.BibliographyStyle
	if b.cfg.CSLFile != nil {
		styleName = cslCopy
	}
	last = tocTitleStyle
	ir.Walk(doc, func(n ir.Node) bool {
		if _, ok := n.(*ir.Citation); ok {
			last = bibliographyStyle
		}
		return last == tocTitleStyle
	})
	return fmt.Sprintf("#pm-bibliography(bibliography(%s, title: none, style: %s))", quote(bibCopy), quote(styleName)), last
}

// citation writes one call for each key. Typst groups adjacent calls. The key is a string,
// because a label in angle brackets cannot have every character of a key (doc 03).
func (b *bodyWriter) citation(w *markupWriter, n *ir.Citation) {
	for _, key := range n.Keys {
		w.call("cite(label(" + quote(key) + "))")
	}
}

// numberArgs returns the arguments for the number and the label of an element.
func numberArgs(a ir.Attrs) string {
	if a.Unnumbered {
		return ", numbered: false" + labelArg(a)
	}
	return labelArg(a)
}

func labelArg(a ir.Attrs) string {
	if a.ID == "" {
		return ""
	}
	return ", label: " + typstLabel(a.ID)
}

// typstLabel returns the Typst label of a label of the source (INV-REF-4). The
// characters of a label need no escaping (doc 03, Labels).
func typstLabel(label string) string {
	return "<pm-" + strings.Replace(label, ":", "-", 1) + ">"
}
