package numbering

import (
	"strings"
	"testing"
)

// Tests for task 019: counter state machine (doc 05, INV-NUM-1..5).

// setup describes a numbering config with pattern strings.
type setup struct {
	levels   []string
	appendix string // "" = "{n}", the pattern shown in doc 05
	equation string // "" = "({h1}.{n})"
	reset    Reset  // of the equation; "" = ResetH1
}

// newState builds a State with the element kinds "equation" (from s) and
// "figure" ("{h1}.{n}", reset at h1).
func newState(t *testing.T, s setup) *State {
	t.Helper()
	if s.levels == nil {
		s.levels = []string{"{h1}.", "{h1}.{h2}.", "{h1}.{h2}.{h3}."}
	}
	if s.appendix == "" {
		s.appendix = "{n}"
	}
	if s.equation == "" {
		s.equation = "({h1}.{n})"
	}
	if s.reset == "" {
		s.reset = ResetH1
	}
	cfg := Config{
		Appendix: mustParse(t, s.appendix),
		Elements: map[string]Element{
			"equation": {Pattern: mustParse(t, s.equation), ResetOn: s.reset},
			"figure":   {Pattern: mustParse(t, "{h1}.{n}"), ResetOn: ResetH1},
		},
	}
	for _, l := range s.levels {
		cfg.Headings = append(cfg.Headings, mustParse(t, l))
	}
	st, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return st
}

// step is one document event and the number it must display.
type step struct {
	event string // "h1".."h6", "eq", "fig", "appendix"; "h1-".."h6-" and "eq-" are unnumbered
	want  string
}

func runSteps(t *testing.T, st *State, steps []step) {
	t.Helper()
	for i, s := range steps {
		var got string
		var err error
		switch s.event {
		case "appendix":
			st.StartAppendix()
		case "eq":
			got, err = st.Element("equation", false)
		case "eq-":
			got, err = st.Element("equation", true)
		case "fig":
			got, err = st.Element("figure", false)
		case "h1", "h2", "h3", "h4", "h5", "h6":
			got, err = st.Heading(int(s.event[1]-'0'), false)
		case "h1-", "h2-", "h3-", "h4-", "h5-", "h6-":
			got, err = st.Heading(int(s.event[1]-'0'), true)
		default:
			t.Fatalf("step %d: unknown event %q", i, s.event)
		}
		if err != nil {
			t.Fatalf("step %d (%s): %v", i, s.event, err)
		}
		if got != s.want {
			t.Errorf("step %d (%s) = %q, want %q", i, s.event, got, s.want)
		}
	}
}

type stateCase struct {
	name  string
	setup setup
	steps []step
}

func runStateCases(t *testing.T, cases []stateCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runSteps(t, newState(t, tc.setup), tc.steps) })
	}
}

