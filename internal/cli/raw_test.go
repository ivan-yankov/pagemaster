package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 051: hard line breaks and raw Typst blocks as they are printed, Typst errors
// in raw blocks, and the flag --no-raw (docs 03, 08 and 09; D-62, D-63).

// rawDisabled is the message for a raw block with --no-raw.
func rawDisabled(file string, line, col int) docDiag {
	return docErr(file, line, col, "E-SRC-RAW-DISABLED",
		"raw Typst block is not allowed with --no-raw (hint: remove the block, or run pgm without --no-raw)")
}

// noRawCommands are the commands with the flag, with a Typst that must not run.
func noRawCommands(bin string) map[string][]string {
	return map[string][]string{"check": {"check"}, "build": {"build", "--typst-path", bin}}
}

// Acceptance: with --no-raw every raw block is an error at its opening fence, also in a
// container and in a later content file, and check and build give the same messages. Without
// the flag there is no message. The build stops before it locates Typst. The names of the
// content files are in ascending order, because the commands sort their messages by file.
func TestNoRaw(t *testing.T) {
	want := []docDiag{
		rawDisabled("chapters/01.md", 3, 1), rawDisabled("chapters/01.md", 9, 3),
		rawDisabled("main.md", 3, 3), rawDisabled("main.md", 7, 3), rawDisabled("main.md", 12, 1),
	}
	for _, name := range []string{"check", "build"} {
		t.Run(name, func(t *testing.T) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			command := noRawCommands(bin)[name]
			dir := copyProject(t, projectFixture("raw-typst"))
			code, stdout, stderr := run(append(command, "--no-raw", dir), testVersion)
			if code != ExitUser || stdout != "" {
				t.Errorf("exit code = %d, stdout = %q; want %d and nothing", code, stdout, ExitUser)
			}
			wantDocDiags(t, stderr, want)
			if args := compileArgs(t, bin); args != nil {
				t.Errorf("Typst was run: %q", args)
			}
			if files := readTree(t, dir); files["build/body.typ"] != "" {
				t.Error("build/ was written")
			}

			if code, _, stderr := run(append(command, dir), testVersion); code != ExitOK || stderr != "" {
				t.Errorf("without the flag: exit code = %d, stderr = %q; want %d and nothing", code, stderr, ExitOK)
			}
		})
	}
	t.Run("no Typst is needed", func(t *testing.T) {
		noTypst(t)
		wantDocDiags(t, build(t, ExitUser, "--no-raw", copyProject(t, projectFixture("raw-typst"))), want)
	})
}

// The messages are sorted by file name, then line and column, not by the order of the content
// files (doc 09; INV-CLI-2).
func TestNoRawFileOrder(t *testing.T) {
	const pgm = "language: en\ncontent: [z.md, a.md]\n"
	const block = "```{=typst}\nx\n```\n"
	files := map[string]string{
		"pgm.yml": pgm,
		"z.md":    "alfa\n\n" + block + "\nbravo\n\n- charlie\n\n  ```{=typst}\n  x\n  ```\n",
		"a.md":    block + "\ndelta\n\n" + block,
	}
	want := []docDiag{rawDisabled("a.md", 1, 1), rawDisabled("a.md", 7, 1), rawDisabled("z.md", 3, 1), rawDisabled("z.md", 11, 3)}
	for name, command := range noRawCommands(fakeTypst(t, typst.PinnedTypstVersion, "")) {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := run(append(command, "--no-raw", newProject(t, files)), testVersion)
			if code != ExitUser || stdout != "" {
				t.Errorf("exit code = %d, stdout = %q; want %d and nothing", code, stdout, ExitUser)
			}
			wantDocDiags(t, stderr, want)
		})
	}
}

