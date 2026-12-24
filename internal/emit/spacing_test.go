package emit

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// spacingProject is the 4pt/18pt example of doc 04.
var spacingProject = filepath.Join("..", "..", "testdata", "emit", "spacing")

var (
	anyV  = regexp.MustCompile(`\bv\(`)
	weakV = regexp.MustCompile(`\bv\(\s*([0-9.]+)pt\s*,\s*weak:\s*true\s*\)`)
)

// checkGaps finds the blocks in body.typ by their words and checks that there
// is exactly one weak vertical space between two of them, and none before the
// first and after the last.
func checkGaps(t *testing.T, body string, words []string, want []float64) {
	t.Helper()
	var code []string // around the words
	rest := body
	for _, w := range words {
		before, after, ok := strings.Cut(rest, w)
		if !ok {
			t.Fatalf("%q is missing or out of order in\n%s", w, body)
		}
		code, rest = append(code, before), after
	}
	code = append(code, rest)
	for i, c := range code {
		n := len(anyV.FindAllString(c, -1))
		if i == 0 || i == len(words) {
			if n != 0 {
				t.Errorf("there is a vertical space at the start or the end of the flow: %q", c)
			}
			continue
		}
		m := weakV.FindStringSubmatch(c)
		if n != 1 || m == nil {
			t.Errorf("between %s and %s: %q, want exactly one weak v in pt", words[i-1], words[i], c)
			continue
		}
		if got, err := strconv.ParseFloat(m[1], 64); err != nil || got != want[i-1] {
			t.Errorf("between %s and %s: v(%spt), want %gpt", words[i-1], words[i], m[1], want[i-1])
		}
	}
}

// Acceptance: body followed by a heading gives one weak v of 22pt (doc 04, D-18).
func TestGoldenBodyThenHeading(t *testing.T) {
	body := generated(t, emitProject(t, spacingProject), "body.typ")
	checkGaps(t, body, []string{"alfa", "bravo"}, []float64{22})

	path := filepath.Join("..", "..", "testdata", "golden", "emit", "spacing", "body.typ")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing: %v (review the output, then run go test ./internal/emit -run TestGolden -update)", err)
	}
	if body != string(want) {
		t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, body, want)
	}
}

// Every value is different, so a wrong rel or a wrong field shows. h4 has the
// values of body under another name; h3 has none.
const gapStyles = `styles:
  body: { spacing: { before_same: 1pt, before_other: 3pt, after_same: 2pt, after_other: 4pt } }
  h1: { spacing: { before_same: 5pt, before_other: 18pt, after_same: 6pt, after_other: 9pt } }
  h2: { spacing: { before_same: 0pt, before_other: 5mm, after_same: 0pt, after_other: 0.5pt } }
  h3: { spacing: { before_same: 0pt, before_other: 0pt, after_same: 0pt, after_other: 0pt } }
  h4: { spacing: { before_same: 1pt, before_other: 3pt, after_same: 2pt, after_other: 4pt } }
`

// Exactly one v(style.Gap(a, b), weak: true) between sibling blocks.
func TestINV_BE_3(t *testing.T) {
	words := []string{"alfa", "bravo", "charlie", "delta", "echo", "foxtrot"}
	for _, tc := range []struct {
		name   string
		levels []int
		want   []float64
	}{
		{"one block", []int{0}, nil},
		{"one heading", []int{1}, nil},
		{"same style", []int{0, 0, 0}, []float64{3, 3}},
		{"same heading style", []int{1, 1}, []float64{11}},
		{"other style", []int{0, 1, 0}, []float64{22, 12}},
		{"equal values, other name", []int{0, 4, 4, 0}, []float64{7, 3, 7}},
		{"a gap of 0pt is emitted too", []int{3, 3}, []float64{0}},
		{"mixed", []int{1, 0, 0, 1, 1, 3}, []float64{12, 3, 22, 11, 9}},
		{"converted to pt", []int{0, 2, 0}, []float64{18.173228, 3.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var blocks []block
			for i, l := range tc.levels {
				blocks = append(blocks, block{l, words[i]})
			}
			body := generated(t, emitBlocks(t, styled(t, gapStyles), blocks...), "body.typ")
			checkGaps(t, body, words[:len(blocks)], tc.want)
			if m := regexp.MustCompile(`\d(mm|cm|in|em)\b`).FindString(body); m != "" {
				t.Errorf("a length is not in pt: %q", m)
			}
		})
	}

	// Content files are one flow (doc 03).
	t.Run("between content files", func(t *testing.T) {
		out := emitFiles(t,
			md.File{Name: "a.md", Src: []byte("alfa\n")},
			md.File{Name: "b.md", Src: []byte("bravo\n\n# charlie\n")},
		)
		// Base template: body after_same 6pt; after_other 6pt + h1 18pt.
		checkGaps(t, generated(t, out, "body.typ"), words[:3], []float64{6, 24})
	})
	t.Run("empty document", func(t *testing.T) {
		out := emitDoc(t, &ir.Document{}, resolved(t, config.Layer{}), &resolve.Result{})
		if body := generated(t, out, "body.typ"); anyV.MatchString(body) {
			t.Errorf("there is a vertical space in\n%s", body)
		}
	})
}

