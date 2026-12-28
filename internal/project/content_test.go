package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 018: the project drives the assembly of its content files
// (doc 03, "Multi-file content"). The rules of the assembly itself are
// tested in internal/md.

// parseFixture loads a fixture project and parses its content.
func parseFixture(t *testing.T, name string) (*md.Content, error) {
	t.Helper()
	p, err := Load(fixture(name))
	if err != nil {
		t.Fatalf("Load(%q): %v", name, err)
	}
	c, err := p.ParseContent()
	if c == nil || c.Doc == nil || c.Labels == nil {
		t.Fatalf("ParseContent returned incomplete content %+v (err %v)", c, err)
	}
	return c, err
}

// errPos is the position of e. Positions name a file as written in
// `content:` (doc 03, Multi-file content).
func errPos(e *config.Error) string {
	return ir.Pos{File: e.File, Line: e.Line, Col: e.Col}.String()
}

// blockPositions lists the positions of the top-level blocks.
func blockPositions(c *md.Content) []string {
	var out []string
	for _, n := range c.Doc.Children {
		out = append(out, n.Position().String())
	}
	return out
}

// Acceptance: files are concatenated in `content:` order; positions stay per
// file. The fixture order is neither sorted nor the directory order.
func TestParseContentOrder(t *testing.T) {
	c, err := parseFixture(t, "multi-file")
	if err != nil {
		t.Fatalf("ParseContent: %v", err)
	}
	want := []string{"z-front.md:5:1", "chapters/02.md:1:1", "chapters/02.md:3:1", "chapters/01.md:2:1"}
	if got := blockPositions(c); !reflect.DeepEqual(got, want) {
		t.Errorf("blocks at %q, want %q", got, want)
	}
	if len(c.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", c.Warnings)
	}
	for label, want := range map[string]string{
		"sec:front": "z-front.md:5:1", "sec:two": "chapters/02.md:1:1", "sec:one": "chapters/01.md:2:1",
	} {
		if l, ok := c.Labels.Lookup(label); !ok || l.Pos.String() != want {
			t.Errorf("Lookup(%s) = %v, %v; want position %s", label, l, ok, want)
		}
	}
}

// Acceptance: duplicate labels across files are reported with both places.
func TestParseContentDuplicateLabel(t *testing.T) {
	_, err := parseFixture(t, "duplicate-labels")
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
	}
	e := list[0]
	if e.Code != ir.CodeLabelDuplicate || errPos(e) != "chapters/01.md:1:1" {
		t.Errorf("got %s at %s, want %s at chapters/01.md:1:1", e.Code, errPos(e), ir.CodeLabelDuplicate)
	}
	if !strings.Contains(e.Message, "main.md:3:1") {
		t.Errorf("message %q does not name the first definition main.md:3:1", e.Message)
	}
}

// Acceptance: an unknown front matter key is a warning, not an error.
func TestParseContentUnknownFrontMatterKey(t *testing.T) {
	c, err := parseFixture(t, "unknown-front-matter-key")
	if err != nil {
		t.Errorf("ParseContent: %v, want no error", err)
	}
	want := []struct{ pos, key string }{{"main.md:2:1", "abstrakt"}, {"main.md:3:1", "titel"}}
	if len(c.Warnings) != len(want) {
		t.Fatalf("got %d warnings %v, want %d", len(c.Warnings), c.Warnings, len(want))
	}
	for i, w := range want {
		got := c.Warnings[i]
		if errPos(got) != w.pos || got.Code != "W-SRC-UNKNOWN-KEY" {
			t.Errorf("got %s at %s, want W-SRC-UNKNOWN-KEY at %s", got.Code, errPos(got), w.pos)
		}
		if want := fmt.Sprintf("unknown front matter key %q is ignored", w.key); got.Message != want {
			t.Errorf("Message = %q, want %q", got.Message, want)
		}
		if want := "front matter has no keys; set the document metadata in pgm.yml"; got.Hint != want {
			t.Errorf("Hint = %q, want %q", got.Hint, want)
		}
	}
}

