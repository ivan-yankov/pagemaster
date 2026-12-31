# 03. Source format (Markdown dialect)

Base: CommonMark via goldmark, restricted as listed under "CommonMark constructs not in the dialect", plus the extensions below. Implementation lives in `internal/md`.

A content file must be valid UTF-8; otherwise it is the error `E-PRJ-ENCODING` and no content file is parsed (doc 04, Encoding of referenced files). A UTF-8 byte order mark at the start of a content file is ignored; line and column positions are counted as if it were not there. Anywhere else, U+FEFF is an ordinary character, with one exception: directly after the opening `---` line of front matter, at the start of the YAML block, the YAML reader ignores it without an error.

A lone carriage return (not followed by a line feed) is not a line end; it is an ordinary character, also inside the args of a directive. The one exception is the end of a `//` comment in math (see Math capture rules).

## Dialect rules

- INV-SRC-1: Indented code blocks are disabled (a leading tab or spaces never makes code). Code is fenced only.
- INV-SRC-2: Leading whitespace of a paragraph is not significant, except that a paragraph whose first source line has leading whitespace ending in a TAB gets the first-line-indent flag (one `tab_size`, R-NUM-9 example). Leading whitespace is counted from the line start, or from after the enclosing blockquote markers (`>` and one optional space). A TAB directly after `>` (`>\tx`) is leading whitespace and sets the flag, like `> \tx`; it is not swallowed as the optional space. The same whitespace may also place the paragraph inside a list item (containment); both effects apply. A TAB reaches column 4, so after a list item whose content column is at most 4 (`- a`, `10. a`) a TAB paragraph is always inside the item: a top-level indented paragraph cannot directly follow such a list. A paragraph that is the first block of a list item never gets the flag, whether it starts on the marker line or on a line below it: it is the text of the item, drawn next to the marker, and the whitespace before it only separates it from the marker or places it inside the item. A later paragraph of the item can get the flag, also when the first block is not a paragraph. Spaces alone never set the flag. Tab is optional.
- INV-SRC-3: Whitespace indentation of list items and sub-points never changes rendered offsets (only nesting does, and nesting is read from structure).
- INV-SRC-4: The list marker character in source (`1.` vs `1)`, `-` vs `*` vs `+`) has no meaning. Two lists of the same kind (ordered or bullet) that are adjacent siblings, with no other block between them, are one list. The later items continue its numbering, and their typed numbers are ignored, exactly as within one list. An ordered list and a bullet list stay separate; configuration decides rendering. Tight and loose lists (blank lines between items) are not distinguished: the IR does not record it and it never changes rendering; spacing comes from the styles.
- INV-SRC-5: Text is never interpreted as Typst markup. Only math content and explicit raw Typst blocks reach Typst unescaped.
- INV-SRC-8: Leading whitespace before a block marker (`-`, `*`, `+`, `N.`, `N)`, `#`, `>`, a code fence, a div fence `:::`, a block directive `{name}`, display math `$$`, a figure `![`, a table row `|`, a table caption `:` followed by whitespace or the line end, a footnote definition `[^...]:`) is not significant: the marker opens its block at any indentation. An indented list marker interrupts a paragraph like an unindented one (`para` then `    - a` opens a list, no lazy continuation); as in CommonMark, an ordered marker other than 1 (`2. a`) or an empty item does not interrupt a paragraph. Exception: in a line of three or more `*`, or three or more `-`, separated by spaces or tabs (`* * *`), the characters are literal text, not list markers (see CommonMark constructs not in the dialect). A line of only backticks or tildes (the character of the opening fence), at least as long as the opening fence, closes a code block at any indentation. From each content line of a fenced block, ordinary code and raw Typst alike, as many columns of leading whitespace are removed as the opening fence has inside its container. A TAB counts to the next tab stop, and a partly removed TAB leaves spaces; a line with less indentation loses all of it. Whitespace decides only containment (CommonMark: a line belongs to a list item when it is indented at least to the item's content column). A block other than a paragraph never gets the first-line-indent flag.
- INV-SRC-9: The markers below always form their element or are an error; they are never printed silently as text. A backslash before the first character makes the marker literal; an emphasis marker needs a backslash before each of its characters. Inside a code block or display math, both forms are content. Inside inline code or inline math, the running-text forms are content. A line-start form always starts its block, even if inline code or math is open on the line before: blocks are read before inline content, so the open `$` or backtick stays literal text.
  - At the start of a line, after optional whitespace: `![`, `|`, `[^...]:`, and `:` followed by whitespace or the line end.
  - In running text: `![`, `[^`, `[@`, `{@`, and emphasis markers. An emphasis marker is a run of `*` or a run of `_` that can open or close emphasis; a run that can do neither is not a marker but literal text (see Emphasis markers).
  - In running text: `]{`, when the `]` matches an earlier `[` in the same block that can open an index term, and `{@` does not follow (see Index terms). A backslash before the `[`, the `]` or the `{` makes it literal.
  - `![^` and `![@` are not images: the `!` is text, and the footnote or citation follows. A line that starts with `![^` or `![@` is paragraph text.

### Reading the INV-SRC-9 markers

- The line-start forms interrupt a paragraph and are never lazy continuation lines. No blank line is needed before them, and they open directly after a container marker (`- | a |`), including `[^...]:` (see Footnotes). Containment follows INV-SRC-8.
- Inline code, math, footnote references, citations and cross-references are read before emphasis. Whichever opens first, reading left to right, wins.
- An invalid inline `![`, `[^`, `[@` or `{@` is reported at its first character. Those characters stay in the IR as literal text, and reading continues after them. The `[` of such a marker does not open an index term, so `![x]{.idx}` in running text gives only `E-SRC-FIGURE`. For `]{` see Index terms.

### Emphasis markers

- A run is one or more adjacent `*`, or one or more adjacent `_`, without a backslash before them. The CommonMark flanking rules decide whether it can open or close emphasis, and the CommonMark rules pair the runs.
- A run that can open or close emphasis, but has characters left without a partner in its block, is the error `E-SRC-EMPHASIS` (INV-SRC-9). There are no exceptions, for example for `*` between digits or `_` in a URL. A run that can do neither is literal text.
- A marker cannot be closed in another block. Each table cell, caption, footnote definition and index term counts as a block of its own here.

| Source | Result |
|---|---|
| `*a`, `**a`, `_a`, `__a`, `*args`, `_name` | error at column 1 |
| `a*`, `a**`, `5*3` | error at column 2 |
| `https://x.org/_a` | error at column 15 |
| `**a*` | error at column 1, for one `*`; the rest is italic `a` |
| `*a**` | error at column 4, for one `*`; the rest is italic `a` |
| `5 * 3`, a lone `*` or `**` between spaces, `** a **` | literal |
| `a_b`, `snake__case`, `snake__case__name` | literal |
| `***`, `* * *`, `** *` on a line of their own | literal (see CommonMark constructs not in the dialect) |

- Position: the first character left without a partner, also for a closing marker. At most one error is reported per run.
- Message: `emphasis marker "<characters>" has no partner in this block`, where `<characters>` are only the characters left without a partner (`*` for `**a*`).
- Hint, always the same: `add the matching marker, or write a backslash before each character for literal text`.
- The characters left without a partner stay in the IR as literal text, and reading continues.
- `\*` and `\_` are literal, so a literal `**` is written `\*\*`. In `\**a` the second `*` is still a marker, and an error.
- The characters of a valid attribute set are not content: they are never emphasis markers and cannot close one (`# T {#sec:a_}` has no error).
- Where another rule calls source that is not recognised as a construct literal or ordinary text, its emphasis markers are still read: `<https://x.org/_a>` and `# T {#sec:_a b}` give `E-SRC-EMPHASIS`. The exception is a figure line that cannot be read (see Figures).

### Hard line breaks

A line end inside a paragraph is a soft break, which prints as a space, or a hard break, which starts a new line in the PDF (D-62). A hard break has two forms, directly before the line end (LF or CRLF):

- two or more spaces;
- one backslash that is not itself escaped.

| Before the line end | Result |
|---|---|
| `a`, or `a` and one space | soft break |
| `a` and two or more spaces | one hard break |
| `a\` | hard break |
| `a\\` | a literal backslash and a soft break |
| `a\` and one space | a literal backslash and a soft break |
| `a` and a TAB, or `a`, two spaces and a TAB | soft break: only the spaces directly before the line end count |
| `a`, a TAB and two spaces | hard break |

- At the end of a paragraph neither form is a break: trailing spaces are dropped, and a backslash is literal text. This also holds when the next line starts another block.
- Inside inline code, inline math and citations the line end follows the rules of that element and is never a hard break.
- Inside an index term a hard break is allowed (see Index terms).
- Position: the first space of the run of spaces directly before the line end, or the backslash. It is the same for LF and CRLF.

### Words wider than the line

In paragraphs, list items, captions, footnotes and table cells, a word that is wider than the available width is broken, so that it stays inside its line, column or cell (D-72). This includes inline code in these places. The available width is that of a full line of the text: in a list item from `text_x` (doc 05, Layout model), in a table the width of the cell without its padding.

- A word is the text between two places where Typst can break a line by itself. Emphasis or inline code inside it does not divide it. A formula, cross-reference or citation joined to the text is part of the word, and its width counts, unless Typst breaks the line next to it. Typst breaks at spaces and, for example, after `-`, `/`, `?` and an en dash, but not at `_`, `.`, `=`, `+`, `&` or a no-break space. In a text with `://` or `www.` it also breaks after `.`, `_`, `=`, `&` and `#`, and between letters and digits (`spike/066-long-words/out/own-breaks.txt`).
- A word that is too wide starts on the current line and fills it. It can break after any character, but never between a letter and its combining mark.
- The break shows no hyphen and adds no characters to the text of the PDF.
- A word that fits on a line of its own is never broken: if it does not fit on the rest of the current line, it moves to the next line whole, and the output is the same as without this rule.

Known limits:

- Formulas, cross-references and citations are never broken. In a word that is too wide, a break can stand directly before or after one. One that is wider than its line or cell by itself sticks out.
- In a word that is too wide there is no break directly next to a quotation mark, nor between the word and the mark of its footnote.
- Typst sets the widths of the table columns before words are broken, so a word in a cell can break although another column has room to spare.
- Characters such as `.`, `_` or `=` are not preferred as places for the break.
- Inside a broken word there is no kerning and there are no ligatures.
- As in all text, a full stop or comma at the end of a line can extend up to about 2.2pt past the right edge.
- In two cases Typst joins two words, but `pgm` still sees them as two, so together they can stick out: a word joiner (U+2060) directly after a space, and a space before the mark of a footnote with more text directly after the mark (`word [^n]more`), where Typst removes the space.
- A word that still does not fit gives no message.
- Not covered: headings, the table of contents, the lists of figures and tables, the index, the bibliography, headers and footers, and code blocks. A word that is too wide sticks out there.

### CommonMark constructs not in the dialect

The following are not recognised; their source characters stay literal text (escaped, INV-SRC-5): thematic breaks (`---`, `***`, `* * *`; use `{pagebreak}` for structure), setext headings (a line of `===` or `---` under text; the line is ordinary text and continues an open paragraph), HTML blocks and inline HTML (use a `{=typst}` block), links `[t](url)` and `[t][ref]`, autolinks `<https://..>`, link reference definitions. Images `![..](..)` exist only as figures, each on a line of its own; an image in running text is an error (see Figures). Indented code blocks: see INV-SRC-1. Backslash escapes and entity references work as in CommonMark.

A line whose content is three or more `*`, or three or more `-`, separated by spaces or tabs (all the same character, optional whitespace around them) is literal text, not list markers:

- It behaves like a `---` line: it continues an open paragraph, also as a lazy continuation line (`- a` then `* * *`, or `> a` then `- - -`); otherwise it starts a paragraph.
- Directly after a container marker, the rest of the line is judged the same way: `- * * *` is an item with the literal text `* * *`, and `> * * *` is a paragraph in the blockquote; the same holds after `[^id]:`. A line that has the form as a whole (`- - - -`) is literal text as a whole.
- `- - a`, `* a` and `- -` (only two) are still lists.
- Every character must be separated from the next by at least one space or tab. A line where only some are separated is read by the usual rules: `- ---` is a list item with the text `---`, and `** *` is ordinary text.

## Front matter

Optional YAML block at the top of the first content file. It has no allowed key (D-65). The block is still recognised, so that each key gets a precise message, for example in a file written for another tool. The document metadata `title`, `subtitle`, `author`, `date` and `keywords` is set only in `pgm.yml` (doc 04, Document metadata; D-52); the PDF metadata and the header/footer placeholders come from there. Title page and abstract are written in Markdown, as `::: {.titlepage}` and `::: {.abstract}` divs (see Fenced divs).

- A content file whose first line is `---` starts with a front matter block. The `---` stands at the first column (after an optional byte order mark); only spaces or tabs may follow it. The block ends at the next line of the same form. `...` does not close it, and an indented `---` is not a delimiter. Line ends may be LF or CRLF. For literal text write `\---`. A `---` on any later line does not open front matter.
- Front matter is allowed only in the first content file. The following errors are `E-SRC-FRONT-MATTER`:
  - A block in a later file: at its opening `---`. Its content is not read or checked; the text after the block is read normally.
  - A block that is not closed: at its opening `---`, the only error for that file; nothing else in the file is read.
  - Invalid YAML, or more than one YAML document: position is the line only. For some structural errors (an unclosed `[`, a `- c` line inside a mapping) it is the line where the enclosing list or mapping starts.
  - Content that is not a mapping (also a block holding only `~`): at that content.
  - A repeated key that is a scalar, whether rejected or unknown: at each repeat. The first occurrence gets its own error or warning (next rules), and the other keys are still read. Message: `repeated front matter key "<key>", first set at line <n>`. Hint, for every key: `remove all entries of this key`.
- An empty block, or one with only YAML comments, is allowed and gives no message.
- The keys `abstract`, `title`, `subtitle`, `author`, `date` and `keywords` are rejected. Each is the error `E-SRC-FRONTMATTER-KEY`, reported at the key:
  - Message: `front matter key "<key>" is not allowed`.
  - Hint for `abstract`: `remove it here and write the text in a "::: {.abstract}" div`.
  - Hint for the other five: `remove it here and set it in pgm.yml`. The error is the same when `pgm.yml` sets the same value, another value or none.
  - The value is not checked: a null value, a list or a multi-line text gives only this error.
- Any other key is unknown and gives the warning `W-SRC-UNKNOWN-KEY`, reported at the key; its value is ignored. Message: `unknown front matter key "<key>" is ignored`. Hint, for every unknown key: `front matter has no keys; set the document metadata in pgm.yml`. There is no "did you mean", also for a key that looks like a rejected one (`abstrakt`, `titel`).
  - A key that is itself a list or a mapping (`[a]: b`, `? {a: 1}`) is unknown too, with the same hint. Message: `unknown front matter key a list is ignored` or `unknown front matter key a mapping is ignored`. Repeats of such keys are not checked: each occurrence gives its own warning.
- Several rejected keys give one error each, in source order, and several unknown keys one warning each, in source order. Errors in the body are still reported.
- A YAML alias used as a key is resolved before the key is checked.
- Front matter leaves no block in the document. Positions after it are the real lines of the file.

## Elements

| Element | Syntax | Notes |
|---|---|---|
| Headings | `#` to `######` | Numbers are generated, never typed. Optional label: `# Title {#sec:intro}`; only `#id` and `-` are allowed in the set (see Attributes) |
| Emphasis | `*it*` or `_it_`, `**bold**`, `__underline__` | `*it*` and `_it_` are equal; `__x__` is underline in this dialect (not bold). The forms can be nested. A marker without a partner is an error (see Emphasis markers) |
| Hard line break | two or more spaces, or `\`, at the line end | only inside a paragraph (see Hard line breaks) |
| Inline code | `` `x` ``, ` `` x `` ` | verbatim text: no emphasis, math, attributes, escapes or entities inside. As in CommonMark, one space is stripped at each end when both are present (and the content is not only spaces), and line endings become spaces. Code that is too wide can break (see Words wider than the line). Style: doc 04 |
| Lists | `-`, `*`, `1.`, `1)` | nesting by structure |
| Math | `$x$`, `$$ x $$` | Typst syntax, see doc 07 |
| Figure | `![Caption](path){#fig:name width=60%}` | one whole line; caption text and attributes optional; label kind `fig` or `sch` |
| Table | pipe table + caption line `: Caption {#tbl:name}` | rows start and end with a pipe; caption line optional |
| Footnote | `text[^id]` and `[^id]: note` | ids local to the content file; one reference per definition |
| Citation | `[@key]`, `[@a; @b]` | bibliography keys; no locators |
| Cross-ref | `{@eq:energy}` | resolved at render time |
| Index term | `[term]{.idx}` | printed in place and listed by `{index}` (see Index terms) |
| Code | fenced, language optional | highlighting by engine (see Code blocks) |
| Raw Typst | fenced block with info string exactly `{=typst}` | escape hatch; an error with `--no-raw` (see Raw Typst) |

A fenced code block still open at the end of its container or content file is `E-SRC-CODE-UNCLOSED`, reported at its opening fence; the code block stays in the IR with its content. A block whose info string starts with `{` gives `E-SRC-RAW` instead (see Raw Typst). Text after the language is `E-SRC-CODE-INFO`, but not in a block that is also not closed (see Code blocks).

## Attributes

Grammar: `{ item* }` where an item is `#id`, `.class`, `key=value`, or `-` (suppress number). A `{...}` is an attribute set only if it has at least one item and every item has one of these forms; a bare word anywhere makes it not an attribute set. No item may start with `@`. A repeated `-` (`{- -}`) is allowed and means the same as one. On a heading, a malformed set (`{#}`, `{.}`, `{#sec:a word}`) or a set with two ids (`{#a #b}`) is not an attribute set and stays literal text without an error for the set. Attributes attach to the **same-line** preceding element (heading, image, display math, table caption). A fenced div takes its attribute set on the opening fence line, with `.class` and `key=value` items only; there, anything else is an error, not literal text (see Fenced divs). The limit to one class and the errors for repeated classes and keys given there apply to fenced divs only. After display math or a figure, anything other than one attribute set is also an error (see Math capture rules, Figures). Headings, display math, figures and table captions accept only some of the items (see below, Figures, Tables). A `{...}` that starts with `{@` is never an attribute set (see Cross-references). A set directly after an index term's `]` belongs to the term, not to the heading or caption: write a space before the set of the heading (`# Title [x] {#sec:a}`). After a citation or a footnote reference no space is needed: in `# Title [@key]{#sec:a}` the set belongs to the heading.

Headings and display math accept only `#id` and `-`, as table captions do (D-71). A class or a `key=value` pair in their set is an error, reported by `internal/md`:

- On a heading it is `E-SRC-HEADING`, at the start of the heading. On display math it is `E-SRC-MATH-SYNTAX`, at the opening `$$`; its place among the math errors is in Math capture rules.
- One error is reported per element, for the first item that is not allowed. Classes are checked before pairs, whatever their order in the source: `{size=3 .big}` names `.big`.
- The element stays in the IR without its attributes. The whole set is dropped, including a valid `#id` and `-`, and the label is not registered. The error stops the pipeline before `resolve.Check` (doc 01, Error policy), so a cross-reference to that label gives no second error in that run.
- Message on a heading: `invalid heading attributes: class ".big" is not allowed here`, or `invalid heading attributes: attribute "size" is not allowed here` for a pair, which is named by its key. Hint: `only "#sec:name" ("#app:name" for an appendix) and "-" are allowed after a heading, for example "# Title {#sec:name}"`.
- Message on display math: `invalid attributes of display math: class ".big" is not allowed here`, or the same with `attribute "size"`. Hint: `only "#eq:name" and "-" are allowed, for example "$$ x $$ {#eq:name}"`.

## Block directives

A line consisting only of `{name args}` is a directive. `name` is a letter followed by letters, digits, `-` or `_`; names are case-sensitive. Letters are Unicode letters, so a name typed with Cyrillic look-alikes is an unknown directive, not text. A name containing a combining mark (a decomposed letter) is not a name, so the line is literal text. The args are separated by spaces or tabs. A `{...}` whose first item is not such a name is not a directive: `{-}` or `{#a}` on its own line is literal text. `{1}` and `{a, b}` are not directives either. A `{...}` that starts with `{@` is never a directive, but it is not literal text: `{@eq:x}` on its own line is a cross-reference in a paragraph (see Cross-references). `\{toc}` is literal text.

- Spaces and tabs before and after the directive, and just inside the braces, are not significant. The directive ends at the `}` that matches its opening `{`. Any other text on the line, including a second `{...}` or an extra `}`, makes the whole line ordinary text. Braces inside the args are never valid: `{layout {x}}` is `E-SRC-DIRECTIVE`.
- No blank line is needed around a directive. It ends an open paragraph and is never a lazy continuation line; inside a multi-line inline code span it also ends the paragraph and splits the span. Inside a code block or display math it is content.
- Containment follows INV-SRC-8: a directive that is not indented to the item's content column ends the list. `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` are allowed only at the top level of a content file, not inside a list item, blockquote or div (including `.titlepage` and `.columns`). The other directives may stand in any of these; `{colbreak}` also needs columns (see Context checks).

| Directive | Meaning |
|---|---|
| `{pagebreak}` | start a new page, always, also when the current page is empty (`{pagebreak odd}` reserved, future) |
| `{continue}` | the ordered list directly after it continues numbering (doc 05) |
| `{toc}` `{lof}` `{lot}` | table of contents, lists of figures, tables |
| `{bibliography}` | place bibliography (doc 06, Bibliography); at most once per document, and only with `bibliography` set in `pgm.yml` (see Context checks) |
| `{index}` | alphabetical index of the terms marked with `[term]{.idx}` (doc 06, Alphabetical index) |
| `{appendix}` | following level-1 headings are appendices; at most once per document |
| `{pages format=roman start=1}` | restart page numbering on a new page; an empty current page is used, without a break (doc 06 INV-PAGE-3). Both arguments are required, in any order. `format`: `arabic` or `roman` (upper-case: I, II); `start`: a whole number from 1 to 9999, digits only; `start=007` is accepted and stays in the IR as written |
| `{layout name}` | switch to a named page layout on a new page; an empty current page is used, without a break (doc 06, Page layouts). Exactly one name. `{layout default}` returns to the document's own layout |
| `{colbreak}` | column break; only inside `.columns` or where the active page layout has more than one column, and never inside a `keep_together` block |

The other directives take no arguments. An unknown name, or a missing, extra, repeated or invalid argument, is `E-SRC-DIRECTIVE`, reported at the `{`. The invalid directive stays in the IR as written. Checks that need configuration or context are made in `resolve.Check`: those under Context checks are `E-SRC-DIRECTIVE`; `{continue}` without a predecessor, or without an ordered list directly after it, is `E-NUM-CONTINUE` (doc 05); `{toc}`, `{lof}`, `{lot}`, `{index}` or `{bibliography}` when `language` is not set is `E-I18N-LANG` (doc 10).
`{pagebreak odd}` stays reserved: an `E-SRC-DIRECTIVE` error saying "reserved for future use".

`{index}` in a document without index terms is the warning `W-SRC-INDEX-EMPTY` at the `{`, one per directive, reported by `resolve.Check`. Hint: `mark terms as [term]{.idx}, or remove {index}`. Terms without an `{index}` are valid and give no message. When `language` is not set either, both messages are reported, first `E-I18N-LANG`, then the warning.

### Context checks

All are `E-SRC-DIRECTIVE` at the `{`, reported by `resolve.Check` (D-49). A container is a div, a list item or a blockquote.

- `{pagebreak}`, `{pages}`, `{layout}` or `{appendix}` in a container is one error per directive, and the directive has no other effect on the checks: a `{layout}` there does not change the active layout and its name is not checked; an `{appendix}` there does not start the appendix and does not count as the first one.
- A second `{appendix}` at the top level, in any content file, is an error that names the position of the first. So is every further one.
- The first `{bibliography}` is an error when `pgm.yml` has no `bibliography` (D-57).
- A second `{bibliography}`, in any content file, is an error that names the position of the first. So is every further one. They get only this error, also when `pgm.yml` has no `bibliography`. Typst accepts two, but splits the citations between them.
- `E-I18N-LANG` (doc 10) does not depend on these two errors: without `language`, every `{bibliography}` gets it too. Errors are reported in the order of their positions in the document; at the same `{`, `E-I18N-LANG` comes first.
- A `{layout}` name that is neither an entry of `page_layouts` nor `default` is an error.
- The active layout is the document's own until the first `{layout}`, and it carries across content files.
- `{colbreak}` needs an enclosing div with the class `columns`, or an active layout with more than one column. A div with the class `columns` counts also when its `n` is missing or invalid (also too large), so its own error causes no second one.
- `{colbreak}` anywhere inside a div with a class error (see Classes and keys; a misplaced `.titlepage` does not count here) or an `E-SRC-DIV-SYNTAX` opening fence is not checked for columns, because the author may have meant `.columns`. Such a div has no style, so it is not a `keep_together` block; another enclosing `keep_together` block still gives the error.
- After an unknown `{layout}` name at the top level, or a `{layout}` with invalid arguments, the active layout is unknown: until the next valid `{layout}`, `{colbreak}` is not checked for columns, and the `n` of `.columns` is not checked against the width (see Classes and keys).
- `{colbreak}` anywhere inside a `keep_together` block is an error, whether the `.columns` div is inside or outside that block (doc 06 INV-PAGE-6 names the blocks). This check does not depend on the active layout.
- One `{colbreak}` gives at most one error; the `keep_together` error comes before the error for missing columns.

## Fenced divs (Pandoc/Quarto style)

```md
::: {.titlepage}
::: {.doctitle}
Title
:::
Author
:::
```

Here `doctitle` is a style that the project defines in `styles.yml`. A heading in a div is an ordinary heading (doc 05, doc 06). Write the document title as a paragraph with its own style.

A div has exactly one class. It names a style from `styles.yml` or is the built-in class `columns` (see Classes and keys). The paragraphs inside have the style of the class; a `kind: box` style also draws a border and padding (doc 04, Spacing model; D-54). Fenced divs are a Pandoc/Quarto convention, not CommonMark: implement as a custom goldmark block parser.

- A line that starts with three or more colons, after optional whitespace, is a div fence. It is never paragraph text and never a lazy continuation line; no blank line is needed before it. Inside a code block or display math it is content. `\:::` is literal text.
- Before the colons, after them and after the attribute set, only spaces and tabs are whitespace. Any other character before the colons, for example U+00A0, makes the line ordinary paragraph text; after the colons or the set it is "anything else" (next rule). The line end (LF or CRLF) is not part of the line.
- Opening fence: the colons, optional whitespace, and one attribute set containing only `.class` and `key=value` items. Anything else after the colons (a bare word, a malformed set, text after the set, `#id`, `-`, U+00A0) is `E-SRC-DIV-SYNTAX`; the line still opens a div, so its closing fence is not reported as well, but the div keeps none of its attributes. So `:::` followed by U+00A0 opens a div and does not close one. Divs have no number, so they have no label and nothing to suppress.
- Closing fence: colons only (trailing whitespace allowed). It closes the innermost open div; the number of colons need not match the opening fence.
- Containment follows INV-SRC-8: a div opened inside a list item or blockquote can be closed only by a line that belongs to that item or blockquote, and a closing fence that belongs to an item or blockquote cannot close a div opened outside it.
- A closing fence with no open div to close is `E-SRC-DIV-UNOPENED`. A div still open when its container or its content file ends is `E-SRC-DIV-UNCLOSED`, reported at its opening fence; every unclosed div is reported.
- An empty div is allowed. It prints nothing (doc 04, Spacing model).

### Classes and keys

Checked by `resolve.Check` (D-49), also in nested divs. All errors are reported at the opening fence, the class error before the key errors.

- The class is a style in the merged styles (base, template, project), which always include `titlepage` and `abstract`, or `columns`, the only built-in class that is not a style.
- `.columns` always means the multi-column div. A user style named `columns` loads without an error and can be a `based_on` parent, but `.columns` does not apply it and still requires `n`.
- `.titlepage` is allowed only at the top level of a content file. In a list item, blockquote or div it is `E-SRC-DIV-CLASS` at the fence; its other checks run as usual: its class is known, so it keeps its style, and its keys and the directives in it are checked like those of a title page at the top level.
- `.columns` requires the key `n`, the number of columns: a whole number, 2 or more, written with digits only. A value above 9223372036854775807 (64-bit signed integer) is an invalid `n`, and the hint says that the number is too large. No other class uses a key.
- Upper limit of `n` (D-64): each column must be at least 5em of `body` wide (doc 06 INV-PAGE-7). A larger `n` is an invalid `n`. The message names the values that do not fit, and the hint gives a change that removes the error.
  - The width that is divided is the text width of the active layout, or its column width when that layout has several columns. In a title page it is always the full text width of the active layout. Inside another `.columns` div it is the column width of that div.
  - A div whose only class is `titlepage` counts as a title page here also when it has an error of its own: a wrong key (`{.titlepage n=2}`) or a wrong place (a misplaced `.titlepage`).
  - When the active layout is unknown (see Context checks), this limit is not checked.
  - Inside an outer div that has the class `columns` and any class or key error of its own (a missing, invalid, repeated or too large `n`, an unknown key, or a second class), this limit is not checked either, because the outer width is not reliable and one mistake gives one error. This holds also in a misplaced title page inside such a div. Any other faulty outer div without the class `columns`, except a title page as above, changes nothing: the known width around it still counts.
  - Known limit: offsets, list items, borders and padding are not subtracted. So in a list item, a block quote or a box the columns can be narrower than 5em without a message.
- `E-SRC-DIV-CLASS`, at most one per div: no class, more than one class (also the same class repeated), an unknown class, or a misplaced `.titlepage`. A div with this error has no style, also when one of its classes names one; the exception is a misplaced `.titlepage`.
- `E-SRC-DIV-KEY`, one per wrong key name: a repeated key, a key the class does not use (`{.abstract n=2}`), an invalid `n` (also one above the upper limit), or a missing `n` on `.columns`. A repeated key is reported once and its values are not checked.
- When the class is in error, only repeated keys are checked, because the class decides which keys are allowed. This does not hold for a misplaced `.titlepage`.
- A div whose opening fence is `E-SRC-DIV-SYNTAX` has no attributes, so it has no style either, and gets neither error.

## Labels

Pattern `kind:name`, kinds: `sec`, `eq`, `fig`, `tbl`, `sch`, `app`, `lst`. Names: `[a-z0-9_-]+`. INV-SRC-6: labels are unique per document; duplicates are errors. Labels are keyed by the full `kind:name`, so `fig:a` and `tbl:a` are two different labels. Kind `lst` is reserved: in v1 no element accepts it (code blocks take no attributes), so using it on any element is a kind mismatch (INV-REF-3).

Errors: a label that is not `kind:name` with a known kind and a valid name is `E-SRC-LABEL-SYNTAX`; a repeated label is `E-SRC-LABEL-DUPLICATE`, reported at the repeat and naming the first definition. An invalid cross-reference is also `E-SRC-LABEL-SYNTAX` (see Cross-references).

A figure label must have kind `fig` or `sch`, a table label kind `tbl`. Another known kind is reported by `resolve` (INV-REF-3, doc 07). `internal/md` registers these labels and reports their syntax and duplicate errors at the start of the figure or table.

A label in an attribute set that is dropped because of an error is not registered, on any element: it gets no label error of its own and does not count as a first definition.

## Math capture rules

- INV-SRC-7: Math spans are captured before emphasis parsing; content is never altered by Markdown rules. Container markers, container indentation, the leading whitespace of continuation lines of inline math and the whitespace next to display delimiters are not content (see below).
- A `$` is escaped when an odd number of backslashes precedes it. `\$` is a literal dollar in text. Inside math it does not close the math, and the backslash stays in the source. Valid math never contains an unescaped `$`, because Typst would end the formula there; an invalid display formula with one stays in the IR together with its error. Limit: Typst 0.15.1 accepts an unescaped `$` inside a string (`$ "a$b" $`) or raw text, but `pgm` ignores strings, comments and raw text when it looks for an unescaped `$`. So `$$ "a$b" $$` and ``$$ #[`$`] $$`` are `E-SRC-MATH-SYNTAX` (the string and the raw text are closed). `$"a$b"$` starts with the formula `"a`, and ``$#[`$`]$`` with the formula `` #[` ``; both are `E-SRC-MATH-DELIMITER`. `\$` inside a string or raw text prints the backslash, so write the dollar sign outside: `"a" \$ "b"`.
- Line endings inside inline and display math are kept as written (`\r\n` in a CRLF file).
- Inline: the opening `$` must not be followed by whitespace. The first unescaped `$` after it must close it: not preceded by whitespace, not followed by a digit. Otherwise the opening `$` is literal text and reading continues right after it. Inline math may cross a line break within its paragraph, but not into a line that starts a block (INV-SRC-9); the break counts as whitespace and is kept. Container markers and leading whitespace of the next line are not part of the source.
- Inside a line of text, a run of two or more `$` where inline math could open is literal. A `$` that closes open inline math is not part of such a run: `$x$$` is math `x` and a literal `$`, and `$a$$b$` is two formulas.
- Display: a line that starts with `$$`, after optional whitespace, opens display math; it is never paragraph text or a lazy continuation line, and no blank line is needed before it. `$$` directly after a container marker (`- $$ x $$`, `> $$ x $$`) opens display math too. The formula ends at the next unescaped `$$`, on the same or a later line. Lines in between are content, whatever they look like. `\$\$` is literal text.
- Containment follows INV-SRC-8: every line of the formula must belong to the list item, blockquote or div that holds its opening `$$`. Container markers and indentation are not part of the source; "indentation" means the container's own indentation (up to the item's content column), and further indentation inside the content is kept. Spaces, tabs and line breaks next to the delimiters are removed; everything else is kept exactly.
- After the closing `$$`, only whitespace or one attribute set may follow on the line. When anything follows the set (`$$ x $$ {#eq:a} text`), the set is dropped too and its label is not registered. The set may hold only `#id` and `-`; with any other item it is an error and is dropped as a whole (see Attributes), also when another math error is the one reported.
- A blank line, or the end of the container or content file, before the closing `$$` is `E-SRC-MATH-UNCLOSED`; the formula ends there. An empty formula, a single unescaped `$` inside display math, anything after the closing `$$` that is not one attribute set, or a set with an item that is not allowed is `E-SRC-MATH-SYNTAX`; the formula stays in the IR, and invalid text after it is dropped.
- A formula, inline or display, whose captured source has an unclosed string `"`, block comment `/*` or raw text (backticks) is `E-SRC-MATH-DELIMITER`, because Typst could read the closing `$` and the text after it as part of the string, comment or raw text. The formula stays in the IR as written. This is the only math error of inline math. An unclosed `[`, `(` or `{` after `#` is not checked by `pgm`; Typst reports it at build, except for the known limit in doc 08 (Emission rules, inline math).
- Strings, comments and raw text are read as in Typst 0.15.1, except for the simplification and the limits below:
  - Outside strings, comments and raw text, a backslash escapes the next character: `\"` and `\/*` open nothing.
  - In a string, a backslash also escapes the next character, and `/*` and `//` mean nothing. A string may span lines.
  - `/* */` comments nest. In them `"`, `//` and a backslash mean nothing. `/*/` opens a comment and does not close it.
  - `//` starts a comment up to the line end; in it `"`, `/*` and a backslash mean nothing. The line end here is Typst's: LF, CR (also a lone CR), VT, FF, U+0085, U+2028 or U+2029.
  - An unmatched `*/` outside strings, comments and raw text is read as one token: in `*//*` the `/*` opens a comment, and `*/*` opens nothing. `pgm` does not report the unmatched `*/`; Typst rejects it.
  - A backtick can open raw text only after the first `#` of the formula that is not escaped and not in a string or comment. Before it the formula is in math mode, where a backtick is an ordinary character: ``$a `b$`` is valid.
  - Simplification: after that `#`, every backtick that is not escaped and not in a string or comment counts, also one that is back in math mode. So ``$#[x] a ` b$`` is `E-SRC-MATH-DELIMITER`, although Typst accepts it; write `` \` ``.
  - Limit: for the same reason unclosed raw text can be missed. A backtick that is back in math mode can pair with the backtick that really opens raw text, as in ``$$ #[x] ` a #[```] b $$``. If a later backtick run in the file closes that raw text, the build can end with exit code 0 and print generated Typst code in the PDF. Write `` \` `` for a backtick character in math.
  - A run of one, or of three or more, backticks opens raw text. It ends at the first place with as many backticks in a row, and may span lines. Further backticks after that place are read anew: three backticks closed by four leave one, which opens new raw text. A run of exactly two is empty raw text and opens nothing.
  - In raw text a backslash, `"`, `/*` and `//` mean nothing, so a backslash before the closing backtick does not escape it. Outside raw text `` \` `` opens nothing.
  - `pgm` reads the formula twice: first with raw text as above, then with backticks as ordinary characters. It is an error if either reading finds something unclosed; if both do, the fault of the first is reported. So ``$#[`"`] "a$`` is `E-SRC-MATH-DELIMITER`, because Typst would run the string `"a` over the closing `$`. ``$#[`5"`]$`` is one too, although Typst accepts it: a backslash is printed in raw text, so an unpaired `"` or `/*` in raw text within math is not supported.
  - Limit: `pgm` applies the rules for strings and comments to the whole formula, also inside embedded markup `#[...]`, where Typst has no strings and the `//` of a URL starts no comment.
    - `$#[5" pipe]$` is `E-SRC-MATH-DELIMITER`, although Typst accepts it. In markup write `\"`.
    - A backtick that `pgm` takes to be in a string or comment, but Typst does not, is missed: ``#[5" ` 6"]`` and ``#[https://x.org `]``. Such formulas can still build with exit code 0 and print generated Typst code in the PDF.
