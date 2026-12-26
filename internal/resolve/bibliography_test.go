package resolve

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 030: citations and {bibliography} (doc 03, Context checks; doc 07,
// Reference and citation codes; doc 10, Locale error codes; D-57). The keys are tested
// in citations_test.go, {bibliography} in containers in directives_test.go.

const codeNoBibliography = "E-CITE-NO-BIBLIOGRAPHY"

// bibFile is the value of bibliography in the tests that set it.
var bibFile = "refs.bib"

// bibliographyConfig is testConfig with or without bibliography in pgm.yml.
func bibliographyConfig(t *testing.T, language string, bibliography bool) *config.Resolved {
	t.Helper()
	cfg := testConfig(t, language, nil)
	if bibliography {
		cfg.PGM.Bibliography = &bibFile
	}
	return cfg
}

// Acceptance: citations without {bibliography} are one error, at the first citation.
func TestCitationsNeedBibliography(t *testing.T) {
	const cite = "[@knuth1984; @lamport1994]"
	const table = "| h |\n|---|\n| %s |\n"
	for _, tc := range []struct {
		name string
		src  string
		next string // second content file n.md, if not ""
		want string // position, "" for no error
	}{
		{name: "one citation", src: "Text " + cite + ".\n", want: "m.md:1:6"},
		{name: "several, only the first", src: "Text.\n\nA " + cite + " and [@knuth1984].\n\n[@lamport1994]\n", next: cite + "\n", want: "m.md:3:3"},
		{name: "in the second file", src: "Text.\n", next: "\nText " + cite + "\n", want: "n.md:2:6"},
		{name: "in a heading", src: "# T " + cite + "\n\n[@knuth1984]\n", want: "m.md:1:5"},
		{name: "in a list item", src: "- a\n- " + cite + "\n", want: "m.md:2:3"},
		{name: "in a caption", src: "![C " + cite + "](a.png)\n", want: "m.md:1:5"},
		{name: "in a table cell", src: fmt.Sprintf(table, cite), want: "m.md:3:3"},
		{name: "in emphasis in a div", src: "::: {.note}\n**a " + cite + "**\n:::\n", want: "m.md:2:5"},
		{name: "only in a footnote", src: "x[^1]\n\n[^1]: " + cite + "\n", want: "m.md:3:7"},
		{name: "{bibliography} in text is no directive", src: "a {bibliography} " + cite + "\n", want: "m.md:1:18"},
		{name: "{bibliography} in code is no directive", src: cite + "\n\n```\n{bibliography}\n```\n", want: "m.md:1:1"},

		{name: "{bibliography} after them", src: cite + "\n\n{bibliography}\n"},
		{name: "{bibliography} before them", src: "{bibliography}\n\n" + cite + "\n"},
		{name: "{bibliography} in another file", src: cite + "\n", next: "{bibliography}\n"},
		{name: "{bibliography} in a container", src: cite + "\n\n- a\n\n  {bibliography}\n"},
		{name: "neither", src: "Text.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := []md.File{file("m.md", tc.src)}
			if tc.next != "" {
				files = append(files, file("n.md", tc.next))
			}
			var want []string
			if tc.want != "" {
				want = []string{at(tc.want, codeNoBibliography)}
			}
			_, _, errs := checkFilesWith(t, bibliographyConfig(t, "en", true), twoEntries, files...)
			wantPlaces(t, errs, want)
			wantHints(t, errs)
			for _, e := range errs {
				if !strings.Contains(e.Hint, "{bibliography}") {
					t.Errorf("hint = %q, want to add {bibliography}", e.Hint)
				}
			}
		})
	}
}

// Without bibliography in pgm.yml the keys are the only error of the citations.
func TestCitationsWithoutBibliographyFile(t *testing.T) {
	_, _, errs := checkFilesWith(t, bibliographyConfig(t, "en", false), "", file("m.md", "[@a]\n\n[@b]\n"))
	wantPlaces(t, errs, []string{at("m.md:1:1", CodeUnknownCitation), at("m.md:3:1", CodeUnknownCitation)})
}

// Acceptance: {bibliography} needs bibliography in pgm.yml, which only the first one
// reports. Every later one is an error that names the first, with or without it.
func TestBibliographyDirective(t *testing.T) {
	const missing, first = "pgm.yml", "m.md:3:1" // parts of the messages
	for _, tc := range []struct {
		name string
		set  bool // bibliography in pgm.yml
		src  string
		next string
		want []string
		text []string // text[i] must be part of message i or its hint
	}{
		{name: "one", set: true, src: "Text.\n\n{bibliography}\n"},
		{name: "one, not set", src: "Text.\n\n{bibliography}\n", want: []string{"m.md:3:1"}, text: []string{missing}},
		{name: "second", set: true, src: "Text.\n\n{bibliography}\n\n{bibliography}\n", want: []string{"m.md:5:1"}, text: []string{first}},
		{name: "further ones, other file", set: true, src: "Text.\n\n{bibliography}\n\n{bibliography}\n", next: "{bibliography}\n",
			want: []string{"m.md:5:1", "n.md:1:1"}, text: []string{first, first}},
		{name: "further ones, not set", src: "Text.\n\n{bibliography}\n\n{bibliography}\n", next: "{bibliography}\n",
			want: []string{"m.md:3:1", "m.md:5:1", "n.md:1:1"}, text: []string{missing, first, first}},
		// Unlike {appendix}, it is allowed in containers and counts there.
		{name: "the first in a container", set: true, src: "Text.\n\n::: {.note}\n{bibliography}\n:::\n\n{bibliography}\n",
			want: []string{"m.md:7:1"}, text: []string{"m.md:4:1"}},
		{name: "the second in a container", set: true, src: "Text.\n\n{bibliography}\n\n- a\n\n  > {bibliography}\n",
			want: []string{"m.md:7:5"}, text: []string{first}},
		{name: "in a container, not set", src: "> {bibliography}\n", want: []string{"m.md:1:3"}, text: []string{missing}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := []md.File{file("m.md", tc.src)}
			if tc.next != "" {
				files = append(files, file("n.md", tc.next))
			}
			var want []string
			for _, w := range tc.want {
				want = append(want, at(w, codeDirective))
			}
			_, _, errs := checkFilesWith(t, bibliographyConfig(t, "en", tc.set), "", files...)
			wantPlaces(t, errs, want)
			wantHints(t, errs)
			for i, e := range errs {
				if i < len(tc.text) && !strings.Contains(e.Message+"\n"+e.Hint, tc.text[i]) {
					t.Errorf("message %d = %v, want text %q", i, e, tc.text[i])
				}
				if i < len(tc.text) && tc.text[i] != missing && strings.Contains(e.Message+"\n"+e.Hint, missing) {
					t.Errorf("message %d = %v, want only the error of a repeated directive", i, e)
				}
			}
		})
	}
}

