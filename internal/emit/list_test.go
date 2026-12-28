package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 025: lists and offsets (doc 05). The markers that are printed,
// and their positions, are tested in internal/cli/lists_test.go.

// emitList emits Markdown that may contain lists.
func emitList(t *testing.T, cfg *config.Resolved, src string) *Output {
	t.Helper()
	c, err := md.ParseFiles([]md.File{{Name: "main.md", Src: []byte(src)}})
	if err != nil {
		t.Fatalf("the test source has source errors: %v", err)
	}
	res, err := resolve.Check(c.Doc, c.Labels, nil, cfg, resolve.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return emitDoc(t, c.Doc, cfg, res)
}

// listLayout are the layout.yml values that place list items. indent_step is
// headingStep: 2em of a 10pt body.
type listLayout struct {
	gap, minWidth float64 // pt
	noScopeIndent bool
	ordered       []string // nil: the patterns of the base template
}

func listConfig(t *testing.T, stylesYML string, l listLayout) *config.Resolved {
	t.Helper()
	scopeIndent := !l.noScopeIndent
	return resolved(t, config.Layer{
		Styles: loadStyles(t, stylesYML),
		Layout: &config.Layout{
			Layout: &config.Offsets{IndentStep: &config.Length{Value: 2, Unit: config.UnitEm}, ScopeIndent: &scopeIndent},
			Numbering: &config.Numbering{List: &config.ListNumbering{
				Ordered:        l.ordered,
				Gap:            &config.Length{Value: l.gap, Unit: config.UnitPt},
				MarkerMinWidth: &config.Length{Value: l.minWidth, Unit: config.UnitPt},
			}},
		},
	})
}

// listStyles has a 10pt body with a tab_size of 15pt, and bold 14pt list items:
// an offset or a marker measured in the wrong style is wrong.
func listStyles(family string) string {
	return plainStyles(family, 10, map[string]props{"body": {"tab_size": "15pt"}}) +
		"  list_item: { font: { size: 14pt }, bold: true }\n"
}

// Acceptance: the normative example of requirements.en.md, section 4, as headings
// and as a list (A-01). The source variants give the same body.typ. The layout
// is tested by TestIntegrationNormativeExample in internal/cli.
func TestGoldenNormativeExample(t *testing.T) {
	for _, name := range []string{"normative-headings", "normative-list"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("..", "..", "testdata", "emit", name)
			want := generated(t, emitListProject(t, dir, "main.md"), "body.typ")
			if got := generated(t, emitListProject(t, dir, "indented.md"), "body.typ"); got != want {
				t.Errorf("body.typ depends on the indentation of the source:\n%s\nwant:\n%s", got, want)
			}
			goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", name, "body.typ"), want)
		})
	}
}

// emitListProject emits a content file with the configuration of a project.
func emitListProject(t *testing.T, dir, content string) *Output {
	t.Helper()
	layout, err := config.LoadLayout(filepath.Join(dir, "layout.yml"))
	if err != nil {
		t.Fatal(err)
	}
	styles, err := config.LoadStyles(filepath.Join(dir, "styles.yml"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, content))
	if err != nil {
		t.Fatal(err)
	}
	return emitList(t, resolved(t, config.Layer{Layout: layout, Styles: styles}), string(src))
}

// Every item is a call of pm-item, and Typst's own lists are not used.
func TestINV_BE_5(t *testing.T) {
	out := emitList(t, resolved(t, config.Layer{}), "- a\n- b\n  1) c\n  2) d\n\ntext\n\n3) e\n")
	body := generated(t, out, "body.typ")
	if n := strings.Count(body, "#pm-item("); n != 5 {
		t.Errorf("%d calls of pm-item, want 5:\n%s", n, body)
	}
	const forbidden = `#show enum: it => panic("a built-in enum")
#show list: it => panic("a built-in list")
`
	compile(t, typstBin(t), out, map[string]string{"main.typ": forbidden + generated(t, out, "main.typ")})
}

