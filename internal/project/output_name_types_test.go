package project

import (
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// A value of the wrong type gives only its type error: the output name is not
// known, so neither it nor its default from name is checked.
func TestOutputNameWrongType(t *testing.T) {
	for _, pgm := range []string{
		"name: a/b\noutput: { file: 5 }\n",
		"name: a/b\noutput: x\n",
		"name: [a/b]\n",
	} {
		_, err := loadPGM(t, "content: [main.md]\n"+pgm)
		if list := errorList(t, err); len(list) != 1 || list[0].Code != config.CodeType {
			t.Errorf("%q: got %v, want one %s", pgm, list, config.CodeType)
		}
	}
}
