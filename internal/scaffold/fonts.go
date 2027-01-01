package scaffold

import (
	"io/fs"
	"path"

	"github.com/ivan-yankov/pagemaster/assets"
)

// fontsDir has the same name in the embedded assets and in a project.
const fontsDir = "fonts"

// addFonts returns files with the embedded fonts that are not among them (doc 11,
// INV-INIT-7). files has the scaffold of typ. An entry of the scaffold that is in
// the way of a font file is a UsageError that names the first one in path order.
func addFonts(typ template, files []file) ([]file, error) {
	isDir := map[string]bool{} // by path, for every entry and its parents
	for _, f := range files {
		isDir[f.path] = f.isDir
		for dir := path.Dir(f.path); dir != "."; dir = path.Dir(dir) {
			isDir[dir] = true
		}
	}
	err := fs.WalkDir(assets.FS, fontsDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dir, exists := isDir[name]
		if exists && dir != d.IsDir() {
			return usagef("template %q cannot be used as a type: %s/%s is in the way of an embedded font file; move or rename it",
				typ.name, scaffoldDir, name)
		}
		if exists || d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(assets.FS, name)
		files = append(files, file{path: name, data: data})
		return err
	})
	return files, err
}
