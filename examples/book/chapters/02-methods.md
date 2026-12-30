{pagebreak}

# Methods {#sec:methods}

This chapter measures the width of a small metal plate and calculates two numbers: the mean, which is the best value, and the standard deviation, which says how much the readings scatter.

## Measurement {#sec:measurement}

### Preparation

We use a [caliper]{.idx}, as in {@sch:caliper}. The fixed jaw is part of the scale, and the plate stands between the two jaws.

![A caliper: the fixed jaw on the left, the sliding jaw on the right, and the plate between them](../figures/caliper.svg){#sch:caliper width=8cm}

Prepare the measurement in this order:

1. Check the instrument:
   1. clean the jaws;
   2. close them and read the [zero point]{.idx};
   3. if the reading is not zero:
      1. clean the jaws again;
      2. write down the difference and subtract it from every reading.
2. Write down the temperature.

The temperature must not change during the measurement, because metal becomes longer when it is warm. Then take the readings:

{continue}

1. Open the caliper, place the plate and close the jaws gently.
2. Write down the reading.
3. Remove the plate, turn it and start again, until you have $n$ readings.

__Always open the caliper between two readings.__ Otherwise you read the same position twice, and the second reading tells you nothing new.

### Readings

{@tbl:results} has the readings of the width. {@fig:readings} shows them together with their mean.

| Reading | Width, mm |
|:-------:|----------:|
| 1       | 20.1      |
| 2       | 19.8      |
| 3       | 20.0      |
| 4       | 20.1      |

: Four readings of the width of the plate {#tbl:results}

![The four readings: the dashed line is the mean, the band is one standard deviation wide on each side, and the grid lines are 0.1 mm apart](../figures/readings.svg){#fig:readings width=70%}

## Calculation

### Mean

The mean of the readings $x_1, x_2, ..., x_n$ is

$$ macron(x) = 1/n sum_(i=1)^n x_i $$ {#eq:mean}

With the values from {@tbl:results}, equation {@eq:mean} gives $macron(x) = 20.0 thin "mm"$.

### Standard deviation

A [deviation]{.idx} is the difference between a reading and the mean. The [standard deviation]{.idx} is a typical size of the deviations:

$$ s = sqrt(1/(n - 1) sum_(i=1)^n (x_i - macron(x))^2) $$ {#eq:deviation}

The sum of the squares is $0.06 thin "mm"^2$; the single steps are in {@app:deviations}. So we have

$$ s = sqrt((0.06 thin "mm"^2) / 3) = 0.14 thin "mm" $$ {-}

### Error of the mean

The mean is more reliable than one reading, and it improves with the number of readings. Its [standard error]{.idx} is

$$ s_macron(x) = s / sqrt(n) $$ {#eq:standard-error}

Here it is $(0.14 \/ 2) thin "mm" = 0.07 thin "mm"$. The root in equation {@eq:standard-error} is the bad news of the subject: for half the error you need *four times* as many readings.
