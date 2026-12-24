package typst

import (
	"fmt"
	"os"
	"testing"
)

// TestMain keeps the tests away from the real home directory and the network,
// also when a test forgets to set its own values. Requests to a local test
// server never use the proxy.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "pgm-test-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("HOME", home)
	os.Setenv("PGM_HOME", home)
	os.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	os.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
