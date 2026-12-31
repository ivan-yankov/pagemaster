package project

import (
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// CheckHasContent returns an error when pgm.yml in dir lists no content file
// (doc 04, Missing and empty content). It is separate from Load, because only
// some commands need content. It reads the YAML nodes, so it also works when
// pgm.yml has decode errors. The result is nil when Load reports a problem that
// leaves the content unknown: pgm.yml cannot be read or parsed, or content has an
// error of its own.
func CheckHasContent(dir string) *config.Error {
	path := filepath.Join(dir, ConfigFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	doc, syntaxErr := config.ParseSingleDocument(path, data)
	if syntaxErr != nil {
		return nil
	}
	var key pos // stays zero when there is no content key
	if len(doc.Content) > 0 && setValue(doc.Content[0]) != nil {
		root := doc.Content[0]
		if root.Kind != yaml.MappingNode || countKey(root, "content") > 1 {
			return nil
		}
		content := mappingEntries(root)["content"]
		if v := setValue(content.value); v != nil && (v.Kind != yaml.SequenceNode || len(v.Content) > 0) {
			return nil
		}
		key = content.pos
	}
	return at(path, key, CodeNoContent, "the project has no content files",
		"list at least one content file, e.g. content: [article.md]")
}

// countKey returns how many times the mapping n has the key name. A repeated key
// is an error of strict decoding.
func countKey(n *yaml.Node, name string) int {
	count := 0
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			count++
		}
	}
	return count
}
