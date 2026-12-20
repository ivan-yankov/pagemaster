package typst

import (
	"regexp"
	"testing"
)

// The pinned version is decided by the Typst environment spike (backlog 001, S0.1).
func TestPinnedTypstVersion(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "pinned version from task 001", got: PinnedTypstVersion, want: "0.15.1"},
	}
	semver := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("PinnedTypstVersion = %q, want %q", tc.got, tc.want)
			}
			// No "v" prefix: it is compared with the second field of `typst --version`.
			if !semver.MatchString(tc.got) {
				t.Errorf("PinnedTypstVersion = %q, want plain MAJOR.MINOR.PATCH", tc.got)
			}
		})
	}
}
