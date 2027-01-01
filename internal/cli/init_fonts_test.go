package cli

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
)

// Tests for task 067: the fonts that `pgm init` installs (doc 11, INV-INIT-1, 6 and 7; doc 09,
// "Errors of pgm init"; D-73). The library itself is tested in the package assets, and the build
// with the installed fonts in TestINV_INIT_4.

// Files of an embedded family, named in doc 11, Templates.
const (
	serifDir     = "fonts/NotoSerif"
	serifLicence = serifDir + "/OFL.txt"
	serifRegular = serifDir + "/NotoSerif-Regular.ttf"
)

var libraryDir = filepath.Join("..", "..", "assets", "fonts")

// embeddedFonts returns the embedded font and licence files by their path in a project.
func embeddedFonts(t *testing.T) map[string]string {
	t.Helper()
	if _, err := fs.Stat(assets.FS, "fonts"); err != nil {
		t.Fatalf("no fonts are embedded: %v", err)
	}
	out := map[string]string{}
	for name, data := range embeddedFiles(t, "fonts") {
		out["fonts/"+name] = data
	}
	return out
}

// wantFonts checks that the project has the embedded fonts. own has the files that differ from
// them or are not among them; below fonts/ there is nothing else.
func wantFonts(t *testing.T, project, own map[string]string) {
	t.Helper()
	want := embeddedFonts(t)
	for name, data := range own {
		want[name] = data
	}
	for name, data := range want {
		if got, ok := project[name]; !ok {
			t.Errorf("%s was not created", name)
		} else if got != data {
			t.Errorf("%s has other content: %.40q, want %.40q", name, got, data)
		}
	}
	for name := range project {
		if _, ok := want[name]; !ok && strings.HasPrefix(name, "fonts/") {
			t.Errorf("%s was created, but it is not an embedded font", name)
		}
	}
}

// Acceptance: a fresh article and book have fonts/<Family>/ byte-identical to the library on the
// disk, with the licence file, and no fonts/.gitkeep.
func TestInitInstallsFonts(t *testing.T) {
	t.Parallel()
	families := map[string]bool{}
	for name := range embeddedFonts(t) {
		families[strings.Split(name, "/")[1]] = true
	}
	want := map[string]string{}
	for family := range families {
		for name, data := range readTree(t, filepath.Join(libraryDir, family)) {
			want["fonts/"+family+"/"+name] = data
		}
	}
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			doc := filepath.Join(newRoot(t), "doc")
			initOK(t, typ, doc)
			got := readTree(t, doc)
			for name := range got {
				if !strings.HasPrefix(name, "fonts/") {
					delete(got, name)
				}
			}
			wantUnchanged(t, want, got)
		})
	}
}

// Acceptance, test (e): a family that is only in the library is not in a fresh project.
func TestInitLibraryOnlyFonts(t *testing.T) {
	t.Parallel()
	embedded := embeddedFonts(t)
	only := map[string]bool{} // directories and font files
	for name := range readTree(t, libraryDir) {
		if _, ok := embedded["fonts/"+name]; !ok && strings.HasSuffix(name, ".ttf") {
			only[path.Dir(name)], only[path.Base(name)] = true, true
		}
	}
	if len(only) == 0 {
		t.Fatal("the library has no family that is not embedded")
	}
	for _, typ := range initTypes {
		doc := filepath.Join(newRoot(t), "doc")
		initOK(t, typ, doc)
		for name := range readTree(t, doc) {
			for _, part := range strings.Split(name, "/") {
				if only[part] {
					t.Errorf("%s: %s was created, but no built-in template uses this font", typ, name)
				}
			}
		}
	}
}

// Doc 11, INV-INIT-7 and Templates: every type and every --template gets the fonts. A file of
// scaffold/ with the same path wins, and the same family under another path is a second copy.
func TestInitFontsOfLocalTemplates(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		own  map[string]string // files in scaffold/ of the local template mytpl, by their path in the project
	}{
		{"local type", []string{"mytpl", "doc"}, nil},
		{"local type with a built-in --template", []string{"mytpl", "doc", "--template", "book"}, nil},
		{"built-in type with a local --template", []string{"article", "doc", "--template", "mytpl"}, nil},
		{"same path", []string{"mytpl", "doc"}, map[string]string{serifRegular: "my font", serifLicence: "my licence {{name}}"}},
		{"other path", []string{"mytpl", "doc"}, map[string]string{
			"fonts/NotoSerif-Regular.ttf": "my font", "fonts/Noto Serif/NotoSerif-Regular.ttf": "my font", serifDir + "/Own.ttf": "my font",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeFiles(t, root, localTemplate("templates/mytpl"))
			writeFiles(t, filepath.Join(root, "templates/mytpl/scaffold"), tc.own)
			stdout := initOK(t, tc.args...)
			got := readTree(t, filepath.Join(root, "doc"))
			wantFonts(t, got, tc.own)
			if want := outputLines(got, nil); stdout != want {
				t.Errorf("init printed:\n%s\nwant:\n%s", stdout, want)
			}
		})
	}
}

