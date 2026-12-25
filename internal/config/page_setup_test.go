package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for task 027, configuration part: named page sizes, layout.header,
// layout.footer and layout.page_numbering (doc 06, D-53; doc 04, Config validation
// checklist and Positions of page layout errors).

// The base template sets every key of the sketch in doc 06: only the footer has a
// text, the page number.
func TestPageSetupDefaults(t *testing.T) {
	defaults := map[string]any{
		"layout.header.left": "", "layout.header.center": "", "layout.header.right": "",
		"layout.header.style": "header", "layout.header.first_page": "none",
		"layout.footer.left": "", "layout.footer.center": "{page}", "layout.footer.right": "",
		"layout.footer.style": "footer", "layout.footer.first_page": "same",
		"layout.page_numbering.format": "arabic", "layout.page_numbering.start": 1,
		"page.width": inPt(210, UnitMM), "page.height": inPt(297, UnitMM),
	}
	for _, tc := range []struct{ name, project string }{
		{"no layout.yml", ""},
		{"null is unset", "{ page: ~, layout: { header: { style: null, first_page: ~ }, footer: ~, page_numbering: { format: ~, start: null } } }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, "", tc.project).Layout, defaults)
		})
	}
}

// The keys merge one by one across the layers, and an empty text removes that of
// a lower layer.
func TestPageSetupMerge(t *testing.T) {
	const template = `layout:
  header: { left: "{title}", center: "a", right: "{chapter}", style: footer, first_page: same }
  footer: { center: "{page}", first_page: none }
  page_numbering: { format: roman, start: 5 }
`
	const project = `layout:
  header: { left: "", right: "{page} / {pages}" }
  footer: { center: "{date}", style: quote }
  page_numbering: { start: 2 }
`
	wantLayoutValues(t, resolveLayouts(t, template, project).Layout, map[string]any{
		"layout.header.left": "", "layout.header.center": "a", "layout.header.right": "{page} / {pages}",
		"layout.header.style": "footer", "layout.header.first_page": "same",
		"layout.footer.center": "{date}", "layout.footer.style": "quote", "layout.footer.first_page": "none",
		"layout.page_numbering.format": "roman", "layout.page_numbering.start": 2,
	})
}

// A value outside of the fixed set, or a start outside 1 to 9999, is E-CFG-VALUE, and a wrong
// type E-CFG-TYPE, both at the value.
func TestPageSetupValues(t *testing.T) {
	type key struct {
		group, name string
		good        map[string]any
		bad         map[string][]string // values by code
	}
	keys := []key{
		{"page_numbering", "format", map[string]any{"arabic": "arabic", "roman": "roman"}, map[string][]string{
			CodeValue: {"greek", "Roman", "roman_lower", "alpha", `""`}, CodeType: {"3", "[roman]"},
		}},
		{"page_numbering", "start", map[string]any{"1": 1, "17": 17, "9999": 9999}, map[string][]string{
			CodeValue: {"0", "-1", "10000", "9223372036854775807", "9223372036854775808", "99999999999999999999999999"}, CodeType: {"1.5", "two", `"2"`, "true"},
		}},
	}
	for _, group := range []string{"header", "footer"} {
		keys = append(keys, key{group, "first_page", map[string]any{"none": "none", "same": "same"}, map[string][]string{
			CodeValue: {"other", "None", `""`}, CodeType: {"3", "false", "[none]"},
		}})
		for _, slot := range []string{"left", "center", "right"} {
			keys = append(keys, key{group, slot, map[string]any{`"x {page}"`: "x {page}", `""`: ""}, map[string][]string{
				CodeType: {"3", "[a]", "{ a: 1 }"},
			}})
		}
	}
	for _, k := range keys {
		path := "layout." + k.group + "." + k.name
		src := func(value string) string { return "layout:\n  " + k.group + ":\n    " + k.name + ": " + value + "\n" }
		for value, want := range k.good {
			t.Run(path+" "+value, func(t *testing.T) {
				wantLayoutValues(t, loadLayoutSource(t, src(value)), map[string]any{path: want})
			})
		}
		for code, values := range k.bad {
			for _, value := range values {
				t.Run(path+" "+value, func(t *testing.T) {
					e := onlyLayoutError(t, src(value), 3, 7+len(k.name), code)
					wantMentions(t, e, path)
					if want := "use a whole number from 1 to 9999"; k.name == "start" && code == CodeValue && e.Hint != want {
						t.Errorf("hint = %q, want %q", e.Hint, want)
					}
				})
			}
		}
	}
}

