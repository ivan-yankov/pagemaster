# 03. Source format (Markdown dialect)

Base: CommonMark via goldmark, restricted as listed under "CommonMark constructs not in the dialect", plus the extensions below. Implementation lives in `internal/md`.

## Dialect rules

- INV-SRC-1: Indented code blocks are disabled (a leading tab or spaces never makes code). Code is fenced only.
- INV-SRC-2: Leading whitespace of a paragraph is not significant, except that a paragraph whose first source line has leading whitespace ending in a TAB gets the first-line-indent flag (one `tab_size`, R-NUM-9 example). Leading whitespace is counted from the line start, or from after the enclosing blockquote markers (`>` and one optional space). The same whitespace may also place the paragraph inside a list item (containment); both effects apply. The first paragraph of a list item that starts on the marker line never gets the flag: the whitespace after a list marker is a separator. Spaces alone never set the flag. Tab is optional.
- INV-SRC-3: Whitespace indentation of list items and sub-points never changes rendered offsets (only nesting does, and nesting is read from structure).
- INV-SRC-4: The list marker character in source (`1.` vs `1)`, `-` vs `*` vs `+`) has no meaning. Two lists of the same kind (ordered or bullet) that are adjacent siblings, with no other block between them, are one list. The later items continue its numbering, and their typed numbers are ignored, exactly as within one list. An ordered list and a bullet list stay separate; configuration decides rendering.
- INV-SRC-5: Text is never interpreted as Typst markup. Only math content and explicit raw Typst blocks reach Typst unescaped.
- INV-SRC-8: Leading whitespace before a block marker (`-`, `*`, `+`, `N.`, `N)`, `#`, `>`, a code fence, a div fence `:::`) is not significant: the marker opens its block at any indentation. Whitespace decides only containment (CommonMark: a line belongs to a list item when it is indented at least to the item's content column). A block other than a paragraph never gets the first-line-indent flag.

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

Grammar: `{ item* }` where an item is `#id`, `.class`, `key=value`, or `-` (suppress number). A `{...}` is an attribute set only if it has at least one item and every item has one of these forms; a bare word anywhere makes it not an attribute set. Attributes attach to the **same-line** preceding element (heading, image, display math, table caption). A fenced div takes its attribute set on the opening fence line, with `.class` and `key=value` items only; there, anything else is an error, not literal text (see Fenced divs).

## Block directives

A line consisting only of `{name args}` where `name` is a bare word (letters only) is a directive. Disambiguation from attributes: a `{...}` whose items are all `#id`, `.class`, `key=value` or `-` is an attribute set (see Attributes); a `{...}` whose first item is a bare word is a directive, and its later items (the args) may be `key=value` pairs or bare words, as in `{pages format=roman start=1}`.

| Directive | Meaning |
|---|---|
| `{pagebreak}` | start a new page (`{pagebreak odd}` reserved, future) |
| `{continue}` | next ordered list continues numbering (doc 05) |
| `{toc}` `{lof}` `{lot}` | table of contents, lists of figures, tables |
| `{bibliography}` | place bibliography |
| `{index}` | place alphabetical index; terms marked inline as `[term]{.idx}` |
| `{appendix}` | following level-1 headings are appendices |
| `{pages format=roman start=1}` | switch page numbering (format arabic or roman; restart) |
| `{layout name}` | switch to a named page layout; starts a new page |
| `{colbreak}` | column break inside `.columns` |

Unknown directives are errors (`E-SRC-DIRECTIVE`).

## Fenced divs (Pandoc/Quarto style)

```md
::: {.titlepage}
# Title
Author
:::
```

The class names a style from `styles.yml`. A style of `kind: box` makes the div a box (border, padding, background, valign); a paragraph-kind style applies to the paragraphs inside. Built-in classes: `titlepage`, `abstract`, `columns` (with `n=2`), plus any user-defined style. Fenced divs are a Pandoc/Quarto convention, not CommonMark: implement as a custom goldmark block parser.

- A line that starts with three or more colons, after optional whitespace, is a div fence. It is never paragraph text and never a lazy continuation line; no blank line is needed before it. Inside a code block it is code. `\:::` is literal text.
- Opening fence: the colons, optional whitespace, and one attribute set containing only `.class` and `key=value` items. Anything else after the colons (a bare word, a malformed set, text after the set, `#id`, `-`) is `E-SRC-DIV-SYNTAX`; the line still opens a div, so its closing fence is not reported as well. Divs have no number, so they have no label and nothing to suppress.
- Closing fence: colons only (trailing whitespace allowed). It closes the innermost open div; the number of colons need not match the opening fence.
- Containment follows INV-SRC-8: a div opened inside a list item or blockquote can be closed only by a line that belongs to that item or blockquote, and a closing fence that belongs to an item or blockquote cannot close a div opened outside it.
- A closing fence with no open div to close is `E-SRC-DIV-UNOPENED`. A div still open when its container or its content file ends is `E-SRC-DIV-UNCLOSED`, reported at its opening fence; every unclosed div is reported.
- An empty div is allowed.

## Labels

Pattern `kind:name`, kinds: `sec`, `eq`, `fig`, `tbl`, `sch`, `app`, `lst`. Names: `[a-z0-9_-]+`. INV-SRC-6: labels are unique per document; duplicates are errors.

Errors: a label that is not `kind:name` with a known kind and a valid name is `E-SRC-LABEL-SYNTAX`; a repeated label is `E-SRC-LABEL-DUPLICATE`, reported at the repeat and naming the first definition.

## Math capture rules

- INV-SRC-7: Math spans are captured before emphasis parsing; content is never altered by Markdown rules.
- Opening `$` must not be followed by whitespace; closing `$` must not be preceded by whitespace nor followed by a digit; `\$` is a literal dollar.
- `$$...$$` as a block: delimiters on their own lines or the whole formula on one line.
- Inline code and math are both verbatim: whichever opens first, reading left to right, wins, so `` `$x$` `` is literal text and `$`x`$` is math.

## Multi-file content

`pgm.yml` lists content files in order. Each file is concatenated at block level. Labels are global. A div must be closed in the file that opens it.
