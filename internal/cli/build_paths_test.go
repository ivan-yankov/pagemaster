package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 054: pgm check and pgm build with an output name that cannot be used and
// with source files in build/ (doc 04, "Output name" and "Project error codes"; doc 11,
// "Referenced paths"; D-58). All forms of names and paths are tested in internal/project.

const buildPathHint = "move the file out of build/ and fix the path; pgm overwrites and deletes files there"

// snapshot returns everything below dir: the bytes of files, the targets of links, and
// directories. Unlike readTree it does not follow links.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			out[rel] = "directory"
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			out[rel] = "link to " + target
			return err
		default:
			data, err := os.ReadFile(path)
			out[rel] = "file " + string(data)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// wantUnchanged compares the tree with an earlier snapshot.
func wantUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	for name, data := range before {
		if now, ok := after[name]; !ok {
			t.Errorf("%q was removed", name)
		} else if now != data {
			t.Errorf("%q was changed from %.60q to %.60q", name, data, now)
		}
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			t.Errorf("%.60q was added", name)
		}
	}
}

// wantRejected checks that check and build both print want and exit with 1, and that the
// build neither changes a file below root nor runs Typst. arg names the project.
func wantRejected(t *testing.T, root, arg, want string) {
	t.Helper()
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	before := snapshot(t, root)
	for _, args := range [][]string{{"check", arg}, {"build", "--typst-path", bin, arg}} {
		code, stdout, stderr := run(args, testVersion)
		if code != ExitUser || stdout != "" {
			t.Errorf("pgm %s: exit code = %d, want %d; stdout = %q, want empty", args[0], code, ExitUser, stdout)
		}
		if !regexp.MustCompile(`^(?:` + want + `)$`).MatchString(stderr) {
			t.Errorf("pgm %s: stderr:\n%.300q\nwant:\n%s", args[0], stderr, want)
		}
		text := strings.TrimSuffix(stderr, "\n")
		if i := strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }); i >= 0 {
			t.Errorf("pgm %s: stderr has a raw control character at byte %d: %.300q", args[0], i, stderr)
		}
	}
	if compileArgs(t, bin) != nil {
		t.Error("Typst was run to compile")
	}
	wantUnchanged(t, before, snapshot(t, root))
}

// Regression, rows 1 and 2 of the task: a name with a control character or a line
// separator, or a name that is too long, is one line of output, and nothing is written.
func TestOutputNameRejected(t *testing.T) {
	names := map[string]string{
		// The message quotes the name with the character escaped.
		"130 Cyrillic letters": strings.Repeat("я", 130),
		"several rules":        `alfa/\n` + strings.Repeat("я", 130) + `\0bravo`,
	}
	for _, r := range []rune{0x00, '\n', '\r', '\t', 0x1B, 0x7F, 0x85, 0x2028, 0x2029, 0x01, 0x1F, 0x80, 0x9F} {
		names[fmt.Sprintf("%U", r)] = fmt.Sprintf(`alfa\u%04Xbravo`, r)
	}
	for name, value := range names {
		quoted := `"alfa\\[^" ]+bravo\.pdf"`
		switch name {
		case "130 Cyrillic letters":
			quoted = `"` + value + `\.pdf"`
		case "several rules":
			quoted = `"alfa/\\[^" ]+bravo\.pdf"`
		}
		for _, key := range []struct{ name, config, pos, hint string }{
			{"output.file", "output: { file: \"" + value + ".pdf\" }\n", "3:11", outputFileHint},
			{"name", "name: \"" + value + "\"\n", "3:1", outputNameHint},
		} {
			t.Run(key.name+" "+name, func(t *testing.T) {
				dir := newProject(t, map[string]string{
					"pgm.yml": "language: en\ncontent: [main.md]\n" + key.config, "main.md": "text\n",
					// Files of an earlier build.
					"build/body.typ": "old", "build/document.pdf": "old",
				})
				wantRejected(t, filepath.Dir(dir), dir, `pgm\.yml:`+key.pos+`: error E-CFG-VALUE: [^\n]*`+quoted+
					`[^\n]* `+regexp.QuoteMeta("(hint: "+key.hint+")")+`\n`)
			})
		}
	}
}

