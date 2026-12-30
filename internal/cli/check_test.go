package cli

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// update rewrites the golden files: go test ./internal/cli -update
var update = flag.Bool("update", false, "rewrite golden files in testdata/golden")

// projectFixture returns the directory of a fixture project. The fixtures
// are shared with internal/project so each project exists once.
func projectFixture(name string) string {
	return filepath.Join("..", "project", "testdata", name)
}

// diagLine matches one standard message line (doc 09, "Error format").
var diagLine = regexp.MustCompile(`^([^:\s][^:]*):(\d+):(\d+): (error|warning) ([EW]-[A-Z0-9]+(?:-[A-Z0-9]+)*): (.+)$`)

// diagPos is the stable part of one message: where and which code.
// Col 0 means "any column > 0".
type diagPos struct {
	file string
	line int
	col  int
	code string
}

// parseDiags parses stderr into positions. Every non-empty line must be one
// standard message: a hint or a summary on its own line is not allowed
// (INV-CLI-3: the fix hint is always one line).
func parseDiags(t *testing.T, stderr string) []diagPos {
	t.Helper()
	var out []diagPos
	for _, ln := range strings.Split(strings.TrimRight(stderr, "\n"), "\n") {
		if ln == "" {
			continue
		}
		m := diagLine.FindStringSubmatch(ln)
		if m == nil {
			t.Errorf("line does not follow file:line:col: error CODE: text\n  %q", ln)
			continue
		}
		line, _ := strconv.Atoi(m[2])
		col, _ := strconv.Atoi(m[3])
		out = append(out, diagPos{file: m[1], line: line, col: col, code: m[5]})
	}
	return out
}

// checkCase is one fixture project run through `pgm check`.
type checkCase struct {
	name     string // fixture directory under internal/project/testdata
	wantCode int
	want     []diagPos // in output order; nil for a valid project
}

// checkCases lists every fixture project with its expected result. File
// names are relative to the project directory, as in the doc 09 examples.
func checkCases() []checkCase {
	return []checkCase{
		{name: "article", wantCode: ExitOK},
		{name: "book", wantCode: ExitOK},
		{name: "no-bibliography", wantCode: ExitOK},
		{name: "local-template", wantCode: ExitOK},
		{name: "missing-content", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 4, code: "E-PRJ-MISSING-FILE"},
		}},
		{name: "missing-content-flow", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 3, code: "E-PRJ-MISSING-FILE"},
		}},
		{name: "missing-two", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 5, code: "E-PRJ-MISSING-FILE"},
			{file: "pgm.yml", line: 5, code: "E-PRJ-MISSING-FILE"},
		}},
		{name: "missing-bibliography", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 5, code: "E-PRJ-MISSING-FILE"},
		}},
		{name: "unknown-template", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 3, code: "E-CFG-VALUE"},
		}},
		{name: "pgm-unknown-key", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 1, col: 1, code: "E-CFG-UNKNOWN-KEY"},
		}},
		{name: "bad-styles", wantCode: ExitUser, want: []diagPos{
			{file: "styles.yml", line: 3, col: 28, code: "E-CFG-NEGATIVE"},
			{file: "styles.yml", line: 5, col: 19, code: "E-CFG-UNIT"},
		}},
		{name: "multi-errors", wantCode: ExitUser, want: []diagPos{
			{file: "layout.yml", line: 2, col: 3, code: "E-CFG-UNKNOWN-KEY"},
			{file: "pgm.yml", line: 4, code: "E-PRJ-MISSING-FILE"},
			{file: "styles.yml", line: 3, col: 15, code: "E-CFG-UNIT"},
		}},
		{name: "bg-errors", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 4, code: "E-PRJ-MISSING-FILE"},
			{file: "styles.yml", line: 3, col: 19, code: "E-CFG-UNIT"},
		}},
		{name: "numbering-errors", wantCode: ExitUser, want: []diagPos{
			{file: "layout.yml", line: 10, col: 9, code: "E-CFG-VALUE"},
			{file: "layout.yml", line: 11, col: 24, code: "E-CFG-PATTERN"},
			{file: "layout.yml", line: 12, col: 23, code: "E-CFG-VALUE"},
		}},
		// Task 054 (D-58). The files in build/ do not exist, which gives no second error.
		{name: "output-and-build-paths", wantCode: ExitUser, want: []diagPos{
			{file: "pgm.yml", line: 1, col: 1, code: "E-CFG-VALUE"},
			{file: "pgm.yml", line: 3, col: 1, code: "E-PRJ-BUILD-PATH"},
			{file: "pgm.yml", line: 4, col: 1, code: "E-PRJ-BUILD-PATH"},
			{file: "pgm.yml", line: 4, col: 1, code: "E-PRJ-MISSING-FILE"},
			{file: "pgm.yml", line: 4, col: 1, code: "E-PRJ-BUILD-PATH"},
			{file: "pgm.yml", line: 5, col: 1, code: "E-PRJ-BUILD-PATH"},
		}},
	}
}

