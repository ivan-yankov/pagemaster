# Source syntax

How to write the text of a document.

## What the dialect is

The text is standard Markdown (CommonMark) with additions for typeset documents. What you know from Markdown works, except for the points in the table.

| Group | What belongs to it |
|---|---|
| As in Markdown | headings with `#`, paragraphs, `*italic*`, `**bold**`, lists, quotations with `>`, code, tables with vertical bars |
| Different | `__text__` is underlined, not bold. Indentation never makes program code. An image is always a figure and stands alone on its line. Every row of a table starts and ends with a vertical bar |
| Added | formulas `$...$`, labels `{#sec:name}`, cross-references `{@sec:name}`, citations `[@key]`, footnotes `[^1]`, captions of tables, words for the index `[word]{.idx}`, directives such as `{toc}`, blocks `::: {.style}`, raw Typst |
| Not supported | links `[text](address)`, HTML, lines of `---`, headings underlined with `===` or `---`. They are printed as they are written, without a message |

Most mistakes in an added element are errors with the line and the column. A directive that shares its line with other text is not a directive: it is printed as text.

## Headings

<!-- snippet: markdown -->
```md
# Method {#sec:method}

## Preparation

### Instruments

# Acknowledgements {-}
```

The number of `#` characters gives the level of the heading, from `#` to `######`. Do not type numbers: `pgm` adds them.

- `{#sec:method}` is a label. With it you make a cross-reference to the heading. The name after `sec:` has lower-case Latin letters, digits, `_` and `-`.
- `{-}` removes the number. To remove the numbers of all headings, use `numbering.heading.enabled`, see [Configuration](05-configuration.md).
- Only a label and `-` are allowed in the braces. A class or a setting, such as `{.big}` or `{color=red}`, is the error `E-SRC-HEADING`.

By default only the first three levels can have a number. For `####` and deeper levels, write `{-}` or add a format, see [Configuration](05-configuration.md). Otherwise you get the error `E-NUM-LEVEL`.

## Paragraphs and emphasis

<!-- snippet: markdown -->
```md
# Emphasis

Words can be *italic*, **bold**, __underlined__ or ***bold italic***.
This line continues the same paragraph.

	This paragraph starts with a tab, and its first line is indented.

Anna Example\
Sofia
```

An empty line starts a new paragraph. An ordinary line end is printed as a space. A backslash, or at least two spaces, at the end of a line starts a new line in the PDF.

- `*text*` and `_text_` are italic, `**text**` is bold.
- `__text__` is underlined, not bold as in other programs.
- A tab at the start of a paragraph indents its first line. Spaces at the start have no meaning.
- Directly after a list, a paragraph with a tab usually becomes part of the last item.

A word that is wider than the line, such as a long web address or file name, is broken at the end of the line and continues on the next one, without a hyphen. This also works in lists, captions, footnotes and table cells, and for code inside a line. All other text continues on a new line only at a space or after a character such as `-` or `/`.

- In a table, a word that is wider than its cell is broken even if another column has free space.
- In headings, the table of contents, the lists of figures and tables, the alphabetical index, the bibliography, headers, footers and blocks of program code, a word that is too wide is not broken and sticks out. There is no message, so check the PDF.

An emphasis marker without a partner is an error. Write an ordinary asterisk in the text as `\*`, see "Special characters" below.

## Lists

<!-- snippet: markdown -->
```md
# Measurement

Prepare the instrument:

1. Check the caliper:
   1. clean it;
   2. set it to zero.
2. Write down the temperature.

The temperature must not change. Then measure:

{continue}

1. Insert the part.
2. Write down the result.

You need:

- a caliper;
- a thermometer:
  - range up to 50 degrees;
  - accuracy of one degree.
```

The second numbered list starts from 3, because `{continue}` stands before it. The directive continues the previous list, also when there are paragraphs, figures or equations between the two. After a new heading, a list cannot be continued.

- Write a numbered list with `1.` or `1)`, and bullets with `-`, `*` or `+`. The kind of marker has no meaning: in the PDF it looks as `layout.yml` says.
- For a nested list, start the line below the text of the outer item. The number of spaces does not change the offset in the PDF.
- A list starts from the number that you typed for its first item. The next numbers are counted automatically.

A paragraph that starts with a number, a full stop and a space becomes a list item too. So `2024. Was good` is item 2024 of a list. To keep it as text, write a backslash before the full stop:

