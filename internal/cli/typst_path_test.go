package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// spyTypst returns a good fake Typst that also records that it was run at all,
// for example only for its version.
func spyTypst(t *testing.T) string {
	t.Helper()
	bin := fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)
	script := strings.Replace(fakeScript, "\n", "\n: > \"$(dirname \"$0\")/ran\"\n", 1)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// wasRun reports whether a spy was run since the last call.
func wasRun(t *testing.T, bin string) bool {
	t.Helper()
	err := os.Remove(filepath.Join(filepath.Dir(bin), "ran"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

// homeWith returns a home directory of pgm whose bin/typst is the fake bin.
func homeWith(t *testing.T, bin string) string {
	t.Helper()
	home := t.TempDir()
	if err := os.Symlink(filepath.Dir(bin), filepath.Join(home, "bin")); err != nil {
		t.Fatal(err)
	}
	return home
}

// typstCommands are the commands with the flag --typst-path.
var typstCommands = []string{"build", "fonts", "doctor"}

// An empty --typst-path, for example from an unset shell variable, counts as
// given and is unusable. A good Typst elsewhere is not even asked for its version
// (doc 08, Running Typst).
func TestEmptyTypstPath(t *testing.T) {
	for _, command := range typstCommands {
		for _, spelling := range []struct {
			name  string
			flags []string
		}{
			{"separate", []string{"--typst-path", ""}},
			{"with an equals sign", []string{"--typst-path="}},
		} {
			t.Run(command+"/"+spelling.name, func(t *testing.T) {
				inPath, inHome := spyTypst(t), spyTypst(t)
				home := homeWith(t, inHome)
				onPath(t, inPath)
				t.Setenv("PGM_HOME", home)
				chdir(t, fontsProject(t, "styles: {}\n"))

				code, stdout, stderr := run(append([]string{command}, spelling.flags...), testVersion)
				if code != ExitEnv {
					t.Errorf("exit code = %d, want %d", code, ExitEnv)
				}
				wantOutput(t, stderr, `pgm: error `+regexp.QuoteMeta(typst.CodeMissing)+`: .+ `+installHint+`.*pgm setup typst.*\)\n`)
				wantStdout := ""
				if command == "doctor" { // the rest of the report is still printed (doc 09)
					wantStdout = doctorHead(home) + "typst: not usable\nfont dir: fonts (not found)\n"
				}
				if stdout != wantStdout {
					t.Errorf("stdout:\n%s\nwant:\n%s", stdout, wantStdout)
				}
				if wasRun(t, inPath) {
					t.Error("the Typst in PATH was run")
				}
				if wasRun(t, inHome) {
					t.Error("the Typst in PGM_HOME was run")
				}
			})
		}
	}
}

// The search order is --typst-path, $PGM_HOME/bin, PATH, for every command
// (doc 08, Running Typst).
func TestTypstSearchOrder(t *testing.T) {
	explicit, inHome, inPath := spyTypst(t), spyTypst(t), spyTypst(t)
	home, emptyHome := homeWith(t, inHome), t.TempDir()
	dir := fontsProject(t, "styles: {}\n")
	for _, command := range typstCommands {
		for _, tc := range []struct {
			name, home string
			flags      []string
			want       string
		}{
			{"flag", home, []string{"--typst-path", explicit}, explicit},
			{"PGM_HOME", home, nil, inHome},
			{"PATH", emptyHome, nil, inPath},
		} {
			t.Run(command+"/"+tc.name, func(t *testing.T) {
				onPath(t, inPath)
				t.Setenv("PGM_HOME", tc.home)
				chdir(t, dir)
				if code, _, stderr := run(append([]string{command}, tc.flags...), testVersion); code != ExitOK {
					t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, ExitOK, stderr)
				}
				for _, bin := range []string{explicit, inHome, inPath} {
					if ran := wasRun(t, bin); ran != (bin == tc.want) {
						t.Errorf("%s was run: %t, want %t", bin, ran, bin == tc.want)
					}
				}
			})
		}
	}
}
