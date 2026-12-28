package config

import (
	"slices"
	"strings"
	"testing"
)

// Tests for task 058: positions, messages and hints of the errors for a text area or a column
// that is too small (doc 04, Positions of page layout errors; doc 06, Page layouts).

// positionCase is a configuration with a mark at every wanted error. The base has a4 (210mm x
// 297mm), margins of 25mm and a body of 11pt, so 5em are about 19.4mm.
type positionCase struct {
	name  string
	files layerFiles

	// For a case with one error, its axis (width, height or columns) and the values that do not
	// fit: the page size and the two margins, or the text width.
	axis    string
	values  []string
	columns int     // number of columns in the message
	entry   string  // the wrong layout, "" for the document's own
	bodyPt  float64 // 0 = 11
}

func runPositions(t *testing.T, tests []positionCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.bodyPt == 0 {
				tc.bodyPt = 11
			}
			list := tc.files.resolve(t)
			for i := 0; i < 5; i++ {
				load, _ := tc.files.write(t)
				_, err := Resolve(load())
				if again, _ := err.(Errors); len(again) != len(list) || len(list) > 0 && !sameTexts(again, list) {
					t.Fatalf("another run gives other errors or another order:\n%v\nfirst:\n%v", again, list)
				}
			}
			if tc.axis == "" {
				return
			}
			msg := list[0].Message
			if tc.axis == "columns" {
				if !slices.Contains(integersIn(msg), tc.columns) {
					t.Errorf("message %q does not name the %d columns", msg, tc.columns)
				}
			}
			for _, v := range tc.values {
				if !names(msg, v, tc.bodyPt) {
					t.Errorf("message %q does not name the value %s", msg, v)
				}
			}
			tc.files.wantHintWorks(t, list[0].Hint, tc.axis, tc.entry, tc.bodyPt)
		})
	}
}

// sameTexts compares messages and hints in order. The files are in another directory.
func sameTexts(a, b Errors) bool {
	return slices.EqualFunc(a, b, func(x, y *Error) bool {
		return x.Message == y.Message && x.Hint == y.Hint && x.Line == y.Line && x.Col == y.Col
	})
}

const (
	tplLayout  = "template/layout"
	tplStyles  = "template/styles"
	projLayout = "project/layout"
	projStyles = "project/styles"
)

// project is a project with a layout.yml only.
func project(src string) layerFiles { return layerFiles{projLayout: src} }

