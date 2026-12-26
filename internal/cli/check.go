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
	"slices"
	"strings"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/i18n"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/project"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Config files of a project or a template besides pgm.yml (doc 04, "Files").
const (
	layoutFile = "layout.yml"
	stylesFile = "styles.yml"
)

// localesDir is the project directory with locale overrides (doc 10).
const localesDir = "locales"

// runCheck implements `pgm check [--strict] [dir]` (doc 09). It validates the
// project configuration and locale, that referenced files exist, and the
// document. It never runs Typst (INV-CLI-1).
func runCheck(e env, args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	strict := fs.Bool("strict", false, "report warnings as errors")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(e.stdout, "Usage: pgm check [--strict] [dir]")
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

	_, diags, err := checkProject(dir)
	if err != nil {
		return internalError(e, err)
	}
	if *strict {
		// The code stays as it is: codes are stable (doc 01).
		for i := range diags {
			diags[i].Severity = SeverityError
		}
	}
	SortDiagnostics(diags)
	return printDiagnostics(e, diags)
}

// checkedProject is a project that passed all checks, with the results that
// the later stages of a build need.
type checkedProject struct {
	cfg    *config.Resolved
	doc    *ir.Document
	result *resolve.Result
	// copies are the files in build/ that are copies of files of the user: the
	// name that Typst prints, and the name in pgm.yml.
	copies map[string]string
}

// checkProject loads the configuration of the project in dir and checks the
// document, collecting every user message as a diagnostic. The document is not
// read when the configuration has errors (doc 01, error policy). The project is
// nil when a diagnostic is an error. A non-nil error is an internal error.
func checkProject(dir string) (*checkedProject, []Diagnostic, error) {
	p, cfg, errs, err := loadConfig(dir)
	if err != nil {
		return nil, nil, err
	}
	if cfg == nil {
		return nil, configDiagnostics(dir, errs), nil
	}
	return checkDocument(p, cfg)
}

