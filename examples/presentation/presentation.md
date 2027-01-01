::: {.titlepage}
::: {.doctitle}
How Tall Is That Tree?
:::

Anna Example

20 May 2026
:::

# The question

How can we measure a tree from the ground?

- We cannot reach the top
- We have only
  - a tape measure
  - a phone that shows angles

## The idea

![The line of sight and the level line from the eye](figures/tree.svg){#fig:tree width=65%}

## The formula

The distance $d$, the angle $alpha$ in {@fig:tree} and the height of the eye $e$ give the height $h$:

$$ h = d tan alpha + e $$ {#eq:height}

The tree must stand upright on level ground.

## Three readings

The eye is 1.6 m above the ground.

| Distance, m | Angle | Height, m |
|------------:|------:|----------:|
| 15          | 48.1° | 18.3      |
| 20          | 39.5° | 18.1      |
| 25          | 33.7° | 18.3      |

: Results of equation {@eq:height} {#tbl:readings}

## The calculation

```python
from math import radians, tan
from statistics import mean

readings = [(15, 48.1), (20, 39.5), (25, 33.7)]
heights = [d * tan(radians(a)) + 1.6
           for d, a in readings]
print(f"{mean(heights):.1f} m")
```

The program prints `18.2 m`.

# The result

**The tree is about 18 m tall.**

1. Measure from two or more distances
2. Stand about as far away as the tree is tall[^angle]
3. Add the height of your eye

[^angle]: Near 45° an error of 1° in the angle changes the height by about 0.6 m.