// TestINV_NUM_1 covers INV-NUM-1 and the acceptance item "Level k increment
// resets deeper counters".
func TestINV_NUM_1(t *testing.T) {
	runStateCases(t, []stateCase{
		{"hierarchical", setup{}, []step{
			{"h1", "1."}, {"h2", "1.1."}, {"h3", "1.1.1."}, {"h3", "1.1.2."},
			{"h2", "1.2."}, {"h3", "1.2.1."},
			{"h1", "2."}, {"h2", "2.1."}, {"h3", "2.1.1."},
		}},
		{"flat roman", setup{levels: []string{"{h1:roman}.", "{h2}."}}, []step{
			{"h1", "I."}, {"h2", "1."}, {"h2", "2."}, {"h1", "II."}, {"h2", "1."},
		}},
		{"n is the counter of the heading's own level", setup{levels: []string{"{n}.", "{h1}/{n}", "{n:alpha})"}}, []step{
			{"h1", "1."}, {"h1", "2."}, {"h2", "2/1"}, {"h3", "a)"}, {"h3", "b)"}, {"h2", "2/2"}, {"h3", "a)"},
		}},
		// h1 resets level 3 although no h2 follows it, and the skipped
		// level stays 0.
		{"skipped level", setup{}, []step{
			{"h1", "1."}, {"h2", "1.1."}, {"h3", "1.1.1."}, {"h1", "2."}, {"h3", "2.0.1."}, {"h2", "2.1."}, {"h3", "2.1.1."},
		}},
		{"all six levels", setup{levels: []string{
			"{h1}", "{h1}.{h2}", "{h1}.{h2}.{h3}", "{h1}.{h2}.{h3}.{h4}",
			"{h1}.{h2}.{h3}.{h4}.{h5}", "{h1}.{h2}.{h3}.{h4}.{h5}.{h6}",
		}}, []step{
			{"h1", "1"}, {"h2", "1.1"}, {"h3", "1.1.1"}, {"h4", "1.1.1.1"}, {"h5", "1.1.1.1.1"}, {"h6", "1.1.1.1.1.1"},
			{"h4", "1.1.1.2"}, {"h5", "1.1.1.2.1"}, {"h6", "1.1.1.2.1.1"},
		}},
		{"unnumbered headings change no heading counter", setup{}, []step{
			{"h1", "1."}, {"h2", "1.1."}, {"h3", "1.1.1."},
			{"h1-", ""}, {"h3", "1.1.2."}, {"h2", "1.2."},
			{"h2-", ""}, {"h3", "1.2.1."}, {"h1", "2."}, {"h2", "2.1."},
		}},
		// Every level is followed by the deepest one, then each counter goes
		// on from its own value.
		{"unnumbered headings of all levels", setup{levels: []string{
			"{h1}", "{h1}.{h2}", "{h1}.{h2}.{h3}", "{h1}.{h2}.{h3}.{h4}",
			"{h1}.{h2}.{h3}.{h4}.{h5}", "{h1}.{h2}.{h3}.{h4}.{h5}.{h6}",
		}}, []step{
			{"h1", "1"}, {"h2", "1.1"}, {"h3", "1.1.1"}, {"h4", "1.1.1.1"}, {"h5", "1.1.1.1.1"}, {"h6", "1.1.1.1.1.1"},
			{"h1-", ""}, {"h6", "1.1.1.1.1.2"},
			{"h2-", ""}, {"h6", "1.1.1.1.1.3"},
			{"h3-", ""}, {"h6", "1.1.1.1.1.4"},
			{"h4-", ""}, {"h6", "1.1.1.1.1.5"},
			{"h5-", ""}, {"h6", "1.1.1.1.1.6"},
			{"h6-", ""}, {"h6", "1.1.1.1.1.7"},
			{"h5", "1.1.1.1.2"}, {"h4", "1.1.1.2"}, {"h3", "1.1.2"}, {"h2", "1.2"}, {"h1", "2"},
		}},
		{"unnumbered headings of all levels in the appendix", setup{appendix: "{n:alpha_upper}", levels: []string{
			"{h1}", "{h1}.{h2}", "{h1}.{h2}.{h3}", "{h1}.{h2}.{h3}.{h4}",
			"{h1}.{h2}.{h3}.{h4}.{h5}", "{h1}.{h2}.{h3}.{h4}.{h5}.{h6}",
		}}, []step{
			{"h1", "1"}, {"h1", "2"}, {"appendix", ""}, {"h1", "A"}, {"h2", "A.1"}, {"h3", "A.1.1"}, {"h4", "A.1.1.1"}, {"h5", "A.1.1.1.1"}, {"h6", "A.1.1.1.1.1"},
			{"h1-", ""}, {"h6", "A.1.1.1.1.2"},
			{"h2-", ""}, {"h6", "A.1.1.1.1.3"},
			{"h3-", ""}, {"h6", "A.1.1.1.1.4"},
			{"h4-", ""}, {"h6", "A.1.1.1.1.5"},
			{"h5-", ""}, {"h6", "A.1.1.1.1.6"},
			{"h6-", ""}, {"h6", "A.1.1.1.1.7"},
			{"h5", "A.1.1.1.2"}, {"h4", "A.1.1.2"}, {"h3", "A.1.2"}, {"h2", "A.2"}, {"h1", "B"},
		}},
	})
}

