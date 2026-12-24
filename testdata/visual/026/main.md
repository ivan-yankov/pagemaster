{toc}

# Elements {#sec:elements}

References to every kind: {@sec:elements}, {@sec:sub}, {@eq:energy}, {@fig:plot}, {@sch:flow}, {@tbl:values} and {@app:data}. In the appendix: {@eq:data} and {@tbl:long}.

$$ E = m c^2 $$ {#eq:energy}

A formula without a number, then one with several lines:

$$ integral_0^1 x^2 dif x = 1/3 $$ {-}

$$
(a + b)^2 &= (a + b)(a + b) \
          &= a^2 + 2 a b + b^2
$$

![A plot with a *caption* that refers to {@eq:energy}](images/plot.svg){#fig:plot width=60%}

![A scheme has its own counter](images/scheme.svg){#sch:flow width=6cm}

| Quantity | Symbol | Value |
|:---------|:------:|------:|
| Mass     | m      | 3.5   |
| Speed    | c      | 12    |

: Measured values {#tbl:values}

![Only this text, without a label and a number](images/plot.svg){- width=30%}

## Elements under a heading of level 2 {#sec:sub}

This text and the elements below start at the offset of the heading.

$$ x + y = z $$

![Placed from the offset of the heading](images/plot.svg){width=100%}

# Elements in a list

1. $$ a = b $$

2. ![The first block of an item](images/scheme.svg){width=50%}

3. | A | B |
   |---|---|
   | 1 | 2 |

   : A table as the first block

4. An item with text, then a formula:

   $$ c = d $$

# Tall image

![This image is higher than a page, so it is reduced until the caption fits below it](images/tall.svg){width=100%}

# Plain heading {-}

The counters go on after a heading without a number:

$$ e = f $$

{appendix}

# Data {#app:data}

$$ g = h $$ {#eq:data}

The table continues on the next page with its header row.

| n | Square | Cube |
|--:|-------:|-----:|
| 1 | 1 | 1 |
| 2 | 4 | 8 |
| 3 | 9 | 27 |
| 4 | 16 | 64 |
| 5 | 25 | 125 |
| 6 | 36 | 216 |
| 7 | 49 | 343 |
| 8 | 64 | 512 |
| 9 | 81 | 729 |
| 10 | 100 | 1000 |
| 11 | 121 | 1331 |
| 12 | 144 | 1728 |
| 13 | 169 | 2197 |
| 14 | 196 | 2744 |
| 15 | 225 | 3375 |
| 16 | 256 | 4096 |
| 17 | 289 | 4913 |
| 18 | 324 | 5832 |
| 19 | 361 | 6859 |
| 20 | 400 | 8000 |
| 21 | 441 | 9261 |
| 22 | 484 | 10648 |
| 23 | 529 | 12167 |
| 24 | 576 | 13824 |
| 25 | 625 | 15625 |
| 26 | 676 | 17576 |
| 27 | 729 | 19683 |
| 28 | 784 | 21952 |
| 29 | 841 | 24389 |
| 30 | 900 | 27000 |
| 31 | 961 | 29791 |
| 32 | 1024 | 32768 |
| 33 | 1089 | 35937 |
| 34 | 1156 | 39304 |
| 35 | 1225 | 42875 |
| 36 | 1296 | 46656 |
| 37 | 1369 | 50653 |
| 38 | 1444 | 54872 |
| 39 | 1521 | 59319 |
| 40 | 1600 | 64000 |

: Squares and cubes {#tbl:long}
