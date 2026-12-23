package md

import (
	"bytes"
	"errors"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// ParseAttrs parses one attribute set `{ item* }` (doc 03, Attributes).
// s must be exactly the set, from `{` to `}`; whitespace (spaces, tabs)
// separates items and may surround them inside the braces. An item is
// `#id`, `.class`, `key=value` or `-`. ok is false when s is not a
// well-formed attribute set (no items, an empty id, class or key, a second
// id, a bare word, a nested brace); the caller then keeps the source as
// literal text. The id is not validated as a label here: label syntax is
// checked when the label is registered (ir.Labels.Add).
func ParseAttrs(s string) (a ir.Attrs, ok bool) {
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return ir.Attrs{}, false
	}
	inner := s[1 : len(s)-1]
	if strings.ContainsAny(inner, "{}\n\r") {
		return ir.Attrs{}, false
	}
	items := strings.FieldsFunc(inner, func(r rune) bool { return r == ' ' || r == '\t' })
	if len(items) == 0 {
		return ir.Attrs{}, false
	}
	for _, it := range items {
		switch {
		case it == "-":
			a.Unnumbered = true
		case it[0] == '#':
			if len(it) == 1 || a.ID != "" {
				return ir.Attrs{}, false
			}
			a.ID = it[1:]
		case it[0] == '.':
			if len(it) == 1 {
				return ir.Attrs{}, false
			}
			a.Classes = append(a.Classes, it[1:])
		default:
			k, v, found := strings.Cut(it, "=")
			if !found || k == "" {
				return ir.Attrs{}, false
			}
			a.Pairs = append(a.Pairs, ir.Attr{Key: k, Value: v})
		}
	}
	return a, true
}

// ParseWithLabels is Parse with a caller-owned label table, so labels are
// global across content files (doc 03, Multi-file content). Every label
// defined by an attribute set is added to labels at the position of the
// element that carries it. Label errors (E-SRC-LABEL-SYNTAX,
// E-SRC-LABEL-DUPLICATE), fenced div errors (E-SRC-DIV-*) and directive
// errors (E-SRC-DIRECTIVE) are collected in source order and returned
// together as config.Errors; the document is still returned.
func ParseWithLabels(src []byte, file string, labels *ir.Labels) (*ir.Document, error) {
	doc, errs := parse(src, file)
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok && h.Attrs.ID != "" {
			if err := labels.Add(h.Attrs.ID, h.Pos); err != nil {
				var ce *config.Error
				if errors.As(err, &ce) {
					errs = append(errs, ce)
				} else {
					errs = append(errs, &config.Error{File: h.Pos.File, Line: h.Pos.Line,
						Col: h.Pos.Col, Code: ir.CodeLabelSyntax, Message: err.Error()})
				}
			}
		}
		return true
	})
	if len(errs) > 0 {
		sort.SliceStable(errs, func(i, j int) bool {
			a, b := errs[i], errs[j]
			return a.Line < b.Line || a.Line == b.Line && a.Col < b.Col
		})
		return doc, errs
	}
	return doc, nil
}

// trailingAttrs finds an attribute set at the end of the last source line
// of block n (doc 03, Attributes: same line). It returns the parsed set and
// the byte offset where the element's own content ends (the set and the
// whitespace before it are cut). ok is false when the line does not end in
// a well-formed set, when its `{` is backslash-escaped, or when it lies
// inside a code span; the source then stays literal text.
func (c *converter) trailingAttrs(n ast.Node) (a ir.Attrs, cut int, ok bool) {
	lines := n.Lines()
	if lines.Len() == 0 {
		return ir.Attrs{}, 0, false
	}
	seg := lines.At(lines.Len() - 1)
	line := c.src[seg.Start:seg.Stop]
	end := len(bytes.TrimRight(line, " \t\r\n"))
	line = line[:end]
	if end == 0 || line[end-1] != '}' {
		return ir.Attrs{}, 0, false
	}
	open := bytes.LastIndexByte(line, '{')
	if open < 0 {
		return ir.Attrs{}, 0, false
	}
	// An odd run of backslashes escapes the brace.
	bs := 0
	for i := open - 1; i >= 0 && line[i] == '\\'; i-- {
		bs++
	}
	if bs%2 == 1 {
		return ir.Attrs{}, 0, false
	}
	a, ok = ParseAttrs(string(line[open:]))
	if !ok {
		return ir.Attrs{}, 0, false
	}
	brace := seg.Start + open
	if c.inCodeSpan(n, brace) {
		return ir.Attrs{}, 0, false
	}
	cut = open
	for cut > 0 && (line[cut-1] == ' ' || line[cut-1] == '\t') {
		cut--
	}
	return a, seg.Start + cut, true
}

// inCodeSpan reports whether byte offset off lies inside a code span among
// the inline descendants of n.
func (c *converter) inCodeSpan(n ast.Node, off int) bool {
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if _, ok := ch.(*ast.CodeSpan); ok {
			if off >= c.inlineStart(ch) && off < c.inlineEnd(ch) {
				return true
			}
			continue
		}
		if c.inCodeSpan(ch, off) {
			return true
		}
	}
	return false
}
