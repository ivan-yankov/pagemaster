package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 061: a pgm.yml directly in a local template (doc 04, Project error codes; doc 09,
// "Errors of pgm init"; doc 11, Templates).

const (
	templateConfigHint = "move the values to the project's pgm.yml, or to scaffold/pgm.yml in the template for new projects"

	// strayConfig has a valid value and an unknown key. Neither has an effect.
	strayConfig = "output: { file: other.pdf }\nunknown_key: 1\n"

	usesMy = "language: en\ntemplate: my\ncontent: [main.md]\n"
)

// templateConfig matches the one line for the template name.
func templateConfig(name string) string {
	return addMessage(regexp.QuoteMeta("templates/"+name+"/pgm.yml"), "E-PRJ-TEMPLATE-CONFIG", templateConfigHint)
}

// messageAt matches one line with another error. place is file:line:col.
func messageAt(place, code string) string {
	return regexp.QuoteMeta(place+": error "+code+": ") + `[^\n]+\n`
}

// faultyTemplate is localTemplate with a pgm.yml directly in its directory.
func faultyTemplate(name string) map[string]string {
	files := localTemplate("templates/" + name)
	files["templates/"+name+"/pgm.yml"] = strayConfig
	return files
}

// faultyProject returns a valid project that uses the faulty local template my. files are added
// to it or replace its files.
func faultyProject(t *testing.T, files map[string]string) (dir string) {
	t.Helper()
	all := faultyTemplate("my")
	all["pgm.yml"], all["main.md"] = usesMy, "# Main\n"
	for name, data := range files {
		all[name] = data
	}
	return newProject(t, all)
}

// wantConfigErrors checks that check, check --strict and build print want, exit with 1 without a
// Typst, and change nothing below root. arg names the project.
func wantConfigErrors(t *testing.T, root, arg, want string) {
	t.Helper()
	noTypst(t)
	before := snapshot(t, root)
	for _, args := range [][]string{{"check", arg}, {"check", "--strict", arg}, {"build", arg}} {
		code, stdout, stderr := run(args, testVersion)
		if code != ExitUser || stdout != "" {
			t.Errorf("pgm %q: exit code = %d, want %d; stdout = %q, want empty", args, code, ExitUser, stdout)
		}
		wantOutput(t, stderr, want)
	}
	wantUnchanged(t, before, snapshot(t, root))
}

// Regression: check and build report the file. The build writes nothing, also when it has a
// Typst to run.
func TestTemplateConfigInProject(t *testing.T) {
	for _, tc := range []struct {
		name string
		arg  func(t *testing.T, dir string) string // the working directory is the parent of the project
	}{
		{"absolute directory", func(_ *testing.T, dir string) string { return dir }},
		{"relative directory", func(*testing.T, string) string { return "project" }},
		{"directory with a slash", func(*testing.T, string) string { return "project/" }},
		{"current directory", func(t *testing.T, dir string) string { chdir(t, dir); return "." }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := faultyProject(t, nil)
			root := filepath.Dir(dir)
			chdir(t, root)
			wantConfigErrors(t, root, tc.arg(t, dir), templateConfig("my"))
		})
	}
	t.Run("with a usable Typst", func(t *testing.T) {
		dir := faultyProject(t, nil)
		wantRejected(t, filepath.Dir(dir), dir, templateConfig("my"))
	})
	t.Run("a local template with the name of a built-in one", func(t *testing.T) {
		files := faultyTemplate("article")
		files["pgm.yml"], files["main.md"] = "language: en\ntemplate: article\ncontent: [main.md]\n", "# Main\n"
		dir := newProject(t, files)
		wantConfigErrors(t, filepath.Dir(dir), dir, templateConfig("article"))
	})
}

