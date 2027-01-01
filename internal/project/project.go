// Package project locates a document project and reads its pgm.yml: content
// order, template, language and the paths of the bibliography and of its style
// (doc 01 stage 1, doc 11).
package project

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// ConfigFile is the project file that marks a document project (doc 11).
const ConfigFile = "pgm.yml"

// Project error codes.
const (
	// CodeMissingFile: a file named in pgm.yml (content, bibliography, a CSL
	// path in bibliography_style) or an image does not exist or is a directory.
	CodeMissingFile = "E-PRJ-MISSING-FILE"
	// CodeBuildPath: a file named in pgm.yml or an image is in build/, whether it
	// exists or not.
	CodeBuildPath = "E-PRJ-BUILD-PATH"
	// CodeRead: a file named in pgm.yml exists but cannot be read.
	CodeRead = "E-PRJ-READ"
	// CodeEncoding: a file named in pgm.yml is not valid UTF-8.
	CodeEncoding = "E-PRJ-ENCODING"
	// CodeNoContent: pgm.yml lists no content file.
	CodeNoContent = "E-PRJ-NO-CONTENT"
	// CodeEmptyContent: a content file is empty or has only white space.
	CodeEmptyContent = "W-PRJ-EMPTY-CONTENT"
	// CodeFileName: a config file has a wrong name, such as layout.yaml.
	CodeFileName = "E-PRJ-FILE-NAME"
	// CodeNoConfig: the directory has no pgm.yml.
	CodeNoConfig = "E-PRJ-NO-CONFIG"
	// CodeTemplateConfig: a local template has a pgm.yml directly in its
	// directory.
	CodeTemplateConfig = "E-PRJ-TEMPLATE-CONFIG"
)

// hintBuildPath is the hint of CodeBuildPath.
const hintBuildPath = "move the file out of build/ and fix the path; pgm overwrites and deletes files there"

// cslSuffix marks a bibliography_style that is a path, not the name of a style
// (doc 07).
const cslSuffix = ".csl"

// BuildDir is the project directory of all generated files (doc 01).
const BuildDir = "build"

// LocalTemplatesDir is the directory of project-local templates (doc 11).
const LocalTemplatesDir = "templates"

// Project is a located document project. Paths in Content, Bibliography
// and CSLFile are as written in pgm.yml: absolute, or relative to Dir
// (doc 11, Referenced paths).
type Project struct {
	Dir      string
	Config   *config.PGM
	Content  []string
	Template string
	Language string
	// LanguagePos is the position of the language key in pgm.yml. It is
	// the zero value when the language is not set (absent or null).
	LanguagePos  config.Position
	Bibliography string
	// CSLFile is the path in bibliography_style. It is empty when the key is
	// not set or names a built-in style.
	CSLFile string
	// TemplateDir is the directory of a project-local template; it is empty
	// for a built-in template or when no template is set.
	TemplateDir string
}

