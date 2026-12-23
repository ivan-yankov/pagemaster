package project

import (
	"errors"
	"io/fs"
	"os"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// ParseContent reads the content files and parses them, in the order of
// `content:`, into one document (doc 03, Multi-file content). Source errors
// are returned together with the content. If a file cannot be read, nothing
// is parsed: the content is nil and the error lists every such file.
func (p *Project) ParseContent() (*md.Content, error) {
	files := make([]md.File, 0, len(p.Content))
	var errs config.Errors
	for _, name := range p.Content {
		src, err := os.ReadFile(resolvePath(p.Dir, name))
		if err != nil {
			// The error names the file as written, so the resolved path in
			// the system error is left out.
			var pathErr *fs.PathError
			if errors.As(err, &pathErr) {
				err = pathErr.Err
			}
			errs = append(errs, &config.Error{File: name, Code: CodeRead,
				Message: "cannot read content file: " + err.Error(),
				Hint:    "check that the path names a regular file and that you have permission to read it"})
			continue
		}
		files = append(files, md.File{Name: name, Src: src})
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return md.ParseFiles(files)
}