<!-- snippet: markdown -->
```md
2024\. Was good
```

## Math

<!-- snippet: markdown -->
```md
The area of a circle with radius $r$ is

$$ A = pi r^2 $$ {#eq:area}
```

`$...$` is an inline formula, and `$$...$$` is a display formula with a number. Formulas use the syntax of Typst, not of LaTeX. Details and examples are in [Math](04-math.md).

## Figures and tables

<!-- snippet: markdown -->
```md
![Distance of a free fall](figures/fall.svg){#fig:fall width=50%}

| Time, s | Distance, m |
|:-------:|------------:|
| 1       | 4.9         |
| 2       | 19.6        |

: Distance of a free fall {#tbl:fall}
```

### Figures

A figure stands alone on its line: the caption in `[...]`, the path of the file in `(...)`, and optionally a label and a width.

- The path starts from the directory of the content file. In a chapter in `chapters/` it is, for example, `../figures/plan.svg`.
- `width` is a length (`6cm`, `80mm`) or a percentage up to `100%`. Without `width` the image has its natural size, but it is never wider than the space for it.
- The label `{#sch:name}` instead of `{#fig:name}` makes the image a scheme. Schemes have their own numbers.
- `{-}` removes the word "Figure" and the number.

### Tables

Every row starts and ends with a vertical bar. The first row is the header, and the second one sets the alignment: `:--` left, `--:` right, `:-:` centre.

The caption is on a line of its own after the table and starts with a colon. In the PDF it stands above the table. The caption and the label are optional. If a cell must contain a vertical bar, put a backslash before it.

## Footnotes

<!-- snippet: markdown -->
```md
The value of the acceleration is approximate.[^g]

[^g]: It changes slightly with the latitude.
```

This prints a small raised 1 after the full stop. At the bottom of the same page, below a short line, stand the number and the text of the footnote.

`[^g]` is the mark, and the line `[^g]: ...` has the text. The name can have lower-case Latin letters, digits, `_` and `-`. It is not printed: the numbers are 1, 2, 3 and so on through the whole document, in the order of the marks on the page.

- Every footnote has exactly one mark in the text, and every mark has its own footnote.
- The line with the text can stand anywhere in the same file, but not in a list, a quotation or a block. Right after the paragraph with the mark is a good place.
- The text is one paragraph. It can have emphasis, formulas, citations and cross-references, but not another footnote.
- A mark can also stand in a heading, a caption or a table cell. The table of contents, the lists and the header show the text without it.
- When the page layout has several columns, the footnote stands at the bottom of its column. For a mark in a block `.columns` it stands at the bottom of the page.
- The style `footnote` sets the font and the spacing, see [Configuration](05-configuration.md).

## Citations and bibliography

<!-- snippet: markdown -->
```md
The law of free fall was described by Galileo [@galilei1914].

{bibliography}
```

`[@galilei1914]` is a citation. The key is the first word of the entry in the `.bib` file, see [Project structure](02-project-structure.md). A key that is not in the file is the error `E-CITE-UNKNOWN`. `{bibliography}` places the list of the cited sources, with its title.

- Several sources are written together: `[@a; @b]`. Citations with only white space between them are grouped too: `[@a] [@b]` is printed like `[@a; @b]`.
- If there are citations, `{bibliography}` is required. It can appear only once in the document.
- The title of the bibliography is not in the table of contents.
- You cannot give a page of the source inside the brackets. Write it in the text.

You choose the look of the citations with `bibliography_style`, see [Configuration](05-configuration.md).

## Cross-references

<!-- snippet: markdown -->
```md
# Model {#sec:model}

$$ s = 1/2 g t^2 $$ {#eq:fall}

![Distance of a free fall](figures/fall.svg){#fig:fall width=40%}

| Time, s | Distance, m |
|:-------:|------------:|
| 1       | 4.9         |

: Calculated distance {#tbl:fall}

Equation {@eq:fall} gives the values in {@tbl:fall}, and {@fig:fall} shows the curve. The other data are in {@app:data}.

{appendix}

# Data {#app:data}

The model is described in {@sec:model}
```

`{@label}` prints the number of the element that has this label. When the numbers change, the cross-references change with them.

