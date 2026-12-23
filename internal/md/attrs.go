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
// id, a bare word, a nested brace, an item that starts with `@`); the caller then keeps the source as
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
		case it[0] == '@':
			// `{@` is a cross-reference, never an attribute set.
			return ir.Attrs{}, false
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
// E-SRC-LABEL-DUPLICATE) and the syntax errors of all elements (E-SRC-*) are
// collected in source order and returned together as config.Errors; the
// document is still returned.
func ParseWithLabels(src []byte, file string, labels *ir.Labels) (*ir.Document, error) {
	doc, dropped, errs := parse(src, file)
	type def struct {
		id  string
		pos ir.Pos
	}
	var defs []def
	for _, root := range append([]ir.Node{doc}, dropped...) {
		ir.Walk(root, func(n ir.Node) bool {
			var id string
			switch n := n.(type) {
			case *ir.Heading:
				id = n.Attrs.ID
			case *ir.MathDisplay:
				id = n.Attrs.ID
			case *ir.Figure:
				id = n.Attrs.ID
			case *ir.Table:
				id = n.Attrs.ID
			}
			if id != "" {
				defs = append(defs, def{id, n.Position()})
			}
			return true
		})
	}
	sort.SliceStable(defs, func(i, j int) bool { return posLess(defs[i].pos, defs[j].pos) })
	for _, d := range defs {
		if err := labels.Add(d.id, d.pos); err != nil {
			var ce *config.Error
			if errors.As(err, &ce) {
				errs = append(errs, ce)
			} else {
				errs = append(errs, &config.Error{File: d.pos.File, Line: d.pos.Line,
					Col: d.pos.Col, Code: ir.CodeLabelSyntax, Message: err.Error()})
			}
		}
	}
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
// inside a code span or inline math; the source then stays literal text.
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
	if c.inVerbatim(n, brace) {
		return ir.Attrs{}, 0, false
	}
	cut = open
	for cut > 0 && (line[cut-1] == ' ' || line[cut-1] == '\t') {
		cut--
	}
	return a, seg.Start + cut, true
}

// inVerbatim reports whether byte offset off lies inside a code span or
// inline math among the inline descendants of n.
func (c *converter) inVerbatim(n ast.Node, off int) bool {
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		switch ch.(type) {
		case *ast.CodeSpan, *mathInlineNode:
			if off >= c.inlineStart(ch) && off < c.inlineEnd(ch) {
				return true
			}
			continue
		}
		if c.inVerbatim(ch, off) {
			return true
		}
	}
	return false
}
