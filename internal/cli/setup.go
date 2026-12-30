package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

func setupCommand() command {
	return command{
		name:     "setup",
		argument: "typst",
		purpose:  "install the pinned Typst version",
		usage:    "pgm setup typst",
		exitCodes: []exitCode{
			{ExitOK, "the pinned Typst was installed, or was already there"},
			{ExitUsage, usageErrorText},
			{ExitEnv, "Typst cannot be installed"},
		},
		example: "pgm setup typst",
		run:     runSetup,
	}
}

// runSetup implements `pgm setup typst` (doc 08, "Installing Typst").
func runSetup(e env, c command, args []string) int {
	// -h is accepted before and after the argument.
	fs := newFlags(c)
	if code, done := parseFlags(e, c, fs, args); done {
		return code
	}
	if fs.NArg() == 0 {
		return usageError(e, fmt.Sprintf("setup: missing argument %q", c.argument))
	}
	if fs.Arg(0) != c.argument {
		return usageError(e, fmt.Sprintf("setup: unexpected argument %q", fs.Arg(0)))
	}
	rest := newFlags(c)
	if code, done := parseFlags(e, c, rest, fs.Args()[1:]); done {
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
