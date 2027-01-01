package cli

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

func versionCommand() command {
	return command{
		name:    "version",
		purpose: "print the pgm version and the pinned Typst version",
		usage:   "pgm version",
		exitCodes: []exitCode{
			{ExitOK, "the versions were printed"},
			{ExitUsage, usageErrorText},
		},
		example: "pgm version",
		run:     runVersion,
	}
}

// runVersion implements `pgm version` and `pgm --version` (doc 09).
func runVersion(e env, c command, args []string) int {
	fs := newFlags(c)
	if code, done := parseFlags(e, c, fs, args); done {
		return code
	}
	if fs.NArg() > 0 {
		return usageError(e, fmt.Sprintf("version: unexpected argument %q", fs.Arg(0)))
	}
	fmt.Fprintf(e.stdout, "pgm %s\n", e.version)
	fmt.Fprintf(e.stdout, "typst %s (pinned)\n", typst.PinnedTypstVersion)
	return ExitOK
}
