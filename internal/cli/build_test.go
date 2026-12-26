package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// installHint matches the start of the hint of every environment error.
var installHint = regexp.QuoteMeta("(hint: install Typst " + typst.PinnedTypstVersion)

func TestBuildUsage(t *testing.T) {
	for _, args := range [][]string{
		{"build", "--no-such-flag", plainProject},
		{"build", plainProject, "extra"},
		{"build", "--typst-path"},
	} {
		code, _, stderr := run(args, testVersion)
		if code != ExitUsage || !strings.Contains(stderr, "Usage") {
			t.Errorf("%q: exit code = %d, want %d with the usage text\nstderr:\n%s", args, code, ExitUsage, stderr)
		}
	}
	if _, stdout, _ := run([]string{"help"}, testVersion); !regexp.MustCompile(`(?m)^\s+build\s`).MatchString(stdout) {
		t.Errorf("help does not list build:\n%s", stdout)
	}
}

// Without a usable Typst a valid project gives exit code 3 and the install
// hint (doc 09), and nothing is compiled.
func TestBuildEnvironmentErrors(t *testing.T) {
	tests := []struct {
		name string
		code string
		// setup returns the flags, and the fake that must not compile or "".
		setup func(t *testing.T) (flags []string, fake string)
	}{
		{"Typst is missing", typst.CodeMissing, func(t *testing.T) ([]string, string) {
			noTypst(t)
			return nil, ""
		}},
		{"wrong version in PATH", typst.CodeVersion, func(t *testing.T) ([]string, string) {
			bin := fakeTypst(t, otherVersion, "")
			onPath(t, bin)
			return nil, bin
		}},
		{"wrong version in --typst-path", typst.CodeVersion, func(t *testing.T) ([]string, string) {
			onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
			bin := fakeTypst(t, otherVersion, "")
			return []string{"--typst-path", bin}, bin
		}},
		// A good Typst in PATH must not replace the one the user named.
		{"--typst-path does not exist", typst.CodeMissing, func(t *testing.T) ([]string, string) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			onPath(t, bin)
			return []string{"--typst-path", filepath.Join(t.TempDir(), "typst")}, bin
		}},
		{"--typst-path is a directory", typst.CodeMissing, func(t *testing.T) ([]string, string) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			onPath(t, bin)
			return []string{"--typst-path", t.TempDir()}, bin
		}},
		{"--typst-path is not executable", typst.CodeMissing, func(t *testing.T) ([]string, string) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			onPath(t, bin)
			plain := filepath.Join(t.TempDir(), "typst")
			writeFile(t, plain, "#!/bin/sh\n")
			return []string{"--typst-path", plain}, bin
		}},
		// The flag allows another version, not a missing binary.
		{"missing with --allow-typst-mismatch", typst.CodeMissing, func(t *testing.T) ([]string, string) {
			noTypst(t)
			return []string{"--allow-typst-mismatch"}, ""
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyProject(t, plainProject)
			flags, fake := tc.setup(t)
			stderr := build(t, ExitEnv, append(flags, dir)...)
			wantOutput(t, stderr, `pgm: error `+tc.code+`: .+ `+installHint+`.*\)\n`)
			if fake != "" && compileArgs(t, fake) != nil {
				t.Error("Typst was run to compile")
			}
			if isFile(filepath.Join(dir, "build", "plain-bg.pdf")) {
				t.Error("there is a PDF")
			}
		})
	}
}

