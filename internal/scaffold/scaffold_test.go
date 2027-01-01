package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
)

// The other rules of doc 11 are tested through the command, in internal/cli/init_*_test.go.

// Every text that is allowed as a value is read back unchanged from YAML, also characters that
// YAML accepts only as an escape.
func TestYAMLValue(t *testing.T) {
	for _, r := range []rune{' ', '"', '\\', '~', 0xA0, 0x2027, 0xE000, 0xFEFF, 0xFFFD, 0xFFFE, 0xFFFF, 0x1F600, 0x10FFFF} {
		want := "a" + string(r) + "b"
		var got string
		if err := yaml.Unmarshal([]byte(yamlValue(want)), &got); err != nil || got != want {
			t.Errorf("U+%04X: got %q, %v, want %q", r, got, err, want)
		}
	}
}

// localPlan plans a project from the local template tpl, which has a pgm.yml. prepare adds to
// its scaffold directory.
func localPlan(t *testing.T, prepare func(scaffold string) error) (*Plan, string, error) {
	t.Helper()
	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	scaffold := filepath.Join(root, "templates", "tpl", "scaffold")
	if err := errors.Join(os.MkdirAll(scaffold, 0o755), os.Chdir(root),
		os.WriteFile(filepath.Join(scaffold, "pgm.yml"), []byte("name: {{name}}\n"), 0o644), prepare(scaffold)); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "doc")
	plan, err := NewPlan(Options{Type: "tpl", Dir: &dir, Language: "en"})
	return plan, dir, err
}

// An empty directory of a local template is created, but it has no output line. A missing
// layout.yml or styles.yml gives no file. The embedded fonts come before pgm.yml.
func TestEmptyDirectory(t *testing.T) {
	plan, dir, err := localPlan(t, func(scaffold string) error {
		return os.MkdirAll(filepath.Join(scaffold, "a", "empty"), 0o755)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := ""
	err = fs.WalkDir(assets.FS, "fonts", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			want += "create " + name + "\n"
		}
		return err
	})
	if err != nil {
		t.Errorf("no fonts are embedded: %v", err)
	}
	want += "create pgm.yml\n"
	if got := plan.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
	if err := plan.Write(); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(dir, "a", "empty")); err != nil || !st.IsDir() {
		t.Errorf("a/empty was not created: %v", err)
	}
}

// A template file that cannot be read is found before the first write.
func TestUnreadableTemplate(t *testing.T) {
	_, dir, err := localPlan(t, func(scaffold string) error {
		return os.Symlink("missing", filepath.Join(scaffold, "broken.md"))
	})
	var errs config.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Code != CodeWrite {
		t.Errorf("NewPlan: %v, want one %s", err, CodeWrite)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the directory was created: %v", err)
	}
}

// A pgm.yml directly in the template is found before the first write (doc 11, Templates). The
// other cases are in internal/cli/template_config_test.go.
func TestTemplateConfig(t *testing.T) {
	plan, dir, err := localPlan(t, func(scaffold string) error {
		return os.WriteFile(filepath.Join(scaffold, "..", "pgm.yml"), nil, 0o644)
	})
	var errs config.Errors
	if !errors.As(err, &errs) || len(errs) != 1 {
		t.Fatalf("NewPlan: %v, want one error", err)
	}
	e := errs[0]
	if e.Code != "E-PRJ-TEMPLATE-CONFIG" || e.File != "templates/tpl/pgm.yml" || e.Line != 0 || e.Col != 0 {
		t.Errorf("NewPlan: %+v, want E-PRJ-TEMPLATE-CONFIG at templates/tpl/pgm.yml without a position", e)
	}
	if plan != nil {
		t.Error("NewPlan returns a plan with the error")
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the directory was created: %v", err)
	}
}