// INV-INIT-1: for --force and --overwrite the embedded fonts count as files of the template. A
// font file of the user is never touched. --dry-run prints the lines of the normal run.
func TestInitFontsForce(t *testing.T) {
	t.Parallel()
	// Longer than the font, so a write without truncation is found.
	mine := strings.Repeat("mine\n", 1<<20)
	const own = "fonts/Own/Own-Regular.ttf"
	for _, tc := range []struct {
		name, action string
		flags        []string
		kept         map[string]string
	}{
		{"force keeps", "keep", []string{"--force"}, map[string]string{own: mine, serifRegular: mine, serifLicence: mine}},
		{"force and overwrite replaces", "overwrite", []string{"--force", "--overwrite"}, map[string]string{own: mine}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRoot(t)
			doc := filepath.Join(root, "doc")
			writeFiles(t, doc, map[string]string{own: mine, serifRegular: mine, serifLicence: mine})
			args := append([]string{"article", doc}, tc.flags...)
			before := snapshot(t, root)
			dry := initOK(t, append(slices.Clone(args), "--dry-run")...)
			wantUnchanged(t, before, snapshot(t, root))

			stdout := initOK(t, args...)
			got := readTree(t, doc)
			wantFonts(t, got, tc.kept)
			delete(got, own) // not a file of the template, so it has no line
			if want := outputLines(got, map[string]string{serifRegular: tc.action, serifLicence: tc.action}); stdout != want {
				t.Errorf("init printed:\n%s\nwant:\n%s", stdout, want)
			}
			if dry != stdout {
				t.Errorf("--dry-run printed:\n%s\ninit printed:\n%s", dry, stdout)
			}
		})
	}

	// Doc 09: a link in dir is never followed, and a file in the way is found before the first write.
	t.Run("cannot write", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			files map[string]string
			links map[string]string
		}{
			{"linked family directory", map[string]string{"outside/file": "mine\n"}, map[string]string{"doc/" + serifDir: "../../outside"}},
			{"file in place of the family directory", map[string]string{"doc/" + serifDir: "mine\n"}, nil},
			{"directory in place of a font", map[string]string{"doc/" + serifRegular + "/file": "mine\n"}, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				root := newRoot(t)
				writeFiles(t, root, tc.files)
				linkIn(t, root, tc.links)
				targetRefused(t, root, "E-INIT-WRITE", "article", filepath.Join(root, "doc"), "--force", "--overwrite")
			})
		}
	})
}

// fontConflicts are entries in scaffold/ of a type that are in the way of an embedded font file.
var fontConflicts = []struct {
	name  string
	entry string // named by the message, relative to scaffold/
	files map[string]string
	dirs  []string
}{
	{"fonts is a file", "fonts", map[string]string{"fonts": "mine\n"}, nil},
	{"family is a file", serifDir, map[string]string{serifDir: "mine\n"}, nil},
	{"licence is an empty directory", serifLicence, nil, []string{serifLicence}},
	{"licence is a directory", serifLicence, map[string]string{serifLicence + "/file": "mine\n"}, nil},
	{"font is an empty directory", serifRegular, nil, []string{serifRegular}},
	{"font is a directory", serifRegular, map[string]string{serifRegular + "/a/file": "mine\n"}, nil},
}

