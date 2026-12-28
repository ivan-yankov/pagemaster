package resolve

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 058: the upper limit of n of a .columns div (D-64; doc 03, Classes and keys;
// doc 06, INV-PAGE-7). Each column must be at least 5em of body wide, with gaps of 1.5em: 6
// columns fit on a4, 4 on a5, 3 in a column of a4 with two columns.

// limitLayouts has page layouts for a document in a4 with one column.
const limitLayouts = `layout:
  page_layouts:
    small: { page: a5 }
    two: { columns: 2 }
    smalltwo: { page: a5, columns: 2 }
`

// limitTwo is limitLayouts for a document with two columns.
var limitTwo = strings.Replace(limitLayouts, "layout:\n", "layout:\n  columns: 2\n", 1)

// columnsDiv is a .columns div around content, which ends with a line end.
func columnsDiv(n any, content string) string {
	return fmt.Sprintf("::: {.columns n=%v}\n%s:::\n", n, content)
}

// limitPlace is a place of a .columns div. src has %s for the number of columns; the largest
// allowed one is max. pos is the line:col of its fence. errs are other errors, before it.
type limitPlace struct {
	name, layout, styles, src string
	max                       int
	pos                       string
	errs                      []string
}

// runLimits checks every place with the largest number of columns and with one more.
func runLimits(t *testing.T, places []limitPlace) {
	t.Helper()
	var tests []contextCase
	for _, p := range places {
		if !strings.Contains(p.pos, " ") {
			p.pos = at("m.md:"+p.pos, codeDivKey)
		}
		for n, want := range map[int][]string{p.max: p.errs, p.max + 1: append(slices.Clone(p.errs), p.pos)} {
			if n < 2 {
				continue // not a valid n
			}
			tests = append(tests, contextCase{name: fmt.Sprintf("%s, n=%d", p.name, n), layout: p.layout, styles: p.styles,
				src: strings.ReplaceAll(p.src, "%s", strconv.Itoa(n)), want: want})
		}
	}
	runContext(t, tests)
}

const limitDiv = "::: {.columns n=%s}\nx\n:::\n"

// TestINV_PAGE_7_DivLimit covers the limit of INV-PAGE-7 for .columns divs: it follows the page
// width, the margins and the body font size.
func TestINV_PAGE_7_DivLimit(t *testing.T) {
	body := func(size string) string { return "styles: { body: { font: { size: " + size + " } } }\n" }
	runLimits(t, []limitPlace{
		{name: "base", src: limitDiv, max: 6, pos: "1:1"},
		{name: "a5", layout: "page: a5\n", src: limitDiv, max: 4, pos: "1:1"},
		{name: "margins", layout: "page: a5\nmargins: { left: 10mm, right: 10mm }\n", src: limitDiv, max: 5, pos: "1:1"},
		{name: "smaller body", styles: body("10pt"), src: limitDiv, max: 7, pos: "1:1"},
		{name: "larger body", styles: body("20pt"), src: limitDiv, max: 3, pos: "1:1"},
		{name: "em margins", layout: "margins: { left: 8em, right: 8em }\n", styles: body("20pt"), src: limitDiv, max: 2, pos: "1:1"},
		// Two columns and a gap are 11.5em, 126.5pt.
		{name: "exactly two", layout: "page: { width: 126.5pt }\nmargins: { left: 0pt, right: 0pt }\n", src: limitDiv, max: 2, pos: "1:1"},
		{name: "two, inside the tolerance", layout: "page: { width: 126.4995pt }\nmargins: { left: 0pt, right: 0pt }\n", src: limitDiv, max: 2, pos: "1:1"},
		{name: "not quite two", layout: "page: { width: 126.49pt }\nmargins: { left: 0pt, right: 0pt }\n", src: limitDiv, max: 1, pos: "1:1"},
		{name: "exactly two in em", layout: "page: { width: 15.5em }\nmargins: { left: 2em, right: 2em }\n", styles: body("9.7pt"), src: limitDiv, max: 2, pos: "1:1"},
		{name: "font size of another div", styles: testStyles + "  large: { based_on: body, font: { size: 30pt } }\n", src: "::: {.large}\n" + limitDiv + ":::\n", max: 6, pos: "2:1"},
	})
}

// TestINV_PAGE_1_DivLimit covers the side of INV-PAGE-1 that the limit needs: the width is that
// of the active layout, across content files, and only a {layout} at the top level changes it.
func TestINV_PAGE_1_DivLimit(t *testing.T) {
	runLimits(t, []limitPlace{
		{name: "document with other layouts", layout: limitLayouts, src: limitDiv, max: 6, pos: "1:1"},
		{name: "before the layout", layout: limitLayouts, src: limitDiv + "\n{layout small}\n", max: 6, pos: "1:1"},
		{name: "after a layout", layout: limitLayouts, src: "{layout small}\n\n" + limitDiv, max: 4, pos: "3:1"},
		{name: "after default", layout: limitLayouts, src: "{layout small}\n\n{layout default}\n\n" + limitDiv, max: 6, pos: "5:1"},
		{name: "after pagebreak", layout: limitLayouts, src: "{layout small}\n\n{pagebreak}\n\n" + limitDiv, max: 4, pos: "5:1"},
		{name: "a layout in a container has no effect", layout: limitLayouts, src: "> {layout small}\n\n" + limitDiv, max: 6, pos: "3:1", errs: []string{"m.md:1:3"}},

		// The width of one column of the layout.
		{name: "document with two columns", layout: limitTwo, src: limitDiv, max: 3, pos: "1:1"},
		{name: "layout with two columns", layout: limitLayouts, src: "{layout two}\n\n" + limitDiv, max: 3, pos: "3:1"},
		{name: "default with two columns", layout: limitTwo, src: "{layout small}\n\n{layout default}\n\n" + limitDiv, max: 3, pos: "5:1"},
		// 130.65pt: one column of a5.
		{name: "a5 with two columns", layout: limitLayouts, src: "{layout smalltwo}\n\n" + limitDiv, max: 2, pos: "3:1"},
	})
	runContext(t, []contextCase{
		{name: "carried to the next file, too many", layout: limitLayouts, src: "{layout small}\n", next: columnsDiv(5, "x\n"), want: []string{at("n.md:1:1", codeDivKey)}},
		{name: "carried to the next file", layout: limitLayouts, src: "{layout small}\n", next: columnsDiv(4, "x\n")},
		{name: "each div is reported", layout: limitLayouts, src: columnsDiv(7, "x\n") + "\n{layout small}\n\n" + columnsDiv(5, "x\n") + "\n" + columnsDiv(4, "x\n"),
			want: []string{at("m.md:1:1", codeDivKey), at("m.md:7:1", codeDivKey)}},
	})
}

// Acceptance: the width inside containers. Only an outer .columns div makes it smaller; a title
// page has the full text width, also when it has an error of its own.
func TestColumnsLimitInContainers(t *testing.T) {
	indented := "  ::: {.columns n=%s}\n  x\n  :::\n"
	title := "::: {.titlepage}\n" + limitDiv + ":::\n"
	runLimits(t, []limitPlace{
		{name: "columns", src: columnsDiv(2, limitDiv), max: 3, pos: "2:1"},
		{name: "columns, a5", layout: "page: a5\n", src: columnsDiv(2, limitDiv), max: 2, pos: "2:1"},
		{name: "columns at their limit", src: columnsDiv(6, limitDiv), max: 1, pos: "2:1"},
		{name: "two levels of columns", src: columnsDiv(2, columnsDiv(2, limitDiv)), max: 1, pos: "3:1"},
		{name: "columns, page columns", layout: limitTwo, src: columnsDiv(2, limitDiv), max: 1, pos: "2:1"},
		{name: "after columns", src: columnsDiv(2, "x\n") + "\n" + limitDiv, max: 6, pos: "5:1"},
		{name: "after nested columns", src: columnsDiv(2, columnsDiv(2, "x\n")+"\n"+limitDiv), max: 3, pos: "6:1"},
		{name: "a div between two columns", src: columnsDiv(2, "::: {.note}\n"+limitDiv+":::\n"), max: 3, pos: "3:1"},

		// Offsets, borders and padding are not subtracted.
		{name: "list item", src: "- a\n\n" + indented, max: 6, pos: "3:3"},
		{name: "list item in columns", src: columnsDiv(2, "- a\n\n"+indented), max: 3, pos: "4:3"},
		{name: "blockquote", src: "> ::: {.columns n=%s}\n> x\n> :::\n", max: 6, pos: "1:3"},
		{name: "paragraph div", src: "::: {.note}\n" + limitDiv + ":::\n", max: 6, pos: "2:1"},
		{name: "box", src: "::: {.frame}\n" + limitDiv + ":::\n", max: 6, pos: "2:1",
			styles: "styles: { frame: { based_on: code, padding: 60mm, border: { width: 10mm } } }\n"},

		{name: "title page", src: title, max: 6, pos: "2:1"},
		{name: "title page, page columns", layout: limitTwo, src: title, max: 6, pos: "2:1"},
		{name: "title page, layout with columns", layout: limitLayouts, src: "{layout smalltwo}\n\n" + title, max: 4, pos: "4:1"},
		{name: "columns in a title page, page columns", layout: limitTwo, src: "::: {.titlepage}\n" + columnsDiv(2, limitDiv) + ":::\n", max: 3, pos: "3:1"},
		{name: "after a title page, page columns", layout: limitTwo, src: "::: {.titlepage}\nx\n:::\n\n" + limitDiv, max: 3, pos: "5:1"},

		// A title page with a wrong key or in a wrong place. The page has two columns, so that
		// the column width would allow 3.
		{name: "title page with a key", layout: limitTwo, src: "::: {.titlepage n=2}\n" + limitDiv + ":::\n", max: 6, pos: "2:1",
			errs: []string{at("m.md:1:1", codeDivKey)}},
		{name: "title page in a list item", layout: limitTwo, src: "- a\n\n  ::: {.titlepage}\n" + indented + "  :::\n", max: 6, pos: "4:3",
			errs: []string{at("m.md:3:3", codeDivClass)}},
		{name: "title page in columns", layout: limitTwo, src: columnsDiv(2, title), max: 6, pos: "3:1",
			errs: []string{at("m.md:2:1", codeDivClass)}},
		{name: "title page with a key in columns", layout: limitTwo, src: columnsDiv(2, "::: {.titlepage n=2}\n"+limitDiv+":::\n"), max: 6, pos: "3:1",
			errs: []string{at("m.md:2:1", codeDivClass), at("m.md:2:1", codeDivKey)}},
	})
}

// Acceptance: when the active layout is unknown, n is not checked against the width. The other
// rules for n hold.
func TestColumnsLimitUnknownLayout(t *testing.T) {
	const unknown = "{layout nosuch}\n\n"
	layoutErr := "m.md:1:1"
	runContext(t, []contextCase{
		{name: "not checked", layout: limitLayouts, src: unknown + columnsDiv(7, "x\n") + "\n- a\n\n  ::: {.columns n=100000000}\n  x\n  :::\n",
			next: columnsDiv(7, "x\n"), want: []string{layoutErr}},
		{name: "nested", layout: limitLayouts, src: unknown + columnsDiv(2, columnsDiv(7, "x\n")), want: []string{layoutErr}},
		{name: "title page", layout: limitTwo, src: unknown + "::: {.titlepage}\n" + columnsDiv(7, "x\n") + ":::\n", want: []string{layoutErr}},
		{name: "title page with a key", layout: limitTwo, src: unknown + "::: {.titlepage n=2}\n" + columnsDiv(7, "x\n") + ":::\n",
			want: []string{layoutErr, at("m.md:3:1", codeDivKey)}},
		{name: "largest 64-bit integer", layout: limitLayouts, src: unknown + columnsDiv("9223372036854775807", "x\n"), want: []string{layoutErr}},
		{name: "until a valid layout", layout: limitLayouts, src: unknown + "{layout small}\n\n" + columnsDiv(5, "x\n"),
			want: []string{layoutErr, at("m.md:5:1", codeDivKey)}},
		{name: "until default", src: unknown, next: "{layout default}\n\n" + columnsDiv(7, "x\n"), want: []string{layoutErr, at("n.md:3:1", codeDivKey)}},
		{name: "a layout in a container does not end it", layout: limitLayouts, src: unknown + "> {layout small}\n\n" + columnsDiv(7, "x\n"),
			want: []string{layoutErr, "m.md:3:3"}},
		{name: "one column", src: unknown + columnsDiv(1, "x\n"), want: []string{layoutErr, at("m.md:3:1", codeDivKey)}},
		{name: "beyond 64 bits", src: unknown + columnsDiv("9223372036854775808", "x\n"),
			want: []string{layoutErr, at("m.md:3:1", codeDivKey)}, text: []string{"", "too large"}},
	})
	// md reports the arguments, see TestColbreakAfterUnknownLayout.
	for _, d := range []string{"{layout}", "{layout small two}", "{layout .small}"} {
		t.Run("invalid arguments "+d, func(t *testing.T) {
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, limitLayouts, ""))
			for _, e := range checkWithSourceErrors(t, cfg, d+"\n\n"+columnsDiv(7, "x\n"), at("m.md:1:1", codeDirective)) {
				if e.Line == 3 {
					t.Errorf("unexpected error at the div: %v", e)
				}
			}
		})
	}
}

