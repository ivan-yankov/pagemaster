package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
)

// Tests for task 043: positions of errors on the merged styles (doc 04,
// "Positions of merged-style errors", D-39). A layer is identified by the
// file it was loaded from, so the tests go through LoadStyles and Resolve.

// loadPositionLayer loads a styles fixture under testdata/config/positions.
// A file that does not exist gives an empty layer.
func loadPositionLayer(t *testing.T, path string) Layer {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		return Layer{}
	}
	s, err := LoadStyles(path)
	if err != nil {
		t.Fatalf("LoadStyles(%s): %v", path, err)
	}
	return Layer{Styles: s}
}

// wantAt fails unless e is at file:line:col with the given code.
func wantAt(t *testing.T, e *Error, file string, line, col int, code string) {
	t.Helper()
	if e.File != file || e.Line != line || e.Col != col || e.Code != code {
		t.Errorf("error at %s:%d:%d %s, want %s:%d:%d %s\n  %v",
			e.File, e.Line, e.Col, e.Code, file, line, col, code, e)
	}
}

// Acceptance: "a test with a project style x: {based_on: nope}" reports the
// project styles.yml and the line:col of the declaring key.
func TestUnknownParentPosition(t *testing.T) {
	path := fixture("positions", "declared", "parent.yml")
	_, err := Resolve(Layer{}, loadPositionLayer(t, path))
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
	}
	wantAt(t, list[0], path, 2, 7, CodeParent)
}

// declaredCases are files with one offending key each. The same file is used
// as the project layer and as the template layer. The negative value is found
// by the loader and reported at the value, the others at the key.
var declaredCases = []struct {
	file      string
	code      string
	line, col int
}{
	{"parent.yml", CodeParent, 2, 7},
	{"box.yml", CodeBox, 4, 5},
	{"valign.yml", CodeValign, 4, 5},
	{"unit.yml", CodeUnit, 4, 13},
	{"negative.yml", CodeNegative, 4, 28},
}

// Acceptance: "For each of E-CFG-PARENT, E-CFG-BOX, E-CFG-VALIGN, E-CFG-UNIT
// and E-CFG-NEGATIVE, an offending key declared in the project layer reports
// the project file and its line:col", and the same for a template. The path
// `pgm check` prints for each layer is tested in internal/cli
// (TestCheckMergedStyleLayers).
func TestMergedStyleErrorLayer(t *testing.T) {
	other := loadPositionLayer(t, fixture("flatten", "override-builtin.yml"))
	for _, tc := range declaredCases {
		path := fixture("positions", "declared", tc.file)
		for _, layer := range []string{"project", "template"} {
			t.Run(tc.code+"/"+layer, func(t *testing.T) {
				s, err := LoadStyles(path)
				if err == nil {
					if layer == "project" {
						_, err = Resolve(other, Layer{Styles: s})
					} else {
						_, err = Resolve(Layer{Styles: s}, other)
					}
				}
				list := errorList(t, err)
				if len(list) != 1 {
					t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
				}
				wantAt(t, list[0], path, tc.line, tc.col, tc.code)
			})
		}
	}
}

// posWant is one expected error: the layer that declares the reported key,
// its position, the code, and text the message must contain (the style).
type posWant struct {
	layer     string // "template" or "project"
	line, col int
	code      string
	text      string
}

