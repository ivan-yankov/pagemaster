# Math

How to write equations using Typst syntax.

## Inline and display math

<!-- snippet: markdown -->
```md
A body falls from the height $h$ in the time $t$. The distance is

$$ s = 1/2 g t^2 $$

where $g = 9.81 thin "m/s"^2$.
```

`$...$` is an inline formula. It has no number. There must be no space next to the `$` characters on the inside: `$x$` is a formula, and `$ x $` is ordinary text.

`$$...$$` is a display formula. By default it is centred, and its number is on the right. It can take several lines, but there must be no empty line between them.

## Number, label and reference

<!-- snippet: markdown -->
```md
$$ F = m a $$ {#eq:newton}

$$ a = F / m $$ {-}

Equation {@eq:newton} is Newton's second law.
```

- `{#eq:newton}` gives the formula a label.
- `{-}` removes the number.
- `{@eq:newton}` prints the number, for example "(1)". Type the word "Equation" yourself.

The label or `{-}` stands on the same line, right after the second `$$`. You can write both: `{#eq:newton -}`. Anything else in the braces, such as `{.big}` or `{size=3}`, is the error `E-SRC-MATH-SYNTAX`. A formula without a label gets a number too, but it cannot have a cross-reference. The look of the number is set in `layout.yml`, see [Configuration](05-configuration.md).

## Commands

The commands are those of Typst. They have no backslash, and their arguments are in parentheses. Parentheses also group subscripts and powers. If you know LaTeX, the first column shows the same formula there.

### Fractions, indices and roots

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\frac{a}{b}` | `a/b`, `frac(a, b)` | fraction |
| `\frac{a+b}{c}` | `(a + b)/c` | the parentheses around the numerator are not printed |
| `a / b` | `a \/ b` | a slash instead of a fraction |
| `\binom{n}{k}` | `binom(n, k)` | binomial coefficient |
| `x_1`, `x_{ij}` | `x_1`, `x_(i j)` | subscript |
| `x^2`, `x^{n+1}` | `x^2`, `x^(n+1)` | power |
| `x'` | `x'` | derivative |
| `\sqrt{x}`, `\sqrt[3]{x}` | `sqrt(x)`, `root(3, x)` | root |

### Sums, integrals and limits

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\sum_{i=1}^{n} x_i` | `sum_(i=1)^n x_i` | sum |
| `\prod_{i=1}^{n} x_i` | `product_(i=1)^n x_i` | product |
| `\int_a^b f(x)\,dx` | `integral_a^b f(x) dif x` | integral; `dif` is the upright d |
| `\iint`, `\oint` | `integral.double`, `integral.cont` | double and contour integral |
| `\lim_{x \to 0} f(x)` | `lim_(x -> 0) f(x)` | limit |
| `\max_{x \in A} f(x)` | `max_(x in A) f(x)` | maximum; `min` in the same way |
| `\partial`, `\nabla`, `\infty` | `partial`, `nabla`, `infinity` | partial derivative, nabla, infinity |

### Operations and comparison

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `a \cdot b`, `a \times b`, `a \div b` | `a dot b`, `a times b`, `a div b` | multiplication and division |
| `a \pm b`, `a \mp b` | `a plus.minus b`, `a minus.plus b` | plus or minus |
| `a \le b`, `a \ge b`, `a \ne b` | `a <= b`, `a >= b`, `a != b` | comparison |
| `a \ll b`, `a \gg b` | `a << b`, `a >> b` | much less, much greater |
| `a \approx b`, `a \sim b`, `a \equiv b` | `a approx b`, `a tilde b`, `a equiv b` | approximately, similar, identical |
| `a \propto b` | `a prop b` | proportional |
| `a \perp b`, `a \parallel b` | `a perp b`, `a parallel b` | perpendicular, parallel |

### Sets, logic and arrows

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `x \in A`, `x \notin A` | `x in A`, `x in.not A` | element of a set |
| `A \subset B`, `A \subseteq B` | `A subset B`, `A subset.eq B` | subset |
| `A \cup B`, `A \cap B`, `A \setminus B` | `A union B`, `A inter B`, `A without B` | union, intersection, difference |
| `\varnothing` | `emptyset` | empty set |
| `\mathbb{R}`, `\mathbb{N}` | `RR`, `NN`, `ZZ`, `QQ`, `CC` | number sets |
| `\forall x`, `\exists x` | `forall x`, `exists x` | for all, there exists |
| `\neg p`, `p \land q`, `p \lor q` | `not p`, `p and q`, `p or q` | not, and, or |
| `a \to b`, `a \leftarrow b`, `a \mapsto b` | `a -> b`, `a <- b`, `a arrow.r.bar b` | arrows |
| `p \Rightarrow q`, `p \Leftrightarrow q` | `p => q`, `p <=> q` | implication, equivalence |

