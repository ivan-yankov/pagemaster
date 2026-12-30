{pages format=arabic start=1}

# Introduction {#sec:intro}

Every measurement has an error, so one value is not enough. This book repeats a measurement and works with the [mean]{.idx} of the results. The next chapter describes the method. How to write down the result is the subject of {@sec:results}

The book by Taylor [@taylor1997] is a good introduction to the subject.[^notes] The official rules are in the guide of the metrology organisations [@gum2008].

[^notes]: Readers who want more statistics, and programs to go with it, can continue with Bevington and Robinson [@bevington2003].

## Error and mistake

In everyday language an error is something that we do wrong. In a measurement the word has another meaning: the [error]{.idx} is the difference between the reading and the true value. It is always there, even when nobody has done anything wrong.

A [mistake]{.idx} is different. A wrong unit, a skipped line or a 1 that looks like a 7 are mistakes, and no formula can repair them. The only cure is care:

> A reading that is not written down is a rumour.
>
> > And a reading that is written down later is a rumour with a number.
>
> Two rules on the wall of the sample workshop

## Two kinds of error {#sec:kinds}

{@fig:targets} compares two series of shots at a target. On the left the hits are scattered around the centre. On the right they are close together, but beside the centre.

![Random error (left) and systematic error (right)](../figures/targets.svg){#fig:targets width=75%}

- A *[random error]{.idx}* changes from reading to reading. Some readings are too large, others too small, and the mean is better than a single reading.
- A *[systematic error]{.idx}* is the same in every reading. A caliper that shows 0.1 mm when it is closed makes every length 0.1 mm too large. Repeating does not help; checking the [zero point]{.idx} does.

This book is about random errors. It assumes that you have already looked for the systematic ones.

## What you need

1. An instrument that you can set to zero.
2. Paper, or the worksheet from {@app:worksheet}.
3. Time for at least four readings.
