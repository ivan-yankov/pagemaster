package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

func TestCheckTemplateConfig(t *testing.T) {
	file := func(name string) func(string) error {
		return func(dir string) error { return os.WriteFile(filepath.Join(dir, name), nil, 0o644) }
	}
	for _, tc := range []struct {
		name   string
		create func(dir string) error
		want   bool
	}{
		{"nothing", func(string) error { return nil }, false},
		{"other file", file("layout.yml"), false},
		{"only in scaffold", func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "scaffold"), 0o755); err != nil {
				return err
			}
			return file("scaffold/pgm.yml")(dir)
		}, false},
		{"file", file("pgm.yml"), true},
		{"directory", func(dir string) error { return os.Mkdir(filepath.Join(dir, "pgm.yml"), 0o755) }, true},
		{"broken link", func(dir string) error { return os.Symlink("missing", filepath.Join(dir, "pgm.yml")) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := tc.create(dir); err != nil {
				if tc.name == "broken link" {
					t.Skipf("cannot create a symbolic link: %v", err)
				}
				t.Fatal(err)
			}
			got := CheckTemplateConfig(dir)
			if !tc.want {
				if got != nil {
					t.Errorf("got %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil, want an error")
			}
			want := config.Error{File: filepath.Join(dir, "pgm.yml"), Code: "E-PRJ-TEMPLATE-CONFIG", Message: got.Message,
				Hint: "move the values to the project's pgm.yml, or to scaffold/pgm.yml in the template for new projects"}
			if *got != want || got.Message == "" {
				t.Errorf("got %+v, want %+v with a message", *got, want)
			}
		})
	}
}
