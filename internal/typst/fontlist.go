package typst

import "errors"

// ListFonts returns the output of `typst fonts --variants`, run with the font
// flags, environment and working directory of a build (doc 08). A non-zero
// exit gives a *CompileError without Diagnostics: they would have no position,
// and Stderr has the whole text.
func ListFonts(bin, root string, fontPaths []string, ignoreSystem bool) (listing string, err error) {
	args := append([]string{"--color", "never", "fonts", "--variants"}, fontArgs(fontPaths, ignoreSystem)...)
	stdout, _, err := run(bin, root, args)
	var failed *CompileError
	if errors.As(err, &failed) {
		failed.Diagnostics = nil
	}
	return stdout, err
}
