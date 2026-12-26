package project

import (
	"fmt"
	"path"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeImageOutside: an image outside the project directory, or any image in a content
// file outside it.
const CodeImageOutside = "E-PRJ-IMAGE-OUTSIDE"

// CheckImages checks the image file of every figure of doc (doc 03, Figures). Its
// errors are config.Errors in document order, at most one for a figure. Any other error
// is an internal error.
func (p *Project) CheckImages(doc *ir.Document) error {
	dirs, err := p.ContentDirs()
	if err != nil {
		return err
	}
	var errs config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if f, ok := n.(*ir.Figure); ok {
			dir, ok := dirs[f.Pos.File]
			if !ok {
				dir = path.Dir(f.Pos.File)
			}
			if e := p.imageError(dir, f.Path); e != nil {
				e.File, e.Line, e.Col = f.Pos.File, f.Pos.Line, f.Pos.Col
				errs = append(errs, e)
			}
		}
		return true
	})
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// imageError checks the image with the path written in a content file whose directory,
// relative to the project directory, is dir. The error has no position.
func (p *Project) imageError(dir, written string) *config.Error {
	// Cleaned like the path that emit writes, so this is the file that Typst reads.
	file := path.Join(dir, written)
	if inBuildDir(p.Dir, file) {
		return &config.Error{Code: CodeBuildPath,
			Message: fmt.Sprintf("image %q is in %s/", written, BuildDir), Hint: hintBuildPath}
	}
	if file == ".." || strings.HasPrefix(file, "../") {
		return &config.Error{Code: CodeImageOutside,
			Message: fmt.Sprintf("image %q is outside the project directory, or its content file is", written),
			Hint:    "keep the image and the content file that uses it in the project directory, or link to the image there"}
	}
	if reason := missingFile(p.Dir, file); reason != "" {
		return &config.Error{Code: CodeMissingFile,
			Message: fmt.Sprintf("image %q %s", written, reason),
			Hint:    "create the image or fix the path, which is relative to the content file"}
	}
	return nil
}
