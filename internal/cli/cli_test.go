package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// testVersion is a tool version that cannot be confused with the Typst version.
const testVersion = "9.8.7-test"

// run calls the dispatcher with fresh buffers and returns everything it produced.
func run(args []string, version string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = Run(args, &out, &errb, version)
	return code, out.String(), errb.String()
}

// Exit codes are fixed by doc 09.
func TestExitCodes(t *testing.T) {
	tests := []struct {
		name string
		got  int
		want int
	}{
		{"ExitOK", ExitOK, 0},
		{"ExitUser", ExitUser, 1},
		{"ExitUsage", ExitUsage, 2},
		{"ExitEnv", ExitEnv, 3},
		{"ExitInternal", ExitInternal, 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("%s = %d, want %d", tc.name, tc.got, tc.want)
			}
		})
	}
}

// TestDispatch covers the acceptance items "pgm version prints tool version
// and pinned Typst version", "unknown command prints usage and exits with
// code 2; no command prints usage" and "dispatcher has table-driven tests".
func TestDispatch(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		// Substrings that must appear in stdout / stderr.
		stdoutHas []string
		stderrHas []string
		// Whether the stream must be empty.
		stdoutEmpty bool
		stderrEmpty bool
	}{
		{
			name:        "version prints tool and pinned Typst version",
			args:        []string{"version"},
			wantCode:    ExitOK,
			stdoutHas:   []string{testVersion, typst.PinnedTypstVersion},
			stderrEmpty: true,
		},
		{
			name:        "no command prints usage and is a usage error",
			args:        []string{},
			wantCode:    ExitUsage,
			stderrHas:   []string{"Usage", "version"},
			stdoutEmpty: true,
		},
		{
			name:        "nil args behave like no command",
			args:        nil,
			wantCode:    ExitUsage,
			stderrHas:   []string{"Usage", "version"},
			stdoutEmpty: true,
		},
		{
			name:        "unknown command prints usage and names the command",
			args:        []string{"frobnicate"},
			wantCode:    ExitUsage,
			stderrHas:   []string{"frobnicate", "Usage", "version"},
			stdoutEmpty: true,
		},
		{
			name:        "unknown flag before command is a usage error",
			args:        []string{"--no-such-flag"},
			wantCode:    ExitUsage,
			stderrHas:   []string{"Usage"},
			stdoutEmpty: true,
		},
		{
			name:        "version rejects extra arguments",
			args:        []string{"version", "extra"},
			wantCode:    ExitUsage,
			stderrHas:   []string{"Usage"},
			stdoutEmpty: true,
		},
		{
			name:        "--version rejects extra arguments",
			args:        []string{"--version", "extra"},
			wantCode:    ExitUsage,
			stderrHas:   []string{"extra", "Usage"},
			stdoutEmpty: true,
		},
		{
			name:        "help prints usage to stdout and succeeds",
			args:        []string{"help"},
			wantCode:    ExitOK,
			stdoutHas:   []string{"Usage", "version"},
			stderrEmpty: true,
		},
		{
			name:        "-h prints usage to stdout and succeeds",
			args:        []string{"-h"},
			wantCode:    ExitOK,
			stdoutHas:   []string{"Usage", "version"},
			stderrEmpty: true,
		},
		{
			name:        "--help prints usage to stdout and succeeds",
			args:        []string{"--help"},
			wantCode:    ExitOK,
			stdoutHas:   []string{"Usage", "version"},
			stderrEmpty: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := run(tc.args, testVersion)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tc.wantCode, stdout, stderr)
			}
			for _, s := range tc.stdoutHas {
				if !strings.Contains(stdout, s) {
					t.Errorf("stdout does not contain %q\nstdout:\n%s", s, stdout)
				}
			}
			for _, s := range tc.stderrHas {
				if !strings.Contains(stderr, s) {
					t.Errorf("stderr does not contain %q\nstderr:\n%s", s, stderr)
				}
			}
			if tc.stdoutEmpty && stdout != "" {
				t.Errorf("stdout must be empty, got:\n%s", stdout)
			}
			if tc.stderrEmpty && stderr != "" {
				t.Errorf("stderr must be empty, got:\n%s", stderr)
			}
		})
	}
}

// The tool version is passed in, not read from global state (doc 13). `pgm
// --version` prints the same as `pgm version` (doc 09).
func TestVersionUsesInjectedToolVersion(t *testing.T) {
	tests := []string{"0.0.1", "dev", "1.2.3-rc.1+abc"}
	for _, v := range tests {
		for _, arg := range []string{"version", "--version"} {
			t.Run(arg+" "+v, func(t *testing.T) {
				code, stdout, stderr := run([]string{arg}, v)
				if code != ExitOK || stderr != "" {
					t.Fatalf("exit code = %d, want %d; stderr:\n%s", code, ExitOK, stderr)
				}
				want := "pgm " + v + "\ntypst " + typst.PinnedTypstVersion + " (pinned)\n"
				if stdout != want {
					t.Errorf("stdout = %q, want %q", stdout, want)
				}
			})
		}
	}
}

// TestINV_CLI_2: output is deterministic; the same inputs give the same
// messages in the same order (doc 09, INV-CLI-2).
func TestINV_CLI_2(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"version", []string{"version"}},
		{"no command", []string{}},
		{"unknown command", []string{"frobnicate"}},
		{"unknown flag", []string{"--no-such-flag"}},
		{"help", []string{"help"}},
		{"-h", []string{"-h"}},
		// pgm check (task 010): same project, same messages in the same order.
		{"check valid", []string{"check", projectFixture("book")}},
		{"check missing two", []string{"check", projectFixture("missing-two")}},
		{"check multi errors", []string{"check", projectFixture("multi-errors")}},
		{"check bad styles", []string{"check", projectFixture("bad-styles")}},
		{"check output name and files in build/", []string{"check", projectFixture("output-and-build-paths")}},
		{"build output name and files in build/", []string{"build", projectFixture("output-and-build-paths")}},
		{"check raw Typst with --no-raw", []string{"check", "--no-raw", projectFixture("raw-typst")}},
		{"build raw Typst with --no-raw", []string{"build", "--no-raw", projectFixture("raw-typst")}},
		{"check no config", []string{"check", projectFixture("no-config")}},
		{"check usage", []string{"check", "a", "b"}},
		{"help of an unknown command", []string{"help", "nosuch"}},
	}
	for _, c := range tableCommands(t) {
		tests = append(tests, struct {
			name string
			args []string
		}{"help " + c.doc.name, append([]string{"help"}, c.words()...)})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code1, out1, err1 := run(tc.args, testVersion)
			for i := 0; i < 5; i++ {
				code2, out2, err2 := run(tc.args, testVersion)
				if code1 != code2 {
					t.Fatalf("run %d: exit code %d != first run %d", i+2, code2, code1)
				}
				if out1 != out2 {
					t.Fatalf("run %d: stdout differs\nfirst:\n%s\nnow:\n%s", i+2, out1, out2)
				}
				if err1 != err2 {
					t.Fatalf("run %d: stderr differs\nfirst:\n%s\nnow:\n%s", i+2, err1, err2)
				}
			}
		})
	}
}
