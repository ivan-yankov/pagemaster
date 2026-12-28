package cli

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 058: `pgm check` and `pgm build` report page sizes, margins and numbers of
// columns that leave no usable text area (D-64; doc 04, Positions of page layout errors; doc 03,
// Classes and keys). The rules are tested in internal/config and internal/resolve.

// limitError is an expected error. The place is the mark § in the source of the file.
type limitError struct{ file, code string }

// limitProject writes a project of task 058 from sources with marks, and returns the wanted
// messages in output order: by file, then in the order of the marks.
func limitProject(t *testing.T, files map[string]string, errs []limitError) (dir string, want []diagPos) {
	t.Helper()
	out := map[string]string{"pgm.yml": "language: en\ncontent: [a.md]\noutput: { file: d.pdf }\n", "a.md": "alfa\n"}
	places := map[string][]diagPos{}
	for name, src := range files {
		line, col := 1, 1
		var b strings.Builder
		for _, r := range src {
			switch r {
			case '§':
				places[name] = append(places[name], diagPos{file: name, line: line, col: col})
				continue
			case '\n':
				line, col = line+1, 0
			}
			b.WriteRune(r)
			col++
		}
		out[name] = b.String()
	}
	for _, e := range errs {
		p := places[e.file][0]
		places[e.file] = places[e.file][1:]
		p.code = e.code
		want = append(want, p)
	}
	return newProject(t, out), want
}

// limitCases are the rows of the problem table of task 058, and layouts from a template.
var limitCases = []struct {
	name  string
	files map[string]string
	errs  []limitError
}{
	{"row 1", map[string]string{"layout.yml": "page: { width: §0mm }\n"}, []limitError{{"layout.yml", "E-CFG-VALUE"}}},
	{"row 2", map[string]string{"layout.yml": "page: a5\nmargins: { left: §-10mm, top: §-20mm }\n"},
		[]limitError{{"layout.yml", "E-CFG-NEGATIVE"}, {"layout.yml", "E-CFG-NEGATIVE"}}},
	{"row 3", map[string]string{"layout.yml": "page: a5\nmargins: { §top: 150mm, bottom: 100mm }\n"}, []limitError{{"layout.yml", "E-CFG-VALUE"}}},

	{"row 4, size of 0", map[string]string{"a.md": limitEntryText, "layout.yml": "layout:\n  page_layouts:\n    x: { page: { width: §0mm } }\n"},
		[]limitError{{"layout.yml", "E-CFG-VALUE"}}},
	{"row 4, negative margins", map[string]string{"a.md": limitEntryText, "layout.yml": "layout:\n  page_layouts:\n    x: { page: a5, margins: { left: §-10mm, top: §-20mm } }\n"},
		[]limitError{{"layout.yml", "E-CFG-NEGATIVE"}, {"layout.yml", "E-CFG-NEGATIVE"}}},
	{"row 4, large margins", map[string]string{"a.md": limitEntryText, "layout.yml": "layout:\n  page_layouts:\n    x: { page: a5, margins: { §top: 150mm, bottom: 100mm } }\n"},
		[]limitError{{"layout.yml", "E-CFG-VALUE"}}},
	{"row 4, unused entry", map[string]string{"layout.yml": "layout:\n  page_layouts:\n    x: { page: a5, margins: { §top: 150mm, bottom: 100mm } }\n"},
		[]limitError{{"layout.yml", "E-CFG-VALUE"}}},

	{"row 5, document", map[string]string{"layout.yml": "layout: { §columns: 60 }\n"}, []limitError{{"layout.yml", "E-CFG-VALUE"}}},
	{"row 5, div", map[string]string{"a.md": "alfa\n\n§::: {.columns n=60}\nbravo\n:::\n"}, []limitError{{"a.md", "E-SRC-DIV-KEY"}}},
	{"row 5, div after a layout", map[string]string{"a.md": "alfa\n\n{layout x}\n\n§::: {.columns n=5}\nbravo\n:::\n", "layout.yml": "layout: { page_layouts: { x: { page: a5 } } }\n"},
		[]limitError{{"a.md", "E-SRC-DIV-KEY"}}},

	{"row 6", map[string]string{"a.md": "§::: {.columns n=100000000}\nalfa\n:::\n"}, []limitError{{"a.md", "E-SRC-DIV-KEY"}}},
	{"row 6, largest number", map[string]string{"a.md": "§::: {.columns n=9223372036854775807}\nalfa\n:::\n"}, []limitError{{"a.md", "E-SRC-DIV-KEY"}}},
	{"row 6, document", map[string]string{"layout.yml": "layout: { §columns: 100000000 }\n"}, []limitError{{"layout.yml", "E-CFG-VALUE"}}},

	{"project over template", map[string]string{"pgm.yml": limitTemplate, "templates/tpl/layout.yml": "margins: { left: 90mm, right: 90mm }\n", "layout.yml": "page: { §width: 180mm }\n"},
		[]limitError{{"layout.yml", "E-CFG-VALUE"}}},
	{"template", map[string]string{"pgm.yml": limitTemplate, "templates/tpl/layout.yml": "layout: { page_layouts: { x: { §columns: 7 } } }\n"},
		[]limitError{{"templates/tpl/layout.yml", "E-CFG-VALUE"}}},
	{"font size of the project", map[string]string{"styles.yml": "styles:\n  body:\n    font: { §size: 100pt }\n"}, []limitError{{"styles.yml", "E-CFG-VALUE"}}},
	{"both directions at one key", map[string]string{"styles.yml": "styles:\n  body:\n    font: { §§size: 200pt }\n"},
		[]limitError{{"styles.yml", "E-CFG-VALUE"}, {"styles.yml", "E-CFG-VALUE"}}},
}

