package config

import (
	"errors"
	"io/fs"
	"path"
	"reflect"
	"slices"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
)

// loadDefaultsPGM decodes a fixture under testdata/config/pgm-defaults with
// the real loader into a layer that has only a pgm.yml. An empty name gives
// a layer without pgm.yml.
func loadDefaultsPGM(t *testing.T, name string) Layer {
	t.Helper()
	if name == "" {
		return Layer{}
	}
	p, err := LoadPGM(fixture("pgm-defaults", name))
	if err != nil {
		t.Fatalf("LoadPGM(%s): %v", name, err)
	}
	return Layer{PGM: p}
}

// pgmLeaves returns the value of bibliography_style and of every text.*, fonts.*
// and output.* property of p by its config key; nil means unset. It walks the struct fields, so a
// new property appears without a change here.
func pgmLeaves(t *testing.T, p *PGM) map[string]any {
	t.Helper()
	out := map[string]any{"bibliography_style": val(p.BibliographyStyle)}
	section := func(name string, typ reflect.Type, sec reflect.Value) {
		for i := 0; i < typ.NumField(); i++ {
			key := name + "." + typ.Field(i).Tag.Get("yaml")
			ft := typ.Field(i).Type
			isLeafPtr := ft.Kind() == reflect.Pointer && ft.Elem().Kind() != reflect.Struct
			if !isLeafPtr && ft.Kind() != reflect.Slice {
				t.Fatalf("%s has type %s: want a pointer to a scalar or a list, so that unset is nil", key, ft)
			}
			out[key] = nil
			if sec.IsNil() || sec.Elem().Field(i).IsNil() {
				continue
			}
			v := sec.Elem().Field(i)
			if isLeafPtr {
				v = v.Elem()
			}
			out[key] = v.Interface()
		}
	}
	section("text", reflect.TypeFor[Text](), reflect.ValueOf(p.Text))
	section("fonts", reflect.TypeFor[Fonts](), reflect.ValueOf(p.Fonts))
	section("output", reflect.TypeFor[Output](), reflect.ValueOf(p.Output))
	return out
}

// pgmDefaultsTable is the table "pgm.yml defaults" of doc 04, one row per
// entry, for a project without a name. nil is the documented default "none".
var pgmDefaultsTable = []struct {
	key  string
	want any
}{
	{"bibliography_style", "iso-690-numeric"},
	{"text.hyphenation", false},
	{"text.smart_quotes", false},
	{"text.edge_probe_extra", ""},
	{"fonts.paths", []string{"fonts"}},
	{"fonts.ignore_system", false},
	{"output.file", "document.pdf"},
	{"output.pdf_standard", nil},
}

// TestINV_CFG_2_PGMDefaults: after Resolve of a project with no text, fonts
// or output key, every property has the default of the doc 04 table.
func TestINV_CFG_2_PGMDefaults(t *testing.T) {
	got := pgmLeaves(t, mustResolve(t, Layer{}, loadDefaultsPGM(t, "no-sections.yml")).PGM)
	rows := map[string]bool{}
	for _, tc := range pgmDefaultsTable {
		rows[tc.key] = true
		t.Run(tc.key, func(t *testing.T) {
			v, ok := got[tc.key]
			if !ok {
				t.Fatalf("%s is not a field of the schema", tc.key)
			}
			if !reflect.DeepEqual(v, tc.want) {
				t.Errorf("%s = %#v after Resolve, want %#v", tc.key, v, tc.want)
			}
		})
	}
	for key := range got {
		if !rows[key] {
			t.Errorf("%s has no row in pgmDefaultsTable (doc 04, pgm.yml defaults)", key)
		}
	}
}

// TestPGMDefaultsMerge: a value set in the project overrides the default,
// every other property keeps its default, and YAML null counts as not set
// (doc 04, "Files"). The cases with a template pgm.yml test the general merge
// of Resolve over any Layer; real templates have no pgm.yml. want lists only
// the properties that differ from the defaults.
func TestPGMDefaultsMerge(t *testing.T) {
	tests := []struct {
		name              string
		template, project string
		want              map[string]any
	}{
		{name: "no pgm.yml in any layer"},
		{name: "null sections", project: "null-sections.yml"},
		{name: "null properties", project: "null-properties.yml"},
		{name: "only text.smart_quotes set", project: "smart-quotes-only.yml",
			want: map[string]any{"text.smart_quotes": true}},
		{name: "only fonts.ignore_system set", project: "ignore-system-only.yml",
			want: map[string]any{"fonts.ignore_system": true}},
		{name: "only output.pdf_standard set", project: "pdf-standard-only.yml",
			want: map[string]any{"output.pdf_standard": "a-2b"}},
		{name: "explicit empty fonts.paths stays empty", project: "paths-empty.yml",
			want: map[string]any{"fonts.paths": []string{}}},
		{name: "empty fonts.paths replaces the template list", template: "paths-set.yml", project: "paths-empty.yml",
			want: map[string]any{"fonts.paths": []string{}}},
		{name: "every property set", project: "all-set.yml", want: allSetWant},
		{name: "template values override the defaults", template: "all-set.yml", want: allSetWant},
		{name: "project null keeps the template values", template: "all-set.yml", project: "null-properties.yml",
			want: allSetWant},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := mustResolve(t, loadDefaultsPGM(t, tc.template), loadDefaultsPGM(t, tc.project))
			got := pgmLeaves(t, r.PGM)
			for _, row := range pgmDefaultsTable {
				want, set := tc.want[row.key]
				if !set {
					want = row.want
				}
				if !reflect.DeepEqual(got[row.key], want) {
					t.Errorf("%s = %#v, want %#v", row.key, got[row.key], want)
				}
			}
		})
	}
}

