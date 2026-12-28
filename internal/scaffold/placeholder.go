package scaffold

import (
	"fmt"
	"path"
	"strings"
)

// fillPlaceholders returns data with the placeholders replaced, in one pass, so
// that the inserted values are not scanned again. Only YAML and Markdown files
// have placeholders (doc 11, "Placeholders").
func fillPlaceholders(name string, data []byte, v values) []byte {
	var quote func(string) string
	switch path.Ext(name) {
	case ".yml", ".yaml":
		quote = yamlValue
	case ".md":
		quote = markdownText
	default:
		return data
	}
	r := strings.NewReplacer(
		"{{name}}", quote(v.name),
		"{{title}}", quote(v.title),
		"{{author}}", quote(v.author),
		"{{language}}", quote(v.language),
		"{{template}}", quote(v.template),
	)
	return []byte(r.Replace(string(data)))
}

// yamlValue returns s as a double-quoted YAML string, or null when it is empty.
func yamlValue(s string) string {
	if s == "" {
		return "null"
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\uFEFF', '\uFFFE', '\uFFFF': // YAML does not allow these as they are
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// markdownText returns s as Markdown that prints s: with a backslash before
// every ASCII punctuation character.
func markdownText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r > ' ' && r < 0x7F && !isLetterOrDigit(r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isLetterOrDigit(r rune) bool {
	return '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z'
}
