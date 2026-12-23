package config

// The structs below mirror pgm.yml, layout.yml and styles.yml (doc 04).
// Every field is a pointer, slice or map so that "unset" stays nil until
// config.Resolve applies defaults and merges templates (INV-CFG-2).
// The yaml tag is the config key; the loader rejects keys without a field.

// PGM is the content of pgm.yml.
type PGM struct {
	Name         *string  `yaml:"name"`
	Title        *string  `yaml:"title"`
	Author       *string  `yaml:"author"`
	Language     *string  `yaml:"language"`
	Template     *string  `yaml:"template"`
	Content      []string `yaml:"content"`
	Bibliography *string  `yaml:"bibliography"`
	Output       *Output  `yaml:"output"`
	Text         *Text    `yaml:"text"`
	Fonts        *Fonts   `yaml:"fonts"`
}

// Output is pgm.yml `output`. PDFStandard nil means plain PDF (R-OUT-2).
type Output struct {
	File        *string `yaml:"file"`
	PDFStandard *string `yaml:"pdf_standard"`
}

// Text is pgm.yml `text`. Hyphenation may only be false in version 1; the
// loader rejects true with E-CFG-VALUE.
type Text struct {
	Hyphenation    *bool   `yaml:"hyphenation"`
	SmartQuotes    *bool   `yaml:"smart_quotes"`
	EdgeProbeExtra *string `yaml:"edge_probe_extra"`
}

// Fonts is pgm.yml `fonts`.
type Fonts struct {
	Paths        []string `yaml:"paths"`
	IgnoreSystem *bool    `yaml:"ignore_system"`
}

// Layout is the content of layout.yml.
type Layout struct {
	Page      *Page      `yaml:"page"`
	Margins   *Margins   `yaml:"margins"`
	Layout    *Offsets   `yaml:"layout"`
	Numbering *Numbering `yaml:"numbering"`
}

// Page is layout.yml `page`.
type Page struct {
	Width  *Length `yaml:"width"`
	Height *Length `yaml:"height"`
}

// Margins is layout.yml `margins`.
type Margins struct {
	Top    *Length `yaml:"top"`
	Bottom *Length `yaml:"bottom"`
	Left   *Length `yaml:"left"`
	Right  *Length `yaml:"right"`
}

// Offsets is layout.yml `layout` (doc 05, "Global offsets").
type Offsets struct {
	IndentStep *Length `yaml:"indent_step"`
}

// Numbering is layout.yml `numbering` (doc 05). It has only the lengths so
// far; the patterns and reset rules are not in the schema yet.
type Numbering struct {
	Heading *HeadingNumbering `yaml:"heading"`
	List    *ListNumbering    `yaml:"list"`
}

// HeadingNumbering is layout.yml `numbering.heading`.
type HeadingNumbering struct {
	Gap      *Length `yaml:"gap"`
	MinWidth *Length `yaml:"min_width"`
}

// ListNumbering is layout.yml `numbering.list`.
type ListNumbering struct {
	Gap            *Length `yaml:"gap"`
	MarkerMinWidth *Length `yaml:"marker_min_width"`
}

// Styles is the content of styles.yml. Keys are style names; user-defined
// names are allowed next to the built-in ones.
type Styles struct {
	Styles map[string]*Style `yaml:"styles"`

	// positions holds where the file sets each key (see stylePositions). It
	// is nil for styles built in code.
	positions map[string]map[string]Position
}

// Style is one entry of styles.yml `styles`.
type Style struct {
	Kind         *string  `yaml:"kind"`
	BasedOn      *string  `yaml:"based_on"`
	Font         *Font    `yaml:"font"`
	Bold         *bool    `yaml:"bold"`
	Italic       *bool    `yaml:"italic"`
	Underline    *bool    `yaml:"underline"`
	Align        *string  `yaml:"align"`
	Valign       *string  `yaml:"valign"`
	Spacing      *Spacing `yaml:"spacing"`
	LineGap      *Length  `yaml:"line_gap"`
	TabSize      *Length  `yaml:"tab_size"`
	KeepWithNext *bool    `yaml:"keep_with_next"`
	KeepTogether *bool    `yaml:"keep_together"`
	Border       *Border  `yaml:"border"`
	Padding      *Length  `yaml:"padding"`
}

// Font is a style's `font`. Background nil means no background.
type Font struct {
	Family     *string `yaml:"family"`
	Size       *Length `yaml:"size"`
	Color      *Color  `yaml:"color"`
	Background *Color  `yaml:"background"`
}

// Spacing is a style's `spacing` (doc 04, Spacing model).
type Spacing struct {
	BeforeSame  *Length `yaml:"before_same"`
	BeforeOther *Length `yaml:"before_other"`
	AfterSame   *Length `yaml:"after_same"`
	AfterOther  *Length `yaml:"after_other"`
}

// Border is a box style's `border`.
type Border struct {
	Width *Length `yaml:"width"`
}
