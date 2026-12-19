# 05. Numbering and lists

Covers R-NUM-1..10. Numbers come from Typst counters (D-09); formats come from config.

## Pattern language

A pattern is a string with tokens:

| Token | Meaning |
|---|---|
| `{h1}`..`{h6}` | current counter of heading level k (appendix counter replaces `{h1}` inside appendices, see INV-NUM-3) |
| `{n}` | the element's own counter (for headings: the counter of its own level) |
| `{x:style}` | token with number style: `arabic` (default), `roman` (I, II), `roman_lower`, `alpha`, `alpha_upper` |

Any other characters are literal (enclosures, dots, spaces). Unknown tokens are errors.

```yaml
numbering:
  heading:                        # one pattern per level used (INV-NUM-13)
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
  equation: "{number}"            # displayed number already includes enclosure
  figure:   "{name} {number}"
```

- INV-NUM-1: A level-k heading increments counter k and resets counters k+1.. .
- INV-NUM-2: `reset_on: h1` resets the element counter at each level-1 heading (and at each appendix start). `never` is document-global. Typst does not reset element counters at headings by itself (backlog 002, `spike/002-numbering/out/t2-noreset.txt`), so `pgm` emits the resets explicitly: before each level-1 heading and at the appendix start, one counter reset per element kind with `reset_on: h1` (doc 08).
- INV-NUM-3: Inside `{appendix}` the level-1 counter uses `numbering.appendix`; dependent patterns using `{h1}` show the appendix number in the number style of the `{n}` token of `numbering.appendix`. The style written in the `{h1}` token is ignored there: `{h1:roman}` shows `A` when the appendix pattern is `{n:alpha_upper}`.
- INV-NUM-4: Enclosure characters belong to the pattern; the reference text uses the displayed number as is. This includes trailing literals: with heading pattern `{h1}.{h2}.` a reference reads `Section 1.1.` (known limitation, accepted; a separate reference number form is not supported).
- INV-NUM-5: A display equation is numbered unless `{-}`; label optional.
- INV-NUM-13: `numbering.heading.levels` defines heading levels 1..len(levels). A numbered heading of a deeper level is an error `E-NUM-LEVEL`; patterns never repeat for deeper levels (a repeated pattern would keep its literal `{hK}` tokens and show wrong numbers).

## Global offsets

```yaml
layout:
  indent_step: 1.2em      # offset added per nesting level
  scope_indent: true      # body text under a numbered item follows the item's offset (A-02)
```

## Layout model (normative)

Definitions: nesting level k >= 1; `scope` = nearest preceding numbered heading or top-level list item context.

```text
marker_x(k) = base + (k-1) * indent_step
text_x(k)   = marker_x(k) + max(marker_min_width, measured(marker) + gap)
```

- `base` is the current scope offset: 0 at document level; `(k_h-1)*indent_step` under a heading of level `k_h` when `scope_indent` is true.
- Level 1 headings have marker_x = 0 (no indent).
- INV-NUM-6: Offsets depend only on nesting level and config. Source whitespace is ignored (INV-SRC-3). All offsets are lengths (D-10), so monospace fonts behave the same.
- INV-NUM-7: Hanging indent: continuation lines of an item or heading start at `text_x` of its first line. Marker width is measured at layout time, so alignment never depends on character counts.
- INV-NUM-8: Within one list level, items use the same `text_x` (the maximum over the level's markers) so texts align; if a marker is wider than `marker_min_width` the whole level widens and a warning `W-NUM-WIDE` is emitted.
- INV-NUM-9: Body paragraphs after a numbered heading or item start at `base` of that scope; a leading TAB in the source adds one `tab_size` first-line indent. Without tab, no first-line indent.
- INV-NUM-10: A heading of level <= scope level closes the scope.

Heading example (A-01, schematic):

```text
1. Title                      marker_x = 0
Body under 1.                 indent 0
  1.1. Sub-title              marker_x = indent_step
  Body under 1.1.             indent = indent_step
2. Next
```

## Ordered lists and `{continue}`

- Source delimiter ignored (INV-SRC-4); start number from source is honoured (CommonMark) unless `{continue}`.
- `{continue}` on its own line before a list: the list continues the counter of the most recent ordered list at the same nesting depth within the same scope. Numbers typed in source are ignored.
- INV-NUM-11: A heading of level <= scope level clears list history; `{continue}` with no predecessor is an error `E-NUM-CONTINUE`.
- INV-NUM-12: Paragraphs, figures, equations or other blocks between two lists do not break continuation.

```md
1) First

Explanatory text.

{continue}
2) Second (rendered 2) even if typed 1))
```

## Bullets

Marker by nesting depth cycles through `bullets`. Same offset and hanging rules as ordered lists.

## Captions

`Figure 1.2. Caption` = locale name + displayed number + `caption_sep` + caption text, in style `caption`. Caption is optional; without it only the label word and number are shown (or nothing if `show_label: false`).
