package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Error codes of `pgm init` (doc 09, "Errors of pgm init").
const (
	// CodeDir: the target is not empty and --force is missing, or it is not a
	// directory.
	CodeDir = "E-INIT-DIR"
	// CodeWrite: a file or directory cannot be created.
	CodeWrite = "E-INIT-WRITE"
)

const (
	hintPermissions = "check the permissions and the free space, or choose another directory"
	hintInTheWay    = "move or rename it, or choose another directory"
)

func dirError(name, message, hint string) error {
	return newError(name, CodeDir, message, hint)
}

func writeError(name, message, hint string) error {
	return newError(name, CodeWrite, message, hint)
}

func cannotWrite(name string, err error) error {
	return writeError(name, "cannot write: "+reason(err), hintPermissions)
}

func newError(name, code, message, hint string) error {
	return config.Errors{{File: printable(filepath.ToSlash(name)), Code: code, Message: message, Hint: hint}}
}

// reason returns the text of a system error without the path, which the message
// already starts with.
func reason(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		err = linkErr.Err
	}
	return err.Error()
}

// printable quotes a path that would break the line of a message.
func printable(name string) string {
	if textProblem(name) == "" && !strings.ContainsRune(name, '\uFEFF') {
		return name
	}
	return strconv.Quote(name)
}
