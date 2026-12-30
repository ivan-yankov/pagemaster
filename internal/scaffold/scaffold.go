// Package scaffold creates new document projects from templates (doc 11).
package scaffold

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Options are the arguments of `pgm init`. A nil pointer means that the
// argument is not given.
type Options struct {
	Type      string
	Dir       *string
	Name      *string
	Title     string // empty: the name
	Author    string // empty: not set
	Language  string
	Template  *string // nil: the type
	Force     bool    // allow a directory that is not empty and keep its files
	Overwrite bool    // with Force: replace files that the template also has
}

// UsageError is a wrong argument (exit code 2, doc 09). It has no error code.
type UsageError string

// Error returns the message.
func (e UsageError) Error() string { return string(e) }

func usagef(format string, args ...any) error {
	return UsageError(fmt.Sprintf(format, args...))
}

// Plan is a new project that passed all checks and is not written yet.
type Plan struct {
	dir   string
	files []plannedFile
}

type plannedFile struct {
	file
	action action
}

// action is what happens to one file. It is the first word of its output line.
type action string

const (
	create    action = "create"
	keep      action = "keep"
	overwrite action = "overwrite"
)

// NewPlan checks the arguments and the target directory and returns what to
// write. It writes nothing. A wrong argument is a UsageError; a problem with a
// template or the target is config.Errors.
func NewPlan(o Options) (*Plan, error) {
	if o.Overwrite && !o.Force {
		return nil, usagef("--overwrite needs --force")
	}
	files, dir, err := newProject(o)
	if err != nil {
		return nil, err
	}
	dir = filepath.Clean(dir) // a final slash would hide a link or a file
	planned, err := checkTarget(dir, files, o.Force, o.Overwrite)
	if err != nil {
		return nil, err
	}
	return &Plan{dir: dir, files: planned}, nil
}

// newProject returns the files of the project and its directory. It does not
// look at the directory.
func newProject(o Options) (files []file, dir string, err error) {
	typ, err := findTemplate("type", o.Type)
	if err != nil {
		return nil, "", err
	}
	if !typ.hasScaffold() {
		return nil, "", usagef("template %q cannot be used as a type: it has no %s", o.Type, scaffoldConfig)
	}
	source := typ
	if o.Template != nil {
		if source, err = findTemplate("template", *o.Template); err != nil {
			return nil, "", err
		}
	}
	v, dir, err := resolveValues(o)
	if err != nil {
		return nil, "", err
	}
	if !source.local {
		v.template = source.name
	}
	files, err = projectFiles(typ, source, v)
	return files, dir, err
}

// String returns the output of `pgm init`: one line per file, sorted by path.
func (p *Plan) String() string {
	var b strings.Builder
	for _, f := range p.files {
		if !f.isDir {
			fmt.Fprintf(&b, "%s %s\n", f.action, printable(f.path))
		}
	}
	return b.String()
}
