package ir

import (
	"fmt"
	"reflect"
	"testing"
)

// Tests for task 032: the node of an index term (doc 03, Index terms).

// The walker visits a term and its content, and ignores a typed nil.
func TestWalkIndexTerm(t *testing.T) {
	term := &IndexTerm{Pos: at("a.md", 2, 1), Children: []Node{
		&Text{Pos: at("a.md", 3, 1), Value: "a"},
		&Emphasis{Pos: at("a.md", 4, 1), Children: []Node{&Text{Pos: at("a.md", 5, 1), Value: "b"}}},
	}}
	doc := &Paragraph{Pos: at("a.md", 1, 1), Children: []Node{term, &Text{Pos: at("a.md", 6, 1)}}}

	types, lines := visit(doc, nil)
	if !reflect.DeepEqual(lines, seq(1, 6)) {
		t.Errorf("visited lines %v, want %v (%v)", lines, seq(1, 6), types)
	}
	_, lines = visit(doc, func(n Node) bool { _, ok := n.(*IndexTerm); return ok })
	if want := []int{1, 2, 6}; !reflect.DeepEqual(lines, want) {
		t.Errorf("without the content of the term: visited lines %v, want %v", lines, want)
	}

	Walk((*IndexTerm)(nil), func(n Node) bool {
		t.Errorf("Walk visited a typed nil %s", fmt.Sprintf("%T", n))
		return false
	})
}
