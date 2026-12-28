package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for the keys of front matter (doc 03, Front matter; D-52, D-65). No key is
// allowed: abstract and the keys of the document metadata are errors, any other key
// is a warning.

const codeRejectedKey = "E-SRC-FRONTMATTER-KEY"

// movedKeys are set in pgm.yml.
var movedKeys = []string{"title", "subtitle", "author", "date", "keywords"}

var rejectedKeys = append([]string{"abstract"}, movedKeys...)

// rejectedKey, repeatedKey and unknownKey are the whole messages for a key at pos, as
// checkMessages compares them.
func rejectedKey(pos, key string) string {
	hint := "remove it here and set it in pgm.yml"
	if key == "abstract" {
		hint = `remove it here and write the text in a "::: {.abstract}" div`
	}
	return fmt.Sprintf("%s: %s: front matter key %q is not allowed (%s)", pos, codeRejectedKey, key, hint)
}

func repeatedKey(pos, key string, first int) string {
	return fmt.Sprintf("%s: %s: repeated front matter key %q, first set at line %d (remove all entries of this key)",
		pos, codeFrontMatter, key, first)
}

func unknownKey(pos, key string) string {
	return fmt.Sprintf("%s: %s: unknown front matter key %q is ignored (front matter has no keys; set the document metadata in pgm.yml)",
		pos, codeUnknownKey, key)
}

// checkMessages compares whole messages in order. A want that is only "pos: code"
// accepts any text.
func checkMessages(t *testing.T, what string, got []*config.Error, want ...string) {
	t.Helper()
	var list []string
	for _, e := range got {
		list = append(list, fmt.Sprintf("%s: %s: %s (%s)", posOf(e), e.Code, e.Message, e.Hint))
	}
	ok := len(list) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = list[i] == want[i] || strings.HasPrefix(list[i], want[i]+": ")
	}
	if !ok {
		t.Errorf("%s:\n%s\nwant:\n%s", what, strings.Join(list, "\n"), strings.Join(want, "\n"))
	}
}

// Each rejected key is one error at the key. Its value is not checked: null, a wrong
// type and a text of several lines give the same single error.
func TestRejectedFrontMatterKey(t *testing.T) {
	values := []struct{ name, yaml string }{
		{"text", "T"},
		{"quoted text", `"a: \"b\" # c"`},
		{"list", "[a, b]"},
		{"plain date", "2026-12-23"},
		{"null", "~"},
		{"empty", ""},
		{"mapping", "{a: [b]}"},
		{"list with a null item", "[a, ~]"},
		{"nested block", "\n  - a: b"},
		{"literal text", "|-\n  a\n\n  b"},
		{"folded text", ">-\n  a\n  b"},
		{"plain text on two lines", "a\n  b"},
	}
	for _, key := range rejectedKeys {
		for _, v := range values {
			t.Run(key+"/"+v.name, func(t *testing.T) {
				c, errs := parseFiles(t, "a.md", "---\n"+key+": "+v.yaml+"\n---\n")
				checkMessages(t, "errors", errs, rejectedKey("a.md:2:1", key))
				checkNoWarnings(t, c)
				checkBlocks(t, c)
			})
		}
	}
}

// Several rejected keys give one error each, in source order, at the real position
// of the key. The body is still read.
func TestRejectedFrontMatterKeysTogether(t *testing.T) {
	tests := []struct {
		name, block string // block ends before the body "# H"
		want        []string
		line        string // line of the body
	}{
		{"all, not in the documented order",
			"---\nkeywords: [k]\ndate: D\nabstract: A\nauthor:\n  - X\n  - Y\nsubtitle: S\ntitle: T\n---\n",
			[]string{"keywords@2:1", "date@3:1", "abstract@4:1", "author@5:1", "subtitle@8:1", "title@9:1"}, "11"},
		{"flow mapping", "---\n{title: T, abstract: A, date: D}\n---\n", []string{"title@2:2", "abstract@2:12", "date@2:25"}, "4"},
		{"quoted keys", "---\n\"abstract\": A\n\"title\": T\n---\n", []string{"abstract@2:1", "title@3:1"}, "5"},
		{"byte order mark", bom + "---\ntitle: T\nabstract: A\n---\n", []string{"title@2:1", "abstract@3:1"}, "5"},
		{"CRLF", "---\r\nabstract: A\r\ntitle: T\r\ndate: D\r\n---\r\n", []string{"abstract@2:1", "title@3:1", "date@4:1"}, "6"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var want []string
			for _, w := range tc.want {
				key, pos, _ := strings.Cut(w, "@")
				want = append(want, rejectedKey("a.md:"+pos, key))
			}
			c, errs := parseFiles(t, "a.md", tc.block+"# H")
			checkMessages(t, "errors", errs, want...)
			checkNoWarnings(t, c)
			checkBlocks(t, c, headingH(tc.line)...)
		})
	}
}

