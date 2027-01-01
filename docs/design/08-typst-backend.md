# 08. Typst backend

## Generated files

| File | Content |
|---|---|
| `build/resolved.typ` | Typst dictionary generated from `config.Resolved`: styles, numbering patterns, layout, locale strings, and the gaps inside the table of contents, the lists of figures and tables, the index and the bibliography, and around the footnotes (INV-BE-3) |
| `build/body.typ` | document content as calls to library functions |
| `build/main.typ` | sets the PDF metadata (see Emission rules), imports library, applies page setup, includes `body.typ` |
| `build/sourcemap.json` | line of `body.typ` -> source file:line |
| `build/bibliography.bib` | byte copy of the file named in `bibliography` |
| `build/bibliography.csl` | byte copy of the CSL file named in `bibliography_style`, if it is a path |

The two copies exist because the originals may lie outside the project (D-28), where `--root` blocks Typst (D-57). `emit` reads no files: `internal/cli` passes it the bytes.

The Typst library `assets/typst/pgm.typ` is embedded and copied to `build/`. It never reads YAML or user files other than via generated data.

Format of `sourcemap.json`:

```json
{"file": "body.typ", "lines": [{"line": 3, "source": "intro.md", "source_line": 1}]}
```

Entries are in ascending order of `line`. Every generated line that belongs to a block has one entry, which points to the first source line of the block; other lines have no entry. For a fenced div, the opening and closing lines of its call map to the opening fence, and the lines of the blocks nested in it to their own source lines. The same holds for a block quote, whose opening and closing lines map to its first source line. In a raw Typst block, every line of its text maps to its own source line, and the lines that `pgm` adds around the text map to the opening fence. The line of a gap (`v`) stands alone, belongs to no block and has no entry. `pgm` maps diagnostics from the same data in memory; the file is for inspection.

Lines of `body.typ` are counted as Typst counts them: LF, CR, CRLF (as one), U+000B, U+000C, U+0085, U+2028 and U+2029 each end a line. Line ends other than LF can occur only in source that reaches Typst unescaped (INV-SRC-5): inline and display math, and raw Typst blocks.

Writing the files: `pgm` replaces each generated file and the PDF instead of writing into an existing one, so a link inside `build/` is never followed. A `content`, `bibliography` or CSL file in `build/` is never replaced or deleted, because it is an error when the project is loaded (`E-PRJ-BUILD-PATH`; doc 11, Referenced paths). The old PDF is deleted before Typst runs, so there is no PDF after a failed Typst run; a build that stops earlier keeps the old one. If `build` is a symbolic link or not a directory, or a file in it cannot be replaced, the build stops before Typst compiles, with exit code 1 (D-51):

| Code | Meaning |
|---|---|
| `E-BUILD-WRITE` | `build/` or a file in it cannot be written; reported at `build` or `build/<file>` (no position) |

## Library responsibilities (pgm.typ)

`pm-setup`, `pm-p(style, base: 0pt, indent: false)[...]` (`base`: the offset of the scope, doc 05; `indent: true` adds one `tab_size` first-line indent, INV-NUM-9), `pm-heading(level, numbered: true, label: none, reserve: none)[...]` (`numbered: false` for an unnumbered heading, doc 05 INV-NUM-1; `reserve`: only for a heading with a note, a gap or `false`), `pm-appendix-start()` (prints nothing, INV-BE-4), `pm-ref(kind, label)` (a reference in the format `refs.<kind>`), `pm-item(marker, markers, offset)[...]` (`markers`: all markers of the list, INV-NUM-8; `offset`: `marker_x`, computed in Go; an empty body draws the marker alone), `pm-equation`, `pm-figure`, `pm-table`, `pm-code(text, lang: none, base: 0pt, markers: none, cell: false)` (a code block; `base` and `markers` as for `pm-box`), `pm-note(number)[...]` (a footnote, see Emission rules), `pm-box(style, base: 0pt, markers: none)[...]` (a fenced div of either kind, except `.columns` and `.titlepage`; `base`: the offset of the scope; `markers`: all markers of the list when the div is the first block of a list item, which places it at `text_x`, doc 05), `pm-quote(base: 0pt, markers: none, cell: false)[...]` (a block quote: `pm-box` in style `quote`, with the same arguments; the library adds one `indent_step` to the offset, doc 05), `pm-titlepage()[...]` (doc 06, Title page), `pm-toc`, `pm-lof`, `pm-lot`, `pm-idx`, `pm-index` (see Emission rules, Index terms), `pm-bibliography`, `pm-pages(format, start)` (starts a section of page numbers on the current page, doc 06), header/footer builders, page-layout switch. `pm-lof` and `pm-lot` take an array with the caption of every numbered element, `none` for one without a caption. For columns and page layouts `body.typ` calls Typst directly: `#columns(n)[...]`, `#colbreak()`, `#set page(columns: n)` (one column for a title page, then the number of the layout again) and `#set page(..pm-page-layout(name))`. The arguments `noted`, `after-kept`, `cell`, `reserve` and `whole` are described in How blocks are drawn. Keep each small; style lookups only through `resolved.typ`. `layout.scope_indent` is not in `resolved.typ`: Go applies it when it computes `base`. `numbering.heading.enabled` and `layout.page_start_levels` are not in it either: Go applies them when it writes the headings (see Emission rules).

