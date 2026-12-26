package cli

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/fonts"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

const fontsUsage = "Usage: pgm fonts [--typst-path <file>] [--allow-typst-mismatch] [dir]"

// runFonts implements `pgm fonts` (doc 09, "Environment commands").
func runFonts(e env, args []string) int {
	fs := flag.NewFlagSet("fonts", flag.ContinueOnError)
	typstPath := fs.String("typst-path", "", "the Typst binary to use")
	allowMismatch := fs.Bool("allow-typst-mismatch", false, "accept another Typst version")
	if code, done := parseFlags(e, fs, fontsUsage, args); done {
		return code
	}
	if fs.NArg() > 1 {
		return usageError(e, fmt.Sprintf("fonts: unexpected argument %q", fs.Arg(1)))
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}

	_, cfg, errs, err := loadConfig(dir)
	if err != nil {
		return internalError(e, err)
	}
	if cfg == nil {
		diags := configDiagnostics(dir, errs)
		SortDiagnostics(diags)
		if code := printDiagnostics(e, diags); code != ExitOK {
			return code
		}
		return internalError(e, errors.New("loading gave neither a configuration nor an error"))
	}
	bin, code := findTypst(e, *typstPath, *allowMismatch)
	if code != ExitOK {
		return code
	}
	listing, err := typst.ListFonts(bin, dir, cfg.PGM.Fonts.Paths, *cfg.PGM.Fonts.IgnoreSystem)
	var failed *typst.CompileError
	if errors.As(err, &failed) {
		return printDiagnostics(e, compileErrorDiagnostics(failed, nil, nil))
	}
	if err != nil {
		return internalError(e, err)
	}
	families, err := fonts.Parse(listing)
	if err != nil {
		return internalError(e, err)
	}
	fmt.Fprint(e.stdout, fonts.Format(families))
	return printDiagnostics(e, missingFonts(families, cfg))
}

// missingFonts returns a warning for each family that a style uses and the
// build does not see (doc 10).
func missingFonts(families []fonts.Family, cfg *config.Resolved) []Diagnostic {
	used := make(map[string]string, len(cfg.Styles))
	for name, s := range cfg.Styles {
		used[name] = *s.Font.Family
	}
	var out []Diagnostic
	for _, m := range fonts.Missing(families, used) {
		out = append(out, Diagnostic{
			File: noFile, Severity: SeverityWarning, Code: codeFontMissing,
			Message: fmt.Sprintf("font family %q not found; used by styles: %s", m.Family, strings.Join(m.Styles, ", ")),
			Hint:    fontMissingHint,
		})
	}
	return out
}