// Load locates pgm.yml in dir, strictly decodes it and checks that the
// template exists and that the content, bibliography and CSL files exist and
// are not in build/. A project without content is not an error here, because not
// every command needs content (see CheckHasContent).
// A non-nil error is always config.Errors, in a deterministic order.
//
// When the only errors are missing files, files in build/ or an invalid output
// name, Load also returns the project, so callers can go on validating the rest
// of the configuration.
func Load(dir string) (*Project, error) {
	path := filepath.Join(dir, ConfigFile)
	if err := checkConfigPresent(dir, path); err != nil {
		return nil, config.Errors{err}
	}
	pgm, decodeErr := config.LoadPGM(path)
	keys, err := keyPositions(path)
	if err != nil {
		return nil, err
	}
	var errs config.Errors
	if decodeErr != nil {
		// Keep going with the keys that still have the right shape, so
		// missing files are reported together with the decode errors
		// (doc 01, error policy).
		errs = append(errs, decodeErr.(config.Errors)...)
		pgm = rawPGM(keys)
	}

	p := &Project{
		Dir:     dir,
		Config:  pgm,
		Content: append([]string(nil), pgm.Content...),
	}
	if pgm.Template != nil {
		p.Template = *pgm.Template
	}
	if pgm.Language != nil {
		p.Language = *pgm.Language
		lp := keys["language"].pos
		p.LanguagePos = config.Position{File: path, Line: lp.line, Col: lp.col}
	}
	if pgm.Bibliography != nil {
		p.Bibliography = *pgm.Bibliography
	}
	if s := pgm.BibliographyStyle; s != nil && strings.HasSuffix(*s, cslSuffix) {
		p.CSLFile = *s
	}

	fatal := decodeErr != nil
	if p.Template != "" {
		tdir, ok := findTemplate(dir, p.Template)
		if !ok {
			errs = append(errs, unknownTemplate(path, keys["template"].pos, p.Template, dir))
			fatal = true
		}
		p.TemplateDir = tdir
	}

	if e := checkOutputName(path, keys); e != nil {
		errs = append(errs, e)
	}
	checkFile := func(key, what, file, missingHint string) {
		if e := fileError(dir, what, file, missingHint); e != nil {
			e.File, e.Line, e.Col = path, keys[key].pos.line, keys[key].pos.col
			errs = append(errs, e)
		}
	}
	for _, f := range p.Content {
		checkFile("content", "content file", f, "create the file or remove it from content")
	}
	if p.Bibliography != "" {
		checkFile("bibliography", "bibliography file", p.Bibliography, "create the file or fix the bibliography path")
	}
	if p.CSLFile != "" {
		checkFile("bibliography_style", "citation style file", p.CSLFile,
			"create the file, fix the path, or use the name of a built-in style such as iso-690-numeric")
	}
	errs = sortErrors(errs)
	switch {
	case fatal:
		return nil, errs
	case len(errs) > 0:
		return p, errs
	}
	return p, nil
}

// sortErrors orders errors by line and column; errors at the same position
// keep their order (content order for content files). All errors of Load
// are in pgm.yml.
func sortErrors(errs config.Errors) config.Errors {
	sort.SliceStable(errs, func(i, j int) bool {
		a, b := errs[i], errs[j]
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	return errs
}

// rawPGM rebuilds the keys Load needs from the parsed pgm.yml when strict
// decoding failed. A key whose value has the wrong shape is left unset;
// strict decoding has already reported it.
func rawPGM(keys map[string]entry) *config.PGM {
	out := &config.PGM{}
	scalar := func(name string) *string {
		if e, ok := keys[name]; ok && e.value != nil && e.value.Kind == yaml.ScalarNode && e.value.Tag == "!!str" {
			v := e.value.Value
			return &v
		}
		return nil
	}
	out.Template = scalar("template")
	out.Language = scalar("language")
	out.Bibliography = scalar("bibliography")
	out.BibliographyStyle = scalar("bibliography_style")
	if e, ok := keys["content"]; ok && e.value != nil && e.value.Kind == yaml.SequenceNode {
		for _, item := range e.value.Content {
			if item.Kind == yaml.ScalarNode && item.Tag == "!!str" {
				out.Content = append(out.Content, item.Value)
			}
		}
	}
	return out
}

// checkConfigPresent reports a missing project directory or pgm.yml.
func checkConfigPresent(dir, path string) *config.Error {
	e := &config.Error{File: path, Code: CodeNoConfig}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		e.Message = "project directory does not exist"
		e.Hint = "pass the directory that contains pgm.yml, or create a project with pgm init"
		return e
	}
	if _, err := os.Stat(path); err != nil {
		e.Message = "no pgm.yml in the project directory"
		e.Hint = "run the command in a directory that contains pgm.yml, or create a project with pgm init"
		return e
	}
	return nil
}

// pos is a 1-based position of a key in pgm.yml.
type pos struct{ line, col int }

// entry is a key of pgm.yml: its position and its value node.
type entry struct {
	pos   pos
	value *yaml.Node
}

// keyPositions returns every top-level key of pgm.yml with its position and
// value. A file that does not parse gives an empty map; its syntax error is
// reported by strict decoding.
func keyPositions(path string) (map[string]entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, config.Errors{{File: path, Code: config.CodeRead,
			Message: fmt.Sprintf("cannot read config file: %v", err)}}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return map[string]entry{}, nil
	}
	return mappingEntries(doc.Content[0]), nil
}

