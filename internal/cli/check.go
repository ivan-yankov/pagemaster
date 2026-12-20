package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// Config files of a project or a template besides pgm.yml (doc 04, "Files").
const (
	layoutFile = "layout.yml"
	stylesFile = "styles.yml"
)

// runCheck implements `pgm check [dir]` (doc 09). It validates the project
// configuration and that referenced files exist. It never runs Typst
// (INV-CLI-1).
func runCheck(e env, args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(e.stdout, "Usage: pgm check [dir]")
			return ExitOK
		}
		return usageError(e, "check: "+err.Error())
	}
	if fs.NArg() > 1 {
		return usageError(e, fmt.Sprintf("check: unexpected argument %q", fs.Arg(1)))
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}

	diags, err := checkProject(dir)
	if err != nil {
		fmt.Fprintf(e.stderr, "pgm: internal error: %v\n", err)
		return ExitInternal
	}
	for i := range diags {
		diags[i].File = projectPath(dir, diags[i].File)
	}
	SortDiagnostics(diags)
	code := ExitOK
	for _, d := range diags {
		fmt.Fprintln(e.stderr, d.String())
		if d.Severity == SeverityError {
			code = ExitUser
		}
	}
	return code
}

// checkProject loads the project in dir and resolves its configuration over
// its template, collecting every user error as a diagnostic. A non-nil
// error is an internal error.
func checkProject(dir string) ([]Diagnostic, error) {
	var errs config.Errors
	collect := func(err error) error {
		if err == nil {
			return nil
		}
		var list config.Errors
		if !errors.As(err, &list) {
			return err
		}
		errs = append(errs, list...)
		return nil
	}

	p, err := project.Load(dir)
	if err := collect(err); err != nil {
		return nil, err
	}
	if p == nil && hasCode(errs, project.CodeNoConfig) {
		return DiagnosticsFromConfig(errs), nil
	}

	// The project's layout.yml and styles.yml are decoded even when pgm.yml
	// has errors, so all problems are reported together.
	projLayer, ok, err := loadLayer(dir)
	if err := collect(err); err != nil {
		return nil, err
	}

	if p != nil && ok {
		tmpl, tok, err := templateLayer(p)
		if err := collect(err); err != nil {
			return nil, err
		}
		if tok {
			projLayer.PGM = p.Config
			_, err := config.Resolve(tmpl, projLayer)
			if err := collect(err); err != nil {
				return nil, err
			}
		}
	}
	return DiagnosticsFromConfig(errs), nil
}

// loadLayer decodes layout.yml and styles.yml in dir when present. ok is
// false when any of them has errors; those are returned as config.Errors.
func loadLayer(dir string) (layer config.Layer, ok bool, err error) {
	var errs config.Errors
	add := func(e error) error {
		var list config.Errors
		if !errors.As(e, &list) {
			return e
		}
		errs = append(errs, list...)
		return nil
	}
	if f := filepath.Join(dir, layoutFile); exists(f) {
		l, e := config.LoadLayout(f)
		if e != nil {
			if e := add(e); e != nil {
				return config.Layer{}, false, e
			}
		}
		layer.Layout = l
	}
	if f := filepath.Join(dir, stylesFile); exists(f) {
		s, e := config.LoadStyles(f)
		if e != nil {
			if e := add(e); e != nil {
				return config.Layer{}, false, e
			}
		}
		layer.Styles = s
	}
	if len(errs) > 0 {
		return config.Layer{}, false, errs
	}
	return layer, true, nil
}

// templateLayer returns the merge layer of the project's template. ok is
// false when the template files have errors.
func templateLayer(p *project.Project) (config.Layer, bool, error) {
	switch {
	case p.TemplateDir != "":
		return loadLayer(p.TemplateDir)
	case p.Template == "":
		return config.Layer{}, true, nil
	}
	// The built-in article and book templates carry no layout.yml or
	// styles.yml yet, so their layer is empty. Fail loudly once they gain
	// such files, instead of silently ignoring them.
	for _, f := range []string{layoutFile, stylesFile} {
		name := path.Join("templates", p.Template, f)
		if _, err := fs.Stat(assets.FS, name); err == nil {
			return config.Layer{}, false, fmt.Errorf("built-in template file %s is not loaded by check", name)
		}
	}
	return config.Layer{}, true, nil
}

// projectPath returns file relative to the project directory with forward
// slashes, as in the doc 09 examples. Paths outside the project (merged
// styles have no single file) are kept as they are.
func projectPath(dir, file string) string {
	rel, err := filepath.Rel(dir, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(rel)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hasCode(errs config.Errors, code string) bool {
	for _, e := range errs {
		if e.Code == code {
			return true
		}
	}
	return false
}
