package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// TestSetupProcess is not a test: it is `pgm setup typst` in a process of its
// own for TestSetupInterrupted, because a signal is for the whole process.
func TestSetupProcess(t *testing.T) {
	home := os.Getenv("PGM_TEST_SETUP_HOME")
	if home == "" {
		t.Skip("only for TestSetupInterrupted")
	}
	os.Setenv("PGM_HOME", home) // TestMain has replaced it
	release := typst.Release{
		BaseURL:  os.Getenv("PGM_TEST_SETUP_URL"),
		Platform: "linux/amd64",
		Assets: map[string]typst.Asset{
			"linux/amd64": {Target: "test-target", SHA256: os.Getenv("PGM_TEST_SETUP_SHA256")},
		},
	}
	os.Exit(dispatch(env{stdout: os.Stdout, stderr: os.Stderr, version: testVersion, release: release}, []string{"setup", "typst"}))
}

// An interrupted setup ends promptly, removes its temporary directory and
// leaves the old binary as it was (doc 08, "Installing Typst").
func TestSetupInterrupted(t *testing.T) {
	const old = "#!/bin/sh\necho 'typst " + otherVersion + " (abcdef12)'\n"
	const stall = "exec sleep 60\n"
	for _, tc := range []struct {
		name   string
		signal os.Signal
		tar    string // script of a fake tar; "" stalls the download
		want   string // regular expression for stderr
	}{
		{"SIGINT, download", os.Interrupt, "",
			`pgm: error E-SETUP-DOWNLOAD: .*interrupted.* http://.* \(hint: .+\)\n`},
		{"SIGTERM, download", syscall.SIGTERM, "",
			`pgm: error E-SETUP-DOWNLOAD: .*interrupted.* http://.* \(hint: .+\)\n`},
		{"SIGINT, tar", os.Interrupt, ": > \"$STARTED\"\n" + stall,
			`pgm: error E-SETUP-INSTALL: .*interrupted.* \(hint: .+\)\n`},
		// The child of this tar keeps its stderr open.
		{"SIGTERM, tar with a child", syscall.SIGTERM, ": > \"$STARTED\"\nsleep 60\nexit 1\n",
			`pgm: error E-SETUP-INSTALL: .*interrupted.* \(hint: .+\)\n`},
		{"SIGINT, version check", os.Interrupt, "cat <<'EOF'\n#!/bin/sh\n: > \"$STARTED\"\n" + stall + "EOF\n",
			`pgm: error E-SETUP-INSTALL: .*interrupted.* \(hint: .+\)\n`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			release, _ := setupServer(t, typst.PinnedTypstVersion)
			started := filepath.Join(t.TempDir(), "started")
			tools := t.TempDir()
			if tc.tar == "" {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Length", "1000000")
					w.Write([]byte("the first bytes"))
					w.(http.Flusher).Flush()
					os.WriteFile(started, nil, 0o644)
					<-r.Context().Done()
				}))
				t.Cleanup(srv.Close)
				release.BaseURL = srv.URL
			} else {
				tar := filepath.Join(tools, "tar")
				writeFile(t, tar, "#!/bin/sh\n"+tc.tar)
				if err := os.Chmod(tar, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			home := t.TempDir()
			target := filepath.Join(home, "bin", "typst")
			writeFile(t, target, old)
			if err := os.Chmod(target, 0o755); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(os.Args[0], "-test.run=^TestSetupProcess$")
			cmd.Env = append(os.Environ(),
				"PGM_TEST_SETUP_HOME="+home,
				"PGM_TEST_SETUP_URL="+release.BaseURL,
				"PGM_TEST_SETUP_SHA256="+release.Assets[release.Platform].SHA256,
				"STARTED="+started,
				"TMPDIR="+t.TempDir(), // for the directory of TestMain
				"PATH="+tools+string(filepath.ListSeparator)+os.Getenv("PATH"))
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			cmd.WaitDelay = time.Second // children that outlive a killed setup
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { cmd.Wait(); close(done) }()
			t.Cleanup(func() { cmd.Process.Kill(); <-done })

			for deadline := time.Now().Add(20 * time.Second); !isFile(started); time.Sleep(5 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("the step to interrupt was not reached")
				}
			}
			if err := cmd.Process.Signal(tc.signal); err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("setup still runs 10 s after the signal")
			}

			if code := cmd.ProcessState.ExitCode(); code != ExitEnv || stdout.Len() != 0 {
				t.Errorf("%v, stdout = %q; want exit code %d and nothing", cmd.ProcessState, stdout.String(), ExitEnv)
			}
			if !regexp.MustCompile(`^` + tc.want + `$`).MatchString(stderr.String()) {
				t.Errorf("stderr:\n%s\nwant:\n%s", stderr.String(), tc.want)
			}
			if strings.Contains(stderr.String(), "pgm setup typst") {
				t.Error("the message must not name the command that was interrupted")
			}
			entries, err := os.ReadDir(filepath.Dir(target))
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if e.Name() != "typst" {
					t.Errorf("%s was left behind", e.Name())
				}
			}
			if got, err := os.ReadFile(target); err != nil || string(got) != old {
				t.Errorf("the old binary = %q (%v), want it unchanged", got, err)
			}
		})
	}
}
