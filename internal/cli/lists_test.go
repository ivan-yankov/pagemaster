package cli

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Tests for task 025: the printed markers of lists and their positions.

// checkLayout builds a project and compares the lines of the first page with
// want: the start of the line in pt from the left margin, a space, and its
// text. Nothing may be printed on stderr, because a wide marker is no warning
// (D-19).
func checkLayout(t *testing.T, dir, pdf, want string) {
	t.Helper()
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	got := pdfLines(t, filepath.Join(dir, "build", pdf))
	// The page has no other text, so the number of lines is known.
	lines := strings.Split(strings.TrimSpace(want), "\n")
	if len(got) != len(lines) {
		t.Fatalf("%d lines, want %d:\n%s\nwant:\n%s", len(got), len(lines), textOf(got), want)
	}
	for i, l := range lines {
		offset, text, _ := strings.Cut(l, " ")
		x, err := strconv.ParseFloat(offset, 64)
		if err != nil {
			t.Fatal(err)
		}
		if got[i].text() != text {
			t.Errorf("line %d is %q, want %q", i+1, got[i].text(), text)
		}
		wantPt(t, "start of line "+strconv.Itoa(i+1)+", "+strconv.Quote(text), got[i].from()-pageLeft, x)
	}
}

// Acceptance: the normative example of requirements.en.md, section 4, looks as
// specified, as headings and as a list, from both source variants. layout.txt is
// written by hand from the requirement; -update does not change it.
func TestIntegrationNormativeExample(t *testing.T) {
	realTypst(t)
	for _, name := range []string{"normative-headings", "normative-list"} {
		want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "emit", name, "layout.txt"))
		if err != nil {
			t.Fatal(err)
		}
		for _, variant := range []string{"main.md", "indented.md"} {
			t.Run(name+"/"+variant, func(t *testing.T) {
				dir := copyProject(t, filepath.Join("..", "..", "testdata", "emit", name))
				writeFile(t, filepath.Join(dir, "main.md"), readTree(t, dir)[variant])
				checkLayout(t, dir, "normative.pdf", string(want))
			})
		}
	}
}

// listProject returns a project with an indent_step of 20pt. list is the value
// of numbering.list.
func listProject(t *testing.T, src, list string) string {
	t.Helper()
	return newProject(t, map[string]string{
		"pgm.yml":    "language: en\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left }\n",
		"layout.yml": "layout: { indent_step: 2em, footer: { center: \"\" } }\nnumbering: { list: " + list + " }\n",
		"main.md":    src,
	})
}

type listCase struct{ name, list, src, want string }

func runListCases(t *testing.T, cases []listCase) {
	t.Helper()
	realTypst(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkLayout(t, listProject(t, tc.src, tc.list), "document.pdf", tc.want)
		})
	}
}

// Scope: bullets cycle and the last ordered pattern repeats, both by nesting
// depth. Markers are text, not markup.
func TestIntegrationListMarkers(t *testing.T) {
	const deepBullets = "- a\n  - b\n    - c\n      - d\n        - e\n"
	const deepOrdered = "1) a\n   1) b\n      1) c\n         1) d\n"
	runListCases(t, []listCase{
		{"default bullets", "{}", deepBullets, "0 ● a\n20 ○ b\n40 – c\n60 ● d\n80 ○ e"},
		{"default ordered", "{}", deepOrdered, "0 1) a\n20 1) b\n40 1) c\n60 1) d"},
		{"pattern per level", `{ ordered: ["{n:roman}.", "{n:alpha})", "({n})"] }`,
			"1) a\n2) b\n   1) c\n   2) d\n\n      3) e\n\n         4) f\n3) g\n",
			"0 I. a\n0 II. b\n20 a) c\n20 b) d\n40 (3) e\n60 (4) f\n0 III. g"},
		{"the level counts lists of both kinds", `{ ordered: ["{n}.", "{n:alpha})", "({n})"] }`,
			"- a\n  1) b\n     - c\n       1) d\n\n1) e\n   - f\n",
			"0 ● a\n20 a) b\n40 – c\n60 (1) d\n0 1. e\n20 ○ f"},
		{"markers are text", `{ ordered: ['*{n}* #x \ [y] $z$'], bullets: ['{n} _a_ // #b'], marker_min_width: 0pt }`,
			"1) a\n\n- b\n", "0 *1* #x \\ [y] $z$ a\n0 {n} _a_ // #b b"},
		// The start number comes from the source; the other typed numbers do not.
		{"start number", "{}", "7) a\n7) b\n1) c\n\ntext\n\n0) d\n", "0 7) a\n0 8) b\n0 9) c\n0 text\n0 0) d"},
		{"a wide marker is no warning", `{ ordered: ["{n:roman}."], marker_min_width: 1pt }`,
			"38) a\n39) b\n", "0 XXXVIII. a\n0 XXXIX. b"},
	})
}