// Acceptance: the position is the key of the highest layer among left, right (top, bottom), the
// page size and font.size of body, then the first one in this order. It is never in the base.
func TestTextAreaPositions(t *testing.T) {
	runPositions(t, []positionCase{
		// One key of the project over the base.
		{name: "width", files: project("page: { §width: 40mm }\n"), axis: "width", values: []string{"40mm", "25mm"}},
		{name: "height", files: project("page: { §height: 60mm }\n"), axis: "height", values: []string{"60mm", "25mm"}},
		{name: "left", files: project("margins:\n  §left: 170mm\n"), axis: "width", values: []string{"210mm", "170mm", "25mm"}},
		{name: "right", files: project("margins:\n  §right: 170mm\n"), axis: "width", values: []string{"210mm", "170mm", "25mm"}},
		{name: "top", files: project("margins: { §top: 260mm }\n"), axis: "height", values: []string{"297mm", "260mm", "25mm"}},
		{name: "bottom", files: project("margins: { §bottom: 260mm }\n"), axis: "height", values: []string{"297mm", "260mm", "25mm"}},
		{name: "one margin is wider than the page", files: project("margins: { §right: 300mm }\n"), axis: "width", values: []string{"210mm", "300mm", "25mm"}},

		// Ties in one file, whatever the order in the file.
		{name: "left before right", files: project("margins: { right: 100mm, §left: 100mm }\n"), axis: "width", values: []string{"210mm", "100mm"}},
		{name: "top before bottom", files: project("margins: { bottom: 140mm, §top: 150mm }\n"), axis: "height", values: []string{"297mm", "140mm", "150mm"}},
		{name: "left before width", files: project("page: { width: 60mm }\nmargins: { §left: 25mm }\n"), axis: "width", values: []string{"60mm", "25mm"}},
		{name: "right before width", files: project("page: { width: 60mm }\nmargins: { §right: 25mm }\n"), axis: "width", values: []string{"60mm", "25mm"}},
		{name: "bottom before height", files: project("page: { height: 60mm }\nmargins: { §bottom: 25mm }\n"), axis: "height", values: []string{"60mm", "25mm"}},
		{name: "margin before a size name", files: project("page: a5\nmargins: { §top: 150mm, bottom: 100mm }\n"), axis: "height", values: []string{"210mm", "150mm", "100mm"}},
		{name: "right before font.size", files: layerFiles{projLayout: "margins: { §right: 25mm }\n", projStyles: "styles: { body: { font: { size: 100pt } } }\n"}},
		{name: "width before font.size", files: layerFiles{projLayout: "page: { §width: 80mm }\n", projStyles: "styles: { body: { font: { size: 20pt } } }\n"},
			axis: "width", values: []string{"80mm", "25mm"}, bodyPt: 20},
		{name: "keys of the other direction do not take part", files: layerFiles{tplLayout: "page: { §width: 40mm }\n", projLayout: "page: { height: 250mm }\nmargins: { top: 10mm, bottom: 10mm }\n"},
			axis: "width", values: []string{"40mm", "25mm"}},

		// The highest layer wins over the order.
		{name: "width over margins of the template", files: layerFiles{tplLayout: "margins: { left: 90mm, right: 90mm }\n", projLayout: "page: { §width: 180mm }\n"},
			axis: "width", values: []string{"180mm", "90mm"}},
		{name: "margin over the width of the template", files: layerFiles{tplLayout: "page: { width: 100mm }\n", projLayout: "margins: { §right: 60mm }\n"},
			axis: "width", values: []string{"100mm", "25mm", "60mm"}},
		{name: "right over left of the template", files: layerFiles{tplLayout: "margins: { left: 100mm }\n", projLayout: "margins: { §right: 100mm }\n"},
			axis: "width", values: []string{"210mm", "100mm"}},
		{name: "height over margins of the template", files: layerFiles{tplLayout: "margins: { top: 100mm, bottom: 100mm }\n", projLayout: "page: { §height: 210mm }\n"},
			axis: "height", values: []string{"210mm", "100mm"}},
		{name: "a value repeated in the project", files: layerFiles{tplLayout: "page: { width: 40mm }\n", projLayout: "margins: { §right: 25mm }\n"},
			axis: "width", values: []string{"40mm", "25mm"}},
		{name: "only the template", files: layerFiles{tplLayout: "page: { §width: 40mm }\n", projLayout: "margins: { top: 10mm }\n"}, axis: "width", values: []string{"40mm", "25mm"}},
		{name: "the template without a project", files: layerFiles{tplLayout: "margins: { §top: 280mm }\n"}, axis: "height", values: []string{"297mm", "280mm", "25mm"}},
		{name: "null in the project declares nothing", files: layerFiles{tplLayout: "page: { §width: 40mm }\n", projLayout: "page: { width: ~ }\nmargins: { left: null, right: ~ }\n"},
			axis: "width", values: []string{"40mm", "25mm"}},
		{name: "the project corrects the template", files: layerFiles{tplLayout: "page: { width: 40mm }\n", projLayout: "page: { width: 80mm }\n"}},

		// A size name: the key is page.
		{name: "name over margins of the template", files: layerFiles{tplLayout: "margins: { left: 70mm, right: 70mm }\n", projLayout: "§page: a5\n"},
			axis: "width", values: []string{"148mm", "70mm"}},
		{name: "name over margins of the template, height", files: layerFiles{tplLayout: "margins: { top: 100mm, bottom: 100mm }\n", projLayout: "§page: a5\n"},
			axis: "height", values: []string{"210mm", "100mm"}},
		{name: "width over a name", files: layerFiles{tplLayout: "page: a5\nmargins: { left: 60mm, right: 60mm }\n", projLayout: "page: { §width: 130mm }\n"},
			axis: "width", values: []string{"130mm", "60mm"}},
		{name: "name over a width", files: layerFiles{tplLayout: "page: { width: 160mm }\nmargins: { left: 70mm, right: 60mm }\n", projLayout: "§page: a5\n"},
			axis: "width", values: []string{"148mm", "70mm", "60mm"}},
		{name: "the height of a name stays below a width", files: layerFiles{
			tplLayout: "§page: a5\n", projLayout: "page: { width: 300mm }\n", tplStyles: "styles: { body: { font: { size: 96pt } } }\n"}},

		// font.size of body.
		{name: "font.size", files: layerFiles{projStyles: "styles:\n  body:\n    font: { §size: 100pt }\n"}, axis: "width", values: []string{"210mm", "25mm"}, bodyPt: 100},
		{name: "font.size over margins of the template", files: layerFiles{tplLayout: "margins: { left: 90mm, right: 90mm }\n", projStyles: "styles: { body: { font: { §size: 20pt } } }\n"},
			axis: "width", values: []string{"210mm", "90mm"}, bodyPt: 20},
		{name: "font.size with em margins", files: layerFiles{tplLayout: "margins: { left: 20em, right: 20em }\n", projStyles: "styles: { body: { font: { §size: 14pt } } }\n"},
			axis: "width", values: []string{"210mm", "20em"}, bodyPt: 14},
		{name: "margin over font.size of the template", files: layerFiles{tplStyles: "styles: { body: { font: { size: 20pt } } }\n", projLayout: "margins: { §left: 160mm }\n"},
			axis: "width", values: []string{"210mm", "160mm", "25mm"}, bodyPt: 20},
		{name: "font.size of another style does not count", files: layerFiles{projStyles: "styles: { h1: { font: { size: 200pt } }, code: { font: { size: 200pt } } }\n"}},

		// Both directions: one error each.
		{name: "both, margins", files: project("margins: { §left: 100mm, right: 100mm, §top: 150mm, bottom: 140mm }\n")},
		{name: "both, page", files: project("page: { §width: 40mm, §height: 40mm }\n")},
		{name: "both, one size name", files: layerFiles{tplLayout: "margins: { left: 70mm, right: 70mm, top: 100mm, bottom: 100mm }\n", projLayout: "§§page: a5\n"}},
		{name: "both, one font.size", files: layerFiles{projStyles: "styles: { body: { font: { §§size: 200pt } } }\n"}},
		{name: "both, different layers", files: layerFiles{tplLayout: "page: { §width: 40mm }\n", projLayout: "margins: { §bottom: 280mm }\n"}},
	})
}