### How blocks are drawn

In this section and in Emission rules, a block quote counts as a fenced div of class `quote` (doc 05, Layout model; D-61).

- `pm-p` draws nothing itself: it returns its arguments as labelled metadata (`<pm-p>`). `pm-heading` returns a native heading.
- `pm-setup` wraps the document in one `context`, placed after `set text(lang:)` because the language can change glyphs. It measures the edges of all families used by styles once per document, not once per block. Show rules inside it, for `<pm-p>`, `heading` (style `h<level>`) and the other elements, draw each block with its resolved style and the measured edges. Those for `<pm-p>`, `<pm-item>`, `<pm-table>`, `<pm-figure>` and `<pm-box>` are set by the container of the block (`pm-container`: the document, a fenced div, also `.columns`, or a title page), because the drawing depends on the container (see Words wider than the line).
- Paragraphs and list items are a plain `par`, with the offset as an indent of its lines (doc 05, Typst primitives), because Typst places a note on the page of its marker only when it sees the lines themselves (D-59). They are drawn as a block when one of these holds:
  - the style is `kind: box`, or has a background, `keep_with_next` or `keep_together`. This does not count for the paragraphs of a fenced div, whose frame and flags belong to the div;
  - `align` is `center` or `right` and the offset is not 0;
  - the paragraph or list item stands directly after a block with `keep_with_next`, or is the first block of a `.columns` div; later paragraphs of the div are plain. As a plain `par` with a note it could leave the heading before it alone on the page (`spike/031-footnotes-code/out/1-after-heading.txt`).
- `keep_with_next` becomes `block(sticky: true)`. The keep flags also work across the weak `v` between blocks (INV-BE-3).
- `keep_together` of a block other than a figure (INV-PAGE-6) has two forms:
  - In the page flow: `block(breakable: false)`. A note in an unbreakable grid cell can land on the page before its marker (`out/1-plain.txt`, `keep` against `keep-single`).
  - Inside a `.columns` div, and directly after a block with `keep_with_next`: an unbreakable grid cell inside a block. The library also uses this form for captions, for a title page too tall for one page, and for the blocks that it draws itself for `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}`. In the last column of a `#columns(..)` that starts below the top of a page, Typst 0.15.1 does not move a `block(breakable: false)` to the next page (`spike/029-layouts/out/results.txt`). In the tagged PDF the grid cell adds two `Div` levels to the block. veraPDF 1.30.4 passes documents with such blocks for all five values of `output.pdf_standard` (`a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`; Results of task 038, repeat with `scripts/visual-038.sh`). PDF/UA was not checked.
- A figure is one `block(breakable: false)` when all of these hold: its caption has a note, it stands outside every div (also `.columns`), it is not the first block of a list item, it does not stand directly after a block with `keep_with_next`, and its caption is lower than half the page body. In every other figure, `keep_together` is an unbreakable grid cell around image and caption (INV-PAGE-6, with its exception for figures), and without `keep_together` the figure can break.
- A heading with a note, outside `.columns` divs, is one unbreakable block, sticky as its style says, that also holds a reserve: the gap to the next block (0 if no block follows in the same list item or div) and three lines of `body`. A `v(-reserve)` after it takes the space back. So the heading moves to the next page together with its note.
  - Exception: directly before a heading that starts a page (INV-PAGE-8), the block has no reserve, because no text follows it on its page. It stays one unbreakable block. This also holds when the heading with the note is the last block of a list, and when only `{appendix}`, `{continue}` or empty divs stand between the two headings.
  - A heading with a note in a fenced div keeps the reserve, also when the div is followed by such a page start. So does one before `{pagebreak}`, `{pages}`, `{layout}`, `{colbreak}` or a title page (known limit, doc 06, Footnotes).
- In a plain `par` with a note, the costs of widows and orphans are 0%. Typst keeps two lines together only after it has placed the note of the first one, so the lines would move to the next page without their note.
- Go decides what depends on the content and the neighbours of a block, because it knows them and computes the gaps. It passes the result to the library as arguments, only where they apply:

  | Argument | Of | Meaning |
  |---|---|---|
  | `noted: true` | `pm-p`, `pm-item` | the text has a footnote: no widow and orphan costs; no effect when the text is drawn as a block |
  | `after-kept: true` | `pm-p`, `pm-item` | directly after a block with `keep_with_next`, or first block of a `.columns` div: drawn as a block |
  | `cell: true` | every block with `keep_together`, except figures | the grid cell form of `keep_together` |
  | `reserve: <gap>` | `pm-heading` with a note, outside `.columns` divs | the gap to the next block; the library adds the three lines |
  | `reserve: false` | `pm-heading` with a note, directly before a heading that starts a page | one unbreakable block without a reserve |
  | `whole: true` | `pm-figure` | the figure is one `block(breakable: false)`; the library itself checks the height of the caption |

