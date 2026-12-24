package typst

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fontFlags returns the font flags in args, in their order.
func fontFlags(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--font-path" && i+1 < len(args):
			out = append(out, args[i], args[i+1])
			i++
		case strings.Contains(args[i], "font") && strings.HasPrefix(args[i], "--"):
			out = append(out, args[i])
		}
	}
	return out
}

// The list must match what the build sees: the same font flags, the project as
// working directory and no TYPST_* variables (doc 08, "Running Typst").
func TestListFontsRunsLikeTheBuild(t *testing.T) {
	tests := []struct {
		name         string
		paths        []string
		ignoreSystem bool
		want         []string
	}{
		{name: "no flags"},
		{name: "one path", paths: []string{"fonts"}, want: []string{"--font-path", "fonts"}},
		{name: "all flags", paths: []string{"b", "/opt/my fonts"}, ignoreSystem: true,
			want: []string{"--font-path", "b", "--font-path", "/opt/my fonts", "--ignore-system-fonts"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst{fonts: "Some Font\n", stderr: "a note\n"}.install(t)
			root := newProject(t)
			for _, name := range []string{"TYPST_FONT_PATHS", "TYPST_IGNORE_SYSTEM_FONTS", "TYPST_IGNORE_EMBEDDED_FONTS"} {
				t.Setenv(name, "true")
			}
			chdir(t, filepath.Dir(root))

			// A relative root, as in `pgm fonts project`.
			listing, err := ListFonts(bin, filepath.Base(root), tc.paths, tc.ignoreSystem)
			if err != nil {
				t.Fatalf("ListFonts: %v", err)
			}
			if listing != "Some Font\n" {
				t.Errorf("listing = %q, want only the standard output of Typst", listing)
			}
			args := strings.Split(recorded(t, bin, "args"), "\n")
			if !slices.Contains(args, "--variants") || !slices.Contains(args, "fonts") {
				t.Errorf("arguments = %q, want `fonts --variants`", args)
			}
			if got := fontFlags(args); !slices.Equal(got, tc.want) {
				t.Errorf("font flags = %q, want %q", got, tc.want)
			}
			if got := recorded(t, bin, "cwd"); got != root {
				t.Errorf("working directory = %q, want %q", got, root)
			}
			for _, kv := range strings.Split(recorded(t, bin, "env"), "\n") {
				if strings.HasPrefix(kv, "TYPST_") {
					t.Errorf("Typst sees %s from the caller's environment", kv)
				}
			}

			opts := CompileOptions{Root: root, FontPaths: tc.paths, IgnoreSystemFonts: tc.ignoreSystem,
				Input: "build/main.typ", Output: "build/doc.pdf"}
			if _, err := Compile(bin, opts); err != nil {
				t.Fatalf("Compile: %v", err)
			}
			if got := fontFlags(strings.Split(recorded(t, bin, "args"), "\n")); !slices.Equal(got, tc.want) {
				t.Errorf("font flags of the build = %q, want %q", got, tc.want)
			}
		})
	}
}

// A failed run is a *CompileError, like a failed build, and not an
// environment error: the exit code of pgm is 1 (doc 09).
func TestListFontsFailure(t *testing.T) {
	bin := fakeTypst{exit: "2", stderr: "error: some problem\n"}.install(t)
	_, err := ListFonts(bin, newProject(t), nil, false)
	var failed *CompileError
	if !errors.As(err, &failed) {
		t.Fatalf("error = %v (%T), want *CompileError", err, err)
	}
	if failed.ExitCode != 2 || failed.Stderr != "error: some problem\n" {
		t.Errorf("ExitCode = %d, Stderr = %q", failed.ExitCode, failed.Stderr)
	}
}
