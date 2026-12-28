package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 034 that must act between the checks and the write of `pgm add` (doc 11, Order
// of work). Everything else is tested through the command, in internal/cli/add_*_test.go.

const addConfig = "name: doc\ncontent:\n  - main.md\n"

// addition prepares the chapter chapters/01-new.md, which nothing has written yet.
func addition(t *testing.T) (a *Addition, dir string) {
	t.Helper()
	dir = t.TempDir()
	for name, data := range map[string]string{"pgm.yml": addConfig, "main.md": "# Main\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, err := NewAddition(dir, "chapter", "new")
	if err != nil {
		t.Fatalf("NewAddition: %v", err)
	}
	if got := paths(t, dir); len(got) != 2 {
		t.Fatalf("NewAddition wrote something: %q", got)
	}
	return a, dir
}

// paths returns the slash-separated paths of everything below dir, in byte order per directory.
func paths(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(name string, _ fs.DirEntry, err error) error {
		if err != nil || name == dir {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		out = append(out, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// wantWriteError checks that err is one E-ADD-WRITE and returns it.
func wantWriteError(t *testing.T, err error) *config.Error {
	t.Helper()
	var errs config.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Code != CodeAddWrite {
		t.Fatalf("Write: %v, want one %s", err, CodeAddWrite)
	}
	return errs[0]
}

// INV-ADD-3: a content file that appears between the checks and the write is not overwritten, and
// pgm.yml does not get an entry.
func TestINV_ADD_3(t *testing.T) {
	a, dir := addition(t)
	target := filepath.Join(dir, "chapters", "01-new.md")
	if err := errors.Join(os.Mkdir(filepath.Dir(target), 0o755), os.WriteFile(target, []byte("mine\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	e := wantWriteError(t, a.Write())
	if !strings.HasSuffix(filepath.ToSlash(e.File), "chapters/01-new.md") || e.Line != 0 || e.Hint != "move or rename it" {
		t.Errorf("error = %+v, want the path of the target, no line and the hint of doc 09", *e)
	}
	for name, want := range map[string]string{target: "mine\n", filepath.Join(dir, "pgm.yml"): addConfig} {
		if data, err := os.ReadFile(name); err != nil || string(data) != want {
			t.Errorf("%s = %q, %v, want %q", name, data, err, want)
		}
	}
	if got := strings.Join(paths(t, dir), " "); got != "chapters chapters/01-new.md main.md pgm.yml" {
		t.Errorf("files after the error: %s", got)
	}
}

// blockConfig puts a directory with a file in the place of pgm.yml, so that no file can be renamed
// over it, for any user.
func blockConfig(t *testing.T, dir string) {
	t.Helper()
	name := filepath.Join(dir, "pgm.yml")
	if err := errors.Join(os.Remove(name), os.Mkdir(name, 0o755),
		os.WriteFile(filepath.Join(name, "keep"), []byte("mine\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
}

// INV-ADD-6: if pgm.yml cannot be replaced, it stays as it is, and the new file, the temporary
// file and the new directory are removed. What cannot be removed is named in the message. The same
// failure without the hook, for a real pgm.yml, is in internal/cli (TestAddCannotReplaceConfig).
func TestINV_ADD_6(t *testing.T) {
	const before = "main.md pgm.yml pgm.yml/keep"
	t.Run("cleans up", func(t *testing.T) {
		a, dir := addition(t)
		blockConfig(t, dir)
		wantWriteError(t, a.Write())
		if got := strings.Join(paths(t, dir), " "); got != before {
			t.Errorf("files after the error: %s, want %s", got, before)
		}
	})
	t.Run("keeps a directory that existed", func(t *testing.T) {
		a, dir := addition(t)
		blockConfig(t, dir)
		if err := os.Mkdir(filepath.Join(dir, "chapters"), 0o755); err != nil {
			t.Fatal(err)
		}
		wantWriteError(t, a.Write())
		if got := strings.Join(paths(t, dir), " "); got != "chapters "+before {
			t.Errorf("files after the error: %s, want chapters %s", got, before)
		}
	})
	for _, tc := range []struct {
		name  string
		stuck func(name string) bool
	}{
		{"names the content file that is left", func(name string) bool { return strings.HasSuffix(name, "01-new.md") }},
		{"names everything that is left", func(string) bool { return true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, dir := addition(t)
			blockConfig(t, dir)
			a.remove = func(name string) error {
				if tc.stuck(filepath.ToSlash(name)) {
					return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrPermission}
				}
				return os.Remove(name)
			}
			e := wantWriteError(t, a.Write())
			var left []string
			for _, name := range paths(t, dir) {
				if !strings.Contains(" "+before+" ", " "+name+" ") {
					left = append(left, name)
				}
			}
			if len(left) < 2 { // chapters and the content file
				t.Fatalf("left = %q, want at least the content file and its directory", left)
			}
			for _, name := range left {
				if !strings.Contains(filepath.ToSlash(e.Message), name) {
					t.Errorf("the message does not name %s:\n%s", name, e.Message)
				}
			}
		})
	}
}
