package numbering

import "fmt"

// CodeLevel is the error code of a numbered heading deeper than the
// configured levels (INV-NUM-13).
const CodeLevel = "E-NUM-LEVEL"

// Reset is the reset rule of an element counter (config key reset_on).
type Reset string

// Reset rules (INV-NUM-2).
const (
	ResetH1    Reset = "h1"    // at each numbered level-1 heading and appendix start
	ResetNever Reset = "never" // document-global
)

// Valid reports whether r is one of the reset rules.
func (r Reset) Valid() bool {
	return r == ResetH1 || r == ResetNever
}

// Element is the numbering of one element kind, e.g. equation or figure.
type Element struct {
	Pattern Pattern
	ResetOn Reset
}

// Config is the parsed numbering configuration of a State.
type Config struct {
	Headings []Pattern // Headings[k-1] is the pattern of level k
	Appendix Pattern   // level-1 headings inside the appendix
	Elements map[string]Element
}

// State holds the counters while a document is walked in order. Use one
// State per walk; it is not safe for concurrent use.
type State struct {
	main     patterns
	appendix patterns
	resetOn  map[string]Reset

	inAppendix bool
	headings   [MaxLevel]int
	elements   map[string]int
}

// patterns are the patterns in force in one part of the document.
type patterns struct {
	headings []Pattern
	elements map[string]Pattern
}

// New returns a State at the document start. It fails when cfg has more than
// six heading levels, an unknown reset rule, or an appendix pattern without
// {n}, which would leave the style of the appendix number undefined.
func New(cfg Config) (*State, error) {
	if len(cfg.Headings) > MaxLevel {
		return nil, fmt.Errorf("numbering: %d heading levels, at most %d are supported", len(cfg.Headings), MaxLevel)
	}
	h1Style, ok := cfg.Appendix.ownStyle()
	if !ok {
		return nil, fmt.Errorf("numbering: the appendix pattern has no {n} token")
	}
	s := &State{
		main:     patterns{elements: map[string]Pattern{}},
		appendix: patterns{elements: map[string]Pattern{}},
		resetOn:  map[string]Reset{},
		elements: map[string]int{},
	}
	// INV-NUM-3: inside the appendix the {n} style of the appendix pattern
	// replaces the style of every {h1}.
	for i, p := range cfg.Headings {
		s.main.headings = append(s.main.headings, p)
		if i == 0 {
			p = cfg.Appendix
		}
		s.appendix.headings = append(s.appendix.headings, p.withH1Style(h1Style))
	}
	for kind, e := range cfg.Elements {
		if !e.ResetOn.Valid() {
			return nil, fmt.Errorf("numbering: %s: unknown reset rule %q: want %s or %s", kind, e.ResetOn, ResetH1, ResetNever)
		}
		s.main.elements[kind] = e.Pattern
		s.appendix.elements[kind] = e.Pattern.withH1Style(h1Style)
		s.resetOn[kind] = e.ResetOn
	}
	return s, nil
}

// Heading counts a numbered heading and returns its displayed number
// (INV-NUM-1). An unnumbered heading ({-}), at any level, has the number ""
// and changes no heading or element counter (INV-NUM-1, INV-NUM-2). A
// numbered heading of a level without a pattern is an E-NUM-LEVEL error and
// leaves the counters unchanged; the caller adds the source position.
func (s *State) Heading(level int, unnumbered bool) (string, error) {
	if unnumbered {
		return "", nil // before the level check: INV-NUM-13 covers numbered headings only
	}
	levels := s.current().headings
	if level < 1 || level > len(levels) {
		return "", fmt.Errorf("%s: no numbering pattern for heading level %d: numbering.heading.levels defines %d level(s)",
			CodeLevel, level, len(levels))
	}
	s.headings[level-1]++
	clear(s.headings[level:])
	if level == 1 {
		s.resetElements()
	}
	return levels[level-1].Format(Values{H: s.headings, N: s.headings[level-1]}), nil
}

// StartAppendix switches to appendix numbering (INV-NUM-3): the heading
// counters start again and elements with ResetH1 are reset.
func (s *State) StartAppendix() {
	s.inAppendix = true
	s.headings = [MaxLevel]int{}
	s.resetElements()
}

// Element counts an element of the given kind and returns its displayed
// number. An unnumbered element ({-}) is not counted and has the number ""
// (INV-NUM-5). A kind that is not in the config is an error.
func (s *State) Element(kind string, unnumbered bool) (string, error) {
	p, ok := s.current().elements[kind]
	if !ok {
		return "", fmt.Errorf("numbering: unknown element kind %q", kind)
	}
	if unnumbered {
		return "", nil
	}
	s.elements[kind]++
	return p.Format(Values{H: s.headings, N: s.elements[kind]}), nil
}

func (s *State) current() patterns {
	if s.inAppendix {
		return s.appendix
	}
	return s.main
}

func (s *State) resetElements() {
	for kind, r := range s.resetOn {
		if r == ResetH1 {
			s.elements[kind] = 0
		}
	}
}