// positionCases are directories under testdata/config/positions with a
// template.yml, a project.yml or both, merged over the base template.
var positionCases = []struct {
	dir  string
	want []posWant
}{
	// The project touches x but does not repeat based_on.
	{"parent-inherited", []posWant{
		{"template", 2, 7, CodeParent, `"x"`},
	}},
	// Both layers declare the key: the highest one is reported.
	{"parent-overridden", []posWant{
		{"project", 4, 5, CodeParent, `"x"`},
	}},
	// Null counts as not set, so the template key declares it.
	{"parent-null", []posWant{
		{"template", 2, 7, CodeParent, `"x"`},
	}},
	// One error per layer.
	{"parent-both-layers", []posWant{
		{"template", 2, 7, CodeParent, `"x"`},
		{"project", 2, 7, CodeParent, `"y"`},
	}},
	// Columns count characters, not bytes (doc 01).
	{"parent-non-ascii-name", []posWant{
		{"project", 2, 13, CodeParent, `"бележка"`},
	}},
	{"body-based-on", []posWant{
		{"project", 4, 5, CodeParent, `"body"`},
	}},
	{"body-based-on-template", []posWant{
		{"template", 3, 5, CodeParent, `"body"`},
	}},
	// The style name key.
	{"no-based-on", []posWant{
		{"project", 3, 3, CodeParent, `"x"`},
	}},
	{"no-based-on-template", []posWant{
		{"template", 2, 3, CodeParent, `"x"`},
	}},
	// The highest layer that declares the style.
	{"no-based-on-both-layers", []posWant{
		{"project", 3, 3, CodeParent, `"x"`},
	}},
	// In base, footer is based on header.
	{"cycle-with-base", []posWant{
		{"project", 2, 12, CodeParent, `header`},
	}},
	// The project closes the cycle; alpha is alphabetically first but in the template.
	{"cycle-highest-layer", []posWant{
		{"project", 2, 10, CodeParent, `beta`},
	}},
	// Same layer: alphabetically first name, not file order.
	{"cycle-tie", []posWant{
		{"project", 3, 11, CodeParent, `alpha`},
	}},
	// Style aaa leads into the cycle but is not a member.
	{"cycle-tail", []posWant{
		{"project", 4, 9, CodeParent, `mid`},
	}},
	// One error per cycle.
	{"cycle-two", []posWant{
		{"template", 2, 7, CodeParent, `b`},
		{"project", 2, 7, CodeParent, `c`},
	}},
	// The project touches font but not size.
	{"em-inherited", []posWant{
		{"template", 3, 13, CodeUnit, `"h1"`},
	}},
	{"em-overridden", []posWant{
		{"project", 4, 13, CodeUnit, `"h1"`},
	}},
	{"em-both-layers", []posWant{
		{"template", 3, 13, CodeUnit, `"h2"`},
		{"project", 3, 13, CodeUnit, `"h3"`},
	}},
	// Same layer: border before padding, not file order.
	{"box-border-and-padding", []posWant{
		{"project", 5, 5, CodeBox, `"p"`},
	}},
	// The padding key is in the higher layer.
	{"box-padding-higher", []posWant{
		{"project", 3, 5, CodeBox, `"p"`},
	}},
	// The project touches p but not padding.
	{"box-inherited", []posWant{
		{"template", 2, 23, CodeBox, `"p"`},
	}},
	{"valign-inherited", []posWant{
		{"template", 2, 23, CodeValign, `"p"`},
	}},
	// Base declares border, padding and valign; the project kind causes both errors.
	{"code-paragraph", []posWant{
		{"project", 2, 10, CodeBox, `"code"`},
		{"project", 2, 10, CodeValign, `"code"`},
	}},
	// The project moves the style from code to a paragraph style.
	{"reparented", []posWant{
		{"project", 4, 5, CodeBox, `"note"`},
		{"project", 4, 5, CodeValign, `"note"`},
	}},
	// The kind comes from an ancestor changed in the project.
	{"ancestor-kind", []posWant{
		{"project", 2, 11, CodeBox, `"inner"`},
		{"project", 2, 11, CodeValign, `"inner"`},
	}},
	// The style declares its own kind, so its based_on does not count.
	{"own-kind-hides-based-on", []posWant{
		{"template", 2, 43, CodeBox, `"note"`},
	}},
	// Style mid declares kind, so mid.based_on does not count.
	{"walk-stops-at-kind", []posWant{
		{"template", 3, 25, CodeBox, `"leaf"`},
	}},
	// Same layer: the based_on of the style itself is nearer than the kind of its parent.
	{"misuse-tie-nearest", []posWant{
		{"project", 3, 7, CodeBox, `"z"`},
	}},
	// The own kind key.
	{"incomplete-kind", []posWant{
		{"project", 4, 5, CodeBox, `"note"`},
	}},
	{"incomplete-kind-template", []posWant{
		{"template", 2, 26, CodeBox, `"note"`},
	}},
	// Style child has no kind of its own: its style name key.
	{"incomplete-no-kind", []posWant{
		{"project", 2, 11, CodeBox, `"frame"`},
		{"project", 3, 3, CodeBox, `"child"`},
	}},
	// The kind key is in the template, the project based_on causes the error.
	{"incomplete-reparented", []posWant{
		{"project", 2, 10, CodeBox, `"note"`},
	}},
	// One project key makes seven styles incomplete.
	{"incomplete-heading", []posWant{
		{"project", 2, 8, CodeBox, `"h1"`},
		{"project", 2, 8, CodeBox, `"h2"`},
		{"project", 2, 8, CodeBox, `"h3"`},
		{"project", 2, 8, CodeBox, `"h4"`},
		{"project", 2, 8, CodeBox, `"h5"`},
		{"project", 2, 8, CodeBox, `"h6"`},
		{"project", 2, 8, CodeBox, `"toc_title"`},
	}},
	// Style h2 is also declared in the project, so h1.kind is not in a higher layer than its name key.
	{"incomplete-heading-named", []posWant{
		{"project", 2, 8, CodeBox, `"h1"`},
		{"project", 2, 8, CodeBox, `"h3"`},
		{"project", 2, 8, CodeBox, `"h4"`},
		{"project", 2, 8, CodeBox, `"h5"`},
		{"project", 2, 8, CodeBox, `"h6"`},
		{"project", 2, 8, CodeBox, `"toc_title"`},
		{"project", 3, 3, CodeBox, `"h2"`},
	}},
	// Same style and layer: kind before based_on, not file order.
	{"incomplete-tie-kind", []posWant{
		{"project", 2, 25, CodeBox, `"mid"`},
		{"project", 2, 25, CodeBox, `"leaf"`},
	}},
	// Same layer: the nearest style first, even if a farther one sets kind.
	{"incomplete-tie-nearest", []posWant{
		{"project", 2, 9, CodeBox, `"top"`},
		{"project", 3, 3, CodeBox, `"mid"`},
		{"project", 3, 9, CodeBox, `"leaf"`},
	}},
	// A null style entry is the same as {}: its name key declares the style (doc 04, "Files").
	{"null-style", []posWant{
		{"project", 2, 3, CodeParent, `"x"`},
	}},
	{"null-style-no-based-on", []posWant{
		{"project", 2, 3, CodeParent, `"x"`},
	}},
	// The null entry sets no properties, so the template key stays the declaring one.
	{"null-style-parent", []posWant{
		{"template", 2, 7, CodeParent, `"x"`},
	}},
	// The name key of h2 is in a higher layer than h1.kind.
	{"null-style-incomplete-heading", []posWant{
		{"template", 2, 8, CodeBox, `"h1"`},
		{"project", 2, 3, CodeBox, `"h2"`},
		{"template", 2, 8, CodeBox, `"h3"`},
		{"template", 2, 8, CodeBox, `"h4"`},
		{"template", 2, 8, CodeBox, `"h5"`},
		{"template", 2, 8, CodeBox, `"h6"`},
		{"template", 2, 8, CodeBox, `"toc_title"`},
	}},
}

