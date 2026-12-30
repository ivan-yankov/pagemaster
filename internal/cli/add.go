package cli

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/scaffold"
)

func addCommand() command {
	return command{
		name:    "add",
		purpose: "add a chapter or an appendix to the project in the current directory",
		usage:   "pgm add chapter|appendix <slug>",
		arguments: `  chapter    creates chapters/NN-<slug>.md, before the appendices
  appendix   creates appendices/<letter>-<slug>.md, at the end
  slug       lower-case ASCII letters and digits, with single hyphens between
             words, for example getting-started; it also gives the heading`,
		exitCodes: []exitCode{
			{ExitOK, "the content file was created and added to pgm.yml"},
			{ExitUser, "the project has an error, or the file cannot be added"},
			{ExitUsage, usageErrorText},
		},
		example: "pgm add chapter getting-started",
		run:     addContent,
	}
}

// addContent implements `pgm add` (docs 09 and 11).
func addContent(e env, c command, args []string) int {
	positional, rest := leadingArgs(args, 2)
	fs := newFlags(c)
	if code, done := parseFlags(e, c, fs, rest); done {
		return code
	}
	// What is left is not a flag, for example the slug "-".
	positional = append(positional[:len(positional):len(positional)], fs.Args()...)
	order := "the order is: " + c.usage
	switch {
	case len(positional) == 0:
		return usageError(e, "add: no kind given; "+order)
	case len(positional) == 1:
		return usageError(e, "add: no slug given; "+order)
	case len(positional) > 2:
		return usageError(e, fmt.Sprintf("add: unexpected argument %q; %s", positional[2], order))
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
