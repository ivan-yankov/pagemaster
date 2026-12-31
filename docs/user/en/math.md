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

The label or `{-}` stands on the same line, right after the second `$$`. You can write both: `{#eq:newton -}`. Anything else in the braces, such as `{.big}` or `{size=3}`, is the error `E-SRC-MATH-SYNTAX`. A formula without a label gets a number too, but it cannot have a cross-reference. The look of the number is set in `layout.yml`, see [Configuration](configuration.md).

## From LaTeX to Typst

Typst commands have no backslash, and their arguments are in parentheses. Parentheses also group subscripts and powers.

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Note |
|---|---|---|
| `\frac{a}{b}` | `a/b`, `frac(a, b)` | fraction |
| `\frac{a+b}{c}` | `(a + b)/c` | the parentheses around the numerator are not printed |
| `x_1`, `x_{ij}` | `x_1`, `x_(i j)` | subscript |
| `x^2`, `x^{n+1}` | `x^2`, `x^(n+1)` | power |
| `\sqrt{x}`, `\sqrt[3]{x}` | `sqrt(x)`, `root(3, x)` | root |
| `\sum_{i=1}^{n} x_i` | `sum_(i=1)^n x_i` | sum |
| `\prod_{i=1}^{n} x_i` | `product_(i=1)^n x_i` | product |
| `\int_a^b f(x)\,dx` | `integral_a^b f(x) dif x` | integral |
| `\lim_{x \to 0} f(x)` | `lim_(x -> 0) f(x)` | limit |
| `\begin{pmatrix} a & b \\ c & d \end{pmatrix}` | `mat(a, b; c, d)` | matrix: a comma between columns, a semicolon between rows |
| `\begin{pmatrix} a \\ b \end{pmatrix}` | `vec(a, b)` | column vector |
| `\alpha`, `\pi`, `\Omega` | `alpha`, `pi`, `Omega` | Greek letters |
| `\sin x`, `\ln x` | `sin x`, `ln x` | functions |
| `a \cdot b`, `a \times b` | `a dot b`, `a times b` | multiplication |
| `a \pm b` | `a plus.minus b` | plus or minus |
| `a \le b`, `a \ne b` | `a <= b`, `a != b` | comparison |
| `a \approx b` | `a approx b` | approximately equal |
| `a \to b`, `a \Rightarrow b` | `a -> b`, `a => b` | arrows |
| `x \in A` | `x in A` | element of a set |
| `\infty`, `\partial`, `\nabla` | `infinity`, `partial`, `nabla` | symbols |
| `\vec{a}`, `\hat{x}`, `\bar{x}` | `arrow(a)`, `hat(x)`, `macron(x)` | mark above a letter |
| `\mathbb{R}`, `\mathbf{x}` | `RR`, `upright(bold(x))` | look of the letter |
| `5\,\text{kg}` | `5 thin "kg"` | text and units |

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
- A LaTeX command such as `\frac{a}{b}` does not work. Use the table above.
- Text in a formula is written in quotes: `"m/s"`. A quote that is not closed is the error `E-SRC-MATH-DELIMITER`.

### The dollar sign in the text

If a `$` must not start a formula, write `\$`.
