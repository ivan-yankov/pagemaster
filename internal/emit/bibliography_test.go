package emit

import (
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 030: citations and {bibliography} in body.typ (doc 08, Emission rules;
// D-57). What is printed is tested in internal/cli/bibliography_test.go.

// citeCall matches the call for one key. The key is in one of the two groups.
var citeCall = regexp.MustCompile(`#cite\((?:<([^<>]*)>|label\("([^"\\]*)"\))\)`)

// citedKeys returns the keys of all calls in the markup, in their order.
func citedKeys(markup string) []string {
	var keys []string
	for _, m := range citeCall.FindAllStringSubmatch(markup, -1) {
		keys = append(keys, m[1]+m[2])
	}
	return keys
}

// bibConfig is elementsConfig with a bibliography.
func bibConfig(t *testing.T, stylesYML string) *config.Resolved {
	t.Helper()
	cfg := elementsConfig(t, stylesYML)
	cfg.PGM.Bibliography = ptr("refs.bib")
	return cfg
}

// emitCited emits a source and gives the bibliography an entry for each key in it.
func emitCited(t *testing.T, cfg *config.Resolved, src string) *Output {
	t.Helper()
	c, err := md.ParseFiles([]md.File{{Name: "main.md", Src: []byte(src)}})
	if err != nil {
		t.Fatalf("the test source has source errors: %v", err)
	}
	var bib strings.Builder
	seen := map[string]bool{}
	ir.Walk(c.Doc, func(n ir.Node) bool {
		if x, ok := n.(*ir.Citation); ok {
			for _, key := range x.Keys {
				if !seen[key] {
					seen[key] = true
					fmt.Fprintf(&bib, "@book{%s, author = {Author}, title = {Title}, year = {2001}}\n", key)
				}
			}
		}
		return true
	})
	if cfg.PGM.Bibliography != nil {
		cfg.BibFile = []byte(bib.String())
	}
	res, err := resolve.Check(c.Doc, c.Labels, resolve.BibEntries([]byte(bib.String()), "refs.bib"), cfg, resolve.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return emitDoc(t, c.Doc, cfg, res)
}

// Acceptance: a citation is one call for each key, in source order. The calls of one
// citation are adjacent, so that Typst groups them; a repeated key is kept.
func TestCitationCalls(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      [][]string // the keys of each citation
	}{
		{"one key", "a [@k] b\n", [][]string{{"k"}}},
		{"several keys", "a [@k; @a ;@z] b\n", [][]string{{"k", "a", "z"}}},
		{"over a line break", "a [@k;\n@a] b\n", [][]string{{"k", "a"}}},
		{"repeated key", "a [@k; @a; @k] b\n", [][]string{{"k", "a", "k"}}},
		{"two citations", "a [@k], [@a; @b] c\n", [][]string{{"k"}, {"a", "b"}}},
		{"in emphasis", "*a [@k; @a]* b\n", [][]string{{"k", "a"}}},
		{"in a heading", "## a [@k; @a]\n", [][]string{{"k", "a"}}},
		{"in a list item", "- a [@k; @a]\n", [][]string{{"k", "a"}}},
		{"in a table cell", "| h [@k] |\n|---|\n| [@a; @b] |\n", [][]string{{"k"}, {"a", "b"}}},
		{"in a caption", "![a [@k; @a]](a.png)\n", [][]string{{"k", "a"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitCited(t, bibConfig(t, ""), tc.src+"\n{bibliography}\n"), "body.typ")
			var got [][]string
			for _, group := range regexp.MustCompile(`(?:`+citeCall.String()+`;?)+`).FindAllString(body, -1) {
				got = append(got, citedKeys(group))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("the groups of calls are %q, want %q:\n%s", got, tc.want, body)
			}
		})
	}
}

// Text after a citation is never read as a part of the call, and white space around it is
// kept (INV-BE-1).
func TestINV_BE_1_Citation(t *testing.T) {
	var src, want []string
	for _, after := range []string{"(b)", "\\[b\\]", "[b]", ".b", ";", ".at(0)", " b", ",", "2", "\"c\"", "-", ": x"} {
		src = append(src, "x [@a]"+after, "x [@a; @b]"+after)
		text := strings.ReplaceAll(after, "\\", "")
		want = append(want, "x <cite>"+text, "x <cite><cite>"+text)
	}
	src = append(src, "x[@a]y", "[@a]")
	want = append(want, "x<cite>y", "<cite>")
	// Without {bibliography}, because the probe draws nothing.
	out := emitCited(t, elementsConfig(t, ""), strings.Join(src, "\n\n")+"\n")
	checkWithTypst(t, typstBin(t), out, want)
}

// Every character that a key can have (doc 03, Citations) reaches Typst: also those that
// a label in angle brackets cannot have.
func TestCitationKeys(t *testing.T) {
	keys := []string{"plain", "a+b", "a/b", "a:b", "a.b", "a-b", "a_b", "a.", "a-", "1984", "Иванов:2001", "x/y+z.1-2_3:4", "+", "/"}
	src := "[@" + strings.Join(keys, "]\n\n[@") + "]\n\n{bibliography}\n"
	out := emitCited(t, bibConfig(t, ""), src)
	body := generated(t, out, "body.typ")
	if got := citedKeys(body); !slices.Equal(got, keys) {
		t.Errorf("the keys are %q, want %q:\n%s", got, keys, body)
	}
	var want []string
	for _, key := range keys {
		want = append(want, strconv.Quote(key))
	}
	compile(t, typstBin(t), out, map[string]string{"body.typ": body + `
#context assert.eq(query(cite).map(it => str(it.key)), (` + strings.Join(want, ", ") + `))
`})
}

// The call of doc 08, with the default style, a name or the copy of the CSL file. The
// name is data, not code.
func TestBibliographyCall(t *testing.T) {
	const hostile = `x"); #panic("y") \`
	for _, tc := range []struct {
		name  string
		style *string
		csl   []byte
		want  string
	}{
		{"default", nil, nil, `"iso-690-numeric"`},
		{"built-in name", ptr("ieee"), nil, `"ieee"`},
		{"path", ptr("../styles/own.csl"), []byte("<style/>"), `"bibliography.csl"`},
		{"name with special characters", ptr(hostile), nil, `"x\"); #panic(\"y\") \\"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := resolved(t, config.Layer{PGM: &config.PGM{
				Language: ptr("en"), Bibliography: ptr("refs.bib"), BibliographyStyle: tc.style,
			}})
			cfg.CSLFile = tc.csl
			body := generated(t, emitCited(t, cfg, "a [@k]\n\n{bibliography}\n"), "body.typ")
			want := `#pm-bibliography(bibliography("bibliography.bib", title: none, style: ` + tc.want + `))`
			if !slices.Contains(strings.Split(body, "\n"), want) {
				t.Errorf("body.typ has no line\n%s\nin\n%s", want, body)
			}
		})
	}
}

