package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Font listing of the fake Typst, in the form of Typst 0.15.1, and the report
// that `pgm fonts` makes of it.
const (
	listing = `Noto Serif
  ├ /f/NotoSerif-Bold.ttf
  │   Style: Normal, Weight: 700, Stretch: 100%
  └ /f/NotoSerif-Regular.ttf
      Style: Normal, Weight: 400, Stretch: 100%

DejaVu Sans Mono
  └ (Embedded)
      Style: Normal, Weight: 400, Stretch: 100%
`
	fontReport = `DejaVu Sans Mono
  normal 400 100% (embedded)
Noto Serif
  normal 400 100% /f/NotoSerif-Regular.ttf
  normal 700 100% /f/NotoSerif-Bold.ttf
`
)

const printListing = "cat <<'EOF'\n" + listing + "\nEOF\n"

// fakeTypstFonts returns a fake Typst of the given version. onFonts is shell
// code that runs for a font listing.
func fakeTypstFonts(t *testing.T, version, onFonts string) string {
	t.Helper()
	bin := fakeTypst(t, version, "")
	writeFile(t, filepath.Join(filepath.Dir(bin), "on-fonts"), onFonts+"\n")
	return bin
}

// fontsProject returns a project with the given styles.yml.
func fontsProject(t *testing.T, styles string) string {
	t.Helper()
	return newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": "text\n", "styles.yml": styles,
	})
}

// missingFont matches the W-FONT-MISSING line of doc 10. styles is a regular
// expression.
func missingFont(family, styles string) string {
	return `pgm: warning W-FONT-MISSING: font family "` + regexp.QuoteMeta(family) +
		`" not found; used by styles: ` + styles + ` \(hint: [^\n]+\)\n`
}

// `pgm fonts` lists the families that the build sees and warns about missing
// families of the styles. Warnings do not fail (doc 09, doc 10).
func TestFontsReport(t *testing.T) {
	tests := []struct {
		name, styles string
		stderr       string // regular expression for the whole output
	}{
		// The base styles use Noto Serif and, for code, DejaVu Sans Mono.
		{"all found", "styles: {}\n", ``},
		{"other case", "styles:\n  body: { font: { family: noto serif } }\n  code: { font: { family: DEJAVU SANS MONO } }\n", ``},
		{"code font missing", "styles:\n  code: { font: { family: No Such Mono } }\n",
			missingFont("No Such Mono", "code")},
		{"used by one heading level and what inherits from it", "styles:\n  h5: { font: { family: No Such } }\n",
			missingFont("No Such", "h5, h6")},
		{"two families, sorted", "styles:\n  h5: { font: { family: Zeta } }\n  code: { font: { family: Alpha } }\n",
			missingFont("Alpha", "code") + missingFont("Zeta", "h5, h6")},
		{"inherited from body", "styles:\n  body: { font: { family: Noto } }\n",
			missingFont("Noto", `abstract, .*body, caption, .*h1, h2, .*toc_title`)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := fontsProject(t, tc.styles)
			bin := fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)
			before := readTree(t, dir)
			code, stdout, stderr := run([]string{"fonts", "--typst-path", bin, dir}, testVersion)
			if code != ExitOK {
				t.Fatalf("exit code = %d, want %d\nstderr:\n%s", code, ExitOK, stderr)
			}
			if stdout != fontReport {
				t.Errorf("stdout:\n%s\nwant:\n%s", stdout, fontReport)
			}
			wantOutput(t, stderr, tc.stderr)
			if !reflect.DeepEqual(before, readTree(t, dir)) {
				t.Error("the project was changed")
			}

			for i := 0; i < 5; i++ {
				code2, stdout2, stderr2 := run([]string{"fonts", "--typst-path", bin, dir}, testVersion)
				if code2 != code || stdout2 != stdout || stderr2 != stderr {
					t.Fatalf("another run gives other output (INV-CLI-2):\n%s%s", stdout2, stderr2)
				}
			}
		})
	}
}

