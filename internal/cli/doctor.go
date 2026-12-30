package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/ivan-yankov/pagemaster/internal/project"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

func doctorCommand() command {
	return command{
		name:    "doctor",
		purpose: "report the Typst version, the font directories and the platform",
		usage:   "pgm doctor [--typst-path <file>]",
		exitCodes: []exitCode{
			{ExitOK, "the report was printed and Typst is usable"},
			{ExitUsage, usageErrorText},
			{ExitEnv, typstErrorText},
			{ExitInternal, internalErrorText},
		},
		example: "pgm doctor",
		run:     doctor,
	}
}

// doctor implements `pgm doctor` (doc 09, "Environment commands"). Only a
// missing Typst or a wrong version is a problem.
func doctor(e env, c command, args []string) int {
	fs := newFlags(c)
	typstPath := fs.typstPath()
	if code, done := parseFlags(e, c, fs, args); done {
		return code
	}
	if fs.NArg() > 0 {
		return usageError(e, fmt.Sprintf("doctor: unexpected argument %q", fs.Arg(0)))
	}
	// Before the report starts: these can fail with an internal error.
	fontDirs, err := fontDirLines()
	if err != nil {
		return internalError(e, err)
	}
	bin, _, err := locateTypst(*typstPath, false)
	var problem *typst.EnvError
	if err != nil && !errors.As(err, &problem) {
		return internalError(e, err)
	}

	home := typst.Home()
	if home == "" {
		home = "not set"
	}
	fmt.Fprintf(e.stdout, "pgm: %s\nplatform: %s\npgm home: %s\n", e.version, typst.Platform(), home)
	code := ExitOK
	if problem != nil {
		fmt.Fprintln(e.stdout, "typst: not usable")
		printDiagnostics(e, []Diagnostic{envDiagnostic(problem, SeverityError)})
		code = ExitEnv
	} else {
		fmt.Fprintf(e.stdout, "typst: %s (%s)\n", typst.PinnedTypstVersion, bin)
	}
	for _, line := range fontDirs {
		fmt.Fprintln(e.stdout, line)
	}
	return code
}

// fontDirLines describes fonts.paths of the project in the current directory.
// Config errors are left to `pgm check`.
func fontDirLines() ([]string, error) {
	_, cfg, errs, err := loadConfig(".")
	switch {
	case err != nil:
		return nil, err
	case hasCode(errs, project.CodeNoConfig):
		return []string{"font dirs: no project in this directory"}, nil
	case cfg == nil:
		return []string{`font dirs: not checked, run "pgm check"`}, nil
	case len(cfg.PGM.Fonts.Paths) == 0:
		return []string{"font dirs: none"}, nil
	}
	var lines []string
	for _, dir := range cfg.PGM.Fonts.Paths {
		state := "not found"
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			state = "found"
		}
		lines = append(lines, fmt.Sprintf("font dir: %s (%s)", dir, state))
	}
	return lines, nil
}
