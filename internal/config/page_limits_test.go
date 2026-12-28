package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// Tests for task 058: page sizes, margins and numbers of columns that leave no usable text area
// (D-64; doc 06, Page size, Page layouts and INV-PAGE-7). The positions of the errors found
// after the merge are in page_limits_positions_test.go.

// inEntry puts the content of a layout.yml, one key on each line, into the entry x of
// page_layouts. The key columns stands at the top level of an entry.
func inEntry(src string) string {
	return "layout:\n  page_layouts:\n    x:\n      " + strings.ReplaceAll(strings.TrimSuffix(src, "\n"), "\n", "\n      ") + "\n"
}

// Acceptance: a negative page size or margin and a page size of 0 are errors of the loader at the
// value, with every unit, in the document's own layout and in an entry. A margin of 0 is valid.
func TestPageLengthValues(t *testing.T) {
	units := []string{"pt", "mm", "cm", "in", "em"}
	for _, key := range []string{"page.width", "page.height", "margins.top", "margins.bottom", "margins.left", "margins.right"} {
		group, name, _ := strings.Cut(key, ".")
		isSize := group == "page"
		for _, place := range []struct{ key, src string }{
			{key, group + ":\n  " + name + ": " + mark + "%s\n"},
			{"layout.page_layouts.x." + key, inEntry(group + ":\n  " + name + ": " + mark + "%s\n")},
		} {
			load := func(t *testing.T, value string) (*Layout, string, string, error) {
				t.Helper()
				clean, at := cutMarks(fmt.Sprintf(place.src, value))
				path := writeLayout(t, clean)
				l, err := LoadLayout(path)
				return l, path, at[0], err
			}
			bad := func(value, code string) {
				t.Run(place.key+" "+value, func(t *testing.T) {
					_, path, at, err := load(t, value)
					list := errorList(t, err)
					if len(list) != 1 {
						t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
					}
					var line, col int
					fmt.Sscanf(at, "%d:%d", &line, &col)
					wantAt(t, list[0], path, line, col, code)
					wantMentions(t, list[0], place.key, value)

					hint := list[0].Hint
					if hint == "" || strings.Contains(hint, "\n") {
						t.Errorf("hint = %q, want one line", hint)
					}
					for _, l := range lengthsIn(hint, 11) {
						if _, _, _, err := load(t, fmt.Sprintf("%gpt", l.Value)); err != nil {
							t.Errorf("hint %q: the value %gpt is an error too: %v", hint, l.Value, err)
						}
					}
					if isSize && strings.Contains(hint, "use 0") {
						t.Errorf("hint = %q, but 0 is an error for %s", hint, key)
					}
				})
			}
			for _, unit := range units {
				bad("-10"+unit, CodeNegative)
				bad("-0.001"+unit, CodeNegative)
				for _, zero := range []string{"0" + unit, "0.0" + unit} {
					if isSize {
						bad(zero, CodeValue)
						continue
					}
					t.Run(place.key+" "+zero, func(t *testing.T) {
						l, _, _, err := load(t, zero)
						if err != nil {
							t.Fatalf("a margin of 0 is valid: %v", err)
						}
						wantLayoutValues(t, mustResolve(t, Layer{}, Layer{Layout: l}).Layout, map[string]any{place.key: Length{Unit: UnitPt}})
					})
				}
			}
		}
	}

	t.Run("all are reported", func(t *testing.T) {
		clean, at := cutMarks("page: { width: §0mm, height: §-1mm }\nmargins: { left: §-1em, top: 0pt }\n" +
			"layout: { page_layouts: { x: { page: { height: §0in }, margins: { bottom: §-2cm } } } }\n")
		_, err := LoadLayout(writeLayout(t, clean))
		var got []string
		for _, e := range errorList(t, err) {
			got = append(got, fmt.Sprintf("%d:%d", e.Line, e.Col))
		}
		if strings.Join(got, " ") != strings.Join(at, " ") {
			t.Errorf("errors at %v, want %v:\n%v", got, at, err)
		}
	})
}

// limitCase is a page size with its two margins in one direction. page is a length or a size name.
type limitCase struct {
	name            string
	body            string // font.size of body, "" = 11pt of the base
	page, low, high string
	ok              bool
}

