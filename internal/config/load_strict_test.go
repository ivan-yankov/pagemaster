package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A config file holds exactly one YAML document. A second document (a second
// "---") is rejected with E-CFG-SYNTAX at the line of that marker, instead of
// being silently ignored.
func TestSingleDocumentOnly(t *testing.T) {
	tests := []struct {
		name string
		kind string
		file string
		line int // line of the second "---"
	}{
		{"pgm.yml", "pgm", "pgm-two-documents.yml", 2},
		{"layout.yml", "layout", "layout-two-documents.yml", 2},
		{"styles.yml", "styles", "styles-two-documents.yml", 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := fixture("invalid", tc.file)
			list := errorList(t, loadAny(t, tc.kind, path))
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(list), list)
			}
			e := list[0]
			if e.Code != CodeSyntax {
				t.Errorf("code = %q, want %q", e.Code, CodeSyntax)
			}
			if !strings.Contains(e.Message, "only one YAML document is allowed") {
				t.Errorf("message = %q, want it to contain %q", e.Message, "only one YAML document is allowed")
			}
			if e.File != path || e.Line != tc.line {
				t.Errorf("position = %s:%d, want %s:%d", e.File, e.Line, path, tc.line)
			}
			if e.Hint == "" {
				t.Error("hint is empty; every user-facing error carries a fix hint (doc 01)")
			}
		})
	}
}

// A leading "---" before the only document is a normal single-document file.
func TestExplicitDocumentStartIsValid(t *testing.T) {
	got, err := LoadPGM(fixture("valid", "pgm-explicit-document-start.yml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title == nil || *got.Title != "Example" {
		t.Errorf("Title = %v, want \"Example\"", got.Title)
	}
}

// An unquoted hex colour in block style (`color: #ff0000`) is a YAML comment,
// so the value reads as null. It is rejected with E-CFG-COLOR at that line and
// a hint that shows the quoted value.
func TestUnquotedColorIsError(t *testing.T) {
	path := fixture("invalid", "styles-unquoted-color.yml")
	_, err := LoadStyles(path)
	list := errorList(t, err)

	want := []struct {
		line  int
		key   string
		value string
	}{
		{4, "color", "#ff0000"},
		{5, "background", "#00ff00cc"},
	}
	if len(list) != len(want) {
		t.Fatalf("got %d errors, want %d: %v", len(list), len(want), list)
	}
	for i, w := range want {
		t.Run(w.key, func(t *testing.T) {
			e := list[i]
			if e.Code != CodeColor {
				t.Errorf("code = %q, want %q", e.Code, CodeColor)
			}
			if e.File != path || e.Line != w.line {
				t.Errorf("position = %s:%d, want %s:%d", e.File, e.Line, path, w.line)
			}
			if !strings.Contains(e.Message, w.key) {
				t.Errorf("message %q does not name key %q", e.Message, w.key)
			}
			quoted := `"` + w.value + `"`
			if !strings.Contains(strings.ToLower(e.Hint), "quote") || !strings.Contains(e.Hint, quoted) {
				t.Errorf("hint = %q, want it to tell the user to quote the value as %s", e.Hint, quoted)
			}
		})
	}
}

// Intentional nulls stay valid: `null`, `~`, an empty value, flow-style null,
// and `null` followed by a comment that contains "#".
func TestNullColorsAreValid(t *testing.T) {
	got, err := LoadStyles(fixture("valid", "styles-null-colors.yml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, name := range []string{"body", "h1", "h2"} {
		s := got.Styles[name]
		if s == nil || s.Font == nil {
			t.Errorf("style %s: font not loaded: %s", name, dump(s))
			continue
		}
		if s.Font.Color != nil || s.Font.Background != nil {
			t.Errorf("style %s: Color = %v, Background = %v, want both nil", name, s.Font.Color, s.Font.Background)
		}
	}
}

// E-CFG-SYNTAX: a file that is not valid YAML. The parser gives a line only.
func TestSyntaxError(t *testing.T) {
	path := fixture("invalid", "pgm-syntax.yml")
	list := errorList(t, loadAny(t, "pgm", path))
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1: %v", len(list), list)
	}
	e := list[0]
	if e.Code != CodeSyntax {
		t.Errorf("code = %q, want %q", e.Code, CodeSyntax)
	}
	if e.File != path || e.Line != 3 {
		t.Errorf("position = %s:%d, want %s:3", e.File, e.Line, path)
	}
	if e.Hint == "" {
		t.Error("hint is empty")
	}
}

// E-CFG-READ: the file cannot be read (missing, or a directory). No position.
func TestReadError(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		path string
	}{
		{"missing file", filepath.Join(dir, "no-such-file.yml")},
		{"directory", dir},
	}
	for _, tc := range tests {
		for _, kind := range []string{"pgm", "layout", "styles"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				list := errorList(t, loadAny(t, kind, tc.path))
				if len(list) != 1 {
					t.Fatalf("got %d errors, want 1: %v", len(list), list)
				}
				e := list[0]
				if e.Code != CodeRead {
					t.Errorf("code = %q, want %q", e.Code, CodeRead)
				}
				if e.File != tc.path || e.Line != 0 || e.Col != 0 {
					t.Errorf("position = %s:%d:%d, want %s with no line/col", e.File, e.Line, e.Col, tc.path)
				}
				if s := e.Error(); !strings.HasPrefix(s, tc.path+": "+CodeRead) {
					t.Errorf("Error() = %q, want prefix %q", s, tc.path+": "+CodeRead)
				}
				if e.Hint == "" {
					t.Error("hint is empty")
				}
			})
		}
	}
	// Guard: the directory case really is a directory.
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("temp dir %q is not a directory: %v", dir, err)
	}
}

