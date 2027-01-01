package config

// The structs below mirror pgm.yml, layout.yml and styles.yml (doc 04).
// Every field is a pointer, slice or map so that "unset" stays nil until
// config.Resolve applies defaults and merges templates (INV-CFG-2).
// The yaml tag is the config key; the loader rejects keys without a field.

// PGM is the content of pgm.yml. Title, Subtitle, Author, Date and Keywords are
// the document metadata (doc 04, Document metadata).
type PGM struct {
	Name         *string  `yaml:"name"`
	Title        *string  `yaml:"title"`
	Subtitle     *string  `yaml:"subtitle"`
	Author       []string `yaml:"author"`
	Date         *string  `yaml:"date"`
	Keywords     []string `yaml:"keywords"`
	Language     *string  `yaml:"language"`
	Template     *string  `yaml:"template"`
	Content      []string `yaml:"content"`
	Bibliography *string  `yaml:"bibliography"`
	// BibliographyStyle is a built-in Typst style name, or a path when it ends in
	// .csl (doc 07).
	BibliographyStyle *string `yaml:"bibliography_style"`
	Output            *Output `yaml:"output"`
	Text              *Text   `yaml:"text"`
	Fonts             *Fonts  `yaml:"fonts"`
}

// Output is pgm.yml `output`. PDFStandard is one of the values in
// checkPDFStandard; nil means plain PDF (R-OUT-2).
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
	Refs      *Refs      `yaml:"refs"`

	// stylePositions holds where the file sets layout.header.style and
	// layout.footer.style, by key. It is nil when the file sets neither, and for
	// layouts built in code.
	stylePositions map[string]Position

	// pagePositions holds where the file sets the page size, the margins and the
	// columns of each page layout. It is nil for layouts built in code.
	pagePositions map[pageKey]Position
}

// Page is layout.yml `page`. A size name in the file is stored as its width and
// height (doc 06, "Page size").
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

// Offsets is layout.yml `layout`: the offsets (doc 05, "Global offsets"), the
// columns, the header and footer, the page numbering, the named page layouts,
// the heading levels that start a page, the table of contents and the title
// pages (doc 06).
type Offsets struct {
	Columns       *int                   `yaml:"columns"`
	IndentStep    *Length                `yaml:"indent_step"`
	ScopeIndent   *bool                  `yaml:"scope_indent"`
	Header        *HeaderFooter          `yaml:"header"`
	Footer        *HeaderFooter          `yaml:"footer"`
	PageNumbering *PageNumbering         `yaml:"page_numbering"`
	PageLayouts   map[string]*PageLayout `yaml:"page_layouts"`
	// PageStartLevels are levels from 1 to 6 in any order. The empty list switches
	// the setting off and differs from nil, which is unset.
	PageStartLevels []int      `yaml:"page_start_levels"`
	TOC             *TOC       `yaml:"toc"`
	TitlePage       *TitlePage `yaml:"titlepage"`
}

// HeaderFooter is layout.yml `layout.header` or `layout.footer` (doc 06). The
// texts are kept as written; Resolved has them parsed. FirstPage is "none" or
// "same".
type HeaderFooter struct {
	Left      *string `yaml:"left"`
	Center    *string `yaml:"center"`
	Right     *string `yaml:"right"`
	Style     *string `yaml:"style"`
	FirstPage *string `yaml:"first_page"`
}

// PageNumbering is layout.yml `layout.page_numbering` (doc 06). Format is
// "arabic" or "roman" (upper-case), Start is 1 or more.
type PageNumbering struct {
	Format *string `yaml:"format"`
	Start  *int    `yaml:"start"`
}

// PageLayout is one entry of layout.yml `layout.page_layouts` (doc 06, "Page
// layouts"). In Resolved every value is set; those that the entry leaves out
// are the document's own.
type PageLayout struct {
	Columns *int     `yaml:"columns"`
	Page    *Page    `yaml:"page"`
	Margins *Margins `yaml:"margins"`
}

// TOC is layout.yml `layout.toc` (doc 06). Depth is 1 to 3, Leader is "dots" or
// "none".
type TOC struct {
	Depth  *int    `yaml:"depth"`
	Leader *string `yaml:"leader"`
}

// TitlePage is layout.yml `layout.titlepage` (doc 06). Counts tells whether title
// pages use page numbers.
type TitlePage struct {
	Counts *bool `yaml:"counts"`
}

// Numbering is layout.yml `numbering` (doc 05). Patterns and reset rules are
// kept as written; Resolved has them parsed.
type Numbering struct {
	Heading  *HeadingNumbering   `yaml:"heading"`
	Appendix *AppendixNumbering  `yaml:"appendix"`
	Equation *EquationNumbering  `yaml:"equation"`
	Figure   *CaptionedNumbering `yaml:"figure"`
	Table    *CaptionedNumbering `yaml:"table"`
	Scheme   *CaptionedNumbering `yaml:"scheme"`
	List     *ListNumbering      `yaml:"list"`
}

// HeadingNumbering is layout.yml `numbering.heading`. Enabled false switches off
// the numbers of the headings outside the appendix (INV-NUM-1);
// resolve.Result.Unnumbered tells which headings have none.
// Levels[k-1] is the pattern of level k; an empty list defines no levels and
// differs from nil, which is unset (INV-NUM-13).
type HeadingNumbering struct {
	Enabled  *bool    `yaml:"enabled"`
	Levels   []string `yaml:"levels"`
	Gap      *Length  `yaml:"gap"`
	MinWidth *Length  `yaml:"min_width"`
}

// AppendixNumbering is layout.yml `numbering.appendix`.
type AppendixNumbering struct {
	Pattern *string `yaml:"pattern"`
}

// EquationNumbering is layout.yml `numbering.equation`.
type EquationNumbering struct {
	Pattern *string `yaml:"pattern"`
	ResetOn *string `yaml:"reset_on"`
}

// CaptionedNumbering is layout.yml `numbering.figure`, `numbering.table` and
// `numbering.scheme`. CaptionSep is literal text.
type CaptionedNumbering struct {
	Pattern    *string `yaml:"pattern"`
	ResetOn    *string `yaml:"reset_on"`
	CaptionSep *string `yaml:"caption_sep"`
}

// ListNumbering is layout.yml `numbering.list`. Ordered holds patterns,
// Bullets literal text, both per nesting level.
type ListNumbering struct {
	Ordered        []string `yaml:"ordered"`
	Bullets        []string `yaml:"bullets"`
	Gap            *Length  `yaml:"gap"`
	MarkerMinWidth *Length  `yaml:"marker_min_width"`
}

// Refs is layout.yml `refs`: the format of the references to each kind of
// element (doc 05), as written; Resolved has them parsed.
type Refs struct {
	Heading  *string `yaml:"heading"`
	Appendix *string `yaml:"appendix"`
	Equation *string `yaml:"equation"`
	Figure   *string `yaml:"figure"`
	Table    *string `yaml:"table"`
	Scheme   *string `yaml:"scheme"`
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
