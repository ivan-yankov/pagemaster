package config

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Acceptance: valid fixtures load into the typed structs.
// Unset keys stay nil: defaults and merging belong to config.Resolve (task 007).
func TestLoadValidFixtures(t *testing.T) {
	pt := func(v float64) *Length { return &Length{Value: v, Unit: UnitPt} }

	tests := []struct {
		name string
		load func(path string) (any, error)
		file string
		want any
	}{
		{
			name: "pgm.yml",
			load: func(p string) (any, error) { return LoadPGM(p) },
			file: "pgm.yml",
			want: &PGM{
				Title:             ptr("Example"),
				Language:          ptr("bg"),
				Template:          ptr("article"),
				Content:           []string{"chapters/01.md", "chapters/02.md"},
				Bibliography:      ptr("refs.bib"),
				BibliographyStyle: ptr("iso-690-numeric"),
				Output:            &Output{File: ptr("example.pdf"), PDFStandard: nil},
				Text:              &Text{SmartQuotes: ptr(false), EdgeProbeExtra: ptr("")},
				Fonts:             &Fonts{Paths: []string{"fonts"}, IgnoreSystem: ptr(false)},
			},
		},
		{
			name: "layout.yml",
			// Only the keys of the file are compared: Layout may also carry key
			// positions (tasks 027 and 058).
			load: func(p string) (any, error) {
				l, err := LoadLayout(p)
				if err != nil {
					return nil, err
				}
				return &Layout{Page: l.Page, Margins: l.Margins, Layout: l.Layout, Numbering: l.Numbering, Refs: l.Refs}, nil
			},
			file: "layout.yml",
			want: &Layout{
				Page: &Page{
					Width:  &Length{Value: 210, Unit: UnitMM},
					Height: &Length{Value: 297, Unit: UnitMM},
				},
				Margins: &Margins{
					Top:    &Length{Value: 2, Unit: UnitCM},
					Bottom: &Length{Value: 2, Unit: UnitCM},
					Left:   &Length{Value: 1, Unit: UnitIn},
					Right:  &Length{Value: 25, Unit: UnitMM},
				},
			},
		},
		{
			name: "styles.yml",
			// Only the style map is compared: it is the whole schema of the
			// file, and Styles may also carry key positions (task 043).
			load: func(p string) (any, error) {
				s, err := LoadStyles(p)
				if err != nil {
					return nil, err
				}
				return s.Styles, nil
			},
			file: "styles.yml",
			want: map[string]*Style{
				"body": {
					Kind: ptr("paragraph"),
					Font: &Font{
						Family:     ptr("Noto Serif"),
						Size:       pt(11),
						Color:      &Color{R: 0, G: 0, B: 0, A: 255},
						Background: nil,
					},
					Bold:      ptr(false),
					Italic:    ptr(false),
					Underline: ptr(false),
					Align:     ptr("justify"),
					Spacing: &Spacing{
						BeforeSame:  pt(0),
						BeforeOther: pt(0),
						AfterSame:   pt(6),
						AfterOther:  pt(6),
					},
					LineGap:      &Length{Value: 0.19, Unit: UnitEm},
					TabSize:      &Length{Value: 1.5, Unit: UnitEm},
					KeepWithNext: ptr(false),
					KeepTogether: ptr(false),
				},
				"h1": {
					BasedOn:      ptr("body"),
					Font:         &Font{Size: pt(16)},
					Bold:         ptr(true),
					Align:        ptr("left"),
					KeepWithNext: ptr(true),
					Spacing:      &Spacing{BeforeOther: pt(18), AfterOther: pt(8)},
				},
				"code": {
					Kind:    ptr("box"),
					BasedOn: ptr("body"),
					Padding: pt(2),
				},
				"titlepage": {
					Kind:    ptr("box"),
					BasedOn: ptr("body"),
					Valign:  ptr("center"),
					Border:  &Border{Width: pt(0)},
					Padding: pt(0),
				},
				// User-defined style names are allowed (doc 04, built-in style names).
				"my_callout": {
					Kind:    ptr("box"),
					BasedOn: ptr("body"),
					Font: &Font{
						Color:      &Color{R: 0x33, G: 0x66, B: 0x99, A: 0xcc},
						Background: &Color{R: 0xff, G: 0xee, B: 0xdd, A: 0xff},
					},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.load(fixture("valid", tc.file))
			if err != nil {
				t.Fatalf("load %s: unexpected error: %v", tc.file, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("load %s:\n got  %s\n want %s", tc.file, dump(got), dump(tc.want))
			}
		})
	}
}

// dump prints nested pointers readably for failure messages.
func dump(v any) string {
	return strings.ReplaceAll(fmt.Sprintf("%+v", deref(reflect.ValueOf(v))), "\n", " ")
}

func deref(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if v.IsNil() {
			return "<nil>"
		}
		return deref(v.Elem())
	case reflect.Struct:
		var b strings.Builder
		b.WriteString("{")
		for i := 0; i < v.NumField(); i++ {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			fmt.Fprintf(&b, "%s:%v ", v.Type().Field(i).Name, deref(v.Field(i)))
		}
		b.WriteString("}")
		return b.String()
	case reflect.Map:
		var b strings.Builder
		b.WriteString("map[")
		for _, k := range v.MapKeys() {
			fmt.Fprintf(&b, "%v:%v ", k, deref(v.MapIndex(k)))
		}
		b.WriteString("]")
		return b.String()
	}
	if v.IsValid() && v.CanInterface() {
		return v.Interface()
	}
	return "<invalid>"
}

// TestINV_CFG_1 covers INV-CFG-1 and the acceptance item "unknown key is an
// error with file:line:col, code E-CFG-UNKNOWN-KEY and a did-you-mean hint".
// Keys are checked at the root and at nested levels of all three files.
func TestINV_CFG_1(t *testing.T) {
	type want struct {
		line, col int
		key       string // the unknown key, expected in the message
		suggest   string // the key the hint must suggest
	}
	tests := []struct {
		name string
		kind string
		file string
		want []want
	}{
		{
			name: "pgm root and nested",
			kind: "pgm",
			file: "pgm-unknown-key.yml",
			want: []want{
				{2, 1, "titel", "title"},
				{5, 3, "pdf_standart", "pdf_standard"},
			},
		},
		{
			name: "layout root",
			kind: "layout",
			file: "layout-unknown-key.yml",
			want: []want{
				{2, 1, "margin", "margins"},
			},
		},
		{
			name: "styles inside a style, its font and its spacing",
			kind: "styles",
			file: "styles-unknown-key.yml",
			want: []want{
				{3, 35, "sise", "size"},
				{4, 5, "bolt", "bold"},
				{5, 34, "after_sam", "after_same"},
			},
		},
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
					t.Errorf("no error at %d:%d for key %q; got %v", w.line, w.col, w.key, list)
					continue
				}
				if e.Code != "E-CFG-UNKNOWN-KEY" {
					t.Errorf("%d:%d code = %q, want E-CFG-UNKNOWN-KEY", w.line, w.col, e.Code)
				}
				if e.File != path {
					t.Errorf("%d:%d File = %q, want %q", w.line, w.col, e.File, path)
				}
				if !strings.Contains(e.Message, w.key) {
					t.Errorf("%d:%d message %q does not name key %q", w.line, w.col, e.Message, w.key)
				}
				hint := strings.ToLower(e.Hint)
				if !strings.Contains(hint, "did you mean") || !strings.Contains(e.Hint, `"`+w.suggest+`"`) {
					t.Errorf("%d:%d hint = %q, want did-you-mean %q", w.line, w.col, e.Hint, w.suggest)
				}
				prefix := fmt.Sprintf("%s:%d:%d", path, w.line, w.col)
				if s := e.Error(); !strings.HasPrefix(s, prefix) || !strings.Contains(s, "E-CFG-UNKNOWN-KEY") {
					t.Errorf("Error() = %q, want prefix %q and the code", s, prefix)
				}
			}
		})
	}
}

