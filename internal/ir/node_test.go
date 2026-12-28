package ir

import (
	"fmt"
	"testing"
)

// Tests for task 011: document IR node types and source positions
// (doc 01, stage 3 contract: "source positions on every node").

// at builds a position in file f.
func at(f string, line, col int) Pos {
	return Pos{File: f, Line: line, Col: col}
}

// allNodes returns one node of every IR node type, each with a distinct
// position, so tests can check that no type is missing a position.
func allNodes() []struct {
	name string
	node Node
	pos  Pos
} {
	type entry = struct {
		name string
		node Node
		pos  Pos
	}
	var out []entry
	add := func(name string, mk func(p Pos) Node) {
		p := at("ch"+name+".md", len(out)+1, len(out)+2)
		out = append(out, entry{name: name, node: mk(p), pos: p})
	}
	add("Document", func(p Pos) Node { return &Document{Pos: p} })
	add("Heading", func(p Pos) Node { return &Heading{Pos: p} })
	add("Paragraph", func(p Pos) Node { return &Paragraph{Pos: p} })
	add("Text", func(p Pos) Node { return &Text{Pos: p} })
	add("Emphasis", func(p Pos) Node { return &Emphasis{Pos: p} })
	add("Strong", func(p Pos) Node { return &Strong{Pos: p} })
	add("Underline", func(p Pos) Node { return &Underline{Pos: p} })
	add("Code", func(p Pos) Node { return &Code{Pos: p} })
	add("LineBreak", func(p Pos) Node { return &LineBreak{Pos: p} })
	add("List", func(p Pos) Node { return &List{Pos: p} })
	add("ListItem", func(p Pos) Node { return &ListItem{Pos: p} })
	add("Blockquote", func(p Pos) Node { return &Blockquote{Pos: p} })
	add("MathInline", func(p Pos) Node { return &MathInline{Pos: p} })
	add("MathDisplay", func(p Pos) Node { return &MathDisplay{Pos: p} })
	add("Figure", func(p Pos) Node { return &Figure{Pos: p} })
	add("Table", func(p Pos) Node { return &Table{Pos: p} })
	add("TableRow", func(p Pos) Node { return &TableRow{Pos: p} })
	add("TableCell", func(p Pos) Node { return &TableCell{Pos: p} })
	add("Caption", func(p Pos) Node { return &Caption{Pos: p} })
	add("Footnote", func(p Pos) Node { return &Footnote{Pos: p} })
	add("Citation", func(p Pos) Node { return &Citation{Pos: p} })
	add("Ref", func(p Pos) Node { return &Ref{Pos: p} })
	add("IndexTerm", func(p Pos) Node { return &IndexTerm{Pos: p} })
	add("Div", func(p Pos) Node { return &Div{Pos: p} })
	add("Directive", func(p Pos) Node { return &Directive{Pos: p} })
	add("CodeBlock", func(p Pos) Node { return &CodeBlock{Pos: p} })
	add("RawTypst", func(p Pos) Node { return &RawTypst{Pos: p} })
	return out
}

// Acceptance: every node carries file, line, column.
func TestNodePositions(t *testing.T) {
	for _, tc := range allNodes() {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.node.Position()
			if got != tc.pos {
				t.Fatalf("Position() = %+v, want %+v", got, tc.pos)
			}
			if got.File == "" || got.Line <= 0 || got.Col <= 0 {
				t.Fatalf("Position() = %+v: file, line and col must all be set", got)
			}
		})
	}
}

// Pos.String uses the file:line:col form of doc 01 (error policy).
func TestPosString(t *testing.T) {
	cases := []struct {
		pos  Pos
		want string
	}{
		{at("a.md", 1, 1), "a.md:1:1"},
		{at("chapters/02.md", 41, 7), "chapters/02.md:41:7"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.pos.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Every node type has a distinct dynamic type (guards against aliases that
// would make a type switch in a later stage ambiguous).
func TestNodeTypesDistinct(t *testing.T) {
	seen := map[string]string{}
	for _, tc := range allNodes() {
		typ := fmt.Sprintf("%T", tc.node)
		if prev, ok := seen[typ]; ok {
			t.Fatalf("%s and %s share the Go type %s", prev, tc.name, typ)
		}
		seen[typ] = tc.name
	}
}
