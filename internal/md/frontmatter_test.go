package md

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 018: front matter and multi-file content (doc 03, "Front
// matter" and "Multi-file content").

const codeUnknownKey = "W-SRC-UNKNOWN-KEY"

// parseFiles calls ParseFiles with name, source pairs. The content must be
// returned even when there are errors, as for ParseWithLabels.
func parseFiles(t *testing.T, pairs ...string) (*Content, []*config.Error) {
	t.Helper()
	var files []File
	for i := 0; i+1 < len(pairs); i += 2 {
		files = append(files, File{Name: pairs[i], Src: []byte(pairs[i+1])})
	}
	c, err := ParseFiles(files)
	errs := srcErrors(t, err)
	if c == nil || c.Doc == nil || c.Labels == nil {
		t.Fatalf("ParseFiles returned incomplete content %+v (err %v)", c, err)
	}
	return c, errs
}

// blockDump is the positioned dump of the document without its root line.
func blockDump(c *Content) string {
	_, blocks, _ := strings.Cut(dumpDivs(c.Doc, true), "\n")
	return blocks
}

func checkBlocks(t *testing.T, c *Content, want ...string) {
	t.Helper()
	w := ""
	if len(want) > 0 {
		w = lines(want...)
	}
	if got := blockDump(c); got != w {
		t.Errorf("got:\n%s\nwant:\n%s", got, w)
	}
}

// posOf is the position of an error as file:line:col.
func posOf(e *config.Error) string {
	return ir.Pos{File: e.File, Line: e.Line, Col: e.Col}.String()
}

// checkErrors compares "code@file:line:col" lists. The order of errors of
// different files is not fixed by the docs, so it is not compared.
func checkErrors(t *testing.T, errs []*config.Error, want ...string) {
	t.Helper()
	var got []string
	for _, e := range errs {
		got = append(got, e.Code+"@"+posOf(e))
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", got, want)
	}
}

// Acceptance: front matter fields title, subtitle, author (string or list),
// date, keywords, abstract.
func TestFrontMatterFields(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "frontmatter.md"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, src string
		want      FrontMatter
	}{
		{"all fields", string(fixture), FrontMatter{
			Title:    "Енергия: въведение",
			Subtitle: "A short study",
			Author:   []string{"Ivan Petrov", "Maria Ivanova"},
			Date:     "2026-12-23",
			Keywords: []string{"energy", "mass"},
			Abstract: "First line and second line.",
		}},
		{"title", "---\ntitle: T\n---\n", FrontMatter{Title: "T"}},
		{"subtitle", "---\nsubtitle: S\n---\n", FrontMatter{Subtitle: "S"}},
		{"author string", "---\nauthor: Ivan Petrov\n---\n", FrontMatter{Author: []string{"Ivan Petrov"}}},
		{"author string with a comma is one author", "---\nauthor: Petrov, Ivan\n---\n",
			FrontMatter{Author: []string{"Petrov, Ivan"}}},
		{"author flow list", "---\nauthor: [A, B]\n---\n", FrontMatter{Author: []string{"A", "B"}}},
		{"author block list", "---\nauthor:\n  - A\n  - B\n---\n", FrontMatter{Author: []string{"A", "B"}}},
		// YAML types a plain date as a timestamp; the text is kept.
		{"plain date", "---\ndate: 2026-12-23\n---\n", FrontMatter{Date: "2026-12-23"}},
		{"date text", "---\ndate: December 2026\n---\n", FrontMatter{Date: "December 2026"}},
		{"keywords", "---\nkeywords:\n  - k1\n  - k 2\n---\n", FrontMatter{Keywords: []string{"k1", "k 2"}}},
		{"abstract", "---\nabstract: Short text.\n---\n", FrontMatter{Abstract: "Short text."}},
		{"byte order mark", bom + "---\ntitle: T\n---\n", FrontMatter{Title: "T"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			if len(c.Warnings) != 0 {
				t.Errorf("unexpected warnings: %v", c.Warnings)
			}
			if !reflect.DeepEqual(c.FrontMatter, tc.want) {
				t.Errorf("front matter = %+v, want %+v", c.FrontMatter, tc.want)
			}
		})
	}
}

