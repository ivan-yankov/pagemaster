#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-box("doctitle")[

#pm-p("doctitle")[Measuring Gravity with a Pendulum]
]

#v(10pt, weak: true)

#pm-box("docauthor")[

#pm-p("docauthor")[Anna Example#linebreak();Sample Workshop for School Physics#linebreak();14 March 2026]
]

#v(24pt, weak: true)

#pm-box("abstract")[

#pm-p("abstract")[#text(weight: "bold")[Abstract\.]; A weight on a string and a stopwatch are enough to measure the acceleration of free fall\. This article explains why a pendulum is a better instrument than a falling body, derives the working formula, and evaluates four series of measurements\. The result is $9.81 plus.minus 0.02 thin "m/s"^2$\. The readings are sample data, made up for this article\.]

#v(6pt, weak: true)

#pm-p("abstract")[#text(weight: "bold")[Keywords:]; pendulum, gravity, measurement]
]

#v(28pt, weak: true)

#pm-heading(1, label: <pm-sec-intro>)[Introduction]
#metadata([Introduction])<pm-chapter>

#v(6pt, weak: true)

#pm-p("body", after-kept: true)[A body that falls from rest without air resistance covers a distance that grows with the square of the time\. Galileo described this law, and in the same book he compared the times of pendulums of different lengths #cite(label("galilei1914"));\. Both observations lead to the same constant, the acceleration of free fall $g$\.]

#v(6pt, weak: true)

#pm-p("body")[The question of this article is practical: #text(style: "italic")[which of the two gives a better value of $g$ with simple tools?];]

#v(20pt, weak: true)

#pm-heading(2, label: <pm-sec-fall>)[Timing a fall]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[The distance $s$ after the time $t$ is]

#v(12pt, weak: true)

#pm-equation($ s = 1/2 g t^2
$, label: <pm-eq-fall>, base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, noted: true)[#pm-ref("figure", <pm-fig-fall>); shows the curve\. A stone dropped from a height of 2 m reaches the ground after only 0\.64 s\. A person with a stopwatch easily makes an error of 0\.2 s, which is almost a third of the whole time\.#pm-note(1)[The time is squared in the formula, so the relative error of $g$ is twice as large: about 63%\.]; The fall is simply too short\.]

#v(18pt, weak: true)

#pm-figure("figure", image("../figures/fall.svg"), width: 50%, label: <pm-fig-fall>, base: 13.2pt, caption: [Distance of a free fall as a function of time; the grid lines are 1 s and 10 m apart])

#v(26pt, weak: true)

#pm-heading(2)[Timing a pendulum]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[A pendulum repeats the same motion again and again\. We can time twenty swings instead of one, and the error of the stopwatch is then divided by twenty:]

#v(6pt, weak: true)

#[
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
]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[This is the idea behind the whole experiment\.]

#v(22pt, weak: true)

#pm-heading(1, label: <pm-sec-model>)[Model]
#metadata([Model])<pm-chapter>

#v(6pt, weak: true)

#pm-p("body", after-kept: true)[#pm-ref("scheme", <pm-sch-pendulum>); shows a #text(style: "italic")[simple pendulum];: a small heavy body, called the #underline[bob];, on a light string of length $L$\. The length is measured from the support to the centre of the bob, not to its upper edge\.]

#v(18pt, weak: true)

#pm-figure("scheme", image("../figures/pendulum.svg"), width: 119.055118pt, label: <pm-sch-pendulum>, caption: [A simple pendulum: the string and the vertical enclose the angle of the swing, and the bob moves on an arc])

#v(26pt, weak: true)

#pm-heading(2)[Small swings]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[For a small angle the time of one full swing, the period $T$, does not depend on the angle or on the mass of the bob:]

#v(12pt, weak: true)

#pm-equation($ T = 2 pi sqrt(L / g)
$, label: <pm-eq-period>, base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[We square both sides and solve for $g$:]

#v(12pt, weak: true)