// Acceptance: a document without raw blocks is not affected. A block with E-SRC-RAW gets no
// second message, and an unclosed one stops the run before the others are found (doc 03).
func TestNoRawOtherBlocks(t *testing.T) {
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	for _, tc := range []struct {
		name, src string
		wantCode  int
		want      []docDiag
	}{
		{"no raw block", "alfa  \nbravo\n\n```python\nx\n```\n\n$$ x $$\n", ExitOK, nil},
		{"wrong info string", "```{=latex}\nx\n```\n", ExitUser, []docDiag{docErr("main.md", 1, 1, "E-SRC-RAW", "")}},
		{"unclosed", "```{=typst}\nx\n```\n\n```{=typst}\nx\n", ExitUser, []docDiag{docErr("main.md", 5, 1, "E-SRC-RAW", "")}},
	} {
		for name, command := range noRawCommands(bin) {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				dir := newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": tc.src})
				code, _, stderr := run(append(command, "--no-raw", dir), testVersion)
				if code != tc.wantCode {
					t.Errorf("exit code = %d, want %d", code, tc.wantCode)
				}
				wantDocDiags(t, stderr, tc.want)
			})
		}
	}
}

// Acceptance: the flag is in the usage text of its commands (doc 09), and not on another one.
func TestNoRawUsage(t *testing.T) {
	for _, tc := range []struct{ command, want string }{
		{"build", "Usage: pgm build [--typst-path <file>] [--allow-typst-mismatch] [--no-raw] [dir]\n"},
		{"check", "Usage: pgm check [--strict] [--no-raw] [dir]\n"},
	} {
		code, stdout, stderr := run([]string{tc.command, "-h"}, testVersion)
		if code != ExitOK || stdout != tc.want || stderr != "" {
			t.Errorf("pgm %s -h: exit code = %d, stdout = %q, stderr = %q; want %d, %q", tc.command, code, stdout, stderr, ExitOK, tc.want)
		}
	}
	if code, _, _ := run([]string{"fonts", "--no-raw"}, testVersion); code != ExitUsage {
		t.Errorf("pgm fonts --no-raw: exit code = %d, want %d", code, ExitUsage)
	}
}

// Acceptance: a document with both forms of a break and a raw block builds to a PDF, and the
// text before and after each break is on separate lines. A line of an item after a break starts
// at the text of the item.
func TestIntegrationLineBreaksAndRawTypst(t *testing.T) {
	realTypst(t)
	const src = "alfa *bravo*  \ncharlie\\\ndelta\necho\n\n```{=typst}\n#upper[foxtrot] *golf* \\\nhotel // comment\n```\n\n" +
		"india  \n(juliett)\\\n; kilo\n\n- lima\\\n  mike\n\n[november  \noscar]{.idx} papa\n"
	dir := elementProject(t, src, noFooter, nil)
	wantText(t, textLines(t, dir, "document.pdf"), "alfa bravo", "charlie", "delta echo", "FOXTROT golf", "hotel",
		"india", "(juliett)", "; kilo", "● lima", "mike", "november", "oscar papa")
	lines := printed(t, dir, "document.pdf")
	wantPt(t, "start of mike", findText(t, lines, "mike").from(), findText(t, lines, "● lima")[1].from)
}

// Acceptance: a raw block is separate from its neighbours, also with a gap of 0pt, and gets no
// offset: it starts at the left edge of the text area or of its container (doc 08, Emission
// rules). As the first block of an item it stands below the marker.
func TestIntegrationRawTypstPlace(t *testing.T) {
	realTypst(t)
	const step = 20
	const zero = ", spacing: { before_same: 0pt, before_other: 0pt, after_same: 0pt, after_other: 0pt } }\n"
	raw := func(prefix, word string) string {
		return "```{=typst}\n" + prefix + word + "\n" + prefix + "```\n"
	}
	src := "alfa\n\n" + raw("", "bravo") + "\ncharlie\n\n## delta {-}\n\n" + raw("", "echo") + raw("", "foxtrot") + "\ngolf\n\n" +
		"- " + raw("  ", "hotel") + "\n  india\n\n> " + raw("> ", "juliett") + ">\n> kilo\n"
	dir := elementProject(t, src, "layout: { indent_step: 2em, footer: { center: \"\" } }\n", map[string]string{
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left" + zero +
			"  list_item: { based_on: body" + zero + "  quote: { based_on: body" + zero,
	})
	lines := printed(t, dir, "document.pdf")
	wantLines(t, lines, "alfa", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "●", "hotel", "india", "juliett", "kilo")
	for word, x := range map[string]float64{
		"bravo": 0, "charlie": 0, "delta": step, "echo": 0, "foxtrot": 0, "golf": step, "●": step, "hotel": 0, "india": step,
		"juliett": 2 * step, "kilo": 2 * step,
	} {
		wantPt(t, "start of "+word, findText(t, lines, word).from(), pageLeft+x)
	}
}

