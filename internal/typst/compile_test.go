package typst

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The command line is the one in doc 08, "Running Typst".
func TestCompileInvocation(t *testing.T) {
	tests := []struct {
		name string
		opts CompileOptions
		want []string // between "--creation-timestamp 0" and the two files
	}{
		{name: "no optional flags"},
		{
			name: "all optional flags",
			opts: CompileOptions{FontPaths: []string{"fonts", "/opt/my fonts"}, IgnoreSystemFonts: true, PDFStandard: "a-2b"},
			want: []string{"--font-path", "fonts", "--font-path", "/opt/my fonts", "--ignore-system-fonts", "--pdf-standard", "a-2b"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst{}.install(t)
			root := newProject(t)
			opts := tc.opts
			opts.Root, opts.Input, opts.Output = root, "build/main.typ", "build/doc.pdf"
			warnings, err := Compile(bin, opts)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			if len(warnings) != 0 {
				t.Errorf("warnings = %+v, want none", warnings)
			}
			want := append([]string{"--color", "never", "compile", "--root", root, "--creation-timestamp", "0"}, tc.want...)
			want = append(want, "build/main.typ", "build/doc.pdf")
			if got := strings.Split(recorded(t, bin, "args"), "\n"); !slices.Equal(got, want) {
				t.Errorf("arguments:\n got %q\nwant %q", got, want)
			}
			if _, err := os.Stat(filepath.Join(root, "build", "doc.pdf")); err != nil {
				t.Errorf("output file: %v", err)
			}
		})
	}
}

// `pgm build .` gives a relative root. Typst runs in the root, so --root must
// not be resolved a second time from there.
func TestCompileRelativeRoot(t *testing.T) {
	bin := fakeTypst{}.install(t)
	root := newProject(t)
	chdir(t, filepath.Dir(root))
	_, err := Compile(bin, CompileOptions{Root: filepath.Base(root), Input: "build/main.typ", Output: "build/doc.pdf"})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if got := recorded(t, bin, "cwd"); got != root {
		t.Errorf("working directory = %q, want %q", got, root)
	}
	args := strings.Split(recorded(t, bin, "args"), "\n")
	if i := slices.Index(args, "--root"); i < 0 || i+1 >= len(args) || !filepath.IsAbs(args[i+1]) {
		t.Errorf("arguments = %q, want --root with an absolute path", args)
	}
}

// Exit 0 can carry warnings; any other exit is a CompileError, which is not
// an environment error (doc 08, exit codes of Typst).
func TestCompileResult(t *testing.T) {
	tests := []struct {
		name     string
		stderr   string
		exit     string
		wantExit int
		want     []Diagnostic
	}{
		{
			name: "warnings only", exit: "0",
			stderr: "warning: unknown font family: x\n  ┌─ build/body.typ:3:0\n  │\n3 │ x\n  │ ^\n\n",
			want: []Diagnostic{{
				Severity: SeverityWarning,
				Position: Position{"build/body.typ", 3, 1},
				Message:  "unknown font family: x",
			}},
		},
		{
			name: "document error", exit: "1", wantExit: 1,
			stderr: "error: source file must be contained in project root\n",
			want:   []Diagnostic{{Severity: SeverityError, Message: "source file must be contained in project root"}},
		},
		{
			name: "usage error", exit: "2", wantExit: 2,
			stderr: "error: invalid value 'x' for '--pdf-standard <PDF_STANDARD>'\n",
			want:   []Diagnostic{{Severity: SeverityError, Message: "invalid value 'x' for '--pdf-standard <PDF_STANDARD>'"}},
		},
		// Nothing to parse: the raw text must still reach the user.
		{name: "crash", exit: "101", wantExit: 101, stderr: "thread 'main' panicked\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst{stderr: tc.stderr, exit: tc.exit}.install(t)
			got, err := Compile(bin, CompileOptions{Root: newProject(t), Input: "build/main.typ", Output: "build/doc.pdf"})
			if tc.wantExit == 0 {
				if err != nil {
					t.Fatalf("Compile: %v", err)
				}
				checkDiagnostics(t, got, tc.want)
				return
			}
			var ce *CompileError
			if !errors.As(err, &ce) {
				t.Fatalf("error = %v (%T), want *CompileError", err, err)
			}
			var env *EnvError
			if errors.As(err, &env) {
				t.Error("a failed compilation must not be an *EnvError")
			}
			if ce.ExitCode != tc.wantExit {
				t.Errorf("ExitCode = %d, want %d", ce.ExitCode, tc.wantExit)
			}
			if ce.Stderr != tc.stderr {
				t.Errorf("Stderr = %q, want %q", ce.Stderr, tc.stderr)
			}
			checkDiagnostics(t, ce.Diagnostics, tc.want)
		})
	}
}

