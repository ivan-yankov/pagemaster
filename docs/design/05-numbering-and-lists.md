# 05. Numbering and lists

Covers R-NUM-1..10. Numbers come from Typst counters (D-09); formats come from config.

## Pattern language

A pattern is a string with tokens:

| Token | Meaning |
|---|---|
| `{h1}`..`{h6}` | current counter of heading level k (appendix counter replaces `{h1}` inside appendices, see INV-NUM-3) |
| `{n}` | the element's own counter (for headings: the counter of its own level) |
| `{x:style}` | token with number style: `arabic` (default), `roman` (I, II), `roman_lower`, `alpha`, `alpha_upper` |

Any other characters are literal (enclosures, dots, spaces). Unknown tokens and unknown number styles are errors (`E-CFG-PATTERN`, doc 04). Names are case-sensitive and contain no spaces. An unbalanced `{` or `}` is also `E-CFG-PATTERN`, so a literal brace cannot be written. `numbering.appendix.pattern` must contain `{n}`; without it, it is `E-CFG-PATTERN`.

Patterns are `heading.levels`, `list.ordered` and the `pattern` keys. `list.bullets` and `caption_sep` are literal text: `{` and `}` have no meaning there.

- `numbering.list.ordered` accepts only the token `{n}` (with any number style), the number of the item. `{h1}`..`{h6}` there are an error `E-CFG-PATTERN`. `{n}` is required only in `numbering.appendix.pattern`.
- `numbering.list.ordered` and `numbering.list.bullets` must have at least one entry; an empty list is `E-CFG-VALUE` (doc 04).
- A counter can be 0: an element before the first level-1 heading or right after `{appendix}`, a skipped level, or an element outside the appendix when heading numbers are off (see Heading numbers off). Zero is shown as `0` in the arabic and alpha styles, `N` in `roman` and `n` in `roman_lower`, equal to Typst 0.15.1. Typst warns that zero in alpha will become an error in a future version.
- Limit: roman numbers computed in Go (list numbers) repeat `M` from 4000 on (`MMMM`), while Typst 0.15.1 draws overlined letters. 0 to 3999 are equal.

```yaml
numbering:
  heading:                        # one pattern per level used (INV-NUM-13)
    enabled: true                 # false: no heading numbers outside the appendix (see Heading numbers off)
    levels:
      - "{h1}."                   # 1.
      - "{h1}.{h2}."              # 1.1.
      - "{h1}.{h2}.{h3}."         # 1.1.1.
    gap: 0.5em                    # space between number and title
    min_width: 0pt
  # Flat roman variant:  levels: ["{h1:roman}.", "{h2}."]
  appendix: { pattern: "{n}" }    # label word comes from locale
  equation: { pattern: "({h1}.{n})", reset_on: h1 }   # or "({n})" with reset_on: never
  figure:   { pattern: "{h1}.{n}", reset_on: h1, caption_sep: ". " }
  table:    { pattern: "{h1}.{n}", reset_on: h1, caption_sep: ". " }
  scheme:   { pattern: "{h1}.{n}", reset_on: h1, caption_sep: ". " }
  list:
    ordered: ["{n})", "{n})", "{n})"]       # per nesting level, last repeats
    bullets: ["●", "○", "–"]                 # per nesting level, cycle
    marker_min_width: 1.5em
    gap: 0.5em
refs:
  heading:  "{name} {number}"     # name from locale, number = displayed number
  appendix: "{name} {number}"
  equation: "{number}"            # displayed number already includes enclosure
  figure:   "{name} {number}"
  table:    "{name} {number}"
  scheme:   "{name} {number}"
```

The values in the `numbering:` and `refs:` blocks above, and in the `layout:` block under Global offsets, are the defaults of the base template (`layout.yml`). Only the commented variants are not. By default there are three heading levels, so a numbered level-4 heading is `E-NUM-LEVEL`; a project that needs more levels sets `numbering.heading.levels`.

Reference formats (`refs`), one per kind:

- The label kind selects the key: `sec` heading, `app` appendix, `eq` equation, `fig` figure, `tbl` table, `sch` scheme. Any other key is `E-CFG-UNKNOWN-KEY`.
- A format has only the tokens `{name}` (the locale word, doc 10) and `{number}` (the displayed number), without a number style. `{number}` is required. An unknown token, an unbalanced brace or a missing `{number}` is `E-CFG-PATTERN` (doc 04).
- All other characters are printed as written; no no-break space is added.

