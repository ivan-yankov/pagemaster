package typst

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeScript stands in for Typst. It is controlled by files next to it
// (version, stderr, exit, fonts) and records how it was called (args, cwd, env).
const fakeScript = `#!/bin/sh
here=$(dirname "$0")
case " $* " in
*" --version "*)
	cat "$here/version"
	exit "$(cat "$here/version-exit")"
	;;
esac
printf '%s\n' "$@" > "$here/args"
pwd -P > "$here/cwd"
env > "$here/env"
cat "$here/stderr" >&2
code=$(cat "$here/exit")
case " $* " in
*" --variants "*)
	cat "$here/fonts"
	exit "$code"
	;;
esac
if [ "$code" = 0 ]; then
	for out in "$@"; do :; done
	printf '%%PDF-fake' > "$out"
fi
exit "$code"
`

// fakeTypst describes the behaviour of a fake Typst binary.
type fakeTypst struct {
	version     string // full output of --version; empty means no output
	versionExit string // default "0"
	stderr      string
	exit        string // default "0"
	fonts       string // stdout of the font listing
}

// install writes the fake into a new directory and returns its path.
func (f fakeTypst) install(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake typst is a POSIX shell script; skipped on Windows")
	}
	if f.versionExit == "" {
		f.versionExit = "0"
	}
	if f.exit == "" {
		f.exit = "0"
	}
	dir := t.TempDir()
	for name, content := range map[string]string{
		"version": f.version, "version-exit": f.versionExit,
		"stderr": f.stderr, "exit": f.exit, "fonts": f.fonts,
	} {
		writeFile(t, filepath.Join(dir, name), content, 0o644)
	}
	bin := filepath.Join(dir, "typst")
	writeFile(t, bin, fakeScript, 0o755)
	return bin
}

// recorded returns what the fake at bin wrote about its last run.
func recorded(t *testing.T, bin, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(filepath.Dir(bin), name))
	if err != nil {
		t.Fatalf("the fake typst was not run: %v", err)
	}
	return strings.TrimSuffix(string(b), "\n")
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// newProject returns a project directory with an empty build/, without
// symlinks in its path so it compares with the output of pwd -P.
func newProject(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

// chdir changes the working directory for the rest of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Fatal(err)
		}
	})
}

// wantEnvError checks that err is an EnvError (exit code 3) with the code and
// a one-line install hint that names the pinned version.
func wantEnvError(t *testing.T, err error, code string) *EnvError {
	t.Helper()
	var env *EnvError
	if !errors.As(err, &env) {
		t.Fatalf("error = %v (%T), want *EnvError", err, err)
	}
	checkEnvError(t, env, code)
	return env
}

func checkEnvError(t *testing.T, env *EnvError, code string) {
	t.Helper()
	if env.Code != code {
		t.Errorf("Code = %q, want %q", env.Code, code)
	}
	if env.Message == "" {
		t.Error("Message is empty")
	}
	if !strings.Contains(strings.ToLower(env.Hint), "install") || !strings.Contains(env.Hint, PinnedTypstVersion) {
		t.Errorf("Hint = %q, want an install hint with version %s", env.Hint, PinnedTypstVersion)
	}
	// Doc 08: the hint of both errors also names the install command.
	if strings.HasPrefix(env.Code, "E-") && !strings.Contains(env.Hint, "pgm setup typst") {
		t.Errorf("Hint = %q, want it to name `pgm setup typst`", env.Hint)
	}
	if strings.ContainsAny(env.Hint, "\r\n") {
		t.Errorf("Hint = %q, want one line (INV-CLI-3)", env.Hint)
	}
	for _, part := range []string{env.Code, env.Message, env.Hint} {
		if !strings.Contains(env.Error(), part) {
			t.Errorf("Error() = %q, want it to contain %q", env.Error(), part)
		}
	}
}
