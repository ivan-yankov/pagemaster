package config

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The functions below hold the rules of the page size, the header, the footer
// and the page numbering (doc 06). Like those in numbering.go the checks return
// errors without a position; the loader adds it.

const (
	keyHeader     = "layout.header"
	keyFooter     = "layout.footer"
	keyPageFormat = "layout.page_numbering.format"
	keyPageStart  = "layout.page_numbering.start"
)

// namedPage returns the size called name for the page at key.
func namedPage(key, name string) (*Page, *Error) {
	size := func(width, height float64, unit Unit) (*Page, *Error) {
		return &Page{Width: &Length{Value: width, Unit: unit}, Height: &Length{Value: height, Unit: unit}}, nil
	}
	switch name {
	case "a3":
		return size(297, 420, UnitMM)
	case "a4":
		return size(210, 297, UnitMM)
	case "a5":
		return size(148, 210, UnitMM)
	case "b5":
		return size(176, 250, UnitMM)
	case "letter":
		return size(8.5, 11, UnitIn)
	case "legal":
		return size(8.5, 14, UnitIn)
	}
	return nil, &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: unknown page size %q", key, name),
		Hint: "use a3, a4, a5, b5, letter or legal, or a mapping { width: 210mm, height: 297mm }",
	}
}

// checkPageString checks the string v at key: a text or first_page of the header
// or footer, or the format of the page numbers. Other keys accept every string.
func checkPageString(key, v string) *Error {
	switch key {
	case keyHeader + ".left", keyHeader + ".center", keyHeader + ".right",
		keyFooter + ".left", keyFooter + ".center", keyFooter + ".right":
		_, err := parsePageText(key, v)
		return err
	case keyHeader + ".first_page", keyFooter + ".first_page":
		return checkOneOf(key, v, "none", "same")
	case keyPageFormat:
		return checkOneOf(key, v, "arabic", "roman")
	}
	return nil
}

func checkOneOf(key, v, a, b string) *Error {
	if v == a || v == b {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %q is not allowed", key, v),
		Hint: fmt.Sprintf("use %s or %s", a, b),
	}
}

// MaxPageStart is the highest start of a section of page numbers, here and in
// {pages} (doc 06, "Page numbering").
const MaxPageStart = 9999

// checkPageStart checks the integer v at key. Other keys accept every integer.
func checkPageStart(key string, v int) *Error {
	if key != keyPageStart || v >= 1 && v <= MaxPageStart {
		return nil
	}
	return pageStartError(strconv.Itoa(v))
}

func pageStartError(v string) *Error {
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %s is not allowed", keyPageStart, v),
		Hint: fmt.Sprintf("use a whole number from 1 to %d", MaxPageStart),
	}
}

// isHugeInteger reports whether n is a decimal whole number beyond 64 bits. YAML
// reads most of them as floats.
func isHugeInteger(n *yaml.Node) bool {
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!int" && n.ShortTag() != "!!float" {
		return false
	}
	_, err := strconv.ParseInt(strings.ReplaceAll(n.Value, "_", ""), 10, 64)
	return errors.Is(err, strconv.ErrRange)
}

// PageText is a parsed header or footer text: its parts in order. The tokens are
// page, pages, title, author, date and chapter. It has no parts when the text is
// empty, that is, not configured (doc 06, "Placement").
type PageText []TextPart

// PageTexts are the three texts of the header or the footer.
type PageTexts struct {
	Left, Center, Right PageText
}

// parsePageText parses the header or footer text at key. The error is for the
// first problem.
func parsePageText(key, text string) (PageText, *Error) {
	parts, p := splitTokens(text, "placeholder", "page", "pages", "title", "author", "date", "chapter")
	if p != nil {
		return nil, &Error{
			File: mergedLayoutFile, Code: CodePattern,
			Message: fmt.Sprintf("%s: text %q%s", key, text, p),
			Hint:    "use the placeholders {page}, {pages}, {title}, {author}, {date} and {chapter}; a literal brace is not possible",
		}
	}
	return parts, nil
}

