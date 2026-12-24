package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

const setupUsage = "Usage: pgm setup typst"

// runSetup implements `pgm setup typst` (doc 08, "Installing Typst").
func runSetup(e env, args []string) int {
	// -h is accepted before and after the argument.
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	if code, done := parseFlags(e, fs, setupUsage, args); done {
		return code
	}
	if fs.NArg() == 0 {
		return usageError(e, `setup: missing argument "typst"`)
	}
	if fs.Arg(0) != "typst" {
		return usageError(e, fmt.Sprintf("setup: unexpected argument %q", fs.Arg(0)))
	}
	rest := flag.NewFlagSet("setup", flag.ContinueOnError)
	if code, done := parseFlags(e, rest, setupUsage, fs.Args()[1:]); done {
		return code
	}
	if rest.NArg() > 0 {
		return usageError(e, fmt.Sprintf("setup: unexpected argument %q", rest.Arg(0)))
	}

	// An interrupted setup must still remove its temporary directory.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	path, installed, err := typst.Setup(ctx, typst.Home(), e.release)
	var problem *typst.EnvError
	if errors.As(err, &problem) {
		printDiagnostics(e, []Diagnostic{envDiagnostic(problem, SeverityError)})
		return ExitEnv
	}
	if err != nil {
		return internalError(e, err)
	}
	state := "is already installed"
	if installed {
		state = "installed"
	}
	fmt.Fprintf(e.stdout, "Typst %s %s: %s\n", typst.PinnedTypstVersion, state, path)
	return ExitOK
}
