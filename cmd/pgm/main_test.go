package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The version comes from the build: "dev" without ldflags, and the injected
// value with the ldflags of the Makefile and scripts/release.sh (doc 12).
func TestVersionOfTheBuild(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		want  string
	}{
		{"plain build", nil, "pgm dev"},
		{"ldflags", []string{"-ldflags", "-X main.version=9.8.7-test"}, "pgm 9.8.7-test"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			bin := filepath.Join(t.TempDir(), "pgm.exe") // Windows needs the suffix
			args := append(append([]string{"build"}, tc.flags...), "-o", bin, ".")
			if out, err := exec.Command("go", args...).CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			out, err := exec.Command(bin, "--version").CombinedOutput()
			if err != nil {
				t.Fatalf("pgm --version: %v\n%s", err, out)
			}
			if line, _, _ := strings.Cut(string(out), "\n"); line != tc.want {
				t.Errorf("first line = %q, want %q", line, tc.want)
			}
		})
	}
}