// --typst-path wins over $PGM_HOME/bin and PATH (doc 08).
func TestBuildTypstPath(t *testing.T) {
	dir := copyProject(t, plainProject)
	explicit := fakeTypst(t, typst.PinnedTypstVersion, "")
	inPath := fakeTypst(t, typst.PinnedTypstVersion, "")
	inHome := fakeTypst(t, typst.PinnedTypstVersion, "")
	home := t.TempDir()
	if err := os.Symlink(filepath.Dir(inHome), filepath.Join(home, "bin")); err != nil {
		t.Fatal(err)
	}
	chdir(t, filepath.Dir(explicit))

	tests := []struct {
		name  string
		home  string
		flags []string
		want  string
	}{
		{"flag", home, []string{"--typst-path", explicit}, explicit},
		{"flag relative to the current directory", home, []string{"--typst-path", "typst"}, explicit},
		{"PGM_HOME", home, nil, inHome},
		{"PATH", t.TempDir(), nil, inPath},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			onPath(t, inPath)
			t.Setenv("PGM_HOME", tc.home)
			for _, bin := range []string{explicit, inPath, inHome} {
				if err := os.RemoveAll(filepath.Join(filepath.Dir(bin), "args")); err != nil {
					t.Fatal(err)
				}
			}
			build(t, ExitOK, append(tc.flags, dir)...)
			for _, bin := range []string{explicit, inPath, inHome} {
				if ran := compileArgs(t, bin) != nil; ran != (bin == tc.want) {
					t.Errorf("%s was run: %t, want %t", bin, ran, bin == tc.want)
				}
			}
		})
	}
}

// Without PGM_HOME the home directory is ~/.pgm (D-42), also for the build.
func TestBuildFindsTypstInDefaultHome(t *testing.T) {
	inPath, inHome := fakeTypst(t, typst.PinnedTypstVersion, ""), fakeTypst(t, typst.PinnedTypstVersion, "")
	onPath(t, inPath)
	user := t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv("PGM_HOME", "")
	if err := os.Mkdir(filepath.Join(user, ".pgm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(inHome), filepath.Join(user, ".pgm", "bin")); err != nil {
		t.Fatal(err)
	}
	build(t, ExitOK, copyProject(t, plainProject))
	if compileArgs(t, inHome) == nil || compileArgs(t, inPath) != nil {
		t.Error("the build did not use ~/.pgm/bin/typst")
	}
}

func TestBuildAllowTypstMismatch(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		wantWarning   bool
	}{
		{"other version", otherVersion, true},
		{"pinned version", typst.PinnedTypstVersion, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyProject(t, plainProject)
			bin := fakeTypst(t, tc.version, "")
			stderr := build(t, ExitOK, "--allow-typst-mismatch", "--typst-path", bin, dir)
			if tc.wantWarning {
				wantOutput(t, stderr, `pgm: warning W-TYPST-VERSION: .*`+regexp.QuoteMeta(otherVersion)+`.* `+installHint+`.*\)\n`)
			} else if stderr != "" {
				t.Errorf("stderr = %q, want nothing", stderr)
			}
			if !isFile(filepath.Join(dir, "build", "plain-bg.pdf")) {
				t.Error("the build did not continue to a PDF")
			}
		})
	}
}

// The configuration reaches the command line of doc 08, "Running Typst".
func TestBuildInvocation(t *testing.T) {
	const config = "language: bg\ncontent: [main.md]\n"
	tests := []struct {
		name, config string
		want         []string // between "--creation-timestamp 0" and the input
		output       string
	}{
		{"defaults", config, []string{"--font-path", "fonts"}, "build/document.pdf"},
		{"all set", config + "fonts: { paths: [a, /b c], ignore_system: true }\noutput: { file: out.pdf, pdf_standard: a-2b }\n",
			[]string{"--font-path", "a", "--font-path", "/b c", "--ignore-system-fonts", "--pdf-standard", "a-2b"}, "build/out.pdf"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": tc.config, "main.md": "текст\n"})
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			build(t, ExitOK, "--typst-path", bin, dir)
			want := append([]string{"--color", "never", "compile", "--root", dir, "--creation-timestamp", "0"}, tc.want...)
			want = append(want, "build/main.typ", tc.output)
			if got := compileArgs(t, bin); !slices.Equal(got, want) {
				t.Errorf("arguments:\n got %q\nwant %q", got, want)
			}
		})
	}
}

// noFontMessage matches the message for a Typst that finds no font (doc 10).
var noFontMessage = `pgm: error E-FONT-NONE: .+ ` + regexp.QuoteMeta("(hint: add font files to a directory in fonts.paths, "+
	"set fonts.ignore_system: false, or install the official Typst "+typst.PinnedTypstVersion+")") + `\n`