- Math errors are reported at the opening `$` or `$$`, label errors at the opening `$$`. At most one math error is reported per formula, inline or display, the first that applies: `E-SRC-MATH-UNCLOSED`, `E-SRC-MATH-DELIMITER`, `E-SRC-MATH-SYNTAX`. Within `E-SRC-MATH-SYNTAX` the order is: a single `$`, an empty formula, text after the formula that is not one attribute set, an item that is not allowed in the set.
- Inline code and math are both verbatim: whichever opens first, reading left to right, wins, so `` `$x$` `` is literal text and `$`x`$` is math.

## Figures

- A figure is one whole line: `![caption](path)`, then optional whitespace and one attribute set. It may stand in list items, blockquotes and divs. All errors below are `E-SRC-FIGURE`.
- Caption: inline content, may be empty. It ends at the matching `]`: balanced brackets are allowed; escaped brackets and brackets inside code or math do not count.
- Path: the `(` must follow the `]` directly, and the path runs to the matching `)`. Outer whitespace is trimmed; the rest is taken verbatim. Spaces and balanced parentheses are allowed. An empty path, or one containing `"`, `<`, `>` or `\`, is an error, so there are no title strings. The path is relative to the content file, also when the content file is listed in `pgm.yml` with an absolute path. A leading `/` changes nothing: `![](/img/a.png)` uses `img/a.png` relative to the content file. The image file is checked later (next rule).
- Image file (D-59): checked by `internal/project`, in `pgm check` and `pgm build`, on the cleaned path (the directory of the content file plus the image path). At most one error per figure, at its `!`, the first that applies:
  1. The path leads into the project's `build/`, also through links (doc 11, Referenced paths): `E-PRJ-BUILD-PATH`.
  2. The path leaves the project directory: `E-PRJ-IMAGE-OUTSIDE`. An image path in a content file outside the project (D-28) that points back into the project (`../proj/img/a.png`) is this error too, so such a file cannot have images. The same holds for a relative `content` path that leaves the project and comes back (`../proj/m.md`): every image in that file is this error, although the file is in the project. An absolute path to the same file works. A symbolic link inside the project to an image outside it is allowed.
  3. The file does not exist or is a directory: `E-PRJ-MISSING-FILE`.
- The content of the image is not checked: an unsupported or damaged file is `E-TYPST-COMPILE` at the line of the figure, only in `pgm build`.
- Attributes: `#id`, `-`, and one `width`, which is greater than 0 and given in `pt`, `mm`, `cm` or `in`, or as a percentage up to 100%. The number is digits with an optional decimal point; a missing integer or fraction part is accepted (`5.cm`, `.5cm`, `5.%`). The IR keeps the width as written; the emitter writes the parsed number, not the source string. A percentage is relative to the area the figure is placed in (doc 05, Layout model). Without `width` the image has its natural size, reduced to fit the area. Any other attribute or value is an error, checked in `internal/md`.
- Height: an image that is too high to fit on one page together with its caption is reduced, with its proportions kept, until both fit. This also applies when `width` is given. A caption is never cut: if the caption alone is too long for one page, the figure breaks across pages, also with `keep_together`. In that case the image has the size it would have alone on a page. Known limit: the height of a heading directly before the figure is not taken into account, so the heading can stay alone on its page before a tall image. "One page" is the height of the page body of the active layout, without the borders and padding of the boxes around the figure. The space left on the page or in the column does not count.
- For a line that starts with `![`, at most one figure error is reported, at the `!`. The limit covers the faults of the figure line itself, reported at its opening `!`. An image inside the caption is running text and is reported separately, at the inner `!`; the figure stays in the IR and the inner `![` is literal text in its caption. So `![a ![b](c)](d)` gives one error, at the inner `!`; with invalid text after the path as well it gives two. In running text every unescaped `![` is reported (INV-SRC-9). If the caption and path can be read but something after them is invalid, the figure stays in the IR and everything after the path is dropped, including a valid `#id`. A figure line that cannot be read stays as literal text; nothing inside it is read or reported. It is a paragraph of its own: text on the next line starts a new paragraph.
- An unescaped `![` that is not at the start of a line or directly after a container marker (including `[^...]:`, see Footnotes) is an error at the `!`. This includes headings, table cells, captions and the running text of footnotes. `![^` and `![@` are not images; a line that starts with one of them is paragraph text (INV-SRC-9).
- The label kind selects the counter: `sch` makes the image a scheme. Without a label it is a figure.

