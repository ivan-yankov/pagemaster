package emit

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// The page of the layout tests and the offset per heading level.
const (
	headingPage   = "width: 300pt, height: auto, margin: 20pt"
	headingMargin = 20.0
	headingStep   = 20.0
)

// headingOffsets are the layout.yml values that place headings, in pt except
// for step, which is in em of the body font.
type headingOffsets struct {
	stepEm, gap, minWidth float64
	noScopeIndent         bool
}

// headingConfig returns a configuration with the given heading patterns.
func headingConfig(t *testing.T, stylesYML string, levels []string, o headingOffsets) *config.Resolved {
	t.Helper()
	scopeIndent := !o.noScopeIndent
	return resolved(t, config.Layer{
		Styles: loadStyles(t, stylesYML),
		Layout: &config.Layout{
			Layout: &config.Offsets{IndentStep: &config.Length{Value: o.stepEm, Unit: config.UnitEm}, ScopeIndent: &scopeIndent},
			Numbering: &config.Numbering{Heading: &config.HeadingNumbering{
				Levels:   levels,
				Gap:      &config.Length{Value: o.gap, Unit: config.UnitPt},
				MinWidth: &config.Length{Value: o.minWidth, Unit: config.UnitPt},
			}},
		},
	})
}

var hierarchical = []string{"{h1}.", "{h1}.{h2}.", "{h1}.{h2}.{h3}."}

// headingStyles has a 10pt body, so that 2em are headingStep, and headings of
// other sizes. An offset that is resolved in the heading itself is wrong.
func headingStyles(family string) string {
	font := func(size int) props {
		return props{"font": fmt.Sprintf("{ family: %q, size: %dpt }", family, size), "bold": "true"}
	}
	return plainStyles(family, 10, map[string]props{"h1": font(16), "h2": font(13), "h3": font(11)})
}

func emitSource(t *testing.T, cfg *config.Resolved, src string) *Output {
	t.Helper()
	return emitFilesWith(t, cfg, md.File{Name: "main.md", Src: []byte(src)})
}

// shownNumbers is a function that returns the displayed number and the title of
// every native heading, as the outline would show them. Needs context.
const shownNumbers = `
#let plain-title(c) = if c.has("text") { c.text } else { c.children.map(x => if x == [ ] { " " } else { x.text }).join() }
#let shown-numbers() = query(heading).map(h => (
  if h.numbering == none { "" } else { numbering(h.numbering, ..counter(heading).at(h.location())) },
  plain-title(h.body),
))
`

// checkNumbers compares the headings of the document with want: pairs of the
// displayed number and the title.
func checkNumbers(t *testing.T, out *Output, want [][2]string) {
	t.Helper()
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	replace := harness(t, out, "", "")
	replace["want.json"] = string(data)
	replace["body.typ"] += shownNumbers + generated(t, out, "body.typ") + `
#context assert.eq(shown-numbers(), json("want.json"))
`
	compile(t, typstBin(t), out, replace)
}

// goldenFile compares got with a golden file, or rewrites the file.
func goldenFile(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing: %v (review the output, then run go test ./internal/emit -run TestGolden -update)\ngot:\n%s", err, got)
	}
	if got != string(want) {
		t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}