// Text in an item is never markup.
func TestINV_BE_1_Lists(t *testing.T) {
	src := "- " + hostileSrc + "\n- *x* (y)\n\n  " + hostileSrc + "\n  1) " + hostileSrc + "\n"
	want := []string{hostileText, markedText(part{italic, "x"}, plain(" (y)")), hostileText, hostileText}
	out := emitList(t, resolved(t, config.Layer{}), src)
	checkWithReader(t, out, want)
	t.Run("typst", func(t *testing.T) { checkWithTypst(t, typstBin(t), out, want) })
}

// An item is drawn in the style list_item, a paragraph under it in body.
func TestListItemStyle(t *testing.T) {
	out := emitList(t, listConfig(t, listStyles(libertinus.family), listLayout{}), "- alfa\n\n  bravo\n")
	check := func(size int, weight string) string {
		return fmt.Sprintf(`#context { assert.eq((text.size, text.weight), (%dpt, %q)); [x] }`, size, weight)
	}
	compile(t, typstBin(t), out, map[string]string{
		"body.typ": emittedWith(t, out, map[string]string{"alfa": check(14, "bold"), "bravo": check(10, "regular")}),
	})
}

// Exactly one weak v between two blocks, also inside an item: lists are emitted
// flat. An item has the style list_item, a paragraph in it the style body.
func TestINV_BE_3_Lists(t *testing.T) {
	const (
		itemItem = 300 + 100
		itemBody = 4000 + 3
		bodyItem = 4 + 1000
		itemH1   = 4000 + 18
		tocBody  = 40 + 3
	)
	language := "en"
	cfg := resolved(t, config.Layer{PGM: &config.PGM{Language: &language}, Styles: loadStyles(t, gapStyles+
		"  list_item: { spacing: { before_same: 100pt, before_other: 1000pt, after_same: 300pt, after_other: 4000pt } }\n"+
		"  toc_1: { spacing: { after_other: 40pt } }\n  toc_title: { spacing: { after_other: 500pt } }\n")})
	for _, tc := range []struct {
		name, src string
		want      []float64
	}{
		{"items", "- a\n- b\n- c\n", []float64{itemItem, itemItem}},
		{"nested items", "- a\n  1) b\n  2) c\n- d\n", []float64{itemItem, itemItem, itemItem}},
		{"lists of two kinds", "- a\n\n1) b\n", []float64{itemItem}},
		{"around a list", "a\n\n- b\n\nc\n", []float64{bodyItem, itemBody}},
		{"paragraph in an item", "- a\n\n  b\n- c\n", []float64{itemBody, bodyItem}},
		{"list and heading", "- a\n\n# b\n", []float64{itemH1}},
		{"continue adds nothing", "1) a\n\nb\n\n{continue}\n1) c\n", []float64{itemBody, bodyItem}},
		{"continue directly after the list", "1) a\n\n{continue}\n1) b\n", []float64{itemItem}},
		{"marker on its own line", "a\n\n- - b\n", []float64{bodyItem, itemItem}},
		// A heading in an item has an entry too, so the table ends with toc_1.
		{"table of contents with a heading in an item", "{toc}\n\na\n\n- b\n\n  # c\n", []float64{tocBody, bodyItem, itemH1}},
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
			if n := len(anyV.FindAllString(body, -1)); n != len(got) || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%d vertical spaces, the weak ones are %v; want only the weak ones %v:\n%s", n, got, tc.want, body)
			}
		})
	}
}