// The files of pgm.yml are generated files with the same bytes, and are not there when
// pgm.yml names none (doc 08, Generated files).
func TestBibliographyFiles(t *testing.T) {
	bib, csl := []byte("\ufeff@book{k,\r\n title = {\xff}}"), []byte("\ufeff<style>\r\n")
	for _, tc := range []struct {
		name     string
		bib, csl []byte
	}{
		{"neither", nil, nil}, {"only .bib", bib, nil}, {"both", bib, csl},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pgm := &config.PGM{Language: ptr("en")}
			if tc.bib != nil {
				pgm.Bibliography = ptr("refs.bib")
			}
			if tc.csl != nil {
				pgm.BibliographyStyle = ptr("own.csl")
			}
			cfg := resolved(t, config.Layer{PGM: pgm})
			cfg.BibFile, cfg.CSLFile = tc.bib, tc.csl
			doc := &ir.Document{}
			if tc.bib != nil {
				doc.Children = []ir.Node{&ir.Directive{Pos: srcPos("main.md", 1, 1), Name: "bibliography"}}
			}
			got := map[string]string{}
			for _, f := range emitDoc(t, doc, cfg, &resolve.Result{}).Files {
				if strings.HasPrefix(f.Name, "bibliography") {
					got[f.Name] = string(f.Data)
				}
			}
			want := map[string]string{}
			if tc.bib != nil {
				want["bibliography.bib"] = string(tc.bib)
			}
			if tc.csl != nil {
				want["bibliography.csl"] = string(tc.csl)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("the files are %q, want %q", got, want)
			}
		})
	}
}

