package cli

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/scaffold"
)

// defaultLanguage is the document language without --lang (doc 11).
const defaultLanguage = "bg"

const initUsage = `Usage: pgm init <type> [dir] [flags]

Creates a new document project.

  type   article, book, or the name of a template in ./templates/
  dir    the directory of the project; default: ./<name>

Flags, after the type and the directory:
  --name <name>       project name; gives the name of the PDF (default: the name of the directory)
  --title <text>      document title (default: the project name)
  --author <text>     document author (default: not set)
  --lang <language>   document language, for example bg or en (default: bg)
  --template <name>   template for layout.yml and styles.yml (default: the type)
  --force             allow a directory that is not empty; existing files are kept
  --overwrite         only with --force: replace existing files that the template also has
  --dry-run           print the files and write nothing`

// runInit implements `pgm init <type> [dir] [flags]` (docs 09 and 11).
func runInit(e env, args []string) int {
	positional, flags := leadingArgs(args, 2)
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	name := fs.String("name", "", "")
	title := fs.String("title", "", "")
	author := fs.String("author", "", "")
	lang := fs.String("lang", defaultLanguage, "")
	template := fs.String("template", "", "")
	force := fs.Bool("force", false, "")
	overwrite := fs.Bool("overwrite", false, "")
	dryRun := fs.Bool("dry-run", false, "")
	if code, done := parseFlags(e, fs, initUsage, flags); done {
		return code
	}
	if fs.NArg() > 0 {
		return usageError(e, fmt.Sprintf("init: unexpected argument %q; the order is: pgm init <type> [dir] [flags]", fs.Arg(0)))
	}
	if len(positional) == 0 {
		return usageError(e, "init: no type given; the order is: pgm init <type> [dir] [flags]")
	}

	opts := scaffold.Options{
		Type: positional[0], Title: *title, Author: *author, Language: *lang,
		Force: *force, Overwrite: *overwrite,
	}
	if len(positional) > 1 {
		opts.Dir = &positional[1]
	}
	// An empty name or template is an error, not a missing one.
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "name":
			opts.Name = name
		case "template":
			opts.Template = template
		}
	})

	plan, err := scaffold.NewPlan(opts)
	if err == nil && !*dryRun {
		err = plan.Write()
	}
	if err != nil {
		return scaffoldError(e, "init", err)
	}
	fmt.Fprint(e.stdout, plan)
	return ExitOK
}

// leadingArgs returns the arguments before the first flag, at most limit of
// them, and the rest.
func leadingArgs(args []string, limit int) (leading, rest []string) {
	n := 0
	for n < len(args) && n < limit && !strings.HasPrefix(args[n], "-") {
		n++
	}
	return args[:n], args[n:]
}

// scaffoldError reports an error of internal/scaffold for the given command.
func scaffoldError(e env, command string, err error) int {
	var usage scaffold.UsageError
	if errors.As(err, &usage) {
		return usageError(e, command+": "+usage.Error())
	}
	var errs config.Errors
	if errors.As(err, &errs) {
		diags := DiagnosticsFromConfig(errs)
		SortDiagnostics(diags)
		return printDiagnostics(e, diags)
	}
	return internalError(e, err)
}
