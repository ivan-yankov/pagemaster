package typst

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The search order is --typst-path, $PGM_HOME/bin/typst, PATH (doc 08).
func TestLocateOrder(t *testing.T) {
	explicit := fakeTypst{}.install(t)
	onPath := fakeTypst{}.install(t)
	home := t.TempDir()
	inHome := filepath.Join(home, "bin", "typst")
	writeFile(t, inHome, fakeScript, 0o755)
	t.Setenv("PATH", filepath.Dir(onPath))

	tests := []struct {
		name     string
		explicit *string
		home     string
		want     string
	}{
		{name: "typst-path wins", explicit: &explicit, home: home, want: explicit},
		{name: "PGM_HOME before PATH", home: home, want: inHome},
		{name: "PATH when PGM_HOME is not set", want: onPath},
		{name: "PATH when PGM_HOME has no typst", home: t.TempDir(), want: onPath},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Locate(tc.explicit, tc.home)
			if err != nil {
				t.Fatalf("Locate: %v", err)
			}
			if got != tc.want {
				t.Errorf("Locate = %q, want %q", got, tc.want)
			}
		})
	}
}

// Typst runs in the project directory, so a path relative to the caller must
// be made absolute before that.
func TestLocateRelativePathIsMadeAbsolute(t *testing.T) {
	bin := fakeTypst{}.install(t)
	chdir(t, filepath.Dir(bin))
	explicit := "./typst"
	got, err := Locate(&explicit, "")
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("Locate = %q, want an absolute path", got)
	}
	gotInfo, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	wantInfo, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(gotInfo, wantInfo) {
		t.Errorf("Locate = %q, want the file %q", got, bin)
	}
}

// Missing Typst is an environment error with an install hint. The CLI maps
// *EnvError to exit code 3 (doc 09).
func TestLocateMissing(t *testing.T) {
	onPath := filepath.Dir(fakeTypst{}.install(t))
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "bin", "typst"), fakeScript, 0o755)
	notThere, directory, empty := filepath.Join(t.TempDir(), "typst"), t.TempDir(), ""
	tests := []struct {
		name     string
		explicit *string
		home     string
		path     string
	}{
		{name: "nowhere", home: t.TempDir(), path: t.TempDir()},
		{name: "nowhere, PGM_HOME not set", path: t.TempDir()},
		// The user named a binary: using another one silently would be wrong.
		{name: "typst-path does not exist, PATH has one", explicit: &notThere, path: onPath},
		{name: "typst-path is a directory, PATH has one", explicit: &directory, path: onPath},
		{name: "typst-path is empty, PATH has one", explicit: &empty, path: onPath},
		{name: "typst-path is empty, PGM_HOME has one", explicit: &empty, home: home, path: t.TempDir()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH", tc.path)
			got, err := Locate(tc.explicit, tc.home)
			wantEnvError(t, err, CodeMissing)
			if got != "" {
				t.Errorf("Locate = %q with an error, want \"\"", got)
			}
		})
	}
}

// The message says what is wrong with an empty path, instead of naming the
// working directory.
func TestLocateEmptyPathMessage(t *testing.T) {
	empty := ""
	_, err := Locate(&empty, "")
	wantEnvError(t, err, CodeMissing)
	if want := "--typst-path: the path is empty"; !strings.Contains(err.Error(), want) {
		t.Errorf("error = %q, want it to contain %q", err, want)
	}
}
