// Package typst locates, verifies and runs the Typst compiler (doc 01, doc 02).
package typst

// PinnedTypstVersion is the Typst release the build is verified against
// (backlog 001). It has no "v" prefix so it compares directly with the
// second field of `typst --version`.
const PinnedTypstVersion = "0.15.1"
