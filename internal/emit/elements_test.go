package emit

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/project"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 026: equations, figures, tables, appendices and references.
// What is printed, and where, is tested in internal/cli/elements_test.go.

// elementsConfig is the base configuration with a language, which captions need.
func elementsConfig(t *testing.T, stylesYML string) *config.Resolved {
	t.Helper()
	layer := config.Layer{PGM: &config.PGM{Language: ptr("en")}}
	if stylesYML != "" {
		layer.Styles = loadStyles(t, stylesYML)
	}
	return resolved(t, layer)
}

// Acceptance: the two equation formats of doc 05. The displayed numbers are in
// numbers.txt, which TestIntegrationEquationFormats in internal/cli compares
// with the PDF. It is written by hand, so -update does not change it.
func TestGoldenEquations(t *testing.T) {
	for _, name := range []string{"equations-by-chapter", "equations-continuous"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("..", "..", "testdata", "emit", name)
			p, err := project.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			layout, err := config.LoadLayout(filepath.Join(dir, "layout.yml"))
			if err != nil {
				t.Fatal(err)
			}
			styles, err := config.LoadStyles(filepath.Join(dir, "styles.yml"))
			if err != nil {
				t.Fatal(err)
			}
			src := readTestFile(t, filepath.Join(dir, "main.md"))
			out := emitList(t, resolved(t, config.Layer{PGM: p.Config, Layout: layout, Styles: styles}), src)

			golden := filepath.Join("..", "..", "testdata", "golden", "emit", name)
			t.Run("body.typ", func(t *testing.T) {
				goldenFile(t, filepath.Join(golden, "body.typ"), generated(t, out, "body.typ"))
			})
			t.Run("numbering", func(t *testing.T) {
				_, section, ok := strings.Cut(generated(t, out, "resolved.typ"), "\n  numbering: (\n")
				section, _, closed := strings.Cut(section, "\n  ),\n")
				if !ok || !closed {
					t.Fatal("resolved.typ has no section numbering")
				}
				goldenFile(t, filepath.Join(golden, "numbering.typ"), "  numbering: (\n"+section+"\n  ),\n")
			})
		})
	}
}

// The label of a heading is on the native heading element (doc 08), with the
// name of INV-REF-4: at every level and in an appendix. It prints nothing.
func TestINV_BE_4_Labels(t *testing.T) {
	out := emitList(t, elementsConfig(t, ""),
		"# alfa {#sec:one}\n\n## bravo {#sec:two}\n\n# charlie\n\n{appendix}\n\n# delta {#app:three}\n\n## echo {#sec:four}\n")
	compile(t, typstBin(t), out, map[string]string{
		"body.typ": shownNumbers + generated(t, out, "body.typ") + `
#context for (name, title) in (
  ("pm-sec-one", "alfa"), ("pm-sec-two", "bravo"), ("pm-app-three", "delta"), ("pm-sec-four", "echo"),
) {
  let found = query(label(name))
  assert.eq(found.len(), 1, message: "elements with the label " + name)
  assert.eq(found.first().func(), heading, message: "element with the label " + name)
  assert.eq(plain-title(found.first().body), title)
}
`,
	})
}

// The gaps around an equation, a figure and a table use the styles equation,
// figure and table: a caption is a part of the block (doc 05, Captions). The gap
// at the caption is tested by TestIntegrationCaptionGaps in internal/cli.
func TestINV_BE_3_Elements(t *testing.T) {
	cfg := elementsConfig(t, gapStyles+
		"  equation: { spacing: { before_same: 100pt, before_other: 1000pt, after_same: 300pt, after_other: 4000pt } }\n"+
		"  figure: { spacing: { before_other: 10000pt, after_other: 30000pt } }\n  table: { spacing: { before_other: 20000pt, after_other: 40000pt } }\n")
	const bodyAfter, bodyBefore = 4, 3 // after_other and before_other of body in gapStyles
	for _, tc := range []struct {
		name, src string
		want      []float64
	}{
		{"equation", "a\n\n$$ x $$\n\n$$ y $$ {-}\n\nb\n", []float64{bodyAfter + 1000, 300 + 100, 4000 + bodyBefore}},
		{"figure", "a\n\n![b](c.png)\n\nd\n", []float64{bodyAfter + 10000, 30000 + bodyBefore}},
		{"table", "a\n\n| b |\n|---|\n| c |\n\n: d\n\ne\n", []float64{bodyAfter + 20000, 40000 + bodyBefore}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, cfg, tc.src), "body.typ")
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

// Every line of an equation, a figure and a table maps to the first source line
// of the block, not to that of the caption line or the table row.
func TestINV_BE_7_Elements(t *testing.T) {
	out := emitList(t, elementsConfig(t, ""), "first\n\n$$\n\"alfa\"\n\"bravo\"\n$$\n\n![charlie](a.png)\n\n"+
		"| delta |\n|---|\n| echo |\n\n: foxtrot\n\nlast\n")
	want := map[string]int{"first": 1, "alfa": 3, "bravo": 3, "charlie": 8, "delta": 10, "echo": 10, "foxtrot": 10, "last": 16}
	seen := map[string]bool{}
	for i, line := range strings.Split(generated(t, out, "body.typ"), "\n") {
		for word, source := range want {
			if !regexp.MustCompile(`\b` + word + `\b`).MatchString(line) {
				continue
			}
			seen[word] = true
			if pos, ok := out.SourceMap.Lookup(i + 1); !ok || pos.File != "main.md" || pos.Line != source {
				t.Errorf("line %d of body.typ (%s) maps to %v, %t; want main.md:%d", i+1, word, pos, ok, source)
			}
		}
	}
	if len(seen) != len(want) {
		t.Errorf("body.typ has only the words %v", seen)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The calls for every element: arguments, labels, places, image paths and widths,
// and text next to references. All literal text is escaped.
func TestGoldenElements(t *testing.T) {
	const src = "See {@fig:a}{@sch:b}, *{@tbl:c}* and {@app:d}(x).\n\n" +
		"![A *b* #c {@eq:e}](img/a b.png){#fig:a width=2.54cm}\n\n![](../b.png){#sch:b width=.5%}\n\n![](../../c.png){-}\n\n" +
		"| h | *i* | j | k |\n|---|:--|:-:|--:|\n| $1 | [x] |  | = |\n\n: T {#tbl:c}\n\n" +
		"## s\n\n$$ x // y $$ {#eq:e}\n\n" +
		"- $$ z $$ {-}\n\n  ![](a.png)\n\n- | h |\n  |---|\n\n" +
		"{appendix}\n\n# Data {#app:d}\n"
	out := emitContentFile(t, elementsConfig(t, ""), "chapters/01.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "elements", "body.typ"), generated(t, out, "body.typ"))
}

// emitContentFile emits one content file with any blocks.
func emitContentFile(t *testing.T, cfg *config.Resolved, name, src string) *Output {
	t.Helper()
	c, err := md.ParseFiles([]md.File{{Name: name, Src: []byte(src)}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := resolve.Check(c.Doc, c.Labels, nil, cfg, resolve.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return emitDoc(t, c.Doc, cfg, res)
}
