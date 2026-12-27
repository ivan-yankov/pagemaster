package typst

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	setupTarget = "x86_64-unknown-linux-musl"
	setupAsset  = "typst-" + setupTarget + ".tar.xz"
)

// versionScript is a Typst that only prints its version. It needs nothing from
// PATH.
func versionScript(version string) string {
	return "#!/bin/sh\necho 'typst " + version + " (abcdef12)'\n"
}

// archive returns an uncompressed tar file laid out like a Typst release. tar
// detects the compression itself, so the .xz name does not matter.
func archive(t *testing.T, binary string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for _, f := range []struct{ name, data string }{
		{"README.md", "readme"}, {"typst", binary}, {"LICENSE", "licence"},
	} {
		h := &tar.Header{Name: "typst-" + setupTarget + "/" + f.name, Mode: 0o644, Size: int64(len(f.data))}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// releaseServer is a local stand-in for the download server.
type releaseServer struct {
	release Release

	mu       sync.Mutex
	requests []string
}

// serveRelease starts a server that answers every request with handler and
// returns a release for linux/amd64 whose checksum is that of data.
func serveRelease(t *testing.T, data []byte, handler http.HandlerFunc) *releaseServer {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake typst is a POSIX shell script; skipped on Windows")
	}
	s := &releaseServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Method+" "+r.URL.Path)
		s.mu.Unlock()
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	s.release = Release{
		BaseURL:  srv.URL + "/dl",
		Platform: "linux/amd64",
		Assets:   map[string]Asset{"linux/amd64": {Target: setupTarget, SHA256: checksum(data)}},
	}
	return s
}

func (s *releaseServer) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

func checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func send(data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(data) }
}

// tempDir points the system's temporary directory to an empty one, which must
// be empty again at the end of the test.
func tempDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Cleanup(func() { checkEntries(t, dir) })
}

// checkEntries checks the names in dir; a missing directory has none.
func checkEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s contains %q, want %q", dir, got, want)
	}
}

func checkFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
}

// The assets pinned in the binary are those of doc 08, "Installing Typst".
func TestPinnedReleaseMatchesDoc(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "design", "08-typst-backend.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Asset{}
	row := regexp.MustCompile("(?m)^\\| (\\w+/\\w+) \\| `([^`]+)` \\| `([0-9a-f]{64})` \\|$")
	for _, m := range row.FindAllStringSubmatch(string(doc), -1) {
		want[m[1]] = Asset{Target: m[2], SHA256: m[3]}
	}
	if len(want) != 4 {
		t.Fatalf("found %d assets in doc 08, want 4", len(want))
	}

	got := PinnedRelease()
	if url := "https://github.com/typst/typst/releases/download/v" + PinnedTypstVersion; got.BaseURL != url {
		t.Errorf("BaseURL = %q, want %q", got.BaseURL, url)
	}
	if got.Platform != Platform() {
		t.Errorf("Platform = %q, want this platform, %q", got.Platform, Platform())
	}
	for platform, asset := range want {
		if got.Assets[platform] != asset {
			t.Errorf("Assets[%q] = %+v, want %+v", platform, got.Assets[platform], asset)
		}
	}
	if len(got.Assets) != len(want) {
		t.Errorf("%d assets, want %d", len(got.Assets), len(want))
	}
}

