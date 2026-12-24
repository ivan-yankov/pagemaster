package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Tests for task 049: the document metadata in pgm.yml (doc 04, Document
// metadata; D-52).

// metadata returns the value of a metadata key of p: a string, a []string, or
// nil when it is not set. The field is found by its yaml tag. author and keywords
// must be lists, title, subtitle and date pointers to a string (INV-CFG-2: unset
// stays nil).
func metadata(t *testing.T, p *PGM, key string) any {
	t.Helper()
	v := reflect.ValueOf(p).Elem()
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).Tag.Get("yaml") != key {
			continue
		}
		switch f := v.Field(i).Interface().(type) {
		case *string:
			return val(f)
		case []string:
			if f == nil {
				return nil
			}
			return f
		default:
			t.Fatalf("%s has the type %T, want *string or []string", key, f)
		}
	}
	t.Fatalf("PGM has no field for the key %s", key)
	return nil
}

func writePGM(t *testing.T, yaml string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pgm.yml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A pgm.yml with all five keys loads, and every value is in the resolved
// configuration.
func TestMetadataResolved(t *testing.T) {
	p, err := LoadPGM(fixture("valid", "pgm-metadata.yml"))
	if err != nil {
		t.Fatalf("LoadPGM: %v", err)
	}
	r := mustResolve(t, Layer{}, Layer{PGM: p})
	for key, want := range map[string]any{
		"title":    "Енергия: въведение",
		"subtitle": "Кратко изследване",
		"author":   []string{"Иван Петров", "Ivanova, Maria"},
		"date":     "2026-12-23",
		"keywords": []string{"енергия", "2026"},
	} {
		if got := metadata(t, r.PGM, key); !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %#v, want %#v", key, got, want)
		}
	}
}

// The forms of a value that doc 04 allows. A null value counts as not set.
func TestMetadataForms(t *testing.T) {
	tests := []struct {
		name, yaml, key string
		want            any
	}{
		{"one author", "author: A. Author", "author", []string{"A. Author"}},
		{"a comma does not split an author", "author: Petrov, Ivan", "author", []string{"Petrov, Ivan"}},
		{"quoted number as author", `author: "1984"`, "author", []string{"1984"}},
		{"list with one author", "author: [A]", "author", []string{"A"}},
		{"block list of authors", "author:\n  - A\n  - B", "author", []string{"A", "B"}},
		{"quoted number as title", `title: "2026"`, "title", "2026"},
		{"one keyword", "keywords: [k 1]", "keywords", []string{"k 1"}},

		{"plain date", "date: 2026-12-23", "date", "2026-12-23"},
		{"date and time", "date: 2026-12-23T10:00:00Z", "date", "2026-12-23T10:00:00Z"},
		{"date text", "date: декември 2026", "date", "декември 2026"},
		{"year", "date: 2026", "date", "2026"},
		{"trailing zero", "date: 1.10", "date", "1.10"},
		{"leading zero", "date: 007", "date", "007"},
		{"boolean", "date: True", "date", "True"},
		{"quoted null is text", `date: "null"`, "date", "null"},

		{"null title", "title: ~", "title", nil},
		{"null subtitle", "subtitle:", "subtitle", nil},
		{"null author", "author: null", "author", nil},
		{"null date", "date: ~", "date", nil},
		{"null keywords", "keywords:", "keywords", nil},
		{"name is not the title", "name: example", "title", nil},
		{"subtitle not set", "title: T", "subtitle", nil},
		{"author not set", "title: T", "author", nil},
		{"date not set", "title: T", "date", nil},
		{"keywords not set", "title: T", "keywords", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := LoadPGM(writePGM(t, tc.yaml+"\n"))
			if err != nil {
				t.Fatalf("LoadPGM: %v", err)
			}
			r := mustResolve(t, Layer{}, Layer{PGM: p})
			for name, pgm := range map[string]*PGM{"loaded": p, "resolved": r.PGM} {
				if got := metadata(t, pgm, tc.key); !reflect.DeepEqual(got, tc.want) {
					t.Errorf("%s: %s = %#v, want %#v", name, tc.key, got, tc.want)
				}
			}
		})
	}
}