// Regression: init creates nothing, whatever the flags are.
func TestInitTemplateConfig(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string // the type; the rest follows the directory
		want string
	}{
		{"type", []string{"my"}, templateConfig("my")},
		{"type with a built-in --template", []string{"my", "--template", "book"}, templateConfig("my")},
		{"type with a valid local --template", []string{"my", "--template", "good"}, templateConfig("my")},
		{"type with the name of a built-in one", []string{"article"}, templateConfig("article")},
		{"template for a built-in type", []string{"book", "--template", "my"}, templateConfig("my")},
		{"template for a valid local type", []string{"good", "--template", "my"}, templateConfig("my")},
		{"template without a scaffold", []string{"book", "--template", "plain"}, templateConfig("plain")},
		{"both", []string{"my", "--template", "other"}, templateConfig("my") + templateConfig("other")},
		{"both, not in the order of the paths", []string{"other", "--template", "my"}, templateConfig("my") + templateConfig("other")},
		{"the same for both", []string{"my", "--template", "my"}, templateConfig("my")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			for _, name := range []string{"my", "other", "article"} {
				writeFiles(t, root, faultyTemplate(name))
			}
			writeFiles(t, root, localTemplate("templates/good"))
			writeFiles(t, root, map[string]string{
				"templates/plain/layout.yml": "{}\n", "templates/plain/pgm.yml": strayConfig,
				"full/pgm.yml": "mine\n", "full/layout.yml": "mine\n",
			})
			for _, target := range []struct {
				dir   string
				flags []string
			}{
				{"doc", nil}, {"doc", []string{"--dry-run"}},
				{"doc", []string{"--force"}}, {"doc", []string{"--force", "--overwrite"}},
				{"full", []string{"--force"}}, {"full", []string{"--force", "--dry-run"}},
				{"full", []string{"--force", "--overwrite"}}, {"full", []string{"--force", "--overwrite", "--dry-run"}},
			} {
				args := slices.Concat(tc.args[:1], []string{target.dir}, tc.args[1:], target.flags)
				wantOutput(t, refused(t, root, ExitUser, args), tc.want)
			}
			wantOutput(t, refused(t, root, ExitUser, slices.Concat(tc.args, []string{"--name", "named"})), tc.want)
		})
	}
}

// Doc 09, "Errors of pgm init": a usage error comes first, and then this error hides the E-INIT-*
// codes.
func TestInitTemplateConfigOrder(t *testing.T) {
	const scaffold = "templates/my/scaffold/"
	for _, tc := range []struct {
		name    string
		args    []string
		prepare func(t *testing.T, root string)
		usage   string // regular expression for the message; empty: the error of this task
	}{
		{name: "layout.yml in scaffold", args: []string{"my", "doc"}, usage: `layout\.yml`,
			prepare: func(t *testing.T, root string) {
				writeFiles(t, root, map[string]string{scaffold + "layout.yml": "{}\n"})
			}},
		{name: "faulty template, styles.yml in the scaffold of the type", args: []string{"good", "doc", "--template", "my"}, usage: `styles\.yml`,
			prepare: func(t *testing.T, root string) {
				writeFiles(t, root, map[string]string{"templates/good/scaffold/styles.yml": "{}\n"})
			}},
		{name: "no scaffold/pgm.yml", args: []string{"my", "doc"}, usage: `scaffold/pgm\.yml`,
			prepare: func(t *testing.T, root string) {
				if err := os.Remove(filepath.Join(root, filepath.FromSlash(scaffold), "pgm.yml")); err != nil {
					t.Fatal(err)
				}
			}},
		{name: "unknown template", args: []string{"my", "doc", "--template", "nope"}, usage: "nope"},
		{name: "unknown language", args: []string{"my", "doc", "--lang", "xx"}, usage: "xx"},
		{name: "invalid name", args: []string{"my", "doc", "--name", "a/b"}, usage: "a/b"},
		{name: "overwrite without force", args: []string{"my", "doc", "--overwrite"}, usage: "--force"},

		{name: "directory that is not empty", args: []string{"my", "full"}},
		{name: "directory that is a file", args: []string{"my", "full/x"}},
		{name: "directory below a file", args: []string{"my", "full/x/doc"}},
		{name: "a directory where a file is needed", args: []string{"my", "full", "--force"},
			prepare: func(t *testing.T, root string) { writeFiles(t, root, map[string]string{"full/refs.bib/x": ""}) }},
		{name: "unreadable file in the scaffold", args: []string{"my", "doc"},
			prepare: func(t *testing.T, root string) { linkIn(t, root, map[string]string{scaffold + "broken.md": "missing"}) }},
		{name: "unreadable layout.yml of the other template", args: []string{"my", "doc", "--template", "unreadable"},
			prepare: func(t *testing.T, root string) {
				writeFiles(t, root, map[string]string{"templates/unreadable/layout.yml/x": ""})
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeFiles(t, root, faultyTemplate("my"))
			writeFiles(t, root, localTemplate("templates/good"))
			writeFiles(t, root, map[string]string{"full/x": "mine\n"})
			if tc.prepare != nil {
				tc.prepare(t, root)
			}
			for _, args := range [][]string{tc.args, append(slices.Clone(tc.args), "--dry-run")} {
				if tc.usage == "" {
					wantOutput(t, refused(t, root, ExitUser, args), templateConfig("my"))
				} else if message := usageRefused(t, root, args...); !regexp.MustCompile(tc.usage).MatchString(message) {
					t.Errorf("pgm init %q: the message does not match %q:\n%s", args, tc.usage, message)
				}
			}
		})
	}
}