// E-CFG-DUPLICATE-KEY: the same key twice in one mapping, at the position of
// the second occurrence. Covers struct keys, free style names and flow style.
func TestDuplicateKey(t *testing.T) {
	type pos struct{ line, col int }
	tests := []struct {
		name string
		kind string
		file string
		want []pos
	}{
		{"pgm root", "pgm", "pgm-duplicate-key.yml", []pos{{2, 1}}},
		{"layout flow mapping", "layout", "layout-duplicate-key.yml", []pos{{1, 23}}},
		{"styles property and style name", "styles", "styles-duplicate-key.yml", []pos{{4, 5}, {5, 3}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := fixture("invalid", tc.file)
			list := errorList(t, loadAny(t, tc.kind, path))
			if len(list) != len(tc.want) {
				t.Errorf("got %d errors, want %d: %v", len(list), len(tc.want), list)
			}
			for _, w := range tc.want {
				e := findAt(list, w.line, w.col)
				if e == nil {
					t.Errorf("no error at %d:%d; got %v", w.line, w.col, list)
					continue
				}
				if e.Code != CodeDuplicateKey {
					t.Errorf("%d:%d code = %q, want %q", w.line, w.col, e.Code, CodeDuplicateKey)
				}
				if e.File != path {
					t.Errorf("%d:%d File = %q, want %q", w.line, w.col, e.File, path)
				}
				if e.Hint == "" {
					t.Errorf("%d:%d hint is empty", w.line, w.col)
				}
			}
		})
	}
}

// text.hyphenation is a boolean. false loads; true is E-CFG-VALUE (not in
// version 1) at the value; a string such as `off` is E-CFG-TYPE.
func TestHyphenation(t *testing.T) {
	t.Run("false loads", func(t *testing.T) {
		got, err := LoadPGM(fixture("valid", "pgm-hyphenation-false.yml"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Text == nil {
			t.Fatal("Text is nil")
		}
		// Type assertion through any so this compiles while the field type changes.
		b, ok := any(got.Text.Hyphenation).(*bool)
		if !ok {
			t.Fatalf("Text.Hyphenation has type %T, want *bool", got.Text.Hyphenation)
		}
		if b == nil || *b {
			t.Errorf("Text.Hyphenation = %v, want false", b)
		}
	})

	tests := []struct {
		name      string
		file      string
		code      string
		message   string
		line, col int
	}{
		{"true is not available", "pgm-hyphenation-true.yml", "E-CFG-VALUE", "hyphenation is not available in version 1", 2, 16},
		{"off is a string", "pgm-hyphenation-off.yml", CodeType, "hyphenation", 2, 16},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := fixture("invalid", tc.file)
			list := errorList(t, loadAny(t, "pgm", path))
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(list), list)
			}
			e := list[0]
			if e.Code != tc.code {
				t.Errorf("code = %q, want %q", e.Code, tc.code)
			}
			if !strings.Contains(e.Message, tc.message) {
				t.Errorf("message = %q, want it to contain %q", e.Message, tc.message)
			}
			if e.File != path || e.Line != tc.line || e.Col != tc.col {
				t.Errorf("position = %s:%d:%d, want %s:%d:%d", e.File, e.Line, e.Col, path, tc.line, tc.col)
			}
			if e.Hint == "" {
				t.Error("hint is empty")
			}
		})
	}
}
