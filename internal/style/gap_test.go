package style

import (
	"runtime"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 009: spacing gap resolver (doc 04, Spacing model,
// INV-STY-4, INV-STY-5 API part, INV-STY-6, D-18). Styles here stand for
// resolved styles, so every length is already in pt (INV-CFG-3).

// pt returns a pointer to a length in pt.
func pt(v float64) *config.Length {
	return &config.Length{Value: v, Unit: config.UnitPt}
}

// sp builds a spacing; a nil argument leaves the field unset.
func sp(beforeSame, beforeOther, afterSame, afterOther *config.Length) *config.Spacing {
	return &config.Spacing{
		BeforeSame: beforeSame, BeforeOther: beforeOther,
		AfterSame: afterSame, AfterOther: afterOther,
	}
}

func kind(k string) *string { return &k }

// named returns a paragraph style with the given spacing.
func named(name string, s *config.Spacing) Named {
	return Named{Name: name, Style: &config.Style{Kind: kind("paragraph"), Spacing: s}}
}

// box returns a box style with the given spacing.
func box(name string, s *config.Spacing) Named {
	return Named{Name: name, Style: &config.Style{
		Kind: kind("box"), Spacing: s,
		Border: &config.Border{Width: pt(0.5)}, Padding: pt(2), Valign: kind("top"),
	}}
}

// withLineGap returns a copy of n whose style has the given line_gap.
func withLineGap(n Named, gap *config.Length) Named {
	s := *n.Style
	s.LineGap = gap
	return Named{Name: n.Name, Style: &s}
}

// gapCase is one Gap call with the expected result in pt.
type gapCase struct {
	name string
	a, b Named
	want float64
}

func runGapCases(t *testing.T, cases []gapCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checkGap(t, Gap(c.a, c.b), c.want)
		})
	}
}

// checkGap fails unless got is exactly want pt.
func checkGap(t *testing.T, got config.Length, want float64) {
	t.Helper()
	if got.Unit != config.UnitPt || got.Value != want {
		t.Errorf("gap = %v%s, want %vpt", got.Value, got.Unit, want)
	}
}

// Distractor values: the *_same fields are large so that using them by
// mistake changes the result visibly.
var (
	bodyAfter4  = named("body", sp(pt(100), pt(0), pt(100), pt(4)))
	h1Before18  = named("h1", sp(pt(100), pt(18), pt(100), pt(8)))
	figBefore18 = named("figure", sp(pt(100), pt(18), pt(100), pt(12)))
	codeBox     = box("code", sp(pt(100), pt(6), pt(100), pt(3)))
	titleBox    = box("titlepage", sp(pt(100), pt(1), pt(100), pt(9)))
)

var plainSumCases = []gapCase{
	{"body then h1", bodyAfter4, h1Before18, 22},
	{"body then figure", bodyAfter4, figBefore18, 22},
	{"paragraph then box", bodyAfter4, codeBox, 10},
	{"box then paragraph", codeBox, h1Before18, 21},
	{"box then box", codeBox, titleBox, 4},
	{"figure then body", figBefore18, bodyAfter4, 12},
}

// TestGapPlainSum (acceptance: "body(after_other=4pt) then
// h1(before_other=18pt) gives exactly 22pt; body(after_other=4pt) then
// figure(before_other=18pt) also gives exactly 22pt (plain sum, D-18)").
// The kind of A or B does not matter, so box pairs are included.
func TestGapPlainSum(t *testing.T) {
	runGapCases(t, plainSumCases)
}

// TestGapIgnoresLineGap (acceptance: "A non-zero line_gap on A or B does
// not change the result of style.Gap(a, b)").
func TestGapIgnoresLineGap(t *testing.T) {
	for _, c := range []struct {
		name   string
		a, b   Named
		gA, gB *config.Length
	}{
		{"line_gap on A", bodyAfter4, h1Before18, pt(5), nil},
		{"line_gap on B", bodyAfter4, h1Before18, nil, pt(7)},
		{"line_gap on both", bodyAfter4, figBefore18, pt(3), pt(2.09)},
		{"line_gap on both, same style", bodyAfter4, bodyAfter4, pt(2.09), pt(2.09)},
		{"line_gap on box and paragraph", codeBox, bodyAfter4, pt(1), pt(4)},
	} {
		t.Run(c.name, func(t *testing.T) {
			want := Gap(c.a, c.b)
			a, b := c.a, c.b
			if c.gA != nil {
				a = withLineGap(a, c.gA)
			}
			if c.gB != nil {
				b = withLineGap(b, c.gB)
			}
			got := Gap(a, b)
			if got != want {
				t.Errorf("gap with line_gap = %v, without = %v; line_gap must not change it", got, want)
			}
			// Guard against a stub that ignores everything.
			plain := c.a.Style.Spacing.AfterOther.Value + c.b.Style.Spacing.BeforeOther.Value
			if c.a.Name == c.b.Name {
				plain = c.a.Style.Spacing.AfterSame.Value + c.b.Style.Spacing.BeforeSame.Value
			}
			checkGap(t, got, plain)
		})
	}
}

