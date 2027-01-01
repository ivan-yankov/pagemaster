package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Tests for task 069, configuration part: numbering.heading.enabled (doc 05, Heading numbers
// off; D-75) and layout.page_start_levels (doc 06, Headings that start a page; D-76). The
// errors and their positions are in doc 04. What the settings do is tested in
// internal/resolve, internal/emit and internal/cli.

const (
	yamlNumbersOn  = "numbering.heading.enabled"
	yamlPageStarts = "layout.page_start_levels"
)

// wantPageStarts compares the levels that start a page, in any order. No value counts as the
// empty list.
func wantPageStarts(t *testing.T, l *Layout, want ...int) {
	t.Helper()
	value := layoutValue(t, l, yamlPageStarts)
	if t.Failed() {
		return // the key is not in the schema
	}
	got := []int{}
	if value != nil {
		list, ok := value.([]int)
		if !ok {
			t.Fatalf("%s is a %T, want []int", yamlPageStarts, value)
		}
		got = slices.Clone(list)
	}
	slices.Sort(got)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", yamlPageStarts, got, want)
	}
}

// Headings have numbers by default. The highest layer that sets the key wins, and null keeps
// the value of the lower layer (doc 04, Files).
func TestHeadingNumbersDefaultAndMerge(t *testing.T) {
	const on, off = "numbering: { heading: { enabled: true } }", "numbering: { heading: { enabled: false } }"
	for _, tc := range []struct {
		name, template, project string
		want                    bool
	}{
		{"no layout.yml", "", "", true},
		{"project", "", off, false},
		{"template", off, "", false},
		{"project over template", off, on, true},
		{"null value", "", "numbering: { heading: { enabled: null } }", true},
		{"null value keeps the template", off, "numbering: { heading: { enabled: ~ } }", false},
		{"null mapping keeps the template", off, "numbering: { heading: ~ }", false},
		{"another key of the group keeps the template", off, "numbering: { heading: { levels: [\"{n}\"] } }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, tc.template, tc.project).Layout, map[string]any{yamlNumbersOn: tc.want})
		})
	}
	t.Run("the other keys keep their values", func(t *testing.T) {
		wantLayoutValues(t, resolveLayouts(t, "", off).Layout, map[string]any{
			"numbering.heading.levels":  doc05Values["numbering.heading.levels"],
			"numbering.figure.pattern":  "{h1}.{n}",
			"numbering.figure.reset_on": "h1",
		})
	})
}

// No heading starts a page by default. A list replaces that of the lower layer as a whole,
// the empty list switches the setting off, and null keeps the lower layer (doc 04, Files).
func TestPageStartLevelsDefaultAndMerge(t *testing.T) {
	starts := func(value string) string { return "layout: { page_start_levels: " + value + " }" }
	for _, tc := range []struct {
		name, template, project string
		want                    []int
	}{
		{"no layout.yml", "", "", nil},
		{"project", "", starts("[1]"), []int{1}},
		{"template", starts("[2, 1]"), "", []int{1, 2}},
		{"all levels, in any order", "", starts("[6, 2, 4, 1, 3, 5]"), []int{1, 2, 3, 4, 5, 6}},
		{"shorter list over the template", starts("[1, 2]"), starts("[1]"), []int{1}},
		{"other levels over the template", starts("[1, 2]"), starts("[3]"), []int{3}},
		{"empty list over the template", starts("[1, 2]"), starts("[]"), nil},
		{"null value", "", starts("null"), nil},
		{"null value keeps the template", starts("[1, 2]"), starts("~"), []int{1, 2}},
		{"null mapping keeps the template", starts("[1, 2]"), "layout: ~", []int{1, 2}},
		{"another key of the group keeps the template", starts("[1, 2]"), "layout: { scope_indent: false }", []int{1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantPageStarts(t, resolveLayouts(t, tc.template, tc.project).Layout, tc.want...)
		})
	}
}