// Front matter leaves nothing in the document, and the positions of what
// follows are the real ones in the file.
func TestFrontMatterBodyPositions(t *testing.T) {
	const fm = "---\ntitle: T\n---\n"
	tests := []struct {
		name, src    string
		blocks, errs []string
	}{
		{"heading directly after", fm + "# H\n\npar\n", []string{
			"  Heading level=1 @a.md:4:1", `    Text "H" @a.md:4:3`,
			"  Paragraph @a.md:6:1", `    Text "par" @a.md:6:1`}, nil},
		{"blank line after", fm + "\n# H\n", []string{
			"  Heading level=1 @a.md:5:1", `    Text "H" @a.md:5:3`}, nil},
		{"byte order mark", bom + fm + "# H\n", []string{
			"  Heading level=1 @a.md:4:1", `    Text "H" @a.md:4:3`}, nil},
		{"later dashes are text", fm + "a\n\n---\n", []string{
			"  Paragraph @a.md:4:1", `    Text "a" @a.md:4:1`,
			"  Paragraph @a.md:6:1", `    Text "---" @a.md:6:1`}, nil},
		{"no front matter", "# H\n", []string{
			"  Heading level=1 @a.md:1:1", `    Text "H" @a.md:1:3`}, nil},
		{"error position", fm + "\n::: {.x}\n", []string{
			"  Div {.x} @a.md:5:1"}, at(codeDivUnclosed, "a.md:5:1")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs, tc.errs...)
			checkBlocks(t, c, tc.blocks...)
		})
	}

	t.Run("label position", func(t *testing.T) {
		c, errs := parseFiles(t, "a.md", fm+"\n# H {#sec:h}\n")
		checkErrors(t, errs)
		if l, ok := c.Labels.Lookup("sec:h"); !ok || l.Pos.String() != "a.md:5:1" {
			t.Errorf("Lookup(sec:h) = %v, %v; want position a.md:5:1", l, ok)
		}
	})
}

// Acceptance: an unknown front matter key is a warning: it is not part of
// the error, and the known keys and the body are still read.
func TestUnknownFrontMatterKeyIsWarning(t *testing.T) {
	tests := []struct {
		name, src string
		// want lists "key@position" in source order.
		want  []string
		title string
	}{
		{"one", "---\ntitle: T\ntitel: X\n---\npar\n", []string{"titel@a.md:3:1"}, "T"},
		{"two in source order", "---\nzeta: 1\ntitle: T\nalpha: [x]\n---\npar\n",
			[]string{"zeta@a.md:2:1", "alpha@a.md:4:1"}, "T"},
		{"byte order mark", bom + "---\nfoo: x\n---\npar\n", []string{"foo@a.md:2:1"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			if len(c.Warnings) != len(tc.want) {
				t.Fatalf("got %d warnings %v, want %d", len(c.Warnings), c.Warnings, len(tc.want))
			}
			for i, w := range c.Warnings {
				key, pos, _ := strings.Cut(tc.want[i], "@")
				if posOf(w) != pos {
					t.Errorf("warning %d at %s, want %s", i, posOf(w), pos)
				}
				if w.Code != codeUnknownKey {
					t.Errorf("warning %d: Code = %q, want %q", i, w.Code, codeUnknownKey)
				}
				if !strings.Contains(w.Message, key) {
					t.Errorf("warning %d: Message %q does not name the key %q", i, w.Message, key)
				}
			}
			if c.FrontMatter.Title != tc.title {
				t.Errorf("Title = %q, want %q", c.FrontMatter.Title, tc.title)
			}
			if len(c.Doc.Children) != 1 {
				t.Errorf("got %d blocks, want the body paragraph", len(c.Doc.Children))
			}
		})
	}
}

