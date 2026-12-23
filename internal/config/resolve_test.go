package config

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// builtinStyleNames is the list from doc 04, "Built-in style names".
var builtinStyleNames = strings.Fields(`body h1 h2 h3 h4 h5 h6 list_item caption
	equation figure table table_header table_cell code quote footnote header
	footer toc_title toc_1 toc_2 toc_3 bibliography titlepage abstract`)

// loadLayer decodes the given fixtures under testdata/config/resolve into one
// merge layer. An empty name leaves that part of the layer nil.
func loadLayer(t *testing.T, pgm, layout, styles string) Layer {
	t.Helper()
	var l Layer
	var err error
	if pgm != "" {
		if l.PGM, err = LoadPGM(fixture("resolve", pgm)); err != nil {
			t.Fatalf("LoadPGM(%s): %v", pgm, err)
		}
	}
	if layout != "" {
		if l.Layout, err = LoadLayout(fixture("resolve", layout)); err != nil {
			t.Fatalf("LoadLayout(%s): %v", layout, err)
		}
	}
	if styles != "" {
		if l.Styles, err = LoadStyles(fixture("resolve", styles)); err != nil {
			t.Fatalf("LoadStyles(%s): %v", styles, err)
		}
	}
	return l
}

// mustResolve calls Resolve and fails the test on error or on a result with
// nil parts.
func mustResolve(t *testing.T, template, project Layer) *Resolved {
	t.Helper()
	r, err := Resolve(template, project)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if r == nil || r.PGM == nil || r.Layout == nil || r.Styles == nil {
		t.Fatalf("Resolve returned an incomplete result: %+v", r)
	}
	return r
}

// styleLeaves returns every leaf property path of s (for example
// "font.size", "spacing.before_same", "bold") mapped to whether it is set.
// Groups (font, spacing, border) are walked field by field; a nil group
// counts as all of its leaves unset. Length and Color are leaf values.
func styleLeaves(s *Style) map[string]bool {
	out := map[string]bool{}
	leafTypes := map[reflect.Type]bool{reflect.TypeOf(Length{}): true, reflect.TypeOf(Color{}): true}
	var walk func(tp reflect.Type, v reflect.Value, prefix string)
	walk = func(tp reflect.Type, v reflect.Value, prefix string) {
		for i := 0; i < tp.NumField(); i++ {
			sf := tp.Field(i)
			if sf.Type.Kind() != reflect.Pointer {
				continue
			}
			path := prefix + strings.Split(sf.Tag.Get("yaml"), ",")[0]
			var f reflect.Value
			if v.IsValid() {
				f = v.Field(i)
			}
			set := f.IsValid() && !f.IsNil()
			if et := sf.Type.Elem(); et.Kind() == reflect.Struct && !leafTypes[et] {
				var ev reflect.Value
				if set {
					ev = f.Elem()
				}
				walk(et, ev, path+".")
				continue
			}
			out[path] = set
		}
	}
	walk(reflect.TypeOf(Style{}), reflect.ValueOf(s).Elem(), "")
	return out
}