// A new home is created; a target that is not the pinned version is replaced.
func TestSetupInstalls(t *testing.T) {
	pinned := versionScript(PinnedTypstVersion)
	put := func(content string, mode os.FileMode) func(*testing.T, string) {
		return func(t *testing.T, target string) { writeFile(t, target, content, mode) }
	}
	tests := []struct {
		name   string
		before func(t *testing.T, target string)
	}{
		{"nothing there", func(*testing.T, string) {}},
		{"other version", put(versionScript("0.14.2"), 0o755)},
		{"not executable", put(pinned, 0o644)},
		{"not a program", put("junk", 0o755)},
		{"no version output", put("#!/bin/sh\n", 0o755)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tempDir(t)
			data := archive(t, pinned)
			srv := serveRelease(t, data, send(data))
			home := filepath.Join(t.TempDir(), "new", "home")
			target := filepath.Join(home, "bin", "typst")
			tc.before(t, target)

			path, installed, err := Setup(context.Background(), home, srv.release)
			if err != nil {
				t.Fatalf("Setup: %v", err)
			}
			if path != target || !installed {
				t.Errorf("Setup = %q, %t; want %q, true", path, installed, target)
			}
			checkFile(t, target, pinned)
			if st, err := os.Stat(target); err != nil || st.Mode().Perm() != 0o755 {
				t.Errorf("mode of the binary = %v (%v), want 0755", st.Mode(), err)
			}
			checkEntries(t, home, "bin")
			checkEntries(t, filepath.Dir(target), "typst")
			if want := []string{"GET /dl/" + setupAsset}; !slices.Equal(srv.seen(), want) {
				t.Errorf("requests = %q, want %q", srv.seen(), want)
			}
			if got, err := Locate(nil, home); err != nil || got != target {
				t.Errorf("Locate = %q, %v; want the installed binary", got, err)
			}
		})
	}
}

// A link at the target is replaced; the program it points to is not touched.
func TestSetupReplacesLink(t *testing.T) {
	data := archive(t, versionScript(PinnedTypstVersion))
	srv := serveRelease(t, data, send(data))
	home := t.TempDir()
	other := filepath.Join(t.TempDir(), "typst")
	writeFile(t, other, versionScript("0.14.2"), 0o755)
	target := filepath.Join(home, "bin", "typst")
	if err := os.Mkdir(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, target); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Setup(context.Background(), home, srv.release); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	checkFile(t, other, versionScript("0.14.2"))
	checkFile(t, target, versionScript(PinnedTypstVersion))
}

// GitHub redirects a release asset to another address.
func TestSetupFollowsRedirect(t *testing.T) {
	data := archive(t, versionScript(PinnedTypstVersion))
	srv := serveRelease(t, data, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/dl/") {
			http.Redirect(w, r, "/storage/file", http.StatusFound)
			return
		}
		w.Write(data)
	})
	if _, installed, err := Setup(context.Background(), t.TempDir(), srv.release); err != nil || !installed {
		t.Errorf("Setup: installed = %t, error = %v", installed, err)
	}
}

// The real archives are xz-compressed.
func TestSetupExtractsXz(t *testing.T) {
	xz, err := exec.LookPath("xz")
	if err != nil {
		t.Skip("xz is not installed; a compressed archive is not tested")
	}
	cmd := exec.Command(xz, "--stdout")
	cmd.Stdin = bytes.NewReader(archive(t, versionScript(PinnedTypstVersion)))
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	srv := serveRelease(t, data, send(data))
	if _, installed, err := Setup(context.Background(), t.TempDir(), srv.release); err != nil || !installed {
		t.Errorf("Setup: installed = %t, error = %v", installed, err)
	}
}

// Nothing is downloaded when the target has the pinned version. This comes
// before the search for tar, which is not in PATH here.
func TestSetupAlreadyInstalled(t *testing.T) {
	data := archive(t, versionScript(PinnedTypstVersion))
	srv := serveRelease(t, data, send(data))
	home := t.TempDir()
	target := filepath.Join(home, "bin", "typst")
	mine := versionScript(PinnedTypstVersion) + "# mine\n"
	writeFile(t, target, mine, 0o755)
	t.Setenv("PATH", t.TempDir())

	path, installed, err := Setup(context.Background(), home, srv.release)
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if path != target || installed {
		t.Errorf("Setup = %q, %t; want %q, false", path, installed, target)
	}
	if got := srv.seen(); len(got) != 0 {
		t.Errorf("requests = %q, want none", got)
	}
	checkFile(t, target, mine)
	checkEntries(t, filepath.Dir(target), "typst")
}

