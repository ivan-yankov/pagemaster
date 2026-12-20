# 03. Source format (Markdown dialect)

Base: CommonMark via goldmark, plus extensions below. Implementation lives in `internal/md`.

## Dialect rules

- INV-SRC-1: Indented code blocks are disabled (a leading tab or spaces never makes code). Code is fenced only.
- INV-SRC-2: Leading whitespace of a paragraph is not significant, except a single leading TAB, which means "first-line indent of one `tab_size`" (R-NUM-9 example). Tab is optional.
- INV-SRC-3: Whitespace indentation of list items and sub-points never changes rendered offsets (only nesting does, and nesting is read from structure).
- INV-SRC-4: The list delimiter in source (`1.` vs `1)`) is ignored for rendering; configuration decides.
- INV-SRC-5: Text is never interpreted as Typst markup. Only math content and explicit raw Typst blocks reach Typst unescaped.

## Front matter

YAML block at the top of the first content file: `title`, `subtitle`, `author` (string or list), `date`, `keywords` (list), `abstract` (optional short text). Used for PDF metadata and header/footer placeholders. Title page content is authored in Markdown (see `::: {.titlepage}`).

## Elements

| Element | Syntax | Notes |
|---|---|---|
| Headings | `#` to `######` | Numbers are generated, never typed. Optional label: `# Title {#sec:intro}` |
| Emphasis | `*it*`, `**bold**`, `__underline__` | `__x__` is underline in this dialect (not bold) |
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

Grammar: `{ item* }` where an item is `#id`, `.class`, `key=value`, or `-` (suppress number). Attributes attach to the **same-line** preceding element (heading, image, display math, table caption).

## Block directives

A line consisting only of `{name args}` where `name` is a bare word (letters only) is a directive. Disambiguation from attributes: attribute sets start with `#`, `.`, `-` or contain `=`; directives start with a word.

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

## Labels

Pattern `kind:name`, kinds: `sec`, `eq`, `fig`, `tbl`, `sch`, `app`, `lst`. Names: `[a-z0-9_-]+`. INV-SRC-6: labels are unique per document; duplicates are errors.

Errors: a label that is not `kind:name` with a known kind and a valid name is `E-SRC-LABEL-SYNTAX`; a repeated label is `E-SRC-LABEL-DUPLICATE`, reported at the repeat and naming the first definition.

## Math capture rules

- INV-SRC-7: Math spans are captured before emphasis parsing; content is never altered by Markdown rules.
- Opening `$` must not be followed by whitespace; closing `$` must not be preceded by whitespace nor followed by a digit; `\$` is a literal dollar.
- `$$...$$` as a block: delimiters on their own lines or the whole formula on one line.

## Multi-file content

`pgm.yml` lists content files in order. Each file is concatenated at block level. Labels are global.