// A rejected key in front matter is the same error when pgm.yml sets the same value,
// another value or none (doc 03, Front matter; D-52, D-65).
func TestParseContentRejectedFrontMatterKey(t *testing.T) {
	const front = "---\nabstract: A\ntitle: T\nsubtitle: T\nauthor: T\ndate: T\nkeywords: [T]\n---\ntext\n"
	for _, tc := range []struct{ name, metadata string }{
		{"same", "title: T\nsubtitle: T\nauthor: T\ndate: T\nkeywords: [T]\n"},
		{"another", "title: X\nsubtitle: X\nauthor: [X, Y]\ndate: 2026-12-23\nkeywords: [X]\n"},
		{"none", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "pgm.yml"), tc.metadata+"language: en\ncontent: [main.md]\n")
			writeFile(t, filepath.Join(dir, "main.md"), front)
			p, err := Load(dir)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			c, err := p.ParseContent()
			list := errorList(t, err)
			keys := []string{"abstract", "title", "subtitle", "author", "date", "keywords"}
			if len(list) != len(keys) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(keys), list)
			}
			for i, key := range keys {
				e := list[i]
				if want := fmt.Sprintf("main.md:%d:1", 2+i); e.Code != "E-SRC-FRONTMATTER-KEY" || errPos(e) != want {
					t.Errorf("got %s at %s, want E-SRC-FRONTMATTER-KEY at %s", e.Code, errPos(e), want)
				}
				if want := fmt.Sprintf("front matter key %q is not allowed", key); e.Message != want {
					t.Errorf("Message = %q, want %q", e.Message, want)
				}
				want := "remove it here and set it in pgm.yml"
				if key == "abstract" {
					want = `remove it here and write the text in a "::: {.abstract}" div`
				}
				if e.Hint != want {
					t.Errorf("Hint = %q, want %q", e.Hint, want)
				}
			}
			if got := blockPositions(c); !reflect.DeepEqual(got, []string{"main.md:9:1"}) {
				t.Errorf("blocks at %q, want the body at main.md:9:1", got)
			}
		})
	}
}

// Content paths may be absolute or point outside the project directory
// (doc 11, Referenced paths), and positions name them exactly as written.
// The project is built directly, so the test does not depend on Load.
func TestParseContentPathsAsWritten(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "proj")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(root, "abs.md")
	for path, src := range map[string]string{
		abs:                              "one {@bad}\n",
		filepath.Join(root, "shared.md"): "\ntwo\n",
		filepath.Join(dir, "in.md"):      "three\n",
	} {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := &Project{Dir: dir, Content: []string{abs, "../shared.md", "./in.md"}}
	c, err := p.ParseContent()
	if c == nil || c.Doc == nil {
		t.Fatalf("ParseContent returned incomplete content %+v (err %v)", c, err)
	}
	want := []string{abs + ":1:1", "../shared.md:2:1", "./in.md:1:1"}
	if got := blockPositions(c); !reflect.DeepEqual(got, want) {
		t.Errorf("blocks at %q, want %q", got, want)
	}
	list := errorList(t, err)
	if len(list) != 1 || errPos(list[0]) != abs+":1:5" {
		t.Errorf("errors = %v, want one at %s:1:5", list, abs)
	}
}

// A content file that cannot be read is E-PRJ-READ at the file as written,
// without a position; every such file is reported, in content order, and
// nothing is parsed (doc 04, Project error codes). The project is built
// directly, because Load rejects missing files.
func TestParseContentUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "ok.md"), "---\nunclosed\n")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	unreadable := []string{"z-gone.md", "./chapters/gone.md", "sub"}
	p := &Project{Dir: dir, Content: []string{unreadable[0], "ok.md", unreadable[1], unreadable[2]}}
	c, err := p.ParseContent()
	if c != nil {
		t.Errorf("content = %+v, want nil", c)
	}
	list := errorList(t, err)
	if len(list) != len(unreadable) {
		t.Fatalf("got %d errors, want %d:\n%v", len(list), len(unreadable), list)
	}
	for i, e := range list {
		if e.File != unreadable[i] || e.Line != 0 || e.Col != 0 {
			t.Errorf("error %d at %q %d:%d, want %q without a position", i, e.File, e.Line, e.Col, unreadable[i])
		}
		if e.Code != "E-PRJ-READ" {
			t.Errorf("error %d: Code = %q, want E-PRJ-READ", i, e.Code)
		}
		_, readErr := os.ReadFile(filepath.Join(dir, unreadable[i]))
		var pathErr *os.PathError
		if !errors.As(readErr, &pathErr) {
			t.Fatalf("reading %q: got %v, want a path error", unreadable[i], readErr)
		}
		if !strings.Contains(e.Message, pathErr.Err.Error()) {
			t.Errorf("error %d: Message %q does not give the reason %q", i, e.Message, pathErr.Err)
		}
		if strings.Contains(e.Message+e.Hint, dir) {
			t.Errorf("error %d: message %q or hint %q contains the project directory", i, e.Message, e.Hint)
		}
	}
}