// Items and the blocks in them map to their first source line.
func TestINV_BE_7_Lists(t *testing.T) {
	out := emitList(t, resolved(t, config.Layer{}),
		"1) alfa\n   bravo\n2) charlie\n\n   delta\n\n   - echo\n\n\tfoxtrot\n\ngolf\n\n{continue}\n1) hotel\n")
	want := map[string]int{"alfa": 1, "bravo": 1, "charlie": 3, "delta": 5, "echo": 7, "foxtrot": 9, "golf": 11, "hotel": 14}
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

// Acceptance: all offsets are lengths, with the same result in a monospace font.
// They depend only on the nesting level and the configuration. The wide
// marker_min_width gives text_x without measuring a marker.
func TestINV_NUM_6_Lists(t *testing.T) {
	const minWidth = 90
	const src = "1) itemzero\n   1) itemzerob\n      - itemzeroc\n\n" +
		"## x\n\n- itemtwo\n  - itemtwob\n    1) itemtwoc\n\n" +
		"### x\n\n1) itemthree\n   - itemthreeb\n"
	items := []struct {
		id           string
		heading, own int // nesting levels
	}{
		{"itemzero", 1, 1}, {"itemzerob", 1, 2}, {"itemzeroc", 1, 3},
		{"itemtwo", 2, 1}, {"itemtwob", 2, 2}, {"itemtwoc", 2, 3},
		{"itemthree", 3, 1}, {"itemthreeb", 3, 2},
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
			cfg := listConfig(t, listStyles(tc.font.family), listLayout{gap: 6, minWidth: minWidth, noScopeIndent: tc.noScopeIndent})
			var ids []string
			check := ""
			for _, i := range items {
				base := float64(i.heading-1) * headingStep
				if tc.noScopeIndent {
					base = 0
				}
				ids = append(ids, i.id)
				check += lineCheck(i.id, base+float64(i.own-1)*headingStep+minWidth)
			}
			checkListLines(t, emitList(t, cfg, src), ids, check)
		})
	}

	t.Run("white space and markers in the source", func(t *testing.T) {
		cfg := resolved(t, config.Layer{})
		tidy := generated(t, emitList(t, cfg, "1) a\n   - b\n   - c\n2) d\n"), "body.typ")
		loose := generated(t, emitList(t, cfg, "  1.   a\n\n         *   b\n\n         *   c\n\n  7.   d\n"), "body.typ")
		if loose != tidy {
			t.Errorf("body.typ depends on white space or markers in the source:\n%s\nwant:\n%s", loose, tidy)
		}

		// The text of an item is the same below its marker (INV-SRC-2).
		want := generated(t, emitList(t, cfg, "- a\n"), "body.typ")
		for _, src := range []string{"-\n  a\n", "-\n\ta\n"} {
			if got := generated(t, emitList(t, cfg, src), "body.typ"); got != want {
				t.Errorf("%q gives\n%s\nwant, as for \"- a\":\n%s", src, got, want)
			}
		}
	})
}

// checkListLines is checkLines for ids of which one may be the start of another.
func checkListLines(t *testing.T, out *Output, ids []string, check string) {
	t.Helper()
	body := regexp.MustCompile(`\b(`+strings.Join(ids, "|")+`)\b`).ReplaceAllString(
		generated(t, out, "body.typ"), `#words("$1")`)
	body = keepChapters(generated(t, out, "body.typ"), body)
	for _, id := range ids {
		if !strings.Contains(body, fmt.Sprintf("#words(%q)", id)) {
			t.Fatalf("body.typ does not contain the text %q:\n%s", id, body)
		}
	}
	replace := harness(t, out, headingPage, lineStarts)
	replace["body.typ"] += body + "\n#context {\n" + check + "}\n"
	compile(t, typstBin(t), out, replace)
}

// textCheck checks that the lines of the item id start at the text_x of its
// level: marker_x plus the width of the widest of the level's markers in the
// style of the items and the gap, or marker_min_width if that is wider.
func textCheck(id, family string, markerX float64, l listLayout, widest string) string {
	return fmt.Sprintf(`  check-lines(%q, %gpt + calc.max(%gpt, %gpt + measure(text(font: %q, size: 14pt, weight: "bold", %q)).width))
`, id, headingMargin+markerX, l.minWidth, l.gap, family, widest)
}