// Acceptance: the keys that take part in an error for the columns are columns, left, right, the
// page width and font.size of body, in this order.
func TestColumnsPositions(t *testing.T) {
	const twenty = "styles: { body: { font: { size: 20pt } } }\n"
	runPositions(t, []positionCase{
		{name: "columns", files: project("layout: { §columns: 7 }\n"), axis: "columns", columns: 7, values: []string{"160mm"}},
		{name: "columns first", files: layerFiles{projLayout: "page: a5\nmargins: { left: 25mm, right: 25mm }\nlayout:\n  §columns: 5\n", projStyles: "styles: { body: { font: { size: 11pt } } }\n"},
			axis: "columns", columns: 5, values: []string{"98mm"}},
		{name: "left before right", files: layerFiles{tplLayout: "layout: { columns: 6 }\n", projLayout: "margins: { right: 35mm, §left: 35mm }\n"},
			axis: "columns", columns: 6, values: []string{"140mm"}},
		{name: "right before width", files: layerFiles{tplLayout: "layout: { columns: 4 }\n", projLayout: "page: { width: 148mm }\nmargins: { §right: 30mm }\n"},
			axis: "columns", columns: 4, values: []string{"93mm"}},
		{name: "width before font.size", files: layerFiles{tplLayout: "layout: { columns: 4 }\n", projLayout: "page: { §width: 140mm }\n", projStyles: "styles: { body: { font: { size: 11pt } } }\n"},
			axis: "columns", columns: 4, values: []string{"90mm"}},
		{name: "size name", files: layerFiles{tplLayout: "layout: { columns: 5 }\n", projLayout: "§page: a5\n"},
			axis: "columns", columns: 5, values: []string{"98mm"}},
		{name: "font.size", files: layerFiles{tplLayout: "layout: { columns: 4 }\n", projStyles: strings.Replace(twenty, "size", "§size", 1)},
			axis: "columns", columns: 4, values: []string{"160mm"}, bodyPt: 20},
		{name: "columns of the template", files: layerFiles{tplLayout: "layout: { §columns: 7 }\n", projLayout: "page: { height: 250mm }\nmargins: { top: 30mm }\n"},
			axis: "columns", columns: 7, values: []string{"160mm"}},

		{name: "a text area that is too narrow hides the columns", files: project("page: { §width: 40mm }\nlayout: { columns: 3 }\n")},
		{name: "a text area that is too low does not", files: project("page: { §height: 40mm }\nlayout: { §columns: 7 }\n")},
	})
}