// Regression, row 3 of the task: a source file in build/, by its path or through a link,
// is an error before anything is written.
func TestSourceInBuildRejected(t *testing.T) {
	const (
		content = "language: en\ncontent: ['%s']\n"
		bib     = "language: en\ncontent: [main.md]\nbibliography: '%s'\n"
		csl     = "language: en\ncontent: [main.md]\nbibliography: refs.bib\nbibliography_style: '%s'\n"
	)
	for _, tc := range []struct {
		name, config, path, pos string
		links                   map[string]string // link to target, in the project
	}{
		{"content", content, "build/body.typ", "2:1", nil},
		{"content with a free name", content, "./build/x.md", "2:1", nil},
		{"content with the name of the PDF", content, "build/document.pdf", "2:1", nil},
		{"content, link to the file", content, "link.md", "2:1", map[string]string{"link.md": "build/body.typ"}},
		{"content, linked directory", content, "linked/body.typ", "2:1", map[string]string{"linked": "build"}},
		{"content, link through build", content, "link.md", "2:1",
			map[string]string{"link.md": "build/body.typ", "build/body.typ": "../x.md"}},
		{"content, linked directory and link through build", content, "linked/body.typ", "2:1",
			map[string]string{"linked": "build", "build/body.typ": "../x.md"}},
		{"content, link to a missing file", content, "link.md", "2:1", map[string]string{"link.md": "build/gone.md"}},
		{"content, missing", content, "build/gone.md", "2:1", nil},
		{"bibliography", bib, "build/bibliography.bib", "3:1", nil},
		{"bibliography with another name", bib, "build/refs.bib", "3:1", nil},
		{"bibliography, link to the file", bib, "link.bib", "3:1", map[string]string{"link.bib": "build/bibliography.bib"}},
		{"bibliography, linked directory", bib, "linked/bibliography.bib", "3:1", map[string]string{"linked": "build"}},
		{"bibliography, link through build", bib, "link.bib", "3:1",
			map[string]string{"link.bib": "build/bibliography.bib", "build/bibliography.bib": "../x.bib"}},
		{"bibliography, linked directory and link through build", bib, "linked/bibliography.bib", "3:1",
			map[string]string{"linked": "build", "build/bibliography.bib": "../x.bib"}},
		{"bibliography, missing", bib, "build/gone.bib", "3:1", nil},
		{"CSL file", csl, "build/bibliography.csl", "4:1", nil},
		{"CSL file with another name", csl, "build/own.csl", "4:1", nil},
		{"CSL file, link to the file", csl, "link.csl", "4:1", map[string]string{"link.csl": "build/bibliography.csl"}},
		{"CSL file, link through build", csl, "link.csl", "4:1",
			map[string]string{"link.csl": "build/bibliography.csl", "build/bibliography.csl": "../x.csl"}},
		{"CSL file, missing", csl, "build/gone.csl", "4:1", nil},
	} {
		// How the project is named, from the parent of its directory or from inside it.
		for _, place := range []struct {
			name, arg string
			inside    bool
		}{
			{"absolute", "", false}, {"dot", ".", true}, {"relative", "project", false}, {"symbolic link", "projectlink", false},
		} {
			t.Run(tc.name+"/"+place.name, func(t *testing.T) {
				dir := newProject(t, map[string]string{
					"pgm.yml": fmt.Sprintf(tc.config, tc.path), "main.md": citedAndPrinted, "refs.bib": threeBooks,
					"build/body.typ": "my text\n", "build/x.md": "my text\n", "build/document.pdf": "my text\n",
					"build/bibliography.bib": threeBooks, "build/refs.bib": threeBooks,
					"build/bibliography.csl": "<style/>", "build/own.csl": "<style/>",
					"x.md": "my text\n", "x.bib": threeBooks, "x.csl": bibTestdata(t, "own.csl"),
				})
				root := filepath.Dir(dir)
				links := map[string]string{filepath.Join(root, "projectlink"): "project"}
				for link, target := range tc.links {
					// A link in build/ takes the place of the file written above.
					if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(link))); err != nil {
						t.Fatal(err)
					}
					links[filepath.Join(dir, filepath.FromSlash(link))] = filepath.FromSlash(target)
				}
				for link, target := range links {
					if err := os.Symlink(target, link); err != nil {
						t.Skipf("cannot create a symbolic link: %v", err)
					}
				}
				arg := place.arg
				switch {
				case arg == "":
					arg = dir
				case place.inside:
					chdir(t, dir)
				default:
					chdir(t, root)
				}
				wantRejected(t, root, arg, `pgm\.yml:`+tc.pos+`: error E-PRJ-BUILD-PATH: [^\n]*`+regexp.QuoteMeta(tc.path)+
					`[^\n]* `+regexp.QuoteMeta("(hint: "+buildPathHint+")")+`\n`)
			})
		}
	}
}

