package cli

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 064: config files with a wrong name (doc 04, Misnamed config files; D-70).

const templateMy = "templates/my/"

// misnamed matches the one line for the file name: no position, a message that says that the file is
// not read, and the path of the right file.
func misnamed(name, right string) string {
	return regexp.QuoteMeta(name) + `: error E-PRJ-FILE-NAME: [^\n]*\bnot read\b[^\n]* ` +
		regexp.QuoteMeta(`(hint: did you mean "`+right+`"?)`) + `\n`
}

// The errors of allMisnamedFiles and misnamedTemplate, in the order of the output.
var (
	misnamedLayout     = misnamed("layout.yaml", "layout.yml")
	misnamedLocale     = misnamed("locales/en.yaml", "locales/en.yml")
	misnamedStyles     = misnamed("style.yml", "styles.yml") + misnamed("styles.yaml", "styles.yml")
	misnamedMyLayout   = misnamed(templateMy+"layout.yaml", templateMy+"layout.yml")
	misnamedMyStyles   = misnamed(templateMy+"style.yml", templateMy+"styles.yml") + misnamed(templateMy+"styles.yaml", templateMy+"styles.yml")
	misnamedInTemplate = misnamedMyLayout + misnamedMyStyles
)

// allMisnamedFiles are the project files with a wrong name.
func allMisnamedFiles() map[string]string {
	return map[string]string{"layout.yaml": "", "styles.yaml": "", "style.yml": "", "locales/en.yaml": ""}
}

// misnamedTemplate is the local template my with a file of each wrong name.
func misnamedTemplate() map[string]string {
	return withFiles(localTemplate("templates/my"), map[string]string{
		templateMy + "layout.yaml": "", templateMy + "styles.yaml": "", templateMy + "style.yml": "",
	})
}

// withFiles joins maps of files; the later ones win.
func withFiles(all ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, files := range all {
		for name, data := range files {
			out[name] = data
		}
	}
	return out
}

// Acceptance: each listed name is one error, whatever is in the file and also next to the file with
// the right name. The names in the template of the project count too.
func TestMisnamedFiles(t *testing.T) {
	base := map[string]string{"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": "# Main\n"}
	my := map[string]string{"pgm.yml": usesMy, "main.md": "# Main\n"}
	for _, tc := range []struct {
		name  string
		base  map[string]string
		files map[string]string
		links map[string]string
		want  string
	}{
		{"layout.yaml", base, map[string]string{"layout.yaml": "page: { size: a5 }\n"}, nil, misnamedLayout},
		{"styles.yaml", base, map[string]string{"styles.yaml": "styles: {}\n"}, nil, misnamed("styles.yaml", "styles.yml")},
		{"style.yml", base, map[string]string{"style.yml": "styles: {}\n"}, nil, misnamed("style.yml", "styles.yml")},
		{"locale", base, map[string]string{"locales/en.yaml": "names: { contents: MYTOC }\n"}, nil, misnamedLocale},
		{"locale of another set language", base, map[string]string{
			"pgm.yml": "language: bg\ncontent: [main.md]\n", "locales/bg.yaml": "", "locales/en.yaml": "",
		}, nil, misnamed("locales/bg.yaml", "locales/bg.yml")},
		{"all", base, allMisnamedFiles(), nil, misnamedLayout + misnamedLocale + misnamedStyles},
		{"content that is not valid", base, map[string]string{"layout.yaml": "a: [\n\xff"}, nil, misnamedLayout},
		{"next to the right files", base, withFiles(allMisnamedFiles(), map[string]string{
			"layout.yml": "{}\n", "styles.yml": "styles: {}\n", "locales/en.yml": "names: { contents: MYTOC }\n",
		}), nil, misnamedLayout + misnamedLocale + misnamedStyles},
		{"links to files", base, map[string]string{"real.yml": "", "locales/real": ""},
			map[string]string{"layout.yaml": "real.yml", "locales/en.yaml": "real"}, misnamedLayout + misnamedLocale},

		{"template, next to the right files", my, misnamedTemplate(), nil, misnamedInTemplate},
		{"template without the right files", my, map[string]string{templateMy + "styles.yaml": ""}, nil,
			misnamed(templateMy+"styles.yaml", templateMy+"styles.yml")},
		{"template with the name of a built-in one", base, map[string]string{
			"pgm.yml": "template: book\ncontent: [main.md]\n", "templates/book/layout.yaml": "",
		}, nil, misnamed("templates/book/layout.yaml", "templates/book/layout.yml")},
		{"template and project", my, withFiles(misnamedTemplate(), allMisnamedFiles()), nil,
			misnamedLayout + misnamedLocale + misnamedStyles + misnamedInTemplate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, withFiles(tc.base, tc.files))
			linkIn(t, dir, tc.links)
			wantInputErrors(t, dir, tc.want)
		})
	}
	t.Run("current directory", func(t *testing.T) {
		dir := newProject(t, withFiles(my, misnamedTemplate(), allMisnamedFiles()))
		chdir(t, dir)
		wantConfigErrors(t, filepath.Dir(dir), ".", misnamedLayout+misnamedLocale+misnamedStyles+misnamedInTemplate)
	})
}

