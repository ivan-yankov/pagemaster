::: {.doctitle}
Measuring Gravity with a Pendulum
:::

::: {.docauthor}
Anna Example\
Sample Workshop for School Physics\
14 March 2026
:::

::: {.abstract}
**Abstract.** A weight on a string and a stopwatch are enough to measure the acceleration of free fall. This article explains why a pendulum is a better instrument than a falling body, derives the working formula, and evaluates four series of measurements. The result is $9.81 plus.minus 0.02 thin "m/s"^2$. The readings are sample data, made up for this article.

**Keywords:** pendulum, gravity, measurement
:::

# Introduction {#sec:intro}

A body that falls from rest without air resistance covers a distance that grows with the square of the time. Galileo described this law, and in the same book he compared the times of pendulums of different lengths [@galilei1914]. Both observations lead to the same constant, the acceleration of free fall $g$.

The question of this article is practical: *which of the two gives a better value of $g$ with simple tools?*

## Timing a fall {#sec:fall}

The distance $s$ after the time $t$ is

$$ s = 1/2 g t^2 $$ {#eq:fall}

{@fig:fall} shows the curve. A stone dropped from a height of 2 m reaches the ground after only 0.64 s. A person with a stopwatch easily makes an error of 0.2 s, which is almost a third of the whole time.[^square] The fall is simply too short.

![Distance of a free fall as a function of time; the grid lines are 1 s and 10 m apart](figures/fall.svg){#fig:fall width=50%}

[^square]: The time is squared in the formula, so the relative error of $g$ is twice as large: about 63%.

## Timing a pendulum

A pendulum repeats the same motion again and again. We can time twenty swings instead of one, and the error of the stopwatch is then divided by twenty:

```{=typst}
#align(center, block(width: 80%, {
  set text(size: 9pt)
  line(length: 100%, stroke: 0.8pt)
  v(-1pt)
  grid(
    columns: (1fr,) * 20,
    ..range(20).map(i => box(width: 100%, height: 6pt, stroke: (left: 0.8pt))),
  )
  v(3pt)
  grid(columns: (1fr, 1fr, 1fr), align: (left, center, right),
    [start], [20 periods, one error], [stop])
}))
```

This is the idea behind the whole experiment.

# Model {#sec:model}

{@sch:pendulum} shows a *simple pendulum*: a small heavy body, called the __bob__, on a light string of length $L$. The length is measured from the support to the centre of the bob, not to its upper edge.

![A simple pendulum: the string and the vertical enclose the angle of the swing, and the bob moves on an arc](figures/pendulum.svg){#sch:pendulum width=4.2cm}

## Small swings

For a small angle the time of one full swing, the period $T$, does not depend on the angle or on the mass of the bob:

$$ T = 2 pi sqrt(L / g) $$ {#eq:period}

We square both sides and solve for $g$:

$$
T^2 &= (4 pi^2 L) / g \
g &= (4 pi^2 L) / T^2
$$ {#eq:gravity}

Equation {@eq:gravity} is the working formula. It contains only a length and a time.

## Larger swings {#sec:angle}

The period grows a little with the largest angle $theta$ of the swing, in radians. A good approximation is

$$ T_theta approx T (1 + theta^2 / 16) $$ {-}

For $theta = 10 degree$ the correction is only 0.2%, so we can ignore it when we keep the swings small.

# Measurement {#sec:measurement}

## Procedure

Prepare the pendulum first:

1. Tie the bob to the string and fix the string to a firm support:
   - use a clamp, not a nail, because the string slides on a nail;
   - check that
     - the bob does not touch the wall;
     - the support does not move with the swing.
2. Measure the length $L$ to the centre of the bob.

	Measure again after the last series. A new string becomes longer under the load, and the change can be several millimetres.

Then wait until the string stops turning. The next steps are done once for each length:

{continue}

1. Pull the bob aside by less than 10° and let it go without a push.
2. Count "zero" when the bob passes the lowest point, and start the stopwatch. Count "one", "two" and so on each time it passes this point in the same direction as at "zero". The bob passes it twice in each period, so do not count the passes in the opposite direction.
3. Stop the stopwatch at the count of twenty.

::: {.note}
**Count from zero.** The most common mistake is to start the stopwatch at "one". The result is then nineteen periods instead of twenty, and $g$ comes out about 11% too large.
:::

The workshop notes give the same advice in a shorter form [@example2025]:

> Start at zero, stop at twenty, and write the reading down before you talk about it.
>
> Clara Example, *Workshop Notes*

## Choice of the length

::: {.columns n=2}
**A short pendulum**

- fits on a table;
- swings fast, so counting is hard;
- needs an exact length, because an error of 2 mm is a large part of it.

{colbreak}

**A long pendulum**

- needs a high support;
- swings slowly, so counting is easy;
- is less sensitive to small errors of the length.
:::

We used four lengths between 0.4 m and 1 m, as in an earlier talk about the same experiment [@example2024].

## Completing the series

The procedure goes on after step 5, where the stopwatch was stopped:

6. Write down the length and the time of the twenty periods.
7. Set the next length and repeat steps 2 to 6.
8. After the last length, divide each time by twenty to get the period $T$.

# Results {#sec:results}

{@tbl:values} has the readings. The last column comes from equation {@eq:gravity}.

| Length $L$, m | 20 periods, s | Period $T$, s | $g$, $"m/s"^2$ |
|:-------------:|--------------:|--------------:|---------------:|
| 0.400         | 25.4          | 1.270         | 9.79           |
| 0.600         | 31.0          | 1.550         | 9.86           |
| 0.800         | 35.9          | 1.795         | 9.80           |
| 1.000         | 40.2          | 2.010         | 9.77           |

: Readings of the four series and the values of $g$ {#tbl:values}

If the model is right, $T^2$ is proportional to $L$. {@fig:period} confirms it: the four points lie close to a straight line through the origin.

![Square of the period as a function of the length; the grid lines are 0.2 m and 1 $"s"^2$ apart](figures/period.svg){#fig:period width=50%}

## Mean value

A few lines of Python calculate the mean and its standard error [@taylor1997]:

```python
from math import pi, sqrt
from statistics import mean, stdev

lengths = [0.400, 0.600, 0.800, 1.000]  # m
times = [25.4, 31.0, 35.9, 40.2]        # s, for 20 periods

g = [4 * pi**2 * L / (t / 20)**2 for L, t in zip(lengths, times)]
print(f"{mean(g):.2f} +/- {stdev(g) / sqrt(len(g)):.2f}")
```

The program prints `9.81 +/- 0.02`. The function `stdev` divides by $n - 1$, as it should for a small number of values.

## Sources of error

The scatter of the four values has two main causes:

1. **The stopwatch.** An error of 0.2 s in 40.2 s changes $g$ by 1%. For the shortest pendulum it is 1.6%.
2. **The length.** An error of 2 mm changes $g$ by 0.5% at 0.4 m, and by 0.2% at 1 m.

The angle plays no role here, as shown in {@sec:angle}

# Conclusions

A pendulum turns a short time that is hard to measure into a long time that is easy to measure. With a string, a weight and a stopwatch we found

$$ g = 9.81 plus.minus 0.02 thin "m/s"^2 $$ {-}

A falling body timed by hand cannot come close to this [@galilei1914; @taylor1997]. The same method, ***repeat and divide***, works for every regular motion: a wheel, a dripping tap or a heartbeat.

# Acknowledgements {-}

The author thanks the imaginary pupils of the sample workshop, who counted to twenty more often than anyone should.

{bibliography}
