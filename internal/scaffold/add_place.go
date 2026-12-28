package scaffold

import (
	"errors"
	"slices"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// appendixStart is the first {appendix} at the top level of the document (doc
// 11, Place in content).
type appendixStart struct {
	file          int // index in content
	pos           ir.Pos
	contentBefore bool // its file has other content before it
}

// findAppendix returns nil when the document has no {appendix}. content are the
// names of the files of doc.
func findAppendix(content []string, doc *ir.Document) *appendixStart {
	for i, block := range doc.Children {
		d, ok := block.(*ir.Directive)
		if !ok || d.Name != "appendix" {
			continue
		}
		return &appendixStart{
			// The first {appendix} is in the first entry with this name,
			// also when content lists the file twice.
			file:          slices.Index(content, d.Pos.File),
			pos:           d.Pos,
			contentBefore: slices.ContainsFunc(doc.Children[:i], func(n ir.Node) bool { return hasNodeOf(n, d.Pos.File) }),
		}
	}
	return nil
}

// hasNodeOf reports whether a part of n is in file. The position of n is not
// enough: a list can continue from one file into the next (doc 03, Multi-file
// content).
func hasNodeOf(n ir.Node, file string) bool {
	found := false
	ir.Walk(n, func(n ir.Node) bool {
		found = found || n.Position().File == file
		return !found
	})
	return found
}

// checkChapterBefore checks that a chapter can be placed directly before the
// file with {appendix}.
func (s *appendixStart) checkChapterBefore(p *project.Project) error {
	if s.contentBefore {
		return addError(s.pos.File, s.pos.Line, CodeAddContent,
			"there is no place for a chapter: the file has other content before {appendix}",
			"move {appendix} to the start of its own file")
	}
	if s.file > 0 {
		return nil
	}
	front, err := hasFrontMatter(p)
	if err != nil {
		return err
	}
	if front {
		return addError(s.pos.File, s.pos.Line, CodeAddContent,
			"there is no place for a chapter: it would come before the front matter, which is allowed only in the first file",
			"move {appendix} to its own file after the first one")
	}
	return nil
}

// hasFrontMatter reports whether the first content file has front matter. It
// lets the parser read the file as a later one too, where front matter is an
// error, so that the rules for the block are only in internal/md. The file has no
// errors of its own.
func hasFrontMatter(p *project.Project) (bool, error) {
	twice := *p
	twice.Content = []string{p.Content[0], p.Content[0]}
	_, err := twice.ParseContent()
	var errs config.Errors
	if err != nil && !errors.As(err, &errs) {
		return false, err
	}
	return slices.ContainsFunc(errs, func(e *config.Error) bool { return e.Code == md.CodeFrontMatter }), nil
}
