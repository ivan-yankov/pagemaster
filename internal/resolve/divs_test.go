package resolve

import (
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 048: classes and keys of fenced divs (doc 03, Classes and
// keys). The effect of a wrong div on {colbreak} is in directives_test.go.

// divCase is the attribute set of a div and the codes of its errors, all at
// the opening fence.
type divCase struct {
	attrs string
	codes []string // sorted: doc 03 gives no order at one position
	text  string   // part of the errors, if not ""
}

func runDivs(t *testing.T, styles string, tests []divCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.attrs, func(t *testing.T) {
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, "", styles))
			_, _, errs := checkFilesWith(t, cfg, "", file("m.md", "Text.\n\n::: "+tc.attrs+"\nx\n:::\n"))
			var want []string
			for _, code := range tc.codes {
				want = append(want, at("m.md:3:1", code))
			}
			slices.SortStableFunc(errs, func(a, b *config.Error) int { return strings.Compare(a.Code, b.Code) })
			wantPlaces(t, errs, want)
			wantHints(t, errs)
			if !strings.Contains(errs.Error(), tc.text) {
				t.Errorf("errors do not contain %q:\n%v", tc.text, errs)
			}
		})
	}
}

// Acceptance: built-in classes and the styles of the project are accepted.
func TestDivClassKnown(t *testing.T) {
	runDivs(t, testStyles, []divCase{
		{attrs: "{.titlepage}"}, {attrs: "{.abstract}"}, {attrs: "{.columns n=2}"}, {attrs: "{.note}"}, {attrs: "{.firm}"},
		{attrs: "{.quote}"}, // every merged style counts
	})
	t.Run("style of the template", func(t *testing.T) {
		cfg := yamlConfig(t, yamlLayer(t, "", testStyles), config.Layer{})
		_, _, errs := checkFilesWith(t, cfg, "", file("m.md", "::: {.note}\nx\n:::\n"))
		wantPlaces(t, errs, nil)
	})
}

// Acceptance: a div has exactly one known class; at most one class error.
func TestDivClass(t *testing.T) {
	class := []string{codeDivClass}
	runDivs(t, testStyles, []divCase{
		{"{k=v}", class, ""},
		{"{.note .solid}", class, ""},
		{"{.columns .note n=2}", class, ""},
		{"{.a .b}", class, ""},
		{"{.note .note}", class, ""},
		{"{.a .a .a}", class, ""},
		{"{.columns .columns n=2}", class, ""},
		{"{.typo}", class, "typo"},
		{"{.notes}", class, `did you mean "note"?`},
		{"{.abstrct}", class, `did you mean "abstract"?`},
		{"{.colums n=2}", class, `did you mean "columns"?`},
		{"{.Note}", class, ""}, // case-sensitive
	})
	t.Run("no suggestion for a far name", func(t *testing.T) {
		_, _, errs := checkFiles(t, "", file("m.md", "::: {.nosuchstyle}\nx\n:::\n"))
		wantPlaces(t, errs, []string{at("m.md:1:1", codeDivClass)})
		wantNoSuggestion(t, errs)
	})
}

// Acceptance: `.columns` needs an n of digits only, 2 or more, and columns that fit
// (columns_limit_test.go); no other class uses a key. One key error for each wrong key name.
func TestDivKeys(t *testing.T) {
	key := []string{codeDivKey}
	tests := []divCase{
		{attrs: "{.columns n=3}"}, {attrs: "{.columns n=6}"}, // the most on a4 (INV-PAGE-7)
		{attrs: "{.columns n=02}"}, // as start=007 of {pages}
		{attrs: "{n=2 .columns}"},
		{"{.columns}", key, ""},
		{"{.columns N=2}", []string{codeDivKey, codeDivKey}, ""},
		{"{.columns n=2 width=3}", key, "width"},
		{"{.columns width=3}", []string{codeDivKey, codeDivKey}, "width"}, // unused width, missing n
		{"{.columns n=2 n=3}", key, ""},
		{"{.columns n=0 n=1 n=x}", key, ""}, // the values are not checked
		{"{.columns n=2 w=1 w=2}", key, ""},
		{"{.abstract n=2}", key, ""},
		{"{.abstract n=2 n=3}", key, ""},
		{"{.note a=1 b=2}", []string{codeDivKey, codeDivKey}, ""},
	}
	for _, n := range []string{"0", "1", "01", "-2", "+2", "2.5", "x", "", "2x", "\"2\"", "٢"} {
		tests = append(tests, divCase{"{.columns n=" + n + "}", key, ""})
	}
	// Too many for the width (D-64), up to the largest 64-bit signed integer. Above that the
	// number itself is too large, and the error names this cause.
	tests = append(tests,
		divCase{"{.columns n=12}", key, "12"},
		divCase{"{.columns n=9223372036854775807}", key, "9223372036854775807"},
		divCase{"{.columns n=9223372036854775808}", key, "too large"},
		divCase{"{.columns n=99999999999999999999999}", key, "too large"})
	runDivs(t, testStyles, tests)
}