// Any entry with the name counts, and it is never read.
func TestTemplateConfigEntries(t *testing.T) {
	file := func(data string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { writeFile(t, filepath.Join(dir, "pgm.yml"), data) }
	}
	link := func(target string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { linkIn(t, dir, map[string]string{"pgm.yml": target}) }
	}
	for _, tc := range []struct {
		name   string
		create func(t *testing.T, dir string)
	}{
		{"empty", file("")},
		{"valid", file("language: en\ncontent: [main.md]\n")},
		{"invalid YAML", file("a: [\n\tb")},
		{"not UTF-8", file("\xff\x00")},
		{"directory", func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "pgm.yml"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"broken link", link("missing")},
		{"link to a file", link("scaffold/pgm.yml")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeFiles(t, root, localTemplate("templates/my"))
			writeFiles(t, root, map[string]string{"pgm.yml": usesMy, "main.md": "# Main\n"})
			tc.create(t, filepath.Join(root, "templates", "my"))
			wantConfigErrors(t, root, ".", templateConfig("my"))
			for _, args := range [][]string{{"my", "doc"}, {"article", "doc", "--template", "my"}} {
				wantOutput(t, refused(t, root, ExitUser, args), templateConfig("my"))
			}
		})
	}
}

// Doc 04: the error is reported with the other configuration and locale errors and hides none of
// them, in the order of doc 09. It is not reported when the template is not known.
func TestTemplateConfigWithOtherErrors(t *testing.T) {
	const unknown = "E-CFG-UNKNOWN-KEY"
	my := templateConfig("my")
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"project files and locale", map[string]string{
			"layout.yml": "nope: 1\n", "styles.yml": "nope: 1\n", "locales/en.yml": "nope: 1\n",
		}, messageAt("layout.yml:1:1", unknown) + messageAt("locales/en.yml:1:1", unknown) + messageAt("styles.yml:1:1", unknown) + my},
		{"files of the template", map[string]string{
			"templates/my/layout.yml": "nope: 1\n", "templates/my/styles.yml": "nope: 1\n",
		}, messageAt("templates/my/layout.yml:1:1", unknown) + my + messageAt("templates/my/styles.yml:1:1", unknown)},
		// These errors are found only after the project and the template are merged.
		{"merged styles", map[string]string{
			"styles.yml":              "styles:\n  x: {based_on: nope}\n",
			"templates/my/styles.yml": "styles:\n  y: {based_on: nope}\n",
		}, messageAt("styles.yml:2:7", "E-CFG-PARENT") + my + messageAt("templates/my/styles.yml:2:7", "E-CFG-PARENT")},
		{"merged numbering", map[string]string{
			"templates/my/layout.yml": "numbering:\n  figure: { pattern: \"{x}\" }\n",
		}, messageAt("templates/my/layout.yml:2:22", "E-CFG-PATTERN") + my},

		{"missing content file", map[string]string{
			"pgm.yml": "language: en\ntemplate: my\ncontent: [gone.md]\n",
		}, messageAt("pgm.yml:3:1", "E-PRJ-MISSING-FILE") + my},
		{"content file in build", map[string]string{
			"pgm.yml": "language: en\ntemplate: my\ncontent: [build/main.md]\n",
		}, messageAt("pgm.yml:3:1", "E-PRJ-BUILD-PATH") + my},
		{"invalid output name", map[string]string{
			"pgm.yml": usesMy + "output: { file: a/b.pdf }\n",
		}, `pgm\.yml:4:\d+: error E-CFG-VALUE: [^\n]+\n` + my},
		{"unknown language", map[string]string{
			"pgm.yml": "language: xx\ntemplate: my\ncontent: [main.md]\n",
		}, `pgm\.yml:1:\d+: error E-I18N-LANG: [^\n]+\n` + my},
		// Content files are not read when the configuration has errors (doc 01, Error policy).
		{"error in a content file", map[string]string{"main.md": "See {@fig:gone}.\n"}, my},

		{"unknown key in pgm.yml", map[string]string{"pgm.yml": usesMy + "nope: 1\n"}, messageAt("pgm.yml:4:1", unknown)},
		{"unknown key in pgm.yml and in layout.yml", map[string]string{
			"pgm.yml": usesMy + "nope: 1\n", "layout.yml": "nope: 1\n",
		}, messageAt("layout.yml:1:1", unknown) + messageAt("pgm.yml:4:1", unknown)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := faultyProject(t, tc.files)
			wantConfigErrors(t, filepath.Dir(dir), dir, tc.want)
		})
	}
}