// Before the first build the error is the same, and build/ is not created.
func TestSourceInAbsentBuildRejected(t *testing.T) {
	for name, path := range map[string]string{
		"link to a missing file": "link.md", "through a link to the project": "ROOT/projectlink/build/gone.md",
	} {
		t.Run(name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"main.md": "text\n"})
			root := filepath.Dir(dir)
			for link, target := range map[string]string{
				filepath.Join(dir, "link.md"): filepath.Join("build", "gone.md"), filepath.Join(root, "projectlink"): "project",
			} {
				if err := os.Symlink(target, link); err != nil {
					t.Skipf("cannot create a symbolic link: %v", err)
				}
			}
			path := strings.ReplaceAll(path, "ROOT", filepath.ToSlash(root))
			writeFile(t, filepath.Join(dir, "pgm.yml"), "language: en\ncontent: ['"+path+"']\n")
			wantRejected(t, root, dir, `pgm\.yml:2:1: error E-PRJ-BUILD-PATH: [^\n]*`+regexp.QuoteMeta(path)+
				`[^\n]* `+regexp.QuoteMeta("(hint: "+buildPathHint+")")+`\n`)
		})
	}
}

// When build is a link, a source in its target that is reached by another path passes
// check, and build refuses the link itself (D-51). The source is not changed.
func TestSourceInTargetOfBuildLink(t *testing.T) {
	dir := newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [../target/body.typ]\n"})
	root := filepath.Dir(dir)
	writeFile(t, filepath.Join(root, "target", "body.typ"), "my text\n")
	if err := os.Symlink(filepath.Join("..", "target"), filepath.Join(dir, "build")); err != nil {
		t.Skipf("cannot create a symbolic link: %v", err)
	}
	before := snapshot(t, root)
	if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
		t.Errorf("pgm check: exit code = %d, want %d without messages\n%s", code, ExitOK, stderr)
	}
	stderr := build(t, ExitUser, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir)
	wantOutput(t, stderr, `build: error E-BUILD-WRITE: .+ \(hint: .+\)\n`)
	wantUnchanged(t, before, snapshot(t, root))
}

// The files that the first build writes are no obstacle to the second one, also with
// sources in directories whose names look like build/ and in a project named build.
func TestBuildTwice(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T) (flags []string)
	}{
		{"fake Typst", func(t *testing.T) []string {
			return []string{"--typst-path", fakeTypst(t, typst.PinnedTypstVersion, "")}
		}},
		{"real Typst", func(t *testing.T) []string { realTypst(t); return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags := tc.setup(t)
			root := t.TempDir()
			dir := filepath.Join(root, "build")
			for name, data := range map[string]string{
				"build/pgm.yml": "language: en\ncontent: [main.md, builds/x.md, chapters/build/x.md, ../other/build/x.md]\n" +
					"bibliography: chapters/build/refs.bib\nbibliography_style: builds/own.csl\nfonts: { ignore_system: true }\n",
				"build/styles.yml": serifStyles,
				"build/main.md":    citedAndPrinted, "build/builds/x.md": "bravo\n", "build/chapters/build/x.md": "charlie\n",
				"other/build/x.md": "delta\n", "build/chapters/build/refs.bib": threeBooks, "build/builds/own.csl": bibTestdata(t, "own.csl"),
			} {
				writeFile(t, filepath.Join(root, filepath.FromSlash(name)), data)
			}
			sources := snapshot(t, root)
			args := append(flags, dir)
			if stderr := build(t, ExitOK, args...); stderr != "" {
				t.Errorf("first build: messages:\n%s", stderr)
			}
			first := snapshot(t, root)
			if stderr := build(t, ExitOK, args...); stderr != "" {
				t.Errorf("second build: messages:\n%s", stderr)
			}
			if second := snapshot(t, root); !reflect.DeepEqual(first, second) {
				t.Error("the second build gives other files than the first")
			}
			for name, data := range sources {
				if first[name] != data {
					t.Errorf("the source %q was changed", name)
				}
			}
			if !isFile(filepath.Join(dir, "build", "document.pdf")) {
				t.Error("there is no PDF")
			}
		})
	}
}