// writeScaffold writes the local template name, with files and dirs added to its scaffold/.
func writeScaffold(t *testing.T, root, name string, files map[string]string, dirs []string) {
	t.Helper()
	writeFiles(t, root, localTemplate("templates/"+name))
	scaffold := filepath.Join(root, "templates", name, "scaffold")
	writeFiles(t, scaffold, files)
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(scaffold, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// wantConflict checks the usage error for an entry in the way of a font.
func wantConflict(t *testing.T, root, entry string, args ...string) {
	t.Helper()
	// The entry itself, not a path below it.
	names := regexp.MustCompile(`scaffold/` + regexp.QuoteMeta(entry) + `[/.]?(?:[^\w/.-]|$)`)
	for _, args := range [][]string{args, append(slices.Clone(args), "--dry-run")} {
		if message := usageRefused(t, root, args...); !names.MatchString(message) {
			t.Errorf("pgm init %q: the message does not name scaffold/%s:\n%s", args, entry, message)
		}
	}
}

// Doc 11, Templates: a type whose scaffold/ makes it impossible to install a font is a usage error.
func TestInitFontConflict(t *testing.T) {
	for _, tc := range fontConflicts {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeScaffold(t, root, "mytpl", tc.files, tc.dirs)
			wantConflict(t, root, tc.entry, "mytpl", "doc")
			wantConflict(t, root, tc.entry, "mytpl", "doc", "--template", "article")
		})
	}

	t.Run("no conflict", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			dirs []string
		}{
			{"empty fonts directory", []string{"fonts"}},
			{"empty family directory", []string{serifDir}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				root := newCwd(t)
				writeScaffold(t, root, "mytpl", nil, tc.dirs)
				initOK(t, "mytpl", "doc")
				wantFonts(t, readTree(t, "doc"), nil)
			})
		}
		// The scaffold of a template that only --template names is not used.
		t.Run("only in the --template", func(t *testing.T) {
			root := newCwd(t)
			writeScaffold(t, root, "mytpl", map[string]string{"fonts": "mine\n"}, nil)
			initOK(t, "article", "doc", "--template", "mytpl")
			wantFonts(t, readTree(t, "doc"), nil)
		})
	})
}

// Doc 09, "Errors of pgm init": the conflict is found after the other usage errors,
// E-PRJ-TEMPLATE-CONFIG and a template that cannot be read, and before dir is checked.
func TestInitFontConflictOrder(t *testing.T) {
	root := newCwd(t)
	conflict := map[string]string{serifDir: "mine\n"}
	writeScaffold(t, root, "mytpl", conflict, nil)
	writeScaffold(t, root, "with-config", conflict, nil)
	writeScaffold(t, root, "unreadable", conflict, nil)
	writeFiles(t, root, map[string]string{
		"templates/with-config/pgm.yml": "name: x\n", "full/notes.txt": "mine\n", "file": "mine\n",
		"linked/file": "mine\n",
	})
	linkIn(t, root, map[string]string{"templates/unreadable/scaffold/z-broken.md": "missing", "linked/pgm.yml": "file"})

	// Before the checks of the target directory.
	wantConflict(t, root, serifDir, "mytpl", "full")
	wantConflict(t, root, serifDir, "mytpl", "file")
	wantConflict(t, root, serifDir, "mytpl", "linked", "--force")

	targetRefused(t, root, "E-PRJ-TEMPLATE-CONFIG", "with-config", "doc")
	targetRefused(t, root, "E-PRJ-TEMPLATE-CONFIG", "with-config", "full")
	targetRefused(t, root, "E-INIT-WRITE", "unreadable", "doc")
	if message := usageRefused(t, root, "mytpl", "doc", "--lang", "xx"); !strings.Contains(message, "xx") {
		t.Errorf("the message is not about the language:\n%s", message)
	}
}

// Acceptance, test (d): in a fresh project `pgm fonts` lists the installed files, all of them and
// under the family of their directory. Other families come from the system or from Typst.
func TestIntegrationInitFontsListed(t *testing.T) {
	t.Parallel()
	bin := pinnedTypst(t)
	want := map[string]bool{}
	for name := range embeddedFonts(t) {
		if strings.HasSuffix(name, ".ttf") {
			want[name] = true
		}
	}
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			doc := filepath.Join(newRoot(t), "doc")
			initOK(t, typ, doc)
			code, stdout, stderr := run([]string{"fonts", "--typst-path", bin, doc}, testVersion)
			if code != ExitOK || stderr != "" {
				t.Fatalf("pgm fonts: exit code = %d, want %d; stderr, want empty:\n%s", code, ExitOK, stderr)
			}
			got := map[string]bool{}
			family := ""
			for _, line := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
				if !strings.HasPrefix(line, "  ") {
					family = line
					continue
				}
				file := strings.SplitN(strings.TrimSpace(line), " ", 4)[3]
				if !filepath.IsAbs(file) {
					file = filepath.Join(doc, file) // the paths are relative to the project
				}
				name, err := filepath.Rel(doc, file)
				if err != nil || !strings.HasPrefix(name, "fonts"+string(filepath.Separator)) {
					continue
				}
				name = filepath.ToSlash(name)
				got[name] = true
				if dir := path.Base(path.Dir(name)); dir != strings.ReplaceAll(family, " ", "") {
					t.Errorf("%s is listed under the family %q", name, family)
				}
			}
			if got, want := sortedNames(got), sortedNames(want); !slices.Equal(got, want) {
				t.Errorf("pgm fonts lists from the project:\n%q\nwant:\n%q", got, want)
			}
		})
	}
}