// Doc 04, Project error codes: a template directory that cannot be searched may have a pgm.yml. init
// keeps its own errors for a template that it cannot read (doc 09).
func TestTemplateConfigUnknown(t *testing.T) {
	notRoot(t)
	noTypst(t)
	const unread = `templates/my/pgm\.yml: error E-CFG-READ: [^\n]+ \(hint: check the permissions of the template directory\)\n`
	dir := faultyProject(t, map[string]string{"layout.yml": "nope: 1\n"})
	chmod(t, filepath.Join(dir, "templates", "my"), 0o600)
	want := messageAt("layout.yml:1:1", "E-CFG-UNKNOWN-KEY") + unread
	for _, command := range []string{"check", "build", "fonts"} {
		code, stdout, stderr := run([]string{command, dir}, testVersion)
		if code != ExitUser || stdout != "" || exists(filepath.Join(dir, "build")) {
			t.Errorf("pgm %s: exit code = %d, want %d; stdout = %q, want empty; build/ may not exist", command, code, ExitUser, stdout)
		}
		wantOutput(t, stderr, want)
	}

	chdir(t, dir)
	code, stdout, stderr := run([]string{"init", "article", "new", "--template", "my"}, testVersion)
	if code != ExitUser || stdout != "" || exists("new") {
		t.Errorf("pgm init: exit code = %d, want %d; stdout = %q, want empty; nothing may be created", code, ExitUser, stdout)
	}
	wantOutput(t, stderr, `templates/my/layout\.yml: error E-INIT-WRITE: [^\n]+\n`)
}

