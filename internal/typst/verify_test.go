package typst

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// The second field of `typst --version` must equal the pinned version. A
// mismatch is an environment error (exit code 3 in the CLI, doc 09), or a
// warning with --allow-typst-mismatch (doc 08).
func TestVerifyVersion(t *testing.T) {
	tests := []struct {
		name   string
		output string
		found  string // mismatching version the message must name; empty = match
	}{
		{name: "pinned", output: "typst " + PinnedTypstVersion + " (9dfd3a08)\n"},
		{name: "pinned without commit", output: "typst " + PinnedTypstVersion + "\n"},
		{name: "older", output: "typst 0.14.2 (abcdef12)\n", found: "0.14.2"},
		{name: "newer", output: "typst 0.16.0 (abcdef12)\n", found: "0.16.0"},
		{name: "pinned version is only a prefix", output: "typst " + PinnedTypstVersion + "0 (abcdef12)\n", found: PinnedTypstVersion + "0"},
	}
	for _, tc := range tests {
		t.Run(tc.name+"/strict", func(t *testing.T) {
			warning, err := Verify(fakeTypst{version: tc.output}.install(t), false)
			if warning != nil {
				t.Errorf("warning = %v, want none", warning)
			}
			if tc.found == "" {
				if err != nil {
					t.Errorf("Verify: %v", err)
				}
				return
			}
			checkNamesVersions(t, wantEnvError(t, err, CodeVersion), tc.found)
		})
		t.Run(tc.name+"/allow mismatch", func(t *testing.T) {
			warning, err := Verify(fakeTypst{version: tc.output}.install(t), true)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if tc.found == "" {
				if warning != nil {
					t.Errorf("warning = %v, want none", warning)
				}
				return
			}
			if warning == nil {
				t.Fatal("no warning about the version mismatch")
			}
			checkEnvError(t, warning, "W-TYPST-VERSION")
			checkNamesVersions(t, warning, tc.found)
		})
	}
}

func checkNamesVersions(t *testing.T, e *EnvError, found string) {
	t.Helper()
	for _, v := range []string{found, PinnedTypstVersion} {
		if !strings.Contains(e.Message, v) {
			t.Errorf("Message = %q, want it to name version %s", e.Message, v)
		}
	}
}

// A binary whose version cannot be read is always an error, also when a
// mismatch is allowed (doc 08).
func TestVerifyUnusableBinary(t *testing.T) {
	tests := []struct {
		name string
		bin  func(t *testing.T) string
	}{
		{name: "no version output", bin: fakeTypst{}.install},
		{name: "one word", bin: fakeTypst{version: "typst\n"}.install},
		{name: "version command fails", bin: fakeTypst{version: "typst " + PinnedTypstVersion + "\n", versionExit: "1"}.install},
		{name: "cannot be started", bin: func(t *testing.T) string { return filepath.Join(t.TempDir(), "typst") }},
	}
	for _, tc := range tests {
		for _, allowMismatch := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/allow mismatch %t", tc.name, allowMismatch), func(t *testing.T) {
				warning, err := Verify(tc.bin(t), allowMismatch)
				if warning != nil {
					t.Errorf("warning = %v, want none", warning)
				}
				wantEnvError(t, err, CodeVersion)
			})
		}
	}
}
