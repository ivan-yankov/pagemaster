package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// runDoctor runs `pgm doctor` several times and checks that the output is
// always the same.
func runDoctor(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	args = append([]string{"doctor"}, args...)
	code, stdout, stderr = run(args, testVersion)
	for i := 0; i < 5; i++ {
		code2, stdout2, stderr2 := run(args, testVersion)
		if code2 != code || stdout2 != stdout || stderr2 != stderr {
			t.Fatalf("another run gives other output (INV-CLI-2):\n%s%s\nfirst:\n%s%s", stdout2, stderr2, stdout, stderr)
		}
	}
	return code, stdout, stderr
}

// doctorHead returns the first three lines of the report.
func doctorHead(home string) string {
	return "pgm: " + testVersion + "\nplatform: " + runtime.GOOS + "/" + runtime.GOARCH + "\npgm home: " + home + "\n"
}

const noProject = "font dirs: no project in this directory\n"

func checkDoctor(t *testing.T, wantStdout string, args ...string) {
	t.Helper()
	code, stdout, stderr := runDoctor(t, args...)
	if code != ExitOK || stderr != "" {
		t.Errorf("exit code = %d, want %d without messages\nstderr:\n%s", code, ExitOK, stderr)
	}
	if stdout != wantStdout {
		t.Errorf("stdout:\n%s\nwant:\n%s", stdout, wantStdout)
	}
}

// The three places where Typst is found, and the three forms of the line
// `pgm home:` (doc 08, doc 09).
func TestDoctorTypstAndHome(t *testing.T) {
	inPath := fakeTypst(t, typst.PinnedTypstVersion, "")
	usable := func(bin string) string {
		return "typst: " + typst.PinnedTypstVersion + " (" + bin + ")\n"
	}
	// setup sets PATH and empties the current directory.
	setup := func(t *testing.T) {
		onPath(t, inPath)
		chdir(t, t.TempDir())
	}
	installed := func(t *testing.T, home string) string {
		t.Helper()
		bin := filepath.Join(home, "bin", "typst")
		writeFile(t, bin, "#!/bin/sh\necho 'typst "+typst.PinnedTypstVersion+" (abcdef12)'\n")
		if err := os.Chmod(bin, 0o755); err != nil {
			t.Fatal(err)
		}
		return bin
	}

	t.Run("in PATH", func(t *testing.T) {
		setup(t)
		home := t.TempDir()
		t.Setenv("PGM_HOME", home)
		checkDoctor(t, doctorHead(home)+usable(inPath)+noProject)
	})
	t.Run("in PGM_HOME", func(t *testing.T) {
		setup(t)
		home := t.TempDir()
		t.Setenv("PGM_HOME", home)
		checkDoctor(t, doctorHead(home)+usable(installed(t, home))+noProject)
	})
	t.Run("in the default home", func(t *testing.T) {
		setup(t)
		user := t.TempDir()
		t.Setenv("PGM_HOME", "")
		t.Setenv("HOME", user)
		home := filepath.Join(user, ".pgm")
		checkDoctor(t, doctorHead(home)+usable(installed(t, home))+noProject)
	})
	t.Run("typst-path", func(t *testing.T) {
		setup(t)
		home := t.TempDir()
		t.Setenv("PGM_HOME", home)
		installed(t, home)
		explicit := fakeTypst(t, typst.PinnedTypstVersion, "")
		checkDoctor(t, doctorHead(home)+usable(explicit)+noProject, "--typst-path", explicit)
	})
	t.Run("no home directory", func(t *testing.T) {
		setup(t)
		t.Setenv("PGM_HOME", "")
		t.Setenv("HOME", "")
		checkDoctor(t, doctorHead("not set")+usable(inPath)+noProject)
	})
}

// The forms of the font directory lines. None of them is a problem.
func TestDoctorFontDirs(t *testing.T) {
	const config = "language: en\ncontent: [main.md]\n"
	absolute := t.TempDir()
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no pgm.yml", map[string]string{"main.md": "text\n"}, noProject},
		{"config errors", map[string]string{"pgm.yml": config + "no_such_key: 1\n", "main.md": "text\n"},
			"font dirs: not checked, run \"pgm check\"\n"},
		{"empty fonts.paths", map[string]string{"pgm.yml": config + "fonts: { paths: [] }\n", "main.md": "text\n"},
			"font dirs: none\n"},
		{"default, found", map[string]string{"pgm.yml": config, "main.md": "text\n", "fonts/x": ""},
			"font dir: fonts (found)\n"},
		{"default, not found", map[string]string{"pgm.yml": config, "main.md": "text\n"},
			"font dir: fonts (not found)\n"},
		{"a file is not a directory", map[string]string{"pgm.yml": config, "main.md": "text\n", "fonts": "a file"},
			"font dir: fonts (not found)\n"},
		{"several, in configured order", map[string]string{
			"pgm.yml": config + "fonts: { paths: [z, my fonts, a, " + absolute + "] }\n", "main.md": "text\n", "z/x": "", "a/x": "",
		}, "font dir: z (found)\nfont dir: my fonts (not found)\nfont dir: a (found)\nfont dir: " + absolute + " (found)\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			home := t.TempDir()
			t.Setenv("PGM_HOME", home)
			chdir(t, newProject(t, tc.files))
			checkDoctor(t, doctorHead(home)+"typst: "+typst.PinnedTypstVersion+" ("+bin+")\n"+tc.want, "--typst-path", bin)
		})
	}
}

// A missing Typst or a wrong version is a problem: exit code 3, and the rest
// of the report is still printed.
func TestDoctorProblems(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		setup      func(t *testing.T)
	}{
		{"Typst is missing", "E-TYPST-MISSING", noTypst},
		{"wrong version", "E-TYPST-VERSION", func(t *testing.T) { onPath(t, fakeTypst(t, otherVersion, "")) }},
	} {
		for _, project := range []struct {
			name, config, lines string
		}{
			{"valid project", "language: en\ncontent: [main.md]\n", "font dir: fonts (not found)\n"},
			{"config errors", "no_such_key: 1\n", "font dirs: not checked, run \"pgm check\"\n"},
		} {
			t.Run(tc.name+"/"+project.name, func(t *testing.T) {
				chdir(t, newProject(t, map[string]string{"pgm.yml": project.config, "main.md": "text\n"}))
				tc.setup(t)
				code, stdout, stderr := runDoctor(t)
				if code != ExitEnv {
					t.Errorf("exit code = %d, want %d", code, ExitEnv)
				}
				if want := doctorHead(os.Getenv("PGM_HOME")) + "typst: not usable\n" + project.lines; stdout != want {
					t.Errorf("stdout:\n%s\nwant:\n%s", stdout, want)
				}
				wantOutput(t, stderr, `pgm: error `+regexp.QuoteMeta(tc.code)+`: .+ `+installHint+`.*pgm setup typst.*\)\n`)
			})
		}
	}
}

// Config errors are not printed and do not change the exit code (doc 09).
func TestDoctorDoesNotPrintConfigErrors(t *testing.T) {
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	chdir(t, newProject(t, map[string]string{
		"pgm.yml": "content: [no-such-file.md]\n", "styles.yml": "no_such_key: 1\n",
	}))
	checkDoctor(t, doctorHead(os.Getenv("PGM_HOME"))+"typst: "+typst.PinnedTypstVersion+" ("+bin+")\n"+
		"font dirs: not checked, run \"pgm check\"\n", "--typst-path", bin)
}
