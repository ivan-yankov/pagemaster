package assets

import (
	"io/fs"
	"testing"
)

// The base template, the locales and the Typst library are embedded into the
// binary (doc 02, "assets/"). Contents are checked by the config and i18n
// tests; this test only checks that the files are part of FS.
func TestEmbeddedFiles(t *testing.T) {
	for _, name := range []string{
		"templates/base/layout.yml",
		"templates/base/styles.yml",
		"locales/bg.yml",
		"locales/en.yml",
		"typst/pgm.typ",
	} {
		t.Run(name, func(t *testing.T) {
			data, err := fs.ReadFile(FS, name)
			if err != nil {
				t.Fatalf("embedded file %s: %v", name, err)
			}
			if len(data) == 0 {
				t.Errorf("embedded file %s is empty", name)
			}
		})
	}
}
