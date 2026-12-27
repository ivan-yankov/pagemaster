package typst

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// Codes of environment problems. CodeVersionWarning replaces CodeVersion when
// a version mismatch is allowed.
const (
	CodeMissing        = "E-TYPST-MISSING"
	CodeVersion        = "E-TYPST-VERSION"
	CodeVersionWarning = "W-TYPST-VERSION"
)

const releasePage = "https://github.com/typst/typst/releases/tag/v" + PinnedTypstVersion

// installHint is shown when Typst is missing or has the wrong version.
const installHint = "install Typst " + PinnedTypstVersion +
	" with `pgm setup typst`, or from " + releasePage +
	" and put it in PATH, or name it with --typst-path"

// manualHint is for the errors of `pgm setup typst`, which must not suggest
// the command that failed.
const manualHint = "install Typst " + PinnedTypstVersion + " manually from " + releasePage +
	" and put it in PATH, or name it with --typst-path"

// EnvError is a problem of the environment, not of the document: Typst is
// missing, has the wrong version or cannot be installed. Returned as an error, the CLI maps it to
// exit code 3 (doc 09); Verify can also return it as a warning.
type EnvError struct {
	Code    string
	Message string
	Hint    string
	cause   error // may be nil
}

// Unwrap returns the error behind the problem, if there is one.
func (e *EnvError) Unwrap() error { return e.cause }

func (e *EnvError) Error() string {
	return fmt.Sprintf("%s: %s (hint: %s)", e.Code, e.Message, e.Hint)
}

// Locate returns the absolute path of the Typst binary: explicit
// (--typst-path), then pgmHome/bin/typst, then PATH. A nil explicit or an empty
// pgmHome means "not set". An unusable explicit path, also an empty one, is an
// error: silently running another binary than the one the user named would be
// wrong.
func Locate(explicit *string, pgmHome string) (string, error) {
	if explicit != nil {
		// filepath.Abs would turn it into the working directory.
		if *explicit == "" {
			return "", missing("cannot use --typst-path: the path is empty")
		}
		path, err := executable(*explicit)
		if err != nil {
			return "", missing(fmt.Sprintf("cannot use --typst-path: %v", err))
		}
		return path, nil
	}
	if pgmHome != "" {
		if path, err := executable(filepath.Join(pgmHome, "bin", "typst")); err == nil {
			return path, nil
		}
	}
	path, err := exec.LookPath("typst")
	if err != nil {
		return "", missing(fmt.Sprintf("Typst not found: %v", err))
	}
	return path, nil
}

// executable returns the absolute path of the executable file at path. The
// path is made absolute first, because exec.LookPath searches PATH for a bare
// name.
func executable(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return exec.LookPath(abs)
}

func missing(message string) *EnvError {
	return &EnvError{Code: CodeMissing, Message: message, Hint: installHint}
}