// TestINV_NUM_2 covers INV-NUM-2 and the acceptance item "reset_on: h1 and
// never behave as specified".
func TestINV_NUM_2(t *testing.T) {
	runStateCases(t, []stateCase{
		{"h1 resets at level 1 only", setup{}, []step{
			{"h1", "1."}, {"eq", "(1.1)"}, {"eq", "(1.2)"},
			{"h2", "1.1."}, {"eq", "(1.3)"}, {"h3", "1.1.1."}, {"eq", "(1.4)"},
			{"h1", "2."}, {"eq", "(2.1)"}, {"eq", "(2.2)"}, {"eq", "(2.3)"},
		}},
		{"h1 resets at the appendix start", setup{equation: "({n})"}, []step{
			{"h1", "1."}, {"eq", "(1)"}, {"eq", "(2)"},
			{"appendix", ""}, {"eq", "(1)"}, {"h1", "1"}, {"eq", "(1)"}, {"h1", "2"}, {"eq", "(1)"},
		}},
		{"never is document-global", setup{equation: "({n})", reset: ResetNever}, []step{
			{"eq", "(1)"}, {"h1", "1."}, {"eq", "(2)"}, {"h2", "1.1."}, {"eq", "(3)"}, {"h1", "2."}, {"eq", "(4)"},
			{"appendix", ""}, {"eq", "(5)"}, {"h1", "1"}, {"eq", "(6)"},
		}},
		{"kinds are independent", setup{equation: "({n})", reset: ResetNever}, []step{
			{"h1", "1."}, {"eq", "(1)"}, {"fig", "1.1"}, {"fig", "1.2"}, {"eq", "(2)"},
			{"h1", "2."}, {"fig", "2.1"}, {"eq", "(3)"},
		}},
		{"unnumbered h1 does not reset", setup{}, []step{
			{"h1", "1."}, {"eq", "(1.1)"}, {"fig", "1.1"},
			{"h1-", ""}, {"eq", "(1.2)"}, {"fig", "1.2"}, {"h2", "1.1."}, {"eq", "(1.3)"},
			{"h1", "2."}, {"eq", "(2.1)"}, {"fig", "2.1"},
		}},
		{"unnumbered h1 does not reset a pattern without h1", setup{equation: "({n})"}, []step{
			{"h1", "1."}, {"eq", "(1)"}, {"h1-", ""}, {"eq", "(2)"}, {"h1", "2."}, {"eq", "(1)"},
		}},
		{"unnumbered h1 does not reset in the appendix", setup{appendix: "{n:alpha_upper}"}, []step{
			{"appendix", ""}, {"h1", "A"}, {"eq", "(A.1)"},
			{"h1-", ""}, {"eq", "(A.2)"}, {"h2", "A.1."}, {"h1", "B"}, {"eq", "(B.1)"},
		}},
		{"unnumbered deeper headings do not reset", setup{}, []step{
			{"h1", "1."}, {"eq", "(1.1)"}, {"h2-", ""}, {"eq", "(1.2)"}, {"h3-", ""}, {"eq", "(1.3)"},
			{"h4-", ""}, {"eq", "(1.4)"}, {"h5-", ""}, {"eq", "(1.5)"}, {"h6-", ""}, {"eq", "(1.6)"}, {"fig", "1.1"},
		}},
		{"unnumbered headings do not change a counter that never resets", setup{equation: "({n})", reset: ResetNever}, []step{
			{"h1", "1."}, {"eq", "(1)"}, {"h1-", ""}, {"eq", "(2)"}, {"h2-", ""}, {"eq", "(3)"},
			{"appendix", ""}, {"h1-", ""}, {"eq", "(4)"}, {"h2-", ""}, {"eq", "(5)"},
		}},
	})
}