#pm-equation($ T^2 &= (4 pi^2 L) / g \
g &= (4 pi^2 L) / T^2
$, label: <pm-eq-gravity>, base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[Equation #pm-ref("equation", <pm-eq-gravity>); is the working formula\. It contains only a length and a time\.]

#v(20pt, weak: true)

#pm-heading(2, label: <pm-sec-angle>)[Larger swings]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[The period grows a little with the largest angle $theta$ of the swing, in radians\. A good approximation is]

#v(12pt, weak: true)

#pm-equation($ T_theta approx T (1 + theta^2 / 16)
$, numbered: false, base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[For $theta = 10 degree$ the correction is only 0\.2%, so we can ignore it when we keep the swings small\.]

#v(22pt, weak: true)

#pm-heading(1, label: <pm-sec-measurement>)[Measurement]
#metadata([Measurement])<pm-chapter>

#v(20pt, weak: true)

#pm-heading(2)[Procedure]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[Prepare the pendulum first:]

#v(6pt, weak: true)

#pm-item("1.", ("1.", "2."), 13.2pt)[Tie the bob to the string and fix the string to a firm support:]

#v(2pt, weak: true)

#pm-item("○", ("○",), 26.4pt)[use a clamp, not a nail, because the string slides on a nail;]

#v(2pt, weak: true)

#pm-item("○", ("○",), 26.4pt)[check that]

#v(2pt, weak: true)

#pm-item("–", ("–",), 39.6pt)[the bob does not touch the wall;]

#v(2pt, weak: true)

#pm-item("–", ("–",), 39.6pt)[the support does not move with the swing\.]

#v(2pt, weak: true)

#pm-item("2.", ("1.", "2."), 13.2pt)[Measure the length $L$ to the centre of the bob\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, indent: true)[Measure again after the last series\. A new string becomes longer under the load, and the change can be several millimetres\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[Then wait until the string stops turning\. The next steps are done once for each length:]

#v(6pt, weak: true)

#pm-item("3.", ("3.", "4.", "5."), 13.2pt)[Pull the bob aside by less than 10° and let it go without a push\.]

#v(2pt, weak: true)

#pm-item("4.", ("3.", "4.", "5."), 13.2pt)[Count "zero" when the bob passes the lowest point, and start the stopwatch\. Count "one", "two" and so on each time it passes this point in the same direction as at "zero"\. The bob passes it twice in each period, so do not count the passes in the opposite direction\.]

#v(2pt, weak: true)

#pm-item("5.", ("3.", "4.", "5."), 13.2pt)[Stop the stopwatch at the count of twenty\.]

#v(14pt, weak: true)

#pm-box("note", base: 13.2pt)[

#pm-p("note")[#text(weight: "bold")[Count from zero\.]; The most common mistake is to start the stopwatch at "one"\. The result is then nineteen periods instead of twenty, and $g$ comes out about 11% too large\.]
]

#v(12pt, weak: true)

#pm-p("body", base: 13.2pt)[The workshop notes give the same advice in a shorter form #cite(label("example2025"));:]

#v(12pt, weak: true)

#pm-quote(base: 13.2pt)[

#pm-p("quote")[Start at zero, stop at twenty, and write the reading down before you talk about it\.]

#v(6pt, weak: true)

#pm-p("quote")[Clara Example, #text(style: "italic")[Workshop Notes];]
]

#v(20pt, weak: true)

#pm-heading(2)[Choice of the length]

#v(6pt, weak: true)

#columns(2)[

#pm-p("body", base: 13.2pt, after-kept: true)[#text(weight: "bold")[A short pendulum];]

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[fits on a table;]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[swings fast, so counting is hard;]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[needs an exact length, because an error of 2 mm is a large part of it\.]

#colbreak()

