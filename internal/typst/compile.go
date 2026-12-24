package typst

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// creationTimestamp is the constant PDF date, in Unix seconds. Without it Typst
// writes the current time, or SOURCE_DATE_EPOCH, to the PDF, so the same input
// would give different files (INV-ARCH-1, D-37).
const creationTimestamp = "0"

// CompileOptions describes one `typst compile` run. Input, Output and
// relative FontPaths are relative to Root, the working directory of the run.
type CompileOptions struct {
	Root              string
	FontPaths         []string
	IgnoreSystemFonts bool
	PDFStandard       string // empty means no --pdf-standard flag
	Input             string
	Output            string
}

// CompileError reports a Typst run with a non-zero exit code. Diagnostics is
// empty when the output could not be parsed; Stderr always has the raw text.
type CompileError struct {
	ExitCode    int // -1 if Typst was killed by a signal
	Diagnostics []Diagnostic
	Stderr      string
}

func (e *CompileError) Error() string {
	msg := fmt.Sprintf("typst failed with exit code %d", e.ExitCode)
	if text := strings.TrimSpace(e.Stderr); text != "" {
		msg += ":\n" + text
	}
	return msg
}

// Compile runs Typst and returns the warnings of a successful run. A non-zero
// exit gives a *CompileError. bin must be an absolute path (see Locate),
// because Typst runs in opts.Root.
func Compile(bin string, opts CompileOptions) (warnings []Diagnostic, err error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("typst: project root: %w", err)
	}
	_, stderr, err := run(bin, root, compileArgs(root, opts))
	if err != nil {
		return nil, err
	}
	return ParseDiagnostics(stderr), nil
}

// run runs Typst in root without the TYPST_* variables. A non-zero exit gives
// a *CompileError.
func run(bin, root string, args []string) (stdout, stderr string, err error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = root
	cmd.Env = withoutTypstVars(cmd.Environ())
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &errBuf

	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", "", &CompileError{
			ExitCode:    exit.ExitCode(),
			Diagnostics: ParseDiagnostics(errBuf.String()),
			Stderr:      errBuf.String(),
		}
	}
	if err != nil {
		return "", "", fmt.Errorf("typst: cannot run %s: %w", bin, err)
	}
	return outBuf.String(), errBuf.String(), nil
}

// compileArgs builds the command line of doc 08, "Running Typst".
func compileArgs(root string, opts CompileOptions) []string {
	args := []string{"--color", "never", "compile", "--root", root, "--creation-timestamp", creationTimestamp}
	args = append(args, fontArgs(opts.FontPaths, opts.IgnoreSystemFonts)...)
	if opts.PDFStandard != "" {
		args = append(args, "--pdf-standard", opts.PDFStandard)
	}
	return append(args, opts.Input, opts.Output)
}

// fontArgs builds the font flags, which decide the fonts that Typst sees.
func fontArgs(paths []string, ignoreSystem bool) []string {
	var args []string
	for _, p := range paths {
		args = append(args, "--font-path", p)
	}
	if ignoreSystem {
		args = append(args, "--ignore-system-fonts")
	}
	return args
}

// withoutTypstVars drops the TYPST_* variables: Typst reads options from them,
// which would be hidden inputs of the build (INV-ARCH-1).
func withoutTypstVars(env []string) []string {
	var kept []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "TYPST_") {
			kept = append(kept, kv)
		}
	}
	return kept
}
