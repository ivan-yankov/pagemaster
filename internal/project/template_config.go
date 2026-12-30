package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// hintTemplateConfig is the hint of CodeTemplateConfig.
const hintTemplateConfig = "move the values to the project's pgm.yml, or to scaffold/pgm.yml in the template for new projects"

// CheckTemplateConfig returns an error when the local template in templateDir
// has an entry named pgm.yml directly in its directory, and nil otherwise. The
// entry is not read, so a directory or a broken link counts too (doc 04, Project
// error codes). When the directory cannot be searched, the error has the code
// config.CodeRead instead.
func CheckTemplateConfig(templateDir string) *config.Error {
	path := filepath.Join(templateDir, ConfigFile)
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return &config.Error{File: path, Code: config.CodeRead,
			Message: "cannot look for a pgm.yml in the template directory", Hint: "check the permissions of the template directory"}
	}
	return &config.Error{File: path, Code: CodeTemplateConfig,
		Message: "a template cannot have its own pgm.yml", Hint: hintTemplateConfig}
}