// A wrong type is E-CFG-TYPE at the start of the value, or of the list item.
func TestMetadataWrongType(t *testing.T) {
	type pos struct {
		line, col int
		key       string
	}
	tests := []struct {
		name, yaml string
		want       []pos
	}{
		{"title number", "title: 2026", []pos{{1, 8, "title"}}},
		{"title date", "title: 2026-12-23", []pos{{1, 8, "title"}}},
		{"title list", "title: [a]", []pos{{1, 8, "title"}}},
		{"subtitle boolean", "subtitle: true", []pos{{1, 11, "subtitle"}}},
		{"subtitle mapping", "subtitle: {a: b}", []pos{{1, 11, "subtitle"}}},
		{"author number", "author: 1984", []pos{{1, 9, "author"}}},
		{"author mapping", "author: {name: A}", []pos{{1, 9, "author"}}},
		{"author item is a number", "author: [A, 1984]", []pos{{1, 13, "author"}}},
		{"author item is a list", "author: [A, [B]]", []pos{{1, 13, "author"}}},
		{"author item is null", "author:\n  - A\n  - ~", []pos{{3, 5, "author"}}},
		{"date list", "date: [2026]", []pos{{1, 7, "date"}}},
		{"date block list", "date:\n  - 2026", []pos{{2, 3, "date"}}},
		{"date mapping", "date: {year: 2026}", []pos{{1, 7, "date"}}},
		{"keywords string", "keywords: energy", []pos{{1, 11, "keywords"}}},
		{"keywords mapping", "keywords: {a: b}", []pos{{1, 11, "keywords"}}},
		{"keywords item is a number", "keywords: [a, 1.10]", []pos{{1, 15, "keywords"}}},
		{"keywords item is null", "keywords: [a, ~, b]", []pos{{1, 15, "keywords"}}},
		{"all together", "title: 1\nsubtitle: 2\nauthor: 3\ndate: []\nkeywords: 4",
			[]pos{{1, 8, "title"}, {2, 11, "subtitle"}, {3, 9, "author"}, {4, 7, "date"}, {5, 11, "keywords"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := writePGM(t, tc.yaml+"\n")
			list := errorList(t, loadAny(t, "pgm", path))
			if len(list) != len(tc.want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(tc.want), list)
			}
			for i, w := range tc.want {
				wantAt(t, list[i], path, w.line, w.col, "E-CFG-TYPE")
				if !strings.Contains(list[i].Message, w.key) {
					t.Errorf("message %q does not name the key %q", list[i].Message, w.key)
				}
				if list[i].Hint == "" {
					t.Error("hint is empty")
				}
			}
		})
	}
}

// TestINV_CFG_1_MetadataKeys covers INV-CFG-1 for the metadata keys: a misspelt
// one is an error with a "did you mean" hint.
func TestINV_CFG_1_MetadataKeys(t *testing.T) {
	path := fixture("invalid", "pgm-metadata-unknown-key.yml")
	list := errorList(t, loadAny(t, "pgm", path))
	want := []struct{ key, suggest string }{
		{"titlee", "title"}, {"subtitel", "subtitle"}, {"autor", "author"}, {"datee", "date"}, {"keyword", "keywords"},
	}
	if len(list) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(list), len(want), list)
	}
	for i, w := range want {
		wantAt(t, list[i], path, i+1, 1, "E-CFG-UNKNOWN-KEY")
		if !strings.Contains(list[i].Message, `"`+w.key+`"`) || !strings.Contains(list[i].Hint, `"`+w.suggest+`"`) {
			t.Errorf("%s: message %q, hint %q; want the key and the suggestion %q", w.key, list[i].Message, list[i].Hint, w.suggest)
		}
	}
}
