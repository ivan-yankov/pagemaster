package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 033: check and build of new projects, and of projects that use a built-in
// template (doc 11, INV-INIT-4; doc 09, INV-CLI-4).

// wantChecked runs `pgm check --strict`, which must print nothing.
func wantChecked(t *testing.T, args ...string) {
	t.Helper()
	code, stdout, stderr := run(append([]string{"check", "--strict"}, args...), testVersion)
	if code != ExitOK || stdout != "" || stderr != "" {
		t.Errorf("pgm check: exit code = %d, want %d; stdout = %q; stderr:\n%s", code, ExitOK, stdout, stderr)
	}
}

// wantBuilt runs `pgm build` with the real Typst. The fonts of a new project are in the project, so
// none is missing (INV-INIT-4).
func wantBuilt(t *testing.T, pdf string, args ...string) {
	t.Helper()
	if stderr := build(t, ExitOK, args...); strings.Contains(stderr, "W-FONT-MISSING") {
		t.Errorf("a font is missing:\n%s", stderr)
	}
	data, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Errorf("the output starts with %.8q, want a PDF", data)
	}
}

// INV-INIT-4: a new project passes check and builds without edits. The build is skipped without
// Typst. TestINV_CLI_4 builds the projects with the default arguments. Task 067, test (a): the
// fonts of the project are enough, without those of the system.
func TestINV_INIT_4(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			t.Parallel()
			root := newRoot(t)
			plain, full := filepath.Join(root, "plain"), filepath.Join(root, "my-doc")
			initOK(t, typ, plain)
			wantChecked(t, plain)
			initOK(t, typ, full, "--lang", "en", "--title", `Увод: "A" #1 *b* $c$`, "--author", "A. Author")
			wantChecked(t, full)
			t.Run("build", func(t *testing.T) {
				wantBuilt(t, filepath.Join(full, "build", "my-doc.pdf"), "--typst-path", pinnedTypst(t), full)
			})
			t.Run("build without system fonts", func(t *testing.T) {
				bin := pinnedTypst(t)
				const fonts = "fonts: { paths: [fonts] }"
				config := filepath.Join(plain, "pgm.yml")
				text := readFile(t, config)
				if strings.Count(text, fonts) != 1 {
					t.Fatalf("pgm.yml does not have the line %q once:\n%s", fonts, text)
				}
				writeFile(t, config, strings.Replace(text, fonts, "fonts: { paths: [fonts], ignore_system: true }", 1))
				wantBuilt(t, filepath.Join(plain, "build", "plain.pdf"), "--typst-path", bin, plain)
			})
		})
	}
}

// Doc 11, Templates: the built-in templates define every style of the built-in scaffolds, so
// each type works with each --template.
func TestInitEveryTemplate(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		for _, template := range initTypes {
			t.Run(typ+" with "+template, func(t *testing.T) {
				dir := filepath.Join(newRoot(t), "doc")
				initOK(t, typ, dir, "--template", template)
				wantChecked(t, dir)
			})
		}
	}
}

// INV-CLI-4: init is a command of pgm that obeys INV-INIT-1..7 (tested one by one), and a new
// project builds without edits, here from inside its own directory.
func TestINV_CLI_4(t *testing.T) {
	t.Run("usage", func(t *testing.T) {
		if code, stdout, _ := run([]string{"help"}, testVersion); code != ExitOK || !strings.Contains(stdout, "  init ") {
			t.Errorf("pgm help does not list init (exit code %d):\n%s", code, stdout)
		}
		root := newCwd(t)
		for _, args := range [][]string{{"-h"}, {"--help"}, {"article", "-h"}, {"article", "doc", "-h"}} {
			code, stdout, stderr := runInitArgs(t, args)
			if code != ExitOK || stderr != "" {
				t.Errorf("pgm init %q: exit code = %d, want %d; stderr:\n%s", args, code, ExitOK, stderr)
			}
			for _, s := range []string{"Usage: pgm init <type> [dir] [flags]", "--name", "--title", "--author", "--lang", "--template", "--force", "--overwrite", "--dry-run"} {
				if !strings.Contains(stdout, s) {
					t.Errorf("pgm init %q does not print %q:\n%s", args, s, stdout)
				}
			}
		}
		if files := readTree(t, root); len(files) > 0 {
			t.Errorf("pgm init -h created files: %v", files)
		}
	})
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			root := newCwd(t)
			initOK(t, typ, "my-doc")
			chdir(t, filepath.Join(root, "my-doc"))
			before := snapshot(t, ".")
			wantChecked(t)
			wantUnchanged(t, before, snapshot(t, "."))
			t.Run("build", func(t *testing.T) {
				realTypst(t)
				wantBuilt(t, filepath.Join("build", "my-doc.pdf"))
			})
		})
	}
}

// Acceptance: "pgm check works with template: article and template: book". The project has no
// layout.yml or styles.yml of its own, so the values must come from the template.
func TestCheckBuiltinTemplate(t *testing.T) {
	t.Parallel()
	for _, name := range initTypes {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"pgm.yml": fmt.Sprintf("name: doc\nlanguage: en\ntemplate: %s\ncontent: [main.md]\n", name),
			}
			dir := writeProject(t, files)
			wantChecked(t, dir)

			template, err := config.BuiltinTemplate(name)
			if err != nil {
				t.Fatal(err)
			}
			_, cfg, errs, err := loadConfig(dir)
			if err != nil || len(errs) > 0 {
				t.Fatalf("loadConfig: %v, %v", errs, err)
			}
			want, err := config.Resolve(template, config.Layer{PGM: cfg.PGM})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(cfg.Layout, want.Layout) {
				t.Error("the layout is not that of the template over base")
			}
			if !reflect.DeepEqual(cfg.Styles, want.Styles) {
				t.Error("the styles are not those of the template over base")
			}

			// The project wins over the template, key by key.
			files["layout.yml"] = "margins: { left: 41mm }\n"
			files["styles.yml"] = "styles:\n  body: { font: { size: 13pt } }\n"
			own := writeProject(t, files)
			wantChecked(t, own)
			_, cfg, errs, err = loadConfig(own)
			if err != nil || len(errs) > 0 {
				t.Fatalf("loadConfig: %v, %v", errs, err)
			}
			if got, want := *cfg.Layout.Margins.Right, *want.Layout.Margins.Right; got != want {
				t.Errorf("margins.right = %v, want %v from the template", got, want)
			}
			if got := *cfg.Layout.Margins.Left; got == *want.Layout.Margins.Left {
				t.Errorf("margins.left = %v, want 41mm from the project", got)
			}
			if got := *cfg.Styles["body"].Font.Size; got == *want.Styles["body"].Font.Size {
				t.Errorf("body size = %v, want 13pt from the project", got)
			}
		})
	}

	// The styles that a template adds are classes for its documents.
	t.Run("styles of the template", func(t *testing.T) {
		base, err := config.Base()
		if err != nil {
			t.Fatal(err)
		}
		template, err := config.BuiltinTemplate("book")
		if err != nil {
			t.Fatal(err)
		}
		var added []string
		for name := range template.Styles.Styles {
			if _, ok := base.Styles.Styles[name]; !ok {
				added = append(added, name)
			}
		}
		slices.Sort(added)
		if len(added) == 0 {
			t.Fatal("the book template adds no style; the title page needs one (D-54)")
		}
		dir := writeProject(t, map[string]string{
			"pgm.yml": "language: en\ntemplate: book\ncontent: [main.md]\n",
			"main.md": "::: {." + added[0] + "}\nText.\n:::\n",
		})
		wantChecked(t, dir)
	})
}