// Acceptance: no other name, place or kind of entry is reported.
func TestMisnamedFilesNotReported(t *testing.T) {
	const config = "language: en\ncontent: [main.md]\n"
	for _, tc := range []struct {
		name, config string
		files        map[string]string
		links        map[string]string
	}{
		{"names outside the list", config, map[string]string{
			"style.yaml": "", "pgm.yaml": "", "layouts.yml": "", "layout.yml.bak": "", "locale/en.yaml": "", "locales/en.yaml.bak": "", "en.yaml": "",
		}, nil},
		{"locale of another language", config, map[string]string{"locales/bg.yaml": "", "locales/xx.yaml": ""}, nil},
		{"no language", "content: [main.md]\n", map[string]string{"locales/en.yaml": "", "locales/.yaml": ""}, nil},
		{"other directories", config, map[string]string{"sub/layout.yaml": "", "templates/layout.yaml": "", "locales/styles.yaml": ""}, nil},
		{"directories", config, map[string]string{"layout.yaml/x": "", "styles.yaml/x": "", "style.yml/x": "", "locales/en.yaml/x": ""}, nil},
		{"link to a directory", config, map[string]string{"real/x": ""}, map[string]string{"layout.yaml": "real"}},
		{"template that is not used", config + "template: article\n", misnamedTemplate(), nil},
		{"no template", config, misnamedTemplate(), nil},
		{"other places in the template", usesMy, withFiles(localTemplate("templates/my"), map[string]string{
			templateMy + "style.yaml": "", templateMy + "locales/en.yaml": "", templateMy + "sub/layout.yaml": "",
			templateMy + "scaffold/layout.yaml": "", templateMy + "scaffold/style.yml": "", templateMy + "layout.yaml/x": "",
		}), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, withFiles(tc.files, map[string]string{"pgm.yml": tc.config, "main.md": "# Main\n"}))
			linkIn(t, dir, tc.links)
			wantChecked(t, dir)
			if stderr := build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir); stderr != "" {
				t.Errorf("pgm build: stderr:\n%s", stderr)
			}
		})
	}
}