// Acceptance: inside an outer div with the class columns and an error of its own the limit is not
// checked. Other faulty outer divs change nothing.
func TestColumnsLimitInFaultyDiv(t *testing.T) {
	var tests []contextCase
	for attrs, code := range map[string]string{
		"{.columns}": codeDivKey, "{.columns n=1}": codeDivKey, "{.columns n=x}": codeDivKey, "{.columns n=2 n=3}": codeDivKey,
		"{.columns n=2 k=v}": codeDivKey, "{.columns n=7}": codeDivKey, "{.columns n=9223372036854775808}": codeDivKey,
		"{.columns .note n=2}": codeDivClass, "{.note .columns n=2}": codeDivClass, "{.columns .columns n=2}": codeDivClass,
	} {
		outer := func(content string) string { return "::: " + attrs + "\n" + content + ":::\n" }
		first := at("m.md:1:1", code)
		tests = append(tests,
			contextCase{name: "not checked in " + attrs, src: outer(columnsDiv(100, "x\n")), want: []string{first}},
			contextCase{name: "deeper in " + attrs, src: outer("::: {.note}\n" + columnsDiv(2, columnsDiv(100, "x\n")) + ":::\n"), want: []string{first}},
			contextCase{name: "title page in " + attrs, layout: limitTwo, src: outer("::: {.titlepage}\n" + columnsDiv(100, "x\n") + ":::\n"),
				want: []string{first, at("m.md:2:1", codeDivClass)}},
			contextCase{name: "another error in " + attrs, src: outer(columnsDiv(1, "x\n")), want: []string{first, at("m.md:2:1", codeDivKey)}},
			contextCase{name: "after " + attrs, src: outer("x\n") + "\n" + columnsDiv(7, "x\n"), want: []string{first, at("m.md:5:1", codeDivKey)}})
	}
	runContext(t, tests)

	var places []limitPlace
	for attrs, code := range map[string]string{
		"{.typo}": codeDivClass, "{.colums n=2}": codeDivClass, "{.note .quote}": codeDivClass, "{k=v}": codeDivClass,
		"{.note n=2}": codeDivKey,
	} {
		src, errs := "::: "+attrs+"\n"+limitDiv+":::\n", []string{at("m.md:1:1", code)}
		places = append(places,
			limitPlace{name: "in " + attrs, src: src, max: 6, pos: "2:1", errs: errs},
			limitPlace{name: "in " + attrs + ", page columns", layout: limitTwo, src: src, max: 3, pos: "2:1", errs: errs},
			limitPlace{name: "in " + attrs + " in columns", src: columnsDiv(2, src), max: 3, pos: "3:1", errs: []string{at("m.md:2:1", code)}})
	}
	runLimits(t, places)
}

