package emit

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Acceptance (066): when a paragraph, list item or caption has a word that is wider than the
// line, the word breaks, and a note after it is still on the page of its marker, at every place
// near the end of a page (doc 08, Words wider than the line; D-59). The other tests of these
// words build real projects, in internal/cli/wide_words_test.go.
func TestNoteOnPageOfMarkerWithWideWord(t *testing.T) {
	const pitch = 12.66 // of the lines of body: line_gap is 0.17em
	// The word is a bit longer than a line. It starts after MkIa and ends before MkIz. When it
	// breaks, MkIz is on the next line, after the rest of the word. When it does not, MkIz is two
	// lines below or at the start of a line.
	text := "MkIa " + strings.Repeat("measurementresults", 3) + " MkIz "
	blocks := []struct {
		name, block string
		height      float64
		centred     bool
		short       bool // only with a short note: breaking many words takes Typst long
	}{
		{"note next to the word", text + "NOTE " + words(1, 16), 50, false, true},
		{"note in the last line", text + words(1, 16) + " NOTE", 50, false, false},
		{"list item", "- " + text + words(1, 9) + " NOTE", 40, false, false},
		{"paragraph in a list item", "- alfa\n\n  " + text + words(1, 9) + " NOTE", 60, false, true},
		{"figure caption", "![" + text + "NOTE](a.png)", 80, true, true},
	}
	for _, noteWords := range noteLengths[:2] {
		t.Run(fmt.Sprintf("note of %d words", noteWords), func(t *testing.T) {
			t.Parallel()
			var src strings.Builder
			start, positions := make([]int, len(blocks)+1), make([]int, len(blocks))
			for i, b := range blocks {
				start[i+1] = start[i]
				if b.short && noteWords > noteLengths[0] {
					continue
				}
				var part string
				part, positions[i] = sweep{block: b.block, height: b.height}.source(start[i], noteWords)
				src.WriteString(part)
				start[i+1] += positions[i]
			}
			all := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout), src.String()))
			for i, b := range blocks {
				if positions[i] == 0 {
					continue
				}
				t.Run(b.name, func(t *testing.T) {
					places := all.part(t, start[i], positions[i], "a")
					a, z := places.one(t, "0a"), places.one(t, "0z")
					if math.Abs(z.y-a.y-pitch) > 1.5 || !b.centred && z.x < a.x+10 {
						t.Errorf("the word does not break: the text before it is at %+v and that after it at %+v, want it on the next line (%.1fpt), after the rest of the word", a, z, pitch)
					}
					wantSweep(t, places, positions[i], "m")
					wantTogether(t, places, positions[i], "m", "n", "the note does not start on the page of its marker", false)
				})
			}
		})
	}
}
