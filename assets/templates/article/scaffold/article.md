::: {.doctitle}
{{title}}
:::

::: {.docauthor}
{{author}}
:::

::: {.abstract}
**Abstract.** This sample shows the parts of an article: a formula, a figure, a table, a footnote and a citation. Replace the text with your own.
:::

# Introduction {#sec:intro}

A body that falls from rest without air resistance covers a distance that grows with the square of the time [@galilei1914]. The next section gives the formula, and the section after it compares some values.

Headings, formulas, figures and tables are numbered automatically. Give an element a label, such as `{#eq:fall}`, and refer to it with `{@eq:fall}`. The printed number is always correct.

# Model {#sec:model}

The distance $s$ after the time $t$ is

$$ s = 1/2 g t^2 $$ {#eq:fall}

where $g = 9.81 thin "m/s"^2$ is the acceleration of free fall.[^g] The formula holds when:

1. the body starts from rest;
2. the resistance of the air is small.

[^g]: The value changes slightly with the latitude and the height above sea level.

# Results {#sec:results}

{@tbl:values} has distances from equation {@eq:fall}, and {@fig:fall} shows the curve.

| Time, s | Distance, m |
|:-------:|:-----------:|
| 1       | 4.9         |
| 2       | 19.6        |
| 3       | 44.1        |

: Distance of the fall {#tbl:values}

![Distance as a function of time; the grid lines are 1 s and 10 m apart](figures/fall.svg){#fig:fall width=40%}

## Next steps

- Set the title, the author and the language in `pgm.yml`, and change the printed title at the top of this file.
- Change the page in `layout.yml` and the fonts in `styles.yml`.
- Put your images in `figures/` and your sources in `refs.bib`.

{bibliography}