- A title page, with or without notes, is drawn in `context`, which measures the content and the notes. It is not drawn in `layout`, because Typst does not see the notes there. If all fits on the page with more than 0.01pt to spare (less can be a rounding rest of content that does not fit), the box is a `block(height: 1fr)` with the alignment of `valign` inside it, so it is as high as the page body or the space above the notes. Otherwise a title page without notes is a box that breaks across pages, and one with notes has no box (doc 06, Title page).
- These rules need no extra layout passes, and the positions of blocks in a document without notes do not change (`out/1-same.txt`: 400 positions, all equal).
- Evidence: `spike/023-block-styles` (`run.sh`, `out/results.txt`). With the flags on, no page break falls between kept blocks or inside a `keep_together` block; with them off, it does. A block carried as metadata sees the surrounding `lang` and size, and `measure()` draws it.
- That `context` does not restrict page or document settings: `set page` and `set document` take effect inside it, so they can be set in `pm-setup` or later from `body.typ` (checked with Typst 0.15.1, backlog 023).

### Words wider than the line

The rule and its limits are in doc 03, Words wider than the line (D-72). Typst has no setting for it, so the library does it with `pm-fit(width, body)`. Evidence: `spike/066-long-words` (`run.sh`, `out/`).

- `pm-fit` measures each word as a whole, also with emphasis or inline code inside. It puts breaks between the characters only of the words that are wider than `width`. The words after such a word, up to the next space, keep a break before them, because a break changes how Typst reads the rest of an address. Without a word that is too wide it returns `body` itself, so the output does not change.
- It finds the places where Typst breaks by itself by measuring. Next to a formula, reference or citation this is not reliable, so there it also measures the parts together: when each part fits but all of them together do not, they count as one word. The library has only short lists of characters: white space, brackets and punctuation that stay with their neighbour, quotation marks, and ideographs.
- The break is an empty `box()`. It shows no hyphen and adds nothing to the text of the PDF, while U+200B and U+00AD become part of the text (`out/separators.txt`). The emitter adds nothing either, so INV-BE-1 is unchanged.
- The width is computed, not asked from `layout()`: the column width of the page, minus offset, frame and hanging indent. With `layout()` around the paragraph, the note was on another page than its marker in 6 of 15 positions; with the computed width in 0 of 15 (`out/methods-notes.txt`; D-59).
- Each container hands the width of its area down to its blocks as a function, in its show rules, because `measure()` sees these too. A function is needed because the page layout can change inside the document. Therefore the show rules of the container also draw `pm-item` and `pm-table`. Columns inside a container hand down the width of one column; in nested containers only the innermost rule counts. A footnote gets the column width of the page, and the caption of a figure the width of the area in which the figure is drawn.
- Only Typst knows the width of a table cell, so there `pm-fit` gets it from `layout()`. This is done only in a table with a word wider than an equal share of the table width (without the cell padding). In every other table each word fits its cell, because Typst makes a column as wide as its longest text, or at least as wide as an equal share. The column widths do not change (`out/columns.txt`).
- `pm-fit` measures citations too, always as the whole citation group that stands in the document. Typst finds the text of a measured citation only through the same group in the document, and otherwise stops with `citation could not be located`. So `pm-fit` never cuts a group and never puts a break inside one.
- Headings and the other places that doc 03 lists as not covered are drawn without `pm-fit`.
- The method uses four Typst functions that have no public name: those of a sequence, of styled content, of a space and of an escaped character. When the pinned version changes, the tests of this rule must be run again.

## Emission rules

