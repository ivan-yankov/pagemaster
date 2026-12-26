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
		src, err := p.readFile(name, "content")
		if err != nil {
			errs = append(errs, err)
			continue
		}
		files = append(files, md.File{Name: name, Src: src})
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return md.ParseFiles(files)
}

// ReadBibliography reads the bibliography file. The source is nil if the
// project has none. A file that cannot be read is a config.Errors.
func (p *Project) ReadBibliography() ([]byte, error) {
	return p.readOptional(p.Bibliography, "bibliography")
}

// ReadCSL reads the CSL file of the citation style. The source is nil if
// bibliography_style is not a path. A file that cannot be read is a
// config.Errors.
func (p *Project) ReadCSL() ([]byte, error) {
	return p.readOptional(p.CSLFile, "citation style")
}

// readOptional is readFile for a file that pgm.yml may leave out: the source is
// nil when name is empty.
func (p *Project) readOptional(name, what string) ([]byte, error) {
	if name == "" {
		return nil, nil
	}
	src, err := p.readFile(name, what)
	if err != nil {
		return nil, config.Errors{err}
	}
	return src, nil
}

// readFile reads the file name, as written in pgm.yml. what is the role of
// the file in the error message.
func (p *Project) readFile(name, what string) ([]byte, *config.Error) {
	src, err := os.ReadFile(resolvePath(p.Dir, name))
	if err == nil {
		return src, nil
	}
	// The error names the file as written, so the resolved path in the
	// system error is left out.
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	return nil, &config.Error{File: name, Code: CodeRead,
		Message: "cannot read " + what + " file: " + err.Error(),
		Hint:    "check that the path names a regular file and that you have permission to read it"}
}
