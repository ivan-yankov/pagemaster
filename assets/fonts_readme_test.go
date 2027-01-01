package assets

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The form of fonts/README.md: one table with these columns and one row per file, the licence
// files too. File is relative to assets/fonts/, with "/".
const (
	readmeHeader = "| File | Version | Source URL | SHA-256 |"
	readmeRule   = "|---|---|---|---|"
)

var readmeRow = regexp.MustCompile("^\\| `([^`|]+)` \\| ([^|]+) \\| ([^|]+) \\| `([^`|]+)` \\|$")

var (
	versionText = regexp.MustCompile(`[0-9]`)
	sourceURL   = regexp.MustCompile(`^https://[^\s/]+/\S+$`)
)

type readmeEntry struct{ version, url, sum string }

// parseFontReadme returns the rows of the table by file.
func parseFontReadme(text string) (map[string]readmeEntry, error) {
	lines := strings.Split(text, "\n")
	at := slices.Index(lines, readmeHeader)
	if at < 0 {
		return nil, fmt.Errorf("no line %q", readmeHeader)
	}
	if at+1 >= len(lines) || lines[at+1] != readmeRule {
		return nil, fmt.Errorf("line %d: want %q", at+2, readmeRule)
	}
	if slices.Contains(lines[at+1:], readmeHeader) {
		return nil, fmt.Errorf("more than one table with the files")
	}
	out := map[string]readmeEntry{}
	for i := at + 2; i < len(lines) && strings.HasPrefix(lines[i], "|"); i++ {
		m := readmeRow.FindStringSubmatch(lines[i])
		if m == nil {
			return nil, fmt.Errorf("line %d: not a valid row: %s", i+1, lines[i])
		}
		if _, ok := out[m[1]]; ok {
			return nil, fmt.Errorf("line %d: a second row for %s", i+1, m[1])
		}
		out[m[1]] = readmeEntry{version: strings.TrimSpace(m[2]), url: strings.TrimSpace(m[3]), sum: m[4]}
	}
	return out, nil
}

// Acceptance, test (b): the README has the SHA-256, a version and a source URL of every file, and
// no file that is missing. Liberation is 2.x, because 1.x has another licence.
func TestFontLibraryReadme(t *testing.T) {
	files := filesBelow(t, libraryFS(t))
	readme, ok := files["README.md"]
	if !ok {
		t.Fatal("assets/fonts/README.md is missing")
	}
	delete(files, "README.md")
	if len(files) == 0 {
		t.Fatal("the library has no files")
	}
	entries, err := parseFontReadme(string(readme))
	if err != nil {
		t.Fatalf("assets/fonts/README.md: %v", err)
	}
	for name, data := range files {
		e, ok := entries[name]
		if !ok {
			t.Errorf("the README does not list %s", name)
			continue
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(data)); e.sum != sum {
			t.Errorf("%s: the README has the SHA-256 %s, the file has %s", name, e.sum, sum)
		}
	}
	for name, e := range entries {
		if _, ok := files[name]; !ok {
			t.Errorf("the README lists %s, which does not exist", name)
		}
		if !versionText.MatchString(e.version) {
			t.Errorf("%s: %q is not a version", name, e.version)
		}
		if !sourceURL.MatchString(e.url) {
			t.Errorf("%s: %q is not an https URL", name, e.url)
		}
		if strings.HasPrefix(name, "Liberation") && !strings.HasPrefix(e.version, "2.") {
			t.Errorf("%s: version %s, want 2.x", name, e.version)
		}
	}
}

func TestParseFontReadme(t *testing.T) {
	const head = "# Fonts\n\n" + readmeHeader + "\n" + readmeRule + "\n"
	const row = "| `A/a.ttf` | 1.0 | https://example.org/a.zip | `00ff` |\n"
	got, err := parseFontReadme(head + row + "\nText.\n")
	if want := (readmeEntry{"1.0", "https://example.org/a.zip", "00ff"}); err != nil || len(got) != 1 || got["A/a.ttf"] != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	for name, text := range map[string]string{
		"no table":     "# Fonts\n",
		"no rule":      readmeHeader + "\n" + row,
		"two rows":     head + row + row,
		"two tables":   head + row + "\n" + head + row,
		"no version":   head + "| `A/a.ttf` |  | https://example.org/a.zip | `00ff` |\n",
		"missing cell": head + "| `A/a.ttf` | 1.0 | `00ff` |\n",
	} {
		if got, err := parseFontReadme(text); err == nil {
			t.Errorf("%s: got %+v, want an error", name, got)
		}
	}
}