## Tables

```md
| Quantity | Value |
|:---------|------:|
| $|x|$    | 3     |

: Measured values {#tbl:values}
```

- Every table line starts and ends with an unescaped `|`. The table ends at the first line that does not start with `|`; a line without a leading `|` is not a table row. The opening and the closing `|` are two different characters. A row that is only `|` does not end with `|`; `||` is a row with one empty cell. All errors below are `E-SRC-TABLE`.
- Line 1 is the header and line 2 the delimiter row. Each delimiter cell is one or more `-` with an optional `:` at either end: `:--` left, `--:` right, `:-:` centre, `---` the default from the style. Body rows are optional.
- Cells hold inline content, with outer whitespace trimmed; they may be empty. `\|` is a literal pipe. A `|` inside inline code or math does not split cells and is unchanged there (INV-SRC-7), so `$|x|$` works. Code and math are read within one row; a backtick run or `$` that does not close on its row is literal. They are read before cells are split, so `| $a | b$ |` has one cell.
- Row errors, at most one per row; the rows stay in the IR as written:
  - Missing or malformed delimiter row: at the first `|` of the table. A delimiter row is malformed if any cell is not of the form above or if it does not end with `|`. Nothing else is then reported for the rows, not even a header that does not end with `|`. Line 2 stays in the IR as the first body row, as written.
  - Delimiter row with a different number of cells than the header: at the delimiter row.
  - Body row with more or fewer cells than the header: at that row. Body rows are compared with the header, not with the delimiter row.
  - Header or body row that does not end with an unescaped `|`: at that row. Its cells are read as if the closing `|` stood at the line end, and its own cell count is not reported.
