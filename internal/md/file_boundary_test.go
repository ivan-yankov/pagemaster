package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// topLevel describes the top-level blocks: a list as "kind start: item
// positions", any other block by its type.
func topLevel(doc *ir.Document) []string {
	var out []string
	for _, n := range doc.Children {
		l, ok := n.(*ir.List)
		if !ok {
			out = append(out, fmt.Sprintf("%T", n))
			continue
		}
		s := fmt.Sprintf("bullet %d:", l.Start)
		if l.Ordered {
			s = fmt.Sprintf("ordered %d:", l.Start)
		}
		for _, it := range l.Children {
			s += " " + it.Position().String()
		}
		out = append(out, s)
	}
	return out
}

// INV-SRC-4 across a file boundary (doc 03, Multi-file content): the blocks
// are concatenated, then adjacent lists of the same kind are one list.
func TestINV_SRC_4_AcrossFiles(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"ordered lists", []string{"a.md", "3. x\n4. y\n", "b.md", "\n1. z\n"},
			[]string{"ordered 3: a.md:1:1 a.md:2:1 b.md:2:1"}},
		{"different ordered markers", []string{"a.md", "1. x\n", "b.md", "1) y\n"},
			[]string{"ordered 1: a.md:1:1 b.md:1:1"}},
		{"different bullet markers", []string{"a.md", "- x\n", "b.md", "* y\n"},
			[]string{"bullet 0: a.md:1:1 b.md:1:1"}},
		{"three files", []string{"a.md", "- x\n", "b.md", "- y\n", "c.md", "- z\n"},
			[]string{"bullet 0: a.md:1:1 b.md:1:1 c.md:1:1"}},
		{"file without blocks between", []string{"a.md", "- x\n", "e.md", "", "b.md", "- y\n"},
			[]string{"bullet 0: a.md:1:1 b.md:1:1"}},
		{"different kinds", []string{"a.md", "1. x\n", "b.md", "- y\n"},
			[]string{"ordered 1: a.md:1:1", "bullet 0: b.md:1:1"}},
		{"nested list does not merge", []string{"a.md", "- x\n  1. n\n", "b.md", "1. y\n"},
			[]string{"bullet 0: a.md:1:1", "ordered 1: b.md:1:1"}},
		{"block between, first file", []string{"a.md", "1. x\n\n{pagebreak}\n", "b.md", "1. y\n"},
			[]string{"ordered 1: a.md:1:1", "*ir.Directive", "ordered 1: b.md:1:1"}},
		{"block between, second file", []string{"a.md", "- x\n", "b.md", "# H\n\n- y\n"},
			[]string{"bullet 0: a.md:1:1", "*ir.Heading", "bullet 0: b.md:3:1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, tc.files...)
			checkErrors(t, errs)
			got := topLevel(c.Doc)
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A caption attaches only to a table of its own file. Without one the line
// stays as a paragraph (doc 03, Tables).
func TestCaptionDoesNotAttachAcrossFiles(t *testing.T) {
	const table = "| h |\n|---|\n| c |\n"
	for _, tc := range []struct{ name, src, pos string }{
		{"first line", ": Cap {#tbl:x}\n", "b.md:1:1"},
		{"after a blank line", "\n: Cap\n", "b.md:2:1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", table, "b.md", tc.src)
			checkErrors(t, errs, "E-SRC-TABLE@"+tc.pos)
			if len(c.Doc.Children) != 2 {
				t.Fatalf("got %d blocks, want a table and a paragraph:\n%s", len(c.Doc.Children), blockDump(c))
			}
			tbl, ok := c.Doc.Children[0].(*ir.Table)
			if !ok || tbl.Caption != nil || tbl.Attrs.ID != "" {
				t.Errorf("first block is not a table without caption and label:\n%s", blockDump(c))
			}
			if p, ok := c.Doc.Children[1].(*ir.Paragraph); !ok || p.Pos.String() != tc.pos {
				t.Errorf("second block is not a paragraph at %s:\n%s", tc.pos, blockDump(c))
			}
		})
	}
}
