package ir

import (
	"fmt"
	"reflect"
	"testing"
)

// Tests for task 011: trees can be built and walked.

// sampleTree builds a document that uses every node type. Line numbers are
// assigned in pre-order (depth first, children in order), so a correct
// pre-order walk visits lines 1, 2, 3, ... in sequence.
func sampleTree() *Document {
	n := 0
	p := func() Pos { n++; return at("main.md", n, 1) }

	doc := &Document{Pos: p()}
	h := &Heading{Pos: p()}
	h.Children = []Node{&Text{Pos: p(), Value: "Intro"}}

	para := &Paragraph{Pos: p()}
	t1 := &Text{Pos: p(), Value: "a "}
	em := &Emphasis{Pos: p()}
	em.Children = []Node{&Text{Pos: p(), Value: "it"}}
	st := &Strong{Pos: p()}
	st.Children = []Node{&Text{Pos: p(), Value: "bold"}}
	ul := &Underline{Pos: p()}
	ul.Children = []Node{&Text{Pos: p(), Value: "under"}}
	mi := &MathInline{Pos: p()}
	ci := &Citation{Pos: p()}
	rf := &Ref{Pos: p()}
	fn := &Footnote{Pos: p()}
	fn.Children = []Node{&Text{Pos: p(), Value: "note"}}
	para.Children = []Node{t1, em, st, ul, mi, ci, rf, fn}

	list := &List{Pos: p()}
	item1 := &ListItem{Pos: p()}
	item1Para := &Paragraph{Pos: p()}
	item1Para.Children = []Node{&Text{Pos: p(), Value: "one"}}
	item1.Children = []Node{item1Para}
	item2 := &ListItem{Pos: p()}
	sub := &List{Pos: p()}
	subItem := &ListItem{Pos: p()}
	subPara := &Paragraph{Pos: p()}
	subPara.Children = []Node{&Text{Pos: p(), Value: "nested"}}
	subItem.Children = []Node{subPara}
	sub.Children = []Node{subItem}
	item2.Children = []Node{sub}
	list.Children = []Node{item1, item2}

	md := &MathDisplay{Pos: p()}

	fig := &Figure{Pos: p()}
	figCap := &Caption{Pos: p()}
	figCap.Children = []Node{&Text{Pos: p(), Value: "fig caption"}}
	fig.Caption = figCap

	tbl := &Table{Pos: p()}
	row := func(text string) *TableRow {
		r := &TableRow{Pos: p()}
		c := &TableCell{Pos: p()}
		c.Children = []Node{&Text{Pos: p(), Value: text}}
		r.Cells = []*TableCell{c}
		return r
	}
	tbl.Header = row("head")
	tbl.Rows = []*TableRow{row("body")}
	tblCap := &Caption{Pos: p()}
	tblCap.Children = []Node{&Text{Pos: p(), Value: "tbl caption"}}
	tbl.Caption = tblCap

	div := &Div{Pos: p()}
	divPara := &Paragraph{Pos: p()}
	divPara.Children = []Node{&Text{Pos: p(), Value: "boxed"}}
	div.Children = []Node{divPara}

	dir := &Directive{Pos: p()}
	code := &CodeBlock{Pos: p()}
	raw := &RawTypst{Pos: p()}

	bq := &Blockquote{Pos: p()}
	bqPara := &Paragraph{Pos: p()}
	quoted, inlineCode := &Text{Pos: p(), Value: "quoted"}, &Code{Pos: p(), Text: "x"}
	lineBreak := &LineBreak{Pos: p()}
	term := &IndexTerm{Pos: p()}
	term.Children = []Node{&Text{Pos: p(), Value: "term"}}
	bqPara.Children = []Node{quoted, inlineCode, lineBreak, term}
	bq.Children = []Node{bqPara}

	doc.Children = []Node{h, para, list, md, fig, tbl, div, dir, code, raw, bq}
	return doc
}

// treeSize is the number of nodes in sampleTree.
const treeSize = 51

// visit walks root and records the type and line of every visited node.
func visit(root Node, stop func(Node) bool) (types []string, lines []int) {
	Walk(root, func(n Node) bool {
		types = append(types, fmt.Sprintf("%T", n))
		lines = append(lines, n.Position().Line)
		return stop == nil || !stop(n)
	})
	return types, lines
}