// The list matches the build only with the same font flags and without the
// TYPST_* variables, such as TYPST_FONT_PATHS.
func TestFontsUsesFlagsOfBuild(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		want         []string
	}{
		{"defaults", "", []string{"--font-path", "fonts"}},
		{"all set", "fonts: { paths: [b, a, /c d], ignore_system: true }\n",
			[]string{"--font-path", "b", "--font-path", "a", "--font-path", "/c d", "--ignore-system-fonts"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md]\n" + tc.config, "main.md": "text\n",
			})
			bin := fakeTypstFonts(t, typst.PinnedTypstVersion,
				"if env | grep '^TYPST_' >&2; then exit 9; fi\npwd -P > \"$here/fonts-cwd\"\n"+printListing)
			t.Setenv("TYPST_FONT_PATHS", t.TempDir())
			t.Setenv("TYPST_IGNORE_SYSTEM_FONTS", "true")

			// Without a directory argument: the current directory.
			chdir(t, dir)
			code, _, stderr := run([]string{"fonts", "--typst-path", bin}, testVersion)
			if code != ExitOK {
				t.Fatalf("exit code = %d, want %d\nstderr:\n%s", code, ExitOK, stderr)
			}
			build(t, ExitOK, "--typst-path", bin)
			for _, file := range []string{"fonts-args", "args"} {
				if got := fontFlags(recordedArgs(t, bin, file)); !slices.Equal(got, tc.want) {
					t.Errorf("font flags in %s = %q, want %q", file, got, tc.want)
				}
			}
			if got := recordedArgs(t, bin, "fonts-cwd"); !slices.Equal(got, []string{dir}) {
				t.Errorf("working directory = %q, want the project %q", got, dir)
			}
		})
	}
}

// fontFlags returns the font flags in args, in their order.
func fontFlags(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--font-path" && i+1 < len(args) {
			out = append(out, args[i], args[i+1])
			i++
		} else if strings.HasPrefix(args[i], "--") && strings.Contains(args[i], "font") {
			out = append(out, args[i])
		}
	}
	return out
}

func TestFontsErrors(t *testing.T) {
	good := func(t *testing.T) []string {
		return []string{"--typst-path", fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)}
	}
	failing := func(script string) func(t *testing.T) []string {
		return func(t *testing.T) []string {
			return []string{"--typst-path", fakeTypstFonts(t, typst.PinnedTypstVersion, script)}
		}
	}
	const valid = "language: en\ncontent: [main.md]\n"
	tests := []struct {
		name   string
		config string
		flags  func(t *testing.T) []string
		code   int
		stderr string // regular expression for the whole output
	}{
		// Config errors come before Typst is located.
		{"config error without Typst", valid + "no_such_key: 1\n", func(t *testing.T) []string { noTypst(t); return nil },
			ExitUser, `pgm\.yml:3:1: error E-CFG-[A-Z-]+: .+\n`},
		{"Typst is missing", valid, func(t *testing.T) []string { noTypst(t); return nil },
			ExitEnv, `pgm: error E-TYPST-MISSING: .+\(hint: .*pgm setup typst.*\)\n`},
		{"wrong version", valid, func(t *testing.T) []string {
			return []string{"--typst-path", fakeTypstFonts(t, otherVersion, printListing)}
		}, ExitEnv, `pgm: error E-TYPST-VERSION: .+\(hint: .*pgm setup typst.*\)\n`},
		{"wrong version allowed", valid, func(t *testing.T) []string {
			return []string{"--allow-typst-mismatch", "--typst-path", fakeTypstFonts(t, otherVersion, printListing)}
		}, ExitOK, `pgm: warning W-TYPST-VERSION: .+\n`},
		{"typst fonts fails", valid, failing("printf 'error: some problem\\n\\n  more text\\n' >&2\nexit 2"),
			ExitUser, `pgm: error E-TYPST-COMPILE: typst failed with exit code 2: error: some problem more text\n`},
		{"typst fonts fails without output", valid, failing("exit 7"),
			ExitUser, `pgm: error E-TYPST-COMPILE: typst failed with exit code 7\b.*\n`},
		{"valid", valid, good, ExitOK, ``},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": tc.config, "main.md": "text\n"})
			code, stdout, stderr := run(append(append([]string{"fonts"}, tc.flags(t)...), dir), testVersion)
			if code != tc.code {
				t.Errorf("exit code = %d, want %d", code, tc.code)
			}
			wantOutput(t, stderr, tc.stderr)
			want := ""
			if tc.code == ExitOK {
				want = fontReport
			}
			if stdout != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", stdout, want)
			}
		})
	}
}

