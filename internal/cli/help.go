package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// helpWidth is the width at which the rows of a help are wrapped.
const helpWidth = 80

// Meanings that several commands have in their exit codes.
const (
	usageErrorText    = "usage error"
	internalErrorText = "internal error"
	typstErrorText    = "Typst is missing or has the wrong version"
)

// exitCode is an exit code that a command can return.
type exitCode struct {
	code    int
	meaning string
}

func helpCommand() command {
	return command{name: "help", purpose: "print this list, or the help of one command", run: runHelp}
}

// runHelp implements `pgm help [command]` (doc 09, Help).
func runHelp(e env, c command, args []string) int {
	fs := newFlags(c)
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		// help has no help of its own (D-68).
		writeCommandList(e.stdout)
		return ExitOK
	} else if err != nil {
		// No flag is defined, so only the first argument can be wrong.
		return usageError(e, fmt.Sprintf("help: unknown flag %q", args[0]))
	}
	args = fs.Args()
	if len(args) == 0 {
		writeCommandList(e.stdout)
		return ExitOK
	}

	target, ok := findCommand(args[0])
	if !ok {
		return usageError(e, fmt.Sprintf("help: unknown command %q", args[0]))
	}
	rest := args[1:]
	if len(rest) > 0 && target.argument != "" && rest[0] == target.argument {
		rest = rest[1:]
	}
	if len(rest) > 0 {
		return usageError(e, fmt.Sprintf("help: unexpected argument %q", rest[0]))
	}
	// The command itself defines its flags, so it prints its help.
	return target.run(e, target, []string{"-h"})
}

// writeCommandList prints the top-level usage and the commands.
func writeCommandList(w io.Writer) {
	fmt.Fprintln(w, "Usage: pgm <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-11s  %s\n", c.fullName(), c.purpose)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, `Run "pgm help <command>" or "pgm <command> --help" for the help of one command.`)
}

// writeHelp prints the help of the command c, whose flags are given (doc 09, Help).
func writeHelp(w io.Writer, c command, flags []flagText) {
	fmt.Fprintf(w, "%s\n\nUsage: %s\n\n", c.purpose, c.usage)
	if c.arguments != "" {
		fmt.Fprintf(w, "%s\n\n", c.arguments)
	}

	if len(flags) == 0 {
		fmt.Fprintln(w, "This command has no flags.")
	} else {
		fmt.Fprintln(w, "Flags:")
		var rows [][2]string
		for _, f := range flags {
			rows = append(rows, [2]string{
				strings.TrimSpace("--" + f.name + " " + f.placeholder),
				fmt.Sprintf("%s (default: %s)", f.meaning, f.defaultText),
			})
		}
		writeRows(w, rows)
	}

	fmt.Fprintln(w, "\nExit codes:")
	var rows [][2]string
	for _, x := range c.exitCodes {
		rows = append(rows, [2]string{strconv.Itoa(x.code), x.meaning})
	}
	writeRows(w, rows)
	fmt.Fprintf(w, "\nExample: %s\n", c.example)
}

// writeRows prints two columns and wraps the second one at helpWidth.
func writeRows(w io.Writer, rows [][2]string) {
	const indent, gap = "  ", "   "
	keyWidth := 0
	for _, row := range rows {
		keyWidth = max(keyWidth, len(row[0]))
	}
	textWidth := helpWidth - len(indent) - keyWidth - len(gap)
	for _, row := range rows {
		key := row[0]
		for _, line := range wrap(row[1], textWidth) {
			fmt.Fprintf(w, "%s%-*s%s%s\n", indent, keyWidth, key, gap, line)
			key = ""
		}
	}
}

// wrap splits an ASCII text into lines of at most width bytes. A longer word
// has a line of its own.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case len(line)+1+len(word) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	return append(lines, line)
}
