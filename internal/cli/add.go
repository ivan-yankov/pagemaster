package cli

import (
	"flag"
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/scaffold"
)

const addUsage = `Usage: pgm add chapter|appendix <slug>

Creates a content file in the project in the current directory and adds it to
content in pgm.yml.

  chapter    creates chapters/NN-<slug>.md, before the appendices
  appendix   creates appendices/<letter>-<slug>.md, at the end
  slug       lower-case ASCII letters and digits, with single hyphens between
             words, for example getting-started; it also gives the heading`

const addOrder = "the order is: pgm add chapter|appendix <slug>"

// addContent implements `pgm add chapter|appendix <slug>` (docs 09 and 11).
func addContent(e env, args []string) int {
	positional, rest := leadingArgs(args, 2)
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	if code, done := parseFlags(e, fs, addUsage, rest); done {
		return code
	}
	// What is left is not a flag, for example the slug "-".
	positional = append(positional[:len(positional):len(positional)], fs.Args()...)
	switch {
	case len(positional) == 0:
		return usageError(e, "add: no kind given; "+addOrder)
	case len(positional) == 1:
		return usageError(e, "add: no slug given; "+addOrder)
	case len(positional) > 2:
		return usageError(e, fmt.Sprintf("add: unexpected argument %q; %s", positional[2], addOrder))
	}

	addition, err := scaffold.NewAddition(".", positional[0], positional[1])
	if err == nil {
		err = addition.Write()
	}
	if err != nil {
		return scaffoldError(e, "add", err)
	}
	fmt.Fprint(e.stdout, addition)
	return ExitOK
}