// Content files are not parsed, so their errors are not reported (doc 09).
func TestFontsDoesNotParseContent(t *testing.T) {
	bin := fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)
	for _, name := range []string{"source-errors", "doc-errors"} {
		if code, _, _ := run([]string{"check", projectFixture(name)}, testVersion); code != ExitUser {
			t.Fatalf("%s has no errors; the test needs another fixture", name)
		}
		code, stdout, stderr := run([]string{"fonts", "--typst-path", bin, projectFixture(name)}, testVersion)
		if code != ExitOK || stdout != fontReport || stderr != "" {
			t.Errorf("%s: exit code = %d\nstdout:\n%s\nstderr:\n%s", name, code, stdout, stderr)
		}
	}
}

// Usage errors of the three environment commands (doc 09). `pgm setup typst`
// has its own test.
func TestEnvironmentCommandsUsage(t *testing.T) {
	for _, args := range [][]string{
		{"fonts", "--no-such-flag"},
		{"fonts", "a", "b"},
		{"fonts", "--typst-path"},
		{"doctor", "dir"},
		{"doctor", "--no-such-flag"},
		{"doctor", "--allow-typst-mismatch"},
	} {
		code, stdout, stderr := run(args, testVersion)
		if code != ExitUsage || stdout != "" || !strings.HasPrefix(stderr, "pgm: "+args[0]+": ") || !strings.Contains(stderr, "Usage") {
			t.Errorf("%q: exit code = %d, want %d with the usage text\nstderr:\n%s", args, code, ExitUsage, stderr)
		}
	}
	_, stdout, _ := run([]string{"help"}, testVersion)
	for _, name := range []string{"fonts", "doctor", "setup"} {
		if !regexp.MustCompile(`(?m)^\s+` + name + `\s`).MatchString(stdout) {
			t.Errorf("help does not list %s:\n%s", name, stdout)
		}
	}
}

// The real Typst lists its embedded fonts and the fonts of the project.
func TestIntegrationFonts(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [main.md]\nfonts: { ignore_system: true }\n", "main.md": "text\n",
	})
	if err := os.Mkdir(filepath.Join(dir, "fonts"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := run([]string{"fonts", dir}, testVersion)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d\nstderr:\n%s", code, ExitOK, stderr)
	}
	var families []string
	for _, line := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
		if !strings.HasPrefix(line, "  ") {
			families = append(families, line)
		} else if !regexp.MustCompile(`^  (normal|italic) \d{3} 100% \(embedded\)$`).MatchString(line) {
			t.Errorf("unexpected variant line %q", line)
		}
	}
	want := []string{"DejaVu Sans Mono", "Libertinus Serif", "New Computer Modern", "New Computer Modern Math"}
	if !slices.Equal(families, want) {
		t.Errorf("families = %q, want %q", families, want)
	}
	// The base styles use Noto Serif, which Typst does not embed.
	wantOutput(t, stderr, missingFont("Noto Serif", `abstract, .*body, .*`))
}

// notoSerifRegular returns the content of NotoSerif-Regular.ttf, or skips the
// test when the font is not installed. It looks in the same places as
// notoSerifPaths of the internal/emit tests, which this package cannot import.
func notoSerifRegular(t *testing.T) string {
	t.Helper()
	const (
		env     = "PGM_TEST_NOTO_SERIF_DIR"
		regular = "NotoSerif-Regular.ttf"
	)
	set := os.Getenv(env)
	dirs := []string{set}
	if set == "" {
		dirs = []string{
			"/usr/share/fonts", "/usr/local/share/fonts", "/Library/Fonts",
			"/snap/kf6-core24/current/usr/share/fonts/truetype/noto",
		}
		if home, err := os.UserHomeDir(); err == nil {
			dirs = append(dirs, filepath.Join(home, ".fonts"), filepath.Join(home, ".local", "share", "fonts"),
				filepath.Join(home, "Library", "Fonts"))
		}
	}
	found := ""
	for _, dir := range dirs {
		// Unreadable and missing directories are skipped.
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && d.Name() == regular {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return readFile(t, found)
		}
	}
	if set != "" {
		t.Fatalf("%s=%s has no %s", env, set, regular)
	}
	t.Skipf("the font Noto Serif is not installed (%s not found); install it or set %s to its directory", regular, env)
	return ""
}

