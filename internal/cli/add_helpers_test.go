package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Helpers for the tests of `pgm add` (task 034; doc 09, "Output and errors of pgm add"; doc 11,
// Adding content files; D-67). The command works in the current directory, so these tests change
// it and are not parallel.

const (
	appendixFile = "{appendix}\n\n# Extra\n"
	emptyFront   = "---\n---\n"

	hintAddShape      = `write content as a block list, one "- path" per line`
	hintAddBefore     = `move {appendix} to the start of its own file`
	hintAddFront      = `move {appendix} to its own file after the first one`
	hintAddNumber     = `rename the file with the highest number`
	hintAddLetter     = `rename the file with the highest letter`
	hintAddPermission = `check the permissions and the free space`
	hintAddInTheWay   = `move or rename it`
	hintAddLink       = `replace the link with a real file or directory`
)

// contentConfig returns a pgm.yml with the block list content.
func contentConfig(content ...string) string {
	return "name: doc\nlanguage: en\ncontent:\n  - " + strings.Join(content, "\n  - ") + "\n"
}

// addProject writes a project into a new working directory. Without a pgm.yml in files it gets one
// that lists main.md, and main.md.
func addProject(t *testing.T, files map[string]string) (root string) {
	t.Helper()
	root = newCwd(t)
	if _, ok := files["pgm.yml"]; !ok {
		writeFiles(t, root, map[string]string{"pgm.yml": contentConfig("main.md"), "main.md": "# Main\n"})
	}
	writeFiles(t, root, files)
	return root
}

func runAdd(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	code, stdout, stderr = run(append([]string{"add"}, args...), testVersion)
	if strings.Contains(stderr, `unknown command "add"`) {
		t.Fatal(`pgm: unknown command "add"`)
	}
	return code, stdout, stderr
}

// addOK runs `pgm add`, which must create the file want and print the two lines of doc 09.
func addOK(t *testing.T, root, kind, slug, want string) {
	t.Helper()
	before := snapshot(t, root)
	code, stdout, stderr := runAdd(t, kind, slug)
	if code != ExitOK || stderr != "" {
		t.Fatalf("pgm add %s %s: exit code = %d, want %d; stderr, want empty:\n%s", kind, slug, code, ExitOK, stderr)
	}
	if lines := "create " + want + "\nupdate pgm.yml\n"; stdout != lines {
		t.Errorf("pgm add %s %s: stdout = %q, want %q", kind, slug, stdout, lines)
	}
	after := snapshot(t, root)
	if _, ok := before[want]; ok || after[want] == "" {
		t.Errorf("%s was not created", want)
	}
	dir, _, _ := strings.Cut(want, "/")
	for _, name := range []string{want, dir, "pgm.yml"} {
		delete(before, name)
		delete(after, name)
	}
	wantUnchanged(t, before, after)
}

// addFails runs `pgm add`, which must exit with wantCode, print only to stderr, and change nothing
// below root (INV-ADD-1).
func addFails(t *testing.T, root string, wantCode int, args ...string) (stderr string) {
	t.Helper()
	before := snapshot(t, root)
	code, stdout, stderr := runAdd(t, args...)
	if code != wantCode {
		t.Errorf("pgm add %q: exit code = %d, want %d\nstderr:\n%s", args, code, wantCode, stderr)
	}
	if stdout != "" {
		t.Errorf("pgm add %q: stdout = %q, want empty", args, stdout)
	}
	wantUnchanged(t, before, snapshot(t, root))
	return stderr
}

// addMessage is a regular expression for the whole of stderr: one message without a column. place
// is a regular expression.
func addMessage(place, code, hint string) string {
	return place + `: error ` + code + `: [^\n]+ ` + regexp.QuoteMeta("(hint: "+hint+")") + `\n`
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() <= 0 { // -1 on Windows, which has no such permissions
		t.Skip("file permissions do not stop this user; run the test as an ordinary user")
	}
}

// chmod sets the permissions of name until the end of the test.
func chmod(t *testing.T, name string, mode os.FileMode) {
	t.Helper()
	st, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(name, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(name, st.Mode().Perm()) })
}