// All lines of an item start at its text_x, for ordered and bullet lists. The
// marker is measured in the style of the item.
func TestINV_NUM_7_Lists(t *testing.T) {
	for _, font := range []fontCase{libertinus, dejaVuMono} {
		for _, minWidth := range []float64{0, 40} {
			t.Run(fmt.Sprintf("%s, marker_min_width %gpt", font.family, minWidth), func(t *testing.T) {
				t.Parallel()
				l := listLayout{gap: 7, minWidth: minWidth}
				out := emitList(t, listConfig(t, listStyles(font.family), l), "1) itema\n   1) itemb\n\n- itemc\n  - itemd\n    - iteme\n")
				checkListLines(t, out, []string{"itema", "itemb", "itemc", "itemd", "iteme"},
					textCheck("itema", font.family, 0, l, "1)")+
						textCheck("itemb", font.family, headingStep, l, "1)")+
						textCheck("itemc", font.family, 0, l, "●")+
						textCheck("itemd", font.family, headingStep, l, "○")+
						textCheck("iteme", font.family, 2*headingStep, l, "–"))
			})
		}
	}
}

// Acceptance: the widest marker of a level aligns the texts of the level, and one
// wider than marker_min_width widens the whole level, but no other level. The
// widest marker is not the last one: VIII. of nine. That there is no warning is
// tested by TestIntegrationListMarkers in internal/cli.
func TestINV_NUM_8(t *testing.T) {
	const src = "1) itema\n" +
		"   1) nesteda\n   2) nestedb\n" +
		"2) itemb\n3) x\n4) x\n5) x\n6) x\n7) x\n8) itemh\n9) itemi\n"
	for _, minWidth := range []float64{0, 30, 100} { // 30pt is wider than the narrow markers only
		t.Run(fmt.Sprintf("marker_min_width %gpt", minWidth), func(t *testing.T) {
			t.Parallel()
			l := listLayout{gap: 7, minWidth: minWidth, ordered: []string{"{n:roman}.", "{n})"}}
			out := emitList(t, listConfig(t, listStyles(libertinus.family), l), src)
			check := ""
			ids := []string{"itema", "itemb", "itemh", "itemi"}
			for _, id := range ids {
				check += textCheck(id, libertinus.family, 0, l, "VIII.")
			}
			// 2) is as wide as 1): the digits of the font have one width.
			check += textCheck("nesteda", libertinus.family, headingStep, l, "2)") +
				textCheck("nestedb", libertinus.family, headingStep, l, "2)")
			checkListLines(t, out, append(ids, "nesteda", "nestedb"), check)
		})
	}
}

// A list level is one list (D-48): sibling nested lists, a list after {continue}
// and a bullet list next to an ordered one each have their own text_x. Only a
// marker_min_width wider than all markers aligns them.
func TestINV_NUM_8_SeparateLists(t *testing.T) {
	const src = "1) itema\n   1) nesteda\n2) itemb\n\n   8) nestedb\n   9) nestedc\n\n" +
		"text\n\n{continue}\n1) itemc\n\n- itemd\n"
	for _, minWidth := range []float64{0, 100} {
		t.Run(fmt.Sprintf("marker_min_width %gpt", minWidth), func(t *testing.T) {
			t.Parallel()
			l := listLayout{gap: 7, minWidth: minWidth, ordered: []string{"{n:roman}."}}
			out := emitList(t, listConfig(t, listStyles(libertinus.family), l), src)
			var ids []string
			check := ""
			for _, i := range []struct {
				id      string
				markerX float64
				widest  string
			}{
				{"itema", 0, "II."}, {"itemb", 0, "II."}, {"itemc", 0, "III."}, {"itemd", 0, "●"},
				{"nesteda", headingStep, "I."}, {"nestedb", headingStep, "VIII."}, {"nestedc", headingStep, "VIII."},
			} {
				ids = append(ids, i.id)
				check += textCheck(i.id, libertinus.family, i.markerX, l, i.widest)
			}
			checkListLines(t, out, ids, check)
		})
	}
}