// TestINV_CFG_1_PageSetupKeys covers INV-CFG-1 for the new keys.
func TestINV_CFG_1_PageSetupKeys(t *testing.T) {
	for _, tc := range []struct{ group, key, suggest string }{
		{"header", "centre", "center"}, {"header", "firstpage", "first_page"},
		{"footer", "styl", "style"}, {"page_numbering", "fromat", "format"},
	} {
		t.Run(tc.group+"."+tc.key, func(t *testing.T) {
			e := onlyLayoutError(t, "layout:\n  "+tc.group+":\n    "+tc.key+": x\n", 3, 5, CodeUnknownKey)
			if !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
	t.Run("page has no size key", func(t *testing.T) {
		onlyLayoutError(t, "page: { size: a5 }\n", 1, 9, CodeUnknownKey)
	})
}

// Acceptance: an unknown placeholder or an unbalanced brace is E-CFG-PATTERN at the
// start of the YAML value. There is one error for a text, for its first problem; the
// message names the key, the text and the 1-based character.
func TestPlaceholderErrors(t *testing.T) {
	for _, bad := range []struct {
		name, text string
		char       int
	}{
		{"unknown", "{foo}", 1},
		{"unknown after a valid one", "{page} {foo} b", 8},
		{"wrong case", "{Page}", 1},
		{"metadata without a placeholder", "a {subtitle}", 3},
		{"number style", "{page:roman}", 1},
		{"space inside", "{ page }", 1},
		{"empty", "a{}", 2},
		{"not closed", "a {page", 3},
		{"lone open brace", "a { b", 3},
		{"lone close brace", "{page} } b", 8},
		{"doubled braces", "{{page}}", 1},
		{"only the first problem", "{page}{a}{b}}", 7},
		{"characters, not bytes", "Стр. {foo}", 6},
	} {
		for _, key := range []string{"header.left", "header.center", "header.right", "footer.left", "footer.center", "footer.right"} {
			t.Run(bad.name+"/"+key, func(t *testing.T) {
				group, slot, _ := strings.Cut(key, ".")
				e := onlyLayoutError(t, "layout:\n  "+group+":\n    "+slot+": \""+bad.text+"\"\n", 3, 7+len(slot), CodePattern)
				wantMentions(t, e, "layout."+key, bad.text)
				wantCharacter(t, e, bad.char)
			})
		}
	}
	t.Run("one error for each text", func(t *testing.T) {
		path := writeLayout(t, "layout:\n  header: { left: \"{a}{b}\", right: \"}\" }\n  footer: { center: \"{c\" }\n")
		_, err := LoadLayout(path)
		list := errorList(t, err)
		if len(list) != 3 {
			t.Fatalf("got %d errors, want 3:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 2, 19, CodePattern)
		wantAt(t, list[1], path, 2, 36, CodePattern)
		wantAt(t, list[2], path, 3, 21, CodePattern)
	})
}

// pageSizes are the names of doc 06, Page size.
var pageSizes = []struct {
	name          string
	width, height Length
}{
	{"a3", inPt(297, UnitMM), inPt(420, UnitMM)},
	{"a4", inPt(210, UnitMM), inPt(297, UnitMM)},
	{"a5", inPt(148, UnitMM), inPt(210, UnitMM)},
	{"b5", inPt(176, UnitMM), inPt(250, UnitMM)},
	{"letter", inPt(8.5, UnitIn), inPt(11, UnitIn)},
	{"legal", inPt(8.5, UnitIn), inPt(14, UnitIn)},
}

// Acceptance: named sizes, for the document and for an entry of page_layouts.
func TestNamedPageSizes(t *testing.T) {
	const entry = "layout.page_layouts.wide."
	for _, size := range pageSizes {
		t.Run(size.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, "", "page: "+size.name+"\n").Layout, map[string]any{
				"page.width": size.width, "page.height": size.height,
			})
			wantLayoutValues(t, resolveLayouts(t, "", "layout: { page_layouts: { wide: { page: "+size.name+" } } }\n").Layout, map[string]any{
				entry + "page.width": size.width, entry + "page.height": size.height,
				"page.width": inPt(210, UnitMM), "page.height": inPt(297, UnitMM),
			})
		})
	}
}

// A name sets both width and height in its own layer; then the usual merge applies.
func TestNamedPageSizeMerge(t *testing.T) {
	const e = "layout.page_layouts.a."
	for _, tc := range []struct {
		name, template, project string
		want                    map[string]any
	}{
		{"width over a name", "page: a5", "page: { width: 140mm }",
			map[string]any{"page.width": inPt(140, UnitMM), "page.height": inPt(210, UnitMM)}},
		{"name over a mapping", "page: { width: 100mm, height: 100mm }", "page: b5",
			map[string]any{"page.width": inPt(176, UnitMM), "page.height": inPt(250, UnitMM)}},
		{"name over a name", "page: a3", "page: letter",
			map[string]any{"page.width": inPt(8.5, UnitIn), "page.height": inPt(11, UnitIn)}},
		{"null keeps the name", "page: a5", "page: ~",
			map[string]any{"page.width": inPt(148, UnitMM), "page.height": inPt(210, UnitMM)}},
		{"height over a name, in an entry", "layout: { page_layouts: { a: { page: a5 } } }",
			"layout: { page_layouts: { a: { page: { height: 50mm } } } }",
			map[string]any{e + "page.width": inPt(148, UnitMM), e + "page.height": inPt(50, UnitMM)}},
		{"an entry is filled from the name of the document", "", "{ page: a5, layout: { page_layouts: { a: { page: { width: 200mm } } } } }",
			map[string]any{e + "page.width": inPt(200, UnitMM), e + "page.height": inPt(210, UnitMM)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, tc.template, tc.project).Layout, tc.want)
		})
	}
}