- INV-NUM-1: A numbered level-k heading increments counter k and resets counters k+1.. . A heading is unnumbered when it has `{-}`, or when `numbering.heading.enabled` is `false` and it is outside the appendix (D-75); every other heading is numbered. An unnumbered heading, at any level, shows no number and changes no counter: neither the heading counters nor the element counters (INV-NUM-2), in the main part and inside an appendix. A numbered heading after it continues the current counters: after `# A`, `## A1` (1.1) and `# B {-}`, the next numbered level-2 heading is 1.2. INV-NUM-10 and INV-NUM-11 apply to unnumbered headings too.
- INV-NUM-2: `reset_on: h1` resets the element counter at each numbered level-1 heading (and at each appendix start). An unnumbered level-1 heading does not reset it, because `{h1}` does not change and the numbers would repeat. `never` is document-global. Typst does not reset element counters at headings by itself (backlog 002, `spike/002-numbering/out/t2-noreset.txt`), so `pgm` emits the resets explicitly: before each numbered level-1 heading and at the appendix start, one counter reset per element kind with `reset_on: h1` (doc 08).
- INV-NUM-3: Inside `{appendix}` the level-1 counter uses `numbering.appendix`; dependent patterns using `{h1}` show the appendix number in the number style of the `{n}` token of `numbering.appendix`. The style written in the `{h1}` token is ignored there: `{h1:roman}` shows `A` when the appendix pattern is `{n:alpha_upper}`. With the default arabic pattern, elements of appendix 1 have the same numbers as those of chapter 1 (`Figure 1.1`); set `numbering.appendix.pattern: "{n:alpha_upper}"` to avoid it. A numbered level-1 appendix heading shows `names.appendix` (doc 10), a space and its number, in the heading and in its TOC entry. The word is part of the number box (INV-NUM-7), but not of the displayed number, so references and `{h1}` do not repeat it. An unnumbered one shows only its title. `numbering.heading.enabled: false` has no effect inside the appendix: headings of every level keep their numbers there, level 1 also its word, and only `{-}` makes one unnumbered.
- INV-NUM-4: Enclosure characters belong to the pattern; the reference text uses the displayed number as is. This includes trailing literals: with heading pattern `{h1}.{h2}.` a reference reads `Section 1.1.` (known limitation, accepted; a separate reference number form is not supported).
- INV-NUM-5: A display equation is numbered unless `{-}`; label optional. An unnumbered equation shows no number and does not change the equation counter. The same holds for a figure, scheme or table with `{-}` and its counter: it prints only the caption text, without label word, number and `caption_sep`, and nothing without a caption.
- INV-NUM-13: `numbering.heading.levels` defines heading levels 1..len(levels). A numbered heading of a deeper level is an error `E-NUM-LEVEL`; patterns never repeat for deeper levels (a repeated pattern would keep its literal `{hK}` tokens and show wrong numbers). `resolve.Check` reports it at the heading, one error per heading (D-46). This also holds in an appendix: level 1 needs an entry in `heading.levels`, although its format comes from `numbering.appendix`. Hint: add a pattern to `numbering.heading.levels` or mark the heading `{-}`. An empty list is allowed: it defines no levels, so every numbered heading is `E-NUM-LEVEL` and only `{-}` headings can be used. It does not switch numbering off; `numbering.heading.enabled: false` does. Then headings outside the appendix are unnumbered (INV-NUM-1) and never give `E-NUM-LEVEL`, whatever their level. Numbered headings in the appendix still need their entry in `levels`. At most six entries are allowed (`E-CFG-VALUE`, doc 04).

### Heading numbers off

`numbering.heading.enabled` is a boolean, default `true`. With `false`, every heading outside the appendix behaves as if it had `{-}` (D-75):

- It shows no number, in the text and in the table of contents, where its entry stays (doc 06). It changes no counter, never gives `E-NUM-LEVEL`, and a reference to it is `E-REF-UNNUMBERED` (doc 07). Its layout is that of an unnumbered heading (see Layout model).
- `{-}` on such a heading is allowed and changes nothing.
- The appendix is everything after the first `{appendix}` at the top level, in all later content files and also in containers. Headings there keep their numbers at every level (INV-NUM-3).
- The other keys of `numbering.heading` are still checked. `levels` is used in the appendix; `gap` and `min_width` are used there and in the lists of figures and tables (doc 06).
- Equations, figures, tables and schemes keep their numbers. Outside the appendix the level-1 counter stays 0, so the base pattern `{h1}.{n}` prints `0.1`, `0.2`, and `reset_on: h1` never resets there. The resets at the start of the appendix and at each numbered level-1 appendix heading stay (INV-NUM-2). `pgm` gives no message about this.

