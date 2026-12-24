package typst

import (
	"os"
	"path/filepath"
	"runtime"
)

// Home returns the pgm home directory (D-42), or "" when it is not known.
func Home() string {
	if home := os.Getenv("PGM_HOME"); home != "" {
		return home
	}
	user, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(user, ".pgm")
}

// Platform returns the platform of this binary, e.g. "linux/amd64".
func Platform() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}
