package config

import (
	"strings"
	"testing"
)

// Tests for task 026: the reference formats `refs` of layout.yml (doc 05) and
// their errors at the positions of doc 04.

// defaultRefs are the formats of doc 05, by dotted key.
var defaultRefs = map[string]any{
	"refs.heading":  "{name} {number}",
	"refs.appendix": "{name} {number}",
	"refs.equation": "{number}",
	"refs.figure":   "{name} {number}",
	"refs.table":    "{name} {number}",
	"refs.scheme":   "{name} {number}",
}

// The base template sets every kind; a project replaces single ones.
func TestRefsDefaults(t *testing.T) {
	resolve := func(project string) *Layout {
		return mustResolve(t, Layer{}, Layer{Layout: loadLayoutSource(t, project)}).Layout
	}
	wantLayoutValues(t, resolve("{}\n"), defaultRefs)

	changed := map[string]any{}
	for key, format := range defaultRefs {
		changed[key] = format
	}
	changed["refs.equation"] = "№ {number} – {name}"
	changed["refs.table"] = "*{number}*"
	wantLayoutValues(t, resolve("refs: { equation: \"№ {number} – {name}\", table: \"*{number}*\", figure: null }\n"), changed)
}

// A bad format is one error at the start of its value. The message names the
// key, the format and the character of the first problem, if there is one.
func TestRefsFormatErrors(t *testing.T) {
	for _, bad := range []struct {
		name, format string
		char         int // 0: none, for a missing {number}
	}{
		{"unknown token", "{number} {x}", 10},
		{"unknown token and no number", "{name} {x}", 8},
		{"token of a pattern", "{n}", 1},
		{"upper-case token", "{Number}", 1},
		{"space in token", "{ number }", 1},
		{"number with a style", "№ {number:roman}", 3},
		{"name with a style", "{name:roman} {number}", 1},
		{"unclosed brace", "{number} {name", 10},
		{"lone close brace", "{number}}", 9},
		{"no number", "{name}", 0},
		{"empty", "", 0},
		{"number without braces", "number", 0},
	} {
		t.Run(bad.name, func(t *testing.T) {
			for kind := range defaultRefs {
				kind = strings.TrimPrefix(kind, "refs.")
				e := onlyLayoutError(t, "refs:\n  "+kind+": \""+bad.format+"\"\n", 2, 5+len(kind), codePattern)
				wantMentions(t, e, "refs."+kind, bad.format)
				wantCharacter(t, e, bad.char)
				if bad.char == 0 {
					wantMentions(t, e, "{number}")
				}
			}
		})
	}
	t.Run("several, in order of position", func(t *testing.T) {
		path := writeLayout(t, "refs:\n  scheme: \"{x}\"\n  sec: \"{number}\"\n  heading: \"{name}\"\n")
		_, err := LoadLayout(path)
		list := errorList(t, err)
		if len(list) != 3 {
			t.Fatalf("got %d errors, want 3:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 2, 11, codePattern)
		wantAt(t, list[1], path, 3, 3, CodeUnknownKey)
		wantAt(t, list[2], path, 4, 12, codePattern)
	})
}

// Only the six kinds of doc 05 are keys, not the kinds of labels.
func TestRefsKeysAndTypes(t *testing.T) {
	for _, tc := range []struct{ key, suggest string }{
		{"sec", ""}, {"eq", ""}, {"citation", ""}, {"equatoin", "equation"}, {"apendix", "appendix"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			e := onlyLayoutError(t, "refs:\n  "+tc.key+": \"{number}\"\n", 2, 3, CodeUnknownKey)
			wantMentions(t, e, tc.key)
			if tc.suggest != "" && !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
	t.Run("types", func(t *testing.T) {
		wantMentions(t, onlyLayoutError(t, "refs: \"{number}\"\n", 1, 7, CodeType), "refs")
		// Without quotes this is a YAML mapping.
		wantMentions(t, onlyLayoutError(t, "refs:\n  table: {number}\n", 2, 10, CodeType), "refs.table")
	})
}

// A caption stays on the page of the table below it (doc 05, Captions).
func TestCaptionKeepsWithNext(t *testing.T) {
	caption := mustResolve(t, Layer{}, Layer{}).Styles["caption"]
	if !*caption.KeepWithNext {
		t.Error("caption.keep_with_next is false in the base style, want true")
	}
}
