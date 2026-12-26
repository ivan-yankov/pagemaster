package cli

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/emit"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// buildDir is the project directory of all generated files (doc 01).
const buildDir = project.BuildDir

// codeBuildWrite: build/ or a file in it cannot be written (doc 08, "Generated
// files").
const codeBuildWrite = "E-BUILD-WRITE"

// writeBuildDir writes the generated files into build/ of the project and
// removes the PDF of an earlier build, which Typst would otherwise write into.
// Links are not followed, so nothing outside build/ changes. A problem is
// returned as config.Errors.
func writeBuildDir(project string, files []emit.File, pdf string) error {
	dir := filepath.Join(project, buildDir)
	if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return buildWriteError(buildDir, err)
	}
	st, err := os.Lstat(dir)
	if err != nil {
		return buildWriteError(buildDir, err)
	}
	if !st.IsDir() {
		what := "build is not a directory"
		if st.Mode()&fs.ModeSymlink != 0 {
			what = "build is a symbolic link; pgm writes only inside the project"
		}
		return config.Errors{{File: buildDir, Code: codeBuildWrite, Message: what,
			Hint: "move or delete it; pgm creates the directory"}}
	}
	for _, f := range files {
		if err := replaceFile(filepath.Join(dir, f.Name), f.Data); err != nil {
			return buildWriteError(path.Join(buildDir, f.Name), err)
		}
	}
	if err := removeOld(filepath.Join(dir, pdf)); err != nil {
		return buildWriteError(path.Join(buildDir, pdf), err)
	}
	return nil
}

// replaceFile writes a new file at name. Writing into an existing one would
// change the target of a symbolic or hard link.
func replaceFile(name string, data []byte) error {
	if err := removeOld(name); err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// removeOld removes the file or link at name, if there is one.
func removeOld(name string) error {
	if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func buildWriteError(file string, err error) error {
	// The message starts with the file, so the path in the system error is
	// left out.
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	return config.Errors{{File: file, Code: codeBuildWrite, Message: "cannot write: " + err.Error(),
		Hint: "check the permissions and the free space, or delete build/ and build again"}}
}
