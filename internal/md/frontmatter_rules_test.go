package md

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Tests for the front matter rules of doc 03 (D-34): delimiters, values and
// errors. The fields themselves are tested in frontmatter_test.go.

const codeFrontMatter = "E-SRC-FRONT-MATTER"

func checkFrontMatter(t *testing.T, c *Content, want FrontMatter) {
	t.Helper()
	if !reflect.DeepEqual(c.FrontMatter, want) {
		t.Errorf("front matter = %+v, want %+v", c.FrontMatter, want)
	}
}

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

// Which lines open and close a front matter block.
func TestFrontMatterDelimiters(t *testing.T) {
	tests := []struct {
		name, src string
		want      FrontMatter
		blocks    []string
	}{
		{"whitespace after the opening line", "--- \t \nabstract: T\n---\n# H\n", FrontMatter{Abstract: "T"}, headingH("4")},
		{"whitespace after the closing line", "---\nabstract: T\n---\t \n# H\n", FrontMatter{Abstract: "T"}, headingH("4")},
		{"CRLF", "---\r\n# c\r\nabstract: T\r\n---\r\n# H", FrontMatter{Abstract: "T"}, headingH("5")},
		{"CRLF, whitespace and byte order mark", bom + "--- \r\nabstract: T\r\n---\t\r\n# H", FrontMatter{Abstract: "T"}, headingH("4")},
		{"closing line without a line end", "---\nabstract: T\n---", FrontMatter{Abstract: "T"}, nil},
		{"dots do not close", "---\nabstract: T\n...\n---\n# H\n", FrontMatter{Abstract: "T"}, headingH("5")},
		{"indented dashes are content", "---\nabstract: |-\n  a\n  ---\n  b\n---\n# H\n",
			FrontMatter{Abstract: "a\n---\nb"}, headingH("7")},
		{"only the first block is front matter", "---\nabstract: T\n---\n\n---\n\n# H\n", FrontMatter{Abstract: "T"},
			append([]string{"  Paragraph @a.md:5:1", `    Text "---" @a.md:5:1`}, headingH("7")...)},

		// No front matter: the first line has another form.
		{"escaped dashes", "\\---\n\n# H\n", FrontMatter{},
			append([]string{"  Paragraph @a.md:1:1", `    Text "---" @a.md:1:1`}, headingH("3")...)},
		{"dashes on a later line", "\n---\n\n# H\n", FrontMatter{},
			append([]string{"  Paragraph @a.md:2:1", `    Text "---" @a.md:2:1`}, headingH("4")...)},
		{"indented first line", " ---\n\n# H\n", FrontMatter{},
			append([]string{"  Paragraph @a.md:1:2", `    Text "---" @a.md:1:2`}, headingH("3")...)},
		{"text after the dashes", "--- x\n\n# H\n", FrontMatter{},
			append([]string{"  Paragraph @a.md:1:1", `    Text "--- x" @a.md:1:1`}, headingH("3")...)},
		{"four dashes", "----\n\n# H\n", FrontMatter{},
			append([]string{"  Paragraph @a.md:1:1", `    Text "----" @a.md:1:1`}, headingH("3")...)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			checkNoWarnings(t, c)
			checkFrontMatter(t, c, tc.want)
			checkBlocks(t, c, tc.blocks...)
		})
	}
}

// Scalars are kept as written, without conversion; null is not set. Each case
// also has an unknown key, whose warning shows that the block was read.
func TestFrontMatterValues(t *testing.T) {
	tests := []struct{ name, value, want string }{
		{"integer", "2026", "2026"},
		{"trailing zero", "1.10", "1.10"},
		{"leading zero", "007", "007"},
		{"boolean", "True", "True"},
		{"boolean word", "yes", "yes"},
		{"plain date", "2026-12-23", "2026-12-23"},
		{"text with a comma", "Petrov, Ivan", "Petrov, Ivan"},
		{"quoted null is text", `"null"`, "null"},
		{"alias", "*x", "probe"},
		{"empty value", "", ""},
		{"tilde", "~", ""},
		{"null", "null", ""},
		{"alias of null", "*n", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", "---\nfoo: &x probe\nbar: &n ~\nabstract: "+tc.value+"\n---\n")
			checkErrors(t, errs)
			var got []string
			for _, w := range c.Warnings {
				got = append(got, w.Code+"@"+posOf(w))
			}
			if want := []string{codeUnknownKey + "@a.md:2:1", codeUnknownKey + "@a.md:3:1"}; !reflect.DeepEqual(got, want) {
				t.Errorf("warnings = %q, want %q", got, want)
			}
			checkFrontMatter(t, c, FrontMatter{Abstract: tc.want})
		})
	}
}

// A block without keys is allowed.
func TestFrontMatterEmptyBlock(t *testing.T) {
	for _, tc := range []struct{ name, src, line string }{
		{"empty", "---\n---\n# H\n", "3"},
		{"blank line", "---\n\n---\n# H\n", "4"},
		{"comment only", "---\n# title: T\n---\n# H\n", "4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			checkNoWarnings(t, c)
			checkFrontMatter(t, c, FrontMatter{})
			checkBlocks(t, c, headingH(tc.line)...)
		})
	}
}