- INV-BE-1: All text is escaped so that no source character is interpreted as Typst markup (INV-SRC-5). A property test with random printable strings checks round-trip.
- INV-BE-2: Each block is emitted with its style name; the library applies the resolved style. Exception: a raw Typst block has no style (see Raw Typst blocks below). Native paragraph/block spacing is set to zero, including the built-in heading and quote spacing (method in doc 04 INV-STY-6). For every font family used by a style (body, every style font, and the code font of `code` and inline code), `pgm.typ` measures, once per family and after `lang` is set, the probe string in the four variants of doc 04 (the built-in probe in `pgm.typ`, never replaced, followed by `text.edge_probe_extra` from `resolved.typ`, whitespace removed; doc 04) with `measure()` at 100pt (`top-edge: "bounds"`, `bottom-edge: "baseline"` for `top`; `top-edge: "baseline"`, `bottom-edge: "bounds"` for `bottom`; divided by 100pt), takes the largest `top` and the largest `bottom`, and sets `set text(top-edge: <top>em, bottom-edge: -<bottom>em)` for text in that family as constant lengths; edges are never shared between families (e.g. `show raw: set text(...)` with the code font's own edges). It emits `line_gap` as `par(leading:)` (doc 04, D-18). Exception: between the rows of a multi-line formula it uses Typst's own row gap of `0.65em`, not `line_gap` (doc 07, Math). Method verified in backlog 040 (`spike/040-measured-edges/pm-edges.typ`, `measure-edges`). Every border (box, table, figure frame) is drawn inside the block's frame, so no stroke spills into a neighbour; method verified in backlog 039: `outset: -stroke/2` on `rect` and `block`, tables padded by half the stroke width (`spike/039-text-edges/out/summary.txt`, `pairs-*-new-inside`).
- INV-BE-3: Between sibling blocks the emitter inserts exactly one `v(space, weak: true)` with `space = style.Gap(a, b)` (doc 04: the plain sum `A.after + B.before`; nothing else is added at a boundary). First block of a flow: none. The content of a fenced div is a flow of its own (doc 04, Spacing model). A raw Typst block counts as style `body` on both sides (doc 04, Spacing model; D-63). All lengths are emitted as absolute `pt` (D-17). Inside `pm-toc` the library inserts the `v`, with lengths from a table in `resolved.typ` that Go computes with `style.Gap` for each pair of `toc_title` and `toc_1..3` (D-45). For its neighbours, `{toc}` starts with `toc_title` and ends with the style of its last entry, or `toc_title` if it has none. `{lof}` and `{lot}` use the same table with the entry style `toc_2`. For its neighbours, each starts with `toc_title` and ends with `toc_2`, or `toc_title` if it has no entries. `{index}` uses the same table and, for its neighbours, starts with `toc_title` and ends with `toc_2`, or `toc_title` if it has no entries. For `{bibliography}` Go computes `Gap(toc_title, bibliography)` between title and list, and `Gap(bibliography, bibliography)` between entries. Typst draws the entries, so there is no `v` between them: the library sets the entry gap as both `par(spacing:)` and `block(spacing:)` inside the list block, because numeric styles use the first and author-date styles the second (`spike/030-bibliography/out/results.txt`). For its neighbours, `{bibliography}` starts with `toc_title` and ends with `bibliography`, or `toc_title` if the document has no citations. Typst also places the footnotes, so their gaps are native spacing with lengths from Go: `Gap(body, footnote)` above the separator, and `Gap(footnote, footnote)` below it and between notes. They are `footnote.gaps.body` and `footnote.gaps.footnote` in `resolved.typ`.
- INV-BE-4: Headings use Typst's native heading element with a numbering function built from patterns, so outline and references work natively. Show rules draw number + gap + title with the hanging indent of doc 05 (INV-NUM-7) via measured width. Details confirmed in backlog 002 (`spike/002-numbering/`):
  - Go pre-parses each pattern into data in `resolved.typ` (an array of parts: literal string or token with style); `pgm.typ` builds the numbering functions for headings, equations and figure kinds from that data. Typst calls them in the context of the target, so references and outline show the target's displayed number.
  - Labels are passed to library functions as label values and attached directly after the element inside the function. A label written after the call (`#pm-h1[..] <x>`) fails with `cannot reference sequence`, because the function returns a sequence.
  - Element-counter resets (INV-NUM-2) are emitted as explicit `counter(...).update(0)` calls before each numbered level-1 heading (backlog 026). An unnumbered heading is emitted with `numbering: none` and without resets; Typst does not step the heading counter for it (INV-NUM-1).
  - Appendix start = appendix state update, then `counter(heading).update(0)`, then the element-counter resets (backlog 026).
  - References are built from `refs.<kind>` (doc 05); the number comes from a native `ref` with `supplement: none`. For a numbered level-1 appendix heading, the library adds the locale appendix word in the heading and in the TOC entry (doc 05 INV-NUM-3).
  - Lists of figures/tables show `Figure 1.1 Caption` without `caption_sep`. They do not use the outline of Typst, so in the tagged PDF their entries are plain `P` with `Link`, without the `TOC` and `TOCI` of `{toc}`. Nothing in v1 requires these tags (FW-10).
- INV-BE-5: Lists are drawn by `pm-item` (not Typst's built-in list) to guarantee offsets and hanging indent independent of engine defaults.
- INV-BE-6: `hyphenate: false` and `smartquote(enabled: false)` are emitted explicitly from config (D-07). Smart quotes do not apply to header and footer texts and metadata, which are emitted as strings (doc 04, pgm.yml defaults; doc 06, Placeholders). `lang` is emitted from `language`; when `language` is not set, no `lang` is emitted and Typst uses its own default, `en` (doc 10, Language).
- INV-BE-7: Every emitted block records source position in the source map, also a block nested in a fenced div or block quote (see Generated files).
- INV-BE-8: The emitter never drops content. A node it cannot emit is the error `E-EMIT-UNSUPPORTED` at the node's position; all are reported together (D-40), in document order. Only the outermost unsupported node is reported, not the nodes inside it. Hint: `remove it; this version of pgm cannot output it yet`. Exit code 1. `pgm build` emits before it locates Typst, so the error does not need Typst. `pgm check` does not emit and does not report it. A label prints nothing, so a label that is not emitted yet is not dropped content.
- Heading numbers off (D-75): with `numbering.heading.enabled: false` the emitter passes `numbered: false` to `pm-heading` for every heading outside the appendix, exactly as for `{-}`. Headings in the appendix are emitted as with `true`. The library has no switch of its own, and the patterns of `heading.levels` stay in `resolved.typ` for the appendix.
- Headings that start a page (D-76, INV-PAGE-8): Go decides which headings start a page, because it knows the level, the container, the columns of the active layout and whether the current page is empty. Before such a heading the emitter writes the same page break as for `{pages}`, on lines of its own, and only if the page is not empty. The call of `pm-heading` for this heading does not change; that of a heading with a note directly before it gets `reserve: false`.
  - The break takes the place of the gap: no `v` is written between the block before it and the heading (INV-BE-3). Like a gap, the break belongs to no block and has no entry in the source map.
  - After a title page, the break that ends it is the only one.
  - With an empty list `body.typ` has no such break.
  - Footnotes next to the break, checked with Typst 0.15.1 for notes of 1, 4 and 8 lines (`spike/069-page-starts`: `run.sh`, `out/results.txt`):
    - A heading with a note directly after the break has its whole note on its page.
    - A heading with a note directly before the break is drawn without a reserve (How blocks are drawn). Its note always starts on its page. With a reserve of 48pt the note started there too, but the heading moved to the next page 48pt earlier, and a note of several lines continued on an extra page 48pt earlier. As a breakable sticky block, the note could start on the page before or after the heading.
    - A note that does not fit below the heading can still continue on a page of its own before the page start, as after a plain paragraph.
- PDF metadata (D-52): `main.typ` sets `title`, `author` and `keywords` from `pgm.yml` (doc 04, Document metadata) with one `set document(...)`.
  - Values are string data, never markup: each is emitted as an escaped Typst string literal, so no character of it is read as markup or code (INV-BE-1). `author` and `keywords` are emitted as arrays of strings, also with one item.
  - A key that is not set, or is an empty list, is not emitted. Without any of the three there is no `set document`.
  - `subtitle` and `date` are not written to the PDF metadata. `document(date:)` is never set (D-37, see Running Typst).
- Inline emphasis (doc 03, Elements) is emitted as direct Typst calls, without library functions:
  - Bold is `text(weight: "bold")`, not `strong`: `strong` adds to the current weight and can select a face whose edges were not measured (doc 04, Text edges).
  - Italic is `text(style: "italic")`, not `emph`: `emph` toggles, so italic text inside an italic style would become upright.
  - Underline is `underline(...)`.
  - Nested emphasis nests the calls. Inside a style that is already bold, italic or underlined, the text stays bold, italic or underlined (checked with Typst 0.15.1).
  - White space at the edges of emphasized parts and between them is kept, and none is added.
  - Text that directly follows an emphasized part is never read as a continuation of the Typst call, for example when it starts with `(`, `[`, `.` or `;` (INV-BE-1).
- A hard line break (doc 03, Hard line breaks; D-62) is emitted as `#linebreak();`, both forms alike and whatever follows. With the semicolon, text after it that starts with `(`, `[`, `.`, `;` or `\#` is printed as text (checked with Typst 0.15.1).
- Raw Typst blocks (doc 03, Raw Typst; D-63) are emitted as `#[`, a line end, the text of the block unchanged, a line end if the text is not empty and does not end with one, and `]`, on lines of their own:
  - The brackets are the scope of the block: its `#set`, `#show`, `#let` and `#import` end at the `]`.
  - The line end before the `]` is needed because a trailing `// comment` would otherwise swallow it.
  - The block is always separate from its neighbours: text after it never joins its paragraph. Without a gap (`v`) or a paragraph break between them, Typst would join them (checked with Typst 0.15.1).
  - `pgm` adds no offset: in a list item or under a heading the content starts at the left edge of the area (the text area, column or div), not at `base`.
  - Known limit: an unbalanced `]` in the block closes the scope early. `pgm` does not check it.
- Inline code (doc 04, Markdown element to style) is emitted as `#raw("...");`, a string literal escaped like the other string data. The library cancels Typst's own size of `0.8em` for raw text and sets the text edges of the font of `code`.
- Code blocks (doc 03, Code blocks) are string literals too. Go turns CRLF into LF, expands the tabs and removes the final line end. When the block ends with a blank line, the final line end stays in the string, because Typst ignores one at the end; so the blank line is printed. A language that is not in the list of `resolve` (doc 03, Code blocks) is not passed to Typst.
- Footnotes (D-59): the emitter writes `#pm-note(<number>)[...];` at the marker. The number only identifies the note; the printed number comes from Typst and can differ (doc 06, Footnotes). It returns metadata labelled `<pm-note>`; a show rule in `pm-setup` turns it into a native footnote, or, for a marker with a number that came before (a repeated table header), into a reference to the first note. The table of contents hides `<pm-note>`. The emitter leaves notes out of the text of `{chapter}` and of the captions for `{lof}` and `{lot}`. `show footnote: none` would not do: the hidden copy still takes a number.
- Chapter text (D-22, D-69): `{chapter}` has two sources (doc 06, Placeholders). For the titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` it is the locale label in `resolved.typ`: the library writes `#metadata(<label>)<pm-title>` inside the paragraph of the title, before its text, so that it is on the page of the title's first line. An empty label gets no mark. The header queries `<pm-title>` along with the level-1 headings and `<pm-chapter>`. For level-1 headings it is `#metadata(<value>)<pm-chapter>`, which the emitter writes after each of them. The value is the heading text without number, footnotes, citations and emphasis; inline code is its plain text, emitted as a string (`#"...";`), so that its quotes and spaces stay as written. It is always content (`[...]`), escaped like the heading (INV-BE-1), so that smart quotes, references and math look as in the heading.
- Bibliography (D-57): `{bibliography}` is emitted as `#pm-bibliography(bibliography("bibliography.bib", title: none, style: "..."))`, where the style is the built-in name or `bibliography.csl`. The native call stands in `body.typ`, so that an unknown style is reported at the line of `{bibliography}`.
- Citations in copies (D-57): the table of contents hides them with `show cite: none` (`spike/030-bibliography/out/results.txt`). The emitter leaves them out of the text of `{chapter}` and of the captions for `{lof}` and `{lot}`.
- Index terms (D-56): `resolve.Check` numbers the terms in document order and returns the sorted entries, each with the numbers of its terms. The emitter writes a term as its content followed directly by `#pm-idx(<number>)`, and `{index}` as `#pm-index(<entries>)`. The mark stands after the term, because Typst can put a mark before it on the previous page.
  - `pm-idx` returns metadata labelled `<pm-term>`; a show rule in `pm-setup` turns it into the metadata `<pm-idx>` that `pm-index` queries. The table of contents hides `<pm-term>`, so its copies of headings leave no mark.
  - The emitter writes no mark in the text of `{chapter}` and in the captions for `{lof}` and `{lot}`.
  - `pm-index` uses only the first location of each number, because Typst repeats the marks of a repeated table header.
  - Known limit: the mark switches off kerning between the term and a character directly after it, as any `#metadata` does in Typst. The text can be up to about 1pt wider there at 11pt, so a line can break one word earlier. A term followed by a space is not affected.
- Display math: the emitter writes a line end (`\n`) before the closing `$`, because a trailing `// comment` or backslash in the source would otherwise swallow the delimiter.
- Inline math (D-60) is emitted as `$<source>$`, without white space next to the delimiters, so it is never display math. The source is never changed or escaped (INV-SRC-7). Two exceptions, which can apply together:
  - When the source contains `//` or `#`, or ends in a backslash, one line end (`\n`) is written before the closing `$`. It adds no visible space. For `//` and a backslash the reason is the same as in display math. For `#`: after a source that ends in `#` or `#context`, Typst would read the closing `$` as the start of a nested formula and silently print the text after it as math; with the line end it reports an error. Known limit: a bracket opened after `#` and closed in a later formula of the same block (`$a #[$ b $] c$`) is not covered.
  - When the source starts with a Unicode `White_Space` character, `/**/` is written after the opening `$`. White space in the math capture rules (doc 03) is only space, TAB, CR and LF, so a formula can start with, for example, U+00A0, and Typst could otherwise read it as display math.

## Running Typst (`internal/typst`)

- Locate: `--typst-path`, then `<home>/bin/typst`, then `PATH`. `<home>` is `$PGM_HOME`, default `~/.pgm` (when unset or empty; D-42). If no home directory is known, that step is skipped. An unusable `--typst-path` is the error `E-TYPST-MISSING`; the next locations are not tried. An empty one (`--typst-path ""`, for example from an unset shell variable) counts as given and is unusable. Verify the Typst version equals the version pinned in the `pgm` binary: constant `PinnedTypstVersion = "0.15.1"` (D-14), compared with the second whitespace-separated field of `typst --version` (output form: `typst 0.15.1 (9dfd3a08)`). Mismatch = error `E-TYPST-VERSION` with install hint; `--allow-typst-mismatch` for development prints the warning `W-TYPST-VERSION` instead. A binary whose version cannot be read is always the error `E-TYPST-VERSION`, also with `--allow-typst-mismatch`. Missing Typst is the error `E-TYPST-MISSING`. The hint of `E-TYPST-MISSING` and `E-TYPST-VERSION` also names `pgm setup typst` (see Installing Typst).
- Invocation: `typst --color never compile --root <project> --creation-timestamp 0 --font-path <fonts...> [--ignore-system-fonts] [--pdf-standard <std>] build/main.typ build/<output.file>`. `<fonts...>` is `fonts.paths` (doc 04). Flag names confirmed against 0.15.1 (backlog task 001). `--color` is a global flag and goes before `compile`; `never` gives plain text even on a terminal. `--font-path` may be repeated. The input file must be inside `--root`, otherwise Typst fails. `output.pdf_standard` (doc 04) is passed as `--pdf-standard <std>` when it is not `null`.
- Environment: Typst runs with the project root as working directory. `TYPST_*` variables are removed from its environment, because Typst reads options from them, which would be hidden inputs (INV-ARCH-1).
- Date: `pgm` always passes `--creation-timestamp 0` (D-37), so the PDF dates are 1970-01-01T00:00:00Z and `datetime.today()` in raw Typst returns 1970-01-01. The flag overrides an inherited `SOURCE_DATE_EPOCH`. The emitter never sets `document(date:)`: `date: none` is an error for every PDF/A value of `output.pdf_standard`.
- Embedded Typst fonts stay enabled: `pgm` never passes `--ignore-embedded-fonts` (D-14). The pinned binary fixes them, so they are reproducible and a safe fallback. Which font Typst uses when two sources have the same one: doc 10, Fonts.
- Exit codes of Typst: 1 = at least one error; 0 = success or warnings only; 2 = CLI usage error (e.g. bad `--pdf-standard` value). Exit 0 does not mean "no problems": warnings must still be parsed. Any non-zero exit of `typst compile` gives `pgm` exit code 1; a Typst process that cannot be started after the version check gives exit code 4 (doc 09).
- Font list: `typst fonts --variants` (doc 10) runs with the build's font flags, the same removal of `TYPST_*` variables and the project as working directory.

### Installing Typst (`pgm setup typst`)

Installs the pinned version to `<home>/bin/typst` (D-42). Assets are `typst-<target>.tar.xz` at `https://github.com/typst/typst/releases/download/v0.15.1/<asset>`; the sha256 of each archive is pinned in the binary:

| Platform | `<target>` | sha256 |
|---|---|---|
| linux/amd64 | `x86_64-unknown-linux-musl` | `a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c` |
| linux/arm64 | `aarch64-unknown-linux-musl` | `5aa8d74a3d906e60ea12a66ac2f37f8eef1b14cbad7182a745e393a10c23dcee` |
| darwin/amd64 | `x86_64-apple-darwin` | `7f9fdd9584866245de9a79e0add8f9236fae6f40a8a45e2c4771ccc14db4e0fa` |
| darwin/arm64 | `aarch64-apple-darwin` | `48f62ed034aa3a7978309579ac6ca00045e2ef0da73114e8af27cfd8e74dc05a` |

Order of the steps:

1. Check the platform.
2. If the target already has the pinned version, print `Typst 0.15.1 is already installed: <path>` and exit 0 without a download. A target of another version or an unreadable one is replaced.
3. Look up `tar`. It needs `xz` for these archives. macOS `bsdtar` is not verified on a Mac.
4. Download the archive and verify its sha256.
5. Run `tar -xOf <archive> typst-<target>/typst` and write its stdout to a temporary directory inside `<home>/bin`; chmod 0755.
6. Verify the version of the new binary, then rename it over the target. Print `Typst 0.15.1 installed: <path>`.

The temporary directory is always removed. On any failure the old binary stays.

All errors have exit code 3, the prefix `pgm` and a hint; the hint does not name `pgm setup typst`:

| Code | Meaning |
|---|---|
| `E-SETUP-PLATFORM` | no pinned asset for this platform (includes Windows); hint: install manually |
| `E-SETUP-DOWNLOAD` | network error or an HTTP status other than 200; names the URL |
| `E-SETUP-CHECKSUM` | the sha256 differs; names the expected and the actual value; nothing is installed |
| `E-SETUP-INSTALL` | `tar` is missing (reported before the download) or fails (with its stderr); a write fails; no home directory is known (hint: set `PGM_HOME`); the new binary fails the version check |

### Diagnostics

- Typst writes diagnostics to stderr. `pgm` parses the **human** format (the default `--diagnostic-format human`). The short format is not used for mapping: it drops hints and the include/call trace. Golden test inputs are the samples in `spike/001-environment/errors/`.
- Human format, one diagnostic:
  - header `^(error|warning): (.*)$`: only the first line of this form in the output, or one directly after a blank line;
  - zero or more continuation lines of the message (see below);
  - optional location line `^\s*┌─ (.+):(\d+):(\d+)$`, followed by a source excerpt with `^^^` marks;
  - zero or more hints `^\s+= hint: (.*)$`, always indented;
  - zero or more trace frames `^\s*while .* at (.+):(\d+):(\d+)$` (`while calling` / `while including`), each followed by a code line;
  - a blank line.
- Multi-line messages: Typst prints the continuation lines of a message as they are, without indentation. `panic("a\nb")` gives `error: panicked with: a`, then `b`, then the location line (checked with Typst 0.15.1).
  - The message ends at the first location line, hint line, trace frame or blank line, or at the end of the output. Its lines are joined with one space, because doc 09 prints one line per message. A CR at a line end is removed.
  - So a continuation line that starts with `error: `, `warning: ` or an unindented `= hint: ` belongs to the message.
  - Hints do not continue: no multi-line hint was observed. A line after a hint that has no known form is skipped.
  - Limit: some message lines cannot be told apart from the format. After a blank line inside a message the rest is lost, and a header-form line directly after that blank line becomes a separate diagnostic. A line that looks exactly like a location, an indented hint or a trace frame is read as one.
- Some diagnostics have no location (no `┌─` line), e.g. PDF standard errors; they can still carry hints. They are reported without a source position, with the prefix `pgm`.
- Positions: lines are 1-based; columns are 0-based and count Unicode code points (not bytes, not display width; a tab counts 1). `pgm` adds 1 to the column before printing (doc 09 uses 1-based columns). Paths are relative to the current directory of the Typst process, not to `--root`.
- Typst stops evaluation at the first error, so one run may report fewer errors than the file contains.
- Mapping: map the location through the source map (see Generated files). If the location is in `pgm.typ`, walk the trace to the first frame in `build/body.typ` and map that frame. Limit: an error raised while `pm-draw` runs has no such frame, because a show rule calls it, so it is reported at `build/pgm.typ`. One known case: a `.bib` key equal to a mangled label (INV-REF-4), such as `pm-fig-x` in a document with the reference `{@fig:x}`; `pgm check` does not report it. Errors in the content of a block map to the right line. A location in `build/bibliography.bib` or `build/bibliography.csl` is reported at the same line and column of the original file, named as written in `pgm.yml`, because the copies are byte-identical (D-57). 1 is added to the column, as for locations that cannot be mapped.
- Codes: a Typst message without a code of its own is `E-TYPST-COMPILE` (error) or `W-TYPST-COMPILE` (warning). Several Typst hints are joined with `; `; without hints none is printed. The form depends on the location:

  | Case | Output |
  |---|---|
  | mapped; no column, because the source map holds only lines | `intro.md:6: error E-TYPST-COMPILE: ...` |
  | in a copy of the `.bib` or CSL file | `refs.bib:12:3: error E-TYPST-COMPILE: ...` |
  | location that cannot be mapped | `build/main.typ:2:1: error E-TYPST-COMPILE: ...` |
  | no location | `pgm: error E-TYPST-COMPILE: ...` |
  | Typst failed, but no error was parsed (also when only warnings were parsed) | `pgm: error E-TYPST-COMPILE: typst failed with exit code 101: <stderr on one line>` |

- Font warnings: Typst reports a missing family as `warning: unknown font family: <lowercased name>` and exits 0. `pgm` turns it into `W-FONT-MISSING` (doc 10). `pgm build` reports each missing family once, never at `build/pgm.typ`:
  - Position: that of the first warning about the family that maps to a content file; without one, the prefix `pgm` and no position.
  - Place in the output: that of the first warning about the family.
  - Other repeated Typst warnings are not merged.
- No usable font: if Typst finds no font at all, it gives no message, exits 0 and writes a PDF without text. This cannot happen with the official binary, which embeds fonts (D-14), but the version check also accepts other builds of the same version. `pm-setup` therefore measures the letter `x` and fails if its width is 0pt. `pgm` reports this assertion as `E-FONT-NONE` with the prefix `pgm` and no position; no PDF is written. Limit: only `x` is measured, so a build without embedded fonts also gives `E-FONT-NONE` when the only font lacks `x`, although it could print other letters.

## Static vs dynamic

| Static (Go, at compile) | Dynamic (Typst, at render) |
|---|---|
| sizes, margins, styles, inheritance | page breaking |
| which headings have a number, and which start a page | position of each heading on its page |
| number patterns and formats | counters, current numbers |
| spacing gaps | page numbers, also in the TOC and the lists of figures and tables |
| index entries and their order | page numbers of the index |
| label validation | reference resolution, citations, bibliography |
| header/footer templates | `{page}`, `{pages}`, `{chapter}` values |

## Fallback

None. Spike S0.2 passed (backlog 002), so the Go-side numbering fallback is not used (D-09).
