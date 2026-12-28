package resolve

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 048: directives in their context (doc 03, Context checks; doc
// 06, INV-PAGE-6 and INV-PAGE-7). The checks of fenced divs are in
// divs_test.go.

// The doc 03 codes are spelled out here, so the tests do not depend on the
// names of constants.
const (
	codeDirective = "E-SRC-DIRECTIVE"
	codeDivClass  = "E-SRC-DIV-CLASS"
	codeDivKey    = "E-SRC-DIV-KEY"
)

// testStyles has a plain style, a keep_together style and one that inherits
// keep_together.
const testStyles = `styles:
  note: { based_on: body }
  solid: { based_on: body, keep_together: true }
  firm: { based_on: solid }
  loose: { based_on: solid, keep_together: false }
`

// testLayouts has page layouts for documents whose own layout has one column.
const testLayouts = `layout:
  page_layouts:
    wide: { columns: 3 }
    single: { columns: 1 }
    plain:
`

// twoColumns is testLayouts for a document with two columns.
var twoColumns = strings.Replace(testLayouts, "layout:\n", "layout:\n  columns: 2\n", 1)

// yamlLayer loads the sources of a layout.yml and a styles.yml, "" for none.
func yamlLayer(t *testing.T, layout, styles string) config.Layer {
	t.Helper()
	dir := t.TempDir()
	write := func(name, src string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	var l config.Layer
	var err error
	if layout != "" {
		if l.Layout, err = config.LoadLayout(write("layout.yml", layout)); err != nil {
			t.Fatal(err)
		}
	}
	if styles != "" {
		if l.Styles, err = config.LoadStyles(write("styles.yml", styles)); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// yamlConfig resolves the base template with the layers and the language en.
func yamlConfig(t *testing.T, template, project config.Layer) *config.Resolved {
	t.Helper()
	language := "en"
	project.PGM = &config.PGM{Language: &language}
	cfg, err := config.Resolve(template, project)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// contextCase is a document and the wanted errors. In want a position without
// a code stands for E-SRC-DIRECTIVE.
type contextCase struct {
	name   string
	layout string // layout.yml
	styles string // styles.yml; "" = testStyles
	src    string
	next   string // second content file n.md, if not ""
	bib    bool   // pgm.yml sets bibliography
	want   []string
	text   []string // text[i] must be part of message i or its hint
}

func runContext(t *testing.T, tests []contextCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.styles == "" {
				tc.styles = testStyles
			}
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, tc.layout, tc.styles))
			if tc.bib {
				cfg.PGM.Bibliography = &bibFile
			}
			files := []md.File{file("m.md", tc.src)}
			if tc.next != "" {
				files = append(files, file("n.md", tc.next))
			}
			_, _, errs := checkFilesWith(t, cfg, "", files...)
			var want []string
			for _, w := range tc.want {
				if !strings.Contains(w, " ") {
					w = at(w, codeDirective)
				}
				want = append(want, w)
			}
			wantPlaces(t, errs, want)
			wantHints(t, errs)
			for i, s := range tc.text {
				if i < len(errs) && !strings.Contains(errs[i].Message+"\n"+errs[i].Hint, s) {
					t.Errorf("message %d = %v, want text %q", i, errs[i], s)
				}
			}
		})
	}
}