// Doc 04: the errors are reported with the other configuration errors and hide none of them. With an
// error in pgm.yml that hides the template and the language, only the project's own files count.
func TestMisnamedFilesWithOtherErrors(t *testing.T) {
	const unknown = "E-CFG-UNKNOWN-KEY"
	first := misnamedLayout + misnamedLocale
	last := misnamedStyles + misnamedInTemplate
	own := func(pgm string) string { return misnamedLayout + pgm + misnamedStyles }
	line := func(place, code string) string { return place + `: error ` + code + `: [^\n]+\n` }
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no content", map[string]string{"pgm.yml": "language: en\ntemplate: my\n"}, first + noContent(`pgm\.yml`) + last},
		{"missing content file", map[string]string{"pgm.yml": "language: en\ntemplate: my\ncontent: [gone.md]\n"},
			first + messageAt("pgm.yml:3:1", "E-PRJ-MISSING-FILE") + last},
		{"content file in build", map[string]string{"pgm.yml": "language: en\ntemplate: my\ncontent: [build/a.md]\n"},
			first + messageAt("pgm.yml:3:1", "E-PRJ-BUILD-PATH") + last},
		{"invalid output name", map[string]string{"pgm.yml": usesMy + "output: { file: a/b.pdf }\n"},
			first + line(`pgm\.yml:4:\d+`, "E-CFG-VALUE") + last},
		{"unknown language", map[string]string{"pgm.yml": "language: xx\ntemplate: my\ncontent: [main.md]\n", "locales/xx.yaml": ""},
			misnamedLayout + line(`pgm\.yml:1:\d+`, "E-I18N-LANG") + last},

		{"unknown key", map[string]string{"pgm.yml": usesMy + "nope: 1\n"}, own(messageAt("pgm.yml:4:1", unknown))},
		{"syntax error", map[string]string{"pgm.yml": usesMy + "name: [\n"}, own(line(`pgm\.yml(:\d+)*`, "E-CFG-SYNTAX"))},
		{"unknown template", map[string]string{"pgm.yml": "language: en\ntemplate: nope\ncontent: [main.md]\n"},
			own(messageAt("pgm.yml:2:1", "E-CFG-VALUE"))},

		{"files with the right names", map[string]string{"layout.yml": "nope: 1\n", "locales/en.yml": "nope: 1\n", "styles.yml": "nope: 1\n"},
			misnamedLayout + messageAt("layout.yml:1:1", unknown) + misnamedLocale + messageAt("locales/en.yml:1:1", unknown) +
				misnamedStyles + messageAt("styles.yml:1:1", unknown) + misnamedInTemplate},
		// Found only after the project and the template are merged.
		{"merged styles", map[string]string{"styles.yml": "styles:\n  x: {based_on: nope}\n"},
			first + misnamedStyles + messageAt("styles.yml:2:7", "E-CFG-PARENT") + misnamedInTemplate},
		{"pgm.yml in the template", map[string]string{templateMy + "pgm.yml": strayConfig},
			first + misnamedStyles + misnamedMyLayout + templateConfig("my") + misnamedMyStyles},
		// Content files are not read when the configuration has errors.
		{"errors in a content file", map[string]string{"main.md": "{gone}\n\xff"}, first + last},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, withFiles(misnamedTemplate(), allMisnamedFiles(), map[string]string{"pgm.yml": usesMy, "main.md": "# Main\n"}, tc.files))
			wantInputErrors(t, dir, tc.want)
		})
	}
}

// Doc 09, Environment commands: fonts prints the errors before it locates Typst; doctor prints none
// and does not check the font directories.
func TestMisnamedFilesInEnvironmentCommands(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"project", allMisnamedFiles(), misnamedLayout + misnamedLocale + misnamedStyles},
		{"template", misnamedTemplate(), misnamedInTemplate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, withFiles(localTemplate("templates/my"), map[string]string{"pgm.yml": usesMy, "main.md": "# Main\n"}, tc.files))
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			t.Run("fonts", func(t *testing.T) {
				noTypst(t)
				code, stdout, stderr := run([]string{"fonts", dir}, testVersion)
				if code != ExitUser || stdout != "" {
					t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
				}
				wantOutput(t, stderr, tc.want)
			})
			t.Run("doctor", func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("PGM_HOME", home)
				chdir(t, dir)
				checkDoctor(t, doctorHead(home)+"typst: "+typst.PinnedTypstVersion+" ("+bin+")\nfont dirs: not checked, run \"pgm check\"\n", "--typst-path", bin)
			})
		})
	}
}

// Doc 04: init and add do not check the names.
func TestMisnamedFilesInInitAndAdd(t *testing.T) {
	root := addProject(t, withFiles(misnamedTemplate(), allMisnamedFiles(), map[string]string{
		"pgm.yml": contentConfig("main.md") + "template: my\n", "main.md": "# Main\n",
	}))
	addOK(t, root, "chapter", "new", "chapters/01-new.md")
	initOK(t, "my", "doc")
	initOK(t, "article", "other", "--template", "my")
}