// TestGapSameVersusOther (acceptance: "Same style uses *_same, different
// style uses *_other; identity is by style name, not property equality").
func TestGapSameVersusOther(t *testing.T) {
	runGapCases(t, sameVersusOtherCases())
}

func sameVersusOtherCases() []gapCase {
	spacing := func() *config.Spacing { return sp(pt(1), pt(10), pt(2), pt(20)) }
	p := named("body", spacing())
	twin := named("twin", spacing()) // same properties, different name
	sameNameCopy := named("body", spacing())
	return []gapCase{
		{"same style uses after_same + before_same", p, p, 2 + 1},
		{"same name, separate values, uses *_same", p, sameNameCopy, 2 + 1},
		{"equal properties, different names, uses *_other", p, twin, 20 + 10},
		{"different names, reverse order, uses *_other", twin, p, 20 + 10},
		{"same box style uses *_same", codeBox, codeBox, 100 + 100},
	}
}

// TestGapMissingValuesAreZero (acceptance: "Missing values count as 0";
// the negative half is TestNegativeSpacingRejected in package config).
func TestGapMissingValuesAreZero(t *testing.T) {
	runGapCases(t, missingCases)
}

var missingCases = []gapCase{
	{"no spacing on A or B", named("a", nil), named("b", nil), 0},
	{"no spacing on A", named("a", nil), named("b", sp(nil, pt(5), nil, nil)), 5},
	{"no spacing on B", named("a", sp(nil, nil, nil, pt(3))), named("b", nil), 3},
	{"empty spacing on both", named("a", sp(nil, nil, nil, nil)), named("b", sp(nil, nil, nil, nil)), 0},
	{"after_other missing", named("a", sp(pt(9), pt(9), pt(9), nil)), named("b", sp(pt(9), pt(4), pt(9), pt(9))), 4},
	{"before_other missing", named("a", sp(pt(9), pt(9), pt(9), pt(6))), named("b", sp(pt(9), nil, pt(9), pt(9))), 6},
	{"after_same missing", named("s", sp(pt(2), pt(9), nil, pt(9))), named("s", sp(pt(2), pt(9), nil, pt(9))), 2},
	{"before_same missing", named("s", sp(nil, pt(9), pt(7), pt(9))), named("s", sp(nil, pt(9), pt(7), pt(9))), 7},
}

// TestGapPanicsOnNonPt: Gap takes resolved styles only, so a spacing length
// it uses in a unit other than pt is a programming error (INV-CFG-3) and
// panics. In each case the other lengths are unset or in pt.
func TestGapPanicsOnNonPt(t *testing.T) {
	runNonPtPanicCases(t)
}

func runNonPtPanicCases(t *testing.T) {
	t.Helper()
	em := &config.Length{Value: 1.5, Unit: config.UnitEm}
	mm := &config.Length{Value: 2, Unit: config.UnitMM}
	zeroEm := &config.Length{Value: 0, Unit: config.UnitEm}
	for _, c := range []struct {
		name string
		a, b Named
	}{
		{"after_other in em", named("a", sp(nil, nil, nil, em)), named("b", nil)},
		{"before_other in em", named("a", nil), named("b", sp(nil, em, nil, nil))},
		{"after_same in em", named("s", sp(nil, nil, em, nil)), named("s", nil)},
		{"before_same in em", named("s", nil), named("s", sp(em, nil, nil, nil))},
		{"after_other in mm, before_other in pt", named("a", sp(nil, nil, nil, mm)), named("b", sp(nil, pt(4), nil, nil))},
		{"before_other in mm, after_other in pt", named("a", sp(nil, nil, nil, pt(4))), named("b", sp(nil, mm, nil, nil))},
		{"zero value in em", named("a", sp(nil, nil, nil, zeroEm)), named("b", nil)},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got config.Length
			defer func() {
				switch p := recover().(type) {
				case nil:
					t.Errorf("Gap returned %v%s, want a panic for a non-pt length", got.Value, got.Unit)
				case runtime.Error:
					t.Errorf("Gap panicked with a runtime error, want a deliberate panic: %v", p)
				}
			}()
			got = Gap(c.a, c.b)
		})
	}
}

// gapsCase is one Gaps call over a sequence of style names.
type gapsCase struct {
	name  string
	names []string
	want  []float64
}

// sequenceStyles are resolved styles for the Gaps tests. Every style has a
// large before_*: if Gaps added a leading gap for the first block, it would
// show up.
var sequenceStyles = map[string]*config.Style{
	"body":   {Kind: kind("paragraph"), Spacing: sp(pt(50), pt(60), pt(6), pt(4))},
	"h1":     {Kind: kind("paragraph"), Spacing: sp(pt(70), pt(18), pt(80), pt(8))},
	"figure": {Kind: kind("paragraph"), Spacing: sp(pt(90), pt(12), pt(95), pt(12))},
	"code": {Kind: kind("box"), Spacing: sp(pt(40), pt(6), pt(1), pt(3)),
		Border: &config.Border{Width: pt(0.5)}, Padding: pt(2), Valign: kind("top")},
}