// Acceptance: an unknown {layout} name is an error, with a did-you-mean hint
// when a name is close. An entry with a null value and `default` are known.
func TestLayoutName(t *testing.T) {
	runContext(t, []contextCase{
		{name: "known", layout: testLayouts, src: "{layout wide}\n\n{layout single}\n"},
		{name: "null entry", layout: testLayouts, src: "{layout plain}\n"},
		{name: "default without entries", src: "{layout default}\n"},
		{name: "default with entries", layout: testLayouts, src: "{layout wide}\n\n{layout default}\n"},
		{name: "unknown without entries", src: "Text.\n\n{layout nosuch}\n", want: []string{"m.md:3:1"}, text: []string{"nosuch"}},
		{name: "near name", layout: testLayouts, src: "  {layout wied}\n", want: []string{"m.md:1:3"}, text: []string{`did you mean "wide"?`}},
		{name: "near default", layout: testLayouts, src: "{layout defualt}\n", want: []string{"m.md:1:1"}, text: []string{`did you mean "default"?`}},
		{name: "names are case-sensitive", layout: testLayouts, src: "{layout Single}\n", want: []string{"m.md:1:1"}},
		{name: "each one is reported", layout: testLayouts, src: "{layout x}\n\n{layout wide}\n\n{layout x}\n", next: "{layout y}\n",
			want: []string{"m.md:1:1", "m.md:5:1", "n.md:1:1"}},
	})

	t.Run("no suggestion for a far name", func(t *testing.T) {
		cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, testLayouts, ""))
		_, _, errs := checkFilesWith(t, cfg, "", file("m.md", "{layout nosuchlayout}\n"))
		wantPlaces(t, errs, []string{at("m.md:1:1", codeDirective)})
		wantHints(t, errs)
		wantNoSuggestion(t, errs)
	})
	t.Run("entry of the template", func(t *testing.T) {
		cfg := yamlConfig(t, yamlLayer(t, testLayouts, ""), config.Layer{})
		_, _, errs := checkFilesWith(t, cfg, "", file("m.md", "{layout wide}\n\n{colbreak}\n"))
		wantPlaces(t, errs, nil)
	})
}

func wantNoSuggestion(t *testing.T, errs config.Errors) {
	t.Helper()
	for _, e := range errs {
		if strings.Contains(e.Message+e.Hint, "did you mean") {
			t.Errorf("%v: want no did-you-mean, no name is close", e)
		}
	}
}

// Acceptance: a second {appendix}, and every further one, is an error that
// names the position of the first.
func TestSecondAppendix(t *testing.T) {
	runContext(t, []contextCase{
		{name: "one", src: "{appendix}\n\n# B\n"},
		{name: "same file", src: "Text.\n\n{appendix}\n\n# B\n\n{appendix}\n", want: []string{"m.md:7:1"}, text: []string{"m.md:3:1"}},
		{name: "other file", src: "Text.\n\n{appendix}\n", next: "# B\n\n{appendix}\n", want: []string{"n.md:3:1"}, text: []string{"m.md:3:1"}},
		{name: "third", src: "{appendix}\n\n{appendix}\n", next: "{appendix}\n",
			want: []string{"m.md:3:1", "n.md:1:1"}, text: []string{"m.md:1:1", "m.md:1:1"}},
	})
}

// containers place a directive (%s) in a container. pos is its line:col.
var containers = []struct{ name, src, pos string }{
	{"div", "::: {.note}\n%s\n:::\n", "2:1"},
	{"titlepage", "::: {.titlepage}\n%s\n:::\n", "2:1"},
	{"columns", "::: {.columns n=2}\n%s\n:::\n", "2:1"},
	{"bullet item", "- a\n\n  %s\n", "3:3"},
	{"ordered item", "1) a\n\n   %s\n", "3:4"},
	{"blockquote", "> %s\n", "1:3"},
	{"div in a div", "::: {.note}\n::: {.abstract}\n%s\n:::\n:::\n", "3:1"},
	{"div in a blockquote", "> ::: {.note}\n> %s\n> :::\n", "2:3"},
	{"item in a div", "::: {.note}\n- a\n\n  %s\n:::\n", "4:3"},
	{"blockquote in an item", "- a\n\n  > %s\n", "3:5"},
}

// Acceptance: {pagebreak}, {pages}, {layout} and {appendix} are one error each
// in every kind of container, and none at the top level. The other directives
// may stand in a container.
func TestDirectiveInContainer(t *testing.T) {
	var tests []contextCase
	for _, d := range []string{"{pagebreak}", "{pages format=roman start=1}", "{layout wide}", "{layout nosuch}", "{layout default}", "{appendix}"} {
		for _, c := range containers {
			tests = append(tests, contextCase{name: d + " in " + c.name, layout: testLayouts,
				src: fmt.Sprintf(c.src, d), want: []string{"m.md:" + c.pos}})
		}
		if d == "{layout nosuch}" {
			continue // an error at the top level too
		}
		for name, before := range map[string]string{
			"at the start": "", "after a div": "::: {.note}\nx\n:::\n", "after a list": "- a\n\n", "after a blockquote": "> a\n\n",
		} {
			tests = append(tests, contextCase{name: d + " " + name, layout: testLayouts, src: before + d + "\n"})
		}
	}
	for _, d := range []string{"{toc}", "{lof}", "{lot}", "{bibliography}", "{index}"} {
		for _, c := range containers {
			tests = append(tests, contextCase{name: d + " in " + c.name, src: fmt.Sprintf(c.src, d), bib: true})
		}
	}
	runContext(t, tests)
}

