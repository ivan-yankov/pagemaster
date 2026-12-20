package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// runVersion implements `pgm version` (doc 09).
func runVersion(e env, args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(e.stdout, "Usage: pgm version")
			return ExitOK
		}
		return usageError(e, "version: "+err.Error())
	}
	if fs.NArg() > 0 {
		return usageError(e, fmt.Sprintf("version: unexpected argument %q", fs.Arg(0)))
	}
	fmt.Fprintf(e.stdout, "pgm %s\n", e.version)
	fmt.Fprintf(e.stdout, "typst %s (pinned)\n", typst.PinnedTypstVersion)
	return ExitOK
}
