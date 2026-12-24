package md

import (
	"bytes"
	"errors"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

var kindAttrs = ast.NewNodeKind("Attrs")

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

// attrsNode is the trailing attribute set of a heading or table caption. It
// is always the last child of its block.
type attrsNode struct {
	ast.BaseInline
	attrs ir.Attrs
}

func (n *attrsNode) Kind() ast.NodeKind { return kindAttrs }

func (n *attrsNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// attrsParser reads a trailing attribute set together with the inline
// content, so that nothing inside the set is read as content. goldmark does
// not call it for an escaped `{`, nor inside inline code or math; the source
// then stays literal text.
type attrsParser struct{}

func (attrsParser) Trigger() []byte { return []byte{'{'} }

func (attrsParser) Parse(parent ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	a, ok := trailingAttrs(parent, line)
	if !ok {
		return nil
	}
	// The whitespace before the set is not content either.
	if t, ok := parent.LastChild().(*ast.Text); ok {
		v := bytes.TrimRight(t.Segment.Value(block.Source()), " \t")
		t.Segment = t.Segment.WithStop(t.Segment.Start + len(v))
		if len(v) == 0 {
			parent.RemoveChild(parent, t)
		}
	}
	block.Advance(len(line))
	return &attrsNode{attrs: a}
}

// trailingAttrs parses rest, the rest of a line of block n, as the trailing
// attribute set of n (doc 03, Attributes). ok is false if it is not a
// well-formed set or n does not take one.
func trailingAttrs(n ast.Node, rest []byte) (a ir.Attrs, ok bool) {
	switch n := n.(type) {
	case *ast.Heading:
	case *captionLineNode:
		if !n.ofTable() {
			return ir.Attrs{}, false
		}
	default:
		return ir.Attrs{}, false
	}
	return ParseAttrs(string(bytes.TrimRight(rest, mathSpace)))
}

// blockAttrs returns the trailing attribute set of block n, if it has one.
func blockAttrs(n ast.Node) ir.Attrs {
	if set, ok := n.LastChild().(*attrsNode); ok {
		return set.attrs
	}
	return ir.Attrs{}
}
