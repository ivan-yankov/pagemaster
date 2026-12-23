package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// A build never writes through a link that leaves build/ (doc 08, "Generated
// files").
func TestBuildDoesNotFollowLinks(t *testing.T) {
	for _, tc := range []struct {
		name string
		link func(target, name string) error
	}{
		{"symbolic", os.Symlink},
		{"hard", os.Link},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyProject(t, plainProject)
			outside := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "build"), 0o755); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"body.typ", "plain-bg.pdf"} {
				writeFile(t, filepath.Join(outside, name), "keep")
				if err := tc.link(filepath.Join(outside, name), filepath.Join(dir, "build", name)); err != nil {
					t.Skipf("cannot create a link: %v", err)
				}
			}
			build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir)
			want := map[string]string{"body.typ": "keep", "plain-bg.pdf": "keep"}
			if got := readTree(t, outside); !reflect.DeepEqual(got, want) {
				t.Errorf("files outside build/ were changed: %v", got)
			}
			if data := readTree(t, filepath.Join(dir, "build"))["plain-bg.pdf"]; data != "%PDF-fake" {
				t.Errorf("the PDF in build/ is %q", data)
			}
		})
	}
}

func TestBuildDirCannotBeWritten(t *testing.T) {
	const suffix = `: error E-BUILD-WRITE: .+ \(hint: .+\)\n`
	outside := t.TempDir()
	for _, tc := range []struct {
		name  string
		setup func(dir string) error
		want  string
	}{
		{"link to a directory", func(dir string) error { return os.Symlink(outside, filepath.Join(dir, "build")) }, `build` + suffix},
		{"broken link", func(dir string) error {
			return os.Symlink(filepath.Join(outside, "gone"), filepath.Join(dir, "build"))
		}, `build` + suffix},
		{"file", func(dir string) error { return os.WriteFile(filepath.Join(dir, "build"), nil, 0o644) }, `build` + suffix},
		{"directory in place of a generated file", func(dir string) error {
			return os.MkdirAll(filepath.Join(dir, "build", "main.typ", "x"), 0o755)
		}, `build/main\.typ` + suffix},
		{"directory in place of the PDF", func(dir string) error {
			return os.MkdirAll(filepath.Join(dir, "build", "plain-bg.pdf", "x"), 0o755)
		}, `build/plain-bg\.pdf` + suffix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyProject(t, plainProject)
			if err := tc.setup(dir); err != nil {
				t.Skipf("cannot prepare build: %v", err)
			}
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			wantOutput(t, build(t, ExitUser, "--typst-path", bin, dir), tc.want)
			if compileArgs(t, bin) != nil {
				t.Error("Typst was run to compile")
			}
			if files := readTree(t, outside); len(files) != 0 {
				t.Errorf("files written outside the project: %v", files)
			}
		})
	}
}
