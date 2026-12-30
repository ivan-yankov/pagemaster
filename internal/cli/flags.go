package cli

import (
	"errors"
	"flag"
	"io"
)

// commandFlags is the flag set of one command. It also keeps what the flag
// package does not: the order of the flags and their texts for the help.
type commandFlags struct {
	*flag.FlagSet
	texts []flagText
}

// flagText is a flag as the help shows it (doc 09, Command reference).
type flagText struct {
	name        string // without "--"
	placeholder string // of the value; empty for a flag without a value
	defaultText string
	meaning     string
}

func newFlags(c command) *commandFlags {
	fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
	// Errors and help are printed by us so the text is stable (INV-CLI-2).
	fs.SetOutput(io.Discard)
	return &commandFlags{FlagSet: fs}
}

func (f *commandFlags) describe(name, placeholder, defaultText, meaning string) {
	f.texts = append(f.texts, flagText{name, placeholder, defaultText, meaning})
}

// toggle defines a flag without a value, which is off unless given.
func (f *commandFlags) toggle(name, meaning string) *bool {
	f.describe(name, "", "off", meaning)
	return f.Bool(name, false, meaning)
}

// value defines a flag with a fixed default.
func (f *commandFlags) value(name, placeholder, defaultValue, meaning string) *string {
	f.describe(name, placeholder, defaultValue, meaning)
	return f.String(name, defaultValue, meaning)
}

// optional defines a flag without a fixed default; without says what happens
// when it is not given. The value is then empty.
func (f *commandFlags) optional(name, placeholder, without, meaning string) *string {
	f.describe(name, placeholder, "none: "+without, meaning)
	return f.String(name, "", meaning)
}

// typstPath defines --typst-path. The value stays nil when the flag is not
// given, because an empty path counts as given (doc 08, Running Typst).
func (f *commandFlags) typstPath() **string {
	const name, meaning = "typst-path", "the Typst binary to use"
	f.describe(name, "<file>", "none: searched in $PGM_HOME/bin (by default ~/.pgm/bin), then in PATH", meaning)
	var path *string
	f.Func(name, meaning, func(value string) error {
		path = &value
		return nil
	})
	return &path
}

// allowMismatch defines --allow-typst-mismatch (doc 08).
func (f *commandFlags) allowMismatch() *bool {
	return f.toggle("allow-typst-mismatch", "development only: a wrong Typst version is a warning, not an error")
}

// noRaw defines --no-raw (doc 03, Raw Typst).
func (f *commandFlags) noRaw() *bool {
	return f.toggle("no-raw", "report raw Typst blocks as errors")
}

// parseFlags parses the flags of the command c. done is true when the command
// must end with the exit code: after -h or a usage error.
func parseFlags(e env, c command, fs *commandFlags, args []string) (code int, done bool) {
	if e.onFlags != nil {
		e.onFlags(fs.FlagSet)
	}
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		writeHelp(e.stdout, c, fs.texts)
		return ExitOK, true
	}
	if err != nil {
		return usageError(e, c.name+": "+err.Error()), true
	}
	return ExitOK, false
}
