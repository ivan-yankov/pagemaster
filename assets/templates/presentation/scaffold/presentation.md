::: {.titlepage}
::: {.doctitle}
{{title}}
:::

{{author}}

YYYY-MM-DD
:::

# Start here

- Type the date on the title slide
- Every `#` and `##` heading starts a slide
  - `#` gives a larger title than `##`
  - `{pagebreak}` starts a slide without a title
- Too much text continues on the next page

## A figure

![Distance of a fall; grid: 1 s and 10 m](figures/fall.svg){#fig:fall width=70%}

## A table

{@tbl:values} has the values of {@fig:fall}.

| Time, s | Distance, m |
|:-------:|:-----------:|
| 1       | 4.9         |
| 2       | 19.6        |
| 3       | 44.1        |

: Distance of the fall {#tbl:values}

## A code block

```python
g = 9.81  # m/s^2

for t in [1, 2, 3]:
    s = g * t**2 / 2
    print(f"{t} s: {s:.1f} m")
```

Keep the lines short: about 45 characters fit.

## A formula

The distance $s$ after the time $t$ is

$$ s = 1/2 g t^2 $$ {#eq:fall}

- Equation {@eq:fall} gives the values in {@tbl:values}
- Numbers stay correct when slides move
