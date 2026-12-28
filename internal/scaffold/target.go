package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// checkTarget checks that files can be written into dir and returns what to do
// with each of them. It writes nothing. A missing permission or a full disk is
// found only by Write.
func checkTarget(dir string, files []file, force, replace bool) ([]plannedFile, error) {
	if err := checkDir(dir, force); err != nil {
		return nil, err
	}
	planned := make([]plannedFile, len(files))
	for i, f := range files {
		exists, err := checkPath(dir, f)
		if err != nil {
			return nil, err
		}
		planned[i] = plannedFile{f, create}
		if exists && replace {
			planned[i].action = overwrite
		} else if exists {
			planned[i].action = keep
		}
	}
	return planned, nil
}

// checkDir checks the project directory. It may be missing, empty, or a link to
// a directory; with force it may have files.
func checkDir(dir string, force bool) error {
	if _, err := os.Lstat(dir); err != nil {
		return checkMissingDir(dir, err)
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return dirError(dir, "this is not a directory", "choose another directory")
	}
	if force {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return writeError(dir, "cannot read the directory: "+reason(err), hintPermissions)
	}
	if len(entries) > 0 {
		return dirError(dir, "the directory is not empty",
			"choose another directory, or use --force to add the missing files and keep the existing ones")
	}
	return nil
}

// checkMissingDir checks that dir can be created: its nearest existing parent
// must be a directory. err is the reason why dir was not found.
func checkMissingDir(dir string, err error) error {
	for errors.Is(err, fs.ErrNotExist) {
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
		if _, err = os.Lstat(dir); err != nil {
			continue
		}
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			return writeError(dir, "this is not a directory, so nothing can be created in it", "choose another directory")
		}
		return nil
	}
	return writeError(dir, "cannot create the directory: "+reason(err), "choose another directory")
}

// checkPath checks the place of f in dir and reports whether f exists. A link
// at or above f is refused, because it can lead out of dir.
func checkPath(dir string, f file) (exists bool, err error) {
	elems := strings.Split(f.path, "/")
	for i := range elems {
		name := filepath.Join(dir, filepath.Join(elems[:i+1]...))
		st, err := os.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		wantDir := f.isDir || i < len(elems)-1
		switch {
		case err != nil:
			return false, writeError(name, "cannot create the file: "+reason(err), hintPermissions)
		case st.Mode()&fs.ModeSymlink != 0:
			return false, writeError(name, "this is a symbolic link, and pgm init does not follow links", "move or delete the link")
		case wantDir && !st.IsDir():
			return false, writeError(name, "a file is in the place of a directory", hintInTheWay)
		case !wantDir && !st.Mode().IsRegular():
			return false, writeError(name, "a directory or a special file is in the place of a file", hintInTheWay)
		}
	}
	return true, nil
}

// Write creates the project. Existing files that are kept are not opened.
func (p *Plan) Write() error {
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return cannotWrite(p.dir, err)
	}
	for _, f := range p.files {
		if f.action == keep {
			continue
		}
		name := filepath.Join(p.dir, filepath.FromSlash(f.path))
		parent := name
		if !f.isDir {
			parent = filepath.Join(p.dir, filepath.FromSlash(path.Dir(f.path)))
		}
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return cannotWrite(parent, err)
		}
		if f.isDir {
			continue
		}
		if err := writeFile(name, f.data, f.action == overwrite); err != nil {
			return cannotWrite(name, err)
		}
	}
	return nil
}

// writeFile writes a new file. An old one is removed first, because writing into
// it would change the other names of a hard link.
func writeFile(name string, data []byte, replace bool) error {
	if replace {
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}
