package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// Tests for task 046, resolve part: base defaults, merge, and the
// numbering.Config and list patterns that later tasks take from Resolved.

// resolveLayouts resolves YAML sources of a template and a project
// layout.yml. An empty source means that the layer has no layout.yml.
func resolveLayouts(t *testing.T, template, project string) *Resolved {
	t.Helper()
	layer := func(src string) Layer {
		if src == "" {
			return Layer{}
		}
		return Layer{Layout: loadLayoutSource(t, src)}
	}
	return mustResolve(t, layer(template), layer(project))
}

// newNumbering builds the counter state from the resolved configuration.
func newNumbering(t *testing.T, r *Resolved) *numbering.State {
	t.Helper()
	st, err := numbering.New(r.Numbering)
	if err != nil {
		t.Fatalf("numbering.New rejects the resolved config: %v", err)
	}
	return st
}

// numberStep is one document event and its displayed number. The event is
// "h1".."h6", "appendix", or an element kind.
type numberStep struct{ event, want string }

func runNumbers(t *testing.T, st *numbering.State, steps []numberStep) {
	t.Helper()
	for i, s := range steps {
		var got string
		var err error
		switch {
		case s.event == "appendix":
			st.StartAppendix()
		case len(s.event) == 2 && s.event[0] == 'h':
			got, err = st.Heading(int(s.event[1]-'0'), false)
		default:
			got, err = st.Element(s.event, false)
		}
		if err != nil {
			t.Fatalf("step %d (%s): %v", i, s.event, err)
		}
		if got != s.want {
			t.Errorf("step %d (%s) = %q, want %q", i, s.event, got, s.want)
		}
	}
}

// Acceptance: "After config.Resolve with no project layout.yml, every new key
// has the base default of doc 05".
func TestNumberingDefaults(t *testing.T) {
	wantLayoutValues(t, resolveLayouts(t, "", "").Layout, doc05Values)
}

// Acceptance: "Merge: a project that sets only numbering.figure.reset_on keeps
// the default pattern and caption_sep; a project levels, ordered or bullets
// list replaces the whole default list; scope_indent: false overrides true".
// Keys that a case does not list must keep their defaults.
func TestNumberingMerge(t *testing.T) {
	for _, tc := range []struct {
		name, template, project string
		changed                 map[string]any
	}{
		{"only reset_on", "", `numbering: { figure: { reset_on: never } }`,
			map[string]any{"numbering.figure.reset_on": "never"}},
		{"levels", "", `numbering: { heading: { levels: ["{h1}"] } }`,
			map[string]any{"numbering.heading.levels": []string{"{h1}"}}},
		{"empty levels", "", `numbering: { heading: { levels: [] } }`,
			map[string]any{"numbering.heading.levels": []string{}}},
		{"ordered", "", `numbering: { list: { ordered: ["{n}."] } }`,
			map[string]any{"numbering.list.ordered": []string{"{n}."}}},
		{"bullets", "", `numbering: { list: { bullets: ["-", "*"] } }`,
			map[string]any{"numbering.list.bullets": []string{"-", "*"}}},
		{"scope_indent", "", `layout: { scope_indent: false }`,
			map[string]any{"layout.scope_indent": false}},
		{"null adds nothing", "",
			`numbering: { heading: { levels: null }, appendix: { pattern: null }, list: { ordered: null }, table: null }`, nil},
		{"project over template over base",
			`numbering: { table: { pattern: "T{n}", reset_on: never }, list: { bullets: ["+"] } }`,
			`numbering: { table: { pattern: "P{n}" } }`,
			map[string]any{
				"numbering.table.pattern":  "P{n}",
				"numbering.table.reset_on": "never",
				"numbering.list.bullets":   []string{"+"},
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := map[string]any{}
			for k, v := range doc05Values {
				want[k] = v
			}
			for k, v := range tc.changed {
				want[k] = v
			}
			wantLayoutValues(t, resolveLayouts(t, tc.template, tc.project).Layout, want)
		})
	}
}

// Acceptance: "numbering.New accepts the built numbering.Config. With the
// defaults it gives the numbers of doc 05".
func TestDefaultNumbers(t *testing.T) {
	r := resolveLayouts(t, "", "")
	runNumbers(t, newNumbering(t, r), []numberStep{
		{"h1", "1."}, {"h2", "1.1."}, {"h3", "1.1.1."},
		{"equation", "(1.1)"}, {"figure", "1.1"}, {"table", "1.1"}, {"scheme", "1.1"}, {"figure", "1.2"},
		{"h1", "2."}, {"equation", "(2.1)"}, {"figure", "2.1"}, {"table", "2.1"}, {"scheme", "2.1"},
		{"appendix", ""}, {"h1", "1"}, {"figure", "1.1"},
	})
	if len(r.Numbering.Elements) != 4 {
		t.Errorf("got %d element kinds, want equation, figure, table and scheme: %v", len(r.Numbering.Elements), r.Numbering.Elements)
	}
}