// Acceptance: filled entries of page_layouts, also unused ones. No {layout} uses an entry here,
// because no document is read.
func TestPageLayoutEntryPositions(t *testing.T) {
	runPositions(t, []positionCase{
		// An entry that sets one kind of value.
		{name: "only page", files: project("layout: { page_layouts: { x: { page: { §width: 40mm } } } }\n"),
			axis: "width", values: []string{"40mm", "25mm"}, entry: "x"},
		{name: "only page, height", files: project("layout: { page_layouts: { x: { page: { §height: 40mm } } } }\n"),
			axis: "height", values: []string{"40mm", "25mm"}, entry: "x"},
		{name: "only page, by name", files: project("margins: { left: 70mm, right: 70mm }\nlayout: { page_layouts: { x: { §page: a5 } } }\n"),
			axis: "width", values: []string{"148mm", "70mm"}, entry: "x"},
		{name: "only margins", files: project("margins: { right: 100mm }\nlayout: { page_layouts: { x: { margins: { §left: 100mm } } } }\n"),
			axis: "width", values: []string{"210mm", "100mm"}, entry: "x"},
		{name: "only columns", files: project("page: a5\nlayout: { page_layouts: { x: { §columns: 5 } } }\n"),
			axis: "columns", columns: 5, values: []string{"98mm"}, entry: "x"},
		{name: "both directions", files: project("layout: { page_layouts: { x: { page: { §width: 40mm, §height: 40mm } } } }\n")},
		{name: "one size name, both directions", files: project("margins: { left: 70mm, right: 70mm, top: 100mm, bottom: 100mm }\nlayout: { page_layouts: { x: { §§page: a5 } } }\n")},
		{name: "two entries", files: project("layout: { page_layouts: { x: { page: { §width: 40mm } }, y: { §columns: 7 } } }\n")},

		// In one layer a key of the entry comes before a key of the document.
		{name: "right of the entry before left of the document", files: project("margins: { left: 100mm }\nlayout: { page_layouts: { x: { margins: { §right: 100mm } } } }\n"),
			axis: "width", values: []string{"210mm", "100mm"}, entry: "x"},
		{name: "width of the entry before left of the document", files: project("margins: { left: 90mm }\nlayout: { page_layouts: { x: { page: { §width: 130mm } } } }\n"),
			axis: "width", values: []string{"130mm", "90mm", "25mm"}, entry: "x"},
		{name: "page of the entry before columns of the document", files: project("layout: { columns: 5, page_layouts: { x: { §page: a5 } } }\n"),
			axis: "columns", columns: 5, values: []string{"98mm"}, entry: "x"},
		{name: "width of the entry before font.size", files: layerFiles{projLayout: "layout: { page_layouts: { x: { page: { §width: 80mm } } } }\n", projStyles: "styles: { body: { font: { size: 20pt } } }\n"},
			axis: "width", values: []string{"80mm", "25mm"}, entry: "x", bodyPt: 20},

		// A higher layer comes before that.
		{name: "margin of the project, entry of the template", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: { width: 100mm } } } }\n", projLayout: "margins: { §left: 60mm }\n"},
			axis: "width", values: []string{"100mm", "60mm", "25mm"}, entry: "x"},
		{name: "width of the project, entry of the template", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { margins: { right: 100mm } } } }\n", projLayout: "page: { §width: 140mm }\n"},
			axis: "width", values: []string{"140mm", "25mm", "100mm"}, entry: "x"},
		{name: "columns of the project, entry of the template", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: a5 } } }\n", projLayout: "layout: { §columns: 5 }\n"},
			axis: "columns", columns: 5, values: []string{"98mm"}, entry: "x"},
		{name: "font.size of the project, entry of the template", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: { width: 80mm } } } }\n", projStyles: "styles: { body: { font: { §size: 20pt } } }\n"},
			axis: "width", values: []string{"80mm", "25mm"}, entry: "x", bodyPt: 20},
		{name: "an entry in two layers", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: { width: 100mm } } } }\n", projLayout: "layout: { page_layouts: { x: { margins: { §right: 60mm } } } }\n"},
			axis: "width", values: []string{"100mm", "60mm", "25mm"}, entry: "x"},
		{name: "an entry of the template alone", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { §columns: 7 } } }\n", projLayout: "layout: { columns: 2 }\n"},
			axis: "columns", columns: 7, values: []string{"160mm"}, entry: "x"},
		{name: "null entry in the project", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: { §width: 40mm } } } }\n", projLayout: "layout:\n  page_layouts:\n    x:\n"},
			axis: "width", values: []string{"40mm", "25mm"}, entry: "x"},
		{name: "null values in the project", files: layerFiles{tplLayout: "layout: { page_layouts: { x: { page: { §width: 40mm } } } }\n", projLayout: "layout: { page_layouts: { x: { columns: ~, page: ~, margins: { left: ~ } } } }\n"},
			axis: "width", values: []string{"40mm", "25mm"}, entry: "x"},

		// An entry does not repeat an error of the document.
		{name: "null entry", files: project("page: { §width: 40mm, §height: 40mm }\nlayout:\n  page_layouts:\n    x:\n")},
		{name: "empty entry", files: project("layout: { §columns: 7, page_layouts: { x: {} } }\n")},
		{name: "entry sets the other direction", files: project("margins: { §left: 100mm, right: 100mm }\nlayout: { page_layouts: { x: { margins: { top: 10mm }, page: { height: 200mm } } } }\n")},
		{name: "entry sets the other direction, columns", files: project("layout: { §columns: 7, page_layouts: { x: { margins: { top: 10mm } } } }\n")},
		{name: "entry sets columns, the document is too narrow", files: project("page: { §width: 40mm }\nlayout: { page_layouts: { x: { columns: 7 } } }\n")},
		{name: "null entry, the document is right", files: project("layout:\n  page_layouts:\n    x:\n")},

		// It has an error of its own when it sets a value of the direction.
		{name: "entry sets one value", files: project("page: { §width: 40mm }\nlayout: { page_layouts: { x: { margins: { §left: 20mm } } } }\n")},
		{name: "entry sets one value, columns", files: project("layout: { §columns: 7, page_layouts: { x: { margins: { §left: 20mm } } } }\n")},
		{name: "entry corrects the document", files: project("page: { §width: 40mm }\nlayout: { page_layouts: { x: { page: { width: 200mm } } } }\n")},
		{name: "entry corrects the columns", files: project("layout: { §columns: 7, page_layouts: { x: { columns: 6 } } }\n")},
	})
}