// A font file in fonts/ of the project is found and embedded by the real Typst
// (R-I18N-5). The control is the same project without the file: there the font
// is missing, so it does not come from the system or from Typst itself.
func TestIntegrationBundledFont(t *testing.T) {
	realTypst(t)
	font := notoSerifRegular(t)
	for _, tc := range []struct {
		name    string
		bundled bool
		stderr  string // regular expression for the whole output
	}{
		{"font file in fonts", true, ``},
		{"control without the file", false,
			`[^\n]+: warning W-FONT-MISSING: [^\n]*(?i:noto serif)[^\n]* \(hint: [^\n]+\)\n`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml":    "language: bg\ncontent: [main.md]\nfonts: { paths: [fonts], ignore_system: true }\n",
				"styles.yml": "styles:\n  body: { font: { family: Noto Serif } }\n",
				"main.md":    "Текст с шрифта на проекта.\n",
			})
			// The directory exists in both cases; only the file differs.
			if err := os.Mkdir(filepath.Join(dir, "fonts"), 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.bundled {
				writeFile(t, filepath.Join(dir, "fonts", "NotoSerif-Regular.ttf"), font)
			}

			wantOutput(t, build(t, ExitOK, dir), tc.stderr)

			pdf := readFile(t, filepath.Join(dir, "build", "document.pdf"))
			var names []string
			for _, m := range regexp.MustCompile(`/FontName\s*/[A-Z]{6}\+([\w-]+)`).FindAllStringSubmatch(pdf, -1) {
				names = append(names, m[1])
			}
			// A font that is only named has a descriptor without a font file.
			files := len(regexp.MustCompile(`/FontFile[23]?\s+\d+\s+\d+\s+R\b`).FindAllString(pdf, -1))
			if len(names) == 0 || files != len(names) {
				t.Errorf("fonts %q and %d embedded font files, want the same number, at least 1", names, files)
			}
			if tc.bundled && !slices.Equal(names, []string{"NotoSerif-Regular"}) {
				t.Errorf("fonts of the PDF = %q, want only NotoSerif-Regular", names)
			}
			if !tc.bundled && strings.Contains(pdf, "NotoSerif") {
				t.Errorf("the PDF has Noto Serif without the font file; its fonts: %q", names)
			}
		})
	}
}

// A listing in an unknown form is an internal error (doc 09).
func TestFontsUnparseableListing(t *testing.T) {
	bin := fakeTypstFonts(t, typst.PinnedTypstVersion, "echo Family; echo '  something else'")
	code, stdout, stderr := run([]string{"fonts", "--typst-path", bin, fontsProject(t, "styles: {}\n")}, testVersion)
	if code != ExitInternal || stdout != "" {
		t.Errorf("exit code = %d, stdout = %q; want %d and nothing", code, stdout, ExitInternal)
	}
	wantOutput(t, stderr, `pgm: internal error: .+\n`)
}

// Two spellings of a missing family give one warning, with the spelling of the
// alphabetically first style (doc 10).
func TestFontsMissingInTwoSpellings(t *testing.T) {
	dir := fontsProject(t, "styles:\n  h5: { font: { family: NO SUCH } }\n  code: { font: { family: No Such } }\n")
	bin := fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)
	code, _, stderr := run([]string{"fonts", "--typst-path", bin, dir}, testVersion)
	if code != ExitOK {
		t.Errorf("exit code = %d, want %d", code, ExitOK)
	}
	wantOutput(t, stderr, missingFont("No Such", "code, h5, h6"))
}

// -h prints the help of the command: a purpose, then the usage (doc 09, Help). All parts are
// compared with doc 09 in TestHelpMatchesDoc.
func TestEnvironmentCommandsHelp(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"fonts", "-h"}, "pgm fonts [--typst-path <file>] [--allow-typst-mismatch] [dir]"},
		{[]string{"doctor", "-h"}, "pgm doctor [--typst-path <file>]"},
		{[]string{"setup", "typst", "-h"}, "pgm setup typst"},
		{[]string{"setup", "-h"}, "pgm setup typst"},
	} {
		help, err := parseHelp(helpOutput(t, tc.args...))
		if err != nil || help.usage != tc.want {
			t.Errorf("%q: usage = %q, want %q; error: %v", tc.args, help.usage, tc.want, err)
		}
	}
}