// Every key is visible in the base template (doc 06), and the templates of articles and books
// do not use the settings.
func TestHeadingSettingsOfTemplates(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		var file map[string]map[string]any
		if err := yaml.Unmarshal(readAsset(t, baseLayoutPath), &file); err != nil {
			t.Fatal(err)
		}
		heading, _ := file["numbering"]["heading"].(map[string]any)
		if got := heading["enabled"]; got != true {
			t.Errorf("%s of base is %v, want true", yamlNumbersOn, got)
		}
		if got := file["layout"]["page_start_levels"]; !reflect.DeepEqual(got, []any{}) {
			t.Errorf("%s of base is %#v, want the empty list", yamlPageStarts, got)
		}
	})
	for _, name := range []string{"article", "book"} {
		t.Run(name, func(t *testing.T) {
			layer, err := BuiltinTemplate(name)
			if err != nil {
				t.Fatal(err)
			}
			l := mustResolve(t, layer, Layer{}).Layout
			wantLayoutValues(t, l, map[string]any{yamlNumbersOn: true})
			wantPageStarts(t, l)
		})
	}
}

// Acceptance: an invalid value of numbering.heading.enabled is E-CFG-TYPE at the value.
func TestHeadingNumbersType(t *testing.T) {
	for _, value := range []string{"0", "1", `"false"`, `"true"`, "none", `""`, "[false]", "{ a: false }"} {
		t.Run(value, func(t *testing.T) {
			e := onlyLayoutError(t, "numbering:\n  heading:\n    enabled: "+value+"\n", 3, 14, CodeType)
			wantMentions(t, e, yamlNumbersOn)
		})
	}
}

