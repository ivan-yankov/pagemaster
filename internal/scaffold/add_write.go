package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// Write does steps 4 and 5 of doc 11, "Order of work": it creates the content
// file and replaces pgm.yml. After an error it removes what it created; the error
// is config.Errors with one E-ADD-WRITE, which names what is left.
func (a *Addition) Write() error {
	var created []string
	err := a.write(&created)
	var errs config.Errors
	if !errors.As(err, &errs) {
		return err
	}
	var left []string
	slices.Reverse(created) // a directory after its file
	for _, name := range created {
		if err := a.remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			left = append(left, printable(filepath.ToSlash(name)))
		}
	}
	if len(left) > 0 {
		errs[0].Message += "; these could not be removed: " + strings.Join(left, ", ")
	}
	return errs
}

// write adds every path that it creates to created.
func (a *Addition) write(created *[]string) error {
	dir := a.path(path.Dir(a.entry))
	switch err := os.Mkdir(dir, 0o755); {
	case err == nil:
		*created = append(*created, dir)
	case !errors.Is(err, fs.ErrExist):
		return cannotAdd(dir, "create the directory", err)
	default:
		if _, err := checkAddPath(dir, true); err != nil {
			return err
		}
	}

	target := a.path(a.entry)
	// O_EXCL: a file that appeared after the checks is not overwritten (INV-ADD-3).
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return targetExists(target)
	}
	if err != nil {
		return cannotAdd(target, "create the file", err)
	}
	*created = append(*created, target)
	if err := fill(f, []byte(a.content)); err != nil {
		return cannotAdd(target, "write", err)
	}

	name := a.path(project.ConfigFile)
	temp, err := os.CreateTemp(a.dir, project.ConfigFile+".*.tmp")
	if err != nil {
		return cannotAdd(name, "replace the file", err)
	}
	*created = append(*created, temp.Name())
	err = errors.Join(temp.Chmod(a.perm), fill(temp, a.config))
	if err == nil {
		err = os.Rename(temp.Name(), name)
	}
	if err != nil {
		return cannotAdd(name, "replace the file", err)
	}
	return nil
}

// fill writes data to f and closes it. The data is on the disk before pgm.yml is
// replaced.
func fill(f *os.File, data []byte) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