// wantSetupError checks an error of doc 08, "Installing Typst".
func wantSetupError(t *testing.T, err error, code string, messageHas, hintHas []string) {
	t.Helper()
	var env *EnvError
	if !errors.As(err, &env) {
		t.Fatalf("error = %v (%T), want *EnvError", err, err)
	}
	if env.Code != code {
		t.Errorf("Code = %q, want %q", env.Code, code)
	}
	for _, s := range messageHas {
		if !strings.Contains(env.Message, s) {
			t.Errorf("Message = %q, want it to contain %q", env.Message, s)
		}
	}
	for _, s := range hintHas {
		if !strings.Contains(env.Hint, s) {
			t.Errorf("Hint = %q, want it to contain %q", env.Hint, s)
		}
	}
	if env.Hint == "" || strings.ContainsAny(env.Hint, "\r\n") {
		t.Errorf("Hint = %q, want one line", env.Hint)
	}
	if strings.Contains(env.Hint, "pgm setup typst") {
		t.Errorf("Hint = %q, must not name the command that failed", env.Hint)
	}
}

// Every failure leaves <home>/bin as it was: no new binary, the old one
// unchanged and no temporary files.
func TestSetupFailures(t *testing.T) {
	good := archive(t, versionScript(PinnedTypstVersion))
	other := archive(t, versionScript(PinnedTypstVersion)+"# tampered\n")
	oldVersion := archive(t, versionScript("0.14.2"))
	notProgram := archive(t, "junk")
	junk := []byte("this is not an archive\n")
	platform := func(p string) func(*testing.T, *Release) {
		return func(_ *testing.T, r *Release) { r.Platform = p }
	}
	// fakeTar replaces tar in PATH by a shell script.
	fakeTar := func(script string) func(*testing.T, *Release) {
		return func(t *testing.T, _ *Release) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "tar"), "#!/bin/sh\n"+script, 0o755)
			t.Setenv("PATH", dir)
		}
	}
	tests := []struct {
		name       string
		pinned     []byte // the archive that the pinned checksum belongs to
		handler    http.HandlerFunc
		change     func(t *testing.T, r *Release) // may be nil
		code       string
		messageHas []string
		hintHas    []string
		requests   int
	}{
		{name: "checksum mismatch", pinned: good, handler: send(other), requests: 1,
			code: CodeSetupChecksum, messageHas: []string{checksum(good), checksum(other)}},
		{name: "HTTP 404", pinned: good, handler: http.NotFound, requests: 1,
			code: CodeSetupDownload, messageHas: []string{"404", "/dl/" + setupAsset}},
		{name: "HTTP status other than 200 with the right archive", pinned: good, requests: 1,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNonAuthoritativeInfo)
				w.Write(good)
			},
			code: CodeSetupDownload, messageHas: []string{"203", "/dl/" + setupAsset}},
		{name: "connection closed in the middle", pinned: good, requests: 1,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "1000000")
				w.Write(good)
			},
			code: CodeSetupDownload, messageHas: []string{"/dl/" + setupAsset}},
		{name: "no server", pinned: good, handler: send(good),
			change: func(_ *testing.T, r *Release) {
				closed := httptest.NewServer(http.NotFoundHandler())
				r.BaseURL = closed.URL + "/dl"
				closed.Close()
			},
			code: CodeSetupDownload, messageHas: []string{"/dl/" + setupAsset}},
		{name: "windows", pinned: good, handler: send(good), change: platform("windows/amd64"),
			code: CodeSetupPlatform, messageHas: []string{"windows/amd64"}, hintHas: []string{"manually"}},
		{name: "unsupported architecture", pinned: good, handler: send(good), change: platform("linux/386"),
			code: CodeSetupPlatform, messageHas: []string{"linux/386"}, hintHas: []string{"manually"}},
		{name: "tar is missing", pinned: good, handler: send(good),
			change: func(t *testing.T, _ *Release) { t.Setenv("PATH", t.TempDir()) },
			code:   CodeSetupInstall, messageHas: []string{"tar"}},
		{name: "tar fails", pinned: good, handler: send(good), requests: 1,
			change: fakeTar("echo 'xz: cannot exec' >&2\nexit 2\n"),
			code:   CodeSetupInstall, messageHas: []string{"tar", "xz: cannot exec"}},
		{name: "tar fails after it wrote a complete binary", pinned: good, handler: send(good), requests: 1,
			change: fakeTar("echo '#!/bin/sh'\necho 'echo typst " + PinnedTypstVersion + "'\necho 'late error' >&2\nexit 2\n"),
			code:   CodeSetupInstall, messageHas: []string{"late error"}},
		// Ctrl-C also reaches tar, which can end before pgm sees the signal.
		{name: "tar is stopped by Ctrl-C", pinned: good, handler: send(good), requests: 1,
			change: fakeTar("kill -INT $$\n"),
			code:   CodeSetupInstall, messageHas: []string{"interrupted"}},
		{name: "the download is not an archive", pinned: junk, handler: send(junk), requests: 1,
			code: CodeSetupInstall},
		{name: "the new binary has another version", pinned: oldVersion, handler: send(oldVersion), requests: 1,
			code: CodeSetupInstall, messageHas: []string{"0.14.2", PinnedTypstVersion}},
		{name: "the new binary does not run", pinned: notProgram, handler: send(notProgram), requests: 1,
			code: CodeSetupInstall},
	}
	for _, tc := range tests {
		for _, old := range []string{"", versionScript("0.13.0")} {
			name := tc.name + "/nothing installed"
			if old != "" {
				name = tc.name + "/old version installed"
			}
			t.Run(name, func(t *testing.T) {
				tempDir(t)
				srv := serveRelease(t, tc.pinned, tc.handler)
				home := t.TempDir()
				target := filepath.Join(home, "bin", "typst")
				if old != "" {
					writeFile(t, target, old, 0o755)
				}
				release := srv.release
				if tc.change != nil {
					tc.change(t, &release)
				}

				_, installed, err := Setup(context.Background(), home, release)
				wantSetupError(t, err, tc.code, tc.messageHas, tc.hintHas)
				if installed {
					t.Error("installed = true with an error")
				}
				if got := srv.seen(); len(got) != tc.requests {
					t.Errorf("requests = %q, want %d", got, tc.requests)
				}
				if old == "" {
					checkEntries(t, filepath.Dir(target))
					return
				}
				checkEntries(t, filepath.Dir(target), "typst")
				checkFile(t, target, old)
			})
		}
	}
}