// allSetWant holds the values of all-set.yml. text.hyphenation can only be
// false in version 1.
var allSetWant = map[string]any{
	"bibliography_style":    "../styles/own.csl",
	"text.smart_quotes":     true,
	"text.edge_probe_extra": "Ẩ",
	"fonts.paths":           []string{"my-fonts", "/usr/share/my-fonts"},
	"fonts.ignore_system":   true,
	"output.file":           "out.pdf",
	"output.pdf_standard":   "a-2b",
}

// TestOutputFileDefault: the default of output.file is computed from the
// project's name; an output.file set in the project wins (doc 04, "pgm.yml
// defaults"). The cases with a template pgm.yml test the general merge of
// Resolve over any Layer: the merged name is used, and an output.file set in
// any layer wins. Real templates have no pgm.yml.
func TestOutputFileDefault(t *testing.T) {
	tests := []struct {
		name              string
		template, project string
		want              string
	}{
		{"name unset", "", "no-sections.yml", "document.pdf"},
		{"name null", "", "null-properties.yml", "document.pdf"},
		{"name in project", "", "name-author.yml", "example.pdf"},
		{"name in template", "name-template.yml", "no-sections.yml", "from-template.pdf"},
		{"name in both, project wins", "name-template.yml", "name-author.yml", "example.pdf"},
		{"project null name keeps template name", "name-template.yml", "null-properties.yml", "from-template.pdf"},
		{"name set and other output key set", "name-template.yml", "pdf-standard-only.yml", "from-template.pdf"},
		{"explicit file with name", "", "name-and-file.yml", "custom.pdf"},
		{"template file with project name", "file-only.yml", "name-author.yml", "custom.pdf"},
		{"no extension is added", "", "file-no-extension.yml", "custom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := mustResolve(t, loadDefaultsPGM(t, tc.template), loadDefaultsPGM(t, tc.project))
			if got := pgmLeaves(t, r.PGM)["output.file"]; got != tc.want {
				t.Errorf("output.file = %#v, want %q", got, tc.want)
			}
		})
	}
}

// TestPGMNameAuthor: name and author are known keys of pgm.yml (no
// E-CFG-UNKNOWN-KEY), are read and merged, and have no default (INV-CFG-2).
// The template layer with a name tests the general merge of Resolve; real
// templates have no pgm.yml.
func TestPGMNameAuthor(t *testing.T) {
	p, err := LoadPGM(fixture("pgm-defaults", "name-author.yml"))
	if err != nil {
		t.Fatalf("LoadPGM: %v", err)
	}
	resolved := mustResolve(t, loadDefaultsPGM(t, "name-template.yml"), Layer{PGM: p}).PGM
	unset := mustResolve(t, Layer{}, loadDefaultsPGM(t, "no-sections.yml")).PGM
	tests := []struct {
		name      string
		got, want any
	}{
		{"name loaded", val(p.Name), "example"},
		{"author loaded", metadata(t, p, "author"), []string{"A. Author"}},
		{"name after Resolve", val(resolved.Name), "example"},
		{"author after Resolve", metadata(t, resolved, "author"), []string{"A. Author"}},
		{"unset name stays unset", val(unset.Name), nil},
		{"unset author stays unset", metadata(t, unset, "author"), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Errorf("got %#v, want %#v", tc.got, tc.want)
			}
		})
	}
}

// noDefault lists the properties whose documented default is "none"
// (INV-CFG-2). Every other property needs a code default.
var noDefault = []string{"output.pdf_standard"}

