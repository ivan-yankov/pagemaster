package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/typst"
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

// wantBuilt runs `pgm build` with the real Typst, which must print nothing. The fonts of a new
// project are in the project, so none is missing (INV-INIT-4).
func wantBuilt(t *testing.T, pdf string, args ...string) {
	t.Helper()
	if stderr := build(t, ExitOK, args...); stderr != "" {
		t.Errorf("pgm build gives messages, want none:\n%s", stderr)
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
// Typst. TestINV_CLI_4 builds the projects with the default arguments. The build uses no system
// font; a fake Typst records the call, because the result of a real build does not show it.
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
			t.Run("no system fonts", func(t *testing.T) {
				bin := fakeTypst(t, typst.PinnedTypstVersion, "")
				build(t, ExitOK, "--typst-path", bin, plain)
				if args := compileArgs(t, bin); !slices.Contains(args, "--ignore-system-fonts") {
					t.Errorf("pgm build runs Typst without --ignore-system-fonts: %q", args)
				}
			})
		})
	}
}

// D-74 (d): in a new project a family that no font has is a warning, and the PDF is created.
func TestIntegrationInitMissingFont(t *testing.T) {
	t.Parallel()
	bin := pinnedTypst(t)
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			dir := filepath.Join(newRoot(t), "doc")
			initOK(t, typ, dir)
			family := `family: "Noto Serif"`
			if typ == "presentation" {
				family = `family: "Noto Sans"`
			}
			styles := filepath.Join(dir, stylesFile)
			text := readFile(t, styles)
			if strings.Count(text, family) != 1 {
				t.Fatalf("styles.yml does not have %q once:\n%s", family, text)
			}
			writeFile(t, styles, strings.Replace(text, family, `family: "No Such Font"`, 1))

			wantOutput(t, build(t, ExitOK, "--typst-path", bin, dir),
				`[^\n]+: warning W-FONT-MISSING: [^\n]*(?i:no such font)[^\n]* \(hint: [^\n]+\)\n`)
			if pdf := readFile(t, filepath.Join(dir, "build", "doc.pdf")); !strings.HasPrefix(pdf, "%PDF-") {
				t.Errorf("the output starts with %.8q, want a PDF", pdf)
			}
		})
	}
}

// Doc 11, Templates: the built-in templates define every style of the built-in scaffolds, so
// each type works with each --template. The fonts do not depend on the type (D-78), so none is
// missing in the build. It is skipped without Typst.
func TestInitEveryTemplate(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		for _, template := range initTypes {
			t.Run(typ+" with "+template, func(t *testing.T) {
				dir := filepath.Join(newRoot(t), "doc")
				initOK(t, typ, dir, "--template", template)
				wantChecked(t, dir)
				t.Run("build", func(t *testing.T) {
					wantBuilt(t, filepath.Join(dir, "build", "doc.pdf"), "--typst-path", pinnedTypst(t), dir)
				})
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
			// The purpose is compared with doc 09 in TestHelpMatchesDoc; the arguments are not in it.
			if !regexp.MustCompile(`(?m)^ *type  +article, book, presentation\b`).MatchString(stdout) {
				t.Errorf("pgm init %q does not list the types article, book, presentation:\n%s", args, stdout)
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

// Acceptance: pgm check works with every built-in template. The project has no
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