// Acceptance: an {appendix} in a container is only an error: it does not start
// the appendix and does not count as the first one.
func TestAppendixInContainer(t *testing.T) {
	runContext(t, []contextCase{
		{name: "headings stay sections", src: "> {appendix}\n\n# A {#sec:a}\n", want: []string{"m.md:1:3"}},
		{name: "label app is wrong", src: "::: {.note}\n{appendix}\n:::\n\n# A {#app:a}\n",
			want: []string{"m.md:2:1", at("m.md:5:1", CodeLabelKind)}},
		{name: "a later one is the first", src: "- a\n\n  {appendix}\n\n{appendix}\n\n# B {#app:b}\n", want: []string{"m.md:3:3"}},
		{name: "after the first", src: "{appendix}\n\n> {appendix}\n\n# B {#app:b}\n", want: []string{"m.md:3:3"}},
		{name: "position of the first", src: "> {appendix}\n\n{appendix}\n\n{appendix}\n",
			want: []string{"m.md:1:3", "m.md:5:1"}, text: []string{"", "m.md:3:1"}},
	})
}

// TestINV_PAGE_7_Colbreak covers the check side of INV-PAGE-7: {colbreak}
// needs an enclosing .columns div, or an active layout with several columns.
func TestINV_PAGE_7_Colbreak(t *testing.T) {
	const cb = "{colbreak}\n"
	runContext(t, []contextCase{
		// Accepted.
		{name: "in columns", src: "::: {.columns n=2}\na\n\n{colbreak}\n\nb\n:::\n"},
		{name: "in an item in columns", src: "::: {.columns n=2}\n- a\n\n  {colbreak}\n:::\n"},
		{name: "in a div in columns", src: "::: {.columns n=2}\n::: {.note}\n{colbreak}\n:::\n:::\n"},
		{name: "in a blockquote in columns", src: "::: {.columns n=2}\n> {colbreak}\n:::\n"},
		{name: "in columns in a div", src: "::: {.note}\n::: {.columns n=3}\n{colbreak}\n:::\n:::\n"},
		{name: "document columns", layout: twoColumns, src: cb, next: cb},
		{name: "document columns, in containers", layout: twoColumns, src: "- a\n\n  {colbreak}\n\n> {colbreak}\n\n::: {.note}\n{colbreak}\n:::\n"},
		{name: "layout with columns", layout: testLayouts, src: "{layout wide}\n\n" + cb},
		{name: "layout with columns, other file", layout: testLayouts, src: "{layout wide}\n", next: cb},
		{name: "layout with the document's columns", layout: twoColumns, src: "{layout plain}\n\n" + cb},
		{name: "back to default with columns", layout: twoColumns, src: "{layout single}\n\n{layout default}\n\n" + cb},
		{name: "columns div in a single-column layout", layout: twoColumns, src: "{layout single}\n\n::: {.columns n=2}\n{colbreak}\n:::\n"},

		// Missing columns.
		{name: "one column", src: "Text.\n\n" + cb, want: []string{"m.md:3:1"}, text: []string{"column"}},
		{name: "each one is reported", src: cb + "\n" + cb, next: cb, want: []string{"m.md:1:1", "m.md:3:1", "n.md:1:1"}},
		{name: "one column, in containers", src: "- a\n\n  {colbreak}\n\n> {colbreak}\n\n::: {.note}\n{colbreak}\n:::\n",
			want: []string{"m.md:3:3", "m.md:5:3", "m.md:8:1"}},
		{name: "after columns", src: "::: {.columns n=2}\nx\n:::\n\n" + cb, want: []string{"m.md:5:1"}},
		{name: "before the layout", layout: testLayouts, src: cb + "\n{layout wide}\n", want: []string{"m.md:1:1"}},
		{name: "switch to one column", layout: testLayouts, src: "{layout wide}\n\n{layout single}\n\n" + cb, want: []string{"m.md:5:1"}},
		{name: "switch to one column, other file", layout: testLayouts, src: "{layout wide}\n", next: "{layout single}\n\n" + cb, want: []string{"n.md:3:1"}},
		{name: "one column in a document with two", layout: twoColumns, src: "{layout single}\n\n" + cb, want: []string{"m.md:3:1"}},
		// Not from the layout that was active before (doc 06).
		{name: "entry without columns after one with columns", layout: testLayouts, src: "{layout wide}\n\n{layout plain}\n\n" + cb, want: []string{"m.md:5:1"}},
		{name: "default with one column", layout: testLayouts, src: "{layout wide}\n\n{layout default}\n\n" + cb, want: []string{"m.md:5:1"}},
		{name: "default without entries", src: "{layout default}\n\n" + cb, want: []string{"m.md:3:1"}},

		// A {layout} in a container does not change the active layout.
		{name: "layout with columns in a container", layout: testLayouts, src: "> {layout wide}\n\n" + cb, want: []string{"m.md:1:3", "m.md:3:1"}},
		{name: "layout with one column in a container", layout: twoColumns, src: "> {layout single}\n\n" + cb, want: []string{"m.md:1:3"}},
		{name: "unknown layout in a container", layout: testLayouts, src: "> {layout nosuch}\n\n" + cb, want: []string{"m.md:1:3", "m.md:3:1"}},
	})
}

