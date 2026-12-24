package typst

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Codes of `pgm setup typst` (doc 08, Installing Typst).
const (
	CodeSetupPlatform = "E-SETUP-PLATFORM"
	CodeSetupDownload = "E-SETUP-DOWNLOAD"
	CodeSetupChecksum = "E-SETUP-CHECKSUM"
	CodeSetupInstall  = "E-SETUP-INSTALL"
)

// downloadTimeout only stops a stalled download; an archive has about 20 MB.
const downloadTimeout = 15 * time.Minute

// childWaitDelay limits the wait for a stopped program whose own children keep
// its output open.
const childWaitDelay = time.Second

// Asset is the Typst archive for one platform.
type Asset struct {
	Target string // as in typst-<target>.tar.xz
	SHA256 string // of the archive, lower-case hexadecimal
}

// Release says where the Typst archives are and what they must contain.
type Release struct {
	BaseURL  string           // directory of the archives, without a final slash
	Platform string           // platform to install for, as from Platform
	Assets   map[string]Asset // by platform
}

// PinnedRelease returns the official release of PinnedTypstVersion.
func PinnedRelease() Release {
	return Release{
		BaseURL:  "https://github.com/typst/typst/releases/download/v" + PinnedTypstVersion,
		Platform: Platform(),
		Assets: map[string]Asset{
			"linux/amd64": {
				Target: "x86_64-unknown-linux-musl",
				SHA256: "a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c",
			},
			"linux/arm64": {
				Target: "aarch64-unknown-linux-musl",
				SHA256: "5aa8d74a3d906e60ea12a66ac2f37f8eef1b14cbad7182a745e393a10c23dcee",
			},
			"darwin/amd64": {
				Target: "x86_64-apple-darwin",
				SHA256: "7f9fdd9584866245de9a79e0add8f9236fae6f40a8a45e2c4771ccc14db4e0fa",
			},
			"darwin/arm64": {
				Target: "aarch64-apple-darwin",
				SHA256: "48f62ed034aa3a7978309579ac6ca00045e2ef0da73114e8af27cfd8e74dc05a",
			},
		},
	}
}

// Setup installs the pinned Typst to home/bin/typst and returns its path.
// installed is false when that version was already there. An error of the
// installation is an *EnvError. Cancelling ctx interrupts the installation,
// which is an error too.
func Setup(ctx context.Context, home string, r Release) (path string, installed bool, err error) {
	asset, ok := r.Assets[r.Platform]
	if !ok {
		return "", false, &EnvError{Code: CodeSetupPlatform,
			Message: "there is no pinned Typst for the platform " + r.Platform, Hint: manualHint}
	}
	if home == "" {
		return "", false, &EnvError{Code: CodeSetupInstall,
			Message: "no home directory is known", Hint: "set PGM_HOME to the directory to install into"}
	}
	target, err := filepath.Abs(filepath.Join(home, "bin", "typst"))
	if err != nil {
		return "", false, writeError(err)
	}
	if bin, err := executable(target); err == nil {
		if _, err := verify(ctx, bin, false); err == nil {
			return target, false, nil
		}
	}
	if err := install(ctx, target, r.BaseURL, asset); err != nil {
		return "", false, err
	}
	return target, true, nil
}

