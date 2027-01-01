package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// scaffoldDir is the directory of a template with the files of a new project.
const scaffoldDir = "scaffold"

// scaffoldConfig is the file that a template needs to be a type.
const scaffoldConfig = scaffoldDir + "/" + project.ConfigFile

// template is a built-in or a local template (doc 11, "Templates").
type template struct {
	name  string
	dir   string // for messages
	local bool
	fsys  fs.FS
}

// file is a file or an empty directory of a new project. path is relative to
// the project and has forward slashes.
type file struct {
	path  string
	data  []byte
	isDir bool
}

// findTemplate returns the template name. One in ./templates/ wins over a
// built-in one. what names the argument in the message.
func findTemplate(what, name string) (template, error) {
	// The base template cannot be selected, also when a local one has its name (D-27).
	if name != "" && name != "." && name != ".." && name != "base" && !strings.ContainsAny(name, `/\`) {
		dir := filepath.Join(project.LocalTemplatesDir, name)
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return template{name: name, dir: dir, local: true, fsys: os.DirFS(dir)}, nil
		}
		if slices.Contains(project.BuiltinTemplates(), name) {
			dir := path.Join("templates", name)
			fsys, err := fs.Sub(assets.FS, dir)
			return template{name: name, dir: "(built-in)/" + dir, fsys: fsys}, err
		}
	}
	return template{}, usagef("unknown %s %q: use %s, or the name of a directory in ./%s/",
		what, name, strings.Join(project.BuiltinTemplates(), ", "), project.LocalTemplatesDir)
}

func (t template) hasScaffold() bool {
	st, err := fs.Stat(t.fsys, scaffoldConfig)
	return err == nil && st.Mode().IsRegular()
}

// projectFiles returns the scaffold of typ, with v for the placeholders, the
// unchanged config files from the root of source, and the embedded fonts, sorted
// by path in byte order.
// A config file name directly in the scaffold is a UsageError (doc 11,
// "Templates"). It comes before the error for a pgm.yml directly in a template,
// and that one before all read errors (doc 09, "Errors of pgm init").
func projectFiles(typ, source template, v values) ([]file, error) {
	configFiles := []string{"layout.yml", "styles.yml"}
	// Only names are compared, so a broken link or a directory is refused too.
	entries, readErr := fs.ReadDir(typ.fsys, scaffoldDir)
	for _, e := range entries {
		if slices.Contains(configFiles, e.Name()) {
			return nil, usagef("template %q cannot be used as a type: move %s/%s to the root of the template",
				typ.name, scaffoldDir, e.Name())
		}
	}
	if err := checkTemplateConfigs(typ, source); err != nil {
		return nil, err
	}
	if readErr != nil {
		return nil, typ.readError(scaffoldDir, readErr)
	}
	files, err := typ.scaffoldFiles()
	if err != nil {
		return nil, err
	}
	for i, f := range files {
		files[i].data = fillPlaceholders(f.path, f.data, v)
	}
	for _, name := range configFiles {
		data, err := source.read(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue // a local template may have only one of them
		}
		if err != nil {
			return nil, source.readError(name, err)
		}
		files = append(files, file{path: name, data: data})
	}
	if files, err = addFonts(typ, files); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}

// checkTemplateConfigs reports a pgm.yml directly in a local template, one error
// per template, sorted by path.
func checkTemplateConfigs(typ, source template) error {
	templates := []template{typ}
	if source.dir != typ.dir {
		templates = append(templates, source)
	}
	var errs config.Errors
	for _, t := range templates {
		if !t.local {
			continue
		}
		// A directory that cannot be searched is left to the read errors of init.
		if e := project.CheckTemplateConfig(t.dir); e != nil && e.Code == project.CodeTemplateConfig {
			e.File = printable(filepath.ToSlash(e.File))
			errs = append(errs, e)
		}
	}
	if len(errs) == 0 {
		return nil
	}
	sort.Slice(errs, func(i, j int) bool { return errs[i].File < errs[j].File })
	return errs
}

func (t template) scaffoldFiles() (files []file, err error) {
	err = fs.WalkDir(t.fsys, scaffoldDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return t.readError(name, err)
		}
		target := strings.TrimPrefix(name, scaffoldDir+"/")
		if d.IsDir() {
			entries, err := fs.ReadDir(t.fsys, name)
			if err != nil {
				return t.readError(name, err)
			}
			if len(entries) == 0 {
				files = append(files, file{path: target, isDir: true})
			}
			return nil
		}
		data, err := t.read(name)
		if err != nil {
			return t.readError(name, err)
		}
		files = append(files, file{path: target, data: data})
		return nil
	})
	return files, err
}

// read returns the content of a regular file. Anything else, such as a named
// pipe, could block.
func (t template) read(name string) ([]byte, error) {
	st, err := fs.Stat(t.fsys, name)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	return fs.ReadFile(t.fsys, name)
}

func (t template) readError(name string, err error) error {
	return writeError(path.Join(filepath.ToSlash(t.dir), name), "cannot read the template: "+reason(err),
		"check the file in the template and its permissions")
}
