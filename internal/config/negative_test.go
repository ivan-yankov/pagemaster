package config

import "testing"

// Tests for task 009 at config level: negative spacing and line_gap are
// config errors (doc 04, Spacing model, INV-STY-4; Config validation
// checklist).

// codeNegative is the doc 04 code for a negative spacing or line_gap. It is
// spelled out here so this file does not depend on the name of the
// constant the implementation adds to errors.go.
const codeNegative = "E-CFG-NEGATIVE"

// negativeCase is one project styles fixture under testdata/config/negative.
// wantStyle "" with reject false means the fixture must be accepted.
type negativeCase struct {
	name      string
	file      string
	reject    bool
	wantStyle string
}

// run loads the fixture and resolves it over the base template. Config
// validation may report the negative value while loading (with a position)
// or in Resolve (on the merged styles); either is accepted, but the error
// must carry E-CFG-NEGATIVE and name the style.
func (c negativeCase) run(t *testing.T) {
	t.Helper()
	styles, err := LoadStyles(fixture("negative", c.file))
	if err == nil {
		_, err = Resolve(Layer{}, Layer{Styles: styles})
	}
	if !c.reject {
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.file, err)
		}
		return
	}
	wantErrorCode(t, err, codeNegative, c.wantStyle)
}

func runNegativeCases(t *testing.T, cases []negativeCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { c.run(t) })
	}
}

var (
	negativeSpacingCases = []negativeCase{
		{name: "before_same", file: "spacing-before_same.yml", reject: true, wantStyle: "aside"},
		{name: "before_other", file: "spacing-before_other.yml", reject: true, wantStyle: "aside"},
		{name: "after_same", file: "spacing-after_same.yml", reject: true, wantStyle: "aside"},
		{name: "after_other", file: "spacing-after_other.yml", reject: true, wantStyle: "aside"},
		{name: "built-in style, em", file: "spacing-builtin-em.yml", reject: true, wantStyle: "h1"},
		{name: "root style, mm", file: "spacing-body-mm.yml", reject: true, wantStyle: "body"},
	}
	negativeLineGapCases = []negativeCase{
		{name: "new style, pt", file: "line-gap.yml", reject: true, wantStyle: "aside"},
		{name: "root style, em", file: "line-gap-body-em.yml", reject: true, wantStyle: "body"},
	}
	zeroCases = []negativeCase{
		{name: "zero spacing and line_gap accepted", file: "zero.yml"},
	}
)

// TestNegativeSpacingRejected (acceptance: "Missing values count as 0;
// negative values are rejected by config validation with E-CFG-NEGATIVE
// (test at config level)"). The "missing = 0" half is tested in package
// style (TestGapMissingValuesAreZero). Zero itself is valid.
func TestNegativeSpacingRejected(t *testing.T) {
	runNegativeCases(t, negativeSpacingCases)
	runNegativeCases(t, zeroCases)
}

// TestNegativeLineGapRejected (acceptance: "A negative line_gap is rejected
// by config validation with E-CFG-NEGATIVE (test at config level)").
func TestNegativeLineGapRejected(t *testing.T) {
	runNegativeCases(t, negativeLineGapCases)
}

// TestINV_STY_4 (config part): negative spacing values and a negative
// line_gap are config errors with E-CFG-NEGATIVE; 0 is allowed. The
// "missing component = 0" part is TestINV_STY_4 in package style.
func TestINV_STY_4(t *testing.T) {
	t.Run("negative spacing", func(t *testing.T) { runNegativeCases(t, negativeSpacingCases) })
	t.Run("negative line_gap", func(t *testing.T) { runNegativeCases(t, negativeLineGapCases) })
	t.Run("zero allowed", func(t *testing.T) { runNegativeCases(t, zeroCases) })
}