// install replaces target by the binary from the archive of asset. It works in
// a temporary directory next to target, so the last step is a plain rename and
// a failure before it leaves target as it was.
func install(ctx context.Context, target, baseURL string, asset Asset) error {
	tar, err := exec.LookPath("tar")
	if err != nil {
		return &EnvError{Code: CodeSetupInstall, Message: fmt.Sprintf("tar not found: %v", err), Hint: tarHint}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return writeError(err)
	}
	work, err := os.MkdirTemp(filepath.Dir(target), ".setup-")
	if err != nil {
		return writeError(err)
	}
	defer os.RemoveAll(work)

	name := "typst-" + asset.Target
	data, err := download(ctx, baseURL+"/"+name+".tar.xz")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if actual := hex.EncodeToString(sum[:]); actual != asset.SHA256 {
		return &EnvError{Code: CodeSetupChecksum,
			Message: fmt.Sprintf("the sha256 of %s.tar.xz is %s, expected %s; nothing was installed", name, actual, asset.SHA256),
			Hint:    "run the command again; if the value stays wrong, check what changes the download, e.g. a proxy"}
	}
	archive := filepath.Join(work, "typst.tar.xz")
	if err := os.WriteFile(archive, data, 0o600); err != nil {
		return writeError(err)
	}
	bin := filepath.Join(work, "typst")
	if err := extract(ctx, tar, archive, name+"/typst", bin); err != nil {
		return err
	}
	_, err = verify(ctx, bin, false)
	if interrupted(ctx, err) {
		return interruptedError()
	}
	if err != nil {
		message := err.Error()
		var env *EnvError
		if errors.As(err, &env) {
			message = env.Message // its hint would name the command that failed
		}
		return &EnvError{Code: CodeSetupInstall, Message: "the downloaded Typst is not usable: " + message, Hint: manualHint}
	}
	if err := os.Rename(bin, target); err != nil {
		return writeError(err)
	}
	return nil
}

// interrupted reports whether the installation was interrupted. err is the
// result of the last program that ran. Ctrl-C also reaches that program, which
// can end before ctx is cancelled.
func interrupted(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return false
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	return ok && status.Signaled() && (status.Signal() == syscall.SIGINT || status.Signal() == syscall.SIGTERM)
}

const againHint = "run the command again"

func interruptedError() *EnvError {
	return &EnvError{Code: CodeSetupInstall, Message: "setup was interrupted; nothing was installed", Hint: againHint}
}

// download returns the body at address.
func download(ctx context.Context, address string) ([]byte, error) {
	failed := func(reason any) error {
		if ctx.Err() != nil {
			return &EnvError{Code: CodeSetupDownload, Hint: againHint,
				Message: fmt.Sprintf("setup was interrupted during the download of %s; nothing was installed", address)}
		}
		return &EnvError{Code: CodeSetupDownload, Message: fmt.Sprintf("cannot download %s: %v", address, reason),
			Hint: "check the network connection and the proxy settings, then run the command again"}
	}
	client := http.Client{Timeout: downloadTimeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, failed(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // without the address, which the message has
		}
		return nil, failed(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, failed("HTTP status " + resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, failed(err)
	}
	return data, nil
}

// extract writes one member of the archive to the executable file dest. tar
// writes to its standard output, so no path of the archive reaches the disk
// (D-42).
func extract(ctx context.Context, tar, archive, member, dest string) error {
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return writeError(err)
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, tar, "-xOf", archive, member)
	cmd.WaitDelay = childWaitDelay
	cmd.Stdout, cmd.Stderr = out, &stderr
	runErr := cmd.Run()
	closeErr := out.Close()
	if interrupted(ctx, runErr) {
		return interruptedError()
	}
	if runErr != nil {
		message := fmt.Sprintf("tar cannot extract Typst: %v", runErr)
		if text := strings.TrimSpace(stderr.String()); text != "" {
			message += ": " + text
		}
		return &EnvError{Code: CodeSetupInstall, Message: message, Hint: tarHint}
	}
	if closeErr != nil {
		return writeError(closeErr)
	}
	// The mode given to OpenFile is reduced by the umask.
	if err := os.Chmod(dest, 0o755); err != nil {
		return writeError(err)
	}
	return nil
}

const tarHint = "install tar and xz, then run the command again"

func writeError(err error) *EnvError {
	return &EnvError{Code: CodeSetupInstall, Message: fmt.Sprintf("cannot write the Typst binary: %v", err),
		Hint: "check the permissions and the free space, or set PGM_HOME to another directory"}
}