- Errors of different rows are independent, except after a missing or malformed delimiter row: a header that does not end with `|` and a delimiter row whose count differs from the header are both reported. The header count is that of its cells as read.
- A table has one alignment per header cell. With a missing or malformed delimiter row all are default. With a delimiter count that differs from the header, extra delimiter cells are ignored and missing ones are default.
- Caption: one line `: Caption {#tbl:name}` after the table, in the same container, with no other block between; blank lines and footnote definitions are not blocks. The caption line is optional. A trailing attribute set is read as for headings; its only items are `#id` and `-`. The text may be empty if a set is present: `: {#tbl:x}`.
- Caption errors, at the `:`, at most one per caption line; "no table" and "second caption" come first:
  - No table before it, or a second caption: the line stays as a paragraph starting with `:`, and its inline content is read normally. It is a paragraph of its own: text on the next line starts a new paragraph.
  - Empty caption line after a table: the table stays without a caption, and the line leaves nothing in the IR.
  - Disallowed attribute (any other than `#id` and `-`): the table keeps the caption text, and the whole attribute set is dropped, including a valid `#id`.
- A caption line with an error still counts as the table's caption, so a further caption line is a second caption.

## Footnotes

- An id matches `[a-z0-9_-]+` and is local to its content file, so each chapter may use `[^1]`. All footnote errors are `E-SRC-FOOTNOTE`, detected in `internal/md`.
- A definition `[^id]: text` stands only at the top level of a content file. It holds one non-empty paragraph, which continues like any paragraph and ends at a blank line or the next block. Text after a blank line is ordinary body text. A definition with nothing after `[^id]:` on its own line is empty; text on the next line is ordinary body text, not its paragraph. A definition leaves no block where it stands, so it does not separate lists (INV-SRC-4). A block opened on a definition line ends with that line (`[^a]: - x`). For this purpose `[^...]:` is a container marker: a block marker directly after it, including `![`, `|` and `:`, opens its block, and the definition is not a paragraph (`E-SRC-FOOTNOTE`).
- A line that starts with `[^`, any text up to the first `]`, and `:` is a definition whatever the id. An invalid or empty id is reported at the `[`. Like every definition, it leaves no block in the IR.
- In running text, `[^` that is not followed by a valid id and `]` is an error at the `[`, and the `[^` stays as literal text (INV-SRC-9). An undefined or second reference is well formed and stays in the IR as a footnote node without children.
- References and definitions match one to one: each reference has exactly one definition, and each definition exactly one reference.
  - Undefined id, or a second reference to the same id: reported at that reference.
  - Faulty definition: reported at that definition. At most one error is reported per definition, the first that applies: invalid id, misplaced, duplicate, empty, not a paragraph, unused.
  - Footnote reference inside a definition: reported at the inner reference. The inner reference gets only that error and has no children. The definition it names is not reported as unused because of it, but it does not count towards "second reference".
