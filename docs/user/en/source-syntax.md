# Source syntax

How to write content: Markdown with a few extensions.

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
- `{-}` removes the number.
- Only a label and `-` are allowed in the braces. A class or a setting, such as `{.big}` or `{color=red}`, is the error `E-SRC-HEADING`.

By default only the first three levels can have a number. For `####` and deeper levels, write `{-}` or add a format, see [Configuration](configuration.md). Otherwise you get the error `E-NUM-LEVEL`.

Underlining a heading with `===` or `---` on the next line is not supported.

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
- Indentation never turns text into program code.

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

`$...$` is an inline formula, and `$$...$$` is a display formula with a number. Formulas use the syntax of Typst, not of LaTeX. Details and examples are in [Math](math.md).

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

`[^g]` puts the number in the text, and the line `[^g]: ...` has the text of the footnote. The name can have lower-case Latin letters, digits, `_` and `-`.

- Every footnote has exactly one mark in the text.
- Its text is one paragraph.
- The names are valid only in their own file, so every chapter can start from `[^1]`.

## Citations and bibliography

<!-- snippet: markdown -->
```md
The law of free fall was described by Galileo [@galilei1914].

{bibliography}
```

`[@galilei1914]` is a citation. The key is the first word of the entry in the `.bib` file. `{bibliography}` places the list of sources.

- Several sources are written together: `[@a; @b]`. Citations with only white space between them are grouped too: `[@a] [@b]` is printed like `[@a; @b]`.
- If there are citations, `{bibliography}` is required. It can appear only once in the document.
- The title of the bibliography is not in the table of contents.
- You cannot give a page of the source inside the brackets. Write it in the text.

### The file with the sources

The file is in BibTeX format. Its name is in the key `bibliography` of `pgm.yml`.

<!-- snippet: bibtex -->
```bibtex
@book{petrov2020,
  author    = {Petrov, Ivan},
  title     = {Introduction to Mechanics},
  publisher = {Sample Press},
  address   = {Sofia},
  year      = {2020},
}

@article{ivanova2022,
  author  = {Ivanova, Maria},
  title   = {Measuring Small Lengths},
  journal = {Sample Journal},
  volume  = {12},
  pages   = {34--41},
  year    = {2022},
}
```

A key that is not in the file is the error `E-CITE-UNKNOWN`. A source that is not cited gives the warning `W-CITE-UNUSED` and is not in the list.

You choose the look of the citations with `bibliography_style`, see [Configuration](configuration.md).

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
- An element with `{-}` cannot have a cross-reference, because it has no number.

The format of the cross-references is set in `layout.yml`, see [Configuration](configuration.md).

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

| Directive | What it does |
|---|---|
| `{pagebreak}` | starts a new page |
| `{continue}` | continues the numbers of the previous list |
| `{toc}` | places the table of contents |
| `{lof}` | places the list of figures |
| `{lot}` | places the list of tables |
| `{bibliography}` | places the bibliography |
| `{index}` | places the alphabetical index |
| `{appendix}` | the level-1 headings after it are appendices |
| `{pages format=roman start=1}` | starts new page numbers, on a new page |
| `{layout landscape}` | changes the page layout, on a new page |
| `{colbreak}` | continues in the next column |

- `{pages}` needs both arguments. `format` is `arabic` or `roman`.
- The name in `{layout ...}` is from `page_layouts` in `layout.yml`. `{layout default}` returns to the usual layout. There is an example in [Configuration](configuration.md).
- Mark the words for the alphabetical index like this: `[caliper]{.idx}`. The word stays in the text, and the index shows its pages.
- `{appendix}` does not start a new page. If you want one, add `{pagebreak}`.
- `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` cannot stand in a list, a quotation with `>` or a block.
- `{colbreak}` works only where there are at least two columns.

## Blocks (fenced div)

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

- `.titlepage` is a title page: a page of its own without a header and a footer. Usually it has no page number either.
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

[Configuration](configuration.md) shows how to create a style `note` with a border and a background.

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

Links such as `[text](address)`, HTML and lines of `---` are not supported. They are printed as they are written.

### Raw Typst

If something cannot be done with Markdown, insert Typst code:

<!-- snippet: markdown -->
````md
Signature:

```{=typst}
#line(length: 40%, stroke: 0.5pt)
```
````

The code reaches Typst without a change. Settings in it are valid only inside the block. With the flag `--no-raw`, the commands `pgm check` and `pgm build` refuse such blocks. This is useful when the document comes from someone else.
