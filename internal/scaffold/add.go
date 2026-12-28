package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// Error codes of `pgm add` (doc 09, "Output and errors of `pgm add`").
const (
	CodeAddContent = "E-ADD-CONTENT"
	CodeAddNumber  = "E-ADD-NUMBER"
	CodeAddWrite   = "E-ADD-WRITE"
)

const (
	hintAddPermissions = "check the permissions and the free space"
	hintAddInTheWay    = "move or rename it"
	hintAddLink        = "replace the link with a real file or directory"
)

// maxChapter is the highest chapter number (doc 11, File names).
const maxChapter = 999

var (
	slugForm     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	chapterName  = regexp.MustCompile(`(?s)^([0-9]{1,3})-.*\.md$`)
	appendixName = regexp.MustCompile(`(?s)^([A-Za-z])-.*\.md$`)
)

// Addition is a new content file that passed all checks and is not written yet
// (doc 11, Adding content files).
type Addition struct {
	dir     string // the project
	entry   string // the new file as written in content, with /
	content string // the text of the new file
	config  []byte // the new pgm.yml
	perm    fs.FileMode
	// remove deletes one file or empty directory when Write cleans up.
	remove func(name string) error
}

// NewAddition does steps 1 to 3 of doc 11, "Order of work", for the project in
// dir. kind is "chapter" or "appendix". It writes nothing. A wrong argument is a
// UsageError; any other problem that the user can fix is config.Errors.
func NewAddition(dir, kind, slug string) (*Addition, error) {
	if kind != "chapter" && kind != "appendix" {
		return nil, usagef("unknown kind %q; use chapter or appendix", kind)
	}
	if !slugForm.MatchString(slug) {
		return nil, usagef("invalid slug %q: use lower-case ASCII letters and digits, with single hyphens between words, for example getting-started", slug)
	}
	p, err := project.Load(dir)
	if err != nil {
		return nil, err
	}
	parsed, err := p.ParseContent()
	if err != nil {
		return nil, err
	}

	start := findAppendix(p.Content, parsed.Doc)
	a := &Addition{dir: dir, content: "{pagebreak}\n\n# " + heading(slug) + "\n", remove: os.Remove}
	place := len(p.Content)
	if kind == "chapter" {
		a.entry, err = nextChapter(dir, slug)
	} else {
		a.entry, err = nextAppendix(dir, slug)
		if start == nil {
			a.content = "{appendix}\n\n" + a.content
		}
	}
	if err != nil {
		return nil, err
	}
	if kind == "chapter" && start != nil {
		if err := start.checkChapterBefore(p); err != nil {
			return nil, err
		}
		place = start.file
	}
	if err := a.prepareConfig(place); err != nil {
		return nil, err
	}
	target := a.path(a.entry)
	if st, err := checkAddPath(target, false); err != nil {
		return nil, err
	} else if st != nil {
		return nil, targetExists(target)
	}
	return a, nil
}

// String returns the output of `pgm add` (doc 09).
func (a *Addition) String() string {
	return fmt.Sprintf("create %s\nupdate %s\n", a.entry, project.ConfigFile)
}

// path returns the location of a slash-separated path of the project.
func (a *Addition) path(name string) string {
	return filepath.Join(a.dir, filepath.FromSlash(name))
}

// prepareConfig checks pgm.yml and sets its new text, with the entry at the
// index place of content.
func (a *Addition) prepareConfig(place int) error {
	name := a.path(project.ConfigFile)
	st, err := checkAddPath(name, false)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(name)
	if err != nil {
		return cannotAdd(name, "read", err)
	}
	if a.config, err = insertEntry(name, old, place, a.entry); err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return cannotAdd(name, "write", err)
	}
	a.perm = 0o644
	if st != nil { // it can disappear after the check
		a.perm = st.Mode().Perm()
	}
	return f.Close()
}

// heading returns the heading text for slug.
func heading(slug string) string {
	return strings.ToUpper(slug[:1]) + strings.ReplaceAll(slug[1:], "-", " ")
}

// nextChapter returns the path of a new chapter in the project dir.
func nextChapter(dir, slug string) (string, error) {
	highest := 0
	err := eachMatch(filepath.Join(dir, "chapters"), chapterName, func(number string) {
		n, _ := strconv.Atoi(number) // one to three digits
		highest = max(highest, n)
	})
	if err != nil {
		return "", err
	}
	if highest >= maxChapter {
		return "", addError(filepath.Join(dir, "chapters"), 0, CodeAddNumber,
			fmt.Sprintf("no chapter number is left after %d", maxChapter), "rename the file with the highest number")
	}
	return fmt.Sprintf("chapters/%02d-%s.md", highest+1, slug), nil
}

// nextAppendix returns the path of a new appendix in the project dir.
func nextAppendix(dir, slug string) (string, error) {
	next := byte('a')
	err := eachMatch(filepath.Join(dir, "appendices"), appendixName, func(letter string) {
		next = max(next, strings.ToLower(letter)[0]+1)
	})
	if err != nil {
		return "", err
	}
	if next > 'z' {
		return "", addError(filepath.Join(dir, "appendices"), 0, CodeAddNumber,
			"no appendix letter is left after z", "rename the file with the highest letter")
	}
	return fmt.Sprintf("appendices/%c-%s.md", next, slug), nil
}

// eachMatch calls visit with the first group of form for every name in dir that
// matches. A missing directory has no names.
func eachMatch(dir string, form *regexp.Regexp, visit func(group string)) error {
	if st, err := checkAddPath(dir, true); st == nil || err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return cannotAdd(dir, "read", err)
	}
	for _, e := range entries {
		if m := form.FindStringSubmatch(e.Name()); m != nil {
			visit(m[1])
		}
	}
	return nil
}

// checkAddPath checks that name is a directory or a regular file, and no link.
// The result is nil when name does not exist.
func checkAddPath(name string, wantDir bool) (fs.FileInfo, error) {
	st, err := os.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, cannotAdd(name, "read", err)
	case st.Mode()&fs.ModeSymlink != 0:
		return nil, addError(name, 0, CodeAddWrite, "this is a symbolic link, and pgm add does not follow links", hintAddLink)
	case wantDir && !st.IsDir():
		return nil, addError(name, 0, CodeAddWrite, "this is not a directory", hintAddInTheWay)
	case !wantDir && !st.Mode().IsRegular():
		return nil, addError(name, 0, CodeAddWrite, "this is not a regular file", hintAddInTheWay)
	}
	return st, nil
}

// addError is one error of `pgm add`. line is 0 when the error has no line.
func addError(name string, line int, code, message, hint string) error {
	return config.Errors{{File: printable(filepath.ToSlash(name)), Line: line, Code: code, Message: message, Hint: hint}}
}

func targetExists(name string) error {
	return addError(name, 0, CodeAddWrite, "the file already exists", hintAddInTheWay)
}

// cannotAdd is a system error; verb is what failed.
func cannotAdd(name, verb string, err error) error {
	return addError(name, 0, CodeAddWrite, "cannot "+verb+": "+reason(err), hintAddPermissions)
}
