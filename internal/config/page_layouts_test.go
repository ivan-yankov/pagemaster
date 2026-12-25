package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Tests for task 048, configuration part: layout.columns and
// layout.page_layouts (doc 06, Page layouts; doc 04, Files, Config validation
// checklist and Positions of page layout errors).

// inPt returns a length as Resolve stores it (INV-CFG-3).
func inPt(value float64, unit Unit) Length { return toPt(Length{Value: value, Unit: unit}, 0) }

// TestINV_PAGE_7_Config covers the configuration side of INV-PAGE-7: more than
// one column is allowed for the whole document and for a page layout, and the
// values are in the resolved configuration.
func TestINV_PAGE_7_Config(t *testing.T) {
	const src = "layout: { columns: 2, page_layouts: { wide: { columns: 3 } } }"
	want := map[string]any{"layout.columns": 2, "layout.page_layouts.wide.columns": 3}
	t.Run("loaded", func(t *testing.T) { wantLayoutValues(t, loadLayoutSource(t, src), want) })
	t.Run("resolved", func(t *testing.T) { wantLayoutValues(t, resolveLayouts(t, "", src).Layout, want) })
}

// Acceptance: columns is 1 without a project layout.yml, and base defines no
// page layouts.
func TestColumnsDefault(t *testing.T) {
	for _, tc := range []struct{ name, project string }{
		{"no layout.yml", ""},
		{"null is unset", "layout: { columns: null, page_layouts: ~ }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := resolveLayouts(t, "", tc.project).Layout
			wantLayoutValues(t, l, map[string]any{"layout.columns": 1})
			if n := pageLayoutCount(t, l); n != 0 {
				t.Errorf("got %d page layouts, want none", n)
			}
		})
	}
}

// pageLayoutCount returns the number of entries of layout.page_layouts.
func pageLayoutCount(t *testing.T, l *Layout) int {
	t.Helper()
	if l.Layout == nil {
		return 0
	}
	f, ok := fieldByYAML(reflect.ValueOf(l.Layout).Elem(), "page_layouts")
	if !ok {
		t.Fatal(`key "page_layouts" is not in the schema`)
	}
	return f.Len()
}

// Acceptance: page_layouts merges by name and by key across the layers, and
// the values that no layer sets for an entry come from the document's own
// layout, after the merge.
func TestPageLayoutsMergeAndFallback(t *testing.T) {
	const e = "layout.page_layouts."
	for _, tc := range []struct {
		name, template, project string
		want                    map[string]any
	}{
		{"by name", "layout: { page_layouts: { a: { columns: 2 } } }", "layout: { page_layouts: { b: { columns: 3 } } }",
			map[string]any{e + "a.columns": 2, e + "b.columns": 3}},
		{"by key", "layout: { page_layouts: { a: { columns: 2, page: { width: 100mm } } } }",
			"layout: { page_layouts: { a: { page: { height: 50mm } } } }",
			map[string]any{e + "a.columns": 2, e + "a.page.width": inPt(100, UnitMM), e + "a.page.height": inPt(50, UnitMM)}},
		{"project over template", "layout: { columns: 4, page_layouts: { a: { columns: 2 } } }",
			"layout: { columns: 5, page_layouts: { a: { columns: 3 } } }",
			map[string]any{"layout.columns": 5, e + "a.columns": 3}},
		{"template over base", "layout: { columns: 4 }", "", map[string]any{"layout.columns": 4}},

		{"entry without values", "", "layout: { page_layouts: { a: {} } }", map[string]any{
			e + "a.columns": 1, e + "a.page.width": inPt(210, UnitMM), e + "a.page.height": inPt(297, UnitMM),
			e + "a.margins.top": inPt(25, UnitMM), e + "a.margins.bottom": inPt(25, UnitMM),
			e + "a.margins.left": inPt(25, UnitMM), e + "a.margins.right": inPt(25, UnitMM)}},
		{"single width", "", "layout: { page_layouts: { a: { page: { width: 297mm } } } }", map[string]any{
			e + "a.page.width": inPt(297, UnitMM), e + "a.page.height": inPt(297, UnitMM)}},
		{"single top", "", "{ margins: { left: 30mm }, layout: { page_layouts: { a: { margins: { top: 10mm } } } } }",
			map[string]any{e + "a.margins.top": inPt(10, UnitMM), e + "a.margins.bottom": inPt(25, UnitMM),
				e + "a.margins.left": inPt(30, UnitMM), e + "a.margins.right": inPt(25, UnitMM)}},
		{"columns of the document", "", "layout: { columns: 2, page_layouts: { a: { page: { width: 297mm } } } }",
			map[string]any{e + "a.columns": 2}},
		{"filled after the merge", "{ margins: { top: 11mm }, layout: { page_layouts: { a: { margins: { left: 5mm } } } } }",
			"{ page: { width: 200mm }, margins: { top: 12mm }, layout: { columns: 2 } }",
			map[string]any{e + "a.columns": 2, e + "a.page.width": inPt(200, UnitMM),
				e + "a.margins.top": inPt(12, UnitMM), e + "a.margins.left": inPt(5, UnitMM)}},
		{"entries do not change the document", "", "layout: { page_layouts: { a: { columns: 3, page: { width: 297mm }, margins: { top: 1mm } } } }",
			map[string]any{"layout.columns": 1, "page.width": inPt(210, UnitMM), "margins.top": inPt(25, UnitMM)}},
		// em in the layout is relative to the body font size, 11pt (doc 04).
		{"em", "", "{ margins: { left: 3em }, layout: { page_layouts: { a: { margins: { top: 2em } } } } }",
			map[string]any{e + "a.margins.top": Length{Value: 22, Unit: UnitPt}, e + "a.margins.left": Length{Value: 33, Unit: UnitPt}}},

		{"null entry declares", "", "layout:\n  columns: 2\n  page_layouts:\n    a:\n",
			map[string]any{e + "a.columns": 2, e + "a.page.width": inPt(210, UnitMM), e + "a.margins.top": inPt(25, UnitMM)}},
		{"null entry keeps the lower layer", "layout: { page_layouts: { a: { columns: 3, margins: { top: 10mm } } } }",
			"layout:\n  page_layouts:\n    a:\n",
			map[string]any{e + "a.columns": 3, e + "a.margins.top": inPt(10, UnitMM)}},
		{"null values in an entry", "layout: { page_layouts: { a: { columns: 3 } } }",
			"layout: { page_layouts: { a: { columns: null, page: null, margins: { top: ~ } } } }",
			map[string]any{e + "a.columns": 3, e + "a.margins.top": inPt(25, UnitMM)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, tc.template, tc.project).Layout, tc.want)
		})
	}
}