// The first occurrence of a repeated key has the message of the key. Each repeat is
// an error whose hint does not say to keep an entry, because no key is allowed.
func TestRepeatedFrontMatterKey(t *testing.T) {
	for _, key := range append([]string{"zeta"}, rejectedKeys...) {
		for _, first := range []string{"a", "~", "[a]"} {
			t.Run(key+"/"+first, func(t *testing.T) {
				c, errs := parseFiles(t, "a.md", fmt.Sprintf("---\n%[1]s: %[2]s\nfoo: A\n%[1]s: b\n%[1]s: [c]\n---\n", key, first))
				wantErrs := []string{repeatedKey("a.md:4:1", key, 2), repeatedKey("a.md:5:1", key, 2)}
				wantWarnings := []string{unknownKey("a.md:3:1", "foo")}
				if key == "zeta" {
					wantWarnings = append([]string{unknownKey("a.md:2:1", key)}, wantWarnings...)
				} else {
					wantErrs = append([]string{rejectedKey("a.md:2:1", key)}, wantErrs...)
				}
				checkMessages(t, "errors", errs, wantErrs...)
				checkMessages(t, "warnings", c.Warnings, wantWarnings...)
			})
		}
	}
}

// One message per key, in source order within errors and within warnings. They do
// not hide the errors of the body.
func TestFrontMatterMixedKeys(t *testing.T) {
	c, errs := parseFiles(t, "a.md", "---\nzeta: 1\ntitle: T\nabstract: |\n  some\n  text\ntitel: X\nabstract: again\ndate: ~\nzeta: 2\n---\n# H\n\n:::\n")
	checkMessages(t, "errors", errs,
		rejectedKey("a.md:3:1", "title"),
		rejectedKey("a.md:4:1", "abstract"),
		repeatedKey("a.md:8:1", "abstract", 4),
		rejectedKey("a.md:9:1", "date"),
		repeatedKey("a.md:10:1", "zeta", 2),
		"a.md:14:1: "+codeDivUnopened)
	checkMessages(t, "warnings", c.Warnings, unknownKey("a.md:2:1", "zeta"), unknownKey("a.md:7:1", "titel"))
	checkBlocks(t, c, headingH("12")...)
}

// An alias used as a key is resolved before the key is checked. As a value it is not
// checked, like any other value.
func TestFrontMatterAliasKey(t *testing.T) {
	c, errs := parseFiles(t, "a.md", "---\nfoo: &a abstract\nbar: &b title\nbaz: &c other\n*a : T\n*b : T\n*c : T\ndate: *a\n---\n")
	checkMessages(t, "errors", errs, rejectedKey("a.md:5:1", "abstract"), rejectedKey("a.md:6:1", "title"),
		rejectedKey("a.md:8:1", "date"))
	checkMessages(t, "warnings", c.Warnings, unknownKey("a.md:2:1", "foo"), unknownKey("a.md:3:1", "bar"),
		unknownKey("a.md:4:1", "baz"), unknownKey("a.md:7:1", "other"))
}

// A key that is a list or a mapping is an unknown key. It is not checked for repeats, so
// each occurrence is one warning.
func TestFrontMatterKeyIsNotScalar(t *testing.T) {
	message := func(pos, kind string) string {
		return fmt.Sprintf("%s: %s: unknown front matter key %s is ignored (front matter has no keys; set the document metadata in pgm.yml)",
			pos, codeUnknownKey, kind)
	}
	tests := []struct {
		name, block string // block ends before the body "# H"
		want        []string
		line        string // line of the body
	}{
		{"flow list", "---\n[a]: b\n---\n", []string{message("a.md:2:1", "a list")}, "4"},
		{"explicit mapping", "---\n? {a: 1}\n: b\n---\n", []string{message("a.md:2:3", "a mapping")}, "5"},
		{"the same list twice", "---\n? [a]\n: b\n? [a]\n: c\n---\n",
			[]string{message("a.md:2:3", "a list"), message("a.md:4:3", "a list")}, "7"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, errs := parseFiles(t, "a.md", tc.block+"# H\n")
			checkErrors(t, errs)
			checkMessages(t, "warnings", c.Warnings, tc.want...)
			checkBlocks(t, c, headingH(tc.line)...)
		})
	}
}