// An unknown name is E-CFG-VALUE with a hint that lists the names; a number or a
// list is E-CFG-TYPE. Both are at the start of the value.
func TestNamedPageSizeErrors(t *testing.T) {
	for _, place := range []struct {
		key, before string
		line, col   int
	}{
		{"page", "page: ", 1, 7},
		{"layout.page_layouts.wide.page", "layout:\n  page_layouts:\n    wide:\n      page: ", 4, 13},
	} {
		for code, values := range map[string][]string{
			CodeValue: {"a6", "A4", "b4", "landscape", `"a4 landscape"`, `""`},
			CodeType:  {"4", "2.5", "[a4]", "[210mm, 297mm]"},
		} {
			for _, value := range values {
				t.Run(place.key+" "+value, func(t *testing.T) {
					e := onlyLayoutError(t, place.before+value+"\n", place.line, place.col, code)
					wantMentions(t, e, place.key)
					if code != CodeValue {
						return
					}
					for _, size := range pageSizes {
						if !strings.Contains(e.Hint, size.name) {
							t.Errorf("hint = %q does not list %q", e.Hint, size.name)
						}
					}
				})
			}
		}
	}
}

// header.style and footer.style name a merged style. The error for an unknown one is
// at the style key in the highest layer that sets it. Box styles are tested by
// TestHeaderFooterBoxStyles.
func TestHeaderFooterStyleErrors(t *testing.T) {
	for _, tc := range []struct {
		name, template, project, styles string // layout.yml of two layers, styles.yml of the project
		file                            string // template, project, or "" for no error
		line, col                       int
		mention, suggest                string
	}{
		{"unknown", "", "layout:\n  header:\n    style: heder\n", "", "project", 3, 5, "layout.header.style", "header"},
		{"unknown in the footer", "", "layout:\n  footer: { center: x, style: foter }\n", "", "project", 2, 24, "layout.footer.style", "footer"},
		{"nothing is close", "", "layout: { header: { style: zzzzzz } }\n", "", "project", 1, 21, "zzzzzz", ""},
		{"empty", "", "layout: { header: { style: \"\" } }\n", "", "project", 1, 21, "layout.header.style", ""},
		{"set by the template", "layout:\n  header: { style: heder }\n", "layout: { header: { left: x } }\n", "", "template", 2, 13, "heder", "header"},
		{"the project corrects the template", "layout: { header: { style: heder } }\n", "layout: { header: { style: quote } }\n", "", "", 0, 0, "", ""},
		{"the project is wrong too", "layout: { header: { style: heder } }\n", "layout:\n  header:\n    style: foter\n", "", "project", 3, 5, "foter", "footer"},
		{"null in the project", "layout:\n  header: { style: heder }\n", "layout: { header: { style: ~ } }\n", "", "template", 2, 13, "heder", "header"},
		{"user paragraph style", "", "layout: { header: { style: run }, footer: { style: plain } }\n",
			"styles: { run: { based_on: body }, plain: { based_on: code, kind: paragraph } }", "", 0, 0, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			layer := func(name, src string) Layer {
				files[name] = filepath.Join(t.TempDir(), "layout.yml")
				if err := os.WriteFile(files[name], []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
				l, err := LoadLayout(files[name])
				if err != nil {
					t.Fatal(err)
				}
				return Layer{Layout: l}
			}
			template, project := Layer{}, layer("project", tc.project)
			if tc.template != "" {
				template = layer("template", tc.template)
			}
			if tc.styles != "" {
				project.Styles = loadStylesSource(t, tc.styles)
			}
			_, err := Resolve(template, project)
			if tc.file == "" {
				if err != nil {
					t.Errorf("Resolve: %v", err)
				}
				return
			}
			list := errorList(t, err)
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
			}
			e := list[0]
			wantAt(t, e, files[tc.file], tc.line, tc.col, CodeValue)
			wantMentions(t, e, tc.mention)
			if e.Hint == "" || strings.Contains(e.Hint, "did you mean") != (tc.suggest != "") ||
				tc.suggest != "" && !strings.Contains(e.Hint, fmt.Sprintf("did you mean %q", tc.suggest)) {
				t.Errorf("hint = %q, want a suggestion of %q (empty: another hint)", e.Hint, tc.suggest)
			}
		})
	}

	t.Run("both are reported", func(t *testing.T) {
		_, err := Resolve(Layer{}, Layer{Layout: loadLayoutSource(t, "layout: { header: { style: code }, footer: { style: nosuch } }\n")})
		var list Errors
		if !errors.As(err, &list) || len(list) != 2 {
			t.Errorf("Resolve: %v, want 2 errors", err)
		}
	})
}