// run checks the case in both places. axis is width or height.
func (tc limitCase) run(t *testing.T, axis string) {
	low, high := "left", "right"
	if axis == "height" {
		low, high = "top", "bottom"
	}
	page := tc.page
	if strings.ContainsAny(page[:1], "0123456789") {
		page = "{ " + axis + ": " + page + " }"
	}
	at := mark
	if tc.ok {
		at = ""
	}
	src := fmt.Sprintf("page: %s\nmargins: { %s%s: %s, %s: %s }\n", page, at, low, tc.low, high, tc.high)
	for place, layout := range map[string]string{"document": src, "entry": inEntry(src)} {
		t.Run(fmt.Sprintf("%s, %s, %s", axis, tc.name, place), func(t *testing.T) {
			files := layerFiles{"project/layout": layout}
			if tc.body != "" {
				files["project/styles"] = "styles: { body: { font: { size: " + tc.body + " } } }\n"
			}
			files.resolve(t)
		})
	}
}

// Acceptance: the text area must be at least 5em of body in each direction, with a tolerance of
// 0.001pt. Exactly 5em is valid.
func TestSmallestTextArea(t *testing.T) {
	both := []limitCase{
		{name: "exactly 5em", page: "155pt", low: "50pt", high: "50pt", ok: true},
		{name: "above", page: "155.01pt", low: "50pt", high: "50pt", ok: true},
		{name: "below, inside the tolerance", page: "154.9995pt", low: "50pt", high: "50pt", ok: true},
		{name: "below", page: "154.998pt", low: "50pt", high: "50pt"},
		{name: "no margins", page: "55pt", low: "0pt", high: "0pt", ok: true},
		{name: "no margins, below", page: "54.9pt", low: "0pt", high: "0pt"},
		{name: "no text area", page: "100pt", low: "50pt", high: "50pt"},
		{name: "margins larger than the page", page: "100pt", low: "80pt", high: "80pt"},
		{name: "one margin larger than the page", page: "100pt", low: "0pt", high: "200pt"},

		// 1in + 10mm + 55pt = 155.34646pt.
		{name: "mixed units", page: "155.3464pt", low: "1in", high: "10mm", ok: true},
		{name: "mixed units, below", page: "155.344pt", low: "1in", high: "10mm"},
		{name: "millimetres, rounded", body: "10mm", page: "10cm", low: "25mm", high: "2.5cm", ok: true},
		{name: "millimetres, below", body: "10mm", page: "10cm", low: "25mm", high: "25.01mm"},

		{name: "letter with another body size", body: "20pt", page: "letter", low: "2in", high: "2in", ok: true},
	}
	for _, axis := range []string{"width", "height"} {
		for _, tc := range both {
			tc.run(t, axis)
		}
	}
	// Named sizes: a5 is 419.5276pt x 595.2756pt, letter 612pt x 792pt; 25mm is 70.8661pt.
	for _, tc := range []limitCase{
		{name: "a5", page: "a5", low: "25mm", high: "293.661pt", ok: true},
		{name: "a5, below", page: "a5", low: "25mm", high: "293.664pt"},
		{name: "letter", page: "letter", low: "1in", high: "485pt", ok: true},
		{name: "letter, below", page: "letter", low: "1in", high: "485.002pt"},
	} {
		tc.run(t, "width")
	}
	for _, tc := range []limitCase{
		{name: "a5", page: "a5", low: "25mm", high: "469.409pt", ok: true},
		{name: "a5, below", page: "a5", low: "25mm", high: "469.412pt"},
		{name: "letter", page: "letter", low: "1in", high: "665pt", ok: true},
		{name: "letter, below", page: "letter", low: "1in", high: "665.002pt"},
	} {
		tc.run(t, "height")
	}
}