// Acceptance: after an unknown {layout} name {colbreak} is not checked for
// columns until the next valid {layout}; the keep_together check still runs.
func TestColbreakAfterUnknownLayout(t *testing.T) {
	runContext(t, []contextCase{
		{name: "not checked", layout: testLayouts, src: "{layout nosuch}\n\n{colbreak}\n\n> {colbreak}\n", next: "{colbreak}\n",
			want: []string{"m.md:1:1"}},
		{name: "until a valid layout", layout: testLayouts, src: "{layout nosuch}\n\n{layout single}\n\n{colbreak}\n",
			want: []string{"m.md:1:1", "m.md:5:1"}},
		{name: "until default", src: "{layout nosuch}\n", next: "{layout default}\n\n{colbreak}\n",
			want: []string{"m.md:1:1", "n.md:3:1"}},
		{name: "a layout in a container does not end it", layout: testLayouts, src: "{layout nosuch}\n\n> {layout single}\n\n{colbreak}\n",
			want: []string{"m.md:1:1", "m.md:3:3"}},
		{name: "keep_together", src: "{layout nosuch}\n\n::: {.solid}\n{colbreak}\n:::\n",
			want: []string{"m.md:1:1", "m.md:4:1"}, text: []string{"", "keep_together"}},
	})

	// md reports the arguments; Check still gets the document (doc 03, the
	// invalid directive stays in the IR).
	for _, d := range []string{"{layout}", "{layout wide single}", "{layout .wide}"} {
		t.Run("invalid arguments "+d, func(t *testing.T) {
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, testLayouts, ""))
			for _, e := range checkWithSourceErrors(t, cfg, d+"\n\n{colbreak}\n", at("m.md:1:1", codeDirective)) {
				if e.Line == 3 {
					t.Errorf("unexpected error at {colbreak}: %v", e)
				}
			}
			errs := checkWithSourceErrors(t, cfg, d+"\n\n{layout single}\n\n{colbreak}\n", at("m.md:1:1", codeDirective))
			if len(errs) == 0 || errs[len(errs)-1].Line != 5 {
				t.Errorf("got %v, want an error at {colbreak} after the valid layout", errs)
			}
		})
	}
}

// checkWithSourceErrors checks a document that md rejects with sourceErrs and
// returns the errors of Check. The commands stop before Check for such a
// document.
func checkWithSourceErrors(t *testing.T, cfg *config.Resolved, src string, sourceErrs ...string) config.Errors {
	t.Helper()
	c, err := md.ParseFiles([]md.File{file("m.md", src)})
	list, _ := err.(config.Errors)
	wantPlaces(t, list, sourceErrs)
	_, err = Check(c.Doc, c.Labels, nil, cfg, Options{})
	list, _ = err.(config.Errors)
	return list
}