Recommended settings with numbers off:

```yaml
numbering:
  heading:  { enabled: false }
  equation: { pattern: "({n})", reset_on: never }
  figure:   { pattern: "{n}", reset_on: never }
  table:    { pattern: "{n}", reset_on: never }
  scheme:   { pattern: "{n}", reset_on: never }
```

Elements are then numbered 1, 2, 3 through the whole document. With `{n}` and `reset_on: h1`, the numbers would start again in each appendix and repeat.

## Global offsets

```yaml
layout:
  indent_step: 1.2em      # offset added per nesting level
  scope_indent: true      # body text under a heading, numbered or not, or an item follows its offset (A-02)
```

`em` in `layout` and `numbering` lengths (`indent_step`, `gap`, `min_width`, `marker_min_width`) is relative to the `body` font size. Go converts them to absolute `pt` before emitting (D-17, INV-CFG-3), because Typst resolves `em` against the local font size: `1.2em` inside a 16pt heading is 19.2pt, not 13.2pt (backlog 003, S0.5).

`layout.indent_step`, `numbering.heading.gap`, `numbering.heading.min_width`, `numbering.list.gap` and `numbering.list.marker_min_width` must be 0 or greater. A negative value is an error `E-CFG-NEGATIVE` when the file is loaded (doc 04).

## Layout model (normative)

Definitions: nesting level k >= 1 is the heading level, or for a list item the number of list items that contain it within the innermost div, plus one; lists of both kinds count. `scope` = the innermost list item that contains the block, or the nearest preceding heading, whichever opened later, both within the innermost div; a heading inside a list item counts only until that item ends (INV-NUM-10). In this section, "div" means a fenced div other than `.columns`, or a block quote (see Block quote below). Blocks outside every div are measured in the text area of the page, or in their column when there are several (document, page layout or `.columns` div). Any heading, numbered or not, opens a scope for the text under it, with the `base` of its level. This scope is used for offsets only; `{continue}` has its own rule (see Ordered lists and `{continue}`).

```text
heading:    marker_x(k) = (k-1) * indent_step
list item:  marker_x(k) = list_base + (k-1) * indent_step
            text_x(k)   = marker_x(k) + max(marker_min_width, measured(marker) + gap)
```

- `base` is where body paragraphs start. It is 0 at document level, `(k_h-1) * indent_step` under a heading of level `k_h`, numbered or not, and the `marker_x` of the item inside a list item. When `scope_indent` is false, `base` is 0 everywhere, also inside nested items (D-47, D-48); the `marker_x` and `text_x` of items keep their nesting offsets.
- Fenced div (D-54):
  - The div is placed like a figure: from `base`, or from `text_x` as the first block of a list item, to the right margin. A title page always has the full text width.
  - Inside, a new area starts at the left edge of the content, after border and padding, and ends at its right edge. `base` is 0 there, and the offsets of headings and lists count from it. For the blocks inside, also a nested div, "right margin" and "right edge" in this document mean the right edge of that content, and "text width" its width.
  - Lists inside start at level 1 again for offset, pattern and bullet.
  - After the div, the `base` and list level from before it apply again, also when a heading is inside it.
  - `{continue}` does not change (see Ordered lists and `{continue}`).
- Block quote (D-61): it counts as a fenced div of class `quote`. Every rule for fenced divs in docs 04, 05, 06 and 08 holds for it, with one difference in layout: its left edge is one `indent_step` further to the right, that is at `base` + `indent_step`, or at `text_x` + `indent_step` as the first block of a list item. The right edge does not move.
  - The step does not depend on `scope_indent`. A nested quote starts one more `indent_step` to the right of the left edge of the outer one.
  - A fenced div `::: {.quote}` has the same style, but not this step.
