package resolve

import (
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 051: the option for --no-raw (doc 01, stage 4; doc 03, Raw Typst; D-63).

const codeRawDisabled = "E-SRC-RAW-DISABLED"

// rawBlock is a raw Typst block.
const rawBlock = "```{=typst}\nx\n```\n"

// Acceptance: with the option every raw block is an error at its opening fence, one per
// block, in source order, which is not the order of the file names, and in every container.
// Without it there is no message.
func TestNoRaw(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []md.File
		want  []string // positions
	}{
		{"two blocks", []md.File{file("m.md", rawBlock+"\ntext\n\n  "+"```{=typst}\n  ```\n")}, []string{"m.md:1:1", "m.md:7:3"}},
		{"next to each other", []md.File{file("m.md", rawBlock+rawBlock)}, []string{"m.md:1:1", "m.md:4:1"}},
		{"containers", []md.File{file("m.md", "- a\n\n  ```{=typst}\n  b\n  ```\n\n- ```{=typst}\n  c\n  ```\n\n> ```{=typst}\n> d\n> ```\n\n"+
			"::: {.abstract}\n> - ```{=typst}\n>   e\n>   ```\n:::\n\n::: {.columns n=2}\n~~~{=typst}\nf\n~~~\n:::\n\n::: {.titlepage}\n"+rawBlock+":::\n")},
			[]string{"m.md:3:3", "m.md:7:3", "m.md:11:3", "m.md:16:5", "m.md:22:1", "m.md:28:1"}},
		{"several files", []md.File{file("z.md", "text\n"), file("m.md", "# a\n\n"+rawBlock), file("a.md", rawBlock+"\n"+rawBlock)},
			[]string{"m.md:3:1", "a.md:1:1", "a.md:5:1"}},
		{"no raw block", []md.File{file("m.md", "text\n\n```typst\nx\n```\n\n`{=typst}`\n")}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig(t, "en", []string{"{n}"})
			var want []string
			for _, p := range tc.want {
				want = append(want, at(p, codeRawDisabled))
			}
			_, res, errs := checkFilesOptions(t, cfg, Options{NoRaw: true}, "", tc.files...)
			wantPlaces(t, errs, want)
			wantPlaces(t, res.Warnings, nil)
			for _, e := range errs {
				if want := "raw Typst block is not allowed with --no-raw"; e.Message != want {
					t.Errorf("message = %q, want %q", e.Message, want)
				}
				if want := "remove the block, or run pgm without --no-raw"; e.Hint != want {
					t.Errorf("hint = %q, want %q", e.Hint, want)
				}
			}

			_, res, errs = checkFilesOptions(t, cfg, Options{}, "", tc.files...)
			wantPlaces(t, errs, nil)
			wantPlaces(t, res.Warnings, nil)
		})
	}
}

// The errors of raw blocks stand between the others in document order.
func TestNoRawWithOtherErrors(t *testing.T) {
	_, _, errs := checkFilesOptions(t, testConfig(t, "en", []string{"{n}"}), Options{NoRaw: true}, "",
		file("m.md", "{@eq:x}\n\n"+rawBlock+"\n{@eq:y}\n"))
	wantPlaces(t, errs, []string{at("m.md:1:1", "E-REF-UNKNOWN"), at("m.md:3:1", codeRawDisabled), at("m.md:7:1", "E-REF-UNKNOWN")})
}