- Every definition with a valid id counts as a definition, also when it is empty, misplaced, duplicate or not a paragraph, so its reference is not reported as undefined.
- With duplicates, the reference gets the first definition in source order, even if that one is faulty. Each later one is an error and its content is not used.
- The reference gets the definition's inline content as children. It has no children if the definition is empty or not a paragraph.
- Errors inside the content of a definition are reported even when that content is not used. Labels in the content of a faulty definition (`[^a]: ![x](p){#fig:q}`) are registered although the content is not in the IR; the definition is always an error too.

## Citations

- `[@key]` or `[@a; @b]`. A key is one or more Unicode letters, digits or `_`, `-`, `:`, `.`, `+`, `/`. Whitespace, including one line break, is allowed around `;` and before `]`.
- Anything else after `[@` is `E-SRC-CITATION`, including locators such as `[@a, p. 5]`. `[see @a]` does not start with `[@` and is literal text.
- A repeated key is kept. Unknown keys, and citations in a document without `{bibliography}`, are reported by `resolve` (doc 07, Reference and citation codes).

## Cross-references

- `{@kind:name}`, with no whitespace inside. The label follows the pattern in Labels. An invalid label, extra text or a missing `}` is `E-SRC-LABEL-SYNTAX`, reported at the `{`. This keeps `{@sec:x page}` free for later (doc 07).
- A `{...}` that starts with `{@` is never an attribute set or a directive: `# Title {@sec:x}` is a heading that ends with a cross-reference.

