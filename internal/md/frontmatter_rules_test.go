package md

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for the front matter rules of doc 03 (D-34): delimiters and
// errors. The keys are tested in frontmatter_moved_test.go. A block with the unknown
// key foo gives a warning, which shows that the block was read.

const codeFrontMatter = "E-SRC-FRONT-MATTER"

func checkNoWarnings(t *testing.T, c *Content) {
	t.Helper()
	if len(c.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", c.Warnings)
	}
}

// headingH is the dump of the heading "# H" at line of a.md.
func headingH(line string) []string {
	return []string{"  Heading level=1 @a.md:" + line + ":1", `    Text "H" @a.md:` + line + ":3"}
}

// Which lines open and close a front matter block. warnings lists the lines of
// the unknown keys in it.
func TestFrontMatterDelimiters(t *testing.T) {
	tests := []struct {
		name, src string
		warnings  []string
		blocks    []string
	}{
		{"whitespace after the opening line", "--- \t \nfoo: T\n---\n# H\n", []string{"2"}, headingH("4")},
		{"whitespace after the closing line", "---\nfoo: T\n---\t \n# H\n", []string{"2"}, headingH("4")},
		{"CRLF", "---\r\n# c\r\nfoo: T\r\n---\r\n# H", []string{"3"}, headingH("5")},
		{"CRLF, whitespace and byte order mark", bom + "--- \r\nfoo: T\r\n---\t\r\n# H", []string{"2"}, headingH("4")},
		{"closing line without a line end", "---\nfoo: T\n---", []string{"2"}, nil},
		{"dots do not close", "---\nfoo: T\n...\n---\n# H\n", []string{"2"}, headingH("5")},
		{"indented dashes are content", "---\nfoo: |-\n  a\n  ---\n  b\nbar: T\n---\n# H\n",
			[]string{"2", "6"}, headingH("8")},
		{"only the first block is front matter", "---\nfoo: T\n---\n\n---\n\n# H\n", []string{"2"},
			append([]string{"  Paragraph @a.md:5:1", `    Text "---" @a.md:5:1`}, headingH("7")...)},

		// No front matter: the first line has another form.
		{"escaped dashes", "\\---\n\n# H\n", nil,
			append([]string{"  Paragraph @a.md:1:1", `    Text "---" @a.md:1:1`}, headingH("3")...)},
		{"dashes on a later line", "\n---\n\n# H\n", nil,
			append([]string{"  Paragraph @a.md:2:1", `    Text "---" @a.md:2:1`}, headingH("4")...)},
		{"indented first line", " ---\n\n# H\n", nil,
			append([]string{"  Paragraph @a.md:1:2", `    Text "---" @a.md:1:2`}, headingH("3")...)},
		{"text after the dashes", "--- x\n\n# H\n", nil,
			append([]string{"  Paragraph @a.md:1:1", `    Text "--- x" @a.md:1:1`}, headingH("3")...)},
		{"four dashes", "----\n\n# H\n", nil,
			append([]string{"  Paragraph @a.md:1:1", `    Text "----" @a.md:1:1`}, headingH("3")...)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			var want []string
			for _, line := range tc.warnings {
				want = append(want, "a.md:"+line+":1: "+codeUnknownKey)
			}
			checkMessages(t, "warnings", c.Warnings, want...)
			checkBlocks(t, c, tc.blocks...)
		})
	}
}

// A block without keys is allowed and gives no message.
func TestFrontMatterEmptyBlock(t *testing.T) {
	for _, tc := range []struct{ name, src, line string }{
		{"empty", "---\n---\n# H\n", "3"},
		{"blank line", "---\n\n---\n# H\n", "4"},
		{"comment only", "---\n# title: T\n---\n# H\n", "4"},
		{"several comments", "---\n# abstract: T\n\n  # foo\n---\n# H\n", "6"},
		{"comment, CRLF and byte order mark", bom + "---\r\n# T\r\n---\r\n# H\r\n", "4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			checkNoWarnings(t, c)
			checkBlocks(t, c, headingH(tc.line)...)
		})
	}
}

// Errors in the content of the block. An error at column 0 has a line only. The keys
// of such a block give no message of their own.
func TestFrontMatterContentErrors(t *testing.T) {
	const (
		yamlHint    = `write one "key: value" pair per line, and quote values that contain ": " or start with a special character`
		mappingHint = "write key: value pairs"
	)
	tests := []struct {
		name, yaml string
		pos        string
		hint       string
	}{
		{"invalid YAML", "abstract: T\nfoo: a: b", "3:0", yamlHint},
		// The YAML library gives no line number for its first line.
		{"invalid YAML on the first line", "foo: a: b", "2:0", yamlHint},
		{"two documents", "abstract: T\n--- {foo: S}", "3:0", yamlHint},
		{"root is a list", "- a\n- b", "2:1", mappingHint},
		{"root is a scalar", "\nhello", "3:1", mappingHint},
		{"root is null", "~", "2:1", mappingHint},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", "---\n"+tc.yaml+"\n---\n")
			checkErrors(t, errs, codeFrontMatter+"@a.md:"+tc.pos)
			if len(errs) == 1 && errs[0].Hint != tc.hint {
				t.Errorf("Hint = %q, want %q", errs[0].Hint, tc.hint)
			}
			checkNoWarnings(t, c)
		})
	}
}

