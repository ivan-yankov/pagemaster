package resolve

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 069: the checks when heading numbers are off (doc 05, Heading numbers off;
// doc 07, reference errors; D-75).

// numbersConfig is testConfig with keys of numbering.heading, as they are in layout.yml.
func numbersConfig(t *testing.T, headingKeys string) *config.Resolved {
	t.Helper()
	path := filepath.Join(t.TempDir(), "layout.yml")
	if err := os.WriteFile(path, []byte("numbering:\n  heading: { "+headingKeys+" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	language, parent := "en", "body"
	cfg, err := config.Resolve(config.Layer{}, config.Layer{
		PGM:    &config.PGM{Language: &language},
		Layout: layout,
		Styles: &config.Styles{Styles: map[string]*config.Style{"note": {BasedOn: &parent}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// TestINV_NUM_13_NumbersOff: without numbers no heading outside the appendix is E-NUM-LEVEL,
// whatever its level and the patterns are. A numbered heading in the appendix, which starts at
// the first {appendix}, still needs its pattern.
func TestINV_NUM_13_NumbersOff(t *testing.T) {
	const off, noLevels = "enabled: false", "enabled: false, levels: []"
	const six = "# a\n\n## b\n\n### c\n\n#### d\n\n##### e\n\n###### f\n"
	one := func(src string) []md.File { return []md.File{file("m.md", src)} }
	for _, tc := range []struct {
		name, keys string
		files      []md.File
		want       []string
	}{
		{"deeper than levels", off, one(six), nil},
		{"no patterns", noLevels, one(six), nil},
		{"with {-}", noLevels, one("# a {-}\n\n#### b {#sec:b -}\n"), nil},
		{"in containers", noLevels, one("> # a\n\n::: {.note}\n#### b\n:::\n\n- ## c\n\n::: {.columns n=2}\n### d\n:::\n\n::: {.titlepage}\n# e\n:::\n"), nil},
		{"in two files", noLevels, []md.File{file("m.md", six), file("n.md", six)}, nil},

		{"appendix, levels with a pattern", off, one("#### a\n\n{appendix}\n\n# b\n\n## c\n\n### d\n"), nil},
		{"appendix, deeper level", off, one("#### a\n\n{appendix}\n\n# b\n\n#### c\n\n#### d {-}\n"),
			[]string{at("m.md:7:1", codeLevel)}},
		{"appendix, no patterns", noLevels, one("# a\n\n{appendix}\n\n# b\n\n# c {-}\n\n## d\n"),
			[]string{at("m.md:5:1", codeLevel), at("m.md:9:1", codeLevel)}},
		{"appendix, in containers", off, one("> #### a\n\n{appendix}\n\n> #### b\n\n::: {.note}\n#### c\n:::\n"),
			[]string{at("m.md:5:3", codeLevel), at("m.md:8:1", codeLevel)}},
		{"appendix in the next file", off, []md.File{file("m.md", "#### a\n\n{appendix}\n"), file("n.md", "#### b\n")},
			[]string{at("n.md:1:1", codeLevel)}},

		{"numbers on", "enabled: true", one("# a\n\n#### b\n"), []string{at("m.md:3:1", codeLevel)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, numbersConfig(t, tc.keys), "", tc.files...)
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
		})
	}
}

// TestINV_REF_3_NumbersOff: without numbers every reference to a heading outside the appendix
// is E-REF-UNNUMBERED at the reference. Headings in the appendix, of every level, and other
// elements keep their numbers, so they can be referenced.
func TestINV_REF_3_NumbersOff(t *testing.T) {
	const levels = `, levels: ["{n}", "{n}", "{n}", "{n}", "{n}", "{n}"]`
	one := func(src string) []md.File { return []md.File{file("m.md", src)} }
	for _, tc := range []struct {
		name, keys string
		files      []md.File
		want       []string
		labels     []string // that the messages must name
	}{
		{"every reference", "", one("# a {#sec:a}\n\nSee {@sec:a} and {@sec:a}.\n"),
			[]string{at("m.md:3:5", CodeUnnumbered), at("m.md:3:18", CodeUnnumbered)}, []string{"sec:a", "sec:a"}},
		{"deeper than levels", "", one("##### a {#sec:a}\n\n{@sec:a}\n"), []string{at("m.md:3:1", CodeUnnumbered)}, []string{"sec:a"}},
		{"with {-}, one error", "", one("# a {#sec:a -}\n\n{@sec:a}\n"), []string{at("m.md:3:1", CodeUnnumbered)}, []string{"sec:a"}},
		{"in containers", "", one("> # a {#sec:a}\n\n::: {.note}\n## b {#sec:b}\n:::\n\n{@sec:a} {@sec:b}\n"),
			[]string{at("m.md:7:1", CodeUnnumbered), at("m.md:7:10", CodeUnnumbered)}, []string{"sec:a", "sec:b"}},
		{"forward, from another file and from the appendix", "",
			[]md.File{file("m.md", "{@sec:a}\n"), file("n.md", "# a {#sec:a}\n\n{appendix}\n\n# b\n\n{@sec:a}\n")},
			[]string{at("m.md:1:1", CodeUnnumbered), at("n.md:7:1", CodeUnnumbered)}, []string{"sec:a", "sec:a"}},
		{"label without a reference", "", one("# a {#sec:a}\n"), nil, nil},

		{"appendix, every level", levels,
			one("# x\n\n{@app:a} {@sec:b} {@sec:c} {@sec:d} {@sec:e} {@sec:f}\n\n{appendix}\n\n# a {#app:a}\n\n## b {#sec:b}\n\n" +
				"### c {#sec:c}\n\n#### d {#sec:d}\n\n##### e {#sec:e}\n\n###### f {#sec:f}\n"), nil, nil},
		{"appendix, in a container and the next file", "",
			[]md.File{file("m.md", "{appendix}\n\n::: {.note}\n## a {#sec:a}\n:::\n"), file("n.md", "# b {#app:b}\n\n{@sec:a} {@app:b}\n")}, nil, nil},
		{"appendix with {-}", "", one("{appendix}\n\n# a {#app:a -}\n\n{@app:a}\n"), []string{at("m.md:5:1", CodeUnnumbered)}, []string{"app:a"}},

		{"other elements", "", one("# x\n\n$$ x $$ {#eq:a}\n\n![a](a.png){#fig:a}\n\n![](b.png){#sch:a}\n\n| c |\n|---|\n\n: {#tbl:a}\n\n{@eq:a} {@fig:a} {@sch:a} {@tbl:a}\n"), nil, nil},
		{"wrong kind, no second error", "", one("# a {#eq:a}\n\n{@eq:a}\n"), []string{at("m.md:1:1", CodeLabelKind)}, nil},
		{"unknown label", "", one("# a {#sec:a}\n\n{@sec:b}\n"), []string{at("m.md:3:1", CodeUnknownLabel)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, numbersConfig(t, "enabled: false"+tc.keys), "", tc.files...)
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
			for i, label := range tc.labels {
				if i < len(errs) && !strings.Contains(errs[i].Message, `"`+label+`"`) {
					t.Errorf("message %q does not name the label %q", errs[i].Message, label)
				}
			}
		})
	}
}
