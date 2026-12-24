package resolve

import (
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 024 (D-46): numbered headings without a pattern and {toc}
// without a language.

const (
	codeLevel = "E-NUM-LEVEL"
	codeLang  = "E-I18N-LANG"
)

// TestINV_NUM_13: a numbered heading of a level without a pattern is an error
// at the heading, one for each heading.
func TestINV_NUM_13(t *testing.T) {
	const six = "# a\n\n## b\n\n### c\n\n#### d\n\n##### e\n\n###### f\n"
	for _, tc := range []struct {
		name   string
		levels []string // nil: the three patterns of the base template
		src    string
		want   []string
	}{
		{"levels with a pattern", nil, "# a\n\n## b\n\n### c\n", nil},
		{"deeper levels", nil, six, []string{at("m.md:7:1", codeLevel), at("m.md:9:1", codeLevel), at("m.md:11:1", codeLevel)}},
		{"same level twice", nil, "#### a\n\n#### b\n", []string{at("m.md:1:1", codeLevel), at("m.md:3:1", codeLevel)}},
		{"unnumbered", nil, "#### a {-}\n\n###### b {#sec:b -}\n", nil},
		{"in a container", nil, "> #### a\n\n::: {.note}\n#### b\n:::\n", []string{at("m.md:1:3", codeLevel), at("m.md:4:1", codeLevel)}},
		{"in document order with other errors", nil, "{@sec:x}\n\n#### a\n\n{@sec:y}\n",
			[]string{at("m.md:1:1", CodeUnknownLabel), at("m.md:3:1", codeLevel), at("m.md:5:1", CodeUnknownLabel)}},
		{"six patterns", []string{"{n}", "{n}", "{n}", "{n}", "{n}", "{n}"}, six, nil},
		{"one pattern", []string{"{n}"}, "# a\n\n## b\n", []string{at("m.md:3:1", codeLevel)}},
		{"no patterns", []string{}, "# a\n\n# b {-}\n", []string{at("m.md:1:1", codeLevel)}},
		{"appendix, no patterns", []string{}, "{appendix}\n\n# a\n\n# b {-}\n", []string{at("m.md:3:1", codeLevel)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, testConfig(t, "en", tc.levels), "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			for _, e := range errs {
				if e.Code == codeLevel && !(strings.Contains(e.Hint, "numbering.heading.levels") && strings.Contains(e.Hint, "{-}")) {
					t.Errorf("hint = %q, want both ways to fix it (doc 05)", e.Hint)
				}
			}
		})
	}
}

// Acceptance: {toc} without language is E-I18N-LANG at the directive. Without
// {toc} nothing is reported (doc 10).
func TestTOCNeedsLanguage(t *testing.T) {
	const src = "# a\n\n{toc}\n\n::: {.note}\n  {toc}\n:::\n"
	for _, tc := range []struct {
		name, language, src string
		want                []string
	}{
		{"not set", "", src, []string{at("m.md:3:1", codeLang), at("m.md:6:3", codeLang)}},
		{"set", "bg", src, nil},
		{"no element with a label", "", "# a\n\ntext\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, testConfig(t, tc.language, nil), "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			for _, e := range errs {
				if !strings.Contains(e.Hint, "language") || !strings.Contains(e.Hint, "pgm.yml") {
					t.Errorf("hint = %q, want to set language in pgm.yml", e.Hint)
				}
			}
		})
	}
}

// testConfig returns the base configuration with a language, "" for none, with
// other heading patterns unless levels is nil, and with a style "note" for the
// fenced divs of the test sources.
func testConfig(t *testing.T, language string, levels []string) *config.Resolved {
	t.Helper()
	parent := "body"
	layer := config.Layer{
		PGM:    &config.PGM{},
		Styles: &config.Styles{Styles: map[string]*config.Style{"note": {BasedOn: &parent}}},
	}
	if language != "" {
		layer.PGM.Language = &language
	}
	if levels != nil {
		layer.Layout = &config.Layout{Numbering: &config.Numbering{Heading: &config.HeadingNumbering{Levels: levels}}}
	}
	cfg, err := config.Resolve(config.Layer{}, layer)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