// TestMergedStylePositions covers the position rules of doc 04 (INV-STY-1,
// INV-STY-3, INV-STY-8, INV-STY-9), including the acceptance items "an error
// caused by a key the project inherits from a template is reported at the
// template key" and "no merged-style error with a declaring key uses the bare
// styles.yml file". The errors of a case must be exactly those in want.
func TestMergedStylePositions(t *testing.T) {
	for _, tc := range positionCases {
		t.Run(tc.dir, func(t *testing.T) {
			file := func(layer string) string { return fixture("positions", tc.dir, layer+".yml") }
			template, project := loadPositionLayer(t, file("template")), loadPositionLayer(t, file("project"))
			if template.Styles == nil && project.Styles == nil {
				t.Fatalf("no fixture in %s", tc.dir)
			}
			_, err := Resolve(template, project)
			list := errorList(t, err)
			if len(list) != len(tc.want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(tc.want), err)
			}
			// Errors are matched by code and style; their order is free here.
			used := map[*Error]bool{}
			for _, w := range tc.want {
				var found *Error
				for _, e := range list {
					if !used[e] && e.Code == w.code && strings.Contains(e.Message, w.text) {
						found = e
						break
					}
				}
				if found == nil {
					t.Errorf("no %s error naming %s:\n%v", w.code, w.text, err)
					continue
				}
				used[found] = true
				wantAt(t, found, file(w.layer), w.line, w.col, w.code)
			}
			// INV-CLI-2: same layers, same errors in the same order.
			for i := 0; i < 10; i++ {
				if _, again := Resolve(template, project); again == nil || again.Error() != err.Error() {
					t.Fatalf("run %d differs\nfirst:\n%v\nnow:\n%v", i+2, err, again)
				}
			}
		})
	}
}

