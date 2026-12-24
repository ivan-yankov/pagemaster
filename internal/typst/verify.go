package typst

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Verify checks that bin has the pinned version. With allowMismatch a
// mismatch is returned as a warning with CodeVersionWarning. A binary whose
// version cannot be read is always an error.
func Verify(bin string, allowMismatch bool) (warning *EnvError, err error) {
	return verify(context.Background(), bin, allowMismatch)
}

// verify is Verify with a context that stops the version check.
func verify(ctx context.Context, bin string, allowMismatch bool) (warning *EnvError, err error) {
	cmd := exec.CommandContext(ctx, bin, "--version")
	cmd.WaitDelay = childWaitDelay
	out, err := cmd.Output()
	if err != nil {
		unreadable := wrongVersion(fmt.Sprintf("cannot read the version of %s: %v", bin, err))
		unreadable.cause = err
		return nil, unreadable
	}
	fields := strings.Fields(string(out))
	if len(fields) < 2 {
		return nil, wrongVersion(fmt.Sprintf("cannot read the version of %s: unexpected output %q", bin, out))
	}
	if fields[1] == PinnedTypstVersion {
		return nil, nil
	}
	mismatch := wrongVersion(fmt.Sprintf("%s has version %s, pgm needs %s", bin, fields[1], PinnedTypstVersion))
	if allowMismatch {
		mismatch.Code = CodeVersionWarning
		return mismatch, nil
	}
	return nil, mismatch
}

func wrongVersion(message string) *EnvError {
	return &EnvError{Code: CodeVersion, Message: message, Hint: installHint}
}
