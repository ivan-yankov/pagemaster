package cli

import (
	"regexp"
	"testing"
)

// Tests for task 065: attributes and info string text without an effect (doc 03, Attributes and
// Code blocks; D-71). The forms and positions are tested in internal/md.

// Regression: the three cases of the task in its project, and errors that hide a message of
// resolve.Check. Check and build exit with 1, and the build writes no PDF.
func TestInputWithoutEffect(t *testing.T) {
	heading := func(place, item string) string {
		return regexp.QuoteMeta(place + ": error E-SRC-HEADING: invalid heading attributes: " + item + " is not allowed here " +
			`(hint: only "#sec:name" ("#app:name" for an appendix) and "-" are allowed after a heading, for example "# Title {#sec:name}")` + "\n")
	}
	formula := func(place, item string) string {
		return regexp.QuoteMeta(place + ": error E-SRC-MATH-SYNTAX: invalid attributes of display math: " + item + " is not allowed here " +
			`(hint: only "#eq:name" and "-" are allowed, for example "$$ x $$ {#eq:name}")` + "\n")
	}
	info := func(place, quoted string) string {
		return regexp.QuoteMeta(place + ": error E-SRC-CODE-INFO: unexpected " + quoted + " after the language of a code block " +
			`(hint: write only the language name after the opening fence, for example "python")` + "\n")
	}
	for _, tc := range []struct{ name, src, want string }{
		{"1 heading", "# U {color=red width=3}\n", heading("m.md:1:1", `attribute "color"`)},
		{"2 display math", "$$ x $$ {.big size=3}\n", formula("m.md:1:1", `class ".big"`)},
		{"3 code block", "```python {.numberLines} title=\"x.py\"\nx\n```\n", info("m.md:1:1", `"{.numberLines} title=\"x.py\""`)},
		{"reference to a dropped label", "See {@sec:a}.\n\n# U {#sec:a .big}\n", heading("m.md:3:1", `class ".big"`)},
		{"unknown language", "```nolang x\nx\n```\n", info("m.md:1:1", `"x"`)},
		{"all in one run", "# U {.big}\n\n$$ x $$ {size=3}\n\n```go x\n```\n",
			heading("m.md:1:1", `class ".big"`) + formula("m.md:3:1", `attribute "size"`) + info("m.md:5:1", `"x"`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantInputErrors(t, newProject(t, map[string]string{
				"pgm.yml": "name: d\nlanguage: en\ncontent: [m.md]\n", "m.md": tc.src,
			}), tc.want)
		})
	}
}
