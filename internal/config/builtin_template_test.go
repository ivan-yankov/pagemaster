package config

import (
	"io/fs"
	"reflect"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
)

// Tests for task 033: the loader of the built-in template layer (doc 04, "Files"; doc 09, "Error
// format"; doc 11, "Templates").

// Acceptance: "internal/config exports a loader for the built-in template layer".
func TestBuiltinTemplate(t *testing.T) {
	for _, name := range []string{"article", "book", "presentation"} {
		t.Run(name, func(t *testing.T) {
			layer, err := BuiltinTemplate(name)
			if err != nil {
				t.Fatal(err)
			}
			if layer.PGM != nil {
				t.Error("the layer has a pgm.yml part; templates have none (doc 04)")
			}
			if layer.Layout == nil || layer.Styles == nil {
				t.Fatalf("Layout = %v, Styles = %v, want both set", layer.Layout, layer.Styles)
			}

			// The layer is the content of the embedded files.
			dir := "templates/" + name + "/"
			wantLayout, err := decodeBytes[Layout](builtInDir+dir+"layout.yml", readAsset(t, dir+"layout.yml"))
			if err != nil {
				t.Fatal(err)
			}
			wantStyles, err := decodeBytes[Styles](builtInDir+dir+"styles.yml", readAsset(t, dir+"styles.yml"))
			if err != nil {
				t.Fatal(err)
			}
			// DeepEqual includes the positions, so the files are named as in doc 09:
			// "(built-in)/templates/<name>/styles.yml".
			if !reflect.DeepEqual(layer.Layout, wantLayout) {
				t.Errorf("Layout differs from %slayout.yml, or its positions name another file", dir)
			}
			if !reflect.DeepEqual(layer.Styles, wantStyles) {
				t.Errorf("Styles differs from %sstyles.yml, or its positions name another file", dir)
			}

			if _, err := Resolve(layer, Layer{}); err != nil {
				t.Errorf("the template alone does not resolve over base:\n%v", err)
			}

			again, err := BuiltinTemplate(name)
			if err != nil {
				t.Fatal(err)
			}
			if again.Layout == layer.Layout || again.Styles == layer.Styles {
				t.Error("two calls share memory; the caller owns the result")
			}
		})
	}
}

// A name without an embedded template is an error, not an empty layer that hides the mistake.
func TestBuiltinTemplateUnknown(t *testing.T) {
	for _, name := range []string{"nope", "", "../templates/article"} {
		if layer, err := BuiltinTemplate(name); err == nil {
			t.Errorf("BuiltinTemplate(%q) = %+v, want an error", name, layer)
		}
	}
}

func readAsset(t *testing.T, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