// For its neighbours {bibliography} starts with toc_title and ends with bibliography, or
// with toc_title if the document has no citations. The gaps inside are in
// TestINV_BE_3_Bibliography of internal/cli.
func TestINV_BE_3_Bibliography(t *testing.T) {
	styles := gapStyles +
		"  toc_title: { spacing: { before_same: 50pt, before_other: 100pt, after_same: 60pt, after_other: 5pt } }\n" +
		"  toc_1: { spacing: { after_other: 1000pt } }\n  toc_2: { spacing: { after_other: 3000pt } }\n" +
		"  bibliography: { spacing: { before_same: 0pt, before_other: 2000pt, after_same: 0pt, after_other: 13pt } }\n"
	const before, afterList, afterTitle = 4 + 100, 13 + 3, 5 + 3
	for _, tc := range []struct {
		name, src string
		want      []float64
	}{
		{"citations", "a [@k]\n\n{bibliography}\n\nb\n", []float64{before, afterList}},
		{"citation after it", "a\n\n{bibliography}\n\nb [@k]\n", []float64{before, afterList}},
		{"no citations", "a\n\n{bibliography}\n\nb\n", []float64{before, afterTitle}},
		{"before {toc}", "a [@k]\n\n{bibliography}\n\n{toc}\n", []float64{before, 13 + 100}},
		{"no citations, before {toc}", "a\n\n{bibliography}\n\n{toc}\n", []float64{before, 60 + 50}},
		{"in columns", "a [@k]\n\n::: {.columns n=2}\n{bibliography}\n:::\n\nb\n", []float64{before, afterList}},
		{"citation only in a caption", "{bibliography}\n\n| h |\n|---|\n\n: c [@k] {-}\n", nil},
		{"first and last", "{bibliography}\n\na [@k]\n", []float64{afterList}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := bibConfig(t, styles)
			if tc.want == nil {
				table := *cfg.Styles["table"].Spacing.BeforeOther
				tc.want = []float64{13 + table.Value}
			}
			body := generated(t, emitCited(t, cfg, tc.src), "body.typ")
			var got []float64
			for _, m := range weakV.FindAllStringSubmatch(body, -1) {
				v, err := strconv.ParseFloat(m[1], 64)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, v)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("the gaps are %v, want %v:\n%s", got, tc.want, body)
			}
		})
	}
}

// Acceptance: the copies for {chapter}, {lof} and {lot} have no citation, but the heading
// and the captions have it. {toc} is tested in internal/cli, because Typst copies the
// headings.
func TestCitationsNotInCopies(t *testing.T) {
	const src = "{lof}\n\n{lot}\n\n# Alfa [@a; @b] *in [@c]* end\n\n![Bravo [@d]](a.png)\n\n" +
		"| h |\n|---|\n\n: Charlie *it [@e]*\n\n![[@f]](a.png)\n\n{bibliography}\n"
	body := generated(t, emitCited(t, bibConfig(t, ""), src), "body.typ")
	if got, want := citedKeys(body), []string{"a", "b", "c", "d", "e", "f"}; !slices.Equal(got, want) {
		t.Errorf("the keys are %q, want each citation once: %q\n%s", got, want, body)
	}
	if want := `#metadata([Alfa in end])<pm-chapter>`; !strings.Contains(body, want) {
		t.Errorf("body.typ has no text for {chapter} %s:\n%s", want, body)
	}
	for _, want := range []string{
		`#pm-lof(([Bravo], none))`, // a caption with only a citation is empty in the list
		`#pm-lot(([Charlie #text(style: "italic")[it];],))`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body.typ does not contain %s:\n%s", want, body)
		}
	}
}

// The line with the native call maps to {bibliography}, because Typst reports an unknown
// style there. A citation maps to its block (INV-BE-7).
func TestINV_BE_7_Bibliography(t *testing.T) {
	out := emitCited(t, bibConfig(t, ""), "first\n\nx\n[@k]\n\n::: {.abstract}\n\n{bibliography}\n:::\n")
	want := map[string]int{"#cite(": 3, "bibliography(\"": 8}
	for i, line := range strings.Split(generated(t, out, "body.typ"), "\n") {
		for code, source := range want {
			if !strings.Contains(line, code) {
				continue
			}
			delete(want, code)
			if pos, ok := out.SourceMap.Lookup(i + 1); !ok || pos.File != "main.md" || pos.Line != source {
				t.Errorf("line %d of body.typ (%s) maps to %v, %t; want main.md:%d", i+1, line, pos, ok, source)
			}
		}
	}
	if len(want) != 0 {
		t.Errorf("body.typ has no line with %v", want)
	}
}

// The calls for citations and {bibliography}, also in a list item and a div, where the
// call has no offset (doc 06, Bibliography). The golden files are written with -update
// when the feature exists; review them then.
func TestGoldenBibliography(t *testing.T) {
	for name, src := range map[string]string{
		"bibliography": "{toc}\n\n{lof}\n\n# One [@a+b/c]\n\nText [@иванов2001; @k:1.2](x), *it [@k]*.\n\n" +
			"![Fig [@k]](a.png)\n\n- item [@k]\n\n  {bibliography}\n\nlast\n",
		"bibliography-empty": "alfa\n\n{bibliography}\n\nbravo\n",
	} {
		t.Run(name, func(t *testing.T) {
			out := emitCited(t, bibConfig(t, ""), src)
			goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", name, "body.typ"), generated(t, out, "body.typ"))
		})
	}
}