// A box style in header.style or footer.style is an error at the style key, unless a
// kind or based_on key that makes the style a box is set in a higher layer: then it is
// at that key (doc 04, Positions of page layout errors). There is one error for each
// of the header and the footer.
func TestHeaderFooterBoxStyles(t *testing.T) {
	const box = "kind: box, border: { width: 1pt }, padding: 2pt, valign: top"
	// The files are written on one line, so an error has only a column.
	type want struct {
		group, style string // header or footer, and the style it names
		file         string // layout or styles, of the template or of the project
		col          int
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []want
	}{
		// The style key is in the same layer as the cause, or in a higher one.
		{"built-in box", map[string]string{"project/layout": "layout: { header: { style: code } }"},
			[]want{{"header", "code", "project/layout", 21}}},
		{"box of the project", map[string]string{"project/layout": "layout: { footer: { style: frame } }", "project/styles": "styles: { frame: { based_on: code } }"},
			[]want{{"footer", "frame", "project/layout", 21}}},
		{"box of the template", map[string]string{"template/layout": "layout: { header: { style: frame } }", "template/styles": "styles: { frame: { based_on: code } }"},
			[]want{{"header", "frame", "template/layout", 21}}},
		{"the project names a box of the template", map[string]string{"project/layout": "layout: { header: { style: frame } }", "template/styles": "styles: { frame: { based_on: code } }"},
			[]want{{"header", "frame", "project/layout", 21}}},
		{"both keys in the project", map[string]string{"project/layout": "layout: { header: { style: header } }", "project/styles": "styles: { header: { " + box + " }, footer: { kind: paragraph } }"},
			[]want{{"header", "header", "project/layout", 21}}},

		// The cause is in a higher layer.
		{"the footer inherits the box", map[string]string{"project/styles": "styles: { header: { " + box + " } }"},
			[]want{{"header", "header", "project/styles", 21}, {"footer", "footer", "project/styles", 21}}},
		{"only the header", map[string]string{"project/styles": "styles: { header: { " + box + " }, footer: { kind: paragraph } }"},
			[]want{{"header", "header", "project/styles", 21}}},
		{"only the footer", map[string]string{"project/styles": "styles: { footer: { " + box + " } }"},
			[]want{{"footer", "footer", "project/styles", 21}}},
		{"in the template", map[string]string{"template/styles": "styles: { header: { " + box + " } }", "project/layout": "layout: { header: { left: x } }"},
			[]want{{"header", "header", "template/styles", 21}, {"footer", "footer", "template/styles", 21}}},
		{"above the style key of the template", map[string]string{"template/layout": "layout: { header: { style: run } }", "template/styles": "styles: { run: { based_on: body } }",
			"project/styles": "styles: { run: { " + box + " } }"},
			[]want{{"header", "run", "project/styles", 18}}},
		{"the header at the style key, the footer at the cause", map[string]string{"project/layout": "layout: { header: { style: code } }", "project/styles": "styles: { header: { " + box + " } }"},
			[]want{{"header", "code", "project/layout", 21}, {"footer", "footer", "project/styles", 21}}},
		{"based_on", map[string]string{"project/styles": "styles: { header: { based_on: code } }"},
			[]want{{"header", "header", "project/styles", 21}, {"footer", "footer", "project/styles", 21}}},
		{"nearest based_on", map[string]string{"project/styles": "styles: { frame: { based_on: code }, footer: { based_on: frame } }"},
			[]want{{"footer", "footer", "project/styles", 48}}},
		{"own kind before based_on", map[string]string{"project/styles": "styles: { footer: { based_on: code, kind: box } }"},
			[]want{{"footer", "footer", "project/styles", 37}}},

		{"paragraph based on a box", map[string]string{"project/styles": "styles: { header: { based_on: code, kind: paragraph } }"}, nil},
		{"another style is named", map[string]string{"project/styles": "styles: { header: { " + box + " } }",
			"project/layout": "layout: { header: { style: quote }, footer: { style: body } }"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := func(file string) string { return filepath.Join(dir, strings.ReplaceAll(file, "/", "-")+".yml") }
			layer := func(name string) (l Layer) {
				for _, part := range []string{"layout", "styles"} {
					src, ok := tc.files[name+"/"+part]
					if !ok {
						continue
					}
					err := os.WriteFile(path(name+"/"+part), []byte(src+"\n"), 0o644)
					if err == nil && part == "layout" {
						l.Layout, err = LoadLayout(path(name + "/" + part))
					} else if err == nil {
						l.Styles, err = LoadStyles(path(name + "/" + part))
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				return l
			}
			_, err := Resolve(layer("template"), layer("project"))
			if tc.want == nil {
				if err != nil {
					t.Errorf("Resolve: %v", err)
				}
				return
			}
			list := errorList(t, err)
			if len(list) != len(tc.want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(tc.want), err)
			}
			for i, w := range tc.want {
				key := "layout." + w.group + ".style"
				wantAt(t, list[i], path(w.file), 1, w.col, CodeValue)
				wantMentions(t, list[i], key, `"`+w.style+`"`)
				hint := "name a style that is not kind: box"
				if strings.HasSuffix(w.file, "styles") {
					hint = fmt.Sprintf("make style %q a paragraph style, without border, padding and valign, or set %s to a style that is not a box", w.style, key)
				}
				if list[i].Hint != hint {
					t.Errorf("hint = %q\nwant   %q", list[i].Hint, hint)
				}
			}
		})
	}
}
