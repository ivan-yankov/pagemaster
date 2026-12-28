package scaffold

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/i18n"
)

// maxName is the longest name in bytes: <name>.pdf has at most 255 (doc 04,
// "Output name").
const maxName = 251

// values are the texts for the placeholders. An empty author or template is
// not set.
type values struct {
	name, title, author, language, template string
}

// resolveValues checks the text arguments and fills in the defaults (doc 11,
// "Scaffolding command"). It also returns the target directory. The template
// stays empty.
func resolveValues(o Options) (v values, dir string, err error) {
	name, dir, err := nameAndDir(o)
	if err != nil {
		return values{}, "", err
	}
	v = values{name: name, title: o.Title, author: o.Author, language: o.Language}
	if v.title == "" {
		v.title = name
	}
	for _, text := range []struct{ flag, value string }{{"title", v.title}, {"author", v.author}} {
		if problem := textProblem(text.value); problem != "" {
			return values{}, "", usagef("--%s: %q %s", text.flag, text.value, problem)
		}
	}
	return v, dir, checkLanguage(v.language)
}

// nameAndDir returns the project name and the target directory. Each of them
// gives the default of the other.
func nameAndDir(o Options) (name, dir string, err error) {
	switch {
	case o.Dir == nil && o.Name == nil:
		return "", "", usagef("give a directory or --name")
	case o.Dir != nil && *o.Dir == "":
		return "", "", usagef("the directory is empty; use . for the current directory")
	case o.Name != nil:
		name = *o.Name
		if problem := nameProblem(name); problem != "" {
			return "", "", usagef("--name: %q %s", name, problem)
		}
		if o.Dir != nil {
			return name, *o.Dir, nil
		}
		if name == "." || name == ".." {
			return "", "", usagef("--name: %q is not a directory name; give the directory too", name)
		}
		return name, name, nil
	}
	abs, err := filepath.Abs(*o.Dir)
	if err != nil {
		return "", "", err
	}
	name = filepath.Base(abs)
	if problem := nameProblem(name); problem != "" {
		return "", "", usagef("the name of the directory, %q, %s; set another project name with --name", name, problem)
	}
	return name, *o.Dir, nil
}

// nameProblem returns why name cannot be a project name, or "". It is the rule
// for the default output name (doc 04, "Output name"), which internal/project
// applies when the project is loaded.
func nameProblem(name string) string {
	switch {
	case name == "":
		return "is empty"
	case strings.ContainsAny(name, `/\`):
		return `contains "/" or "\"`
	case len(name) > maxName:
		return fmt.Sprintf("is %d bytes long, more than %d", len(name), maxName)
	}
	return textProblem(name)
}

// textProblem returns why s cannot be written into a project, or "" (doc 11,
// "Placeholders").
func textProblem(s string) string {
	switch {
	case !utf8.ValidString(s):
		return "is not valid UTF-8"
	case strings.ContainsFunc(s, isControlOrLineSeparator):
		return "contains a control character or a line separator"
	}
	return ""
}

func isControlOrLineSeparator(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

// checkLanguage reports a language without a built-in locale.
func checkLanguage(lang string) error {
	_, err := i18n.Load(lang, config.Position{}, "")
	var errs config.Errors
	if errors.As(err, &errs) && len(errs) > 0 && errs[0].Code == i18n.CodeLang {
		return usagef("--lang: %s; %s", errs[0].Message, errs[0].Hint)
	}
	return err
}