- A `.columns` div does not change `base`, list levels or scopes. Its columns divide the area around it, and offsets count from the left edge of each column (D-55). As the first block of a list item, the div stands below the marker line, and all its blocks, also the first one, are placed like later blocks of the item: from `base`, not from `text_x`. So blocks side by side or one below the other are aligned.
- `list_base` is the `base` in force where the outermost list within the innermost div starts. Nested lists use the same value, so nesting is counted once.
- An item changes `base` only until it ends; then the `base` from before the item applies again. A paragraph after a nested list starts at the `marker_x` of the item that contains it, unless a heading came before it in that item; then the `base` of that heading applies (until the item ends). A paragraph after an outermost list starts at `list_base`.
- `base` never moves a heading, also inside a list item. A heading inside a list item sets `base` for the paragraphs after it until that item ends. It does not move the items of the list or of lists nested in it.
- Level 1 headings have marker_x = 0 (no indent).
- An unnumbered heading is laid out like a numbered one of its level, without the number: its title starts at the `marker_x` of its level, where the number would start. `gap` and `min_width` do not apply, and continuation lines start at the same x. With `align: center` or `right`, its lines are aligned as INV-NUM-7 says.
- A display equation, figure, table or code block is placed between a left edge and the right margin. The left edge is `base`; for the first block of a list item it is `text_x`. The `align` of its style (base default `center`, for `code` `left`) applies in this area. A later block of an item therefore uses the item's `marker_x`, as long as `base` is the `marker_x` of the item (see `base` above). With `scope_indent: false` the area outside list items is the full text width.
- For a `list_item` or heading style of `kind: box`, `marker_x` is where the frame starts (doc 04, Spacing model). The marker and the text both move right by `border.width` + `padding`, so the text starts at `text_x` plus this shift; an unnumbered title moves in the same way. A figure, div or other element that is the first block of an item starts at `text_x` without the shift, so it begins to the left of the item texts by that amount. For styles of `kind: paragraph` there is no shift.
- INV-NUM-6: Offsets depend only on nesting level and config. Source whitespace is ignored (INV-SRC-3). All offsets are lengths (D-10), so monospace fonts behave the same. Offsets are emitted as absolute `pt` values computed in Go (D-17), so heading and body offsets agree regardless of the local font size.
- INV-NUM-7: Hanging indent: continuation lines of an item or heading start at `text_x` of its first line. For headings this holds for `align: left` and `justify`. With `center` or `right`, each line of the heading is aligned between `marker_x` and the right edge, without hanging indent; the number box stays before the title (D-47, R-NUM-10). List items keep the hanging indent for every `align` (R-NUM-10). The marker is always at `marker_x`; with a style of `kind: box`, marker and text both move right by border width + padding (see Layout model), and the right edge of the text of an item or heading moves left by the same amount. With `center` or `right`, every line of the text is aligned between `text_x` and the right edge. Marker width is measured at layout time, so alignment never depends on character counts. A heading number is measured in the heading's own text style (font, size, weight); the body style gives a different width. For an unnumbered heading `text_x` is its `marker_x`. Each numbered heading places its title on its own: `text_x = number_x + max(min_width, measured(number) + gap)`, where `number_x` is the heading's `marker_x` and only its own number is measured. Headings of one level do not share a `text_x` (unlike list levels, INV-NUM-8), so `1.` and `13.10.1.` start their titles at different x. `numbering.heading.min_width` is how a user gets column-like alignment: with a `min_width` at least as wide as every number of a level plus `gap`, all numbered titles of that level start at the same x (D-20). Evidence: backlog 003, S0.5 (`spike/003-layout/out/s05-*.values.txt`: serif `min_width` 0 gives offsets 18.128pt for `1.` and 42.322pt for `13.10.1.`; `min_width` 40pt gives 40pt for `1.`, `1.1.` and `1.1.1.`, and 42.322pt for the wider `13.10.1.`).
- INV-NUM-8: Within one list level, items use the same `text_x` (the maximum over the level's markers) so texts align; if a marker is wider than `marker_min_width` the whole level widens automatically. A list level here is one list: the items of one list after the merge of INV-SRC-4, without the items of lists nested in it. Nested lists under different items, an ordered list next to a bullet list, and a list after `{continue}` are separate lists, each with its own `text_x`. Users align them with `marker_min_width`. No warning is reported: the output stays correct (D-19). The emitter passes the strings of **all markers of that list** on every item (Go knows them because it numbers list items); Typst measures them at the item, so no document-wide lookup is needed. The shared `text_x` applies to list levels only, not to headings (INV-NUM-7).
- Note: `marker_x(k)` does not depend on the parent's `text_x`, so a level-2 marker can sit left of the level-1 text. This matches the requirements example.
- Known limit: a heading number or a `numbering.heading.min_width` wider than the text area pushes the titles of headings and TOC entries, and the captions in entries of the lists of figures and tables, off the page, or out of their column when there are several, without a message.
- A heading whose first word does not fit on a line together with the number leaves the number alone on its line, and the title starts on the next line. In TOC entries and entries of the lists of figures and tables this is prevented.
- List item whose body starts with a block (display equation, nested list, figure, table, code, fenced div other than `.columns`): there is no first line of text to hang the marker on. The marker is emitted alone on its own line, as its own paragraph at `marker_x` with the marker in the hanging box of width `text_x - marker_x`. The block follows below at the item's `text_x`. The boundary between the marker line (a list item, i.e. a text block) and the block gets the normal gap of doc 04. A nested list is the exception to the `text_x` position: its items keep their own `marker_x(k+1)` from the formula above, so the rule only adds the marker line above it. An item without content is a marker line alone. A heading, `{toc}`, `{lof}`, `{lot}`, `{index}` or `{bibliography}` as first block also keeps its own position, and so does a raw Typst block (doc 08, Emission rules). The marker line is a block of style `list_item`; there is no automatic rule that keeps it on the page of the block below. Only `keep_with_next` of `list_item` does that (INV-PAGE-6).
- INV-NUM-9: Body paragraphs under a heading, numbered or not, inside a list item or after a list start at `base`; a leading TAB in the source adds one `tab_size` first-line indent. Without tab, no first-line indent. The flag is defined by INV-SRC-2 and applies equally to later paragraphs inside a list item and to paragraphs after it. The first paragraph of an item, when it is the item's first block, is not a body paragraph: it is the item's text, starts at `text_x` and never has a first-line indent. Empty divs before it do not count (doc 04, Spacing model), so a paragraph after them is the item's text too, and a leading TAB has no effect.
- INV-NUM-10: A heading of level <= scope level closes the scope. A heading inside a list item closes scopes only until that item ends, and a heading inside a div only until that div ends.

Heading example (A-01, schematic):

```text
1. Title                      marker_x = 0
Body under 1.                 indent 0
  1.1. Sub-title              marker_x = indent_step
  Body under 1.1.             indent = indent_step
2. Next
```

### Typst primitives

Verified in backlog 003 (S0.4, S0.5; `spike/003-layout/pm-layout.typ`, `out/s04-*`, `out/s05-*`), in a proportional and a monospace font, across page breaks. The spike set the offsets with `pad`; `pgm.typ` sets them on the paragraph or on the block, at the same positions:

- **Paragraphs and list items without a block:** most are a plain `par` (doc 08, How blocks are drawn, has the conditions). The offset is then added to both `first-line-indent` and `hanging-indent`. The items below that describe a block around a `par` apply to the other cases; the positions are the same.
- **Offset of a block:** `pm-block` and `pm-frame` in `pgm.typ` draw a block with `block(width: 100%, ...)` and put the offset in its `inset` and `outset`. `pad` is not used for offsets, because a block inside `pad` is not sticky (`spike/028-titlepage/out/results.txt`).
  - Paragraph style: the left `inset` is the offset. The frame, and so the background, starts at the left edge of the area; only the content moves.
  - `kind: box` style: the left `inset` is offset + border width + padding, and the left `outset` is minus the offset, so the frame starts at the offset. The other sides have an `inset` of border width + padding. On all sides the `outset` also moves the edge half a border width inwards, which keeps the border inside the frame (doc 04, Spacing model).
  - A fenced div or block quote is one such block around its nested blocks. Its frame starts at its offset, also when its style is a paragraph style.
  - A paragraph of a fenced div has only the left `inset`: the frame and the keep flags belong to the div.
- **List item:** a block with offset `marker_x` around `par(first-line-indent: 0pt, hanging-indent: H)[#box(width: H)[marker]text]`, where `H = max(marker_min_width, max over the level's markers of measure(marker).width + gap)`, computed in `context` at the item. `H` is `text_x - marker_x`. For `center` and `right` the marker must stay at `marker_x`, but Typst aligns its box together with the text of the first line. `pm-first-line-rest` in `pgm.typ` therefore measures the free width of the first line with a box of width `1fr`, and the marker moves back by that width, or by half of it for `center`. Tested by `TestINV_NUM_7_ListAlign`.
- **Heading:** the show rule sets the heading's text style (size, weight), then draws a block with offset `(k-1) * indent_step`, `above: 0pt`, `below: 0pt` and `sticky` set to `keep_with_next` of the style: the number comes from `counter(heading).display(it.numbering)`, `H = max(min_width, measure(number).width + gap)`, and the title is drawn as `par(first-line-indent: 0pt, hanging-indent: H)[#box(width: H, number)#it.body]`. `justify` is true only for `align: justify`. For `center` and `right` the hanging indent is 0pt and the number box keeps its width `H`. The number is set to the left of its box (`set align(left)` inside the box); otherwise `center` and `right` would move it inside the box (`spike/024-headings-toc`). With the default heading styles `sticky` is `true`. A heading with a footnote also reserves space below it (doc 08, How blocks are drawn). The `align` values other than `left` were not verified in backlog 003; backlog 024 tests them.
- **Unnumbered heading** (see Layout model): the same block, with the same offset, without the number box: `par(first-line-indent: 0pt, hanging-indent: 0pt)[#it.body]`. `justify` is true only for `align: justify`; the hanging indent is 0pt for every `align`, including `center` and `right`. Not verified in backlog 003; backlog 024 tests it.
- **Body paragraphs in a scope (INV-NUM-9):** a block with offset `base` around `par(first-line-indent: (amount: tab_size, all: true))` for a paragraph with a leading tab. `all: true` is required: by default Typst indents only consecutive paragraphs.
- **List item whose body starts with a block** (see Layout model): the marker paragraph is a block with offset `marker_x` around `par(first-line-indent: 0pt, hanging-indent: H)[#box(width: H)[marker]]` with the same `H` as the level's other items; the block follows as the next sibling, with offset `text_x`. Not verified in backlog 003; backlog 025 tests it with nested lists, a heading and empty items; the other blocks are tested by the tasks that emit them.
- Lists are emitted flat: items and the paragraphs that follow them are siblings with absolute offsets.
- A block without `keep_together` splits across pages; continuation lines keep `text_x` on the next page.
- `grid` is not used for offsets and hanging indents (only for some `keep_together` blocks, doc 08, How blocks are drawn): the `par`/`box` approach keeps justification and page breaking native.

## Ordered lists and `{continue}`

- Source delimiter ignored (INV-SRC-4); start number from source is honoured (CommonMark) unless `{continue}`.
- Adjacent lists merge as stated in INV-SRC-4.
- `{continue}` on its own line directly before an ordered list: the list continues the numbering of its predecessor, and its typed numbers are ignored. The predecessor is the last earlier ordered list with the same parent: the same list item, div or blockquote, or the top level of the document (across content files). Lists inside other blocks are never the predecessor. To continue in any other case, type the start number.
- INV-NUM-11: Every heading, of any level, numbered or not, clears the list history: a list that starts before the heading cannot be continued after it. `{continue}` without a predecessor is `E-NUM-CONTINUE`, reported at the `{`.
- The next block after `{continue}`, with the same parent, must be an ordered list; otherwise it is `E-NUM-CONTINUE` at the `{`. Footnote definitions are not blocks. The list may be the first block of the next content file. At most one error is reported per `{continue}`.
- INV-NUM-12: Paragraphs, figures, equations or other blocks except headings (INV-NUM-11) between two lists do not break continuation.

```md
1) First

Explanatory text.

{continue}
2) Second (rendered 2) even if typed 1))
```

## Bullets

The marker cycles through `bullets` by nesting level (see Layout model). Same offset and hanging rules as ordered lists.

## Captions

`Figure 1.2. Caption` = locale name + displayed number + `caption_sep` + caption text, in style `caption`. Caption is optional; without it only the label word and number are shown. With `{-}`: INV-NUM-5.

- Position: the caption stands below a figure or scheme and above a table, wherever the source has it.
- Element and caption form one block with the style `figure` (also for schemes) or `table`, whose spacing applies outside it. Inside it the image or table grid has no spacing of its own, so the gap is `caption.before_other` below an image and `caption.after_other` above a table.
- Element and caption stay together only through styles: `figure.keep_together`, and `caption.keep_with_next` for a table that breaks across pages. The base style sets `caption.keep_with_next: true`. Exceptions:
  - A figure whose caption alone is too long for one page breaks across pages, also with `figure.keep_together` (doc 03, Figures).
  - A figure with a footnote in its caption is kept in one piece, also without `figure.keep_together`, under the conditions in doc 08, How blocks are drawn. Directly after a block with `keep_with_next` this does not apply: there only the style decides.
- Table look: 0.5pt black lines drawn inside the block's frame, 5pt cell padding, header row repeated on each page. These are fixed values; not configurable yet, also when `table_cell` or `table_header` is `kind: box`.