// Typst messages are reported at the Markdown file and line (doc 01, error
// policy). No plain text gives a Typst error, so the fake reports one at the
// generated line of a word.
func TestBuildMapsTypstMessages(t *testing.T) {
	files := map[string]string{
		"pgm.yml":        "language: en\ncontent: [main.md, chapters/01.md]\n",
		"main.md":        "---\nabstract: T\n---\nfirst\n\nALPHA text\n",
		"chapters/01.md": "one\n\ntwo\n\n\nBETA text\n",
	}
	const lineOf = `line=$(grep -n %WORD% build/body.typ | head -n 1 | cut -d: -f1)
`
	fail := func(word, stderr string) string {
		return strings.ReplaceAll(lineOf, "%WORD%", word) + "cat >&2 <<EOF\n" + stderr + "\nEOF\nexit 1"
	}
	const inBody = "\n  ┌─ build/body.typ:$line:3\n  │\n1 │ x\n  │ ^\n"
	tests := []struct {
		name      string
		onCompile string
		wantCode  int
		want      string // regular expression for the whole output
	}{
		{
			name:      "first file, one hint",
			onCompile: fail("ALPHA", "error: some problem"+inBody+"  = hint: some advice\n"),
			wantCode:  ExitUser,
			want:      `main\.md:6: error E-TYPST-COMPILE: some problem \(hint: some advice\)\n`,
		},
		{
			name:      "second file, several hints",
			onCompile: fail("BETA", "error: some problem"+inBody+"  = hint: one\n  = hint: two\n  = hint: three\n"),
			wantCode:  ExitUser,
			want:      `chapters/01\.md:6: error E-TYPST-COMPILE: some problem \(hint: one; two; three\)\n`,
		},
		{
			name: "in the library, through the trace",
			onCompile: fail("BETA", "error: some problem\n  ┌─ build/pgm.typ:2:36\n\n"+
				"  while calling \\`pm-x\\` at build/pgm.typ:9:1\n    pm-x()\n"+
				"  while calling \\`pm-p\\` at build/body.typ:$line:1\n    pm-p(\"body\")[BETA]\n"+
				"  while including \\`body.typ\\` at build/main.typ:4:1\n    include \"body.typ\"\n"),
			wantCode: ExitUser,
			want:     `chapters/01\.md:6: error E-TYPST-COMPILE: some problem\n`,
		},
		{
			name:      "in the library, without a frame in body.typ",
			onCompile: fail("BETA", "error: some problem\n  ┌─ build/pgm.typ:2:36\n"),
			wantCode:  ExitUser,
			want:      `build/pgm\.typ:2:37: error E-TYPST-COMPILE: some problem\n`,
		},
		{
			name:      "in main.typ",
			onCompile: fail("ALPHA", "error: some problem\n  ┌─ build/main.typ:2:0\n"),
			wantCode:  ExitUser,
			want:      `build/main\.typ:2:1: error E-TYPST-COMPILE: some problem\n`,
		},
		{
			name:      "line of body.typ that is not in the source map",
			onCompile: fail("ALPHA", "error: some problem\n  ┌─ build/body.typ:9999:4\n"),
			wantCode:  ExitUser,
			want:      `build/body\.typ:9999:5: error E-TYPST-COMPILE: some problem\n`,
		},
		{
			name:      "without a location",
			onCompile: fail("ALPHA", "error: some problem\n  = hint: some advice\n"),
			wantCode:  ExitUser,
			want:      `pgm: error E-TYPST-COMPILE: some problem \(hint: some advice\)\n`,
		},
		{
			name:      "usage error of Typst",
			onCompile: "echo 'error: invalid value' >&2\nexit 2",
			wantCode:  ExitUser,
			want:      `pgm: error E-TYPST-COMPILE: invalid value\n`,
		},
		{
			name:      "warning of a successful run",
			onCompile: strings.Replace(fail("ALPHA", "warning: some oddity"+inBody), "\nexit 1", "", 1),
			wantCode:  ExitOK,
			want:      `main\.md:6: warning W-TYPST-COMPILE: some oddity\n`,
		},
		{
			name:      "missing font",
			onCompile: strings.Replace(fail("ALPHA", "warning: unknown font family: no such font"+inBody), "\nexit 1", "", 1),
			wantCode:  ExitOK,
			want:      `main\.md:6: warning W-FONT-MISSING: .*no such font.*\n`,
		},
		{
			name:      "no usable font",
			onCompile: fail("ALPHA", "error: assertion failed: pgm: no usable font\n  ┌─ build/pgm.typ:9:10\n"),
			wantCode:  ExitUser,
			want:      noFontMessage,
		},
		{
			// Only the assertion of the library has this meaning.
			name:      "text of the font assertion in the document",
			onCompile: fail("ALPHA", "error: assertion failed: pgm: no usable font"+inBody),
			wantCode:  ExitUser,
			want:      `main\.md:6: error E-TYPST-COMPILE: assertion failed: pgm: no usable font\n`,
		},
		{
			name:      "failure without a diagnostic",
			onCompile: "printf 'thread panicked\\n  at line 5\\n' >&2\nexit 101",
			wantCode:  ExitUser,
			want:      `pgm: error E-TYPST-COMPILE: typst failed with exit code 101: thread panicked at line 5\n`,
		},
		{
			name:      "failure without output",
			onCompile: "exit 7",
			wantCode:  ExitUser,
			want:      `pgm: error E-TYPST-COMPILE: typst failed with exit code 7\b.*\n`,
		},
		{
			// Whether the warning is also printed by itself is not defined.
			name:      "failure with only a warning",
			onCompile: fail("ALPHA", "warning: some oddity"+inBody),
			wantCode:  ExitUser,
			want: `(main\.md:6: warning W-TYPST-COMPILE: some oddity\n)?` +
				`pgm: error E-TYPST-COMPILE: typst failed with exit code 1: warning: some oddity .*\n`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, files)
			stderr := build(t, tc.wantCode, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, tc.onCompile), dir)
			wantOutput(t, stderr, tc.want)
		})
	}
}