// Acceptance: {continue} continues the numbers across other blocks (doc 05). The
// numbers themselves are tested in internal/resolve; here they are printed.
func TestINV_NUM_12_Lists(t *testing.T) {
	runListCases(t, []listCase{
		{"text", "{}", "1) First\n\nExplanatory text.\n\n{continue}\n2) Second\n3) Third\n",
			"0 1) First\n0 Explanatory text.\n0 2) Second\n0 3) Third"},
		{"typed numbers are ignored", "{}", "4) a\n5) b\n\ntext\n\n- c\n\n{continue}\n1) d\n1) e\n",
			"0 4) a\n0 5) b\n0 text\n0 ● c\n0 6) d\n0 7) e"},
		{"in an item", "{}", "- a\n  1) b\n\n  text\n\n  {continue}\n  1) c\n",
			"0 ● a\n20 1) b\n0 text\n20 2) c"},
		{"without continue", "{}", "1) a\n\ntext\n\n1) b\n", "0 1) a\n0 text\n0 1) b"},
	})
}

// After a heading a list starts with its typed number again (INV-NUM-11);
// {continue} there is an error, which internal/resolve tests.
func TestINV_NUM_11_Lists(t *testing.T) {
	runListCases(t, []listCase{{"numbers start again", "{}",
		"1) a\n2) b\n\n## x {-}\n\n1) c\n\ntext\n\n{continue}\n1) d\n",
		"0 1) a\n0 2) b\n20 x\n20 1) c\n20 text\n20 2) d"}})
}

// Acceptance: the marker of an item whose body starts with a nested list stands
// alone on its line at marker_x, and the nested items keep their own marker_x. An
// item without any content is a marker alone too: no content is dropped.
func TestIntegrationMarkerAlone(t *testing.T) {
	runListCases(t, []listCase{
		{"nested list", "{}", "1) - a\n   - b\n2) c\n", "0 1)\n20 ○ a\n20 ○ b\n0 2) c"},
		{"two levels", "{}", "- - - a\n", "0 ●\n20 ○\n40 – a"},
		{"in a scope, with text after the list", "{}", "## x {-}\n\n1) a\n2) 1) b\n\n   text\n", "20 x\n20 1) a\n20 2)\n40 1) b\n20 text"},
		// The heading keeps the position of its own level.
		{"heading", "{}", "## x {-}\n\n- # y {-}\n- b\n", "20 x\n20 ●\n0 y\n20 ● b"},
		{"empty item", "{}", "- a\n-\n- b\n", "0 ● a\n0 ●\n0 ● b"},
	})
}

// align of list_item (doc 05, INV-NUM-7; D-48): the marker is at marker_x for
// every align, and all lines of the text are between text_x and the right edge.
func TestINV_NUM_7_ListAlign(t *testing.T) {
	realTypst(t)
	const step, width = 20, 30 // indent_step and marker_min_width
	long := strings.TrimSpace(strings.Repeat("lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor ", 3))
	for _, align := range []string{"left", "justify", "center", "right"} {
		t.Run(align, func(t *testing.T) {
			dir := listProject(t, "1) "+long+"\n2) short\n   - "+long+"\n3) - short\n",
				fmt.Sprintf("{ gap: 5pt, marker_min_width: %dpt }", width))
			writeFile(t, filepath.Join(dir, "styles.yml"),
				"styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n  list_item: { align: "+align+" }\n")
			build(t, ExitOK, dir)
			lines := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
			for _, item := range []struct {
				marker  string
				markerX float64
				kind    string // of the text: long, short or none
			}{
				{"1)", 0, "long"}, {"2)", 0, "short"}, {"○", step, "long"}, {"3)", 0, "none"}, {"○", step, "short"},
			} {
				if len(lines) == 0 || lines[0][0].text != item.marker {
					t.Fatalf("want a line that starts with the marker %s:\n%s", item.marker, textOf(lines))
				}
				wantPt(t, "marker "+item.marker, lines[0].from()-pageLeft, item.markerX)
				text := []pdfLine{lines[0][1:]}
				lines = lines[1:]
				if item.kind == "none" {
					if len(text[0]) != 0 {
						t.Errorf("%q is on the line of the marker %s", text[0].text(), item.marker)
					}
					continue
				}
				for item.kind == "long" && len(lines) > 0 && !isMarker(lines[0][0].text) {
					text = append(text, lines[0])
					lines = lines[1:]
				}
				if item.kind == "long" && len(text) < 2 {
					t.Fatalf("the text of %s has one line, the test needs 2", item.marker)
				}
				textX := pageLeft + item.markerX + width
				for i, l := range text {
					name := fmt.Sprintf("%s (%s), line %d", item.marker, item.kind, i+1)
					last := i == len(text)-1
					switch align {
					case "left", "justify":
						wantPt(t, "start of "+name, l.from(), textX)
						if align == "justify" && !last {
							wantPt(t, "end of "+name, l.to(), pageRight)
						}
					case "center":
						wantPt(t, "middle of "+name, (l.from()+l.to())/2, (textX+pageRight)/2)
					case "right":
						wantPt(t, "end of "+name, l.to(), pageRight)
					}
					if align != "justify" && last && math.Abs(l.to()-l.from()-(pageRight-textX)) < 10 {
						t.Errorf("%s fills the line, so the test does not show the alignment", name)
					}
				}
			}
			if len(lines) != 0 {
				t.Errorf("there is more on the page:\n%s", textOf(lines))
			}
		})
	}
}

func isMarker(s string) bool { return s == "○" || strings.HasSuffix(s, ")") }