// Errors in the content of the block. An error at column 0 has a line only.
func TestFrontMatterContentErrors(t *testing.T) {
	tests := []struct {
		name, yaml string
		errs       []string // positions
		warnings   int
		abstract   string
	}{
		{"invalid YAML", "abstract: T\nfoo: a: b", []string{"3:0"}, 0, ""},
		// The YAML library gives no line number for its first line.
		{"invalid YAML on the first line", "foo: a: b", []string{"2:0"}, 0, ""},
		{"two documents", "abstract: T\n--- {foo: S}", []string{"3:0"}, 0, ""},
		{"root is a list", "- a\n- b", []string{"2:1"}, 0, ""},
		{"root is a scalar", "\nhello", []string{"3:1"}, 0, ""},
		{"root is null", "~", []string{"2:1"}, 0, ""},
		{"abstract list", "abstract: [a]", []string{"2:11"}, 0, ""},
		{"abstract block list", "abstract:\n  - a", []string{"3:3"}, 0, ""},
		{"abstract mapping", "abstract: {a: b}", []string{"2:11"}, 0, ""},
		{"repeated abstract keeps the first", "abstract: A\nabstract: B", []string{"3:1"}, 0, "A"},
		{"repeated abstract, the first is null", "abstract: ~\nabstract: B", []string{"3:1"}, 0, ""},
		{"repeated unknown key", "foo: 1\nfoo: 2\nabstract: A", []string{"3:1"}, 1, "A"},
		{"every error is reported", "abstract: [a]\nabstract: B\nabstract: C", []string{"2:11", "3:1", "4:1"}, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", "---\n"+tc.yaml+"\n---\n")
			var want []string
			for _, p := range tc.errs {
				want = append(want, codeFrontMatter+"@a.md:"+p)
			}
			checkErrors(t, errs, want...)
			if len(c.Warnings) != tc.warnings {
				t.Errorf("warnings = %v, want %d", c.Warnings, tc.warnings)
			}
			checkFrontMatter(t, c, FrontMatter{Abstract: tc.abstract})
		})
	}
}

// A wrong value, an unknown key and an error in the body are all reported,
// and the body is still in the document.
func TestFrontMatterErrorKeepsBody(t *testing.T) {
	c, errs := parseFiles(t, "a.md", "---\nabstract: [a]\nfoo: {a: [b]}\n---\n# H\n\n:::\n")
	checkErrors(t, errs, codeFrontMatter+"@a.md:2:11", codeDivUnopened+"@a.md:7:1")
	if len(c.Warnings) != 1 || c.Warnings[0].Code != codeUnknownKey || posOf(c.Warnings[0]) != "a.md:3:1" {
		t.Errorf("warnings = %v, want one %s at a.md:3:1", c.Warnings, codeUnknownKey)
	}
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
			checkFrontMatter(t, c, FrontMatter{})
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
// not read or checked, so a moved key in it is no error of its own; the text
// after it is read.
func TestFrontMatterInLaterFile(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"valid", "---\ntitle: Second\n---\n"},
		{"invalid YAML", "---\ntitle: [\n---\n"},
		{"unknown key and wrong type", "---\n{foo: x, title: [a]}\n---\n"},
		{"blank", "---\n\n---\n"},
		{"byte order mark", bom + "---\ntitle: Second\n---\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "0.md", "---\nabstract: First\n---\n", "a.md", tc.src+"# H {#sec:h}\n")
			checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			checkNoWarnings(t, c)
			checkFrontMatter(t, c, FrontMatter{Abstract: "First"})
			checkBlocks(t, c, headingH("4")...)
			if l, ok := c.Labels.Lookup("sec:h"); !ok || l.Pos.String() != "a.md:4:1" {
				t.Errorf("Lookup(sec:h) = %v, %v; want position a.md:4:1", l, ok)
			}
		})
	}

	t.Run("each later file, first file without a block", func(t *testing.T) {
		c, errs := parseFiles(t, "0.md", "", "1.md", "---\ntitle: T\n---\n", "2.md", "---\n---\n")
		checkErrors(t, errs, codeFrontMatter+"@1.md:1:1", codeFrontMatter+"@2.md:1:1")
		checkFrontMatter(t, c, FrontMatter{})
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
	const fm = "---\nabstract: T\n---\n"
	markedText := func(line, text string) []string {
		return []string{"  Paragraph @a.md:" + line + ":1", fmt.Sprintf("    Text %q @a.md:%s:1", bom+text, line)}
	}
	tests := []struct {
		name, src string
		want      FrontMatter
		blocks    []string
		// firstOnly: front matter is an error in a later file.
		firstOnly bool
	}{
		{"one mark", bom + "# H\n", FrontMatter{}, headingH("1"), false},
		{"one mark and front matter", bom + fm + "# H\n", FrontMatter{Abstract: "T"}, headingH("4"), true},
		{"two marks", bom + bom + "# H\n", FrontMatter{}, markedText("1", "# H"), false},
		{"two marks before dashes", bom + bom + "---\n\n# H\n", FrontMatter{},
			append(markedText("1", "---"), headingH("3")...), false},
		{"mark after front matter", fm + bom + "# H\n", FrontMatter{Abstract: "T"}, markedText("4", "# H"), true},
		{"marks before and after front matter", bom + fm + bom + "# H\n", FrontMatter{Abstract: "T"}, markedText("4", "# H"), true},
	}
	for _, tc := range tests {
		t.Run(tc.name+"/first file", func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.src)
			checkErrors(t, errs)
			checkFrontMatter(t, c, tc.want)
			checkBlocks(t, c, tc.blocks...)
		})
		t.Run(tc.name+"/later file", func(t *testing.T) {
			c, errs := parseFiles(t, "0.md", "", "a.md", tc.src)
			if tc.firstOnly {
				checkErrors(t, errs, codeFrontMatter+"@a.md:1:1")
			} else {
				checkErrors(t, errs)
			}
			checkFrontMatter(t, c, FrontMatter{})
			checkBlocks(t, c, tc.blocks...)
		})
	}
}