// A Typst that cannot be started after the version check is an internal
// error (doc 09). This one removes itself when it prints its version.
func TestBuildTypstCannotStart(t *testing.T) {
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	script := "#!/bin/sh\nrm \"$0\"\necho 'typst " + typst.PinnedTypstVersion + "'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if stderr := build(t, ExitInternal, "--typst-path", bin, copyProject(t, plainProject)); stderr == "" {
		t.Error("no message")
	}
}

// Content that cannot be emitted stops the build before Typst is located
// (doc 08, INV-BE-8). The tasks that add
// inline code (031) and block quotes must replace the nodes used here.
func TestBuildUnsupportedContent(t *testing.T) {
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [z.md, a.md]\n",
		"z.md":    "text\n\nsome `code`\n",
		"a.md":    "> quote\n\ntext\n",
	})
	const unsupported = `: error E-EMIT-UNSUPPORTED: .+ \(hint: remove it; this version of pgm cannot output it yet\)\n`
	const want = `z\.md:3:6` + unsupported + `a\.md:1:1` + unsupported // document order

	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	wantOutput(t, build(t, ExitUser, "--typst-path", bin, dir), want)
	if compileArgs(t, bin) != nil {
		t.Error("Typst was run")
	}
	noTypst(t)
	wantOutput(t, build(t, ExitUser, dir), want)

	if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
		t.Errorf("pgm check: exit code = %d, stderr = %q; it does not emit", code, stderr)
	}
}

// A failing check stops the build with the messages of `pgm check`; Typst is
// neither needed nor run.
func TestBuildStopsAfterFailedCheck(t *testing.T) {
	for _, name := range []string{"multi-errors", "doc-errors", "no-config"} {
		t.Run(name, func(t *testing.T) {
			dir := copyProject(t, projectFixture(name))
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			_, _, want := run([]string{"check", dir}, testVersion)
			if got := build(t, ExitUser, "--typst-path", bin, dir); got != want {
				t.Errorf("messages differ from pgm check\ngot:\n%s\nwant:\n%s", got, want)
			}
			noTypst(t)
			build(t, ExitUser, dir)
			if compileArgs(t, bin) != nil {
				t.Error("Typst was run")
			}
		})
	}
}