// Acceptance: files are concatenated in the given order at block level, and
// positions stay per file. A construct never continues into the next file.
func TestParseFilesConcatenates(t *testing.T) {
	tests := []struct {
		name         string
		files        []string
		blocks, errs []string
	}{
		{"order is the given order", []string{"z.md", "# Z\n", "a.md", "\n# A\n", "m.md", "# M\n"}, []string{
			"  Heading level=1 @z.md:1:1", `    Text "Z" @z.md:1:3`,
			"  Heading level=1 @a.md:2:1", `    Text "A" @a.md:2:3`,
			"  Heading level=1 @m.md:1:1", `    Text "M" @m.md:1:3`}, nil},
		{"paragraphs do not join", []string{"a.md", "one", "b.md", "two"}, []string{
			"  Paragraph @a.md:1:1", `    Text "one" @a.md:1:1`,
			"  Paragraph @b.md:1:1", `    Text "two" @b.md:1:1`}, nil},
		{"front matter in the first file only shifts that file", []string{
			"a.md", "---\ntitle: T\n---\none\n", "b.md", "two\n"}, []string{
			"  Paragraph @a.md:4:1", `    Text "one" @a.md:4:1`,
			"  Paragraph @b.md:1:1", `    Text "two" @b.md:1:1`}, nil},
		{"empty file adds nothing", []string{"a.md", "one\n", "e.md", "", "b.md", "two\n"}, []string{
			"  Paragraph @a.md:1:1", `    Text "one" @a.md:1:1`,
			"  Paragraph @b.md:1:1", `    Text "two" @b.md:1:1`}, nil},
		{"byte order mark in a later file", []string{"a.md", "one\n", "b.md", bom + "# B\n"}, []string{
			"  Paragraph @a.md:1:1", `    Text "one" @a.md:1:1`,
			"  Heading level=1 @b.md:1:1", `    Text "B" @b.md:1:3`}, nil},
		{"code fence ends with its file", []string{"a.md", "```\ncode\n", "b.md", "two\n"}, []string{
			`  CodeBlock lang="" text="code\n" @a.md:1:1`,
			"  Paragraph @b.md:1:1", `    Text "two" @b.md:1:1`},
			[]string{codeCodeUnclosed + "@a.md:1:1"}},
		{"div is closed in the file that opens it", []string{
			"a.md", "::: {.x}\none\n", "b.md", "two\n\n:::\n"}, []string{
			"  Div {.x} @a.md:1:1",
			"    Paragraph @a.md:2:1", `      Text "one" @a.md:2:1`,
			"  Paragraph @b.md:1:1", `    Text "two" @b.md:1:1`},
			[]string{codeDivUnclosed + "@a.md:1:1", codeDivUnopened + "@b.md:3:1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, tc.files...)
			checkErrors(t, errs, tc.errs...)
			checkBlocks(t, c, tc.blocks...)
		})
	}
}

// Footnote ids are local to their content file (doc 03, Footnotes).
func TestParseFilesFootnotesAreLocal(t *testing.T) {
	const code = "E-SRC-FOOTNOTE"
	t.Run("same id in two files", func(t *testing.T) {
		c, errs := parseFiles(t, "a.md", "x[^1]\n\n[^1]: note a\n", "b.md", "y[^1]\n\n[^1]: note b\n")
		checkErrors(t, errs)
		checkBlocks(t, c,
			"  Paragraph @a.md:1:1", `    Text "x" @a.md:1:1`,
			`    Footnote "1" @a.md:1:2`, `      Text "note a" @a.md:3:7`,
			"  Paragraph @b.md:1:1", `    Text "y" @b.md:1:1`,
			`    Footnote "1" @b.md:1:2`, `      Text "note b" @b.md:3:7`)
	})
	t.Run("definition in another file does not count", func(t *testing.T) {
		_, errs := parseFiles(t, "a.md", "x[^n]\n", "b.md", "[^n]: note\n")
		checkErrors(t, errs, code+"@a.md:1:2", code+"@b.md:1:1")
	})
}

// Acceptance: labels are global across files; a duplicate in another file is
// reported at the repeat and names the first definition.
func TestParseFilesLabelsAreGlobal(t *testing.T) {
	const code = "E-SRC-LABEL-DUPLICATE"
	t.Run("one table", func(t *testing.T) {
		c, errs := parseFiles(t, "a.md", "# A {#sec:a}\n", "b.md", "\n$$ x $$ {#eq:b}\n")
		checkErrors(t, errs)
		for label, want := range map[string]string{"sec:a": "a.md:1:1", "eq:b": "b.md:2:1"} {
			if l, ok := c.Labels.Lookup(label); !ok || l.Pos.String() != want {
				t.Errorf("Lookup(%s) = %v, %v; want position %s", label, l, ok, want)
			}
		}
	})

	// The first definition is first in content order, not in name or line
	// order.
	t.Run("duplicates", func(t *testing.T) {
		c, errs := parseFiles(t,
			"z.md", "p\n\n# Z {#sec:x}\n",
			"a.md", "# A {#sec:x}\n",
			"m.md", "p\n\n# M {#sec:x}\n")
		checkErrors(t, errs, code+"@a.md:1:1", code+"@m.md:3:1")
		for _, e := range errs {
			if !strings.Contains(e.Message, "sec:x") || !strings.Contains(e.Message, "z.md:3:1") {
				t.Errorf("message %q does not name the label and its first definition z.md:3:1", e.Message)
			}
		}
		if l, ok := c.Labels.Lookup("sec:x"); !ok || l.Pos.String() != "z.md:3:1" {
			t.Errorf("Lookup(sec:x) = %v, %v; want position z.md:3:1", l, ok)
		}
	})
}