// Acceptance: a Typst error in a raw block is reported at its own line of the Markdown file,
// and one after the block at the right line too.
func TestIntegrationRawTypstError(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, src string
		line      int
	}{
		{"first line", "alfa\n\n```{=typst}\n#nosuch\n```\n", 4},
		{"second line", "alfa\n\n```{=typst}\nbravo\n#nosuch\n```\n", 5},
		{"after blank lines", "```{=typst}\nalfa\n\n\n  #nosuch\nbravo\n```\n", 5},
		{"list item", "- alfa\n\n  ```{=typst}\n  bravo\n  #nosuch\n  ```\n", 5},
		{"quote", "> alfa\n>\n> ```{=typst}\n> bravo\n>\n> #nosuch\n> ```\n", 6},
		{"div", "::: {.abstract}\n```{=typst}\nalfa\n#nosuch\n```\n:::\n", 4},
		{"math after the block", "```{=typst}\nalfa\n\nbravo\n```\n\n$$ nosuch $$\n", 7},
		{"a name of another block", "```{=typst}\n#let nosuch = 1\n#nosuch\n```\n\n```{=typst}\nalfa\n#nosuch\n```\n", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantOutput(t, build(t, ExitUser, elementProject(t, tc.src, "", nil)), unknownVariable(tc.line))
		})
	}
	t.Run("later content file", func(t *testing.T) {
		t.Parallel()
		dir := elementProject(t, "alfa\n\nbravo\n", "", map[string]string{
			"pgm.yml": "language: en\ncontent: [main.md, b.md]\nfonts: { ignore_system: true }\n", "b.md": "```{=typst}\ncharlie\n#nosuch\n```\n",
		})
		wantOutput(t, build(t, ExitUser, dir), `b\.md:3: error E-TYPST-COMPILE: unknown variable: nosuch\b.*\n`)
	})
}

// Acceptance: the lines are those of Typst, also with line ends that Markdown does not count
// (doc 08, Generated files), for an error in the block and for one after it.
func TestIntegrationRawTypstLineEnds(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name, end   string
		line, after int // of an error in the block and after it
	}{
		{"LF", "\n", 5, 8}, {"CRLF", "\r\n", 5, 8}, {"CR", "\r", 3, 6}, {"U+000B", "\v", 3, 6}, {"U+000C", "\f", 3, 6},
		{"U+0085", "\u0085", 3, 6}, {"U+2028", "\u2028", 3, 6}, {"U+2029", "\u2029", 3, 6},
	} {
		text := func(last string) string { return "alfa" + tc.end + "bravo" + tc.end + last }
		for name, c := range map[string]struct {
			src  string
			line int
		}{
			"in the block":    {"\n```{=typst}\n" + text("#nosuch") + "\ncharlie\n```\n", tc.line},
			"after the block": {"\n```{=typst}\n" + text("charlie") + "\n```\n\n$$ nosuch $$\n", tc.after},
		} {
			t.Run(fmt.Sprintf("%s %s", tc.name, name), func(t *testing.T) {
				t.Parallel()
				wantOutput(t, build(t, ExitUser, elementProject(t, c.src, "", nil)), unknownVariable(c.line))
			})
		}
	}
}

// The text of a raw block reaches build/body.typ as it is, also with CRLF line ends.
func TestBuildRawTypstUnchanged(t *testing.T) {
	const text = "#let x = 1 // *a* \\ \"b\"\r\n\r\n  $x$ &amp;\r\n"
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": "```{=typst}\r\n" + text + "```\r\n",
	})
	build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir)
	if body := readTree(t, filepath.Join(dir, "build"))["body.typ"]; !strings.Contains(body, "#[\n"+text+"]\n") {
		t.Errorf("body.typ does not have the unchanged block:\n%q", body)
	}
}
