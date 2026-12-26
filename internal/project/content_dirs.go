package project

import (
	"fmt"
	"path/filepath"
)

// ContentDirs returns config.Resolved.ContentDirs of the project.
func (p *Project) ContentDirs() (map[string]string, error) {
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
