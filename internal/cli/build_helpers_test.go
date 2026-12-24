package cli

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// plainProject is shared with the golden tests of internal/emit.
var plainProject = filepath.Join("..", "..", "testdata", "emit", "plain-bg")

// copyProject copies a project into a new directory, because a build writes
// into the project. The copy has a parent directory of its own.
func copyProject(t *testing.T, src string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "project")
	for name, data := range readTree(t, src) {
		writeFile(t, filepath.Join(dir, name), data)
	}
	return dir
}

// newProject writes a project from its files.
func newProject(t *testing.T, files map[string]string) string {
	t.Helper()
	src := t.TempDir()
	for name, data := range files {
		writeFile(t, filepath.Join(src, name), data)
	}
	return copyProject(t, src)
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readTree returns the files below dir by their slash-separated path.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fakeScript stands in for Typst. It records the arguments of a compile run,
// runs the script on-compile next to it, and writes a fake PDF. A font listing
// records its arguments in fonts-args and runs on-fonts instead.
const fakeScript = `#!/bin/sh
here=$(dirname "$0")
case " $* " in
*" --version "*)
	cat "$here/version"
	exit 0
	;;
*" --variants "*)
	printf '%s\n' "$@" > "$here/fonts-args"
	. "$here/on-fonts"
	exit 0
	;;
esac
printf '%s\n' "$@" > "$here/args"
. "$here/on-compile"
for out in "$@"; do :; done
printf '%%PDF-fake' > "$out"
`

const otherVersion = "0.1.2"

// fakeTypst writes a fake Typst of the given version into a new directory and
// returns its path. onCompile is shell code that runs in the project.
func fakeTypst(t *testing.T, version, onCompile string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake typst is a POSIX shell script; skipped on Windows")
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "version"), "typst "+version+" (abcdef12)\n")
	writeFile(t, filepath.Join(dir, "on-compile"), onCompile+"\n")
	bin := filepath.Join(dir, "typst")
	if err := os.WriteFile(bin, []byte(fakeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// compileArgs returns the arguments of the compile run of a fake Typst, or
// nil when it did not compile.
func compileArgs(t *testing.T, bin string) []string {
	t.Helper()
	return recordedArgs(t, bin, "args")
}

// recordedArgs returns the arguments that a fake Typst wrote to the file name
// next to it, or nil when there is none.
func recordedArgs(t *testing.T, bin, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(bin), name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// onPath puts the directory of bin first in PATH. The rest stays, because the
// fake needs the standard tools.
func onPath(t *testing.T, bin string) {
	t.Helper()
	t.Setenv("PGM_HOME", t.TempDir())
	t.Setenv("PATH", filepath.Dir(bin)+string(filepath.ListSeparator)+os.Getenv("PATH"))
}

// noTypst makes sure that no Typst is found without --typst-path.
func noTypst(t *testing.T) {
	t.Helper()
	t.Setenv("PGM_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
}

// realTypst skips the test when the pinned Typst is not in PATH.
func realTypst(t *testing.T) {
	t.Helper()
	t.Setenv("PGM_HOME", t.TempDir())
	bin, err := exec.LookPath("typst")
	if err != nil {
		t.Skipf("Typst is not installed; install version %s to run this test", typst.PinnedTypstVersion)
	}
	if _, err := typst.Verify(bin, false); err != nil {
		t.Skipf("Typst %s is needed to run this test: %v", typst.PinnedTypstVersion, err)
	}
}

// build runs `pgm build` and checks the exit code.
func build(t *testing.T, wantCode int, args ...string) (stderr string) {
	t.Helper()
	code, _, stderr := run(append([]string{"build"}, args...), testVersion)
	if code != wantCode {
		t.Fatalf("pgm build %q: exit code = %d, want %d\nstderr:\n%s", args, code, wantCode, stderr)
	}
	return stderr
}

// wantOutput checks the whole of stderr against a regular expression.
func wantOutput(t *testing.T, stderr, want string) {
	t.Helper()
	if !regexp.MustCompile(`^(?:` + want + `)$`).MatchString(stderr) {
		t.Errorf("stderr:\n%s\nwant:\n%s", stderr, want)
	}
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}
