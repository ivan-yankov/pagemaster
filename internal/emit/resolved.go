package emit

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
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
	w.layout(cfg.Layout)
	w.dict("styles", func() {
		names := make([]string, 0, len(cfg.Styles))
		for name := range cfg.Styles {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			w.dict(quote(name), func() { w.style(cfg.Styles[name]) })
		}
	})

	w.b.WriteString(")\n")
	return w.b.String()
}

func (w *dictWriter) layout(l *config.Layout) {
	w.dict("page", func() {
		field(w, "width", l.Page.Width, length)
		field(w, "height", l.Page.Height, length)
	})
	w.dict("margins", func() {
		field(w, "top", l.Margins.Top, length)
		field(w, "bottom", l.Margins.Bottom, length)
		field(w, "left", l.Margins.Left, length)
		field(w, "right", l.Margins.Right, length)
	})
	w.dict("layout", func() {
		field(w, "indent_step", l.Layout.IndentStep, length)
	})
	w.dict("numbering", func() {
		w.dict("heading", func() {
			field(w, "gap", l.Numbering.Heading.Gap, length)
			field(w, "min_width", l.Numbering.Heading.MinWidth, length)
		})
		w.dict("list", func() {
			field(w, "gap", l.Numbering.List.Gap, length)
			field(w, "marker_min_width", l.Numbering.List.MarkerMinWidth, length)
		})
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

// dictWriter writes nested Typst dictionaries, one entry per line. Keys and
// values are Typst code.
type dictWriter struct {
	b     strings.Builder
	depth int
}

func (w *dictWriter) raw(key, value string) {
	fmt.Fprintf(&w.b, "%s%s: %s,\n", strings.Repeat("  ", w.depth), key, value)
}

// dict writes a nested dictionary. entries must write at least one entry,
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
