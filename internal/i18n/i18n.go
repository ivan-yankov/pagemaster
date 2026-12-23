// Package i18n loads localized labels (doc 10, "Locale files").
package i18n

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Error codes (doc 10, "Locale error codes").
const (
	// CodeLang: there is no built-in locale for the language.
	CodeLang = "E-I18N-LANG"
	// CodeLabel: the locale has no label for a key.
	CodeLabel = "E-I18N-LABEL"
)

// Locale is the set of labels of one language: the embedded locale with the
// project's overrides applied.
type Locale struct {
	lang   string
	labels map[string]string // dotted key -> label
}

// Load returns the embedded locale for lang with the keys of the project
// locale file at overridePath applied on top. An empty overridePath means no
// project override. A language without an embedded locale is E-I18N-LANG at
// langPos, the position of the language key in pgm.yml.
//
// The project file is parsed strictly (INV-CFG-1, doc 04 "Files"): a key that
// the embedded locale of lang does not have is E-CFG-UNKNOWN-KEY, a value of
// the wrong shape is E-CFG-TYPE. Errors are collected and returned together.
// A non-nil error is always config.Errors.
func Load(lang string, langPos config.Position, overridePath string) (*Locale, error) {
	name := fileName(lang)
	data, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		return nil, config.Errors{{
			File: langPos.File, Line: langPos.Line, Col: langPos.Col, Code: CodeLang,
			Message: fmt.Sprintf("no built-in locale for language %q", lang),
			Hint:    "available languages: " + strings.Join(languages(), ", "),
		}}
	}
	labels := map[string]string{}
	if errs := parse(name, data, nil, labels); len(errs) > 0 {
		return nil, errs
	}
	if overridePath != "" {
		data, err := os.ReadFile(overridePath)
		if err != nil {
			return nil, config.Errors{{
				File: overridePath, Code: config.CodeRead,
				Message: fmt.Sprintf("cannot read locale file: %v", err),
				Hint:    "check that the file exists and is readable",
			}}
		}
		known := make(map[string]string, len(labels))
		for k, v := range labels {
			known[k] = v
		}
		override := map[string]string{}
		if errs := parse(overridePath, data, known, override); len(errs) > 0 {
			return nil, errs
		}
		for k, v := range override {
			labels[k] = v
		}
	}
	return &Locale{lang: lang, labels: labels}, nil
}

// fileName returns the path of the locale file of lang, both in the embedded
// assets and below the project directory.
func fileName(lang string) string {
	return "locales/" + lang + ".yml"
}

// languages returns the languages with an embedded locale, sorted.
func languages() []string {
	// The pattern is constant and valid, so Glob cannot fail.
	files, _ := fs.Glob(assets.FS, fileName("*"))
	langs := make([]string, len(files))
	for i, f := range files {
		langs[i] = strings.TrimSuffix(path.Base(f), ".yml")
	}
	sort.Strings(langs)
	return langs
}

// Label returns the label for a dotted key such as "names.figure". A missing
// key is E-I18N-LABEL (INV-I18N-1). It has no line because no file declares
// the key.
func (l *Locale) Label(key string) (string, error) {
	if v, ok := l.labels[key]; ok {
		return v, nil
	}
	return "", config.Errors{{
		File: fileName(l.lang), Code: CodeLabel,
		Message: fmt.Sprintf("locale %q has no label for key %q", l.lang, key),
		Hint:    "the built-in locale is incomplete, report it as a PageMaster bug",
	}}
}

// parser walks one locale file. known holds the leaf keys of the embedded
// locale; nil means every key is accepted (the embedded file itself).
type parser struct {
	file     string
	known    map[string]string
	sections map[string]bool // dotted prefixes of known keys
	out      map[string]string
	errs     config.Errors
}

// parse decodes a locale file and stores its labels into out under their
// dotted keys. Every leaf must be a string.
func parse(file string, data []byte, known map[string]string, out map[string]string) config.Errors {
	doc, cerr := config.ParseSingleDocument(file, data)
	if cerr != nil {
		return config.Errors{cerr}
	}
	p := &parser{file: file, known: known, out: out}
	if known != nil {
		p.sections = map[string]bool{}
		for k := range known {
			for i, r := range k {
				if r == '.' {
					p.sections[k[:i]] = true
				}
			}
		}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil // empty file
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		p.add(root, config.CodeType, "locale file must be a mapping of keys to labels",
			"write keys such as names.figure as nested mappings")
		return p.errs
	}
	p.mapping("", root)
	return p.errs
}

func (p *parser) add(n *yaml.Node, code, msg, hint string) {
	p.errs = append(p.errs, &config.Error{
		File: p.file, Line: n.Line, Col: n.Column, Code: code, Message: msg, Hint: hint,
	})
}

// mapping walks the entries of m in document order, so errors come out sorted
// by position.
func (p *parser) mapping(prefix string, m *yaml.Node) {
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		key := prefix + k.Value
		if first, dup := seen[k.Value]; dup {
			p.add(k, config.CodeDuplicateKey,
				fmt.Sprintf("duplicate key %q, first set at line %d", key, first.Line),
				"keep only one of the entries")
			continue
		}
		seen[k.Value] = k
		_, isLeaf := p.known[key]
		isSection := p.sections[key]
		if p.known != nil && !isLeaf && !isSection {
			p.unknownKey(k, key)
			continue
		}
		switch {
		case v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str":
			if p.known != nil && !isLeaf {
				p.add(v, config.CodeType,
					fmt.Sprintf("locale key %q is a section, got a string label", key),
					"give the labels of this section as a nested mapping")
				continue
			}
			p.out[key] = v.Value
		case v.Kind == yaml.MappingNode:
			if p.known != nil && !isSection {
				p.add(v, config.CodeType,
					fmt.Sprintf("locale key %q is a label, got a mapping", key),
					"give the label as a quoted string")
				continue
			}
			p.mapping(key+".", v)
		default:
			p.add(v, config.CodeType,
				fmt.Sprintf("locale key %q: want a string label or a mapping, got %s", key, v.ShortTag()),
				"quote the label")
		}
	}
}

func (p *parser) unknownKey(k *yaml.Node, key string) {
	names := make([]string, 0, len(p.known))
	for name := range p.known {
		names = append(names, name)
	}
	sort.Strings(names)
	hint := "use a key of the built-in locale, see doc 10 \"Locale files\""
	if s := config.Suggest(key, names); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	p.add(k, config.CodeUnknownKey, fmt.Sprintf("unknown locale key %q", key), hint)
}
