package ir

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Label error codes (doc 03, Labels).
const (
	CodeLabelDuplicate = "E-SRC-LABEL-DUPLICATE"
	CodeLabelSyntax    = "E-SRC-LABEL-SYNTAX"
)

// LabelKinds returns the label kinds of doc 03 in their documented order.
func LabelKinds() []string {
	return []string{"sec", "eq", "fig", "tbl", "sch", "app", "lst"}
}

// Label is one defined label "kind:name" and where it was defined.
type Label struct {
	Kind string
	Name string
	Pos  Pos
}

// Labels is the label table of one document. Labels are global across
// content files (doc 03, Multi-file content) and unique (INV-SRC-6).
type Labels struct {
	byLabel map[string]Label
}

// NewLabels returns an empty label table.
func NewLabels() *Labels {
	return &Labels{byLabel: map[string]Label{}}
}

// Add defines label at pos. It returns a *config.Error with
// CodeLabelSyntax if the label is not "kind:name" with a known kind and a
// name in [a-z0-9_-]+, and CodeLabelDuplicate if the label is already
// defined. The error is at pos; the message of CodeLabelDuplicate names the
// first definition. On error the table is unchanged.
func (t *Labels) Add(label string, pos Pos) error {
	kind, name, err := parseLabel(label, pos)
	if err != nil {
		return err
	}
	if prev, ok := t.byLabel[label]; ok {
		return posError(pos, CodeLabelDuplicate,
			fmt.Sprintf("duplicate label %q, first defined at %s", label, prev.Pos),
			"rename one of the labels; labels are unique across all content files")
	}
	t.byLabel[label] = Label{Kind: kind, Name: name, Pos: pos}
	return nil
}

// Lookup returns the label definition, if any.
func (t *Labels) Lookup(label string) (Label, bool) {
	l, ok := t.byLabel[label]
	return l, ok
}

// Names returns every defined label as "kind:name", sorted, so that callers
// never depend on map order (INV-CLI-2).
func (t *Labels) Names() []string {
	out := make([]string, 0, len(t.byLabel))
	for l := range t.byLabel {
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

// parseLabel splits and validates "kind:name".
func parseLabel(label string, pos Pos) (kind, name string, err error) {
	kind, name, ok := strings.Cut(label, ":")
	if !ok {
		return "", "", posError(pos, CodeLabelSyntax,
			fmt.Sprintf("label %q is not of the form kind:name", label),
			"write the label as kind:name, for example sec:intro")
	}
	if !isKind(kind) {
		return "", "", posError(pos, CodeLabelSyntax,
			fmt.Sprintf("label %q has unknown kind %q", label, kind),
			"use one of the kinds "+strings.Join(LabelKinds(), ", "))
	}
	if !validName(name) {
		return "", "", posError(pos, CodeLabelSyntax,
			fmt.Sprintf("label %q has an invalid name %q", label, name),
			"label names use only lowercase letters a-z, digits, '_' and '-'")
	}
	return kind, name, nil
}

func isKind(k string) bool {
	for _, v := range LabelKinds() {
		if k == v {
			return true
		}
	}
	return false
}

// validName reports whether s matches [a-z0-9_-]+.
func validName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func posError(pos Pos, code, msg, hint string) *config.Error {
	return &config.Error{File: pos.File, Line: pos.Line, Col: pos.Col, Code: code, Message: msg, Hint: hint}
}
