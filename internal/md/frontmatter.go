package md

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Front matter codes (doc 03, Front matter).
const (
	CodeFrontMatter    = "E-SRC-FRONT-MATTER"
	CodeFrontMatterKey = "E-SRC-FRONTMATTER-KEY"
	CodeUnknownKey     = "W-SRC-UNKNOWN-KEY"
)

// FrontMatter holds the front matter fields (doc 03, Front matter). A field
// that is not set is empty. The document metadata is in config.PGM (D-52).
type FrontMatter struct {
	Abstract string
}

// splitFrontMatter finds the front matter block of a content file, after an
// optional byte order mark. found reports that src opens a block, closed that the
// block ends. block is the text between the delimiters. body is src with
// every line of the block replaced by an empty line, so positions in it are
// the real lines of the file; without a block it is src itself, with its
// byte order mark, because parse ignores one too.
func splitFrontMatter(src []byte) (block, body []byte, found, closed bool) {
	unmarked := bytes.TrimPrefix(src, []byte(byteOrderMark))
	first, rest := cutLine(unmarked)
	if !isFrontMatterDelimiter(first) {
		return nil, src, false, false
	}
	src = unmarked
	blockStart := len(first)
	for len(rest) > 0 {
		var line []byte
		start := len(src) - len(rest)
		line, rest = cutLine(rest)
		if !isFrontMatterDelimiter(line) {
			continue
		}
		head := src[:len(src)-len(rest)]
		body = append(bytes.Repeat([]byte("\n"), bytes.Count(head, []byte("\n"))), rest...)
		return src[blockStart:start], body, true, true
	}
	return nil, nil, true, false
}

// cutLine splits src after its first line end.
func cutLine(src []byte) (line, rest []byte) {
	if i := bytes.IndexByte(src, '\n'); i >= 0 {
		return src[:i+1], src[i+1:]
	}
	return src, nil
}

// isFrontMatterDelimiter reports whether line is `---` at the first column,
// followed only by spaces or tabs.
func isFrontMatterDelimiter(line []byte) bool {
	line = bytes.TrimSuffix(line, []byte("\n"))
	line = bytes.TrimSuffix(line, []byte("\r"))
	return string(bytes.TrimRight(line, " \t")) == "---"
}

// frontMatterReader decodes one front matter block and collects its errors
// and warnings.
type frontMatterReader struct {
	file     string
	block    []byte
	fm       FrontMatter
	errs     config.Errors
	warnings config.Errors
}

// readFrontMatter decodes block, the text that starts on line 2 of file.
func readFrontMatter(block []byte, file string) (FrontMatter, config.Errors, config.Errors) {
	r := &frontMatterReader{file: file, block: block}
	if root := r.parse(); root != nil {
		r.mapping(root)
	}
	return r.fm, r.errs, r.warnings
}

// parse returns the root node of the block, or nil if the block has no
// content or is not one valid YAML document.
func (r *frontMatterReader) parse() *yaml.Node {
	// The library reports these characters without a line.
	if off := unreadable(r.block); off >= 0 {
		r.syntaxError(off, "the file is not valid UTF-8 or has a control character")
		return nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(r.block))
	var doc, next yaml.Node
	err := dec.Decode(&doc)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		if err = dec.Decode(&next); errors.Is(err, io.EOF) {
			return doc.Content[0]
		}
	}
	if err != nil {
		off, msg := r.locate(err)
		r.syntaxError(off, msg)
		return nil
	}
	r.syntaxError(r.offset(next.Line, 1), "more than one YAML document")
	return nil
}

// unreadable returns the offset of the first byte that YAML does not allow
// in any place, or -1.
func unreadable(b []byte) int {
	for i := 0; i < len(b); {
		c, n := utf8.DecodeRune(b[i:])
		if c == utf8.RuneError && n == 1 || c == '\uFFFE' || c == '\uFFFF' ||
			unicode.IsControl(c) && c != '\t' && c != '\n' && c != '\r' && c != '\u0085' {
			return i
		}
		i += n
	}
	return -1
}

var (
	yamlErrorLine     = regexp.MustCompile(`^line (\d+): `)
	yamlUnknownAnchor = regexp.MustCompile(`^unknown anchor '(.*)' referenced$`)
)

// locate returns the offset of the line where the YAML library found a
// syntax error, and its message without the line number.
func (r *frontMatterReader) locate(err error) (off int, msg string) {
	msg = strings.TrimPrefix(err.Error(), "yaml: ")
	if m := yamlUnknownAnchor.FindStringSubmatch(msg); m != nil {
		return max(0, bytes.Index(r.block, []byte("*"+m[1]))), msg
	}
	// Without a line number the error is on the first line.
	line := 1
	if m := yamlErrorLine.FindStringSubmatch(msg); m != nil {
		msg = msg[len(m[0]):]
		line, _ = strconv.Atoi(m[1])
		// The library counts lines from 0 in the errors of its parser, but
		// from 1 in those of its scanner.
		if strings.HasPrefix(msg, "did not find expected ") {
			line++
		}
	}
	// An error at the end of the block is on its last line.
	return min(r.offset(line, 1), max(0, len(r.block)-1)), msg
}