// Filling an entry must not change the input layers (INV-ARCH-2).
func TestPageLayoutsDoNotMutateLayers(t *testing.T) {
	project := loadLayoutSource(t, "layout: { columns: 2, page_layouts: { a: { margins: { top: 10mm } } } }")
	mustResolve(t, Layer{}, Layer{Layout: project})
	wantLayoutValues(t, project, map[string]any{
		"layout.page_layouts.a.columns":        nil,
		"layout.page_layouts.a.page":           nil,
		"layout.page_layouts.a.margins.top":    Length{Value: 10, Unit: UnitMM},
		"layout.page_layouts.a.margins.bottom": nil,
	})
}

// Acceptance: a wrong value of columns is a doc 04 error at the value, at both
// places.
func TestColumnsValues(t *testing.T) {
	for _, place := range []struct {
		key, before string
		line, col   int // of the value
	}{
		{"layout.columns", "layout:\n  columns: ", 2, 12},
		{"layout.page_layouts.wide.columns", "layout:\n  page_layouts:\n    wide:\n      columns: ", 4, 16},
	} {
		for code, values := range map[string][]string{
			CodeValue: {"0", "-1"},
			CodeType:  {"1.5", "two", `"2"`, "true", "[2]", "{ a: 1 }"},
		} {
			for _, value := range values {
				t.Run(place.key+" "+value, func(t *testing.T) {
					e := onlyLayoutError(t, place.before+value+"\n", place.line, place.col, code)
					wantMentions(t, e, place.key)
				})
			}
		}
		t.Run(place.key+" 1", func(t *testing.T) {
			wantLayoutValues(t, loadLayoutSource(t, place.before+"1\n"), map[string]any{place.key: 1})
		})
	}

	t.Run("all are reported", func(t *testing.T) {
		path := writeLayout(t, "layout:\n  columns: 0\n  page_layouts:\n    a: { columns: two }\n    b: { columns: -1 }\n")
		_, err := LoadLayout(path)
		list := errorList(t, err)
		if len(list) != 3 {
			t.Fatalf("got %d errors, want 3:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 2, 12, CodeValue)
		wantAt(t, list[1], path, 4, 19, CodeType)
		wantAt(t, list[2], path, 5, 19, CodeValue)
	})
}

// Acceptance: page and margins of an entry have the value checks of the
// top-level keys: the same value gives the same code at both places.
func TestPageLayoutLengths(t *testing.T) {
	for _, key := range []string{"page.width", "page.height", "margins.top", "margins.bottom", "margins.left", "margins.right"} {
		group, name, _ := strings.Cut(key, ".")
		top := group + ":\n  " + name + ": "
		entry := "layout:\n  page_layouts:\n    wide:\n      " + group + ":\n        " + name + ": "
		entryKey := "layout.page_layouts.wide." + key
		t.Run(key, func(t *testing.T) {
			wantLayoutValues(t, loadLayoutSource(t, entry+"12.5mm\n"), map[string]any{entryKey: Length{Value: 12.5, Unit: UnitMM}})
			for value, code := range map[string]string{"210": CodeUnit, "3px": CodeUnit, "wide": CodeUnit, "[1mm]": CodeType} {
				onlyLayoutError(t, top+value+"\n", 2, 5+len(name), code)
				wantMentions(t, onlyLayoutError(t, entry+value+"\n", 5, 11+len(name), code), entryKey)
			}
		})
	}

	for _, tc := range []struct {
		name, src string
		line, col int
		key       string
	}{
		{"page_layouts is not a mapping", "layout:\n  page_layouts: 3\n", 2, 17, "layout.page_layouts"},
		{"entry is not a mapping", "layout:\n  page_layouts:\n    wide: 3\n", 3, 11, "layout.page_layouts.wide"},
		{"page is neither a mapping nor a name", "layout:\n  page_layouts:\n    wide: { page: 3 }\n", 3, 19, "layout.page_layouts.wide.page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantMentions(t, onlyLayoutError(t, tc.src, tc.line, tc.col, CodeType), tc.key)
		})
	}
}

// TestINV_CFG_1_PageLayoutKeys covers INV-CFG-1 for the new keys: a misspelt
// key, or a key that an entry does not accept (doc 06), is E-CFG-UNKNOWN-KEY
// with a hint.
func TestINV_CFG_1_PageLayoutKeys(t *testing.T) {
	const entry = "layout:\n  page_layouts:\n    wide: { "
	for _, tc := range []struct {
		key, src  string
		line, col int
		suggest   string // "" = only a hint is required
	}{
		{"colums", "layout:\n  colums: 2\n", 2, 3, "columns"},
		{"page_layout", "layout:\n  page_layout: {}\n", 2, 3, "page_layouts"},
		{"colums", entry + "colums: 2 }\n", 3, 13, "columns"},
		{"margin", entry + "margin: {} }\n", 3, 13, "margins"},
		{"widht", entry + "page: { widht: 1mm } }\n", 3, 21, "width"},
		{"botom", entry + "margins: { botom: 1mm } }\n", 3, 24, "bottom"},
		// Keys of the document's own layout only.
		{"indent_step", entry + "indent_step: 1em }\n", 3, 13, ""},
		{"page_layouts", entry + "page_layouts: {} }\n", 3, 13, ""},
		{"size", entry + "size: a4 }\n", 3, 13, ""},
		{"orientation", entry + "orientation: landscape }\n", 3, 13, ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			e := onlyLayoutError(t, tc.src, tc.line, tc.col, CodeUnknownKey)
			wantMentions(t, e, tc.key)
			if tc.suggest != "" && !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
}

// Acceptance: an entry named default is E-CFG-VALUE at the key, whatever its
// value.
func TestPageLayoutNamedDefault(t *testing.T) {
	for _, value := range []string{"", " ~", " {}", " { columns: 2 }"} {
		t.Run("value"+value, func(t *testing.T) {
			e := onlyLayoutError(t, "layout:\n  page_layouts:\n    wide: {}\n    default:"+value+"\n", 4, 5, CodeValue)
			wantMentions(t, e, "default")
		})
	}
	t.Run("a style may have the name", func(t *testing.T) {
		if _, err := Resolve(Layer{}, Layer{Styles: loadStylesSource(t, "styles: { default: { based_on: body } }")}); err != nil {
			t.Error(err)
		}
	})
}

// Acceptance: a user style named columns loads and can be a parent (doc 04,
// Built-in style names). It has no special meaning in the configuration.
func TestStyleNamedColumns(t *testing.T) {
	r := mustResolve(t, Layer{}, Layer{Styles: loadStylesSource(t,
		"styles:\n  columns: { based_on: body, keep_together: true }\n  child: { based_on: columns }\n")})
	for _, name := range []string{"columns", "child"} {
		s := r.Styles[name]
		if s == nil || s.KeepTogether == nil || !*s.KeepTogether {
			t.Errorf("style %q = %+v, want keep_together: true", name, s)
		}
	}
}

// loadStylesSource loads a styles.yml with the content src, which must be valid.
func loadStylesSource(t *testing.T, src string) *Styles {
	t.Helper()
	path := filepath.Join(t.TempDir(), "styles.yml")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadStyles(path)
	if err != nil {
		t.Fatalf("LoadStyles: %v\n%s", err, src)
	}
	return s
}