// loadConfig loads the project in dir, resolves its configuration over its
// template and adds the locale labels. It does not read the content files. The project and the
// configuration are nil when there are config errors. A non-nil err is an
// internal error.
func loadConfig(dir string) (p *project.Project, cfg *config.Resolved, errs config.Errors, err error) {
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

	p, err = project.Load(dir)
	if err := collect(err); err != nil {
		return nil, nil, nil, err
	}
	if p == nil && hasCode(errs, project.CodeNoConfig) {
		return nil, nil, errs, nil
	}

	// The project's layout.yml and styles.yml are decoded even when pgm.yml
	// has errors, so all problems are reported together.
	projLayer, ok, err := loadLayer(dir)
	if err := collect(err); err != nil {
		return nil, nil, nil, err
	}

	var labels config.Labels
	if p != nil {
		labels, err = loadLabels(p)
		if err := collect(err); err != nil {
			return nil, nil, nil, err
		}
	}

	if p != nil && ok {
		tmpl, tok, err := templateLayer(p)
		if err := collect(err); err != nil {
			return nil, nil, nil, err
		}
		if tok {
			projLayer.PGM = p.Config
			cfg, err = config.Resolve(tmpl, projLayer)
			if err := collect(err); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	if len(errs) > 0 || cfg == nil {
		return nil, nil, errs, nil
	}
	cfg.Labels = labels
	if cfg.ContentDirs, err = contentDirs(p); err != nil {
		return nil, nil, nil, err
	}
	return p, cfg, nil, nil
}

// contentDirs returns config.Resolved.ContentDirs of the project.
func contentDirs(p *project.Project) (map[string]string, error) {
	dirs := map[string]string{}
	for _, name := range p.Content {
		file := filepath.FromSlash(name)
		if !filepath.IsAbs(file) {
			continue
		}
		dir, err := relativeDir(p.Dir, filepath.Dir(file))
		if err != nil {
			return nil, fmt.Errorf("directory of the content file %s: %w", name, err)
		}
		dirs[name] = filepath.ToSlash(dir)
	}
	return dirs, nil
}

// relativeDir returns the absolute directory dir relative to base. A directory
// that is below base as written keeps its path, as if it were written relative to
// base. For any other one the symbolic links on both sides are resolved.
func relativeDir(base, dir string) (string, error) {
	base, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(base, dir); err == nil && filepath.IsLocal(rel) {
		return rel, nil
	}
	if base, err = filepath.EvalSymlinks(base); err != nil {
		return "", err
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return "", err
	}
	return filepath.Rel(base, dir)
}

// loadLabels returns the labels of the project's language, with the project's
// override file applied when present. Without a language there is nothing to
// load (doc 10, "Locale error codes").
func loadLabels(p *project.Project) (labels config.Labels, err error) {
	if p.Config.Language == nil {
		return labels, nil
	}
	override := filepath.Join(p.Dir, localesDir, p.Language+".yml")
	if !exists(override) {
		override = ""
	}
	locale, err := i18n.Load(p.Language, p.LanguagePos, override)
	if err != nil {
		return labels, err
	}
	for _, l := range []struct {
		label *string
		key   string
	}{
		{&labels.Contents, "names.contents"},
		{&labels.ListOfFigures, "names.list_of_figures"},
		{&labels.ListOfTables, "names.list_of_tables"},
		{&labels.Index, "names.index"},
		{&labels.Bibliography, "names.bibliography"},
	} {
		if *l.label, err = locale.Label(l.key); err != nil {
			return labels, err
		}
	}
	labels.Kinds = map[string]string{}
	for _, l := range []struct{ kind, key string }{
		{"heading", "names.section"}, {"appendix", "names.appendix"}, {"equation", "names.equation"},
		{"figure", "names.figure"}, {"table", "names.table"}, {"scheme", "names.scheme"},
	} {
		if labels.Kinds[l.kind], err = locale.Label(l.key); err != nil {
			return labels, err
		}
	}
	return labels, nil
}

// configDiagnostics converts config errors, whose files are paths below dir,
// to diagnostics that name the files relative to the project.
func configDiagnostics(dir string, errs config.Errors) []Diagnostic {
	diags := DiagnosticsFromConfig(errs)
	for i := range diags {
		diags[i].File = projectPath(dir, diags[i].File)
	}
	return diags
}

// checkDocument parses the content files and runs the semantic checks. Its
// diagnostics name files as written in pgm.yml. Source errors stop it before
// the semantic checks (doc 01, error policy). The project is nil when a
// diagnostic is an error. A non-nil error is an internal error.
func checkDocument(p *project.Project, cfg *config.Resolved) (*checkedProject, []Diagnostic, error) {
	var errs, readErrs, warnings config.Errors
	bibSrc, err := p.ReadBibliography()
	if err != nil && !errors.As(err, &readErrs) {
		return nil, nil, err
	}
	bibUnread := len(readErrs) > 0
	cslSrc, err := p.ReadCSL()
	if err != nil {
		var list config.Errors
		if !errors.As(err, &list) {
			return nil, nil, err
		}
		readErrs = append(readErrs, list...)
	}
	// A copy, because no stage changes its input (INV-ARCH-2).
	withFiles := *cfg
	withFiles.BibFile, withFiles.CSLFile = bibSrc, cslSrc
	cfg = &withFiles
	content, err := p.ParseContent()
	if err != nil && !errors.As(err, &errs) {
		return nil, nil, err
	}
	if content != nil {
		warnings = append(warnings, content.Warnings...)
	}
	var checked *checkedProject
	if err == nil {
		res, err := resolve.Check(content.Doc, content.Labels, resolve.BibEntries(bibSrc, p.Bibliography), cfg)
		if err != nil && !errors.As(err, &errs) {
			return nil, nil, err
		}
		if bibUnread {
			// Without the keys every citation would look unknown.
			errs = slices.DeleteFunc(errs, func(e *config.Error) bool {
				return e.Code == resolve.CodeUnknownCitation
			})
		}
		warnings = append(warnings, res.Warnings...)
		checked = &checkedProject{cfg: cfg, doc: content.Doc, result: res, copies: map[string]string{
			bibliographyCopy: p.Bibliography, cslCopy: p.CSLFile,
		}}
	}
	diags := DiagnosticsFromConfig(append(readErrs, errs...))
	if len(diags) > 0 {
		checked = nil
	}
	for _, d := range DiagnosticsFromConfig(warnings) {
		d.Severity = SeverityWarning
		diags = append(diags, d)
	}
	return checked, diags, nil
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
// slashes, as in the doc 09 examples. Paths outside the project (embedded
// templates) are kept as they are.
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
