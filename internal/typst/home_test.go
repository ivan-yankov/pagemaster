package typst

import (
	"path/filepath"
	"runtime"
	"testing"
)

// <home> is $PGM_HOME, default ~/.pgm when unset or empty (D-42).
func TestHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the user's home directory is not $HOME on Windows")
	}
	user, own := t.TempDir(), t.TempDir()
	tests := []struct {
		name          string
		pgmHome, home string
		want          string
	}{
		{"PGM_HOME", own, user, own},
		{"PGM_HOME without a home directory", own, "", own},
		{"default", "", user, filepath.Join(user, ".pgm")},
		{"unknown", "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PGM_HOME", tc.pgmHome)
			t.Setenv("HOME", tc.home)
			if got := Home(); got != tc.want {
				t.Errorf("Home() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPlatform(t *testing.T) {
	if got, want := Platform(), runtime.GOOS+"/"+runtime.GOARCH; got != want {
		t.Errorf("Platform() = %q, want %q", got, want)
	}
}