// Acceptance: when the class is in error, only repeated keys are checked.
func TestDivClassAndKeys(t *testing.T) {
	both := []string{codeDivClass, codeDivKey}
	runDivs(t, testStyles, []divCase{
		{"{.typo n=1 k=v}", []string{codeDivClass}, ""},
		{"{.columns .note n=1 k=v}", []string{codeDivClass}, ""},
		{"{.typo k=1 k=2}", both, ""},
		{"{k=1 k=2}", both, ""},
		{"{.a .b k=1 k=2 k=3 j=1}", both, ""},
		{"{.a .a k=1 k=2 j=1 j=2}", []string{codeDivClass, codeDivKey, codeDivKey}, ""},
	})
}

// Acceptance: a user style named columns does not change `.columns`.
func TestDivStyleNamedColumns(t *testing.T) {
	runDivs(t, "styles:\n  columns: { based_on: body }\n  child: { based_on: columns }\n", []divCase{
		{attrs: "{.columns n=2}"},
		{attrs: "{.child}"},
		{"{.columns}", []string{codeDivKey}, ""},
		{"{.columns n=1}", []string{codeDivKey}, ""},
		{"{.child n=2}", []string{codeDivKey}, ""},
	})
}

// Acceptance: divs in every container are checked, each at its own fence.
func TestNestedDivs(t *testing.T) {
	runContext(t, []contextCase{
		{name: "in a valid div", src: "::: {.note}\n  ::: {.a .b}\n  x\n  :::\n:::\n", want: []string{at("m.md:2:3", codeDivClass)}},
		{name: "in a wrong div", src: "::: {.typo}\n::: {.columns n=2 n=3}\n::: {k=v}\nx\n:::\n:::\n:::\n",
			want: []string{at("m.md:1:1", codeDivClass), at("m.md:2:1", codeDivKey), at("m.md:3:1", codeDivClass)}},
		{name: "in an item", src: "- a\n\n  ::: {.note .note}\n  x\n  :::\n", want: []string{at("m.md:3:3", codeDivClass)}},
		{name: "in a blockquote", src: "> ::: {.columns}\n> x\n> :::\n", want: []string{at("m.md:1:3", codeDivKey)}},
		{name: "in the next file", src: "Text.\n", next: "::: {.typo}\n:::\n", want: []string{at("n.md:1:1", codeDivClass)}},
	})
}

// Acceptance: all errors are reported together, in document order with the
// other errors of Check.
func TestContextErrorsInDocumentOrder(t *testing.T) {
	runContext(t, []contextCase{{
		name:   "all kinds",
		layout: testLayouts,
		src: "{@sec:x}\n\n" + // 1
			"::: {.typo}\n{pagebreak}\n\n{@sec:y}\n:::\n\n" + // 3, 4, 6
			"{colbreak}\n\n" + // 9
			"#### Deep\n\n" + // 11
			"{layout nosuch}\n\n" + // 13
			"{continue}\n\n" + // 15
			"{appendix}\n\n" + // 17
			"::: {.columns}\nx\n:::\n", // 19
		next: "[@nokey]\n\n{appendix}\n\n# B {#sec:b}\n\n::: {.solid}\n{colbreak}\n:::\n",
		want: []string{
			at("m.md:1:1", CodeUnknownLabel),
			at("m.md:3:1", codeDivClass),
			"m.md:4:1",
			at("m.md:6:1", CodeUnknownLabel),
			"m.md:9:1",
			at("m.md:11:1", codeLevel),
			"m.md:13:1",
			at("m.md:15:1", CodeContinue),
			at("m.md:19:1", codeDivKey),
			at("n.md:1:1", CodeUnknownCitation),
			"n.md:3:1",
			at("n.md:5:1", CodeLabelKind),
			"n.md:8:1",
		},
	}})
}