| Label | Element | The cross-reference looks like this |
|---|---|---|
| `{#sec:name}` | heading | Section 1. |
| `{#app:name}` | appendix (a level-1 heading after `{appendix}`) | Appendix A |
| `{#eq:name}` | display formula | (1) |
| `{#fig:name}` | figure | Figure 1 |
| `{#sch:name}` | scheme | Scheme 1 |
| `{#tbl:name}` | table | Table 1 |

- The word "Figure" comes from the cross-reference, so do not type it. The exception is the equation: its cross-reference is only the number.
- The number of a heading ends with a full stop, if its format has one. So do not add a second full stop at the end of a sentence, as in the example.
- In the middle of a sentence this full stop is printed too: "Section 1. describes the model". To avoid it, remove the last full stop from the formats in `numbering.heading.levels` in `layout.yml`, for example `levels: ["{h1}", "{h1}.{h2}", "{h1}.{h2}.{h3}"]`. Then the headings have no full stop after the number either, and you type the one at the end of a sentence yourself.
- A label is unique in the whole document, not only in its file.
- An element without a number cannot have a cross-reference: one with `{-}`, and a heading when the heading numbers are off, as in a new presentation.

The format of the cross-references is set in `layout.yml`, see [Configuration](05-configuration.md).

## Directives

A directive stands alone on a line:

<!-- snippet: markdown -->
```md
{toc}

{lof}

{lot}

{pages format=arabic start=1}

# Measurement

We use a [caliper]{.idx}.

![Distance of a free fall](figures/fall.svg){width=40%}

| Time, s | Distance, m |
|:-------:|------------:|
| 1       | 4.9         |

: Calculated distance

{appendix}

{pagebreak}

# Supplement

{index}
```

These are all the directives:

| Directive | What it does | Where |
|---|---|---|
| `{toc}` | prints the table of contents with its title | anywhere |
| `{lof}` | prints the list of figures; schemes are not in it | anywhere |
| `{lot}` | prints the list of tables | anywhere |
| `{index}` | prints the alphabetical index | anywhere |
| `{bibliography}` | prints the list of the cited sources | anywhere, once in the document |
| `{continue}` | the numbered list after it continues the previous one, see "Lists" | directly before a numbered list |
| `{colbreak}` | continues in the next column | where there are at least two columns |
| `{pagebreak}` | starts a new page | not in a container |
| `{pages format=roman start=1}` | starts a new page and new page numbers | not in a container |
| `{layout name}` | starts a new page with another page layout | not in a container |
| `{appendix}` | the level-1 headings after it are appendices | not in a container, once in the document |

A container is a list, a quotation with `>` or a block with `:::`. Only `{pages}` and `{layout}` have arguments. An unknown name or a wrong argument is the error `E-SRC-DIRECTIVE`.

- `{pages}` needs both arguments. `format` is `arabic` or `roman`, and `start` is from 1 to 9999.
- The name in `{layout ...}` is from `page_layouts` in `layout.yml`. `{layout default}` returns to the usual layout.
- `{pages}` and `{layout}` do not leave an empty page when the current page is still empty, for example after `{pagebreak}`.
- `{appendix}` does not start a new page. If you want one, add `{pagebreak}`.
- The words for the index are marked like this: `[caliper]{.idx}`. The word stays in the text, and the index shows its pages.

How `{pages}` and `{layout}` change the page numbers, the headers and the footers is shown in [Configuration](05-configuration.md).

## Blocks

A block gives a style to a part of the text. It starts with `::: {.style}` and ends with `:::`.

### Title page, abstract and columns

<!-- snippet: markdown -->
```md
::: {.titlepage}
::: {.doctitle}
Free Fall
:::

::: {.docauthor}
Anna Example
:::
:::

::: {.abstract}
**Abstract.** The article compares a calculated and a measured distance.
:::

# Comparison

::: {.columns n=2}
The first column describes the calculation.

{colbreak}

The second column describes the measurement.
:::
```

- `.titlepage` is a title page: a page of its own without a header and a footer. Its settings are in [Configuration](05-configuration.md).
- `.abstract` is the style for an abstract. Type the word "Abstract" yourself.
- `.columns` divides the text into columns. `n` is their number, at least 2.
- `.doctitle` and `.docauthor` are styles from the file `styles.yml` of a new project.

Write the title of the document as ordinary text in a block, not with `#`, because `#` creates a numbered heading.

### Custom boxes

Every style in `styles.yml` can be the name of a block. If the style does not exist yet, you get an error:

<!-- snippet: markdown error=E-SRC-DIV-CLASS -->
```md
::: {.note}
Always start counting from zero.
:::
```

<!-- snippet: output -->
```text
article.md:1:1: error E-SRC-DIV-CLASS: unknown class "note": it is not a style (hint: define a style with this name in styles.yml, or use a built-in class such as abstract or columns)
```

[Configuration](05-configuration.md) shows how to create a style `note` with a border and a background.

### Quotations and program code

<!-- snippet: markdown -->
````md
> Start at zero, stop at twenty, and write down the result at once.

The mean is calculated like this:

```python
values = [20.1, 19.8, 20.0, 20.1]
print(sum(values) / len(values))
```

The function `sum` adds the numbers.
````

- `>` sets a passage from another text apart.
- Three backticks open and close program code. After the first ones you can write the language, so that the code gets colours. An unknown language gives the warning `W-SRC-CODE-LANG`. Write only the language there: more text, such as `python title="x.py"`, is the error `E-SRC-CODE-INFO`.
- Code inside a line has one backtick on each side.

## Slides

This section is for a project made with `pgm init presentation`. Every page of the PDF is one slide. This text gives four slides:

<!-- snippet: markdown project=presentation -->
```md
::: {.titlepage}
::: {.doctitle}
Free Fall
:::

Anna Example

20 May 2026
:::

# Measurement

- Drop the ball
- Stop the clock
  - write down the time

## Result

![Distance of a free fall](figures/fall.svg){width=60%}

{pagebreak}

Thank you!
```

| You write | It gives |
|---|---|
| a block `.titlepage` | the title slide. The date is ordinary text: type it. `pgm` does not take it from `date` in `pgm.yml` |
| `# Title` | a new slide with a large title |
| `## Title` | a new slide with a smaller title |
| `{pagebreak}` | a new slide without a title |
| `### Title` | a heading inside the slide |

- You can use only `##`. A `#` directly before a `##` is a slide with only its title.
- `#` titles and the text below them start one step further left than `##` titles and their text. If you do not want this, use one level for all slides.
- A heading in a list, a quotation or a block starts no slide.
- `pgm add chapter results` adds a file for more slides, see [Command line](07-cli.md). Its first slide has the title "Results". The `{pagebreak}` before that title gives no extra slide.
- To cite, add a `.bib` file and write its name in `bibliography` of `pgm.yml`, see [Project structure](02-project-structure.md). Write `{pagebreak}` before `{bibliography}`, because its title starts no slide.
- The slides have no heading numbers, and the title slide counts as slide 1. What starts a slide and how it looks is set in `layout.yml` and `styles.yml`, see [Configuration](05-configuration.md).

Look at the finished PDF, because `pgm` gives no message in these cases:

- Too much content for one slide continues on the next page, without a title.
- A figure that is too tall moves to the next page and leaves the title alone. Set a smaller `width`.

How to show the slides is described in [Getting started](01-getting-started.md).

## Special characters

A backslash before a character makes it ordinary text:

<!-- snippet: markdown -->
```md
The book costs 5 \$, and 5\*3 = 15.

\# This line is not a heading.

\{toc} is the directive for the table of contents, and \{@eq:energy} is a cross-reference.
```

| You write | It prints |
|---|---|
| `\$` | `$` |
| `\*`, `\_` | `*`, `_` |
| `\#` at the start of a line | `#` |
| `\{` | `{` |
| `\[` | `[` |
| `\\` | `\` |

An asterisk or an underscore next to a word or a number is easily confused with an emphasis marker. Then `pgm` reports an error instead of printing something unexpected:

<!-- snippet: markdown error=E-SRC-EMPHASIS -->
```md
5*3 = 15
```

<!-- snippet: output -->
```text
article.md:1:2: error E-SRC-EMPHASIS: emphasis marker "*" has no partner in this block (hint: add the matching marker, or write a backslash before each character for literal text)
```

## Raw Typst

If something cannot be done with Markdown, insert Typst code:

<!-- snippet: markdown -->
````md
Signature:

```{=typst}
#line(length: 40%, stroke: 0.5pt)
```
````

The code reaches Typst without a change. Settings in it are valid only inside the block. With the flag `--no-raw`, the commands `pgm check` and `pgm build` refuse such blocks. This is useful when the document comes from someone else.
