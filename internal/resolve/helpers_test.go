package resolve

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// file is a content file of a test document.
func file(name, src string) md.File { return md.File{Name: name, Src: []byte(src)} }

// checkFiles parses the files, which must be free of source errors, and
// checks the document against the .bib source. The configuration has a language
// and a pattern for every heading level.
func checkFiles(t *testing.T, bib string, files ...md.File) (*md.Content, *Result, config.Errors) {
	t.Helper()
	cfg := testConfig(t, "en", []string{"{n}", "{n}", "{n}", "{n}", "{n}", "{n}"})
	return checkFilesWith(t, cfg, bib, files...)
}

func checkFilesWith(t *testing.T, cfg *config.Resolved, bib string, files ...md.File) (*md.Content, *Result, config.Errors) {
	t.Helper()
	return checkFilesOptions(t, cfg, Options{}, bib, files...)
}

func checkFilesOptions(t *testing.T, cfg *config.Resolved, opts Options, bib string, files ...md.File) (*md.Content, *Result, config.Errors) {
	t.Helper()
	c, err := md.ParseFiles(files)
	if err != nil {
		t.Fatalf("the test source has source errors: %v", err)
	}
	res, err := Check(c.Doc, c.Labels, BibEntries([]byte(bib), "refs.bib"), cfg, opts)
	if res == nil {
		t.Fatalf("Check returned no result (err %v); it must return one also with errors", err)
	}
	if err == nil {
		return c, res, nil
	}
	var list config.Errors
	if !errors.As(err, &list) {
		t.Fatalf("Check error is %T, want config.Errors: %v", err, err)
	}
	return c, res, list
}

// at is the stable part of a message: "file:line:col CODE".
func at(pos, code string) string { return pos + " " + code }

// places returns the stable part of every message.
func places(list config.Errors) []string {
	var out []string
	for _, e := range list {
		out = append(out, at(fmt.Sprintf("%s:%d:%d", e.File, e.Line, e.Col), e.Code))
	}
	return out
}

// wantPlaces compares positions, codes and order.
func wantPlaces(t *testing.T, got config.Errors, want []string) {
	t.Helper()
	if g := places(got); !reflect.DeepEqual(g, want) {
		t.Errorf("got  %q\nwant %q\nmessages:\n%v", g, want, got)
	}
}

// wantHints: every message has a fix hint of one line (doc 01, INV-CLI-3).
func wantHints(t *testing.T, list config.Errors) {
	t.Helper()
	for _, e := range list {
		if e.Hint == "" || strings.Contains(e.Hint, "\n") {
			t.Errorf("%s: hint = %q, want one line", e.Code, e.Hint)
		}
	}
}

// listStart returns the start number of the ordered list whose first item
// has the text "target".
func listStart(t *testing.T, c *md.Content, res *Result) int {
	t.Helper()
	var target *ir.List
	ir.Walk(c.Doc, func(n ir.Node) bool {
		if l, ok := n.(*ir.List); ok && l.Ordered && len(l.Children) > 0 && itemText(l.Children[0]) == "target" {
			target = l
		}
		return true
	})
	if target == nil {
		t.Fatal(`the test source has no ordered list that starts with the item "target"`)
	}
	n, ok := res.ListStart[target]
	if !ok {
		t.Fatal("ListStart has no entry for the target list")
	}
	return n
}

// itemText is the text of the first block of a list item.
func itemText(item ir.Node) string {
	li, ok := item.(*ir.ListItem)
	if !ok || len(li.Children) == 0 {
		return ""
	}
	var b strings.Builder
	ir.Walk(li.Children[0], func(n ir.Node) bool {
		if x, ok := n.(*ir.Text); ok {
			b.WriteString(x.Value)
		}
		return true
	})
	return b.String()
}
