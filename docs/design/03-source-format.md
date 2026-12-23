# 03. Source format (Markdown dialect)

Base: CommonMark via goldmark, restricted as listed under "CommonMark constructs not in the dialect", plus the extensions below. Implementation lives in `internal/md`.

A UTF-8 byte order mark at the start of a content file is ignored; line and column positions are counted as if it were not there. Anywhere else, U+FEFF is an ordinary character.

## Dialect rules

- INV-SRC-1: Indented code blocks are disabled (a leading tab or spaces never makes code). Code is fenced only.
- INV-SRC-2: Leading whitespace of a paragraph is not significant, except that a paragraph whose first source line has leading whitespace ending in a TAB gets the first-line-indent flag (one `tab_size`, R-NUM-9 example). Leading whitespace is counted from the line start, or from after the enclosing blockquote markers (`>` and one optional space). The same whitespace may also place the paragraph inside a list item (containment); both effects apply. The first paragraph of a list item that starts on the marker line never gets the flag: the whitespace after a list marker is a separator. Spaces alone never set the flag. Tab is optional.
- INV-SRC-3: Whitespace indentation of list items and sub-points never changes rendered offsets (only nesting does, and nesting is read from structure).
- INV-SRC-4: The list marker character in source (`1.` vs `1)`, `-` vs `*` vs `+`) has no meaning. Two lists of the same kind (ordered or bullet) that are adjacent siblings, with no other block between them, are one list. The later items continue its numbering, and their typed numbers are ignored, exactly as within one list. An ordered list and a bullet list stay separate; configuration decides rendering.
- INV-SRC-5: Text is never interpreted as Typst markup. Only math content and explicit raw Typst blocks reach Typst unescaped.
- INV-SRC-8: Leading whitespace before a block marker (`-`, `*`, `+`, `N.`, `N)`, `#`, `>`, a code fence, a div fence `:::`, a block directive `{name}`, display math `$$`) is not significant: the marker opens its block at any indentation. Whitespace decides only containment (CommonMark: a line belongs to a list item when it is indented at least to the item's content column). A block other than a paragraph never gets the first-line-indent flag.

### CommonMark constructs not in the dialect

The following are not recognised; their source characters stay literal text (escaped, INV-SRC-5): thematic breaks (`---`, `***`; use `{pagebreak}` for structure), HTML blocks and inline HTML (use a `{=typst}` block), links `[t](url)` and `[t][ref]`, autolinks `<https://..>`, link reference definitions. Images `![..](..)` exist only as figures (backlog 017). Indented code blocks: see INV-SRC-1. Backslash escapes and entity references work as in CommonMark.

## Front matter

YAML block at the top of the first content file: `title`, `subtitle`, `author` (string or list), `date`, `keywords` (list), `abstract` (optional short text). Used for PDF metadata and header/footer placeholders. Title page content is authored in Markdown (see `::: {.titlepage}`).

## Elements

| Element | Syntax | Notes |
|---|---|---|
| Headings | `#` to `######` | Numbers are generated, never typed. Optional label: `# Title {#sec:intro}` |
| Emphasis | `*it*`, `**bold**`, `__underline__` | `__x__` is underline in this dialect (not bold) |
| Inline code | `` `x` ``, ` `` x `` ` | verbatim text: no emphasis, math, attributes or escapes inside. Style: doc 04 |
| Lists | `-`, `*`, `1.`, `1)` | nesting by structure |
| Math | `$x$`, `$$ x $$` | Typst syntax, see doc 07 |
| Figure | `![Caption](path){#fig:name width=60%}` | caption optional |
| Table | pipe table + caption line `: Caption {#tbl:name}` | |
| Footnote | `text[^id]` and `[^id]: note` | |
| Citation | `[@key]`, `[@a; @b]` | bibliography keys |
| Cross-ref | `{@eq:energy}` | resolved at render time |
| Code | fenced with language | highlighting by engine |
| Raw Typst | fenced block with info string `{=typst}` | escape hatch, off with `--no-raw` |

## Attributes

Grammar: `{ item* }` where an item is `#id`, `.class`, `key=value`, or `-` (suppress number). A `{...}` is an attribute set only if it has at least one item and every item has one of these forms; a bare word anywhere makes it not an attribute set. Attributes attach to the **same-line** preceding element (heading, image, display math, table caption). A fenced div takes its attribute set on the opening fence line, with `.class` and `key=value` items only; there, anything else is an error, not literal text (see Fenced divs). After display math, anything other than one attribute set is also an error (see Math capture rules).

## Block directives

A line consisting only of `{name args}` is a directive. `name` is a letter followed by letters, digits, `-` or `_`; names are case-sensitive. Letters are Unicode letters, so a name typed with Cyrillic look-alikes is an unknown directive, not text. The args are separated by spaces or tabs. A `{...}` whose first item is not such a name is not a directive: `{-}` or `{#a}` on its own line is literal text. `{1}`, `{a, b}` and `{@eq:x}` are not directives either. `\{toc}` is literal text.

- Spaces and tabs before and after the directive, and just inside the braces, are not significant. The directive ends at the `}` that matches its opening `{`. Any other text on the line, including a second `{...}` or an extra `}`, makes the whole line ordinary text. Braces inside the args are never valid: `{layout {x}}` is `E-SRC-DIRECTIVE`.
- No blank line is needed around a directive. It ends an open paragraph and is never a lazy continuation line. Inside a code block or display math it is content.
- Containment follows INV-SRC-8: one that is not indented to the item's content column ends the list. `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` are allowed only at the top level of a content file, not inside a list item, blockquote or div (including `.titlepage` and `.columns`). The other directives may stand in any of these; `{colbreak}` also needs columns (see the table).

| Directive | Meaning |
|---|---|
| `{pagebreak}` | start a new page (`{pagebreak odd}` reserved, future) |
| `{continue}` | next ordered list continues numbering (doc 05) |
| `{toc}` `{lof}` `{lot}` | table of contents, lists of figures, tables |
| `{bibliography}` | place bibliography |
| `{index}` | place alphabetical index; terms marked inline as `[term]{.idx}` |
| `{appendix}` | following level-1 headings are appendices |
| `{pages format=roman start=1}` | start a new page and restart page numbering; both arguments are required, in any order. `format`: `arabic` or `roman`; `start`: a whole number, 1 or more |
| `{layout name}` | switch to a named page layout; starts a new page; exactly one name |
| `{colbreak}` | column break; only inside `.columns` or where the active page layout has more than one column |

The other directives take no arguments. An unknown name, or a missing, extra, repeated or invalid argument, is `E-SRC-DIRECTIVE`, reported at the `{`. The invalid directive stays in the IR as written. Checks that need configuration or context are made in `resolve.Check`: an unknown layout name, `{colbreak}` without columns, and a directive in a container where it is not allowed are `E-SRC-DIRECTIVE`; `{continue}` without a predecessor is `E-NUM-CONTINUE` (doc 05).
`{pagebreak odd}` stays reserved: an `E-SRC-DIRECTIVE` error saying "reserved for future use".

## Fenced divs (Pandoc/Quarto style)

```md
::: {.titlepage}
# Title
Author
:::
```

The class names a style from `styles.yml`. A style of `kind: box` makes the div a box (border, padding, background, valign); a paragraph-kind style applies to the paragraphs inside. Built-in classes: `titlepage`, `abstract`, `columns` (with `n=2`), plus any user-defined style. Fenced divs are a Pandoc/Quarto convention, not CommonMark: implement as a custom goldmark block parser.

- A line that starts with three or more colons, after optional whitespace, is a div fence. It is never paragraph text and never a lazy continuation line; no blank line is needed before it. Inside a code block or display math it is content. `\:::` is literal text.
- Opening fence: the colons, optional whitespace, and one attribute set containing only `.class` and `key=value` items. Anything else after the colons (a bare word, a malformed set, text after the set, `#id`, `-`) is `E-SRC-DIV-SYNTAX`; the line still opens a div, so its closing fence is not reported as well. Divs have no number, so they have no label and nothing to suppress.
- Closing fence: colons only (trailing whitespace allowed). It closes the innermost open div; the number of colons need not match the opening fence.
- Containment follows INV-SRC-8: a div opened inside a list item or blockquote can be closed only by a line that belongs to that item or blockquote, and a closing fence that belongs to an item or blockquote cannot close a div opened outside it.
- A closing fence with no open div to close is `E-SRC-DIV-UNOPENED`. A div still open when its container or its content file ends is `E-SRC-DIV-UNCLOSED`, reported at its opening fence; every unclosed div is reported.
- An empty div is allowed.

## Labels

Pattern `kind:name`, kinds: `sec`, `eq`, `fig`, `tbl`, `sch`, `app`, `lst`. Names: `[a-z0-9_-]+`. INV-SRC-6: labels are unique per document; duplicates are errors.

Errors: a label that is not `kind:name` with a known kind and a valid name is `E-SRC-LABEL-SYNTAX`; a repeated label is `E-SRC-LABEL-DUPLICATE`, reported at the repeat and naming the first definition.

## Math capture rules

- INV-SRC-7: Math spans are captured before emphasis parsing; content is never altered by Markdown rules. Container markers, container indentation, the leading whitespace of continuation lines of inline math and the whitespace next to display delimiters are not content (see below).
- A `$` is escaped when an odd number of backslashes precedes it. `\$` is a literal dollar in text. Inside math it does not close the math, and the backslash stays in the source. Math never contains an unescaped `$`, because Typst would end the formula there.
- Inline: the opening `$` must not be followed by whitespace. The first unescaped `$` after it must close it: not preceded by whitespace, not followed by a digit. Otherwise the opening `$` is literal text and reading continues right after it. Inline math may cross a line break within its paragraph; the break counts as whitespace and is kept as a newline. Container markers and leading whitespace of the next line are not part of the source.
- Inside a line of text, a run of two or more `$` where inline math could open is literal. A `$` that closes open inline math is not part of such a run: `$x$$` is math `x` and a literal `$`, and `$a$$b$` is two formulas.
- Display: a line that starts with `$$`, after optional whitespace, opens display math; it is never paragraph text or a lazy continuation line, and no blank line is needed before it. The formula ends at the next unescaped `$$`, on the same or a later line. Lines in between are content, whatever they look like. `\$\$` is literal text.
- Containment follows INV-SRC-8: every line of the formula must belong to the list item, blockquote or div that holds its opening `$$`. Container markers and indentation are not part of the source; "indentation" means the container's own indentation (up to the item's content column), and further indentation inside the content is kept. Spaces, tabs and line breaks next to the delimiters are removed; everything else is kept exactly.
- After the closing `$$`, only whitespace or one attribute set may follow on the line.
- A blank line, or the end of the container or content file, before the closing `$$` is `E-SRC-MATH-UNCLOSED`; the formula ends there. An empty formula, a single unescaped `$` inside display math, or anything else after the closing `$$` is `E-SRC-MATH-SYNTAX`; the formula stays in the IR, and invalid text after it is dropped. Math and label errors are reported at the opening `$$`, at most one math error per formula.
- Inline code and math are both verbatim: whichever opens first, reading left to right, wins, so `` `$x$` `` is literal text and `$`x`$` is math.

## Multi-file content

`pgm.yml` lists content files in order. Each file is concatenated at block level. Labels are global. A div must be closed in the file that opens it.