// The part of INV-ARCH-1 owned by the runner: the run depends only on the
// options and the pinned binary. The caller's directory, the TYPST_* variables,
// which can add fonts or change the root, and the date have no effect (D-37).
func TestINV_ARCH_1(t *testing.T) {
	bin := fakeTypst{}.install(t)
	root := newProject(t)
	opts := CompileOptions{Root: root, FontPaths: []string{"fonts"}, Input: "build/main.typ", Output: "build/doc.pdf"}

	run := func() (args, cwd string) {
		chdir(t, t.TempDir())
		if _, err := Compile(bin, opts); err != nil {
			t.Fatalf("Compile: %v", err)
		}
		for _, kv := range strings.Split(recorded(t, bin, "env"), "\n") {
			if strings.HasPrefix(kv, "TYPST_") {
				t.Errorf("Typst sees %s from the caller's environment", kv)
			}
		}
		return recorded(t, bin, "args"), recorded(t, bin, "cwd")
	}
	args1, cwd1 := run()
	// The TYPST_* variables listed by `typst compile --help` of 0.15.1.
	for _, name := range []string{
		"TYPST_ROOT", "TYPST_FONT_PATHS", "TYPST_PACKAGE_PATH", "TYPST_PACKAGE_CACHE_PATH",
		"TYPST_FEATURES", "TYPST_IGNORE_SYSTEM_FONTS", "TYPST_IGNORE_EMBEDDED_FONTS",
	} {
		t.Setenv(name, "true")
	}
	t.Setenv("SOURCE_DATE_EPOCH", "1000000000")
	args2, cwd2 := run()

	if args1 != args2 {
		t.Errorf("arguments differ between runs:\n%s\n---\n%s", args1, args2)
	}
	if !strings.Contains(args1, "\n--creation-timestamp\n0\n") {
		t.Errorf("arguments = %q, want --creation-timestamp 0", strings.Split(args1, "\n"))
	}
	if cwd1 != root || cwd2 != root {
		t.Errorf("working directories = %q, %q; want the project root %q", cwd1, cwd2, root)
	}
}

// Runs the real binary. It is looked up without Locate, so a broken Locate
// fails here instead of skipping the test.
func TestIntegrationRealTypst(t *testing.T) {
	path, err := exec.LookPath("typst")
	if err != nil {
		t.Skipf("Typst is not installed; install version %s to run this test", PinnedTypstVersion)
	}
	out, err := exec.Command(path, "--version").Output()
	if f := strings.Fields(string(out)); err != nil || len(f) < 2 || f[1] != PinnedTypstVersion {
		t.Skipf("typst --version = %q (%v); version %s is needed to run this test", out, err, PinnedTypstVersion)
	}

	bin, err := Locate(nil, "")
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if warning, err := Verify(bin, false); err != nil || warning != nil {
		t.Fatalf("Verify = %v, %v; want no warning and no error", warning, err)
	}
	root := newProject(t)
	opts := CompileOptions{Root: root, IgnoreSystemFonts: true, Input: "build/main.typ", Output: "build/doc.pdf"}

	t.Run("document compiles", func(t *testing.T) {
		writeFile(t, filepath.Join(root, "build", "main.typ"), "Здравей\n", 0o644)
		warnings, err := Compile(bin, opts)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		if len(warnings) != 0 {
			t.Errorf("warnings = %+v, want none", warnings)
		}
		pdf, err := os.ReadFile(filepath.Join(root, "build", "doc.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(pdf), "%PDF-") {
			t.Errorf("output starts with %.8q, want a PDF", pdf)
		}
	})
	t.Run("error has a position", func(t *testing.T) {
		writeFile(t, filepath.Join(root, "build", "main.typ"), "текст\nжжж #foo\n", 0o644)
		_, err := Compile(bin, opts)
		var ce *CompileError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v (%T), want *CompileError", err, err)
		}
		checkDiagnostics(t, ce.Diagnostics, []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"build/main.typ", 2, 6},
			Message:  "unknown variable: foo",
		}})
	})
	t.Run("output is reproducible", func(t *testing.T) {
		writeFile(t, filepath.Join(root, "build", "main.typ"), "#datetime.today().display()\n", 0o644)
		build := func() []byte {
			if _, err := Compile(bin, opts); err != nil {
				t.Fatalf("Compile: %v", err)
			}
			pdf, err := os.ReadFile(filepath.Join(root, "build", "doc.pdf"))
			if err != nil {
				t.Fatal(err)
			}
			return pdf
		}
		first := build()
		// Another date without waiting: Typst takes it from this variable
		// unless --creation-timestamp is given.
		t.Setenv("SOURCE_DATE_EPOCH", "1000000000")
		second := build()
		if !bytes.Equal(first, second) {
			t.Error("two builds of the same input give different PDF files")
		}
		if want := "CreationDate(D:19700101000000Z)"; !bytes.Contains(first, []byte(want)) {
			t.Errorf("the PDF does not contain %q", want)
		}
	})
}