## Index terms

- `[term]{.idx}` prints the term in place, without the brackets and the set, and adds it to the index (doc 06, Alphabetical index; D-56). It may stand wherever inline content may, also in headings, captions, table cells and footnotes.
- The `{` follows the `]` directly. The set ends at the first `}` on the same line, and its only item is one `.idx`.
- Brackets match as in figure captions: balanced brackets are part of the term; escaped brackets and those inside code or math do not count. After an escaped `[`, a set at the end of a heading or table caption belongs to that heading or caption: `# T \[a]{#sec:a}` has the label. A term may cross a line break inside its paragraph, but not a block or a table cell.
- The `[` of `[^`, `[@` and `![` never opens an index term, whether the marker is valid or not. The `]` that matches it is not the end of a term either, and a `{...}` after that `]` is read as if this section did not exist: it is the attribute set of a heading or table caption that ends with it, otherwise literal text. Exception: `{@...}` there is read as a cross-reference (INV-SRC-9, Cross-references).
- The term holds text, emphasis and hard line breaks, and at least one character that is not white space. A hard break prints as a break in place; in the index entry it counts as one space, like a soft break (doc 06, Alphabetical index). Inline code, math, footnotes, citations, cross-references and another index term inside it are not allowed. An invalid marker or an invalid index term inside it is text, so it does not make the outer term invalid. Emphasis may also stand around the term: `*[term]{.idx}*`.
- White space here is space, tab and line end, also a hard line break, judged after entities are decoded: `[&#32;]{.idx}` is an empty term, but `[&nbsp;]{.idx}` is a valid term that looks empty in the index.
- For the emphasis markers in a term, its brackets count as the edges of the block (see Emphasis markers). An invalid term is not a block of its own: in `[b *c]{.x} d*` the two `*` are a pair.
- All errors are `E-SRC-INDEX` at the `[`, at most one per term, the first that applies: wrong or unclosed set, empty term, content that is not allowed. Errors of the content itself, such as `E-SRC-EMPHASIS`, are reported separately.
- Hint, always the same: `write [term]{.idx} with plain or emphasized text, or a backslash before the "[" for literal text`.
- After an error the brackets and the set stay in the IR as literal text, and the content between the brackets is read normally. The set is not read as content; if it has no `}` on its line, reading continues after the `{`.
- `[a]` without a `{` directly after it, and `[a](b)`, stay literal text.

