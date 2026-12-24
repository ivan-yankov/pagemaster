package cli

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// Tests for task 049: the metadata of the built PDF (doc 08, Emission rules).

// The PDF has exactly the title, the authors and the keywords of pgm.yml. Typst
// joins the items of a list with ", ". The values are read from the PDF itself,
// so the test needs no other tool.
func TestIntegrationPDFMetadata(t *testing.T) {
	realTypst(t)
	tests := []struct {
		name, metadata string
		want           map[string]string
	}{
		{"Cyrillic", "title: Енергия и маса\nsubtitle: Подзаглавие\nauthor: [Иван Петров, Мария Иванова]\n" +
			"date: 2026-12-23\nkeywords: [енергия, маса]\n",
			map[string]string{"Title": "Енергия и маса", "Author": "Иван Петров, Мария Иванова", "Keywords": "енергия, маса"}},
		{"one author and special characters", `title: 'Я "x" \ #a $b$ *c* ] (d'` + "\nauthor: Ивàн \U0001D4D0\nkeywords: ['#к']\n",
			map[string]string{"Title": `Я "x" \ #a $b$ *c* ] (d`, "Author": "Ивàн \U0001D4D0", "Keywords": "#к"}},
		{"none", "name: example\n", map[string]string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": tc.metadata + "language: bg\ncontent: [main.md]\noutput: { file: out.pdf }\nfonts: { ignore_system: true }\n",
				"main.md": "# Глава\n\nТекст.\n",
			})
			build(t, ExitOK, dir)
			pdf, err := os.ReadFile(filepath.Join(dir, "build", "out.pdf"))
			if err != nil {
				t.Fatal(err)
			}
			info, err := pdfInfo(string(pdf))
			if err != nil {
				t.Fatalf("the metadata cannot be read, so it is not checked: %v", err)
			}
			// Typst always writes its name, so the right dictionary was read.
			if !strings.HasPrefix(info["Creator"], "Typst ") {
				t.Fatalf("no Creator in the metadata %q", info)
			}
			got := map[string]string{}
			for _, key := range []string{"Title", "Author", "Keywords", "Subject"} {
				if v, ok := info[key]; ok {
					got[key] = v
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("metadata = %q, want %q", got, tc.want)
			}
		})
	}
}

var pdfInfoRef = regexp.MustCompile(`/Info\s+(\d+)\s+(\d+)\s+R`)

// pdfInfo returns the text entries of the information dictionary of a PDF. It
// reads only the form that Typst writes: a trailer and an uncompressed
// dictionary with string values.
func pdfInfo(pdf string) (map[string]string, error) {
	i := strings.LastIndex(pdf, "trailer")
	if i < 0 {
		return nil, fmt.Errorf("there is no trailer")
	}
	ref := pdfInfoRef.FindStringSubmatch(pdf[i:])
	if ref == nil {
		return nil, fmt.Errorf("the trailer has no /Info")
	}
	object := regexp.MustCompile(`(?:^|[\r\n])` + ref[1] + `\s+` + ref[2] + `\s+obj\s*<<`).FindStringIndex(pdf)
	if object == nil {
		return nil, fmt.Errorf("there is no object %s", ref[1])
	}
	rest := pdf[object[1]:]
	info := map[string]string{}
	for {
		rest = strings.TrimLeft(rest, " \t\r\n")
		if strings.HasPrefix(rest, ">>") {
			return info, nil
		}
		m := regexp.MustCompile(`^/([A-Za-z]+)\s*`).FindStringSubmatch(rest)
		if m == nil {
			return nil, fmt.Errorf("no key at %.40q", rest)
		}
		value, after, err := pdfString(rest[len(m[0]):])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m[1], err)
		}
		info[m[1]], rest = value, after
	}
}

// pdfString reads a literal or hexadecimal string at the start of s.
func pdfString(s string) (value, rest string, err error) {
	if after, ok := strings.CutPrefix(s, "<"); ok {
		digits, rest, _ := strings.Cut(after, ">")
		data, err := hex.DecodeString(digits)
		if err != nil {
			return "", "", err
		}
		value, err = pdfText(string(data))
		return value, rest, err
	}
	if !strings.HasPrefix(s, "(") {
		return "", "", fmt.Errorf("no string at %.40q", s)
	}
	var b strings.Builder
	depth := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '(':
			if depth++; depth > 1 {
				b.WriteByte(c)
			}
		case ')':
			if depth--; depth == 0 {
				value, err = pdfText(b.String())
				return value, s[i+1:], err
			}
			b.WriteByte(c)
		case '\\':
			if i++; i == len(s) {
				return "", "", fmt.Errorf("the string is not closed")
			}
			if octal := regexp.MustCompile(`^[0-7]{1,3}`).FindString(s[i:]); octal != "" {
				v, _ := strconv.ParseUint(octal, 8, 16)
				b.WriteByte(byte(v))
				i += len(octal) - 1
			} else if j := strings.IndexByte("nrtbf", s[i]); j >= 0 {
				b.WriteByte("\n\r\t\b\f"[j])
			} else {
				b.WriteByte(s[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", "", fmt.Errorf("the string is not closed")
}

// pdfText decodes UTF-16BE with a byte order mark, or ASCII.
func pdfText(s string) (string, error) {
	if after, ok := strings.CutPrefix(s, "\xfe\xff"); ok {
		if len(after)%2 != 0 {
			return "", fmt.Errorf("odd number of bytes in UTF-16")
		}
		var units []uint16
		for i := 0; i < len(after); i += 2 {
			units = append(units, uint16(after[i])<<8|uint16(after[i+1]))
		}
		return string(utf16.Decode(units)), nil
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return "", fmt.Errorf("%q is neither UTF-16 nor ASCII", s)
		}
	}
	return s, nil
}

// TestPDFInfo checks the reader itself, so that TestIntegrationPDFMetadata cannot
// pass because it reads nothing.
func TestPDFInfo(t *testing.T) {
	const before, after = "%PDF-1.7\n1 0 obj\n<</Title/P>>\nendobj\n7 0 obj\n<<", ">>\nendobj\ntrailer\n<</Size 8/Info 7 0 R>>\n"
	tests := []struct {
		name, pdf string
		want      map[string]string // nil: an error
	}{
		{"UTF-16 and ASCII", before + `/Title<FEFF042F0020D835DCD0>/Creator(a \(b\) (c) \\ \101)` + after,
			map[string]string{"Title": "Я \U0001D4D0", "Creator": `a (b) (c) \ A`}},
		{"empty", before + after, map[string]string{}},
		{"no trailer", before + ">>", nil},
		{"no information dictionary", "trailer\n<</Size 8>>\n", nil},
		{"no such object", "17 0 obj\n<<>>\ntrailer\n<</Info 7 0 R>>\n", nil},
		{"other encoding", before + `/Title(\351)` + after, nil},
		{"string is not closed", before + `/Title(a`, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pdfInfo(tc.pdf)
			if (err != nil) != (tc.want == nil) || err == nil && !reflect.DeepEqual(got, tc.want) {
				t.Errorf("pdfInfo = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