#pm-p("body", base: 13.2pt)[#text(weight: "bold")[A long pendulum];]

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[needs a high support;]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[swings slowly, so counting is easy;]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[is less sensitive to small errors of the length\.]
]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[We used four lengths between 0\.4 m and 1 m, as in an earlier talk about the same experiment #cite(label("example2024"));\.]

#v(20pt, weak: true)

#pm-heading(2)[Completing the series]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[The procedure goes on after step 5, where the stopwatch was stopped:]

#v(6pt, weak: true)

#pm-item("6.", ("6.", "7.", "8."), 13.2pt)[Write down the length and the time of the twenty periods\.]

#v(2pt, weak: true)

#pm-item("7.", ("6.", "7.", "8."), 13.2pt)[Set the next length and repeat steps 2 to 6\.]

#v(2pt, weak: true)

#pm-item("8.", ("6.", "7.", "8."), 13.2pt)[After the last length, divide each time by twenty to get the period $T$\.]

#v(22pt, weak: true)

#pm-heading(1, label: <pm-sec-results>)[Results]
#metadata([Results])<pm-chapter>

#v(6pt, weak: true)

#pm-p("body", after-kept: true)[#pm-ref("table", <pm-tbl-values>); has the readings\. The last column comes from equation #pm-ref("equation", <pm-eq-gravity>);\.]

#v(18pt, weak: true)

#pm-table(("center", "right", "right", "right"),
  ([Length $L$, m], [20 periods, s], [Period $T$, s], [$g$, $"m/s"^2$]),
  (
    ([0\.400], [25\.4], [1\.270], [9\.79]),
    ([0\.600], [31\.0], [1\.550], [9\.86]),
    ([0\.800], [35\.9], [1\.795], [9\.80]),
    ([1\.000], [40\.2], [2\.010], [9\.77]),
  ), label: <pm-tbl-values>, caption: [Readings of the four series and the values of $g$])

#v(12pt, weak: true)

#pm-p("body")[If the model is right, $T^2$ is proportional to $L$\. #pm-ref("figure", <pm-fig-period>); confirms it: the four points lie close to a straight line through the origin\.]

#v(18pt, weak: true)

#pm-figure("figure", image("../figures/period.svg"), width: 50%, label: <pm-fig-period>, caption: [Square of the period as a function of the length; the grid lines are 0\.2 m and 1 $"s"^2$ apart])

#v(26pt, weak: true)

#pm-heading(2)[Mean value]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[A few lines of Python calculate the mean and its standard error #cite(label("taylor1997"));:]

#v(12pt, weak: true)

#pm-code("from math import pi, sqrt\u{a}from statistics import mean, stdev\u{a}\u{a}lengths = [0.400, 0.600, 0.800, 1.000]  # m\u{a}times = [25.4, 31.0, 35.9, 40.2]        # s, for 20 periods\u{a}\u{a}g = [4 * pi**2 * L / (t / 20)**2 for L, t in zip(lengths, times)]\u{a}print(f\"{mean(g):.2f} +/- {stdev(g) / sqrt(len(g)):.2f}\")", lang: "python", base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[The program prints #raw("9.81 +/- 0.02");\. The function #raw("stdev"); divides by $n - 1$, as it should for a small number of values\.]

#v(20pt, weak: true)

#pm-heading(2)[Sources of error]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[The scatter of the four values has two main causes:]

#v(6pt, weak: true)

#pm-item("1.", ("1.", "2."), 13.2pt)[#text(weight: "bold")[The stopwatch\.]; An error of 0\.2 s in 40\.2 s changes $g$ by 1%\. For the shortest pendulum it is 1\.6%\.]

#v(2pt, weak: true)

#pm-item("2.", ("1.", "2."), 13.2pt)[#text(weight: "bold")[The length\.]; An error of 2 mm changes $g$ by 0\.5% at 0\.4 m, and by 0\.2% at 1 m\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[The angle plays no role here, as shown in #pm-ref("heading", <pm-sec-angle>);]

#v(22pt, weak: true)

#pm-heading(1)[Conclusions]
#metadata([Conclusions])<pm-chapter>

#v(6pt, weak: true)

#pm-p("body", after-kept: true)[A pendulum turns a short time that is hard to measure into a long time that is easy to measure\. With a string, a weight and a stopwatch we found]

#v(12pt, weak: true)

#pm-equation($ g = 9.81 plus.minus 0.02 thin "m/s"^2
$, numbered: false)

#v(6pt, weak: true)

#pm-p("body")[A falling body timed by hand cannot come close to this #cite(label("galilei1914"));#cite(label("taylor1997"));\. The same method, #text(style: "italic")[#text(weight: "bold")[repeat and divide];];, works for every regular motion: a wheel, a dripping tap or a heartbeat\.]

#v(22pt, weak: true)

#pm-heading(1, numbered: false)[Acknowledgements]
#metadata([Acknowledgements])<pm-chapter>

#v(6pt, weak: true)

#pm-p("body", after-kept: true)[The author thanks the imaginary pupils of the sample workshop, who counted to twenty more often than anyone should\.]

#v(22pt, weak: true)

#pm-bibliography(bibliography("bibliography.bib", title: none, style: "ieee"))
