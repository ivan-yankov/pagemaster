package emit

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// unknownNode is a node no version of the emitter knows.
type unknownNode struct{ pos ir.Pos }

func (n unknownNode) Position() ir.Pos { return n.pos }

func srcPos(file string, line, col int) ir.Pos { return ir.Pos{File: file, Line: line, Col: col} }

func textNode(p ir.Pos) *ir.Text { return &ir.Text{Pos: p, Value: "text"} }

// wantUnsupported emits the blocks and checks that exactly the nodes at want
// are reported, in this order.
func wantUnsupported(t *testing.T, blocks []ir.Node, want ...ir.Pos) {
	t.Helper()
	out, err := Typst(&ir.Document{Children: blocks}, resolved(t, config.Layer{}), &resolve.Result{})
	var list config.Errors
	if !errors.As(err, &list) {
		t.Fatalf("error = %v (%T), want config.Errors", err, err)
	}
	if out != nil {
		t.Error("there is output next to the errors")
	}
	var got []ir.Pos
	for _, e := range list {
		got = append(got, srcPos(e.File, e.Line, e.Col))
		if e.Code != "E-EMIT-UNSUPPORTED" {
			t.Errorf("Code = %q, want E-EMIT-UNSUPPORTED", e.Code)
		}
		if want := "remove it; this version of pgm cannot output it yet"; e.Hint != want {
			t.Errorf("Hint = %q, want %q", e.Hint, want)
		}
		if e.Message == "" || strings.ContainsAny(e.Message, "\r\n") {
			t.Errorf("Message = %q, want one line", e.Message)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("reported %v, want %v", got, want)
	}
}

// The emitter never drops content: every node it cannot emit is an error, in
// document order, which is not the order of the file names (doc 08).
func TestINV_BE_8(t *testing.T) {
	inline1, inline2 := srcPos("z.md", 1, 7), srcPos("z.md", 1, 20)
	block, last := srcPos("z.md", 3, 1), srcPos("a.md", 2, 5)
	wantUnsupported(t, []ir.Node{
		&ir.Paragraph{Pos: srcPos("z.md", 1, 1), Children: []ir.Node{
			textNode(srcPos("z.md", 1, 1)), unknownNode{inline1}, textNode(srcPos("z.md", 1, 10)), unknownNode{inline2},
		}},
		unknownNode{block},
		&ir.Paragraph{Pos: srcPos("a.md", 1, 1), Children: []ir.Node{textNode(srcPos("a.md", 1, 1))}},
		unknownNode{last},
	}, inline1, inline2, block, last)
}

// Nodes that later tasks will emit. A task that adds one removes its case
// here; TestINV_BE_8 stays.
func TestNotEmittedYet(t *testing.T) {
	outer, inner := srcPos("main.md", 2, 1), srcPos("main.md", 2, 3)
	children := []ir.Node{&ir.Paragraph{Pos: inner, Children: []ir.Node{unknownNode{inner}}}}
	columns := ir.Attrs{Classes: []string{"columns"}, Pairs: []ir.Attr{{Key: "n", Value: "2"}}}
	for _, tc := range []struct {
		name string
		node ir.Node
	}{
		// The columns are emitted since task 029, so the node inside is reported.
		{"unsupported node in columns", &ir.Div{Pos: inner, Attrs: columns, Children: []ir.Node{
			&ir.Paragraph{Pos: inner, Children: []ir.Node{textNode(inner), unknownNode{outer}}},
		}}},
		{"unsupported node in a title page", &ir.Div{Pos: inner, Attrs: ir.Attrs{Classes: []string{"titlepage"}}, Children: []ir.Node{
			&ir.Paragraph{Pos: inner, Children: []ir.Node{textNode(inner), unknownNode{outer}}},
		}}},
		{"unsupported block in a div", &ir.Div{Pos: inner, Attrs: ir.Attrs{Classes: []string{"abstract"}}, Children: []ir.Node{
			unknownNode{outer},
		}}},
		// The heading itself is emitted, so the node inside is reported.
		{"unsupported node in a heading", &ir.Heading{Pos: inner, Level: 1, Children: []ir.Node{
			textNode(inner), unknownNode{outer},
		}}},
		// The quote is emitted since task 057, so the node inside is reported.
		{"unsupported node in a quote", &ir.Blockquote{Pos: inner, Children: []ir.Node{unknownNode{outer}}}},
		// Only the outermost node is reported. A list item outside of a list cannot be
		// emitted. It stands for a node with children, because ir.Walk finds the children
		// only of the types of package ir, so with a type of this test a second report could
		// not happen.
		{"unsupported block with an unsupported node inside", &ir.ListItem{Pos: outer, Children: children}},
		{"unsupported inline node with an unsupported node inside", &ir.Paragraph{Pos: inner, Children: []ir.Node{
			textNode(inner), &ir.ListItem{Pos: outer, Children: children},
		}}},
		// The list, the item and the paragraph are emitted, so the node inside is
		// reported.
		{"unsupported node in a list item", &ir.List{Pos: inner, Children: []ir.Node{&ir.ListItem{Pos: inner, Children: []ir.Node{
			&ir.Paragraph{Pos: inner, Children: []ir.Node{textNode(inner), unknownNode{outer}}},
		}}}}},
		{"unsupported node in an indented paragraph", &ir.Paragraph{Pos: inner, Indent: true, Children: []ir.Node{unknownNode{outer}}}},
		// The figure and the table are emitted, so the node inside is reported.
		{"unsupported node in a figure caption", &ir.Figure{Pos: inner, Path: "a.png", Caption: &ir.Caption{Pos: inner, Children: []ir.Node{
			textNode(inner), unknownNode{outer},
		}}}},
		{"unsupported node in a table cell", &ir.Table{Pos: inner, Align: []ir.Align{ir.AlignDefault},
			Header: &ir.TableRow{Pos: inner, Cells: []*ir.TableCell{{Pos: inner, Children: []ir.Node{textNode(inner)}}}},
			Rows:   []*ir.TableRow{{Pos: inner, Cells: []*ir.TableCell{{Pos: inner, Children: []ir.Node{unknownNode{outer}}}}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { wantUnsupported(t, []ir.Node{tc.node}, outer) })
	}
}