// Acceptance: trees can be built and walked in tests.
func TestWalk(t *testing.T) {
	cases := []struct {
		name string
		root func() Node
		// stop says for which node the visitor returns false (skip children).
		stop      func(Node) bool
		wantLines []int
		wantFirst string
	}{
		{
			name:      "pre-order visits every node once",
			root:      func() Node { return sampleTree() },
			wantLines: seq(1, treeSize),
			wantFirst: "*ir.Document",
		},
		{
			name: "false skips children but not siblings",
			root: func() Node { return sampleTree() },
			// The first paragraph is line 4; its subtree ends at line 16.
			stop: func(n Node) bool {
				_, ok := n.(*Paragraph)
				return ok && n.Position().Line == 4
			},
			wantLines: append(seq(1, 4), seq(17, treeSize)...),
			wantFirst: "*ir.Document",
		},
		{
			name:      "figure without caption",
			root:      func() Node { return &Figure{Pos: at("a.md", 1, 1)} },
			wantLines: []int{1},
			wantFirst: "*ir.Figure",
		},
		{
			name:      "table without caption",
			root:      func() Node { return &Table{Pos: at("a.md", 1, 1)} },
			wantLines: []int{1},
			wantFirst: "*ir.Table",
		},
		{
			name: "table: header, rows, then caption",
			root: func() Node {
				row := func(line int) *TableRow {
					return &TableRow{Pos: at("a.md", line, 1), Cells: []*TableCell{
						{Pos: at("a.md", line+1, 1)}, {Pos: at("a.md", line+2, 1)}}}
				}
				return &Table{Pos: at("a.md", 1, 1), Header: row(2),
					Rows:    []*TableRow{row(5), row(8)},
					Caption: &Caption{Pos: at("a.md", 11, 1)}}
			},
			wantLines: seq(1, 11),
			wantFirst: "*ir.Table",
		},
		{
			name: "table without header",
			root: func() Node {
				return &Table{Pos: at("a.md", 1, 1), Rows: []*TableRow{{Pos: at("a.md", 2, 1)}}}
			},
			wantLines: []int{1, 2},
			wantFirst: "*ir.Table",
		},
		{
			name: "false on a row skips its cells only",
			root: func() Node {
				return &Table{Pos: at("a.md", 1, 1),
					Header:  &TableRow{Pos: at("a.md", 2, 1), Cells: []*TableCell{{Pos: at("a.md", 3, 1)}}},
					Caption: &Caption{Pos: at("a.md", 4, 1)}}
			},
			stop:      func(n Node) bool { _, ok := n.(*TableRow); return ok },
			wantLines: []int{1, 2, 4},
			wantFirst: "*ir.Table",
		},
		{
			name:      "leaf root",
			root:      func() Node { return &Text{Pos: at("a.md", 1, 1), Value: "x"} },
			wantLines: []int{1},
			wantFirst: "*ir.Text",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			types, lines := visit(tc.root(), tc.stop)
			if !reflect.DeepEqual(lines, tc.wantLines) {
				t.Fatalf("visited lines %v, want %v\nvisited types: %v", lines, tc.wantLines, types)
			}
			if types[0] != tc.wantFirst {
				t.Fatalf("first visit %s, want %s", types[0], tc.wantFirst)
			}
		})
	}
}

// Every node type is reached by the walker when it occurs in a tree.
func TestWalkReachesEveryType(t *testing.T) {
	seen := map[string]bool{}
	Walk(sampleTree(), func(n Node) bool {
		seen[fmt.Sprintf("%T", n)] = true
		return true
	})
	for _, tc := range allNodes() {
		typ := fmt.Sprintf("%T", tc.node)
		if !seen[typ] {
			t.Errorf("walker never visited a %s", typ)
		}
	}
}

// Walking does not change the tree (INV-ARCH-2: no stage mutates its input).
func TestWalkDoesNotMutate(t *testing.T) {
	a, b := sampleTree(), sampleTree()
	Walk(a, func(Node) bool { return true })
	if !reflect.DeepEqual(a, b) {
		t.Fatal("tree changed after Walk")
	}
}

// seq returns from, from+1, ..., to.
func seq(from, to int) []int {
	out := make([]int, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, i)
	}
	return out
}

// A typed nil pointer of any node type is ignored like a nil node: the
// visitor is never called with it. Covers every type in allNodes, so a new
// node type must also be known to the walker's nil check.
func TestWalkIgnoresTypedNil(t *testing.T) {
	for _, tc := range allNodes() {
		t.Run(tc.name, func(t *testing.T) {
			typedNil := reflect.Zero(reflect.TypeOf(tc.node)).Interface().(Node)
			called := false
			Walk(typedNil, func(Node) bool { called = true; return true })
			if called {
				t.Errorf("Walk visited a typed nil %T", typedNil)
			}
		})
	}
}