// TestINV_NUM_3 covers INV-NUM-3 and the acceptance item "Inside appendix
// mode the level-1 counter switches".
func TestINV_NUM_3(t *testing.T) {
	runStateCases(t, []stateCase{
		{"default arabic appendix restarts at 1", setup{}, []step{
			{"h1", "1."}, {"h1", "2."}, {"h2", "2.1."},
			{"appendix", ""}, {"h1", "1"}, {"h2", "1.1."}, {"eq", "(1.1)"}, {"h1", "2"}, {"eq", "(2.1)"},
		}},
		{"dependent patterns show the appendix number", setup{appendix: "{n:alpha_upper}"}, []step{
			{"h1", "1."}, {"eq", "(1.1)"},
			{"appendix", ""}, {"h1", "A"}, {"h2", "A.1."}, {"h3", "A.1.1."},
			{"eq", "(A.1)"}, {"fig", "A.1"}, {"h1", "B"}, {"h2", "B.1."}, {"eq", "(B.1)"}, {"fig", "B.1"},
		}},
		{"the style written in h1 is ignored in the appendix only", setup{
			levels:   []string{"{h1:roman}.", "{h1:roman}.{h2:roman_lower}."},
			appendix: "{n:alpha_upper}", equation: "({h1:roman}.{n:roman_lower})",
		}, []step{
			{"h1", "I."}, {"h1", "II."}, {"h2", "II.i."}, {"eq", "(II.i)"},
			// The styles of the other tokens stay.
			{"appendix", ""}, {"h1", "A"}, {"h2", "A.i."}, {"h2", "A.ii."}, {"eq", "(A.i)"}, {"eq", "(A.ii)"},
		}},
		{"a default-style n token also wins", setup{
			levels: []string{"{h1:roman}."}, equation: "({h1:roman}.{n})",
		}, []step{
			{"h1", "I."}, {"appendix", ""}, {"h1", "1"}, {"eq", "(1.1)"},
		}},
		// Dependent patterns take the number and its style, not the
		// literals of the appendix pattern.
		{"appendix literals stay in the appendix number", setup{appendix: "[{n:alpha}]"}, []step{
			{"appendix", ""}, {"h1", "[a]"}, {"h2", "a.1."}, {"eq", "(a.1)"},
		}},
	})
}

// TestINV_NUM_4 covers INV-NUM-4: the displayed number keeps every literal
// of its pattern, including trailing ones; references use it as is.
func TestINV_NUM_4(t *testing.T) {
	runStateCases(t, []stateCase{
		{"trailing dot and parentheses", setup{}, []step{
			{"h1", "1."}, {"h2", "1.1."}, {"eq", "(1.1)"}, {"fig", "1.1"},
		}},
		{"other enclosures and spaces", setup{levels: []string{"§ {h1} –"}, equation: "[ {h1}/{n} ]"}, []step{
			{"h1", "§ 1 –"}, {"eq", "[ 1/1 ]"},
		}},
	})
}

