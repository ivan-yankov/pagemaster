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

func initCommand() command {
	return command{
		name:    "init",
		purpose: "create a new document project: an article, a book, a presentation or a local template",
		usage:   "pgm init <type> [dir] [flags]",
		arguments: `  type   article, book, presentation, or the name of a template in ./templates/
  dir    the directory of the project; without it, ./<name>`,
		exitCodes: []exitCode{
			{ExitOK, "the project was created, or with --dry-run its files were listed"},
			{ExitUser, "the template or the directory cannot be used, or a file or directory cannot be created"},
			{ExitUsage, usageErrorText},
			{ExitInternal, internalErrorText},
		},
		example: "pgm init article my-article",
		run:     runInit,
	}
}

// runInit implements `pgm init` (docs 09 and 11).
func runInit(e env, c command, args []string) int {
	positional, flags := leadingArgs(args, 2)
	fs := newFlags(c)
	name := fs.optional("name", "<name>", "the name of the directory",
		"name in pgm.yml; gives the output file and the default of --title")
	title := fs.optional("title", "<text>", "the project name", "title in pgm.yml")
	author := fs.optional("author", "<text>", "null, not set", "author in pgm.yml")
	lang := fs.value("lang", "<language>", defaultLanguage, "document language, for example bg or en")
	template := fs.optional("template", "<name>", "the same as the type", "template to copy layout.yml and styles.yml from")
	force := fs.toggle("force", "allow a directory that is not empty; existing files are kept")
	overwrite := fs.toggle("overwrite",
		"only with --force: replace existing files that the template also has; other files are never touched")
	dryRun := fs.toggle("dry-run", "print the lines of a normal run, write nothing")
	if code, done := parseFlags(e, c, fs, flags); done {
		return code
	}
	if fs.NArg() > 0 {
		return usageError(e, fmt.Sprintf("init: unexpected argument %q; the order is: %s", fs.Arg(0), c.usage))
	}
	if len(positional) == 0 {
		return usageError(e, "init: no type given; the order is: "+c.usage)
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