// mappingEntries returns the entries of the mapping n by key. It is empty when
// n is not a mapping.
func mappingEntries(n *yaml.Node) map[string]entry {
	out := map[string]entry{}
	if n.Kind != yaml.MappingNode {
		return out
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		if _, dup := out[k.Value]; dup {
			continue // the first one wins; strict decoding reports the duplicate
		}
		out[k.Value] = entry{pos{k.Line, k.Column}, n.Content[i+1]}
	}
	return out
}

// at builds an error at position p of file.
func at(file string, p pos, code, msg, hint string) *config.Error {
	return &config.Error{File: file, Line: p.line, Col: p.col, Code: code, Message: msg, Hint: hint}
}

// resolvePath returns the location of a path written in pgm.yml: absolute,
// or relative to the project directory dir (doc 11, Referenced paths).
func resolvePath(dir, path string) string {
	path = filepath.FromSlash(path)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

// fileError checks a file named in pgm.yml. The error has no position. A file in
// build/ is not also reported as missing, because creating it there would be
// wrong (doc 04, Project error codes).
func fileError(dir, what, path, missingHint string) *config.Error {
	if inBuildDir(dir, path) {
		return &config.Error{Code: CodeBuildPath,
			Message: fmt.Sprintf("%s %q is in %s/", what, path, BuildDir),
			Hint:    hintBuildPath}
	}
	if e := missingFile(dir, path); e != "" {
		return &config.Error{Code: CodeMissingFile,
			Message: fmt.Sprintf("%s %q %s", what, path, e), Hint: missingHint}
	}
	return nil
}

// missingFile returns why the file path, as written in pgm.yml, cannot be
// used, or "" when it is a regular file.
func missingFile(dir, path string) string {
	st, err := os.Stat(resolvePath(dir, path))
	switch {
	case err != nil:
		return "does not exist"
	case st.IsDir():
		return "is a directory, not a file"
	}
	return ""
}

// findTemplate resolves a template name. A project-local template under
// templates/<name>/ takes precedence over a built-in one of the same name;
// the returned directory is empty for a built-in template.
func findTemplate(dir, name string) (string, bool) {
	if validName(name) {
		local := filepath.Join(dir, LocalTemplatesDir, name)
		if st, err := os.Stat(local); err == nil && st.IsDir() {
			return local, true
		}
	}
	for _, b := range BuiltinTemplates() {
		if b == name {
			return "", true
		}
	}
	return "", false
}

// validName reports whether name is a single path element, so a template
// name cannot point outside templates/.
func validName(name string) bool {
	return name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

// BuiltinTemplates returns the names of the selectable built-in templates
// (doc 11, "Templates"), sorted. The base template is always loaded first
// and is not selectable. The names are fixed rather than read from the
// embedded tree: go:embed drops directories that hold only dot files, so
// a template without layout.yml or styles.yml yet would not be found.
func BuiltinTemplates() []string {
	return []string{"article", "book", "presentation"}
}

// localTemplates returns the names of the templates under templates/ of
// the project, sorted.
func localTemplates(dir string) []string {
	entries, err := os.ReadDir(filepath.Join(dir, LocalTemplatesDir))
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func unknownTemplate(path string, p pos, name, dir string) *config.Error {
	known := append(BuiltinTemplates(), localTemplates(dir)...)
	sort.Strings(known)
	known = slices.Compact(known)
	hint := "use one of: " + strings.Join(known, ", ")
	if s := config.Suggest(name, known); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	return at(path, p, config.CodeValue,
		fmt.Sprintf("unknown template %q: not built in and not found under %s/", name, LocalTemplatesDir),
		hint)
}
