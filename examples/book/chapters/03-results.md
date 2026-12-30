{pagebreak}

# Results {#sec:results}

A result has three parts: a value, its [uncertainty]{.idx} and a unit. If one of them is missing, the reader has to guess.

## Writing a result {#sec:writing}

For the plate we write

$$ b = (20.00 plus.minus 0.07) thin "mm" $$ {#eq:width}

The form follows a few simple rules:

- Round the uncertainty to one digit, or to two when the first one is 1.
- Round the value to the same decimal place. `20.00 ± 0.07` is right; `20 ± 0.07` and `20.0000 ± 0.07` are not.
- Say what the uncertainty means. In this book it is one [standard error]{.idx}.

## Combining results

A plate has a width $b$ and a height $h$, and often we need its area $A = b h$. Each length has its own uncertainty, $Delta b$ and $Delta h$. For a product the relative uncertainties are added as squares:

$$
(Delta A) / A = sqrt(((Delta b) / b)^2 + ((Delta h) / h)^2)
$$ {#eq:product}

::: {.example}
**Example.** The width is $20.00 plus.minus 0.07 thin "mm"$ and the height is $35.0 plus.minus 0.1 thin "mm"$. The area is $700 thin "mm"^2$. Equation {@eq:product} gives

$$ (Delta A) / A = sqrt(0.0035^2 + 0.0029^2) = 0.0045 $$ {-}

so $Delta A = 0.0045 dot 700 thin "mm"^2 = 3 thin "mm"^2$, and the result is $A = 700 plus.minus 3 thin "mm"^2$.
:::

For a sum or a difference, the same rule holds for the [absolute uncertainty]{.idx}: add the squares and take the root.

## Checking with a program

A spreadsheet or a short program saves work when there are many readings. This one repeats the calculation of {@sec:methods}

```python
from math import sqrt
from statistics import mean, stdev

readings = [20.1, 19.8, 20.0, 20.1]  # mm

error = stdev(readings) / sqrt(len(readings))
print(f"b = {mean(readings):.2f} +/- {error:.2f} mm")
```

It prints one line:

```
b = 20.00 +/- 0.07 mm
```

## When a reading looks wrong {-}

Sooner or later one reading will be far away from the others. Such an [outlier]{.idx} is tempting to delete. Resist, and go through this list:

1. Look for a mistake: a wrong unit, a wrong line, two digits exchanged.
2. If you find one, correct it and write down why.
3. If you find none, take more readings, keep them all, and mark the strange one with a star (\*).

A result with an honest, large uncertainty is worth more than a beautiful one that nobody can repeat.