// Acceptance: bad type, bad unit and bad colour give distinct error codes.
// The position is the position of the offending value.
func TestErrorCodesDistinct(t *testing.T) {
	tests := []struct {
		name      string
		kind      string
		file      string
		code      string
		line, col int
	}{
		{"string for bool", "styles", "styles-bad-type.yml", "E-CFG-TYPE", 3, 11},
		{"non-string edge_probe_extra", "pgm", "pgm-bad-type.yml", "E-CFG-TYPE", 3, 21},
		{"bad unit in style", "styles", "styles-bad-unit.yml", "E-CFG-UNIT", 3, 19},
		{"bad unit in layout", "layout", "layout-bad-unit.yml", "E-CFG-UNIT", 1, 17},
		{"bad colour", "styles", "styles-bad-color.yml", "E-CFG-COLOR", 3, 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := fixture("invalid", tc.file)
			list := errorList(t, loadAny(t, tc.kind, path))
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(list), list)
			}
			e := list[0]
			if e.Code != tc.code {
				t.Errorf("code = %q, want %q", e.Code, tc.code)
			}
			if e.File != path || e.Line != tc.line || e.Col != tc.col {
				t.Errorf("position = %s:%d:%d, want %s:%d:%d", e.File, e.Line, e.Col, path, tc.line, tc.col)
			}
			if e.Message == "" {
				t.Error("message is empty")
			}
			if e.Hint == "" {
				t.Error("hint is empty; every user-facing error carries a fix hint (doc 01)")
			}
		})
	}
}

// Acceptance: all errors of one file are reported together, ordered by
// position, instead of stopping at the first one.
func TestErrorsCollected(t *testing.T) {
	path := fixture("invalid", "styles-many-errors.yml")
	_, err := LoadStyles(path)
	list := errorList(t, err)

	want := []struct {
		line, col int
		code      string
	}{
		{3, 19, "E-CFG-UNIT"},
		{3, 32, "E-CFG-COLOR"},
		{4, 13, "E-CFG-TYPE"},
		{5, 5, "E-CFG-UNKNOWN-KEY"},
		{6, 15, "E-CFG-UNIT"},
	}
	if len(list) != len(want) {
		t.Fatalf("got %d errors, want %d: %v", len(list), len(want), list)
	}
	for i, w := range want {
		e := list[i]
		if e.Line != w.line || e.Col != w.col || e.Code != w.code {
			t.Errorf("error %d = %d:%d %s, want %d:%d %s", i, e.Line, e.Col, e.Code, w.line, w.col, w.code)
		}
		if e.File != path {
			t.Errorf("error %d File = %q, want %q", i, e.File, path)
		}
	}
	// The combined message lists every error, one per line.
	s := err.Error()
	for _, w := range want {
		if p := fmt.Sprintf("%s:%d:%d", path, w.line, w.col); !strings.Contains(s, p) {
			t.Errorf("combined Error() lacks %q:\n%s", p, s)
		}
	}
}