// An error in the content of the block does not hide an error in the body, and the
// body is still in the document. For keys see TestFrontMatterMixedKeys.
func TestFrontMatterErrorKeepsBody(t *testing.T) {
	c, errs := parseFiles(t, "a.md", "---\n- a\n- {a: [b]}\n---\n# H\n\n:::\n")
	checkErrors(t, errs, codeFrontMatter+"@a.md:2:1", codeDivUnopened+"@a.md:7:1")
	checkNoWarnings(t, c)
	checkBlocks(t, c, headingH("5")...)
}

// An unclosed block gives one error for its file, at the opening line.
// Nothing else in that file is read; other files are.
func TestFrontMatterUnclosed(t *testing.T) {
	const after = "# B\n"
	for _, tc := range []struct{ name, src string }{
		{"keys and body", "---\ntitle: T\nfoo: x\n\n# H {#sec:h}\n\n:::\n"},
		{"invalid YAML", "---\ntitle: [\n"},
		{"dots do not close", "---\ntitle: T\n...\n# H\n"},
		{"indented closing line", "---\ntitle: T\n ---\n# H\n"},
		{"only the opening line", "---"},
		{"byte order mark", bom + "---\ntitle: T\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := []string{"  Heading level=1 @b.md:1:1", `    Text "B" @b.md:1:3`}
			c, errs := parseFiles(t, "a.md", tc.src, "b.md", after)
			checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			checkNoWarnings(t, c)
			checkBlocks(t, c, want...)
			if _, ok := c.Labels.Lookup("sec:h"); ok {
				t.Error("label sec:h was read from the file with the unclosed block")
			}

			// The same block in a later file gives the same single error.
			c, errs = parseFiles(t, "b.md", after, "a.md", tc.src)
			checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			checkBlocks(t, c, want...)
		})
	}
}

// A block in a later file is one error at its opening line. Its content is
// not read or checked, so a rejected key in it is no error of its own; the text
// after it is read.
func TestFrontMatterInLaterFile(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"metadata key", "---\ntitle: Second\n---\n"},
		{"abstract", "---\nabstract: Second\n---\n"},
		{"invalid YAML", "---\ntitle: [\n---\n"},
		{"unknown key and wrong type", "---\n{foo: x, title: [a]}\n---\n"},
		{"blank", "---\n\n---\n"},
		{"byte order mark", bom + "---\ntitle: Second\n---\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "0.md", "---\nfoo: First\n---\n", "a.md", tc.src+"# H {#sec:h}\n")
			checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			if want := `move it to the first file, or write \--- for literal text`; len(errs) == 1 && errs[0].Hint != want {
				t.Errorf("Hint = %q, want %q", errs[0].Hint, want)
			}
			checkMessages(t, "warnings", c.Warnings, "0.md:2:1: "+codeUnknownKey)
			checkBlocks(t, c, headingH("4")...)
			if l, ok := c.Labels.Lookup("sec:h"); !ok || l.Pos.String() != "a.md:4:1" {
				t.Errorf("Lookup(sec:h) = %v, %v; want position a.md:4:1", l, ok)
			}
		})
	}

	t.Run("each later file, first file without a block", func(t *testing.T) {
		_, errs := parseFiles(t, "0.md", "", "1.md", "---\ntitle: T\n---\n", "2.md", "---\n---\n")
		checkErrors(t, errs, codeFrontMatter+"@1.md:1:1", codeFrontMatter+"@2.md:1:1")
	})
	t.Run("dashes on a later line are text", func(t *testing.T) {
		c, errs := parseFiles(t, "0.md", "", "a.md", "\n---\n\n# H\n")
		checkErrors(t, errs)
		if got := blockDump(c); !strings.HasPrefix(got, "  Paragraph @a.md:2:1\n    Text \"---\"") {
			t.Errorf("got:\n%s\nwant a paragraph with the dashes at a.md:2:1", got)
		}
	})
}

// Only one byte order mark, at the start of a file, is ignored. Any other
// U+FEFF is text, so it also keeps a marker behind it literal (doc 03).
func TestParseFilesIgnoresOneByteOrderMark(t *testing.T) {
	const fm = "---\nfoo: T\n---\n"
	markedText := func(line, text string) []string {
		return []string{"  Paragraph @a.md:" + line + ":1", fmt.Sprintf("    Text %q @a.md:%s:1", bom+text, line)}
	}
	tests := []struct {
		name, src string
		blocks    []string
		// hasBlock: src has front matter, an error in a later file.
		hasBlock bool
	}{
		{"one mark", bom + "# H\n", headingH("1"), false},
		{"one mark and front matter", bom + fm + "# H\n", headingH("4"), true},
		{"two marks", bom + bom + "# H\n", markedText("1", "# H"), false},
		{"two marks before dashes", bom + bom + "---\n\n# H\n",
			append(markedText("1", "---"), headingH("3")...), false},
		{"mark after front matter", fm + bom + "# H\n", markedText("4", "# H"), true},
		{"marks before and after front matter", bom + fm + bom + "# H\n", markedText("4", "# H"), true},
	}
	for _, tc := range tests {
		t.Run(tc.name+"/first file", func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			var want []string
			if tc.hasBlock {
				want = append(want, "a.md:2:1: "+codeUnknownKey)
			}
			checkMessages(t, "warnings", c.Warnings, want...)
			checkBlocks(t, c, tc.blocks...)
		})
		t.Run(tc.name+"/later file", func(t *testing.T) {
			c, errs := parseFiles(t, "0.md", "", "a.md", tc.src)
			if tc.hasBlock {
				checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			} else {
				checkErrors(t, errs)
			}
			checkNoWarnings(t, c)
			checkBlocks(t, c, tc.blocks...)
		})
	}
}