func TestBuildWritesOnlyUnderBuild(t *testing.T) {
	dir := copyProject(t, plainProject)
	before := readTree(t, filepath.Dir(dir))
	cwd := t.TempDir()
	chdir(t, cwd)
	build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir)

	after := readTree(t, filepath.Dir(dir))
	var added []string
	for name, data := range after {
		if old, ok := before[name]; !ok {
			added = append(added, name)
		} else if old != data {
			t.Errorf("%s was changed", name)
		}
	}
	slices.Sort(added)
	want := []string{
		"project/build/body.typ", "project/build/main.typ", "project/build/pgm.typ",
		"project/build/plain-bg.pdf", "project/build/resolved.typ", "project/build/sourcemap.json",
	}
	if len(after) != len(before)+len(added) || !slices.Equal(added, want) {
		t.Errorf("new files:\n got %q\nwant %q", added, want)
	}
	if files := readTree(t, cwd); len(files) != 0 {
		t.Errorf("files written to the current directory: %v", files)
	}
}

// The hints for the output name (doc 04, "Output name").
const (
	outputFileHint = `use a file name such as report.pdf, without control characters and at most 255 bytes long; the file is always written to build/`
	outputNameHint = `use a name without "/", "\" or control characters and at most 251 bytes long, or set output.file`
)

// The output name is one file name (doc 04, "Output name"). `pgm check` reports
// the same; all invalid forms are tested in internal/project.
func TestBuildRejectsOutputOutsideBuild(t *testing.T) {
	elsewhere := filepath.ToSlash(filepath.Join(t.TempDir(), "x.pdf"))
	for _, tc := range []struct{ name, config, pos, hint string }{
		{"parent directory", "output: { file: ../x.pdf }\n", "3:11", outputFileHint},
		{"above the project", "output: { file: a/../../../x.pdf }\n", "3:11", outputFileHint},
		{"absolute path", "output: { file: " + elsewhere + " }\n", "3:11", outputFileHint},
		{"generated file", "output: { file: main.typ }\n", "3:11", outputFileHint},
		{"default from name", "name: ../../x\n", "3:1", outputNameHint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md]\n" + tc.config, "main.md": "text\n",
			})
			before := readTree(t, filepath.Dir(dir))
			want := `pgm\.yml:` + tc.pos + `: error E-CFG-VALUE: .+ ` + regexp.QuoteMeta("(hint: "+tc.hint+")") + `\n`

			code, _, stderr := run([]string{"check", dir}, testVersion)
			if code != ExitUser {
				t.Errorf("pgm check: exit code = %d, want %d", code, ExitUser)
			}
			wantOutput(t, stderr, want)

			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			wantOutput(t, build(t, ExitUser, "--typst-path", bin, dir), want)
			if compileArgs(t, bin) != nil {
				t.Error("Typst was run")
			}
			if after := readTree(t, filepath.Dir(dir)); !reflect.DeepEqual(before, after) {
				t.Errorf("files were written: %v", after)
			}
			if isFile(elsewhere) {
				t.Errorf("%s was written", elsewhere)
			}
		})
	}
}

// The part of INV-ARCH-1 owned by the command: neither the place of the
// project, nor the current directory, nor the date gets into build/.
func TestINV_ARCH_1(t *testing.T) {
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	first, second := copyProject(t, plainProject), copyProject(t, plainProject)
	build(t, ExitOK, "--typst-path", bin, first)

	chdir(t, second)
	t.Setenv("SOURCE_DATE_EPOCH", "1000000000")
	build(t, ExitOK, "--typst-path", bin)

	a, b := readTree(t, filepath.Join(first, "build")), readTree(t, filepath.Join(second, "build"))
	if !reflect.DeepEqual(a, b) {
		t.Errorf("two builds of the same project differ:\n%v\n---\n%v", a, b)
	}
}