## Code blocks

A fenced code block is one block in style `code`, placed as doc 05, Layout model says. INV-SRC-1 and INV-SRC-8 define its content.

- Info string: words are separated by spaces and tabs. The first word is the language, and nothing may follow it (D-71). White space around a single word, and an empty info string, are no error.
- Any text after the first word is the error `E-SRC-CODE-INFO` at the opening fence, one per block, reported by `internal/md`, for example `python {.numberLines} title="x.py"` or `go {=typst}`. The block stays in the IR with its language and content.
  - Message: `unexpected "<text>" after the language of a code block`, where `<text>` is everything after the first word, without outer white space, quoted with control characters and quotation marks escaped. Hint: `write only the language name after the opening fence, for example "python"`.
  - An info string that starts with `{` gives only `E-SRC-RAW`, whatever follows (see Raw Typst).
  - A block that is also not closed gives only `E-SRC-CODE-UNCLOSED`, the greater fault. The extra text is reported after the block is closed.
  - With an unknown language too, only this error is reported, because it stops the pipeline before `resolve.Check` (doc 01, Error policy). `W-SRC-CODE-LANG` appears after the text is removed.
- Language: optional. A language that Typst does not know is the warning `W-SRC-CODE-LANG` at the opening fence, one per block, reported by `resolve.Check`; the block prints as plain text. Message: `unknown code language "<lang>"; the block is printed as plain text`. Hint: `use a language name that Typst knows, such as "python", or remove the name`. A block without a language gives no warning, and neither does one with `E-SRC-RAW` for its info string (see Raw Typst).
- The known languages are a fixed list in `internal/resolve` for the pinned Typst version (641 names, `spike/031-footnotes-code/out/languages.txt`), compared without case. Names with spaces, such as `plain text`, can never match one word, so the Go list may leave them out. When the pinned version changes, `spike/031-footnotes-code/run.sh 5` generates it again. `text`, `shell`, `console` and `golang` are not in it, so they give the warning.
- Long lines wrap where Typst can break a line by itself: at spaces, and also after characters such as `-` and `/` (see Words wider than the line). The wrap has no mark. Known limit: a single word wider than the line is not broken in a code block and sticks out.
- Tabs become spaces up to the next tab stop, every 4 columns. Blank lines are kept; only the final line end is removed. Known limit: Typst prints a lone carriage return, U+000B, U+000C and U+2028 as a line break, also in inline code, although they are ordinary characters for `pgm`; the tab stops do not start again there.
- The block breaks across pages between lines, unless the style sets `keep_together`.
- Colours come from Typst's default theme; text that it does not colour has the `font.color` of the style. There is no config key for this in v1.