// Acceptance: without language every {bibliography} is E-I18N-LANG, before its other
// error (doc 03, Context checks).
func TestBibliographyNeedsLanguage(t *testing.T) {
	const src = "Text.\n\n{bibliography}\n\n::: {.note}\n  {bibliography}\n:::\n"
	first, second := "m.md:3:1", "m.md:6:3"
	for _, tc := range []struct {
		name, language string
		set            bool
		want           []string
	}{
		{"not set", "", true, []string{at(first, codeLang), at(second, codeLang), at(second, codeDirective)}},
		{"neither language nor bibliography", "", false,
			[]string{at(first, codeLang), at(first, codeDirective), at(second, codeLang), at(second, codeDirective)}},
		{"set", "bg", true, []string{at(second, codeDirective)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, bibliographyConfig(t, tc.language, tc.set), "", file("m.md", src))
			wantPlaces(t, errs, tc.want)
			for _, e := range errs {
				if e.Code == codeLang && !(strings.Contains(e.Message, "{bibliography}") && strings.Contains(e.Hint, "pgm.yml")) {
					t.Errorf("%v: want it to name {bibliography} and to set language in pgm.yml", e)
				}
			}
		})
	}

	t.Run("citations alone need no language", func(t *testing.T) {
		_, _, errs := checkFilesWith(t, bibliographyConfig(t, "", false), twoEntries, file("m.md", "[@knuth1984]\n"))
		wantPlaces(t, errs, nil)
	})
}

// TestINV_REF_5_Bibliography covers INV-REF-5 next to {bibliography}: it uses no entry, so
// an uncited one still gets the warning, and a missing key is still an error, with and
// without {bibliography}.
func TestINV_REF_5_Bibliography(t *testing.T) {
	unused := []string{at("refs.bib:1:1", CodeUnusedEntry), at("refs.bib:5:1", CodeUnusedEntry)}
	for _, tc := range []struct {
		name, src      string
		want, warnings []string
	}{
		{"no citation", "{bibliography}\n", nil, unused},
		{"one entry cited", "[@knuth1984]\n\n{bibliography}\n", nil, unused[1:]},
		{"missing key", "[@knuth1984; @nobody] [@lamport1994]\n\n{bibliography}\n", []string{at("m.md:1:1", CodeUnknownCitation)}, nil},
		{"missing key, no {bibliography}", "[@knuth1984; @lamport1994]\n\n[@nobody]\n",
			[]string{at("m.md:1:1", codeNoBibliography), at("m.md:3:1", CodeUnknownCitation)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, res, errs := checkFilesWith(t, bibliographyConfig(t, "en", true), twoEntries, file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			wantPlaces(t, res.Warnings, tc.warnings)
		})
	}

	// Both errors are at the "["; the docs do not give their order.
	t.Run("the first citation has the missing key", func(t *testing.T) {
		_, _, errs := checkFilesWith(t, bibliographyConfig(t, "en", true), "", file("m.md", "[@nobody]\n"))
		got := places(errs)
		slices.Sort(got)
		if want := []string{at("m.md:1:1", codeNoBibliography), at("m.md:1:1", CodeUnknownCitation)}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q in any order", got, want)
		}
	})
}

// An empty bibliography in pgm.yml counts as not set, for the citations and for
// {bibliography}.
func TestEmptyBibliographyIsNotSet(t *testing.T) {
	empty := ""
	cfg := bibliographyConfig(t, "en", false)
	cfg.PGM.Bibliography = &empty
	_, _, errs := checkFilesWith(t, cfg, "", file("m.md", "[@a]\n"))
	wantPlaces(t, errs, []string{at("m.md:1:1", CodeUnknownCitation)})
	if len(errs) == 1 && !strings.Contains(errs[0].Hint, "bibliography in pgm.yml") {
		t.Errorf("hint = %q, want to set bibliography in pgm.yml", errs[0].Hint)
	}
	_, _, errs = checkFilesWith(t, cfg, "", file("m.md", "{bibliography}\n"))
	wantPlaces(t, errs, []string{at("m.md:1:1", codeDirective)})
}
