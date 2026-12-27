package cli

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/emit"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Codes of Typst messages (doc 08, Diagnostics; doc 10, Fonts).
const (
	codeCompileError   = "E-TYPST-COMPILE"
	codeCompileWarning = "W-TYPST-COMPILE"
	codeFontMissing    = "W-FONT-MISSING"
	codeFontNone       = "E-FONT-NONE"
)

// libraryFile is the Typst library as Typst names it in messages.
const libraryFile = buildDir + "/pgm.typ"

// The copies of the .bib and the CSL file as Typst names them in messages (doc 08,
// Generated files).
const (
	bibliographyCopy = buildDir + "/bibliography.bib"
	cslCopy          = buildDir + "/bibliography.csl"
)

// noUsableFont is the message of the font assertion of pm-setup in pgm.typ.
const noUsableFont = "assertion failed: pgm: no usable font"

const noUsableFontHint = "add font files to a directory in fonts.paths, set fonts.ignore_system: false, " +
	"or install the official Typst " + typst.PinnedTypstVersion

const fontMissingHint = "add the font files to a directory in fonts.paths, or use another font.family"

// unknownFont starts the Typst warning about a missing font family.
const unknownFont = "unknown font family: "

// compileErrorDiagnostics converts the messages of a failed run. There is
// always an error among them, also when Typst printed none that was parsed.
func compileErrorDiagnostics(failed *typst.CompileError, sourceMap *emit.SourceMap, copies map[string]string) []Diagnostic {
	out := typstDiagnostics(failed.Diagnostics, sourceMap, copies)
	for _, d := range out {
		if d.Severity == SeverityError {
			return out
		}
	}
	return append(out, Diagnostic{File: noFile, Code: codeCompileError, Message: failed.Error()})
}

// typstDiagnostics converts Typst messages, in their order, to diagnostics at
// the source position. A missing font family is reported once (doc 08,
// Diagnostics).
func typstDiagnostics(messages []typst.Diagnostic, sourceMap *emit.SourceMap, copies map[string]string) []Diagnostic {
	out := make([]Diagnostic, 0, len(messages))
	missingFamilies := map[string]int{} // message -> index in out
	for _, m := range messages {
		if isNoUsableFont(m) {
			out = append(out, Diagnostic{File: noFile, Code: codeFontNone,
				Message: "Typst finds no usable font", Hint: noUsableFontHint})
			continue
		}
		if m.Severity == typst.SeverityWarning && strings.HasPrefix(m.Message, unknownFont) {
			i, seen := missingFamilies[m.Message]
			if !seen {
				i = len(out)
				missingFamilies[m.Message] = i
				out = append(out, missingFamily(m))
			}
			if pos, ok := contentPosition(m, sourceMap); ok && out[i].File == noFile {
				out[i].File, out[i].Line, out[i].Col = pos.File, pos.Line, pos.Col
			}
			continue
		}
		pos := sourcePosition(m, sourceMap, copies)
		d := Diagnostic{
			File: pos.File, Line: pos.Line, Col: pos.Col,
			Code: codeCompileError, Message: m.Message, Hint: strings.Join(m.Hints, "; "),
		}
		if m.Severity == typst.SeverityWarning {
			d.Severity, d.Code = SeverityWarning, codeCompileWarning
		}
		out = append(out, d)
	}
	return out
}

// missingFamily converts the Typst warning about a missing family, without a
// position.
func missingFamily(m typst.Diagnostic) Diagnostic {
	hint := strings.Join(m.Hints, "; ")
	if hint == "" {
		hint = fontMissingHint
	}
	return Diagnostic{File: noFile, Severity: SeverityWarning, Code: codeFontMissing, Message: m.Message, Hint: hint}
}

// isNoUsableFont reports whether m is the font assertion of the library. The
// same text raised anywhere else has no special meaning.
func isNoUsableFont(m typst.Diagnostic) bool {
	return m.Severity == typst.SeverityError && m.Message == noUsableFont &&
		filepath.ToSlash(m.Position.File) == libraryFile
}

// sourcePosition maps the position of m to the Markdown source, or from a copy to
// the original, which has the same bytes. A position that cannot be mapped stays in
// the generated file. copies is checkedProject.copies.
func sourcePosition(m typst.Diagnostic, sourceMap *emit.SourceMap, copies map[string]string) typst.Position {
	pos := m.Position
	if pos.File == "" {
		return typst.Position{File: noFile}
	}
	pos.File = filepath.ToSlash(pos.File)
	if original := copies[pos.File]; original != "" {
		pos.File = original
		return pos
	}
	if src, ok := contentPosition(m, sourceMap); ok {
		return src
	}
	return pos
}

// contentPosition maps the position of m to a content file. ok is false when it
// cannot be mapped.
func contentPosition(m typst.Diagnostic, sourceMap *emit.SourceMap) (pos typst.Position, ok bool) {
	body := path.Join(buildDir, "body.typ")
	file, line := filepath.ToSlash(m.Position.File), m.Position.Line
	if file == libraryFile {
		// The library was called from the document: use the innermost call.
		for _, frame := range m.Trace {
			if filepath.ToSlash(frame.File) == body {
				file, line = body, frame.Line
				break
			}
		}
	}
	if file != body {
		return typst.Position{}, false
	}
	src, ok := sourceMap.Lookup(line)
	if !ok {
		return typst.Position{}, false
	}
	return typst.Position{File: src.File, Line: src.Line, Col: src.Col}, true
}
