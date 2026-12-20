// Package assets holds the files embedded into the pgm binary (doc 02).
package assets

import "embed"

// FS holds the embedded templates/ and locales/ trees, with paths relative
// to this directory (for example "templates/base/styles.yml"). The typst/
// tree is added to the directive when it gets its first file (task 022);
// go:embed rejects a directory without files.
//
//go:embed templates locales
var FS embed.FS
