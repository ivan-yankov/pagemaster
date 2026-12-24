package emit

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// emphasis is a set of inline emphasis. The values are also in probeLibrary.
type emphasis int

const (
	italic emphasis = 1 << iota
	bold
	underlined
)

// styledWriter collects text with its emphasis as one string, so that two
// texts can be compared: where the emphasis changes there is a mark, the
// private-use character U+E000 plus the emphasis. Plain text has no marks, and
// how the calls are nested does not matter.
type styledWriter struct {
	b       strings.Builder
	current emphasis
	space   bool // the last character is white space
}

func (w *styledWriter) write(r rune, st emphasis) {
	if st != w.current {
		w.b.WriteRune(0xE000 + rune(st))
		w.current = st
	}
	w.b.WriteRune(r)
	w.space = spaces.MatchString(string(r))
}

func (w *styledWriter) writeString(s string, st emphasis) {
	for _, r := range s {
		w.write(r, st)
	}
}

func (w *styledWriter) String() string { return w.b.String() }

// part is a piece of text with its emphasis.
type part struct {
	st   emphasis
	text string
}

func plain(s string) part { return part{0, s} }

// markedText returns the parts in the form of styledWriter.
func markedText(parts ...part) string {
	var w styledWriter
	for _, p := range parts {
		w.writeString(p.text, p.st)
	}
	return w.String()
}

var (
	// emphasisCall starts a direct call in markup (doc 08, Emission rules).
	emphasisCall = regexp.MustCompile(`^#\(*(text|underline)[(\[]`)
	emphasisName = regexp.MustCompile(`^(text|underline)`)
	emphasisArg  = regexp.MustCompile(`^(weight|style):\s*"(\w+)"`)
	codeSpace    = regexp.MustCompile(`^\s*`)
	// continued is what Typst reads as a part of the call before it.
	continued = regexp.MustCompile(`^(\(|\[|\.[\p{L}_])`)
)

// readEmphasis reads an embedded call at the `#` that starts s, with the `;`
// that may end it. It accepts any way to write the calls of doc 08: with the
// text in brackets or as an argument, and in parentheses.
func readEmphasis(w *styledWriter, s string, st emphasis) (n int, err error) {
	n, err = readCall(w, s[1:], st)
	n++
	if err != nil {
		return n, err
	}
	switch {
	case continued.MatchString(s[n:]):
		return n, fmt.Errorf("the text continues the call at %.20q", s[n:])
	case strings.HasPrefix(s[n:], ";"):
		n++
	}
	return n, nil
}

// readCall reads one call or content block in code.
func readCall(w *styledWriter, s string, st emphasis) (n int, err error) {
	skip := func() { n += len(codeSpace.FindString(s[n:])) }
	content := func(st emphasis) error { // at a `[`
		size, err := readStyled(w, s[n+1:], st)
		n += size + 2
		return err
	}
	if strings.HasPrefix(s, "(") {
		n = 1
		skip()
		size, err := readCall(w, s[n:], st)
		if n += size; err != nil {
			return n, err
		}
		skip()
		if !strings.HasPrefix(s[n:], ")") {
			return n, fmt.Errorf("no closing parenthesis at %.20q", s[n:])
		}
		return n + 1, nil
	}
	if strings.HasPrefix(s, "[") {
		err = content(st)
		return n, err
	}
	name := emphasisName.FindString(s)
	if name == "" {
		return n, fmt.Errorf("unexpected code at %.20q", s)
	}
	if name == "underline" {
		st |= underlined
	}
	n = len(name)
	bodies := 0
	if strings.HasPrefix(s[n:], "(") {
		n++
		for skip(); !strings.HasPrefix(s[n:], ")"); skip() {
			if m := emphasisArg.FindStringSubmatch(s[n:]); m != nil && name == "text" && bodies == 0 {
				switch m[1] + " " + m[2] {
				case "weight bold":
					st |= bold
				case "style italic":
					st |= italic
				default:
					return n, fmt.Errorf("unexpected argument at %.20q", s[n:])
				}
				n += len(m[0])
			} else {
				size, err := readCall(w, s[n:], st)
				if n += size; err != nil {
					return n, err
				}
				bodies++
			}
			skip()
			if strings.HasPrefix(s[n:], ",") {
				n++
			} else if !strings.HasPrefix(s[n:], ")") {
				return n, fmt.Errorf("unexpected argument at %.20q", s[n:])
			}
		}
		n++
	}
	for strings.HasPrefix(s[n:], "[") {
		if err := content(st); err != nil {
			return n, err
		}
		bodies++
	}
	if bodies != 1 {
		return n, fmt.Errorf("%d texts in one call of %s", bodies, name)
	}
	return n, nil
}

// The reader must not depend on how the emitter writes the calls.
func TestReadEmphasis(t *testing.T) {
	want := markedText(plain("a "), part{bold, "b"}, part{bold | italic, " c"}, plain("(d"))
	for _, s := range []string{
		`a #text(weight: "bold")[b#text(style: "italic")[ c]];(d`,
		`a #(text(weight: "bold")[b#text(style: "italic", [ c])]);(d`,
		`a #text(weight: "bold", [b#text(style: "italic")[ c];]);\(d`,
		`a #text(weight: "bold")[b]#text(style: "italic", text(weight: "bold")[ c])\(d`,
	} {
		if got, _, err := readMarkup(s + "]"); err != nil || got != want {
			t.Errorf("readMarkup(%q) = %q, %v; want %q", s, got, err, want)
		}
	}
	if got, _, err := readMarkup(`#underline[a] b]`); err != nil || got != markedText(part{underlined, "a"}, plain(" b")) {
		t.Errorf("underline: %q, %v", got, err)
	}
}