// TestCheckExitCodes covers the acceptance item "Fixture projects: valid
// (exit 0), config errors (exit 1), wrong usage (exit 2)".
func TestCheckExitCodes(t *testing.T) {
	type tc struct {
		name     string
		args     []string
		wantCode int
	}
	var tests []tc
	for _, c := range checkCases() {
		tests = append(tests, tc{name: c.name, args: []string{"check", projectFixture(c.name)}, wantCode: c.wantCode})
	}
	tests = append(tests,
		tc{name: "no pgm.yml", args: []string{"check", projectFixture("no-config")}, wantCode: ExitUser},
		tc{name: "too many arguments", args: []string{"check", projectFixture("article"), projectFixture("book")}, wantCode: ExitUsage},
		tc{name: "unknown flag", args: []string{"check", "--no-such-flag", projectFixture("article")}, wantCode: ExitUsage},
	)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := run(tc.args, testVersion)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tc.wantCode, stdout, stderr)
			}
			switch tc.wantCode {
			case ExitOK:
				if stderr != "" {
					t.Errorf("valid project: stderr must be empty, got:\n%s", stderr)
				}
			case ExitUser:
				if stderr == "" {
					t.Error("errors must be reported on stderr, got nothing")
				}
			case ExitUsage:
				if !strings.Contains(stderr, "Usage") {
					t.Errorf("usage error must print usage on stderr, got:\n%s", stderr)
				}
				if stdout != "" {
					t.Errorf("usage error: stdout must be empty, got:\n%s", stdout)
				}
			}
		})
	}
}

// TestCheckNoConfig: a directory without pgm.yml reports E-PRJ-NO-CONFIG on
// pgm.yml. The file has no position, so only the code is checked here.
func TestCheckNoConfig(t *testing.T) {
	code, _, stderr := run([]string{"check", projectFixture("no-config")}, testVersion)
	if code != ExitUser {
		t.Errorf("exit code = %d, want %d", code, ExitUser)
	}
	if !strings.HasPrefix(stderr, "pgm.yml") || !strings.Contains(stderr, " error E-PRJ-NO-CONFIG: ") {
		t.Errorf("stderr = %q, want a pgm.yml error with code E-PRJ-NO-CONFIG", stderr)
	}
	if strings.Count(strings.TrimRight(stderr, "\n"), "\n") != 0 {
		t.Errorf("want exactly one message line, got:\n%s", stderr)
	}
}

// TestCheckMessages covers the acceptance item "Messages follow
// `file:line:col: error CODE: text` and are deterministic in content and
// order": positions and codes are asserted exactly, the full text against
// a golden file, and the output is repeated byte for byte.
func TestCheckMessages(t *testing.T) {
	for _, c := range checkCases() {
		if c.wantCode == ExitOK {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			_, _, stderr := run([]string{"check", projectFixture(c.name)}, testVersion)
			got := parseDiags(t, stderr)
			if len(got) != len(c.want) {
				t.Fatalf("got %d messages, want %d:\n%s", len(got), len(c.want), stderr)
			}
			for i, w := range c.want {
				g := got[i]
				if g.file != w.file || g.line != w.line || g.code != w.code || (w.col > 0 && g.col != w.col) || g.col <= 0 {
					t.Errorf("message %d = %s:%d:%d %s, want %s:%d:%d %s (col 0 = any)",
						i, g.file, g.line, g.col, g.code, w.file, w.line, w.col, w.code)
				}
			}
			for i := 0; i < 5; i++ {
				_, _, again := run([]string{"check", projectFixture(c.name)}, testVersion)
				if again != stderr {
					t.Fatalf("run %d differs\nfirst:\n%s\nnow:\n%s", i+2, stderr, again)
				}
			}
			compareGolden(t, "check-"+c.name+".txt", stderr)
		})
	}
}

// TestCheckMissingContentLine covers the acceptance item "Missing content
// file is reported with the line of `content:` in pgm.yml". In the block
// list fixtures the missing entry is on a later line than `content:`.
func TestCheckMissingContentLine(t *testing.T) {
	tests := []struct {
		name        string
		contentLine int
		missing     []string // in content order
	}{
		{name: "missing-content", contentLine: 4, missing: []string{"chapters/02.md"}},
		{name: "missing-content-flow", contentLine: 3, missing: []string{"chapters/missing.md"}},
		{name: "missing-two", contentLine: 5, missing: []string{"z-missing.md", "a-missing.md"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, stderr := run([]string{"check", projectFixture(tc.name)}, testVersion)
			lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
			if len(lines) != len(tc.missing) {
				t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(tc.missing), stderr)
			}
			prefix := "pgm.yml:" + strconv.Itoa(tc.contentLine) + ":"
			for i, m := range tc.missing {
				if !strings.HasPrefix(lines[i], prefix) {
					t.Errorf("line %d = %q, want prefix %q (line of content:)", i, lines[i], prefix)
				}
				if !strings.Contains(lines[i], " error E-PRJ-MISSING-FILE: ") {
					t.Errorf("line %d = %q, want code E-PRJ-MISSING-FILE", i, lines[i])
				}
				if !strings.Contains(lines[i], m) {
					t.Errorf("line %d = %q, want it to name %q", i, lines[i], m)
				}
			}
		})
	}
}