// tabCheck checks a paragraph with a first-line indent of 15pt, the tab_size of
// listStyles.
func tabCheck(id string, offset float64) string {
	return fmt.Sprintf(`  let lines = line-extents(%[1]q)
  near(%[1]q + ", first line", lines.first().from, %[2]gpt + 15pt)
  for l in lines.slice(1) { near(%[1]q + ", other lines", l.from, %[2]gpt) }
`, id, headingMargin+offset)
}

// Acceptance: a paragraph under a heading or an item starts at the offset of that
// scope, and a leading TAB adds one tab_size to its first line. The offset under
// an item is the marker_x of the item, as in the normative example, where the
// text under 1.1. starts below the number.
func TestINV_NUM_9(t *testing.T) {
	const src = "\ttabzero\n\nbodyzero\n\n## x\n\n\ttabhead\n\nbodyhead\n\n" +
		"1) x\n\n   bodyone\n\n\ttabone\n\n" +
		"   - x\n\n     bodytwo\n\n     \ttabtwo\n\n" +
		"   bodyback\n\n2) x\n\nbodyafter\n"
	for _, font := range []fontCase{libertinus, dejaVuMono} {
		t.Run(font.family, func(t *testing.T) {
			t.Parallel()
			cfg := listConfig(t, listStyles(font.family), listLayout{gap: 7, minWidth: 30})
			var ids []string
			check := ""
			for _, p := range []struct {
				id     string
				offset float64
			}{
				{"zero", 0}, {"head", headingStep}, {"one", headingStep}, {"two", 2 * headingStep},
				{"back", headingStep}, {"after", headingStep},
			} {
				ids = append(ids, "body"+p.id)
				check += lineCheck("body"+p.id, p.offset)
				if strings.Contains(src, "tab"+p.id) {
					ids = append(ids, "tab"+p.id)
					check += tabCheck("tab"+p.id, p.offset)
				}
			}
			checkListLines(t, emitList(t, cfg, src), ids, check)
		})
	}
}

// Without scope_indent, text under a heading or an item has no offset, also in a
// nested item; the items keep the offsets of their nesting (D-48).
func TestINV_NUM_9_NoScopeIndent(t *testing.T) {
	const minWidth = 60
	const src = "## x\n\nbodyhead\n\n1) itemone\n\n   bodyone\n\n" +
		"   - itemtwo\n\n     bodytwo\n\n     \ttabtwo\n\n" +
		"     1) itemthree\n\n        bodythree\n\n" +
		"   bodyback\n\n2) itemlast\n\nbodyafter\n"
	cfg := listConfig(t, listStyles(libertinus.family), listLayout{gap: 7, minWidth: minWidth, noScopeIndent: true})
	ids := []string{"tabtwo"}
	check := tabCheck("tabtwo", 0)
	for _, p := range []struct {
		id     string
		offset float64
	}{
		{"bodyhead", 0}, {"bodyone", 0}, {"bodytwo", 0}, {"bodythree", 0}, {"bodyback", 0}, {"bodyafter", 0},
		{"itemone", minWidth}, {"itemtwo", headingStep + minWidth}, {"itemthree", 2*headingStep + minWidth}, {"itemlast", minWidth},
	} {
		ids = append(ids, p.id)
		check += lineCheck(p.id, p.offset)
	}
	checkListLines(t, emitList(t, cfg, src), ids, check)
}

// A heading of the same or a higher level closes the scope, and with it the
// scopes of the items before it: text and lists after it use its own offset.
func TestINV_NUM_10(t *testing.T) {
	const minWidth = 60
	const src = "### x\n\nbodya\n\n1) x\n   1) x\n\n      bodyb\n\n" +
		"### x\n\nbodyc\n\n1) itemc\n\n" +
		"## x\n\nbodyd\n\n1) itemd\n   1) x\n\n" +
		"# x\n\nbodye\n\n1) iteme\n\n" +
		"### x\n\nbodyf\n\n# x {-}\n\nbodyg\n\n1) itemg\n"
	cfg := listConfig(t, listStyles(libertinus.family), listLayout{gap: 7, minWidth: minWidth})
	var ids []string
	check := ""
	for _, p := range []struct {
		id     string
		offset float64
	}{
		{"bodya", 2 * headingStep}, {"bodyb", 3 * headingStep},
		{"bodyc", 2 * headingStep}, {"itemc", 2*headingStep + minWidth},
		{"bodyd", headingStep}, {"itemd", headingStep + minWidth},
		{"bodye", 0}, {"iteme", minWidth},
		{"bodyf", 2 * headingStep}, {"bodyg", 0}, {"itemg", minWidth},
	} {
		ids = append(ids, p.id)
		check += lineCheck(p.id, p.offset)
	}
	checkListLines(t, emitList(t, cfg, src), ids, check)
}