const (
	limitEntryText = "bravo\n\n{layout x}\n\nalfa\n"
	limitTemplate  = "language: en\ntemplate: tpl\ncontent: [a.md]\noutput: { file: d.pdf }\n"
)

// Acceptance: both commands give the errors of the docs with exit code 1, fast, and build writes
// no PDF and does not run Typst. The fake Typst would write a PDF, so the test never skips.
func TestPageLimits(t *testing.T) {
	bin := ""
	if runtime.GOOS == "windows" {
		noTypst(t) // the fake is a shell script
	} else {
		bin = fakeTypst(t, typst.PinnedTypstVersion, "")
		onPath(t, bin)
	}
	for _, tc := range limitCases {
		t.Run(tc.name, func(t *testing.T) {
			dir, want := limitProject(t, tc.files, tc.errs)
			var first string
			for _, command := range []string{"check", "build"} {
				start := time.Now()
				code, stdout, stderr := run([]string{command, dir}, testVersion)
				if d := time.Since(start); d > 5*time.Second {
					t.Errorf("pgm %s took %v", command, d)
				}
				if code != ExitUser || stdout != "" {
					t.Errorf("pgm %s: exit code = %d, want %d; stdout = %q, want empty\nstderr:\n%s", command, code, ExitUser, stdout, stderr)
				}
				got := parseDiags(t, stderr)
				if len(got) != len(want) {
					t.Errorf("pgm %s: got %d messages, want %v:\n%s", command, len(got), want, stderr)
				} else {
					for i := range want {
						if got[i] != want[i] {
							t.Errorf("pgm %s: message %d = %+v, want %+v", command, i, got[i], want[i])
						}
					}
				}
				if strings.Contains(stderr, "(built-in)") {
					t.Errorf("pgm %s reports a built-in file:\n%s", command, stderr)
				}
				if command == "check" {
					first = stderr
				} else if stderr != first {
					t.Errorf("pgm build differs from pgm check:\n%s\ncheck:\n%s", stderr, first)
				}
			}
			if isFile(filepath.Join(dir, "build", "d.pdf")) {
				t.Error("pgm build wrote a PDF")
			}
		})
	}
	if bin != "" && compileArgs(t, bin) != nil {
		t.Error("pgm build ran Typst")
	}
}
