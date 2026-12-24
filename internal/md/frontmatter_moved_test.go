package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 049: the document metadata is set only in pgm.yml, so its keys
// are errors in front matter (doc 03, Front matter; D-52).

const codeMovedKey = "E-SRC-FRONTMATTER-KEY"

var movedKeys = []string{"title", "subtitle", "author", "date", "keywords"}

// checkMovedKeys checks the errors for moved keys in the given order, including
// their text. want lists "key@line:col" of a.md. Other errors are returned.
func checkMovedKeys(t *testing.T, errs []*config.Error, want ...string) (other []*config.Error) {
	t.Helper()
	var got, full []string
	for _, e := range errs {
		if e.Code != codeMovedKey {
			other = append(other, e)
			continue
		}
		got = append(got, fmt.Sprintf("%s: %s (%s)", posOf(e), e.Message, e.Hint))
	}
	for _, w := range want {
		key, pos, _ := strings.Cut(w, "@")
		full = append(full, fmt.Sprintf(`a.md:%s: front matter key %q is not allowed (remove it here and set it in pgm.yml)`, pos, key))
	}
	if strings.Join(got, "\n") != strings.Join(full, "\n") {
		t.Errorf("%s errors:\n%s\nwant:\n%s", codeMovedKey, strings.Join(got, "\n"), strings.Join(full, "\n"))
	}
	return other
}

// Each moved key is one error at the key. Its value is not checked: null and a
// wrong type give the same single error.
func TestMovedFrontMatterKey(t *testing.T) {
	values := []struct{ name, yaml string }{
		{"text", "T"},
		{"list", "[a, b]"},
		{"plain date", "2026-12-23"},
		{"null", "~"},
		{"empty", ""},
		{"mapping", "{a: [b]}"},
		{"list with a null item", "[a, ~]"},
		{"nested block", "\n  - a: b"},
	}
	for _, key := range movedKeys {
		for _, v := range values {
			t.Run(key+"/"+v.name, func(t *testing.T) {
				c, errs := parseFiles(t, "a.md", "---\n"+key+": "+v.yaml+"\n---\n")
				checkErrors(t, checkMovedKeys(t, errs, key+"@2:1"))
				checkNoWarnings(t, c)
				checkFrontMatter(t, c, FrontMatter{})
			})
		}
	}
}

// Several moved keys give one error each, in source order, at the real position
// of the key. The abstract and the body are still read.
func TestMovedFrontMatterKeysTogether(t *testing.T) {
	tests := []struct {
		name, block string // block ends before the body "# H"
		want        []string
		line        string // line of the body
	}{
		{"all, not in the documented order",
			"---\nkeywords: [k]\ndate: D\nabstract: A\nauthor:\n  - X\n  - Y\nsubtitle: S\ntitle: T\n---\n",
			[]string{"keywords@2:1", "date@3:1", "author@5:1", "subtitle@8:1", "title@9:1"}, "11"},
		{"flow mapping", "---\n{title: T, abstract: A, date: D}\n---\n", []string{"title@2:2", "date@2:25"}, "4"},
		{"quoted key", "---\nabstract: A\n\"title\": T\n---\n", []string{"title@3:1"}, "5"},
		{"byte order mark", bom + "---\ntitle: T\nabstract: A\n---\n", []string{"title@2:1"}, "5"},
		{"CRLF", "---\r\nabstract: A\r\ntitle: T\r\ndate: D\r\n---\r\n", []string{"title@3:1", "date@4:1"}, "6"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.block+"# H")
			checkErrors(t, checkMovedKeys(t, errs, tc.want...))
			checkNoWarnings(t, c)
			checkFrontMatter(t, c, FrontMatter{Abstract: "A"})
			checkBlocks(t, c, headingH(tc.line)...)
		})
	}
}

// A repeated moved key is E-SRC-FRONTMATTER-KEY at its first occurrence and the
// repeated-key error at each repeat.
func TestRepeatedMovedFrontMatterKey(t *testing.T) {
	for _, key := range movedKeys {
		t.Run(key, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", fmt.Sprintf("---\n%[1]s: a\nabstract: A\n%[1]s: b\n%[1]s: [c]\n---\n", key))
			other := checkMovedKeys(t, errs, key+"@2:1")
			checkErrors(t, other, codeFrontMatter+"@a.md:4:1", codeFrontMatter+"@a.md:5:1")
			checkNoWarnings(t, c)
			checkFrontMatter(t, c, FrontMatter{Abstract: "A"})
		})
	}
}

// A moved key does not hide the other messages of the block and the body.
func TestMovedFrontMatterKeyWithOtherErrors(t *testing.T) {
	c, errs := parseFiles(t, "a.md", "---\ntitle: T\nfoo: x\nabstract: [a]\n---\n# H\n\n:::\n")
	other := checkMovedKeys(t, errs, "title@2:1")
	checkErrors(t, other, codeFrontMatter+"@a.md:4:11", codeDivUnopened+"@a.md:8:1")
	if len(c.Warnings) != 1 || c.Warnings[0].Code != codeUnknownKey || posOf(c.Warnings[0]) != "a.md:3:1" {
		t.Errorf("warnings = %v, want one %s at a.md:3:1", c.Warnings, codeUnknownKey)
	}
	checkBlocks(t, c, headingH("6")...)
}
