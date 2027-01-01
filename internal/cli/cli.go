// Package cli implements the pgm command line: subcommand dispatch, flags,
// diagnostics output and exit codes (doc 09).
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Exit codes, fixed by doc 09.
const (
	ExitOK       = 0 // success
	ExitUser     = 1 // user or document errors
	ExitUsage    = 2 // usage error
	ExitEnv      = 3 // environment error (Typst missing, wrong version or not installed by setup)
	ExitInternal = 4 // internal error
)

// env carries the explicit dependencies of one invocation; there is no
// package-level mutable state (doc 13).
type env struct {
	stdout  io.Writer
	stderr  io.Writer
	version string
	release typst.Release // installed by `pgm setup typst`
	// onFlags sees every flag set that a command parses with, before it parses. It
	// is nil outside tests, which compare the flags with the help (D-68).
	onFlags func(*flag.FlagSet)
}

// command is one subcommand with its description. The description is the only
// source of the command list and of the help; its texts are those of doc 09,
// Command reference. The flags are not here: run defines them with their texts.
type command struct {
	name      string // the first word, for example "setup"
	argument  string // a fixed word after the name, for example "typst"
	purpose   string
	usage     string
	arguments string // optional explanation of the arguments in the usage
	exitCodes []exitCode
	example   string
	// run receives its own command and the arguments after the command name, and
	// returns an exit code.
	run func(e env, c command, args []string) int
}

// fullName returns the command as the user writes it after pgm.
func (c command) fullName() string { return strings.TrimSpace(c.name + " " + c.argument) }

// commands returns the subcommand table in the order of doc 09.
// Built per call so the table is never shared mutable state.
func commands() []command {
	return []command{
		initCommand(), addCommand(), buildCommand(), checkCommand(), fontsCommand(),
		doctorCommand(), setupCommand(), versionCommand(), helpCommand(),
	}
}

func findCommand(name string) (c command, ok bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// Run executes pgm with args (program name excluded) and returns the
// process exit code. toolVersion is the pgm build version.
func Run(args []string, stdout, stderr io.Writer, toolVersion string) int {
	return dispatch(env{stdout: stdout, stderr: stderr, version: toolVersion, release: typst.PinnedRelease()}, args)
}

// dispatch runs the command named in args with the dependencies in e.
func dispatch(e env, args []string) int {
	fs := flag.NewFlagSet("pgm", flag.ContinueOnError)
	// Errors and usage are printed by us so the text is stable (INV-CLI-2).
	fs.SetOutput(io.Discard)
	showVersion := fs.Bool("version", false, "the same as the command version")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeCommandList(e.stdout)
			return ExitOK
		}
		return usageError(e, err.Error())
	}

	rest := fs.Args()
	if *showVersion {
		return runVersion(e, versionCommand(), rest)
	}
	if len(rest) == 0 {
		return usageError(e, "no command given")
	}
	c, ok := findCommand(rest[0])
	if !ok {
		return usageError(e, fmt.Sprintf("unknown command %q", rest[0]))
	}
	return c.run(e, c, rest[1:])
}

// usageError reports a usage problem followed by the command list on stderr.
func usageError(e env, msg string) int {
	fmt.Fprintf(e.stderr, "pgm: %s\n\n", msg)
	writeCommandList(e.stderr)
	return ExitUsage
}

// internalError reports a failure that the user cannot fix in the project.
func internalError(e env, err error) int {
	fmt.Fprintf(e.stderr, "pgm: internal error: %v\n", err)
	return ExitInternal
}