// TestINV_PAGE_6_Colbreak covers the check side of INV-PAGE-6: {colbreak}
// anywhere inside a keep_together block is one error. The blocks are divs, list
// items (style list_item) and blockquotes (style quote), with the flattened
// value.
func TestINV_PAGE_6_Colbreak(t *testing.T) {
	const (
		inDiv        = "::: {.%s}\n{colbreak}\n:::\n"
		inItem       = "- a\n\n  {colbreak}\n"
		inQuote      = "> {colbreak}\n"
		keepItem     = testStyles + "  list_item: { keep_together: true }\n"
		keepQuote    = testStyles + "  quote: { keep_together: true }\n"
		keepBody     = testStyles + "  body: { keep_together: true }\n"
		keepColumns  = testStyles + "  columns: { based_on: body, keep_together: true }\n  child: { based_on: columns }\n"
		outerColumns = "::: {.columns n=2}\n%s:::\n"
	)
	keep := func(name, layout, styles, src string, want string) contextCase {
		return contextCase{name: name, layout: layout, styles: styles, src: src, want: []string{want}, text: []string{"keep_together"}}
	}
	div := func(class string) string { return fmt.Sprintf(inDiv, class) }
	columns := func(src string) string { return fmt.Sprintf(outerColumns, src) }
	runContext(t, []contextCase{
		keep("div", twoColumns, "", div("solid"), "m.md:2:1"),
		keep("div, inherited", twoColumns, "", div("firm"), "m.md:2:1"),
		keep("div, built-in style", twoColumns, "", div("figure"), "m.md:2:1"),
		keep("bullet item", twoColumns, keepItem, inItem, "m.md:3:3"),
		keep("ordered item", twoColumns, keepItem, "1) a\n\n   {colbreak}\n", "m.md:3:4"),
		keep("blockquote", twoColumns, keepQuote, inQuote, "m.md:1:3"),
		keep("item, inherited", twoColumns, keepBody, inItem, "m.md:3:3"),
		keep("blockquote, inherited", twoColumns, keepBody, inQuote, "m.md:1:3"),

		keep("columns inside the block", "", "", "::: {.solid}\n::: {.columns n=2}\n{colbreak}\n:::\n:::\n", "m.md:3:1"),
		keep("block inside columns", "", "", columns(div("solid")), "m.md:3:1"),
		keep("item inside columns", "", keepItem, columns(inItem), "m.md:4:3"),
		keep("not the innermost block", twoColumns, "", "::: {.solid}\n- a\n\n  > {colbreak}\n:::\n", "m.md:4:5"),
		keep("two blocks, one error", twoColumns, keepQuote, "::: {.solid}\n> {colbreak}\n:::\n", "m.md:2:3"),
		keep("without columns, one error", "", "", div("solid"), "m.md:2:1"),
		keep("in a layout with columns", testLayouts, "", "{layout wide}\n\n"+div("solid"), "m.md:4:1"),

		{name: "after the block", layout: twoColumns, src: "::: {.solid}\nx\n:::\n\n{colbreak}\n"},
		{name: "keep_together set back to false", layout: twoColumns, src: div("loose")},
		{name: "other block styles do not count", layout: twoColumns, styles: keepItem, src: div("note") + "\n" + inQuote},
		// .columns never applies the user style of that name.
		{name: "style named columns", styles: keepColumns, src: columns("{colbreak}\n")},
		keep("child of a style named columns", twoColumns, keepColumns, div("child"), "m.md:2:1"),
	})

	t.Run("missing columns is another message", func(t *testing.T) {
		_, _, errs := checkFiles(t, "", file("m.md", "{colbreak}\n"))
		wantPlaces(t, errs, []string{at("m.md:1:1", codeDirective)})
		if len(errs) > 0 && strings.Contains(errs[0].Message, "keep_together") {
			t.Errorf("message = %q, want missing columns", errs[0].Message)
		}
	})
}