## Raw Typst

- A fenced code block whose info string, after trimming, is exactly `{=typst}` is raw Typst. The fence may be backticks or tildes and may stand in any container. Any other info string that starts with `{` (`{=latex}`, `{.python}`) is `E-SRC-RAW` at the fence, and the block stays a code block whose language is the trimmed info string as written (for example `{=latex}`).
- Only container markers, container indentation and the fence's own indentation (as defined in INV-SRC-8) are removed. Everything else, including line ends, is kept. An empty block is allowed.
- A raw block still open at the end of its container or content file is `E-SRC-RAW`, reported at its opening fence.
- At most one of `E-SRC-RAW`, `E-SRC-CODE-UNCLOSED` (see Elements) and `E-SRC-CODE-INFO` (see Code blocks) is reported per block, the first that applies in this order: an unclosed block with an invalid info string (`{=latex}`) gives only `E-SRC-RAW`.
- Each raw block has its own scope: its `#set`, `#show`, `#let` and `#import` do not reach the text after it (doc 08, Emission rules; D-63). Space around it: doc 04, Spacing model.
- With `--no-raw` (doc 09) every raw block is the error `E-SRC-RAW-DISABLED` at its opening fence, reported by `resolve.Check`: one error per block, also in containers. `resolve.Check` returns the errors in document order; `pgm` prints them in the order of doc 09, Error format. Without the flag there is no message.
  - Message: `raw Typst block is not allowed with --no-raw`. Hint: `remove the block, or run pgm without --no-raw`.
  - A block with `E-SRC-RAW` for its info string is a code block, not raw Typst, so it never gets this error.
  - An unclosed `{=typst}` block gives only `E-SRC-RAW`. As every error of `internal/md`, it stops the pipeline before `resolve.Check` (doc 01, Error policy), so no `E-SRC-RAW-DISABLED` is reported in that run, also not for other raw blocks.
- `datetime.today()` returns 1970-01-01, because builds do not read the clock (doc 08, D-37).

## Multi-file content

`pgm.yml` lists content files in order, at least one (`E-PRJ-NO-CONTENT`). An empty file is the warning `W-PRJ-EMPTY-CONTENT`; a file with only a front matter block is not empty (doc 04, Missing and empty content). Each file is concatenated at block level. Labels are global; footnote ids are local to their file. A div must be closed in the file that opens it.

Each file is parsed on its own, so an open construct never continues into the next file: paragraphs do not join, and a table caption at the start of a file is `E-SRC-TABLE`. The resulting blocks are then concatenated. INV-SRC-4 applies across the file boundary: a list that ends one file and a list of the same kind that starts the next are one list. To keep them separate, put another block between them. Positions name a file as written in `content:`.