// resolvePageTexts sets Header and Footer of r from its merged layout and returns
// every error found. The base template sets all texts, so none is nil after the
// merge.
func resolvePageTexts(r *Resolved) Errors {
	var errs Errors
	parse := func(key string, h *HeaderFooter) PageTexts {
		text := func(slot, v string) PageText {
			t, err := parsePageText(key+"."+slot, v)
			if err != nil {
				errs = append(errs, err)
			}
			return t
		}
		return PageTexts{Left: text("left", *h.Left), Center: text("center", *h.Center), Right: text("right", *h.Right)}
	}
	r.Header = parse(keyHeader, r.Layout.Layout.Header)
	r.Footer = parse(keyFooter, r.Layout.Layout.Footer)
	return errs
}

// styleKeys returns the style of the header and of the footer of l by key; nil
// means unset.
func (l *Layout) styleKeys() map[string]*string {
	out := map[string]*string{}
	if l == nil || l.Layout == nil {
		return out
	}
	if h := l.Layout.Header; h != nil {
		out[keyHeader+".style"] = h.Style
	}
	if f := l.Layout.Footer; f != nil {
		out[keyFooter+".style"] = f.Style
	}
	return out
}

// checkHeaderStyles checks that the header and the footer of r name a style that
// is not a box. An error is at the key in the highest of the layers that sets it,
// or at the key that makes the style a box when that is in a higher layer (doc 04,
// "Positions of page layout errors"). r.Styles must be flattened; merged holds the
// styles before that, with their declarations decls.
func checkHeaderStyles(r *Resolved, merged map[string]*Style, decls declarations, layers ...Layer) Errors {
	var usable []string
	for name, s := range r.Styles {
		if !isBox(s) {
			usable = append(usable, name)
		}
	}
	sort.Strings(usable)

	var errs Errors
	names := r.Layout.styleKeys()
	for _, key := range []string{keyHeader + ".style", keyFooter + ".style"} {
		name := *names[key] // set by the base template
		at := styleKeyDeclaration(key, layers)
		style, known := r.Styles[name]
		switch {
		case !known:
			hint := fmt.Sprintf("use an existing style such as %s, or define the style in styles.yml", rootStyle)
			if s := suggest(name, usable); s != "" {
				hint = fmt.Sprintf("did you mean %q?", s)
			}
			errs = append(errs, at.errorAt(CodeValue, fmt.Sprintf("%s: unknown style %q", key, name), hint))
		case isBox(style):
			hint := "name a style that is not kind: box"
			if cause := highest(decls.kindKeys(merged, name)...); cause.layer > at.layer {
				at = cause
				hint = fmt.Sprintf("make style %q a paragraph style, without border, padding and valign, or set %s to a style that is not a box", name, key)
			}
			errs = append(errs, at.errorAt(CodeValue, fmt.Sprintf("%s: style %q is a box style", key, name), hint))
		}
	}
	return errs
}

// styleKeyDeclaration returns the declaration of key, the style of the header or
// the footer, in the highest of the layers that sets it. A layer built in Go has
// no position. Layers count as in mergeDeclarations.
func styleKeyDeclaration(key string, layers []Layer) declaration {
	var at declaration
	for i, l := range layers {
		if l.Layout.styleKeys()[key] == nil {
			continue
		}
		at = declaration{Position: Position{File: mergedLayoutFile}, layer: i + 1}
		if p, ok := l.Layout.stylePositions[key]; ok {
			at.Position = p
		}
	}
	return at
}

// headerStylePositions returns the positions of the keys layout.header.style and
// layout.footer.style in the decoded layout.yml tree root, or nil when neither is
// set. A null value is unset. The tree must have been decoded without errors.
func headerStylePositions(file string, root *yaml.Node) map[string]Position {
	var out map[string]Position
	eachEntry(root, func(k, layout *yaml.Node) {
		if k.Value != "layout" {
			return
		}
		eachEntry(layout, func(group, entry *yaml.Node) {
			groupKey := "layout." + group.Value
			if groupKey != keyHeader && groupKey != keyFooter {
				return
			}
			eachEntry(entry, func(k, v *yaml.Node) {
				if k.Value != "style" || isNull(v) {
					return
				}
				if out == nil {
					out = map[string]Position{}
				}
				out[groupKey+".style"] = Position{File: file, Line: k.Line, Col: k.Column}
			})
		})
	})
	return out
}