// Acceptance: "The flat roman variant of doc 05 and equation: { pattern:
// "({n})", reset_on: never } work from YAML to the displayed number". The
// last case shows that each kind takes its own pattern.
func TestNumbersFromYAML(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		steps     []numberStep
	}{
		{"flat roman", `numbering: { heading: { levels: ["{h1:roman}.", "{h2}."] } }`, []numberStep{
			{"h1", "I."}, {"h2", "1."}, {"h2", "2."}, {"h1", "II."}, {"h2", "1."},
		}},
		{"global equation", `numbering: { equation: { pattern: "({n})", reset_on: never } }`, []numberStep{
			{"h1", "1."}, {"equation", "(1)"}, {"figure", "1.1"}, {"h1", "2."}, {"equation", "(2)"}, {"figure", "2.1"},
		}},
		{"one pattern per kind", `numbering:
  equation: { pattern: "E{n}" }
  figure: { pattern: "F{n}" }
  table: { pattern: "T{n}" }
  scheme: { pattern: "S{n}" }
`, []numberStep{
			{"h1", "1."}, {"equation", "E1"}, {"figure", "F1"}, {"table", "T1"}, {"scheme", "S1"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runNumbers(t, newNumbering(t, resolveLayouts(t, "", tc.src)), tc.steps)
		})
	}
}

// TestHeadingLevelsFromYAML covers INV-NUM-13 from YAML to the number: the
// list defines the levels. By default there are three; an empty list defines
// none, but does not switch the other numbers off.
func TestHeadingLevelsFromYAML(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		levels    int
	}{
		{"default", "", 3},
		{"empty", `numbering: { heading: { levels: [] } }`, 0},
		{"six", `numbering: { heading: { levels: ["{n}", "{n}", "{n}", "{n}", "{n}", "{n}"] } }`, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newNumbering(t, resolveLayouts(t, "", tc.src))
			for level := 1; level <= 6; level++ {
				_, err := st.Heading(level, false)
				if level <= tc.levels && err != nil {
					t.Errorf("Heading(%d): %v", level, err)
				}
				if level > tc.levels && (err == nil || !strings.Contains(err.Error(), numbering.CodeLevel)) {
					t.Errorf("Heading(%d): error = %v, want %s", level, err, numbering.CodeLevel)
				}
				if got, err := st.Heading(level, true); got != "" || err != nil {
					t.Errorf("unnumbered Heading(%d) = %q, %v, want no number and no error", level, got, err)
				}
			}
			if _, err := st.Element("figure", false); err != nil {
				t.Errorf("figure: %v", err)
			}
		})
	}
}

// TestINV_NUM_2 (configuration side): reset_on is read per element kind; h1
// restarts the counter at a level-1 heading and at the appendix start, never
// does not. The counter rules themselves are tested in package numbering.
func TestINV_NUM_2(t *testing.T) {
	kinds := []string{"equation", "figure", "table", "scheme"}
	for _, never := range kinds {
		t.Run(never+" never", func(t *testing.T) {
			src := "numbering:\n"
			for _, k := range kinds {
				reset := "h1"
				if k == never {
					reset = "never"
				}
				src += "  " + k + ": { pattern: \"{n}\", reset_on: " + reset + " }\n"
			}
			st := newNumbering(t, resolveLayouts(t, "", src))
			for i, start := range []numberStep{{"h1", "1."}, {"h1", "2."}, {"appendix", ""}} {
				steps := []numberStep{start}
				for _, k := range kinds {
					want := "1"
					if k == never {
						want = string(rune('1' + i))
					}
					steps = append(steps, numberStep{k, want})
				}
				runNumbers(t, st, steps)
			}
		})
	}
}

// TestINV_NUM_3 (configuration side): numbering.appendix.pattern numbers the
// level-1 headings of an appendix, and its {n} style replaces the style of
// {h1} in the dependent patterns.
func TestINV_NUM_3(t *testing.T) {
	st := newNumbering(t, resolveLayouts(t, "", `numbering:
  heading: { levels: ["{h1:roman}.", "{h1:roman}.{h2}."] }
  appendix: { pattern: "[{n:alpha_upper}]" }
`))
	runNumbers(t, st, []numberStep{
		{"h1", "I."}, {"h2", "I.1."}, {"figure", "1.1"},
		{"appendix", ""}, {"h1", "[A]"}, {"h2", "A.1."}, {"equation", "(A.1)"}, {"figure", "A.1"}, {"h1", "[B]"}, {"table", "B.1"},
	})
}