// The first block of a flow has no gap above it, also after a page break: the
// first line of every page starts at the top margin.
func TestINV_STY_5(t *testing.T) {
	const margin, scale, size = 10, 4, 12
	cfg := styled(t, plainStyles(libertinus.family, size, map[string]props{
		"h5": {"spacing": "{ before_other: 15pt, after_other: 9pt }"},
	}))
	var blocks []block
	for i := 0; i < 12; i++ {
		blocks = append(blocks, block{5 * ((i + 1) % 2), "probeblock"})
	}
	out := emitBlocks(t, cfg, blocks...)
	replace := harness(t, out, "width: 460pt, height: 90pt, margin: 10pt", "")
	replace["body.typ"] = emittedWith(t, out, map[string]string{"probeblock": `#"` + builtinProbe + `"`})
	pages := render(t, typstBin(t), out, replace, scale)
	if len(pages) < 3 {
		t.Fatalf("%d pages, want at least 3", len(pages))
	}
	for i, p := range pages {
		found := bands(p, ink)
		if len(found) == 0 {
			t.Fatalf("page %d is empty", i+1)
		}
		// The probe in regular text stays a little below the top edge. The
		// tolerance is 0.5pt; a gap would be 9pt or 15pt.
		const want = margin + (serifTop-serifRegularTop)*size
		if top := float64(found[0].first) / scale; math.Abs(top-want) > 0.5 {
			t.Errorf("the text of page %d starts at %gpt, want %gpt", i+1, top, want)
		}
	}
}

// The blocks are exactly style.Gap apart in the layout: nothing else, such as
// native spacing or line_gap, adds to it. style.Gap itself is tested in
// internal/style.
func TestINV_STY_6(t *testing.T) {
	const size = 10
	cfg := styled(t, plainStyles(libertinus.family, size, map[string]props{
		"body": {"spacing": "{ before_same: 1pt, before_other: 3pt, after_same: 2pt, after_other: 4pt }"},
		"h1":   {"spacing": "{ before_same: 5pt, before_other: 18pt, after_same: 6pt, after_other: 9pt }"},
	}))
	for _, tc := range []struct {
		name   string
		levels []int
		gaps   float64
	}{
		{"paragraphs", []int{0, 0, 0}, 6},
		{"headings", []int{1, 1}, 11},
		{"paragraph and heading", []int{0, 1, 0}, 34},
		{"no gap", []int{3, 3, 3}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var blocks []block
			for _, l := range tc.levels {
				blocks = append(blocks, block{l, "x"})
			}
			out := emitBlocks(t, cfg, blocks...)
			replace := harness(t, out, "", fmt.Sprintf(`
#context near("height of the flow", height(include "flow.typ"), %d * %gpt + %gpt)
`, len(blocks), (serifTop+serifBottom)*size, tc.gaps))
			replace["flow.typ"] = generated(t, out, "body.typ")
			compile(t, typstBin(t), out, replace)
		})
	}

	// The number of a heading adds no height either.
	t.Run("numbered headings", func(t *testing.T) {
		out := emitFilesWith(t, cfg, md.File{Name: "main.md", Src: []byte("# x\n\n# x\n\nx\n\n# x\n")})
		replace := harness(t, out, "", fmt.Sprintf(`
#context near("height of the flow", height(include "flow.typ"), 4 * %gpt + 45pt)
`, (serifTop+serifBottom)*size))
		replace["flow.typ"] = generated(t, out, "body.typ")
		compile(t, typstBin(t), out, replace)
	})
}