// A null style entry in the project keeps the properties of the template
// (doc 04, "Files").
func TestNullStyleKeepsLowerLayer(t *testing.T) {
	template := loadPositionLayer(t, fixture("positions", "null-style-valid", "template.yml"))
	project := loadPositionLayer(t, fixture("positions", "null-style-valid", "project.yml"))
	if template.Styles == nil || project.Styles == nil {
		t.Fatal("fixture missing")
	}
	r, err := Resolve(template, project)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	x := r.Styles["x"]
	if x == nil || x.Italic == nil || !*x.Italic {
		t.Errorf("style x = %+v, want italic: true from the template", x)
	}
}

// Acceptance: "No merged-style error with a declaring key uses the bare
// styles.yml file without a position". Every invalid fixture of the
// flattening tests is checked in both layers.
func TestMergedStyleErrorsHavePositions(t *testing.T) {
	files, err := filepath.Glob(fixture("flatten", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	checked := 0
	for _, path := range files {
		s, err := LoadStyles(path)
		if err != nil {
			continue // units-layout.yml is not a styles file
		}
		for _, layers := range [][2]Layer{{{}, {Styles: s}}, {{Styles: s}, {}}} {
			_, err := Resolve(layers[0], layers[1])
			if err == nil {
				continue
			}
			for _, e := range errorList(t, err) {
				checked++
				if e.File != path || e.Line <= 0 || e.Col <= 0 {
					t.Errorf("%s: error without the position of its key: %v", filepath.Base(path), e)
				}
			}
		}
	}
	if checked == 0 {
		t.Error("no fixture gave an error")
	}
}

// Acceptance: "A merged style set without body is the only exception": the
// file is styles.yml, without a position (doc 04). Resolve cannot produce it,
// see missingBodyCase.
func TestMissingBodyHasNoPosition(t *testing.T) {
	_, err := flattenStyles(map[string]*Style{})
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
	}
	wantAt(t, list[0], "styles.yml", 0, 0, CodeParent)
}

// A negative value found after the merge is reported at the property key
// (doc 04). The loader rejects negative values in files, so the values are
// changed after loading.
func TestMergedNegativePosition(t *testing.T) {
	path := fixture("positions", "negative-merged.yml")
	for _, tc := range []struct {
		key       string
		field     func(*Style) *Length
		line, col int
	}{
		{"line_gap", func(s *Style) *Length { return s.LineGap }, 4, 5},
		{"spacing.after_same", func(s *Style) *Length { return s.Spacing.AfterSame }, 5, 34},
	} {
		t.Run(tc.key, func(t *testing.T) {
			layer := loadPositionLayer(t, path)
			tc.field(layer.Styles.Styles["x"]).Value = -2
			_, err := Resolve(Layer{}, layer)
			list := errorList(t, err)
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
			}
			wantAt(t, list[0], path, tc.line, tc.col, CodeNegative)
		})
	}
}

// Keys of an embedded template are reported under "(built-in)/" (doc 09,
// Error format). The base template is valid, so a key is broken after loading.
func TestEmbeddedTemplatePath(t *testing.T) {
	const asset = "templates/base/styles.yml"
	data, err := fs.ReadFile(assets.FS, asset)
	if err != nil {
		t.Fatal(err)
	}
	before, _, ok := strings.Cut(string(data), "\n  h1:\n    based_on: body\n")
	if !ok {
		t.Fatal("base styles.yml: h1 does not start with based_on; adapt this test")
	}
	line := strings.Count(before, "\n") + 3

	base, err := Base()
	if err != nil {
		t.Fatalf("Base: %v", err)
	}
	base.Styles.Styles["h1"].BasedOn = ptr("nope")
	_, err = Resolve(Layer{Styles: base.Styles}, Layer{})
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
	}
	wantAt(t, list[0], "(built-in)/"+asset, line, 5, CodeParent)
}
