// Package assets holds the files embedded into the pgm binary (doc 02).
package assets

import "embed"

// FS holds the embedded templates/, locales/ and typst/ trees, with paths
// relative to this directory (for example "templates/base/styles.yml"). The
// prefix all: includes .gitignore and .gitkeep of the scaffolds, which go:embed
// leaves out otherwise.
//
//go:embed all:templates locales typst
var FS embed.FS
