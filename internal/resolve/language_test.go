package resolve

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Without language, every element that prints a locale word is E-I18N-LANG at
// that element, and nothing else is (doc 10). {toc}: TestTOCNeedsLanguage.
func TestLabelsNeedLanguage(t *testing.T) {
	const table = "| a |\n|---|\n\n"
	const numbersOnly = `refs: { heading: "§ {number}", appendix: "{number}", figure: "{number}" }`
	for _, tc := range []struct {
		name, refs, src string
		want            []string
	}{
		{name: "figure, scheme and table", src: "![a](a.png)\n\n![](a.png)\n\n![b](a.png){#sch:b}\n\n" + table + ": c\n\n" + table,
			want: []string{at("m.md:1:1", codeLang), at("m.md:3:1", codeLang), at("m.md:5:1", codeLang), at("m.md:7:1", codeLang), at("m.md:12:1", codeLang)}},
		{name: "in containers", src: "- ![a](a.png)\n\n> ![b](a.png)\n",
			want: []string{at("m.md:1:3", codeLang), at("m.md:3:3", codeLang)}},
		{name: "unnumbered ones", src: "![a](a.png){-}\n\n![b](a.png){#sch:b -}\n\n" + table + ": c {-}\n"},
		{name: "equations", src: "$$ x $$ {#eq:a}\n\n$$ y $$\n\n{@eq:a}\n"},

		{name: "appendix headings", src: "# a\n\n{appendix}\n\n# b {-}\n\n# c\n\n## d\n\n# e {#app:e}\n",
			want: []string{at("m.md:7:1", codeLang), at("m.md:11:1", codeLang)}},

		{name: "references with a word", src: "# a {#sec:a}\n\n{@sec:a} and {@sec:a}\n",
			want: []string{at("m.md:3:1", codeLang), at("m.md:3:14", codeLang)}},
		{name: "element and reference", src: "{@fig:a}\n\n![a](a.png){#fig:a}\n",
			want: []string{at("m.md:1:1", codeLang), at("m.md:3:1", codeLang)}},
		{name: "references without a word", refs: numbersOnly, src: "# a {#sec:a}\n\n{@sec:a}\n"},
		{name: "a word only in the format of the kind", refs: numbersOnly,
			src:  "{@fig:a} {@tbl:b}\n\n![a](a.png){#fig:a}\n\n" + table + ": b {#tbl:b}\n",
			want: []string{at("m.md:1:10", codeLang), at("m.md:3:1", codeLang), at("m.md:5:1", codeLang)}},
		{name: "an appendix has a format of its own", refs: `refs: { heading: "{number}" }`,
			src:  "{appendix}\n\n# a {#app:a}\n\n## b {#sec:b}\n\n{@app:a} {@sec:b}\n",
			want: []string{at("m.md:3:1", codeLang), at("m.md:7:1", codeLang)}},
		{name: "equation format with a word", refs: `refs: { equation: "{name} {number}" }`, src: "$$ x $$ {#eq:a}\n\n{@eq:a}\n",
			want: []string{at("m.md:3:1", codeLang)}},

		{name: "a reference with another error", src: "# a {#sec:a -}\n\n{@sec:a} {@sec:none} {@fig:b}\n\n![b](a.png){#fig:b -}\n",
			want: []string{at("m.md:3:1", CodeUnnumbered), at("m.md:3:10", CodeUnknownLabel), at("m.md:3:22", CodeUnnumbered)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, refsConfig(t, tc.refs, ""), "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			for _, e := range errs {
				if e.Code == codeLang && !(strings.Contains(e.Hint, "language") && strings.Contains(e.Hint, "pgm.yml")) {
					t.Errorf("hint = %q, want to set language in pgm.yml", e.Hint)
				}
			}
			// With a language only the other errors are left.
			_, _, errs = checkFilesWith(t, refsConfig(t, tc.refs, "bg"), "", file("m.md", tc.src))
			for _, e := range errs {
				if e.Code == codeLang {
					t.Errorf("with a language: %v", e)
				}
			}
		})
	}
}

// refsConfig is the base configuration with a language, "" for none, and with
// layout, the source of a layout.yml.
func refsConfig(t *testing.T, layout, language string) *config.Resolved {
	t.Helper()
	path := filepath.Join(t.TempDir(), "layout.yml")
	if err := os.WriteFile(path, []byte(layout), 0o644); err != nil {
		t.Fatal(err)
	}
	l, err := config.LoadLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	layer := config.Layer{PGM: &config.PGM{}, Layout: l}
	if language != "" {
		layer.PGM.Language = &language
	}
	cfg, err := config.Resolve(config.Layer{}, layer)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
