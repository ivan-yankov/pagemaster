package project

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"unicode/utf8"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// ParseContent reads the content files and parses them, in the order of
// `content:`, into one document (doc 03, Multi-file content). Source errors
// are returned together with the content. If a file cannot be read or is not
// valid UTF-8, nothing is parsed: the content is nil and the error lists every
// such file. An empty file is a warning in the content.
func (p *Project) ParseContent() (*md.Content, error) {
	files := make([]md.File, 0, len(p.Content))
	var errs, warnings config.Errors
	for _, name := range p.Content {
		src, err := p.readFile(name, "content")
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if isEmpty(src) {
			warnings = append(warnings, &config.Error{File: name, Code: CodeEmptyContent,
				Message: "the content file is empty", Hint: "write text in the file, or remove it from content"})
		}
		files = append(files, md.File{Name: name, Src: src})
	}
	if len(errs) > 0 {
		return nil, errs
	}
	content, err := md.ParseFiles(files)
	if content != nil {
		content.Warnings = append(warnings, content.Warnings...)
	}
	return content, err
}

// isEmpty reports whether a content file has only white space after an optional
// byte order mark (doc 04, Missing and empty content).
func isEmpty(src []byte) bool {
	return len(bytes.TrimSpace(bytes.TrimPrefix(src, []byte("\ufeff")))) == 0
}

// ReadBibliography reads the bibliography file. The source is nil if the
// project has none. A file that cannot be read or is not valid UTF-8 is a
// config.Errors.
func (p *Project) ReadBibliography() ([]byte, error) {
	return p.readOptional(p.Bibliography, "bibliography")
}

// ReadCSL reads the CSL file of the citation style. The source is nil if
// bibliography_style is not a path. A file that cannot be read or is not valid
// UTF-8 is a config.Errors.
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

// readFile reads the file name, as written in pgm.yml, and checks that it is
// valid UTF-8. what is the role of the file in the error message.
func (p *Project) readFile(name, what string) ([]byte, *config.Error) {
	src, err := os.ReadFile(resolvePath(p.Dir, name))
	if err == nil {
		if line := invalidLine(src); line > 0 {
			return nil, &config.Error{File: name, Line: line, Code: CodeEncoding,
				Message: what + " file is not valid UTF-8", Hint: "save the file as UTF-8"}
		}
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

// invalidLine returns the line of the first byte of src that is not part of a
// valid UTF-8 character, or 0 when there is none.
func invalidLine(src []byte) int {
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRune(src[i:])
		if r == utf8.RuneError && size == 1 { // a real U+FFFD has three bytes
			return 1 + bytes.Count(src[:i], []byte("\n"))
		}
		i += size
	}
	return 0
}