// unsetStyleFields returns the sorted dotted paths of the properties of a
// root style that are still nil. Nullable-by-design values are not "unset":
//   - based_on: the root style has no parent (INV-STY-1);
//   - font.background: nil means "no background" (schema.go);
//   - border.*, padding, valign: box properties (doc 04, "Kind-specific
//     properties"), so they are required only when kind is box.
//
// It is meant for body, which is never a table cell style. For any resolved
// style use applicabilityViolations, which also knows the table cell styles.
func unsetStyleFields(s *Style) []string {
	isBox := s.Kind != nil && *s.Kind == "box"
	optional := func(path string) bool {
		switch {
		case path == "based_on", path == "font.background":
			return true
		case path == "padding", path == "valign", strings.HasPrefix(path, "border."):
			return !isBox
		}
		return false
	}
	var out []string
	for path, set := range styleLeaves(s) {
		if !set && !optional(path) {
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

// boxPropertyApplies reports whether the box property at path applies to
// the resolved style name (doc 04, "Kind-specific properties"):
// border.width and padding apply only when the resolved kind is box; valign
// applies to box styles and to the table cell styles table_cell and
// table_header. ok is false when path is not a box property.
func boxPropertyApplies(name string, s *Style, path string) (applies, ok bool) {
	isBox := s.Kind != nil && *s.Kind == "box"
	switch {
	case path == "padding", strings.HasPrefix(path, "border."):
		return isBox, true
	case path == "valign":
		return isBox || name == "table_cell" || name == "table_header", true
	}
	return false, false
}

// applicabilityViolations checks INV-CFG-2 for one resolved style (D-26).
// unset lists the applicable properties that are nil; extra lists the box
// properties that do not apply to the style but are set. based_on and
// font.background are nullable by design and never reported. Both lists are
// sorted.
func applicabilityViolations(name string, s *Style) (unset, extra []string) {
	for path, set := range styleLeaves(s) {
		if path == "based_on" || path == "font.background" {
			continue
		}
		applies, isBoxProp := boxPropertyApplies(name, s, path)
		switch {
		case isBoxProp && !applies && set:
			extra = append(extra, path)
		case (!isBoxProp || applies) && !set:
			unset = append(unset, path)
		}
	}
	sort.Strings(unset)
	sort.Strings(extra)
	return unset, extra
}

// Acceptance 1(a): "body in base styles.yml defines every property".
// Checked on the embedded base template, before any merge.
func TestBaseBodyDefinesEveryProperty(t *testing.T) {
	base, err := Base()
	if err != nil {
		t.Fatalf("Base: %v", err)
	}
	if base.Styles == nil || base.Styles.Styles["body"] == nil {
		t.Fatal("base styles.yml has no body style")
	}
	body := base.Styles.Styles["body"]
	if unset := unsetStyleFields(body); len(unset) > 0 {
		t.Errorf("base body leaves properties unset: %s", strings.Join(unset, ", "))
	}
	if body.BasedOn != nil {
		t.Errorf("base body has based_on = %q; body is the root style", *body.BasedOn)
	}
}

// Acceptance 1(b): "after Resolve (any layer combination) body has no unset
// property". Template and project layers set only some body fields.
func TestResolveBodyComplete(t *testing.T) {
	tests := []struct {
		name              string
		template, project Layer
	}{
		{name: "base only"},
		{
			name:     "base and template",
			template: loadLayer(t, "", "template-layout.yml", "template-styles.yml"),
		},
		{
			name:    "base and project",
			project: loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml"),
		},
		{
			name:     "base, template and project",
			template: loadLayer(t, "template-pgm.yml", "template-layout.yml", "template-styles.yml"),
			project:  loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := mustResolve(t, tc.template, tc.project)
			body := r.Styles["body"]
			if body == nil {
				t.Fatal("body missing after Resolve")
			}
			if unset := unsetStyleFields(body); len(unset) > 0 {
				t.Errorf("body has unset properties after Resolve: %s", strings.Join(unset, ", "))
			}
		})
	}
}

// Acceptance 1(c) of task 007, reworded by D-24: "the merge never fills a
// non-root style from defaults". After mergeLayers a non-root style has
// exactly the properties that some layer sets for it; every other property
// stays nil (only flattening, which runs later inside Resolve, fills them).
// Checked for user styles defined in one layer (note in template, aside in
// project, each with based_on and one property) and for the built-in h1,
// which base, template and project all touch.
func TestMergeDoesNotFillNonRootStyles(t *testing.T) {
	base, err := Base()
	if err != nil {
		t.Fatalf("Base: %v", err)
	}
	template := loadLayer(t, "template-pgm.yml", "template-layout.yml", "template-styles.yml")
	project := loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml")
	r := mergeLayers(base, template, project)

	layerStyle := func(l Layer, name string) *Style {
		if l.Styles == nil {
			return nil
		}
		return l.Styles.Styles[name]
	}
	for _, name := range []string{"note", "aside", "h1", "quote"} {
		t.Run(name, func(t *testing.T) {
			want := map[string]bool{}
			for _, l := range []Layer{base, template, project} {
				if s := layerStyle(l, name); s != nil {
					for path, set := range styleLeaves(s) {
						want[path] = want[path] || set
					}
				}
			}
			got := r.Styles[name]
			if got == nil {
				t.Fatalf("style %q missing after merge", name)
			}
			var filled, lost []string
			for path, set := range styleLeaves(got) {
				switch {
				case set && !want[path]:
					filled = append(filled, path)
				case !set && want[path]:
					lost = append(lost, path)
				}
			}
			sort.Strings(filled)
			sort.Strings(lost)
			if len(filled) > 0 {
				t.Errorf("merge filled properties no layer sets: %s", strings.Join(filled, ", "))
			}
			if len(lost) > 0 {
				t.Errorf("merge dropped properties a layer sets: %s", strings.Join(lost, ", "))
			}
		})
	}

	// Concrete check for the user style from the task: note sets only
	// based_on and italic.
	if n := r.Styles["note"]; n != nil {
		var set []string
		for path, ok := range styleLeaves(n) {
			if ok {
				set = append(set, path)
			}
		}
		sort.Strings(set)
		if want := []string{"based_on", "italic"}; !reflect.DeepEqual(set, want) {
			t.Errorf("note: set properties = %v, want %v", set, want)
		}
	}
}

// Acceptance: "Built-in style names listed in 04-config-and-styles.md all
// exist in base". The base template is read from the embedded assets.
func TestBaseHasBuiltinStyles(t *testing.T) {
	base, err := Base()
	if err != nil {
		t.Fatalf("Base: %v", err)
	}
	if base.Styles == nil || base.Styles.Styles == nil {
		t.Fatal("base template has no styles")
	}
	if base.Layout == nil {
		t.Fatal("base template has no layout")
	}
	for _, name := range builtinStyleNames {
		t.Run(name, func(t *testing.T) {
			if base.Styles.Styles[name] == nil {
				t.Errorf("built-in style %q missing from base styles.yml", name)
			}
		})
	}
	// Doc 04: "The built-in code style is a box style."
	if c := base.Styles.Styles["code"]; c != nil && (c.Kind == nil || *c.Kind != "box") {
		t.Errorf("base style code: kind = %v, want box", c.Kind)
	}
}

// TestBaseBoxPadding (doc 04, Spacing model, "Base padding of box styles"):
// in the resolved base template every box style with a border or a
// background has a padding of at least 2pt. titlepage has no visible
// neighbour and is the exception: exactly 0pt.
func TestBaseBoxPadding(t *testing.T) {
	r := mustResolve(t, Layer{}, Layer{})
	checked := map[string]bool{}
	for name, s := range r.Styles {
		if val(s.Kind) != "box" {
			continue
		}
		if name == "titlepage" {
			checked[name] = true
			if want := (Length{Value: 0, Unit: UnitPt}); val(s.Padding) != want {
				t.Errorf("titlepage.padding = %v, want exactly 0pt", val(s.Padding))
			}
			continue
		}
		if s.Border.Width.Value <= 0 && s.Font.Background == nil {
			continue
		}
		checked[name] = true
		if s.Padding.Unit != UnitPt || s.Padding.Value < 2 {
			t.Errorf("%s.padding = %s, want at least 2pt", name, leafString(t, s, "padding"))
		}
	}
	// Guard against a vacuous pass when a base style stops being a box or
	// loses its border.
	for _, name := range []string{"code", "titlepage"} {
		if !checked[name] {
			t.Errorf("style %q was not checked; want a box style (code with a border or background)", name)
		}
	}
}

// Acceptance: "Merge precedence tests (base, template, project)".
// Precedence is base < template < project; maps merge by key, lists replace
// (doc 04, "Files"). Base values are taken from a base-only Resolve so the
// test does not depend on the concrete base defaults.
func TestResolveMergePrecedence(t *testing.T) {
	base := mustResolve(t, Layer{}, Layer{})
	got := mustResolve(t,
		loadLayer(t, "template-pgm.yml", "template-layout.yml", "template-styles.yml"),
		loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml"),
	)
	pt := func(v float64) Length { return Length{Value: v, Unit: UnitPt} }
	style := func(r *Resolved, name string) *Style {
		t.Helper()
		s := r.Styles[name]
		if s == nil {
			t.Fatalf("style %q missing after Resolve", name)
		}
		return s
	}

	tests := []struct {
		name string
		got  any
		want any
	}{
		// Styles: template over base.
		{"body.font.family from template", val(style(got, "body").Font.Family), "Template Serif"},
		{"body.align from template", val(style(got, "body").Align), "left"},
		{"h1.font.size from template", val(style(got, "h1").Font.Size), pt(20)},
		// Styles: project over template and base.
		{"body.font.size from project over template", val(style(got, "body").Font.Size), pt(12)},
		{"h1.bold from project over base", val(style(got, "h1").Bold), false},
		// Styles: maps merge, so keys set by nobody above base keep base values.
		{"body.font.color kept from base", val(style(got, "body").Font.Color), val(style(base, "body").Font.Color)},
		{"body.spacing kept from base", val(style(got, "body").Spacing), val(style(base, "body").Spacing)},
		{"h1.align kept from base", val(style(got, "h1").Align), val(style(base, "h1").Align)},
		{"h1.keep_with_next kept from base", val(style(got, "h1").KeepWithNext), val(style(base, "h1").KeepWithNext)},
		{"quote untouched", val(style(got, "quote").Italic), val(style(base, "quote").Italic)},
		// Styles: new names from each layer are added, not replacing the map.
		{"template style note added", val(style(got, "note").Italic), true},
		{"project style aside added", val(style(got, "aside").Underline), true},
		// Layout: nested maps merge per key.
		{"margins.top from project over template", val(got.Layout.Margins.Top), pt(25)},
		{"margins.left from template", val(got.Layout.Margins.Left), pt(20)},
		{"margins.bottom kept from base", val(got.Layout.Margins.Bottom), val(base.Layout.Margins.Bottom)},
		{"margins.right kept from base", val(got.Layout.Margins.Right), val(base.Layout.Margins.Right)},
		{"page kept from base", val(got.Layout.Page), val(base.Layout.Page)},
		// pgm: scalars and maps merge, lists replace.
		{"title from project", val(got.PGM.Title), "Project"},
		{"output.file from template", val(got.PGM.Output.File), "template.pdf"},
		{"fonts.paths replaced by project list", got.PGM.Fonts.Paths, []string{"project-fonts"}},
		{"content list kept from template", got.PGM.Content, []string{"a.md", "b.md"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Errorf("got %#v, want %#v", tc.got, tc.want)
			}
		})
	}

	// Base keeps every built-in style after merging other layers.
	for _, name := range builtinStyleNames {
		if got.Styles[name] == nil {
			t.Errorf("built-in style %q lost after merging template and project", name)
		}
	}
}

// Resolve must not mutate its input layers (INV-ARCH-2): the project layer
// sets only body.font.size, so its other font keys stay nil after the merge.
func TestResolveDoesNotMutateLayers(t *testing.T) {
	template := loadLayer(t, "template-pgm.yml", "template-layout.yml", "template-styles.yml")
	project := loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml")
	mustResolve(t, template, project)

	f := project.Styles.Styles["body"].Font
	if f.Family != nil || f.Color != nil {
		t.Errorf("project layer body.font was mutated: %+v", f)
	}
	if project.Layout.Margins.Left != nil {
		t.Errorf("project layer margins.left was mutated: %+v", project.Layout.Margins.Left)
	}
	if !reflect.DeepEqual(template.PGM.Fonts.Paths, []string{"template-fonts", "shared-fonts"}) {
		t.Errorf("template layer fonts.paths was mutated: %v", template.PGM.Fonts.Paths)
	}
}

// val returns the value behind a pointer, or nil for a nil pointer, so
// table rows compare values instead of addresses.
func val[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