// A heading inside an item sets the offset of the text after it only until that
// item ends (D-48). It has the offset of its own level, and moves neither the
// items of its list nor those of nested lists.
func TestINV_NUM_10_HeadingInItem(t *testing.T) {
	const minWidth = 60
	const src = "## x\n\n" +
		"1) itema\n\n   bodya\n\n   # titlea {-}\n\n   bodyb\n\n" +
		"   1) nesteda\n\n      bodyc\n\n   bodyd\n\n" +
		"2) itemb\n\n   bodye\n\n   #### titleb {-}\n\n   bodyf\n\n" +
		"3) itemc\n\n   1) nestedb\n\n      # titlec {-}\n\n      bodyg\n\n   2) nestedc\n\n      bodyh\n\n   bodyi\n\n" +
		"   # x {-}\n\n" +
		"bodyj\n\n- itemd\n"
	cfg := listConfig(t, listStyles(libertinus.family), listLayout{gap: 7, minWidth: minWidth})
	var ids []string
	check := ""
	for _, p := range []struct {
		id     string
		offset float64
	}{
		{"itema", headingStep + minWidth}, {"bodya", headingStep},
		{"titlea", 0}, {"bodyb", 0},
		{"nesteda", 2*headingStep + minWidth}, {"bodyc", 2 * headingStep},
		{"bodyd", 0}, // the heading applies until item 1 ends
		{"itemb", headingStep + minWidth}, {"bodye", headingStep},
		{"titleb", 3 * headingStep}, {"bodyf", 3 * headingStep},
		{"itemc", headingStep + minWidth}, {"nestedb", 2*headingStep + minWidth},
		{"titlec", 0}, {"bodyg", 0},
		{"nestedc", 2*headingStep + minWidth}, {"bodyh", 2 * headingStep}, {"bodyi", headingStep},
		{"bodyj", headingStep}, {"itemd", headingStep + minWidth}, // after the list: as before it
	} {
		ids = append(ids, p.id)
		check += lineCheck(p.id, p.offset)
	}
	checkListLines(t, emitList(t, cfg, src), ids, check)
}

// An item that starts with a code block has its marker alone, and the block gets the markers
// of the list, which place it at text_x (doc 05, Layout model). What is printed is tested by
// TestIntegrationListItemStartsWithCode in internal/cli.
func TestListItemStartsWithCode(t *testing.T) {
	body := generated(t, emitList(t, resolved(t, config.Layer{}), "1) a\n2) ```\n   x\n   ```\n\n   b\n"), "body.typ")
	const item = `#pm-item("2)", ("1)", "2)"), 0pt)[]`
	_, after, ok := strings.Cut(body, item)
	if !ok {
		t.Fatalf("body.typ has no %s:\n%s", item, body)
	}
	_, code, _ := strings.Cut(after, "#pm-code(")
	code, _, _ = strings.Cut(code, "\n#v(")
	if !strings.Contains(code, `"x"`) || !strings.Contains(code, `markers: ("1)", "2)")`) {
		t.Errorf("the code block does not get the markers of the list: %q in\n%s", code, body)
	}
	if n := strings.Count(body, "markers: "); n != 1 {
		t.Errorf("%d blocks get the markers, want only the first one of the item:\n%s", n, body)
	}
}