// testPageLimitLengths covers INV-CFG-3 for the limits of D-64: em in page and margins, and the
// limit itself, follow the font size of body.
func testPageLimitLengths(t *testing.T) {
	for _, axis := range []string{"width", "height"} {
		for _, body := range []string{"11pt", "9.7pt", "4mm"} {
			limitCase{name: "all in em at " + body, body: body, page: "11em", low: "3em", high: "3em", ok: true}.run(t, axis)
			limitCase{name: "all in em, below, at " + body, body: body, page: "10.99em", low: "3em", high: "3em"}.run(t, axis)
		}
		// The text area is 300pt - 20em.
		limitCase{name: "em margins at 11pt", page: "300pt", low: "10em", high: "10em", ok: true}.run(t, axis)
		limitCase{name: "em margins at 12pt", body: "12pt", page: "300pt", low: "10em", high: "10em", ok: true}.run(t, axis)
		limitCase{name: "em margins at 12.1pt", body: "12.1pt", page: "300pt", low: "10em", high: "10em"}.run(t, axis)
	}
}

// TestINV_PAGE_7_Limit covers the smallest column width of INV-PAGE-7: the largest number of
// columns passes and one more is an error, for layout.columns and for columns of an entry. A
// column is at least 5em of body wide, and the gap is 1.5em of body.
func TestINV_PAGE_7_Limit(t *testing.T) {
	for _, tc := range []struct {
		name, layout, body string
		max                int
	}{
		{"base", "", "", 6},
		{"a5", "page: a5\n", "", 4},
		{"letter", "page: letter\n", "", 6},
		{"a3", "page: a3\n", "", 10},
		{"margins", "page: a5\nmargins: { left: 10mm, right: 10mm }\n", "", 5},
		{"margins of 0", "margins: { left: 0mm, right: 0mm }\n", "", 8},
		{"smaller body", "", "10pt", 7},
		{"larger body", "", "20pt", 3},
		{"em margins follow the body", "margins: { left: 8em, right: 8em }\n", "20pt", 2},
		{"one column at the limit", "page: { width: 155pt }\nmargins: { left: 50pt, right: 50pt }\n", "", 1},
		// Two columns and a gap are 11.5em.
		{"exactly two", "page: { width: 126.5pt }\nmargins: { left: 0pt, right: 0pt }\n", "", 2},
		{"two, inside the tolerance", "page: { width: 126.4995pt }\nmargins: { left: 0pt, right: 0pt }\n", "", 2},
		{"not quite two", "page: { width: 126.49pt }\nmargins: { left: 0pt, right: 0pt }\n", "", 1},
		{"exactly two in em", "page: { width: 15.5em }\nmargins: { left: 2em, right: 2em }\n", "9.7pt", 2},
		{"exactly three in mm", "page: { width: 23cm }\nmargins: { left: 25mm, right: 25mm }\n", "10mm", 3},
	} {
		for _, place := range []struct{ name, entry, columns string }{
			{"document", "", "layout: { %scolumns: %d }\n"},
			{"entry", "x", "layout: { page_layouts: { x: { %scolumns: %d } } }\n"},
		} {
			t.Run(tc.name+", "+place.name, func(t *testing.T) {
				files := func(at string, n int) layerFiles {
					f := layerFiles{"project/layout": tc.layout + fmt.Sprintf(place.columns, at, n)}
					if tc.body != "" {
						f["project/styles"] = "styles: { body: { font: { size: " + tc.body + " } } }\n"
					}
					return f
				}
				files("", tc.max).resolve(t)
				f := files(mark, tc.max+1)
				list := f.resolve(t)
				if !slices.Contains(integersIn(list[0].Message), tc.max+1) {
					t.Errorf("message %q does not name the %d columns", list[0].Message, tc.max+1)
				}
				bodyPt := 11.0
				if tc.body != "" {
					size, err := ParseLength(tc.body)
					if err != nil {
						t.Fatal(err)
					}
					bodyPt = toPt(size, 0).Value
				}
				f.wantHintWorks(t, list[0].Hint, "columns", place.entry, bodyPt)
			})
		}
	}
}

// Acceptance: huge numbers of columns give one error, without an overflow and without a delay.
func TestHugeColumns(t *testing.T) {
	for _, n := range []string{"60", "100000000", "9223372036854775807"} {
		for _, src := range []string{"layout: { §columns: " + n + " }\n", "layout: { page_layouts: { x: { §columns: " + n + " } } }\n"} {
			t.Run(src, func(t *testing.T) {
				start := time.Now()
				list := layerFiles{"project/layout": src}.resolve(t)
				if d := time.Since(start); d > time.Second {
					t.Errorf("took %v", d)
				}
				wantMentions(t, list[0], n)
			})
		}
	}
}
