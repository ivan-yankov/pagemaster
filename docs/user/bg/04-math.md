# Формули

Как се пишат формули със синтаксис на Typst.

## Формула в реда и отделна формула

<!-- snippet: markdown -->
```md
A body falls from the height $h$ in the time $t$. The distance is

$$ s = 1/2 g t^2 $$

where $g = 9.81 thin "m/s"^2$.
```

`$...$` е формула в реда. Тя няма номер. До знаците `$` отвътре не трябва да има интервал: `$x$` е формула, а `$ x $` е обикновен текст.

`$$...$$` е отделна формула. По подразбиране тя е центрирана, а номерът ѝ е вдясно. Може да заема няколко реда, но между тях не трябва да има празен ред.

## Номер, етикет и препратка

<!-- snippet: markdown -->
```md
$$ F = m a $$ {#eq:newton}

$$ a = F / m $$ {-}

Equation {@eq:newton} is Newton's second law.
```

- `{#eq:newton}` дава етикет на формулата.
- `{-}` маха номера.
- `{@eq:newton}` отпечатва номера, например „(1)“. Думата „Формула“ пишете сами.

Етикетът или `{-}` стои на същия ред, веднага след втория знак `$$`. Може да напишете и двете: `{#eq:newton -}`. Всичко друго в скобите, например `{.big}` или `{size=3}`, е грешка `E-SRC-MATH-SYNTAX`. Формула без етикет също получава номер, но към нея не може да се прави препратка. Видът на номера се задава в `layout.yml`, вижте [Конфигурация](05-configuration.md).

## Команди

Командите са тези на Typst. Те нямат обратна наклонена черта, а аргументите им са в кръгли скоби. Скобите групират и индекси, и степени. Ако знаете LaTeX, първата колона показва същата формула там.

### Дроби, индекси и корени

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `\frac{a}{b}` | `a/b`, `frac(a, b)` | дроб |
| `\frac{a+b}{c}` | `(a + b)/c` | скобите около числителя не се отпечатват |
| `a / b` | `a \/ b` | наклонена черта вместо дроб |
| `\binom{n}{k}` | `binom(n, k)` | биномен коефициент |
| `x_1`, `x_{ij}` | `x_1`, `x_(i j)` | долен индекс |
| `x^2`, `x^{n+1}` | `x^2`, `x^(n+1)` | степен |
| `x'` | `x'` | производна |
| `\sqrt{x}`, `\sqrt[3]{x}` | `sqrt(x)`, `root(3, x)` | корен |

### Суми, интеграли и граници

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `\sum_{i=1}^{n} x_i` | `sum_(i=1)^n x_i` | сума |
| `\prod_{i=1}^{n} x_i` | `product_(i=1)^n x_i` | произведение |
| `\int_a^b f(x)\,dx` | `integral_a^b f(x) dif x` | интеграл; `dif` е правото d |
| `\iint`, `\oint` | `integral.double`, `integral.cont` | двоен и контурен интеграл |
| `\lim_{x \to 0} f(x)` | `lim_(x -> 0) f(x)` | граница |
| `\max_{x \in A} f(x)` | `max_(x in A) f(x)` | максимум; `min` се пише по същия начин |
| `\partial`, `\nabla`, `\infty` | `partial`, `nabla`, `infinity` | частна производна, набла, безкрайност |

### Действия и сравнение

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `a \cdot b`, `a \times b`, `a \div b` | `a dot b`, `a times b`, `a div b` | умножение и деление |
| `a \pm b`, `a \mp b` | `a plus.minus b`, `a minus.plus b` | плюс-минус |
| `a \le b`, `a \ge b`, `a \ne b` | `a <= b`, `a >= b`, `a != b` | сравнение |
| `a \ll b`, `a \gg b` | `a << b`, `a >> b` | много по-малко, много по-голямо |
| `a \approx b`, `a \sim b`, `a \equiv b` | `a approx b`, `a tilde b`, `a equiv b` | приблизително, подобно, тъждествено |
| `a \propto b` | `a prop b` | пропорционално |
| `a \perp b`, `a \parallel b` | `a perp b`, `a parallel b` | перпендикулярно, успоредно |

### Множества, логика и стрелки

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `x \in A`, `x \notin A` | `x in A`, `x in.not A` | принадлежност |
| `A \subset B`, `A \subseteq B` | `A subset B`, `A subset.eq B` | подмножество |
| `A \cup B`, `A \cap B`, `A \setminus B` | `A union B`, `A inter B`, `A without B` | обединение, сечение, разлика |
| `\varnothing` | `emptyset` | празно множество |
| `\mathbb{R}`, `\mathbb{N}` | `RR`, `NN`, `ZZ`, `QQ`, `CC` | числови множества |
| `\forall x`, `\exists x` | `forall x`, `exists x` | за всяко, съществува |
| `\neg p`, `p \land q`, `p \lor q` | `not p`, `p and q`, `p or q` | не, и, или |
| `a \to b`, `a \leftarrow b`, `a \mapsto b` | `a -> b`, `a <- b`, `a arrow.r.bar b` | стрелки |
| `p \Rightarrow q`, `p \Leftrightarrow q` | `p => q`, `p <=> q` | следствие, равносилност |