// Doc 11, Templates: scaffold/pgm.yml, built-in templates and templates that the project does not
// use do not count.
func TestTemplateConfigNotReported(t *testing.T) {
	const content = "language: en\ncontent: [main.md]\n"
	valid := localTemplate("templates/my")
	for _, tc := range []struct {
		name, config string
		files        []map[string]string
	}{
		{"only scaffold/pgm.yml", usesMy, []map[string]string{valid}},
		{"pgm.yml in another directory of the template", usesMy, []map[string]string{valid, {"templates/my/examples/pgm.yml": strayConfig}}},
		{"pgm.yml in templates", usesMy, []map[string]string{valid, {"templates/pgm.yml": strayConfig}}},
		{"built-in template", content + "template: article\n", nil},
		{"another faulty template", usesMy, []map[string]string{valid, faultyTemplate("other")}},
		{"built-in template and a faulty local one", content + "template: article\n", []map[string]string{faultyTemplate("book")}},
		{"no template", content, []map[string]string{faultyTemplate("article")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"pgm.yml": tc.config, "main.md": "# Main\n"}
			for _, more := range tc.files {
				for name, data := range more {
					files[name] = data
				}
			}
			dir := newProject(t, files)
			wantChecked(t, dir)
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			if stderr := build(t, ExitOK, "--typst-path", bin, dir); strings.Contains(stderr, "E-") {
				t.Errorf("pgm build: stderr:\n%s", stderr)
			}
		})
	}
}

// The same for init, which looks for templates only in the current directory.
func TestInitTemplateConfigNotReported(t *testing.T) {
	root := newCwd(t)
	writeFiles(t, root, localTemplate("templates/good"))
	writeFiles(t, root, faultyTemplate("my"))
	for name, data := range faultyTemplate("article") {
		writeFile(t, filepath.Join(root, "target", filepath.FromSlash(name)), data)
	}
	for _, args := range [][]string{
		{"good", "local"},
		{"article", "built-in"},
		{"article", "local-template", "--template", "good"},
		{"article", "target", "--force"},
	} {
		initOK(t, args...)
		if !isFile(filepath.Join(root, args[1], "layout.yml")) {
			t.Errorf("pgm init %q did not create the project", args)
		}
	}
}

// Doc 09, Environment commands: fonts prints config errors before it locates Typst.
func TestFontsTemplateConfig(t *testing.T) {
	dir := faultyProject(t, nil)
	noTypst(t)
	code, stdout, stderr := run([]string{"fonts", dir}, testVersion)
	if code != ExitUser || stdout != "" {
		t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
	}
	wantOutput(t, stderr, templateConfig("my"))
}

// Doc 09, Environment commands: doctor does not print config errors, and its exit code depends
// only on Typst.
func TestDoctorTemplateConfig(t *testing.T) {
	const notChecked = "font dirs: not checked, run \"pgm check\"\n"
	home := t.TempDir()
	t.Run("usable Typst", func(t *testing.T) {
		bin := fakeTypst(t, typst.PinnedTypstVersion, "")
		onPath(t, bin)
		t.Setenv("PGM_HOME", home)
		chdir(t, faultyProject(t, nil))
		checkDoctor(t, doctorHead(home)+"typst: "+typst.PinnedTypstVersion+" ("+bin+")\n"+notChecked)
	})
	t.Run("no Typst", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("the message for an unsupported platform is different; skipped on Windows")
		}
		noTypst(t)
		t.Setenv("PGM_HOME", home)
		chdir(t, faultyProject(t, nil))
		code, stdout, stderr := runDoctor(t)
		if want := doctorHead(home) + "typst: not usable\n" + notChecked; code != ExitEnv || stdout != want {
			t.Errorf("exit code = %d, want %d; stdout:\n%s\nwant:\n%s", code, ExitEnv, stdout, want)
		}
		wantOutput(t, stderr, `pgm: error E-TYPST-MISSING: [^\n]+\n`)
	})
}

// Doc 11, Order of work of pgm add: the template is not checked.
func TestAddTemplateConfig(t *testing.T) {
	files := faultyTemplate("my")
	files["pgm.yml"], files["main.md"] = contentConfig("main.md")+"template: my\n", "# Main\n"
	root := addProject(t, files)
	addOK(t, root, "chapter", "intro", "chapters/01-intro.md")
}
