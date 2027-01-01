package assets

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

// INV-INIT-2 and INV-INIT-7 (doc 11): every file below templates/<type>/ is part of the binary.
// A plain go:embed of a directory leaves out names that start with "." or "_", such as
// .gitignore and .gitkeep.
func TestEmbeddedTemplatesComplete(t *testing.T) {
	disk := os.DirFS(".")
	for _, name := range []string{"article", "book", "presentation"} {
		t.Run(name, func(t *testing.T) {
			root := "templates/" + name
			for _, file := range []string{"layout.yml", "styles.yml", "scaffold/pgm.yml", "scaffold/.gitignore"} {
				if _, err := fs.Stat(disk, root+"/"+file); err != nil {
					t.Errorf("the template has no %s", file)
				}
			}
			err := fs.WalkDir(disk, root, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				want, err := fs.ReadFile(disk, path)
				if err != nil {
					return err
				}
				if got, err := fs.ReadFile(FS, path); err != nil {
					t.Errorf("%s is not embedded: %v", path, err)
				} else if string(got) != string(want) {
					t.Errorf("the embedded %s differs from the file", path)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			// A template has no pgm.yml of its own (doc 11, Templates).
			if _, err := fs.Stat(FS, root+"/pgm.yml"); err == nil {
				t.Errorf("%s has a pgm.yml outside scaffold/", root)
			}
		})
	}
	// No generated or temporary file gets into the binary.
	_ = fs.WalkDir(FS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err == nil && (d.Name() == "build" || strings.HasSuffix(d.Name(), ".pdf")) {
			t.Errorf("%s is embedded", path)
		}
		return err
	})
}