// Acceptance: a {colbreak} in a .columns div with too many columns causes no second error. The
// error for keep_together does not depend on the columns.
func TestColbreakInTooManyColumns(t *testing.T) {
	fence := at("m.md:1:1", codeDivKey)
	runContext(t, []contextCase{
		{name: "directly", src: columnsDiv(7, "a\n\n{colbreak}\n\nb\n"), want: []string{fence}},
		{name: "huge", src: columnsDiv("9223372036854775807", "{colbreak}\n"), want: []string{fence}},
		{name: "deeper", src: columnsDiv(7, "::: {.note}\n- a\n\n  {colbreak}\n:::\n"), want: []string{fence}},
		{name: "in columns in it", src: columnsDiv(7, columnsDiv(2, "{colbreak}\n")), want: []string{fence}},
		{name: "after it", src: columnsDiv(7, "x\n") + "\n{colbreak}\n", want: []string{fence, "m.md:5:1"}},
		{name: "keep_together in it", src: columnsDiv(7, "::: {.solid}\n{colbreak}\n:::\n"),
			want: []string{fence, "m.md:3:1"}, text: []string{"", "keep_together"}},
	})
}

// Acceptance: huge numbers give one error, without an overflow and without a delay. An unknown
// key next to n is an error of its own.
func TestColumnsLimitHuge(t *testing.T) {
	start := time.Now()
	fence := []string{at("m.md:1:1", codeDivKey)}
	runContext(t, []contextCase{
		{name: "60", src: columnsDiv(60, "x\n"), want: fence, text: []string{"60"}},
		{name: "100000000", src: columnsDiv(100000000, "x\n"), want: fence, text: []string{"100000000"}},
		{name: "largest 64-bit integer", src: columnsDiv("9223372036854775807", "x\n"), want: fence, text: []string{"9223372036854775807"}},
		{name: "in columns", src: columnsDiv(2, columnsDiv("9223372036854775807", "x\n")), want: []string{at("m.md:2:1", codeDivKey)}},
		{name: "with an unknown key", src: columnsDiv("7 k=v", "x\n"), want: []string{fence[0], fence[0]}},
	})
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

var numberWithUnit = regexp.MustCompile(`\b\d+(?:\.\d+)?(?:pt|mm|cm|in|em)?\b`)

// Acceptance: the message names the number and the width that is divided, and every number of
// columns in the hint removes the error.
func TestColumnsLimitMessage(t *testing.T) {
	for _, tc := range []struct {
		name, layout, src string // %s is the number of columns
		n, max            int
		width             float64 // that is divided, in pt
	}{
		{"document", "", limitDiv, 7, 6, 453.54},
		{"a5", "page: a5\n", limitDiv, 60, 4, 277.8},
		{"page columns", limitTwo, limitDiv, 4, 3, 218.52},
		{"in columns", "", columnsDiv(2, limitDiv), 5, 3, 218.52},
		{"title page", limitTwo, "::: {.titlepage}\n" + limitDiv + ":::\n", 9, 6, 453.54},
		// Not even two columns fit, so no n is right.
		{"no n fits", "page: { width: 100pt }\nmargins: { left: 10pt, right: 10pt }\n", limitDiv, 2, 1, 80},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := yamlConfig(t, config.Layer{}, yamlLayer(t, tc.layout, ""))
			check := func(n int) config.Errors {
				_, _, errs := checkFilesWith(t, cfg, "", file("m.md", strings.ReplaceAll(tc.src, "%s", strconv.Itoa(n))))
				return errs
			}
			errs := check(tc.n)
			if len(errs) != 1 || errs[0].Code != codeDivKey {
				t.Fatalf("got %v, want one %s", errs, codeDivKey)
			}
			wantHints(t, errs)
			msg, hint := errs[0].Message, errs[0].Hint

			named, width := false, false
			for _, s := range numberWithUnit.FindAllString(msg, -1) {
				if l, err := config.ParseLength(s); err == nil {
					perUnit := map[config.Unit]float64{config.UnitPt: 1, config.UnitMM: 72 / 25.4, config.UnitCM: 720 / 25.4, config.UnitIn: 72, config.UnitEm: 11}
					width = width || math.Abs(l.Value*perUnit[l.Unit]-tc.width) < 0.15 // half of 0.1mm
				}
				named = named || s == strconv.Itoa(tc.n)
			}
			if !named || !width {
				t.Errorf("message %q does not name both %d and the width of %gpt", msg, tc.n, tc.width)
			}

			right := 0
			for _, s := range numberWithUnit.FindAllString(hint, -1) {
				n, err := strconv.Atoi(s)
				if err != nil {
					continue
				}
				if left := check(n); len(left) > 0 {
					t.Errorf("hint %q: n=%d does not remove the error: %v", hint, n, left)
				}
				right++
			}
			if right == 0 && tc.max >= 2 {
				t.Errorf("hint %q names no number of columns that fits", hint)
			}
		})
	}
}