// Acceptance: an invalid value of layout.page_start_levels is an error at its position: a value
// that is no list at its start, and every wrong item at the start of the item. A repeated
// level is reported at each repeat, and one outside 1 to 6 only for its range (doc 04).
func TestPageStartLevelsErrors(t *testing.T) {
	type bad struct {
		at   int // characters before it in the value
		code string
		text string // part of the message
	}
	for _, tc := range []struct {
		value string
		want  []bad
	}{
		{"1", []bad{{0, CodeType, "1"}}},
		{"h1", []bad{{0, CodeType, "h1"}}},
		{`"1"`, []bad{{0, CodeType, "1"}}},
		{`""`, []bad{{0, CodeType, ""}}},
		{"true", []bad{{0, CodeType, "true"}}},
		{"{ a: 1 }", []bad{{0, CodeType, ""}}},

		{"[1.5]", []bad{{1, CodeType, "1.5"}}},
		{"[h1]", []bad{{1, CodeType, "h1"}}},
		{`["1"]`, []bad{{1, CodeType, "1"}}},
		{"[true]", []bad{{1, CodeType, "true"}}},
		{"[null]", []bad{{1, CodeType, "null"}}},
		{"[1, ~, 2]", []bad{{4, CodeType, "null"}}},
		{"[[1]]", []bad{{1, CodeType, ""}}},
		{"[{ a: 1 }]", []bad{{1, CodeType, ""}}},

		{"[0]", []bad{{1, CodeValue, "0"}}},
		{"[7]", []bad{{1, CodeValue, "7"}}},
		{"[-1]", []bad{{1, CodeValue, "-1"}}},
		{"[1, 1000]", []bad{{4, CodeValue, "1000"}}},

		{"[1, 1]", []bad{{4, CodeValue, "1"}}},
		{"[2, 1, 2, 3, 2]", []bad{{7, CodeValue, "2"}, {13, CodeValue, "2"}}},
		{"[7, 7]", []bad{{1, CodeValue, "7"}, {4, CodeValue, "7"}}},
		{"[h1, h1]", []bad{{1, CodeType, "h1"}, {5, CodeType, "h1"}}},

		{"[1, 0, h2, 1, 7, null, 2, 7, 1.5]", []bad{{4, CodeValue, "0"}, {7, CodeType, "h2"}, {11, CodeValue, "1"},
			{14, CodeValue, "7"}, {17, CodeType, "null"}, {26, CodeValue, "7"}, {29, CodeType, "1.5"}}},
	} {
		t.Run(tc.value, func(t *testing.T) {
			const key = "  page_start_levels: "
			path := writeLayout(t, "layout:\n"+key+tc.value+"\n")
			_, err := LoadLayout(path)
			list := errorList(t, err)
			if len(list) != len(tc.want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(tc.want), err)
			}
			for i, w := range tc.want {
				wantAt(t, list[i], path, 2, len(key)+w.at+1, w.code)
				wantMentions(t, list[i], yamlPageStarts, w.text)
				if list[i].Hint == "" {
					t.Errorf("error %d has no hint", i+1)
				}
			}
		})
	}

	t.Run("one item on a line", func(t *testing.T) {
		path := writeLayout(t, "layout:\n  page_start_levels:\n    - 2\n    - 8\n    - 2\n    - x\n")
		_, err := LoadLayout(path)
		list := errorList(t, err)
		if len(list) != 3 {
			t.Fatalf("got %d errors, want 3:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 4, 7, CodeValue)
		wantAt(t, list[1], path, 5, 7, CodeValue)
		wantAt(t, list[2], path, 6, 7, CodeType)
	})
}

// The errors of both settings in one file are reported together, in order of position.
func TestHeadingSettingsErrorsCollected(t *testing.T) {
	path := writeLayout(t, "numbering: { heading: { enabled: 0 } }\nlayout: { page_start_levels: [9] }\n")
	_, err := LoadLayout(path)
	list := errorList(t, err)
	if len(list) != 2 {
		t.Fatalf("got %d errors, want 2:\n%v", len(list), err)
	}
	wantAt(t, list[0], path, 1, 34, CodeType)
	wantAt(t, list[1], path, 2, 31, CodeValue)
}

// TestINV_CFG_1_HeadingSettings covers INV-CFG-1 for the two keys. page_start_levels holds for
// the whole document, so an entry of page_layouts does not have it.
func TestINV_CFG_1_HeadingSettings(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line, col int
		suggest   string // "" for none required
	}{
		{"misspelt enabled", "numbering:\n  heading: { enabeld: false }\n", 2, 14, "enabled"},
		{"misspelt page_start_levels", "layout:\n  page_start_level: [1]\n", 2, 3, "page_start_levels"},
		{"enabled of the appendix", "numbering:\n  appendix: { enabled: false }\n", 2, 15, ""},
		{"enabled of figures", "numbering:\n  figure: { enabled: false }\n", 2, 13, ""},
		{"in an entry of page_layouts", "layout:\n  page_layouts:\n    wide: { page_start_levels: [1] }\n", 3, 13, ""},
		{"wrong value in an entry of page_layouts", "layout:\n  page_layouts:\n    wide: { page_start_levels: [0, x] }\n", 3, 13, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := onlyLayoutError(t, tc.src, tc.line, tc.col, CodeUnknownKey)
			if tc.suggest != "" && !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
}

// TestINV_NUM_13_NumbersOff (configuration side): with numbers off the other keys of
// numbering.heading are still checked, and levels can still be empty (doc 05).
func TestINV_NUM_13_NumbersOff(t *testing.T) {
	src := func(levels string) string {
		return "numbering:\n  heading: { enabled: false, levels: " + levels + " }\n"
	}
	const from = len("  heading: { enabled: false, levels: ") + 1 // column of the list
	six := strings.Repeat(`"{n}", `, 6)
	for _, tc := range []struct {
		name, levels string
		at           int // characters before the error in the list
		code         string
	}{
		{"unknown token", `["{x}"]`, 1, codePattern},
		{"seven levels", "[" + six + `"{n}"]`, 1 + len(six), CodeValue},
	} {
		t.Run(tc.name, func(t *testing.T) { onlyLayoutError(t, src(tc.levels), 2, from+tc.at, tc.code) })
	}
	t.Run("empty", func(t *testing.T) {
		r := resolveLayouts(t, "", src("[]"))
		if n := len(r.Numbering.Headings); n != 0 {
			t.Errorf("%d heading patterns, want none", n)
		}
		wantLayoutValues(t, r.Layout, map[string]any{yamlNumbersOn: false, "numbering.heading.levels": []string{}})
	})
	t.Run("the patterns stay for the appendix", func(t *testing.T) {
		r := resolveLayouts(t, "", fmt.Sprintf("numbering: { heading: { enabled: false, levels: [%q, %q] } }", "{h1}", "{h1}-{h2}"))
		if n := len(r.Numbering.Headings); n != 2 {
			t.Errorf("%d heading patterns, want 2", n)
		}
	})
}