// TestCheckDefaultDir: without [dir], check uses the current directory.
func TestCheckDefaultDir(t *testing.T) {
	tests := []struct {
		name     string
		wantCode int
		prefix   string
	}{
		{name: "article", wantCode: ExitOK},
		{name: "missing-content", wantCode: ExitUser, prefix: "pgm.yml:4:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			chdir(t, projectFixture(tc.name))
			code, _, stderr := run([]string{"check"}, testVersion)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, tc.wantCode, stderr)
			}
			if !strings.HasPrefix(stderr, tc.prefix) {
				t.Errorf("stderr = %q, want prefix %q", stderr, tc.prefix)
			}
		})
	}
}

// TestINV_CLI_1: `check` never invokes Typst (doc 09, INV-CLI-1). A fake
// typst on PATH records every call; check must not call it, and it must not
// need Typst at all (no exit 3 when PATH has no typst).
func TestINV_CLI_1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake typst is a POSIX shell script; INV-CLI-1 is covered on Linux and macOS")
	}
	tests := []struct {
		name     string
		fixture  string
		wantCode int
		flags    []string
	}{
		{"valid article", "article", ExitOK, nil},
		{"valid book", "book", ExitOK, nil},
		{"config errors", "multi-errors", ExitUser, nil},
		{"missing content", "missing-content", ExitUser, nil},
		{"output name and files in build/", "output-and-build-paths", ExitUser, nil},
		{"raw Typst", "raw-typst", ExitOK, nil},
		{"raw Typst with --no-raw", "raw-typst", ExitUser, []string{"--no-raw"}},
		{"no raw Typst with --no-raw", "article", ExitOK, []string{"--no-raw"}},
	}
	for _, tc := range tests {
		for _, withFake := range []bool{true, false} {
			name := tc.name + "/no typst on PATH"
			if withFake {
				name = tc.name + "/fake typst on PATH"
			}
			t.Run(name, func(t *testing.T) {
				bin := t.TempDir()
				marker := filepath.Join(t.TempDir(), "typst-called")
				if withFake {
					script := "#!/bin/sh\necho \"$@\" >> '" + marker + "'\nexit 0\n"
					if err := os.WriteFile(filepath.Join(bin, "typst"), []byte(script), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("PATH", bin)
				code, _, stderr := run(append(append([]string{"check"}, tc.flags...), projectFixture(tc.fixture)), testVersion)
				if code != tc.wantCode {
					t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, tc.wantCode, stderr)
				}
				if _, err := os.Stat(marker); err == nil {
					args, _ := os.ReadFile(marker)
					t.Errorf("check invoked typst with: %s", args)
				}
			})
		}
	}
}

// TestINV_CLI_3: messages are English and the fix hint is always one line
// (doc 09, INV-CLI-3), also for a project whose language is bg. Every
// output line is a complete standard message. The help is English too.
func TestINV_CLI_3(t *testing.T) {
	for _, c := range checkCases() {
		if c.wantCode == ExitOK {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			_, _, stderr := run([]string{"check", projectFixture(c.name)}, testVersion)
			if stderr == "" {
				t.Fatal("expected messages on stderr")
			}
			// parseDiags fails on any line that is not a whole message, so a
			// hint on a second line is caught.
			parseDiags(t, stderr)
			for _, r := range stderr {
				if r > unicode.MaxASCII {
					t.Errorf("message text is not plain English ASCII: found %q in\n%s", r, stderr)
					break
				}
			}
		})
	}
	helps := [][]string{{"help"}}
	for _, c := range tableCommands(t) {
		helps = append(helps, append([]string{"help"}, c.words()...))
	}
	for _, args := range helps {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout := helpOutput(t, args...)
			if i := strings.IndexFunc(stdout, func(r rune) bool { return r > unicode.MaxASCII }); i >= 0 {
				t.Errorf("the help is not plain English ASCII: found %.8q in\n%s", stdout[i:], stdout)
			}
		})
	}
}

// chdir changes the working directory for the rest of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})
}

// compareGolden compares got with testdata/golden/<name>, or rewrites the
// file when -update is set.
func compareGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing: %v (review the output, then run go test ./internal/cli -run TestCheckMessages -update)", err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}