// TestINV_NUM_5 covers the counter part of INV-NUM-5: a display equation is
// numbered unless {-}, with or without a label. An unnumbered equation shows
// no number and does not use one up. A label never reaches this package, so
// the caller's {-} flag is a plain bool here (importing ir would be a cycle:
// ir -> config -> numbering). Parsing of {-} is tested in package md.
func TestINV_NUM_5(t *testing.T) {
	st := newState(t, setup{})
	runSteps(t, st, []step{{"h1", "1."}})
	tests := []struct {
		name       string
		unnumbered bool
		want       string
	}{
		{"first", false, "(1.1)"},
		{"second", false, "(1.2)"},
		{"unnumbered", true, ""},
		{"unnumbered again", true, ""},
		{"next numbered one has no gap", false, "(1.3)"},
	}
	for _, tc := range tests {
		got, err := st.Element("equation", tc.unnumbered)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: number = %q, want %q", tc.name, got, tc.want)
		}
	}

	runStateCases(t, []stateCase{
		{"unnumbered equations change no other counter", setup{}, []step{
			{"h1", "1."}, {"h2", "1.1."}, {"fig", "1.1"},
			{"eq-", ""}, {"fig", "1.2"}, {"h3", "1.1.1."}, {"eq-", ""}, {"h2", "1.2."}, {"eq", "(1.1)"},
			{"eq-", ""}, {"h1", "2."}, {"eq-", ""}, {"eq", "(2.1)"},
		}},
		{"unnumbered equations in the appendix", setup{appendix: "{n:alpha_upper}"}, []step{
			{"h1", "1."}, {"eq", "(1.1)"},
			{"appendix", ""}, {"eq-", ""}, {"h1", "A"}, {"eq-", ""}, {"eq", "(A.1)"}, {"eq-", ""}, {"eq", "(A.2)"},
			{"fig", "A.1"}, {"eq-", ""}, {"h2", "A.1."}, {"h1", "B"}, {"eq-", ""}, {"eq", "(B.1)"},
		}},
		{"unnumbered equations with a counter that never resets", setup{equation: "({n})", reset: ResetNever}, []step{
			{"eq-", ""}, {"eq", "(1)"}, {"h1", "1."}, {"eq-", ""}, {"eq", "(2)"},
			{"appendix", ""}, {"eq-", ""}, {"eq", "(3)"},
		}},
	})
}

// TestHeadingLevelWithoutPattern: a numbered heading deeper than the
// configured levels is E-NUM-LEVEL; the last pattern is never repeated
// (doc 05, INV-NUM-13), in the main part and in an appendix. An unnumbered
// heading of such a level is no error (INV-NUM-1).
func TestHeadingLevelWithoutPattern(t *testing.T) {
	for _, appendix := range []bool{false, true} {
		st := newState(t, setup{levels: []string{"{h1}.", "{h1}.{h2}."}})
		if appendix {
			st.StartAppendix()
		}
		for _, level := range []int{1, 2} {
			if _, err := st.Heading(level, false); err != nil {
				t.Fatalf("appendix %v: Heading(%d): %v", appendix, level, err)
			}
		}
		got, err := st.Heading(3, false)
		if err == nil {
			t.Errorf("appendix %v: Heading(3) = %q, want E-NUM-LEVEL", appendix, got)
		} else if !strings.Contains(err.Error(), "E-NUM-LEVEL") {
			t.Errorf("appendix %v: Heading(3) error %q has no code E-NUM-LEVEL", appendix, err)
		}

		// An unnumbered heading needs no pattern and changes no counter.
		runSteps(t, st, []step{{"eq", "(1.1)"}, {"h3-", ""}, {"eq", "(1.2)"}, {"h2", "1.2."}})
	}
}

// TestInvalidStateInput: a reset rule other than h1 and never, or an element
// kind without config, is an error instead of a silently wrong number.
func TestInvalidStateInput(t *testing.T) {
	t.Run("unknown reset rule", func(t *testing.T) {
		_, err := New(Config{
			Headings: []Pattern{mustParse(t, "{h1}.")},
			Appendix: mustParse(t, "{n}"),
			Elements: map[string]Element{"equation": {Pattern: mustParse(t, "({n})"), ResetOn: Reset("h2")}},
		})
		if err == nil {
			t.Error("New accepted reset_on: h2")
		}
	})
	t.Run("unknown element kind", func(t *testing.T) {
		if got, err := newState(t, setup{}).Element("equatoin", false); err == nil {
			t.Errorf("Element of an unknown kind = %q, want an error", got)
		}
	})
}