var gapsCases = []gapsCase{
	{"empty sequence", nil, nil},
	{"single block has no gap", []string{"h1"}, nil},
	{"two blocks, one gap", []string{"body", "h1"}, []float64{4 + 18}},
	{"same style twice", []string{"body", "body"}, []float64{6 + 50}},
	{"mixed sequence", []string{"h1", "body", "body", "figure", "code", "code", "body"},
		[]float64{8 + 60, 6 + 50, 4 + 12, 12 + 6, 1 + 40, 3 + 60}},
}

// runGapsCases checks that Gaps returns one gap per boundary (len(names)-1,
// none before the first block) and that each equals Gap of that pair.
func runGapsCases(t *testing.T, cases []gapsCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Gaps(sequenceStyles, c.names)
			if err != nil {
				t.Fatalf("Gaps(%v): unexpected error: %v", c.names, err)
			}
			if len(got) != len(c.want) {
				t.Fatalf("Gaps(%v) returned %d gaps %v, want %d (one per boundary, none before the first block)",
					c.names, len(got), got, len(c.want))
			}
			for i, g := range got {
				checkGap(t, g, c.want[i])
				a := Named{Name: c.names[i], Style: sequenceStyles[c.names[i]]}
				b := Named{Name: c.names[i+1], Style: sequenceStyles[c.names[i+1]]}
				if pair := Gap(a, b); g != pair {
					t.Errorf("gap %d = %v, Gap(%s, %s) = %v; Gaps must use Gap", i, g, a.Name, b.Name, pair)
				}
			}
		})
	}
}

// TestGapsFirstBlockHasNoLeadingGap (acceptance: "First element of a
// sequence has no leading gap").
func TestGapsFirstBlockHasNoLeadingGap(t *testing.T) {
	runGapsCases(t, gapsCases)
}

// TestGapsUnknownStyle: a name that is not in the resolved styles is an
// error, not a silent 0pt gap.
func TestGapsUnknownStyle(t *testing.T) {
	for _, names := range [][]string{
		{"body", "nosuch"},
		{"nosuch", "body"},
		{"nosuch"},
	} {
		if _, err := Gaps(sequenceStyles, names); err == nil {
			t.Errorf("Gaps(%v): want an error for the unknown style", names)
		}
	}
}

// builtinStyles are the built-in style names of doc 04 ("Built-in style
// names").
var builtinStyles = []string{
	"body", "h1", "h2", "h3", "h4", "h5", "h6", "list_item", "caption",
	"equation", "figure", "table", "table_header", "table_cell", "code",
	"quote", "footnote", "header", "footer", "toc_title", "toc_1", "toc_2",
	"toc_3", "bibliography", "titlepage", "abstract",
}

// TestGapBaseTemplateAllPairsPositive (acceptance: "With the base template,
// style.Gap is greater than 0pt for every ordered pair of built-in styles
// (table-driven test over all pairs)"). The table is every ordered pair
// (A, B) of built-in styles, A == B included (rel = same), D-21.
func TestGapBaseTemplateAllPairsPositive(t *testing.T) {
	r, err := config.Resolve(config.Layer{}, config.Layer{})
	if err != nil {
		t.Fatalf("config.Resolve with the base template: %v", err)
	}
	type pair struct{ a, b string }
	var table []pair
	for _, a := range builtinStyles {
		if r.Styles[a] == nil {
			t.Fatalf("base template has no built-in style %q", a)
		}
		for _, b := range builtinStyles {
			table = append(table, pair{a, b})
		}
	}
	for _, p := range table {
		g := Gap(Named{Name: p.a, Style: r.Styles[p.a]}, Named{Name: p.b, Style: r.Styles[p.b]})
		if g.Unit != config.UnitPt || !(g.Value > 0) {
			t.Errorf("Gap(%s, %s) = %v%s, want > 0pt", p.a, p.b, g.Value, g.Unit)
		}
	}
}

// TestINV_STY_4 (style part): a missing spacing component counts as 0. The
// negative half (E-CFG-NEGATIVE, including line_gap) is TestINV_STY_4 in
// package config.
func TestINV_STY_4(t *testing.T) {
	runGapCases(t, missingCases)
}

// TestINV_STY_5 (API part): the first block of a flow gets no leading gap;
// Gaps returns only the gaps between blocks. Dropping gaps at page and
// column breaks is Typst's weak spacing (verified in backlog 003) and is not
// tested here.
func TestINV_STY_5(t *testing.T) {
	runGapsCases(t, gapsCases)
}

// TestINV_STY_6 (Gap contract part): Gap returns the plain sum
// A.after_<rel> + B.before_<rel> of the resolved styles, for same and
// other, and panics on a length that is not in pt. The "exactly one v per
// boundary" part of the invariant belongs to task 023 and is not tested
// here.
func TestINV_STY_6(t *testing.T) {
	t.Run("plain sum", func(t *testing.T) { runGapCases(t, plainSumCases) })
	t.Run("same versus other", func(t *testing.T) { runGapCases(t, sameVersusOtherCases()) })
	t.Run("panic on non-pt", runNonPtPanicCases)
}
