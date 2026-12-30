package cli

import (
	"errors"
	"fmt"
	"path"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/emit"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

func buildCommand() command {
	return command{
		name:    "build",
		purpose: "check the project and compile it to a PDF in build/",
		usage:   "pgm build [--typst-path <file>] [--allow-typst-mismatch] [--no-raw] [dir]",
		exitCodes: []exitCode{
			{ExitOK, "the PDF was built; there may be warnings"},
			{ExitUser, "the project has an error, build/ cannot be written, or Typst failed"},
			{ExitUsage, usageErrorText},
			{ExitEnv, typstErrorText},
			{ExitInternal, internalErrorText},
		},
		example: "pgm build my-article",
		run:     runBuild,
	}
}

// buildOptions are the arguments of `pgm build`.
type buildOptions struct {
	dir           string
	typstPath     *string // nil without the flag
	allowMismatch bool
	noRaw         bool
}

// runBuild implements `pgm build` (doc 09).
func runBuild(e env, c command, args []string) int {
	opts := buildOptions{dir: "."}
	fs := newFlags(c)
	typstPath := fs.typstPath()
	allowMismatch := fs.allowMismatch()
	noRaw := fs.noRaw()
	if code, done := parseFlags(e, c, fs, args); done {
		return code
	}
	if fs.NArg() > 1 {
		return usageError(e, fmt.Sprintf("build: unexpected argument %q", fs.Arg(1)))
	}
	if fs.NArg() == 1 {
		opts.dir = fs.Arg(0)
	}
	opts.typstPath, opts.allowMismatch, opts.noRaw = *typstPath, *allowMismatch, *noRaw
	return buildProject(e, opts)
}

// buildProject runs the stages of doc 01 and stops after the first one that
// fails.
func buildProject(e env, opts buildOptions) int {
	checked, diags, err := checkProject(opts.dir, resolve.Options{NoRaw: opts.noRaw})
	if err != nil {
		return internalError(e, err)
	}
	SortDiagnostics(diags)
	if code := printDiagnostics(e, diags); code != ExitOK {
		return code
	}
	if checked == nil {
		return internalError(e, errors.New("the check gave neither a document nor an error"))
	}

	// Before Typst is located: these errors do not need it (INV-BE-8).
	out, err := emit.Typst(checked.doc, checked.cfg, checked.result)
	if err != nil {
		return reportErrors(e, err)
	}

	bin, code := findTypst(e, opts.typstPath, opts.allowMismatch)
	if code != ExitOK {
		return code
	}
	pgm := checked.cfg.PGM
	if err := writeBuildDir(opts.dir, out.Files, *pgm.Output.File); err != nil {
		return reportErrors(e, err)
	}
	compile := typst.CompileOptions{
		Root:              opts.dir,
		FontPaths:         pgm.Fonts.Paths,
		IgnoreSystemFonts: *pgm.Fonts.IgnoreSystem,
		Input:             path.Join(buildDir, "main.typ"),
		Output:            path.Join(buildDir, *pgm.Output.File),
	}
	if pgm.Output.PDFStandard != nil {
		compile.PDFStandard = *pgm.Output.PDFStandard
	}
	messages, err := typst.Compile(bin, compile)
	var failed *typst.CompileError
	if errors.As(err, &failed) {
		return printDiagnostics(e, compileErrorDiagnostics(failed, out.SourceMap, checked.copies))
	}
	if err != nil {
		return internalError(e, err)
	}
	return printDiagnostics(e, typstDiagnostics(messages, out.SourceMap, checked.copies))
}

// findTypst returns the Typst binary. The code is ExitOK, or the exit code of
// the problem it has reported.
func findTypst(e env, typstPath *string, allowMismatch bool) (bin string, code int) {
	bin, warning, err := locateTypst(typstPath, allowMismatch)
	var envErr *typst.EnvError
	if errors.As(err, &envErr) {
		printDiagnostics(e, []Diagnostic{envDiagnostic(envErr, SeverityError)})
		return "", ExitEnv
	}
	if err != nil {
		return "", internalError(e, err)
	}
	if warning != nil {
		printDiagnostics(e, []Diagnostic{envDiagnostic(warning, SeverityWarning)})
	}
	return bin, ExitOK
}

// locateTypst returns the Typst binary after the version check. A problem of
// the environment is a *typst.EnvError.
func locateTypst(typstPath *string, allowMismatch bool) (bin string, warning *typst.EnvError, err error) {
	bin, err = typst.Locate(typstPath, typst.Home())
	if err != nil {
		return "", nil, err
	}
	warning, err = typst.Verify(bin, allowMismatch)
	return bin, warning, err
}

func envDiagnostic(err *typst.EnvError, severity Severity) Diagnostic {
	return Diagnostic{File: noFile, Severity: severity, Code: err.Code, Message: err.Message, Hint: err.Hint}
}

// reportErrors prints config.Errors in their own order. Any other error is
// internal.
func reportErrors(e env, err error) int {
	var list config.Errors
	if !errors.As(err, &list) {
		return internalError(e, err)
	}
	return printDiagnostics(e, DiagnosticsFromConfig(list))
}
