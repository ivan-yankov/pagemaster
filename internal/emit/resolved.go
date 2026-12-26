package emit

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/numbering"
	"github.com/ivan-yankov/pagemaster/internal/style"
)

// resolvedTyp returns resolved.typ: one dictionary with the resolved
// configuration under the key names of the YAML files. A property that does not
// apply to a style (doc 04, INV-CFG-2) is left out.
func resolvedTyp(cfg *config.Resolved) string {
	w := &dictWriter{}
	w.b.WriteString("#let resolved = (\n")
	w.depth = 1

	if cfg.PGM.Language != nil {
		w.raw("language", quote(*cfg.PGM.Language))
	} else {
		w.raw("language", "none")
	}
	w.dict("text", func() {
		field(w, "hyphenation", cfg.PGM.Text.Hyphenation, strconv.FormatBool)
		field(w, "smart_quotes", cfg.PGM.Text.SmartQuotes, strconv.FormatBool)
		field(w, "edge_probe_extra", cfg.PGM.Text.EdgeProbeExtra, quote)
	})
	w.dict("names", func() {
		w.raw("contents", quote(cfg.Labels.Contents))
		w.raw("list_of_figures", quote(cfg.Labels.ListOfFigures))
		w.raw("list_of_tables", quote(cfg.Labels.ListOfTables))
		w.raw("index", quote(cfg.Labels.Index))
		w.raw("bibliography", quote(cfg.Labels.Bibliography))
		for _, kind := range refKinds {
			w.raw(kind, quote(cfg.Labels.Kinds[kind]))
		}
	})
	w.layout(cfg)
	w.dict("footnote", func() {
		w.dict("gaps", func() { w.footnoteGaps(cfg.Styles) })
	})
	w.dict("refs", func() {
		for _, kind := range refKinds {
			w.raw(kind, textParts(cfg.Refs[kind]))
		}
	})
	w.dict("styles", func() {
		for _, name := range sortedKeys(cfg.Styles) {
			w.dict(quote(name), func() { w.style(cfg.Styles[name]) })
		}
	})

	w.b.WriteString(")\n")
	return w.b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// refKinds are the keys of `refs` and of the locale words (doc 05).
var refKinds = []string{"heading", "appendix", "equation", "figure", "table", "scheme"}

// textParts returns a text with tokens as data, in the form of a pattern.
func textParts(text []config.TextPart) string {
	var parts []string
	for _, part := range text {
		if part.Token == "" {
			parts = append(parts, quote(part.Literal))
		} else {
			parts = append(parts, fmt.Sprintf("(token: %s)", quote(part.Token)))
		}
	}
	return array(parts)
}

func (w *dictWriter) layout(cfg *config.Resolved) {
	l := cfg.Layout
	w.dict("layout", func() {
		w.dict("page_layouts", func() { w.pageLayouts(l) })
		w.raw("column_gap", length(columnGap(cfg)))
		field(w, "indent_step", l.Layout.IndentStep, length)
		w.running("header", cfg.Header, l.Layout.Header, cfg.PGM)
		w.running("footer", cfg.Footer, l.Layout.Footer, cfg.PGM)
		w.dict("page_numbering", func() {
			field(w, "format", l.Layout.PageNumbering.Format, pageFormat)
			field(w, "start", l.Layout.PageNumbering.Start, strconv.Itoa)
		})
		w.dict("toc", func() {
			field(w, "depth", l.Layout.TOC.Depth, strconv.Itoa)
			field(w, "leader", l.Layout.TOC.Leader, quote)
			w.dict("gaps", func() { w.tocGaps(cfg.Styles) })
		})
		w.dict("bibliography", func() {
			w.dict("gaps", func() { w.bibliographyGaps(cfg.Styles) })
		})
		w.dict("titlepage", func() {
			field(w, "counts", l.Layout.TitlePage.Counts, strconv.FormatBool)
		})
	})
	w.dict("numbering", func() {
		w.dict("heading", func() {
			w.patterns("levels", cfg.Numbering.Headings)
			field(w, "gap", l.Numbering.Heading.Gap, length)
			field(w, "min_width", l.Numbering.Heading.MinWidth, length)
		})
		w.dict("appendix", func() { w.raw("pattern", pattern(cfg.Numbering.Appendix)) })
		element := func(kind string, captionSep *string) {
			w.dict(kind, func() {
				e := cfg.Numbering.Elements[kind]
				w.raw("pattern", pattern(e.Pattern))
				w.raw("reset_on", quote(string(e.ResetOn)))
				field(w, "caption_sep", captionSep, quote)
			})
		}
		element("equation", nil)
		element("figure", l.Numbering.Figure.CaptionSep)
		element("table", l.Numbering.Table.CaptionSep)
		element("scheme", l.Numbering.Scheme.CaptionSep)
		w.dict("list", func() {
			field(w, "gap", l.Numbering.List.Gap, length)
			field(w, "marker_min_width", l.Numbering.List.MarkerMinWidth, length)
		})
	})
}

// pageLayouts writes the document's own page layout under its reserved name, then the
// entries of page_layouts by name.
func (w *dictWriter) pageLayouts(l *config.Layout) {
	write := func(name string, p *config.PageLayout) {
		w.dict(quote(name), func() {
			w.dict("page", func() {
				field(w, "width", p.Page.Width, length)
				field(w, "height", p.Page.Height, length)
			})
			w.dict("margins", func() {
				field(w, "top", p.Margins.Top, length)
				field(w, "bottom", p.Margins.Bottom, length)
				field(w, "left", p.Margins.Left, length)
				field(w, "right", p.Margins.Right, length)
			})
			field(w, "columns", p.Columns, strconv.Itoa)
		})
	}
	write(config.DefaultPageLayout, &config.PageLayout{Columns: l.Layout.Columns, Page: l.Page, Margins: l.Margins})
	for _, name := range sortedKeys(l.Layout.PageLayouts) {
		write(name, l.Layout.PageLayouts[name])
	}
}

// columnGap returns the gap between columns: 1.5em of the body font (INV-PAGE-7).
func columnGap(cfg *config.Resolved) config.Length {
	gap := *cfg.Styles[paragraphStyle].Font.Size
	gap.Value *= 1.5
	return gap
}

// running writes the header or the footer. An empty array is a text that is not
// configured.
func (w *dictWriter) running(key string, texts config.PageTexts, h *config.HeaderFooter, p *config.PGM) {
	w.dict(key, func() {
		w.raw("left", textParts(withMetadata(texts.Left, p)))
		w.raw("center", textParts(withMetadata(texts.Center, p)))
		w.raw("right", textParts(withMetadata(texts.Right, p)))
		field(w, "style", h.Style, quote)
		field(w, "first_page", h.FirstPage, quote)
	})
}

// withMetadata returns text with the values of {title}, {author} and {date} as
// literal text. A value that is not set is empty text, so the text stays
// configured (doc 06, Placeholders).
func withMetadata(text config.PageText, p *config.PGM) []config.TextPart {
	value := func(s *string) config.TextPart {
		if s == nil {
			return config.TextPart{}
		}
		return config.TextPart{Literal: *s}
	}
	parts := make([]config.TextPart, len(text))
	for i, part := range text {
		switch part.Token {
		case "title":
			part = value(p.Title)
		case "author":
			part = config.TextPart{Literal: strings.Join(p.Author, ", ")}
		case "date":
			part = value(p.Date)
		}
		parts[i] = part
	}
	return parts
}

// pageFormat returns the Typst numbering of a format of page numbers, arabic or
// roman, as a string literal.
func pageFormat(name string) string { return quote(typstNumberStyle[name]) }

// tocGaps writes the gaps inside the table of contents: gaps.at(a).at(b) is the
// gap between a block of style a and the following one of style b (INV-BE-3).
// The title is never the second one.
func (w *dictWriter) tocGaps(styles map[string]*config.Style) {
	entries := []string{tocEntryStyle(1), tocEntryStyle(2), tocEntryStyle(3)}
	for _, a := range append([]string{tocTitleStyle}, entries...) {
		w.dict(a, func() {
			for _, b := range entries {
				w.raw(b, gapBetween(styles, a, b))
			}
		})
	}
}

// bibliographyGaps writes the gaps inside the bibliography: title is the one between the
// title and the list, entry the one between two entries (INV-BE-3).
func (w *dictWriter) bibliographyGaps(styles map[string]*config.Style) {
	w.raw("title", gapBetween(styles, tocTitleStyle, bibliographyStyle))
	w.raw("entry", gapBetween(styles, bibliographyStyle, bibliographyStyle))
}

// footnoteGaps writes the gaps of the footnotes: body is the one above the separator,
// footnote the one below it and between two notes (INV-BE-3).
func (w *dictWriter) footnoteGaps(styles map[string]*config.Style) {
	w.raw("body", gapBetween(styles, paragraphStyle, footnoteStyle))
	w.raw("footnote", gapBetween(styles, footnoteStyle, footnoteStyle))
}

// gapBetween returns the gap between a block of style a and the following one of style b.
func gapBetween(styles map[string]*config.Style, a, b string) string {
	return length(style.Gap(style.Named{Name: a, Style: styles[a]}, style.Named{Name: b, Style: styles[b]}))
}

// typstNumberStyle maps the number styles of doc 05 to those of Typst.
var typstNumberStyle = map[string]string{
	"arabic": "1", "roman": "I", "roman_lower": "i", "alpha": "a", "alpha_upper": "A",
}

// pattern returns a number pattern as data (INV-BE-4): an array of parts, where a
// string is literal text and a dictionary is a token.
func pattern(p numbering.Pattern) string {
	var parts []string
	for _, part := range p.Parts() {
		if part.Token == "" {
			parts = append(parts, quote(part.Literal))
		} else {
			parts = append(parts, fmt.Sprintf("(token: %s, style: %s)", quote(part.Token), quote(typstNumberStyle[part.Style])))
		}
	}
	return array(parts)
}

// patterns writes a list of number patterns.
func (w *dictWriter) patterns(key string, patterns []numbering.Pattern) {
	if len(patterns) == 0 {
		w.raw(key, "()")
		return
	}
	w.dict(key, func() {
		for _, p := range patterns {
			w.item(pattern(p))
		}
	})
}

func (w *dictWriter) style(s *config.Style) {
	field(w, "kind", s.Kind, quote)
	w.dict("font", func() {
		field(w, "family", s.Font.Family, quote)
		field(w, "size", s.Font.Size, length)
		field(w, "color", s.Font.Color, color)
		if s.Font.Background == nil {
			w.raw("background", "none")
		}
		field(w, "background", s.Font.Background, color)
	})
	field(w, "bold", s.Bold, strconv.FormatBool)
	field(w, "italic", s.Italic, strconv.FormatBool)
	field(w, "underline", s.Underline, strconv.FormatBool)
	field(w, "align", s.Align, quote)
	field(w, "valign", s.Valign, quote)
	w.dict("spacing", func() {
		field(w, "before_same", s.Spacing.BeforeSame, length)
		field(w, "before_other", s.Spacing.BeforeOther, length)
		field(w, "after_same", s.Spacing.AfterSame, length)
		field(w, "after_other", s.Spacing.AfterOther, length)
	})
	field(w, "line_gap", s.LineGap, length)
	field(w, "tab_size", s.TabSize, length)
	field(w, "keep_with_next", s.KeepWithNext, strconv.FormatBool)
	field(w, "keep_together", s.KeepTogether, strconv.FormatBool)
	if s.Border != nil {
		w.dict("border", func() { field(w, "width", s.Border.Width, length) })
	}
	field(w, "padding", s.Padding, length)
}

// array returns a Typst array of values, which are Typst code.
func array(values []string) string {
	s := strings.Join(values, ", ")
	if len(values) == 1 {
		s += "," // without it, "(x)" is not an array
	}
	return "(" + s + ")"
}

// stringArray returns a Typst array of string literals.
func stringArray(values []string) string {
	literals := make([]string, len(values))
	for i, v := range values {
		literals[i] = quote(v)
	}
	return array(literals)
}

// dictWriter writes nested Typst dictionaries, one entry per line. Keys and
// values are Typst code.
type dictWriter struct {
	b     strings.Builder
	depth int
}

func (w *dictWriter) raw(key, value string) {
	fmt.Fprintf(&w.b, "%s%s: %s,\n", strings.Repeat("  ", w.depth), key, value)
}

// item writes one entry of an array.
func (w *dictWriter) item(value string) {
	fmt.Fprintf(&w.b, "%s%s,\n", strings.Repeat("  ", w.depth), value)
}

// dict writes a nested dictionary, or an array when entries are items. entries must write at least one entry,
// because "()" is an empty array in Typst.
func (w *dictWriter) dict(key string, entries func()) {
	indent := strings.Repeat("  ", w.depth)
	fmt.Fprintf(&w.b, "%s%s: (\n", indent, key)
	w.depth++
	entries()
	w.depth--
	fmt.Fprintf(&w.b, "%s),\n", indent)
}

// field writes one entry, or nothing when v is unset.
func field[T any](w *dictWriter, key string, v *T, format func(T) string) {
	if v != nil {
		w.raw(key, format(*v))
	}
}

// length formats a length in pt, rounded to a millionth. config.Resolve has
// converted every length (INV-CFG-3), so another unit is a bug.
func length(l config.Length) string {
	if l.Unit != config.UnitPt {
		panic(fmt.Sprintf("emit: length %v%s is not in pt", l.Value, l.Unit))
	}
	s := strconv.FormatFloat(l.Value, 'f', 6, 64)
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".") + "pt"
}

func color(c config.Color) string {
	s := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	if c.A != 255 {
		s += fmt.Sprintf("%02x", c.A)
	}
	return "rgb(" + quote(s) + ")"
}