// Acceptance: all heading formats of doc 05. numbers.txt has the displayed
// numbers. It is written by hand from doc 05, so -update does not change it: a
// wrong number must not become the expected one. internal/cli uses it too.
func TestGoldenHeadings(t *testing.T) {
	for _, name := range []string{"headings-flat-roman", "headings-flat-arabic", "headings-hierarchical"} {
		t.Run(name, func(t *testing.T) {
			out := emitProject(t, filepath.Join("..", "..", "testdata", "emit", name))
			golden := filepath.Join("..", "..", "testdata", "golden", "emit", name)
			t.Run("numbers", func(t *testing.T) {
				want, err := os.ReadFile(filepath.Join(golden, "numbers.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if got := evalNumbers(t, typstBin(t), out); got != string(want) {
					t.Errorf("displayed numbers:\n%s\nwant:\n%s", got, want)
				}
			})
			t.Run("body.typ", func(t *testing.T) {
				goldenFile(t, filepath.Join(golden, "body.typ"), generated(t, out, "body.typ"))
			})
			// The rest of resolved.typ does not depend on the format.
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

// evalNumbers returns one line for each heading: the number and the title.
func evalNumbers(t *testing.T, bin string, out *Output) string {
	t.Helper()
	root := writeBuild(t, out, map[string]string{
		"body.typ": shownNumbers + generated(t, out, "body.typ") + "\n#context [#metadata(shown-numbers())<shown>]\n",
	})
	cmd := exec.Command(bin, "eval", "query(<shown>).first().value", "--root", root,
		"--ignore-system-fonts", "--in", filepath.Join(root, "build", "main.typ"))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		t.Fatalf("typst eval: %v\n%s", err, stderr.String())
	}
	var shown [][2]string
	if err := json.Unmarshal(data, &shown); err != nil {
		t.Fatalf("%v in %s", err, data)
	}
	var b strings.Builder
	for _, s := range shown {
		b.WriteString(strings.TrimSpace(s[0]+" "+s[1]) + "\n")
	}
	return b.String()
}

// Headings are native Typst headings with a numbering function made from the
// patterns. The numbers equal those that package numbering predicts, for every
// token, number style and literal text (doc 05, "Pattern language").
func TestINV_BE_4(t *testing.T) {
	const deep = "# a\n\n## b\n\n### c\n\n#### d\n\n##### e\n\n###### f\n\n###### g\n\n##### h\n\n## i\n\n# j {-}\n\n## k\n\n# l\n"
	const threeLevels = "# a\n\n## b\n\n### c\n\n### d\n\n## e\n\n# f\n\n## g\n"
	for _, tc := range []struct {
		name   string
		levels []string // nil: the patterns of the base template
		src    string
	}{
		{"default", nil, threeLevels},
		{"flat roman", []string{"{h1:roman}.", "{h2}."}, "# a\n\n## b\n\n## c\n\n# d\n\n# e\n\n# f\n\n## g\n"},
		{"all number styles", []string{
			"{h1:roman}", "{h1:roman_lower}-{h2:alpha}", "{h2:alpha_upper}/{h3:arabic}", "{h4:roman}", "{h5:alpha}", "{h5}{h6:roman_lower}",
		}, deep},
		{"own counter", []string{"{n:roman}.", "{h1}.{n}", "{n:alpha})"}, threeLevels},
		{"literal text is not markup", []string{`§ {h1} "x" \ #[y] $z$ *b* _i_`, "– {h1}…{h2} //", "Глава"}, threeLevels},
		{"heading levels that are skipped", hierarchical, "## a\n\n### b\n\n# c\n\n### d\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layer := config.Layer{}
			if tc.levels != nil {
				layer.Layout = &config.Layout{Numbering: &config.Numbering{Heading: &config.HeadingNumbering{Levels: tc.levels}}}
			}
			cfg := resolved(t, layer)
			state, err := numbering.New(cfg.Numbering)
			if err != nil {
				t.Fatal(err)
			}
			var want [][2]string
			for _, block := range strings.Split(strings.TrimSpace(tc.src), "\n\n") {
				title, unnumbered := strings.CutSuffix(block, " {-}")
				marks, title, _ := strings.Cut(title, " ")
				n, err := state.Heading(len(marks), unnumbered)
				if err != nil {
					t.Fatal(err)
				}
				want = append(want, [2]string{n, title})
			}
			checkNumbers(t, emitSource(t, cfg, tc.src), want)
		})
	}
}

// Acceptance: an unnumbered heading shows no number and does not advance the
// counters, at any level (INV-NUM-1). That nothing is drawn for the number is
// checked by TestHeadingIndent.
func TestUnnumberedHeading(t *testing.T) {
	const src = "# a {-}\n\n# b\n\n## c\n\n# d {-}\n\n## e\n\n## f {-}\n\n### g\n\n### h {-}\n\n### i\n\n# j\n"
	checkNumbers(t, emitSource(t, resolved(t, config.Layer{}), src), [][2]string{
		{"", "a"}, {"1.", "b"}, {"1.1.", "c"}, {"", "d"}, {"1.2.", "e"}, {"", "f"},
		{"1.2.1.", "g"}, {"", "h"}, {"1.2.2.", "i"}, {"2.", "j"},
	})
}

// Acceptance: level-1 headings have no indent and deeper levels are offset by
// indent_step. The titles are hidden, so the ink is that of the numbers, which
// are "1." at every level. The unnumbered heading has no ink at all.
func TestHeadingIndent(t *testing.T) {
	const scale = 8
	levels := []string{"{n}.", "{n}.", "{n}.", "{n}.", "{n}.", "{n}."}
	cfg := headingConfig(t, plainStyles(libertinus.family, 10, nil), levels, headingOffsets{stepEm: 2, gap: 6})
	out := emitSource(t, cfg, "# hiddena\n\n## hiddena\n\n### hiddena\n\n#### hiddena\n\n##### hiddena\n\n###### hiddena\n\n# hiddena {-}\n")
	replace := harness(t, out, headingPage, "")
	replace["body.typ"] += emittedWith(t, out, map[string]string{"hiddena": "#hide[x]"})
	img := render(t, typstBin(t), out, replace, scale)[0]

	numbers := bands(img, ink)
	if len(numbers) != len(levels) {
		t.Fatalf("%d lines with a number, want %d", len(numbers), len(levels))
	}
	first := inkLeft(img, numbers[0]) / scale
	// The glyph has a small space on its left.
	if first < headingMargin || first > headingMargin+1 {
		t.Errorf("the number of level 1 starts at %gpt, want %gpt", first, headingMargin)
	}
	for i, b := range numbers {
		want := first + float64(i)*headingStep
		if got := inkLeft(img, b) / scale; math.Abs(got-want) > 0.25 {
			t.Errorf("the number of level %d starts at %gpt, want %gpt", i+1, got, want)
		}
	}
}

// inkLeft returns the first column with ink in the rows of b.
func inkLeft(img *image.NRGBA, b band) float64 {
	for x := 0; x < img.Rect.Dx(); x++ {
		for y := b.first; y <= b.last; y++ {
			if c := img.NRGBAAt(x, y); ink(c.R, c.G, c.B) {
				return float64(x)
			}
		}
	}
	return -1
}

// lineStarts finds where the lines of a text start. words(id) is a text of
// several lines. A word is in a box, because a bare mark in front of the first
// word of a line is placed at the end of the line before
// (spike/003-layout/pm-probe.typ). The mark at the end needs one too, or it is
// placed at the start of the word.
const lineStarts = `
#let words(id) = range(30).map(i => box[#metadata(id)<word>word#box[#metadata(id)<wordend>]]).join(" ")
// The start and the end of every line, from top to bottom. Needs context.
#let line-extents(id) = {
  let at(label) = query(label).filter(m => m.value == id).map(m => m.location().position())
  let words = at(<word>).zip(at(<wordend>)).map(((a, b)) => (y: calc.round(a.y.pt(), digits: 2), from: a.x, to: b.x))
  let ys = words.map(w => w.y).dedup()
  assert(ys.len() >= 2, message: id + " has " + str(ys.len()) + " lines, the test needs 2")
  ys.map(y => {
    let line = words.filter(w => w.y == y)
    (from: calc.min(..line.map(w => w.from)), to: calc.max(..line.map(w => w.to)))
  })
}
// Every line of the text id starts at want.
#let check-lines(id, want) = for (i, x) in line-extents(id).enumerate() {
  near(id + ", line " + str(i + 1), x.from, want)
}
`

// checkLines lays out the document and runs check, Typst code in a context. The
// words in ids are replaced by texts of several lines.
func checkLines(t *testing.T, out *Output, ids []string, check string) {
	t.Helper()
	code := map[string]string{}
	for _, id := range ids {
		code[id] = fmt.Sprintf("#words(%q)", id)
	}
	replace := harness(t, out, headingPage, lineStarts)
	replace["body.typ"] += emittedWith(t, out, code) + "\n#context {\n" + check + "}\n"
	compile(t, typstBin(t), out, replace)
}

// lineCheck is Typst code that checks the start of the lines of the text id,
// in pt from the left margin.
func lineCheck(id string, offset float64) string {
	return fmt.Sprintf("  check-lines(%q, %gpt)\n", id, headingMargin+offset)
}

// Offsets depend only on the nesting level and the configuration: not on the
// font, the font size of the heading or white space in the source. With a wide
// min_width the title is min_width right of the number, so its position gives
// that of the number. Without scope_indent the text under a heading has no
// offset, and the headings keep theirs (D-47).
func TestINV_NUM_6(t *testing.T) {
	const minWidth = 90
	const src = "bodyzero\n\n# titleone\n\nbodyone\n\n## titletwo\n\nbodytwo\n\n### titlethree\n\nbodythree\n\n## titleback\n\nbodyback\n\n# titlelast\n\nbodylast\n"
	want := []struct {
		id    string
		level int // 0 outside of any heading
	}{
		{"zero", 0}, {"one", 1}, {"two", 2}, {"three", 3}, {"back", 2}, {"last", 1},
	}
	for _, tc := range []struct {
		name          string
		font          fontCase
		noScopeIndent bool
	}{
		{"serif", libertinus, false}, {"monospace", dejaVuMono, false}, {"no scope_indent", libertinus, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := headingConfig(t, headingStyles(tc.font.family), hierarchical,
				headingOffsets{stepEm: 2, gap: 6, minWidth: minWidth, noScopeIndent: tc.noScopeIndent})
			out := emitSource(t, cfg, src)
			var ids []string
			check := ""
			for _, w := range want {
				markerX := math.Max(0, float64(w.level-1)) * headingStep
				base := markerX
				if tc.noScopeIndent {
					base = 0
				}
				ids = append(ids, "body"+w.id)
				check += lineCheck("body"+w.id, base)
				if w.level > 0 {
					ids = append(ids, "title"+w.id)
					check += lineCheck("title"+w.id, markerX+minWidth)
				}
			}
			checkLines(t, out, ids, check)
		})
	}

	t.Run("white space in the source", func(t *testing.T) {
		cfg := resolved(t, config.Layer{})
		tidy := generated(t, emitSource(t, cfg, "# alfa\n\nbravo\n\n## charlie\n\ndelta\n"), "body.typ")
		loose := generated(t, emitSource(t, cfg, "  #   alfa\n\n  bravo\n\n   ##  charlie  \n\n delta\n"), "body.typ")
		if loose != tidy {
			t.Errorf("body.typ depends on white space in the source:\n%s\nwant:\n%s", loose, tidy)
		}
	})
}

// The lines of a title start at the text_x of the heading: the width of its own
// number, measured in the style of the heading, plus the gap, or min_width if
// that is wider.
func TestINV_NUM_7(t *testing.T) {
	src := "# titlea\n\n## titleb\n\n### titlec\n\n" + strings.Repeat("# x\n\n", 8) +
		"# titled\n\n" + strings.Repeat("## x\n\n", 11) + "## titlee\n"
	headings := []struct {
		id     string
		level  int
		number string
	}{
		{"titlea", 1, "1."}, {"titleb", 2, "1.1."}, {"titlec", 3, "1.1.1."}, {"titled", 1, "10."}, {"titlee", 2, "10.12."},
	}
	sizes := []int{16, 13, 11}
	for _, font := range []fontCase{libertinus, dejaVuMono} {
		// 30pt is wider than some of the numbers with their gap.
		for _, minWidth := range []float64{0, 30} {
			t.Run(fmt.Sprintf("%s, min_width %gpt", font.family, minWidth), func(t *testing.T) {
				t.Parallel()
				cfg := headingConfig(t, headingStyles(font.family), hierarchical, headingOffsets{stepEm: 2, gap: 7, minWidth: minWidth})
				var ids []string
				check := ""
				for _, h := range headings {
					ids = append(ids, h.id)
					check += fmt.Sprintf(`  check-lines(%q, %gpt + calc.max(%gpt, 7pt + measure(text(font: %q, size: %dpt, weight: "bold", %q)).width))
`, h.id, headingMargin+float64(h.level-1)*headingStep, minWidth, font.family, sizes[h.level-1], h.number)
				}
				checkLines(t, emitSource(t, cfg, src), ids, check)
			})
		}
	}
}

// Acceptance: the title of an unnumbered heading starts at the marker_x of its
// level, without gap and min_width, on every line, and the text under it at the
// base of its level.
func TestUnnumberedHeadingLayout(t *testing.T) {
	cfg := headingConfig(t, headingStyles(libertinus.family), hierarchical, headingOffsets{stepEm: 2, gap: 7, minWidth: 50})
	out := emitSource(t, cfg, "# x\n\n### titlethree {-}\n\nbodythree\n\n## titletwo {-}\n\nbodytwo\n\n# titleone {-}\n\nbodyone\n")
	var ids []string
	check := ""
	for i, id := range []string{"one", "two", "three"} {
		for _, kind := range []string{"title", "body"} {
			ids = append(ids, kind+id)
			check += lineCheck(kind+id, float64(i)*headingStep)
		}
	}
	checkLines(t, out, ids, check)
}

// Acceptance: align of a heading (D-47). center and right align each line between
// marker_x and the right edge, without hanging indent; the number box is part of
// the first line. justify keeps the hanging indent. Only justify stretches lines.
func TestHeadingAlign(t *testing.T) {
	const (
		gap     = 7
		markerX = headingMargin + headingStep // of level 2
		right   = 300 - headingMargin
	)
	// lines are the extents of the lines of a title, and box is the width of
	// the number box, 0 without a number.
	checks := map[string]string{
		"left": `for l in lines { near(id, l.from, %[1]gpt + box) }
    assert(lines.slice(0, -1).any(l => l.to < %[2]gpt - 1pt), message: id + " is justified")`,
		"justify": `for l in lines { near(id, l.from, %[1]gpt + box) }
    for l in lines.slice(0, -1) { near(id + ", end", l.to, %[2]gpt) }
    assert(lines.last().to < %[2]gpt - 1pt, message: id + ": the last line is stretched")`,
		"center": `for (i, l) in lines.enumerate() {
      near(id + ", middle of line " + str(i + 1), (l.from - (if i == 0 { box } else { 0pt }) + l.to) / 2, (%[1]gpt + %[2]gpt) / 2)
    }`,
		"right": `for l in lines { near(id + ", end", l.to, %[2]gpt) }
    assert(lines.last().from > %[1]gpt + box + 1pt, message: id + ": the test needs a short last line")
    assert(lines.any(l => l.from < %[1]gpt + box - 0.1pt) or box == 0pt, message: id + " has a hanging indent")`,
	}
	for align, check := range checks {
		t.Run(align, func(t *testing.T) {
			t.Parallel()
			styles := plainStyles(libertinus.family, 10, map[string]props{
				"h2": {"font": `{ family: "Libertinus Serif", size: 13pt }`, "bold": "true", "align": align},
			})
			cfg := headingConfig(t, styles, hierarchical, headingOffsets{stepEm: 2, gap: gap})
			out := emitSource(t, cfg, "# x\n\n## numberedtitle\n\n## plaintitle {-}\n")
			checkLines(t, out, []string{"numberedtitle", "plaintitle"}, fmt.Sprintf(`
  let number = measure(text(font: "Libertinus Serif", size: 13pt, weight: "bold", "1.1.")).width
  for (id, box) in (("numberedtitle", number + %dpt), ("plaintitle", 0pt)) {
    let lines = line-extents(id)
    `, gap)+fmt.Sprintf(check, float64(markerX), float64(right))+"\n  }\n")
		})
	}
}
