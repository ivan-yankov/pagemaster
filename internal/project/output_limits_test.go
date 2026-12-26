package project

import (
	"fmt"
	"strings"
	"testing"
	"unicode"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 054: the characters and the length of the output name (doc 04,
// "Output name", D-58).

// outputKeys are the two sources of the output name. source is the YAML of the
// key, with %s for the value; suffix is what the user writes after the base name.
var outputKeys = []struct {
	name, source, suffix, hint string
	line, col                  int
}{
	{"output.file", "output:\n  file: %s\n", ".pdf", outputFileHint, 3, 3},
	{"name", "name: %s\n", "", outputNameHint, 2, 1},
}

// yamlString writes s in double quotes, with every character that is not plain
// ASCII as an escape.
func yamlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < ' ' || r > '~':
			fmt.Fprintf(&b, `\U%08X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// wantOutputNameError checks that err is one E-CFG-VALUE at the key with its
// hint, and that the message is one line without raw control characters.
func wantOutputNameError(t *testing.T, path string, err error, line, col int, hint string) {
	t.Helper()
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
	}
	e := *list[0]
	if e.Message == "" || strings.ContainsFunc(e.Message, isLineOrControl) {
		t.Errorf("Message = %q, want one line without raw control characters", e.Message)
	}
	e.Message = ""
	want := config.Error{File: path, Line: line, Col: col, Code: config.CodeValue, Hint: hint}
	if e != want {
		t.Errorf("got  %+v\nwant %+v", e, want)
	}
}

func isLineOrControl(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }

// Control characters and line separators are errors; their neighbours are not.
func TestOutputNameCharacters(t *testing.T) {
	for _, tc := range []struct {
		char  rune
		valid bool
	}{
		{0x00, false}, {'\n', false}, {'\r', false}, {'\t', false}, {0x1B, false},
		{0x7F, false}, {0x85, false}, {0x2028, false}, {0x2029, false},
		{0x01, false}, {0x1F, false}, {0x80, false}, {0x9F, false},
		{' ', true}, {'~', true}, {0xA0, true}, {0x2027, true}, {0x202A, true}, {'я', true},
	} {
		for _, key := range outputKeys {
			// The place in the name does not matter.
			for _, base := range []string{"a%cb", "%cb", "a%c"} {
				base = fmt.Sprintf(base, tc.char)
				t.Run(fmt.Sprintf("%s %+q", key.name, base), func(t *testing.T) {
					path, err := loadPGM(t, "content: [main.md]\n"+fmt.Sprintf(key.source, yamlString(base+key.suffix)))
					if !tc.valid {
						wantOutputNameError(t, path, err, key.line, key.col, key.hint)
					} else if err != nil {
						t.Errorf("Load: %v, want no error", err)
					}
				})
			}
		}
	}
}

// The limit is 255 bytes in UTF-8 with .pdf, not 255 characters.
func TestOutputNameLength(t *testing.T) {
	for _, tc := range []struct {
		name, base string
		bytes      int // of base
		valid      bool
	}{
		{"Latin, longest", strings.Repeat("a", 251), 251, true},
		{"Latin, one byte more", strings.Repeat("a", 252), 252, false},
		{"Latin, longest without .pdf", strings.Repeat("a", 255), 255, false},
		{"Cyrillic, longest", strings.Repeat("я", 125) + "a", 251, true},
		{"Cyrillic, one byte more", strings.Repeat("я", 126), 252, false},
		{"130 Cyrillic letters", strings.Repeat("я", 130), 260, false},
	} {
		if len(tc.base) != tc.bytes {
			t.Fatalf("%s: the test name has %d bytes, want %d", tc.name, len(tc.base), tc.bytes)
		}
		for _, key := range outputKeys {
			t.Run(key.name+", "+tc.name, func(t *testing.T) {
				path, err := loadPGM(t, "content: [main.md]\n"+fmt.Sprintf(key.source, yamlString(tc.base+key.suffix)))
				if !tc.valid {
					wantOutputNameError(t, path, err, key.line, key.col, key.hint)
				} else if err != nil {
					t.Errorf("Load: %v, want no error", err)
				}
			})
		}
	}
}

// A name that breaks several rules gives one error.
func TestOutputNameSeveralRules(t *testing.T) {
	long := strings.Repeat("я", 130)
	for _, value := range []string{"a/\n", "\n\x00\u2028", long + "\n", long + "/", "../" + long + "\\\x1b\u2029.PDF"} {
		for _, key := range outputKeys {
			t.Run(fmt.Sprintf("%s %+.20q", key.name, value), func(t *testing.T) {
				path, err := loadPGM(t, "content: [main.md]\n"+fmt.Sprintf(key.source, yamlString(value)))
				wantOutputNameError(t, path, err, key.line, key.col, key.hint)
			})
		}
	}
}

// The new rules do not apply to name when output.file is set.
func TestOutputNameLimitsWithFileSet(t *testing.T) {
	for _, name := range []string{"a\nb", "a\x00b", "a\u2028b", strings.Repeat("я", 130)} {
		if _, err := loadPGM(t, "content: [main.md]\nname: "+yamlString(name)+"\noutput: { file: report.pdf }\n"); err != nil {
			t.Errorf("name %+.20q: Load: %v, want no error", name, err)
		}
	}
}
