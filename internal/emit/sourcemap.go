package emit

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// bodyFile is the generated file that the source map describes.
const bodyFile = "body.typ"

// SourceMap maps lines of body.typ to the first source line of their block
// (doc 08, "Generated files").
type SourceMap struct {
	entries []mapEntry // in ascending order of Line
}

type mapEntry struct {
	Line       int    `json:"line"`
	Source     string `json:"source"`
	SourceLine int    `json:"source_line"`
}

// Lookup returns the source position of a 1-based line of body.typ. The
// position has no column (Col is 0). ok is false for a line outside a block.
func (m *SourceMap) Lookup(line int) (pos ir.Pos, ok bool) {
	i, ok := slices.BinarySearchFunc(m.entries, line, func(e mapEntry, line int) int {
		return cmp.Compare(e.Line, line)
	})
	if !ok {
		return ir.Pos{}, false
	}
	return ir.Pos{File: m.entries[i].Source, Line: m.entries[i].SourceLine}, true
}

// add maps the lines first to last, which must come after all earlier ones.
func (m *SourceMap) add(first, last int, pos ir.Pos) {
	for line := first; line <= last; line++ {
		m.entries = append(m.entries, mapEntry{Line: line, Source: pos.File, SourceLine: pos.Line})
	}
}

// json returns the content of sourcemap.json.
func (m *SourceMap) json() ([]byte, error) {
	lines := m.entries
	if lines == nil {
		lines = []mapEntry{} // [] and not null
	}
	data, err := json.MarshalIndent(struct {
		File  string     `json:"file"`
		Lines []mapEntry `json:"lines"`
	}{bodyFile, lines}, "", "  ")
	return append(data, '\n'), err
}
