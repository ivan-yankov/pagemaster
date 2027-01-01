package cli

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Helpers for the tests of `pgm init` (task 033; doc 09, "Errors of pgm init"; doc 11; D-66).
//
// Tests that need no local template pass an absolute directory to init, so that they can run in
// parallel. The others change the working directory and run one after the other.

var initTypes = []string{"article", "book", "presentation"}

// newRoot returns a new empty directory, without symbolic links in its path.
func newRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// newCwd makes a new empty directory the working directory and returns its path. Not for
// parallel tests.
func newCwd(t *testing.T) string {
	t.Helper()
	dir := newRoot(t)
	chdir(t, dir)
	return dir
}

// writeFiles writes files, named by slash-separated paths below root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		writeFile(t, filepath.Join(root, filepath.FromSlash(name)), data)
	}
}

func runInitArgs(t *testing.T, args []string) (code int, stdout, stderr string) {
	t.Helper()
	code, stdout, stderr = run(append([]string{"init"}, args...), testVersion)
	if strings.Contains(stderr, "unknown command") {
		t.Fatal(`pgm: unknown command "init"`)
	}
	return code, stdout, stderr
}

// initOK runs `pgm init` and fails the test when it does not succeed.
func initOK(t *testing.T, args ...string) (stdout string) {
	t.Helper()
	code, stdout, stderr := runInitArgs(t, args)
	if code != ExitOK || stderr != "" {
		t.Fatalf("pgm init %.200q: exit code = %d, want %d; stderr, want empty:\n%s", args, code, ExitOK, stderr)
	}
	return stdout
}

// refused runs `pgm init`, which must exit with wantCode, print a message only to stderr, and
// change nothing below root.
func refused(t *testing.T, root string, wantCode int, args []string) (stderr string) {
	t.Helper()
	before := snapshot(t, root)
	code, stdout, stderr := runInitArgs(t, args)
	if code != wantCode {
		t.Errorf("pgm init %.200q: exit code = %d, want %d\nstderr:\n%s", args, code, wantCode, stderr)
	}
	if stdout != "" {
		t.Errorf("pgm init %.200q: stdout = %q, want empty", args, stdout)
	}
	raw := func(r rune) bool { return r != '\n' && (unicode.IsControl(r) || r == '\u2028' || r == '\u2029') }
	if strings.IndexFunc(stderr, raw) >= 0 {
		t.Errorf("pgm init %.200q: stderr has a raw control character: %q", args, stderr)
	}
	wantUnchanged(t, before, snapshot(t, root))
	return stderr
}

var errorCode = regexp.MustCompile(`\bE-[A-Z]+-[A-Z]+\b`)

// usageRefused checks a usage error: exit 2, no error code. It returns the message, which is the
// first line; the usage text follows.
func usageRefused(t *testing.T, root string, args ...string) (message string) {
	t.Helper()
	stderr := refused(t, root, ExitUsage, args)
	message, _, _ = strings.Cut(stderr, "\n")
	if !strings.HasPrefix(message, "pgm: ") {
		t.Errorf("pgm init %.200q: stderr does not start with a message:\n%s", args, stderr)
	}
	if code := errorCode.FindString(stderr); code != "" {
		t.Errorf("pgm init %.200q: a usage error has no code, got %s", args, code)
	}
	return message
}

// targetRefused checks a problem with the target directory: exit 1 and one message with the
// code, in the format of doc 09. --dry-run finds it too.
func targetRefused(t *testing.T, root, code string, args ...string) (message string) {
	t.Helper()
	for _, args := range [][]string{args, append(slices.Clone(args), "--dry-run")} {
		message = refused(t, root, ExitUser, args)
		if !regexp.MustCompile(`^[^\n]+: error ` + code + `: [^\n]+ \(hint: [^\n]+\)\n$`).MatchString(message) {
			t.Errorf("pgm init %q: stderr:\n%s\nwant one message with %s and a hint", args, message, code)
		}
	}
	return message
}

// embeddedFiles returns the files below dir of the embedded assets by their path in dir.
func embeddedFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	sub, err := fs.Sub(assets.FS, dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	err = fs.WalkDir(sub, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(sub, path)
		out[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatalf("embedded %s: %v", dir, err)
	}
	return out
}

// placeholders are the ones that doc 11 defines for the files in scaffold/.
var placeholders = []string{"{{name}}", "{{title}}", "{{author}}", "{{language}}", "{{template}}"}

func hasPlaceholder(s string) bool {
	return slices.ContainsFunc(placeholders, func(p string) bool { return strings.Contains(s, p) })
}

// wantFromTemplate checks that the project files are those of scaffold, plus the layout.yml and
// styles.yml of the template, plus the embedded fonts that scaffold does not have, and nothing
// else. Only .yml, .yaml and .md files of the scaffold
// may differ from the template, and only when they have a placeholder.
func wantFromTemplate(t *testing.T, project, scaffold map[string]string, layout, styles string) {
	t.Helper()
	want := embeddedFonts(t)
	want[layoutFile], want[stylesFile] = layout, styles
	for name, data := range scaffold {
		want[name] = data
	}
	for name, data := range want {
		got, ok := project[name]
		_, fromScaffold := scaffold[name]
		replaced := fromScaffold && slices.Contains([]string{".yml", ".yaml", ".md"}, path.Ext(name)) && hasPlaceholder(data)
		switch {
		case !ok:
			t.Errorf("%s was not created", name)
		case replaced && hasPlaceholder(got):
			t.Errorf("%s still has a placeholder:\n%s", name, got)
		case !replaced && got != data:
			t.Errorf("%s differs from the file of the template", name)
		}
	}
	for name := range project {
		if _, ok := want[name]; !ok {
			t.Errorf("%s was created, but it is not in the template", name)
		}
	}
}

// outputLines returns the output of init for files: "create <path>", or the action in other,
// sorted by path in byte order.
func outputLines(files, other map[string]string) string {
	var names []string
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var b strings.Builder
	for _, name := range names {
		action := "create"
		if a, ok := other[name]; ok {
			action = a
		}
		b.WriteString(action + " " + name + "\n")
	}
	return b.String()
}

// pinnedTypst returns the path of the pinned Typst, or skips the test. Unlike realTypst it sets
// no environment variable, so it can be used in parallel tests.
func pinnedTypst(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("typst")
	if err != nil {
		t.Skipf("Typst is not installed; install version %s to run this test", typst.PinnedTypstVersion)
	}
	if _, err := typst.Verify(bin, false); err != nil {
		t.Skipf("Typst %s is needed to run this test: %v", typst.PinnedTypstVersion, err)
	}
	return bin
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