// syntaxError reports an error that has a line but no column.
func (r *frontMatterReader) syntaxError(off int, msg string) {
	p := r.pos(off)
	r.errs = append(r.errs, &config.Error{File: p.File, Line: p.Line, Code: CodeFrontMatter,
		Message: "invalid front matter: " + msg,
		Hint:    `write one "key: value" pair per line, and quote values that contain ": " or start with a special character`})
}

// offset converts a line and column of the YAML library to a byte offset in
// the block. The library counts columns in characters, and it also ends
// lines at a lone CR, U+0085, U+2028 and U+2029.
func (r *frontMatterReader) offset(line, col int) int {
	off := 0
	for l, c := 1, 1; off < len(r.block) && (l < line || l == line && c < col); {
		ch, n := utf8.DecodeRune(r.block[off:])
		off += n
		c++
		switch ch {
		case '\r':
			if off < len(r.block) && r.block[off] == '\n' {
				off++
			}
			fallthrough
		case '\n', '\u0085', '\u2028', '\u2029':
			l, c = l+1, 1
		}
	}
	return off
}

// pos converts a byte offset in the block to a position in the file.
func (r *frontMatterReader) pos(off int) ir.Pos {
	before := r.block[:off]
	return ir.Pos{File: r.file, Line: 2 + bytes.Count(before, []byte("\n")),
		Col: off - bytes.LastIndexByte(before, '\n')}
}

func (r *frontMatterReader) errorAt(n *yaml.Node, msg, hint string) {
	r.errs = append(r.errs, frontMatterError(r.pos(r.offset(n.Line, n.Column)), msg, hint))
}

func frontMatterError(p ir.Pos, msg, hint string) *config.Error {
	return &config.Error{File: p.File, Line: p.Line, Col: p.Col, Code: CodeFrontMatter, Message: msg, Hint: hint}
}

// abstractKey is the only key that front matter may set.
const abstractKey = "abstract"

// mapping reads the keys of the block. Of a repeated key the first is kept.
func (r *frontMatterReader) mapping(root *yaml.Node) {
	if root.Kind != yaml.MappingNode {
		r.errorAt(root, "front matter must be a mapping of keys, got "+describeYAML(root),
			"write key: value pairs")
		return
	}
	firstLine := map[string]int{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		key := resolveAlias(k)
		if key.Kind != yaml.ScalarNode {
			r.unknownKey(k, describeYAML(key))
			continue
		}
		name := key.Value
		if line, ok := firstLine[name]; ok {
			r.errorAt(k, fmt.Sprintf("repeated front matter key %q, first set at line %d", name, line),
				"keep only one of the entries")
			continue
		}
		firstLine[name] = r.pos(r.offset(k.Line, k.Column)).Line
		switch name {
		case abstractKey:
			r.fm.Abstract = r.scalar(name, v)
		case "title", "subtitle", "author", "date", "keywords":
			r.movedKey(k, name)
		default:
			r.unknownKey(k, strconv.Quote(name))
		}
	}
}

// movedKey reports a key that is set only in pgm.yml. Its value is not checked.
func (r *frontMatterReader) movedKey(k *yaml.Node, name string) {
	p := r.pos(r.offset(k.Line, k.Column))
	r.errs = append(r.errs, &config.Error{File: p.File, Line: p.Line, Col: p.Col, Code: CodeFrontMatterKey,
		Message: fmt.Sprintf("front matter key %q is not allowed", name),
		Hint:    "remove it here and set it in pgm.yml"})
}

func (r *frontMatterReader) unknownKey(k *yaml.Node, name string) {
	p := r.pos(r.offset(k.Line, k.Column))
	hint := "allowed keys: " + abstractKey
	if s := config.Suggest(resolveAlias(k).Value, []string{abstractKey}); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	r.warnings = append(r.warnings, &config.Error{File: p.File, Line: p.Line, Col: p.Col,
		Code: CodeUnknownKey, Message: fmt.Sprintf("unknown front matter key %s is ignored", name), Hint: hint})
}

// scalar returns the text of a scalar as written; null is not set.
func (r *frontMatterReader) scalar(key string, n *yaml.Node) string {
	v := resolveAlias(n)
	if v.Kind != yaml.ScalarNode {
		r.errorAt(n, fmt.Sprintf("%s: expected a text, got %s", key, describeYAML(v)), "write one value")
		return ""
	}
	if isNullYAML(v) {
		return ""
	}
	return v.Value
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

func isNullYAML(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

// describeYAML names the kind of n for messages.
func describeYAML(n *yaml.Node) string {
	switch {
	case n.Kind == yaml.MappingNode:
		return "a mapping"
	case n.Kind == yaml.SequenceNode:
		return "a list"
	case isNullYAML(n):
		return "null"
	}
	return fmt.Sprintf("%q", n.Value)
}
