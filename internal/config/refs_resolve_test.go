package config

import (
	"reflect"
	"testing"
)

// Resolved has the formats parsed, with literal text and tokens in order.
func TestRefsParsed(t *testing.T) {
	refs := mustResolve(t, Layer{}, Layer{Layout: loadLayoutSource(t, "refs: { table: \"№ {number} ({name})\" }\n")}).Refs
	nameNumber := RefFormat{{Token: "name"}, {Literal: " "}, {Token: "number"}}
	want := map[string]RefFormat{
		"heading": nameNumber, "appendix": nameNumber, "figure": nameNumber, "scheme": nameNumber,
		"equation": {{Token: "number"}},
		"table":    {{Literal: "№ "}, {Token: "number"}, {Literal: " ("}, {Token: "name"}, {Literal: ")"}},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Errorf("Refs = %v, want %v", refs, want)
	}
}

// A layer built in Go is checked too; its errors have no position (doc 04).
func TestRefsErrorWithoutPosition(t *testing.T) {
	_, err := Resolve(Layer{}, Layer{Layout: &Layout{Refs: &Refs{Figure: ptr("{name}")}}})
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
	}
	wantAt(t, list[0], "layout.yml", 0, 0, codePattern)
	wantMentions(t, list[0], "refs.figure", "{number}")
}
