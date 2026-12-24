package cli

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// The steps and all failures of the installation are tested in
// internal/typst. These tests cover the command: output, exit codes, usage.

// setupServer serves a release whose Typst prints the given version. The
// release is for linux/amd64 on every platform.
func setupServer(t *testing.T, version string) (release typst.Release, requests *atomic.Int32) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake typst is a POSIX shell script; skipped on Windows")
	}
	script := "#!/bin/sh\necho 'typst " + version + " (abcdef12)'\n"
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	if err := w.WriteHeader(&tar.Header{Name: "typst-test-target/typst", Mode: 0o755, Size: int64(len(script))}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(script)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	requests = new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(data)
	return typst.Release{
		BaseURL:  srv.URL,
		Platform: "linux/amd64",
		Assets:   map[string]typst.Asset{"linux/amd64": {Target: "test-target", SHA256: hex.EncodeToString(sum[:])}},
	}, requests
}

// runRelease is run with another release than the official one.
func runRelease(release typst.Release, args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = dispatch(env{stdout: &out, stderr: &errb, version: testVersion, release: release}, args)
	return code, out.String(), errb.String()
}

func TestSetupTypst(t *testing.T) {
	release, requests := setupServer(t, typst.PinnedTypstVersion)
	home := t.TempDir()
	t.Setenv("PGM_HOME", home)
	target := filepath.Join(home, "bin", "typst")

	for _, want := range []string{
		"Typst " + typst.PinnedTypstVersion + " installed: " + target + "\n",
		"Typst " + typst.PinnedTypstVersion + " is already installed: " + target + "\n",
	} {
		code, stdout, stderr := runRelease(release, "setup", "typst")
		if code != ExitOK || stderr != "" {
			t.Fatalf("exit code = %d, want %d without messages\nstderr:\n%s", code, ExitOK, stderr)
		}
		if stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
		if n := requests.Load(); n != 1 {
			t.Errorf("%d requests, want 1 in both runs together", n)
		}
	}
}

// Every failure has exit code 3 and one message with the prefix pgm.
func TestSetupTypstErrors(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		change        func(t *testing.T, r *typst.Release)
		want          string // regular expression for the whole output
	}{
		{"platform", typst.PinnedTypstVersion, func(_ *testing.T, r *typst.Release) { r.Platform = "windows/amd64" },
			`pgm: error E-SETUP-PLATFORM: .+ \(hint: .+\)\n`},
		{"download", typst.PinnedTypstVersion, func(_ *testing.T, r *typst.Release) { r.BaseURL = "http://127.0.0.1:1" },
			`pgm: error E-SETUP-DOWNLOAD: .+ \(hint: .+\)\n`},
		{"checksum", typst.PinnedTypstVersion, func(_ *testing.T, r *typst.Release) {
			a := r.Assets[r.Platform]
			a.SHA256 = strings.Repeat("0", 64)
			r.Assets[r.Platform] = a
		}, `pgm: error E-SETUP-CHECKSUM: .*0{64}.* \(hint: .+\)\n`},
		{"version of the new binary", otherVersion, nil,
			`pgm: error E-SETUP-INSTALL: .+ \(hint: .+\)\n`},
		{"no home directory", typst.PinnedTypstVersion, func(t *testing.T, _ *typst.Release) {
			t.Setenv("PGM_HOME", "")
			t.Setenv("HOME", "")
		}, `pgm: error E-SETUP-INSTALL: .+ \(hint: .*PGM_HOME.*\)\n`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			release, _ := setupServer(t, tc.version)
			home := t.TempDir()
			t.Setenv("PGM_HOME", home)
			if tc.change != nil {
				tc.change(t, &release)
			}
			code, stdout, stderr := runRelease(release, "setup", "typst")
			if code != ExitEnv || stdout != "" {
				t.Errorf("exit code = %d, stdout = %q; want %d and nothing", code, stdout, ExitEnv)
			}
			wantOutput(t, stderr, tc.want)
			if _, err := os.Lstat(filepath.Join(home, "bin", "typst")); !os.IsNotExist(err) {
				t.Errorf("a binary was installed (%v)", err)
			}
		})
	}
}

// The command takes exactly one argument and no flags (doc 09).
func TestSetupUsage(t *testing.T) {
	release, requests := setupServer(t, typst.PinnedTypstVersion)
	t.Setenv("PGM_HOME", t.TempDir())
	for _, args := range [][]string{
		{"setup"},
		{"setup", "fonts"},
		{"setup", ""},
		{"setup", "typst", "extra"},
		{"setup", "--verbose", "typst"},
		{"setup", "typst", "--strict"},
		{"setup", "typst", "--typst-path", "x"},
	} {
		code, stdout, stderr := runRelease(release, args...)
		if code != ExitUsage || stdout != "" || !strings.HasPrefix(stderr, "pgm: setup: ") || !strings.Contains(stderr, "Usage") {
			t.Errorf("%q: exit code = %d, want %d with the usage text\nstderr:\n%s", args, code, ExitUsage, stderr)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
}

// Run uses the official release for this platform. With the pinned version in
// place it must not be downloaded, so this test needs no network.
func TestSetupTypstOfficialRelease(t *testing.T) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64":
	default:
		t.Skip("no pinned Typst for this platform")
	}
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	home := t.TempDir()
	if err := os.Symlink(filepath.Dir(bin), filepath.Join(home, "bin")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGM_HOME", home)
	code, stdout, stderr := run([]string{"setup", "typst"}, testVersion)
	want := "Typst " + typst.PinnedTypstVersion + " is already installed: " + filepath.Join(home, "bin", "typst") + "\n"
	if code != ExitOK || stdout != want {
		t.Errorf("exit code = %d, stdout = %q; want %d, %q\nstderr:\n%s", code, stdout, ExitOK, want, stderr)
	}
}