// The platform is checked first, also when the target needs no download.
func TestSetupChecksPlatformFirst(t *testing.T) {
	srv := serveRelease(t, nil, http.NotFound)
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "bin", "typst"), versionScript(PinnedTypstVersion), 0o755)
	srv.release.Platform = "windows/amd64"
	_, _, err := Setup(context.Background(), home, srv.release)
	wantSetupError(t, err, CodeSetupPlatform, nil, nil)
}

func TestSetupWithoutHome(t *testing.T) {
	data := archive(t, versionScript(PinnedTypstVersion))
	srv := serveRelease(t, data, send(data))
	chdir(t, t.TempDir())
	_, _, err := Setup(context.Background(), "", srv.release)
	wantSetupError(t, err, CodeSetupInstall, nil, []string{"PGM_HOME"})
	if got := srv.seen(); len(got) != 0 {
		t.Errorf("requests = %q, want none", got)
	}
	checkEntries(t, ".")
}

func TestSetupCannotWrite(t *testing.T) {
	data := archive(t, versionScript(PinnedTypstVersion))
	srv := serveRelease(t, data, send(data))
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "bin"), "a file", 0o644)
	_, _, err := Setup(context.Background(), home, srv.release)
	wantSetupError(t, err, CodeSetupInstall, nil, nil)
	checkFile(t, filepath.Join(home, "bin"), "a file")
}

func TestSetupErrorCodes(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{CodeSetupPlatform, "E-SETUP-PLATFORM"},
		{CodeSetupDownload, "E-SETUP-DOWNLOAD"},
		{CodeSetupChecksum, "E-SETUP-CHECKSUM"},
		{CodeSetupInstall, "E-SETUP-INSTALL"},
	} {
		if tc.got != tc.want {
			t.Errorf("code = %q, want %q", tc.got, tc.want)
		}
	}
}