### Letters and functions

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\alpha`, `\beta`, `\pi`, `\varphi` | `alpha`, `beta`, `pi`, `phi` | small Greek letters, by their names |
| `\Delta`, `\Omega` | `Delta`, `Omega` | capital Greek letters |
| `\epsilon`, `\phi` | `epsilon.alt`, `phi.alt` | the other form of the letter |
| `\sin x`, `\ln x`, `\log_2 x` | `sin x`, `ln x`, `log_2 x` | functions |
| `\operatorname{rank} A` | `op("rank") A` | a function with your own name |
| `\mathrm{x}`, `\mathbf{x}` | `upright(x)`, `upright(bold(x))` | upright, upright bold |
| `\boldsymbol{x}` | `bold(x)` | bold italic |
| `\mathcal{L}`, `\mathfrak{g}` | `cal(L)`, `frak(g)` | script, Gothic |

### Marks, brackets and dots

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\vec{a}`, `\hat{x}`, `\bar{x}`, `\tilde{x}` | `arrow(a)`, `hat(x)`, `macron(x)`, `tilde(x)` | mark above a letter |
| `\dot{x}`, `\ddot{x}` | `dot(x)`, `dot.double(x)` | derivative by time |
| `\overline{a+b}`, `\underline{a+b}` | `overline(a + b)`, `underline(a + b)` | line above and below |
| `\underbrace{a+b}_{\text{sum}}` | `underbrace(a + b, "sum")` | brace with a text; also `overbrace` |
| `\left(\frac{a}{b}\right)` | `(a/b)` | brackets grow by themselves |
| `\lvert x \rvert`, `\lVert x \rVert` | `abs(x)`, `norm(x)` | absolute value, norm |
| `\lfloor x \rfloor`, `\lceil x \rceil` | `floor(x)`, `ceil(x)` | rounding down and up |
| `\ldots`, `\cdots` | `dots.h`, `dots.c` | dots; also `dots.v` and `dots.down` |

### Matrices and cases

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\begin{pmatrix} a & b \\ c & d \end{pmatrix}` | `mat(a, b; c, d)` | a comma between columns, a semicolon between rows |
| `\begin{bmatrix} a & b \\ c & d \end{bmatrix}` | `mat(delim: "[", a, b; c, d)` | other brackets; also for a vector |
| `\begin{pmatrix} a \\ b \end{pmatrix}` | `vec(a, b)` | column vector |
| `\begin{cases} 1 & x > 0 \\ 0 & x = 0 \end{cases}` | `cases(1 & x > 0, 0 & x = 0)` | a function that is defined in parts |

### Text, units and spaces

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `5\,\text{kg}` | `5 thin "kg"` | text in quotes, units |
| `10^\circ` | `10 degree` | degrees |
| `a\,b`, `a\:b`, `a\;b` | `a thin b`, `a med b`, `a thick b` | small spaces |
| `a \quad b`, `a \qquad b` | `a quad b`, `a wide b` | large spaces |

These are the most used commands. The whole list is in the documentation of Typst, under Math and Symbols.

## Examples

The roots of a quadratic equation, a sum, an integral and a limit:

<!-- snippet: markdown -->
```md
$$ x_(1,2) = (-b plus.minus sqrt(b^2 - 4 a c)) / (2 a) $$ {#eq:quadratic}

$$ sum_(k=1)^n k = (n (n + 1)) / 2 $$

$$ integral_a^b f(x) dif x = F(b) - F(a) $$

$$ lim_(x -> 0) (sin x) / x = 1 $$
```

Matrices, and a function that is defined in parts:

<!-- snippet: markdown -->
```md
$$ mat(a, b; c, d) vec(x, y) = vec(a x + b y, c x + d y) $$

$$ f(x) = cases(x^2 quad & x >= 0, -x quad & x < 0) $$
```

A calculation of several lines. `\` starts a new line, and `&` shows where the lines are aligned:

<!-- snippet: markdown -->
```md
$$
(a + b)^2 &= (a + b)(a + b) \
&= a^2 + 2 a b + b^2
$$ {#eq:square}
```

A long display formula is not broken automatically. If it is wider than the text column, it is printed over its number and leaves the column. This happens easily with two columns. Split such a formula yourself with `\`:

<!-- snippet: markdown -->
```md
$$
(a + b)^6 &= a^6 + 6 a^5 b + 15 a^4 b^2 + 20 a^3 b^3 \
&+ 15 a^2 b^4 + 6 a b^5 + b^6
$$ {#eq:sixth}
```

Mean and standard deviation:

<!-- snippet: markdown -->
```md
$$ macron(x) = 1/n sum_(i=1)^n x_i $$ {#eq:mean}

$$ sigma = sqrt(1/(n - 1) sum_(i=1)^n (x_i - macron(x))^2) $$ {#eq:deviation}
```

## Typical mistakes

### A formula that is not closed

<!-- snippet: markdown error=E-SRC-MATH-UNCLOSED -->
```md
The energy is

$$ E = m c^2

where $c$ is the speed of light.
```

<!-- snippet: output -->
```text
article.md:3:1: error E-SRC-MATH-UNCLOSED: display math is never closed (hint: add "$$" after the formula, before any blank line and in the same list item, blockquote or div)
```

`pgm check` finds this error too.

### A mistake inside the formula

`pgm check` does not read the commands in a formula. Typst does, so you see such errors only with `pgm build`, with the code `E-TYPST-COMPILE`. The message shows the line where the paragraph or the formula starts, without a column.

- Several letters next to each other are one name. `ab` gives the error `unknown variable: ab`. Write the product of *a* and *b* as `a b`.
- A LaTeX command such as `\frac{a}{b}` does not work. Use the tables above.
- Text in a formula is written in quotes: `"m/s"`. A quote that is not closed is the error `E-SRC-MATH-DELIMITER`.

### The dollar sign in the text

If a `$` must not start a formula, write `\$`.