// defaultsProblems compares the code defaults (key to value, nil when there
// is none) with the list of keys documented as having no default.
func defaultsProblems(defaults map[string]any, none []string) []string {
	var out []string
	for key, v := range defaults {
		switch listed := slices.Contains(none, key); {
		case v == nil && !listed:
			out = append(out, key+": no code default and not listed as none")
		case v != nil && listed:
			out = append(out, key+": has a code default and is listed as none")
		}
	}
	for _, key := range none {
		if _, ok := defaults[key]; !ok {
			out = append(out, key+": listed as none but not in the schema")
		}
	}
	slices.Sort(out)
	return out
}

// TestPGMDefaultsCoverSchema: a new field of Text, Fonts or Output cannot be
// added without a code default or an explicit entry in noDefault.
func TestPGMDefaultsCoverSchema(t *testing.T) {
	for name, project := range map[string]*string{"name unset": nil, "name set": ptr("example")} {
		t.Run(name, func(t *testing.T) {
			for _, p := range defaultsProblems(pgmLeaves(t, pgmDefaults(project)), noDefault) {
				t.Error(p)
			}
		})
	}
}

// TestDefaultsProblems checks the guard itself, so that
// TestPGMDefaultsCoverSchema cannot pass because it detects nothing.
func TestDefaultsProblems(t *testing.T) {
	tests := []struct {
		name     string
		defaults map[string]any
		none     []string
		want     []string
	}{
		{"complete", map[string]any{"a.x": false, "a.y": nil}, []string{"a.y"}, nil},
		{"missing default", map[string]any{"a.x": nil}, nil,
			[]string{"a.x: no code default and not listed as none"}},
		{"default and listed", map[string]any{"a.x": ""}, []string{"a.x"},
			[]string{"a.x: has a code default and is listed as none"}},
		{"listed key not in schema", map[string]any{"a.x": ""}, []string{"a.gone"},
			[]string{"a.gone: listed as none but not in the schema"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := defaultsProblems(tc.defaults, tc.none); !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestNoBasePGM: the defaults live in Go, not in a base pgm.yml (D-38).
func TestNoBasePGM(t *testing.T) {
	dir := path.Dir(baseStylesPath)
	if _, err := fs.Stat(assets.FS, baseStylesPath); err != nil {
		t.Fatalf("base template not found in the embedded files: %v", err)
	}
	for _, name := range []string{"pgm.yml", "pgm.yaml"} {
		if _, err := fs.Stat(assets.FS, path.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s/%s must not exist (Stat error: %v)", dir, name, err)
		}
	}
	base, err := Base()
	if err != nil {
		t.Fatalf("Base: %v", err)
	}
	if base.PGM != nil {
		t.Errorf("Base().PGM = %s, want nil", dump(base.PGM))
	}
}

// TestPGMDefaultsDoNotMutateLayers: filling the defaults leaves the input
// layers as loaded (INV-ARCH-2). The template layer has a pgm.yml only to
// test this for every layer of the general merge; real templates have none.
func TestPGMDefaultsDoNotMutateLayers(t *testing.T) {
	const templateFile, projectFile = "name-template.yml", "smart-quotes-only.yml"
	template, project := loadDefaultsPGM(t, templateFile), loadDefaultsPGM(t, projectFile)
	mustResolve(t, template, project)
	for _, l := range []struct {
		file string
		got  Layer
	}{{templateFile, template}, {projectFile, project}} {
		if want := loadDefaultsPGM(t, l.file); !reflect.DeepEqual(l.got.PGM, want.PGM) {
			t.Errorf("layer %s was mutated:\n got  %s\n want %s", l.file, dump(l.got.PGM), dump(want.PGM))
		}
	}
}

// TestPGMDefaultsNotShared: changing one result changes neither an earlier
// nor a later result, so the defaults are not shared state (doc 13).
func TestPGMDefaultsNotShared(t *testing.T) {
	resolve := func() *PGM { return mustResolve(t, Layer{}, Layer{}).PGM }
	changed, earlier := resolve(), resolve()

	// Overwrite every default in place, through its pointer or list.
	for key, v := range pgmLeaves(t, changed) {
		if v == nil && !slices.Contains(noDefault, key) {
			t.Fatalf("%s is unset after Resolve", key)
		}
	}
	*changed.BibliographyStyle = "changed"
	*changed.Text.Hyphenation = true
	*changed.Text.SmartQuotes = true
	*changed.Text.EdgeProbeExtra = "changed"
	changed.Fonts.Paths[0] = "changed"
	*changed.Fonts.IgnoreSystem = true
	*changed.Output.File = "changed.pdf"

	for name, p := range map[string]*PGM{"earlier result": earlier, "later result": resolve()} {
		t.Run(name, func(t *testing.T) {
			got := pgmLeaves(t, p)
			for _, row := range pgmDefaultsTable {
				if !reflect.DeepEqual(got[row.key], row.want) {
					t.Errorf("%s = %#v, want %#v", row.key, got[row.key], row.want)
				}
			}
		})
	}
}