### Букви и функции

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `\alpha`, `\beta`, `\pi`, `\varphi` | `alpha`, `beta`, `pi`, `phi` | малки гръцки букви, с имената им |
| `\Delta`, `\Omega` | `Delta`, `Omega` | главни гръцки букви |
| `\epsilon`, `\phi` | `epsilon.alt`, `phi.alt` | другата форма на буквата |
| `\sin x`, `\ln x`, `\log_2 x` | `sin x`, `ln x`, `log_2 x` | функции |
| `\operatorname{rank} A` | `op("rank") A` | функция със собствено име |
| `\mathrm{x}`, `\mathbf{x}` | `upright(x)`, `upright(bold(x))` | изправена, изправена получерна |
| `\boldsymbol{x}` | `bold(x)` | получерен курсив |
| `\mathcal{L}`, `\mathfrak{g}` | `cal(L)`, `frak(g)` | ръкописна, готическа |

### Знаци над букви, скоби и многоточия

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `\vec{a}`, `\hat{x}`, `\bar{x}`, `\tilde{x}` | `arrow(a)`, `hat(x)`, `macron(x)`, `tilde(x)` | знак над буква |
| `\dot{x}`, `\ddot{x}` | `dot(x)`, `dot.double(x)` | производна по времето |
| `\overline{a+b}`, `\underline{a+b}` | `overline(a + b)`, `underline(a + b)` | черта отгоре и отдолу |
| `\underbrace{a+b}_{\text{sum}}` | `underbrace(a + b, "sum")` | скоба с текст; също и `overbrace` |
| `\left(\frac{a}{b}\right)` | `(a/b)` | скобите растат сами |
| `\lvert x \rvert`, `\lVert x \rVert` | `abs(x)`, `norm(x)` | модул, норма |
| `\lfloor x \rfloor`, `\lceil x \rceil` | `floor(x)`, `ceil(x)` | закръгляне надолу и нагоре |
| `\ldots`, `\cdots` | `dots.h`, `dots.c` | многоточие; също и `dots.v` и `dots.down` |

### Матрици и случаи

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `\begin{pmatrix} a & b \\ c & d \end{pmatrix}` | `mat(a, b; c, d)` | запетая между колоните, точка и запетая между редовете |
| `\begin{bmatrix} a & b \\ c & d \end{bmatrix}` | `mat(delim: "[", a, b; c, d)` | други скоби; също и за вектор |
| `\begin{pmatrix} a \\ b \end{pmatrix}` | `vec(a, b)` | вектор стълб |
| `\begin{cases} 1 & x > 0 \\ 0 & x = 0 \end{cases}` | `cases(1 & x > 0, 0 & x = 0)` | функция, дефинирана на части |

### Текст, мерни единици и интервали

<!-- snippet: math-table column=2 -->
| LaTeX | Typst | Бележка |
|---|---|---|
| `5\,\text{kg}` | `5 thin "kg"` | текст в кавички, мерни единици |
| `10^\circ` | `10 degree` | градуси |
| `a\,b`, `a\:b`, `a\;b` | `a thin b`, `a med b`, `a thick b` | малки интервали |
| `a \quad b`, `a \qquad b` | `a quad b`, `a wide b` | големи интервали |

Това са най-използваните команди. Пълният списък е в документацията на Typst, в разделите Math и Symbols.

## Примери

Корени на квадратно уравнение, сума, интеграл и граница:

<!-- snippet: markdown -->
```md
$$ x_(1,2) = (-b plus.minus sqrt(b^2 - 4 a c)) / (2 a) $$ {#eq:quadratic}

$$ sum_(k=1)^n k = (n (n + 1)) / 2 $$

$$ integral_a^b f(x) dif x = F(b) - F(a) $$

$$ lim_(x -> 0) (sin x) / x = 1 $$
```

Матрици и функция, която е дефинирана на части:

<!-- snippet: markdown -->
```md
$$ mat(a, b; c, d) vec(x, y) = vec(a x + b y, c x + d y) $$

$$ f(x) = cases(x^2 quad & x >= 0, -x quad & x < 0) $$
```

Преобразуване на няколко реда. `\` започва нов ред, а `&` показва къде редовете се подравняват:

<!-- snippet: markdown -->
```md
$$
(a + b)^2 &= (a + b)(a + b) \
&= a^2 + 2 a b + b^2
$$ {#eq:square}
```

Дълга отделна формула не се пренася автоматично. Ако е по-широка от колоната с текст, тя се отпечатва върху номера си и излиза от колоната. Това се случва лесно при две колони. Разделете такава формула сами с `\`:

<!-- snippet: markdown -->
```md
$$
(a + b)^6 &= a^6 + 6 a^5 b + 15 a^4 b^2 + 20 a^3 b^3 \
&+ 15 a^2 b^4 + 6 a b^5 + b^6
$$ {#eq:sixth}
```

Средна стойност и стандартно отклонение:

<!-- snippet: markdown -->
```md
$$ macron(x) = 1/n sum_(i=1)^n x_i $$ {#eq:mean}

$$ sigma = sqrt(1/(n - 1) sum_(i=1)^n (x_i - macron(x))^2) $$ {#eq:deviation}
```

## Типични грешки

### Незатворена формула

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

Тази грешка я открива и `pgm check`.

### Грешка в самата формула

`pgm check` не чете командите във формулата. Това прави Typst, затова такива грешки се виждат едва при `pgm build`, с код `E-TYPST-COMPILE`. Съобщението показва реда, на който започва параграфът или формулата, без колона.

- Няколко букви една до друга са едно име. `ab` дава грешка `unknown variable: ab`. Произведението на *a* и *b* се пише `a b`.
- Команда на LaTeX като `\frac{a}{b}` не работи. Използвайте таблиците по-горе.
- Текст във формулата се пише в кавички: `"m/s"`. Незатворена кавичка е грешка `E-SRC-MATH-DELIMITER`.

### Знакът за долар в текста

Ако `$` не трябва да започва формула, напишете `\$`.