// Acceptance: "The parsed list.ordered patterns and the bullets are available
// from the resolved configuration, in order".
func TestResolvedListPatterns(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		ordered   []string // the number 4 in each pattern
		bullets   []string
	}{
		{"defaults", "", []string{"4)", "4)", "4)"}, []string{"●", "○", "–"}},
		{"project", `numbering: { list: { ordered: ["{n}.", "({n:alpha})", "{n:roman_lower}"], bullets: ["{x}", "-"] } }`,
			[]string{"4.", "(d)", "iv"}, []string{"{x}", "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := resolveLayouts(t, "", tc.src)
			var got []string
			for _, p := range r.OrderedPatterns {
				got = append(got, p.Format(numbering.Values{N: 4}))
			}
			if !reflect.DeepEqual(got, tc.ordered) {
				t.Errorf("OrderedPatterns format 4 as %q, want %q", got, tc.ordered)
			}
			wantLayoutValues(t, r.Layout, map[string]any{"numbering.list.bullets": tc.bullets})
		})
	}
}

// setLayoutValue sets the key at a dotted path of yaml keys, creating the
// groups on the way. value is a string or a []string.
func setLayoutValue(t *testing.T, l *Layout, path string, value any) {
	t.Helper()
	v := reflect.ValueOf(l)
	for _, key := range strings.Split(path, ".") {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		f, ok := fieldByYAML(v.Elem(), key)
		if !ok {
			t.Fatalf("%s: key %q is not in the schema", path, key)
		}
		v = f
	}
	if s, ok := value.(string); ok {
		value = &s
	}
	v.Set(reflect.ValueOf(value))
}

// Acceptance: "Building from a layer made in Go with an invalid value returns
// an error and does not panic". Such a layer skips the loader checks, and its
// errors have no position (doc 04).
func TestNumberingLayerInGo(t *testing.T) {
	seven := []string{"{n}", "{n}", "{n}", "{n}", "{n}", "{n}", "{n}"}
	cases := []struct {
		key   string
		value any
		code  string
	}{
		{"numbering.heading.levels", []string{"{h1}.", "{x}"}, codePattern},
		{"numbering.heading.levels", seven, CodeValue},
		{"numbering.appendix.pattern", "{n:greek}", codePattern},
		{"numbering.appendix.pattern", "App", codePattern},
		{"numbering.equation.pattern", "({n", codePattern},
		{"numbering.figure.pattern", "{n}}", codePattern},
		{"numbering.table.pattern", "{x}", codePattern},
		{"numbering.scheme.pattern", "{x}", codePattern},
		{"numbering.equation.reset_on", "h2", CodeValue},
		{"numbering.figure.reset_on", "", CodeValue},
		{"numbering.table.reset_on", "H1", CodeValue},
		{"numbering.scheme.reset_on", "h2", CodeValue},
		{"numbering.list.ordered", []string{"{n})", "{h1})"}, codePattern},
		{"numbering.list.ordered", []string{"{x}"}, codePattern},
		{"numbering.list.ordered", []string{}, CodeValue},
		{"numbering.list.bullets", []string{}, CodeValue},
	}
	for _, tc := range cases {
		for _, inTemplate := range []bool{false, true} {
			name := "project/" + tc.key
			if inTemplate {
				name = "template/" + tc.key
			}
			t.Run(name, func(t *testing.T) {
				layer := Layer{Layout: &Layout{}}
				setLayoutValue(t, layer.Layout, tc.key, tc.value)
				template, project := Layer{}, layer
				if inTemplate {
					template, project = layer, Layer{}
				}
				_, err := Resolve(template, project)
				if err == nil {
					t.Fatalf("Resolve accepted %s = %q", tc.key, tc.value)
				}
				list := errorList(t, err)
				if len(list) != 1 {
					t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
				}
				e := list[0]
				if e.Code != tc.code || e.Line != 0 || e.Col != 0 {
					t.Errorf("got %d:%d %s, want %s with no position", e.Line, e.Col, e.Code, tc.code)
				}
				wantMentions(t, e, tc.key)
			})
		}
	}

	t.Run("errors are collected", func(t *testing.T) {
		l := &Layout{}
		setLayoutValue(t, l, "numbering.figure.pattern", "{x}")
		setLayoutValue(t, l, "numbering.table.reset_on", "h2")
		_, err := Resolve(Layer{}, Layer{Layout: l})
		if list := errorList(t, err); len(list) != 2 {
			t.Errorf("got %d errors, want 2 (config errors are collected, doc 01):\n%v", len(list), err)
		}
	})
}
