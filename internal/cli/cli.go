// Package cli implements the pgm command line: subcommand dispatch, flags,
// diagnostics output and exit codes (doc 09).
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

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
}

// command is one subcommand. run receives the arguments after the
// command name and returns an exit code.
type command struct {
	name    string
	summary string
	run     func(e env, args []string) int
}

// commands returns the subcommand table in the order shown in usage.
// Built per call so the table is never shared mutable state.
func commands() []command {
	return []command{
		{name: "init", summary: "create a new document project: an article, a book or a local template", run: runInit},
		{name: "add", summary: "add a chapter or an appendix to the project in the current directory", run: addContent},
		{name: "build", summary: "check the project and compile it to a PDF in build/", run: runBuild},
		{name: "check", summary: "validate the configuration, labels, references and citations; no Typst needed", run: runCheck},
		{name: "fonts", summary: "list the fonts visible to the build and report missing families", run: runFonts},
		{name: "doctor", summary: "report the Typst version, the font directories and the platform", run: doctor},
		{name: "setup", summary: "\"pgm setup typst\" installs the pinned Typst version", run: runSetup},
		{name: "version", summary: "print the pgm version and the pinned Typst version", run: runVersion},
		{name: "help", summary: "print this help", run: runHelp},
	}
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
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeUsage(e.stdout)
			return ExitOK
		}
		return usageError(e, err.Error())
	}

	rest := fs.Args()
	if len(rest) == 0 {
		return usageError(e, "no command given")
	}
	name := rest[0]
	for _, c := range commands() {
		if c.name == name {
			return c.run(e, rest[1:])
		}
	}
	return usageError(e, fmt.Sprintf("unknown command %q", name))
}

// parseFlags parses the flags of a command. done is true when the command must
// end with the exit code: after -h or a usage error.
func parseFlags(e env, fs *flag.FlagSet, usage string, args []string) (code int, done bool) {
	fs.SetOutput(io.Discard)
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(e.stdout, usage)
		return ExitOK, true
	}
	if err != nil {
		return usageError(e, fs.Name()+": "+err.Error()), true
	}
	return ExitOK, false
}

// typstPathFlag defines --typst-path. The value stays nil when the flag is not
// given, because an empty path counts as given (doc 08, Running Typst).
func typstPathFlag(fs *flag.FlagSet) **string {
	var path *string
	fs.Func("typst-path", "the Typst binary to use", func(value string) error {
		path = &value
		return nil
	})
	return &path
}

// noRawFlag defines --no-raw (doc 03, Raw Typst).
func noRawFlag(fs *flag.FlagSet) *bool {
	return fs.Bool("no-raw", false, "report raw Typst blocks as errors")
}

// usageError reports a usage problem followed by the usage text on stderr.
func usageError(e env, msg string) int {
	fmt.Fprintf(e.stderr, "pgm: %s\n\n", msg)
	writeUsage(e.stderr)
	return ExitUsage
}

// internalError reports a failure that the user cannot fix in the project.
func internalError(e env, err error) int {
	fmt.Fprintf(e.stderr, "pgm: internal error: %v\n", err)
	return ExitInternal
}

// writeUsage prints the top-level usage text.
func writeUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: pgm <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Run \"pgm help\" or \"pgm -h\" to show this text.")
}

// runHelp prints usage to stdout. It takes no arguments.
func runHelp(e env, args []string) int {
	if len(args) > 0 {
		return usageError(e, fmt.Sprintf("help: unexpected argument %q", args[0]))
	}
	writeUsage(e.stdout)
	return ExitOK
}