// Acceptance: the error of a div causes no second error for missing columns at
// a {colbreak} in it.
func TestColbreakInInvalidDiv(t *testing.T) {
	const solidOutside = "::: {.solid}\n::: %s\n{colbreak}\n:::\n:::\n"
	var tests []contextCase

	// .columns with a wrong n still counts as columns.
	for _, attrs := range []string{"{.columns}", "{.columns n=1}", "{.columns n=x}", "{.columns n=2 n=3}", "{.columns n=2 k=v}"} {
		tests = append(tests,
			contextCase{name: "key error " + attrs, src: "::: " + attrs + "\n{colbreak}\n:::\n", want: []string{at("m.md:1:1", codeDivKey)}},
			contextCase{name: "key error in keep_together " + attrs, src: fmt.Sprintf(solidOutside, attrs),
				want: []string{at("m.md:2:1", codeDivKey), "m.md:3:1"}, text: []string{"", "keep_together"}})
	}
	// A key error does not take the style away.
	tests = append(tests, contextCase{name: "key error on a keep_together div", layout: twoColumns, src: "::: {.solid n=2}\n{colbreak}\n:::\n",
		want: []string{at("m.md:1:1", codeDivKey), "m.md:2:1"}, text: []string{"", "keep_together"}})

	// A div with a class error may have been meant as .columns and has no
	// style.
	for _, attrs := range []string{"{k=v}", "{.note .columns n=2}", "{.columns .columns n=2}", "{.colunms n=2}", "{.typo}", "{.solid .note}", "{.solid .solid}"} {
		class := at("m.md:1:1", codeDivClass)
		tests = append(tests,
			contextCase{name: "class error " + attrs, src: "::: " + attrs + "\n{colbreak}\n:::\n", want: []string{class}},
			contextCase{name: "class error, deeper " + attrs, src: "::: " + attrs + "\n::: {.note}\n- a\n\n  {colbreak}\n:::\n:::\n", want: []string{class}},
			contextCase{name: "class error, after the div " + attrs, src: "::: " + attrs + "\nx\n:::\n\n{colbreak}\n", want: []string{class, "m.md:5:1"}},
			contextCase{name: "class error in keep_together " + attrs, src: fmt.Sprintf(solidOutside, attrs),
				want: []string{at("m.md:2:1", codeDivClass), "m.md:3:1"}, text: []string{"", "keep_together"}},
			contextCase{name: "class error around keep_together " + attrs, src: "::: " + attrs + "\n::: {.solid}\n{colbreak}\n:::\n:::\n",
				want: []string{class, "m.md:3:1"}, text: []string{"", "keep_together"}})
	}
	runContext(t, tests)
}

// Acceptance: a div with an E-SRC-DIV-SYNTAX fence has no attributes. Check
// gives it neither div error, and does not check a {colbreak} in it for
// columns. md stops `pgm check` before this stage, so Check is called here.
func TestDivSyntaxFence(t *testing.T) {
	const codeDivSyntax = "E-SRC-DIV-SYNTAX"
	for _, tc := range []struct{ name, src, fence, want string }{
		{"no second error", "::: columns\n{colbreak}\n:::\n", "m.md:1:1", ""},
		{"deeper", "::: {.columns n=2 #x}\n- a\n\n  {colbreak}\n:::\n", "m.md:1:1", ""},
		{"keep_together class does not count", "::: {.solid -}\n{colbreak}\n:::\n", "m.md:1:1", ""},
		{"in keep_together", "::: {.solid}\n::: columns\n{colbreak}\n:::\n:::\n", "m.md:2:1", "m.md:3:1"},
		{"around keep_together", "::: columns\n::: {.solid}\n{colbreak}\n:::\n:::\n", "m.md:1:1", "m.md:3:1"},
		{"still a container", "::: columns\n{pagebreak}\n:::\n", "m.md:1:1", "m.md:2:1"},
		{"after the div", "::: columns\nx\n:::\n\n{colbreak}\n", "m.md:1:1", "m.md:5:1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, "", testStyles))
			errs := checkWithSourceErrors(t, cfg, tc.src, at(tc.fence, codeDivSyntax))
			var want []string
			if tc.want != "" {
				want = []string{at(tc.want, codeDirective)}
			}
			wantPlaces(t, errs, want)
		})
	}
}
