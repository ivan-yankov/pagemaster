package config

import (
	"strings"
	"testing"
)

// Tests for task 024, configuration part: layout.toc (doc 06, "TOC, lists of
// figures and tables"; doc 04, Config validation checklist).

var tocDefaults = map[string]any{"layout.toc.depth": 3, "layout.toc.leader": "dots"}

// Acceptance: layout.toc.depth defaults to 3 and leader to dots. A key that the
// project does not set keeps its default.
func TestTOCDefaultsAndMerge(t *testing.T) {
	for _, tc := range []struct {
		name, project string
		changed       map[string]any
	}{
		{"no layout.yml", "", nil},
		{"depth", "layout: { toc: { depth: 1 } }", map[string]any{"layout.toc.depth": 1}},
		{"leader", "layout: { toc: { leader: none } }", map[string]any{"layout.toc.leader": "none"}},
		{"null is unset", "layout: { toc: { depth: null, leader: ~ } }", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := map[string]any{"layout.scope_indent": true}
			for _, values := range []map[string]any{tocDefaults, tc.changed} {
				for key, v := range values {
					want[key] = v
				}
			}
			wantLayoutValues(t, resolveLayouts(t, "", tc.project).Layout, want)
		})
	}
}

// Acceptance: other valid values load; a depth outside 1 to 3 and an unknown
// leader are E-CFG-VALUE at the value, and a wrong type is E-CFG-TYPE.
func TestTOCValues(t *testing.T) {
	keys := []struct {
		key, name string
		col       int // of the value in the source below
		good      map[string]any
		bad       map[string][]string // values by code
	}{
		{"layout.toc.depth", "depth", 12, map[string]any{"1": 1, "2": 2, "3": 3}, map[string][]string{
			CodeValue: {"0", "4", "-1", "1000"},
			CodeType:  {`"3"`, "2.5", "true", "[3]", "{ a: 1 }", "dots"},
		}},
		{"layout.toc.leader", "leader", 13, map[string]any{"dots": "dots", "none": "none", `"none"`: "none"}, map[string][]string{
			CodeValue: {"line", "Dots", `""`, "'. '"},
			CodeType:  {"3", "false", "[dots]", "{ a: 1 }"},
		}},
	}
	for _, k := range keys {
		src := func(value string) string { return "layout:\n  toc:\n    " + k.name + ": " + value + "\n" }
		for value, want := range k.good {
			t.Run(k.name+" "+value, func(t *testing.T) {
				wantLayoutValues(t, loadLayoutSource(t, src(value)), map[string]any{k.key: want})
			})
		}
		for code, values := range k.bad {
			for _, value := range values {
				t.Run(k.name+" "+value, func(t *testing.T) {
					e := onlyLayoutError(t, src(value), 3, k.col, code)
					wantMentions(t, e, k.key)
					if code == CodeValue {
						wantMentions(t, e, strings.Trim(value, `"'`))
					}
				})
			}
		}
	}

	t.Run("toc is not a mapping", func(t *testing.T) {
		wantMentions(t, onlyLayoutError(t, "layout:\n  toc: 3\n", 2, 8, CodeType), "layout.toc")
	})
	t.Run("both keys are reported", func(t *testing.T) {
		path := writeLayout(t, "layout: { toc: { leader: x, depth: 9 } }\n")
		_, err := LoadLayout(path)
		list := errorList(t, err)
		if len(list) != 2 {
			t.Fatalf("got %d errors, want 2:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 1, 26, CodeValue)
		wantAt(t, list[1], path, 1, 36, CodeValue)
	})
	t.Run("misspelt key", func(t *testing.T) {
		e := onlyLayoutError(t, "layout:\n  toc: { depht: 2 }\n", 2, 10, CodeUnknownKey)
		if !strings.Contains(e.Hint, `did you mean "depth"`) {
			t.Errorf("hint = %q, want did-you-mean", e.Hint)
		}
	})
}
