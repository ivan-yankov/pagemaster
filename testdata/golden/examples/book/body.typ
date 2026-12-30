#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-titlepage()[

#pm-box("doctitle")[

#pm-p("doctitle")[Repeated Measurements]
]

#v(24pt, weak: true)

#pm-box("docsubtitle")[

#pm-p("docsubtitle")[A short guide to better readings]
]

#v(42pt, weak: true)

#pm-figure("figure", image("../figures/targets.svg"), width: 45%, numbered: false)

#v(12pt, weak: true)

#pm-p("titlepage")[Boris Example]
]

#pagebreak()

#pm-pages("I", 1)

#pm-heading(1, numbered: false)[Preface]
#metadata([Preface])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[This book is for people who measure things: in a school laboratory, in a workshop or at home\. It answers one question\. #text(style: "italic")[You have measured the same length four times and you have four different results\. What do you write down?];]

#v(6pt, weak: true)

#pm-p("body")[The book is short on purpose\. It has one example, a small metal plate, and follows it from the first reading to the final result\. You need a caliper, a pencil and the mathematics of the first years of secondary school\.]

#v(6pt, weak: true)

#pm-p("body")[Read the chapters in order the first time\. Later, use the worksheet and the index at the end\.]

#v(6pt, weak: true)

#pm-p("body")[All readings in the book are sample data\. They were chosen so that you can check every calculation by hand\.]

#v(6pt, weak: true)

#pm-p("body")[Boris Example#linebreak();Sampleton, spring 2026]

#pagebreak()

#pm-toc()

#pagebreak()

#pm-lof(([Random error (left) and systematic error (right)], [The four readings: the dashed line is the mean, the band is one standard deviation wide on each side, and the grid lines are 0\.1 mm apart]))

#v(30pt, weak: true)

#pm-lot(([Four readings of the width of the plate], [Deviations from the mean and their squares], [Symbols]))

#pagebreak()

#pm-pages("1", 1)

#pm-heading(1, label: <pm-sec-intro>)[Introduction]
#metadata([Introduction])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[Every measurement has an error, so one value is not enough\. This book repeats a measurement and works with the mean#pm-idx(1); of the results\. The next chapter describes the method\. How to write down the result is the subject of #pm-ref("heading", <pm-sec-results>);]

#v(6pt, weak: true)

#pm-p("body", noted: true)[The book by Taylor #cite(label("taylor1997")); is a good introduction to the subject\.#pm-note(1)[Readers who want more statistics, and programs to go with it, can continue with Bevington and Robinson #cite(label("bevington2003"));\.]; The official rules are in the guide of the metrology organisations #cite(label("gum2008"));\.]

#v(20pt, weak: true)

#pm-heading(2)[Error and mistake]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[In everyday language an error is something that we do wrong\. In a measurement the word has another meaning: the error#pm-idx(2); is the difference between the reading and the true value\. It is always there, even when nobody has done anything wrong\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[A mistake#pm-idx(3); is different\. A wrong unit, a skipped line or a 1 that looks like a 7 are mistakes, and no formula can repair them\. The only cure is care:]

#v(12pt, weak: true)

#pm-quote(base: 13.2pt)[

#pm-p("quote")[A reading that is not written down is a rumour\.]

#v(6pt, weak: true)

#pm-quote()[

#pm-p("quote")[And a reading that is written down later is a rumour with a number\.]
]

#v(6pt, weak: true)

#pm-p("quote")[Two rules on the wall of the sample workshop]
]

#v(20pt, weak: true)

#pm-heading(2, label: <pm-sec-kinds>)[Two kinds of error]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[#pm-ref("figure", <pm-fig-targets>); compares two series of shots at a target\. On the left the hits are scattered around the centre\. On the right they are close together, but beside the centre\.]

#v(18pt, weak: true)

#pm-figure("figure", image("../figures/targets.svg"), width: 75%, label: <pm-fig-targets>, base: 13.2pt, caption: [Random error (left) and systematic error (right)])

#v(12pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[A #text(style: "italic")[random error#pm-idx(4);]; changes from reading to reading\. Some readings are too large, others too small, and the mean is better than a single reading\.]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[A #text(style: "italic")[systematic error#pm-idx(5);]; is the same in every reading\. A caliper that shows 0\.1 mm when it is closed makes every length 0\.1 mm too large\. Repeating does not help; checking the zero point#pm-idx(6); does\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[This book is about random errors\. It assumes that you have already looked for the systematic ones\.]

#v(20pt, weak: true)

#pm-heading(2)[What you need]

#v(6pt, weak: true)

#pm-item("1.", ("1.", "2.", "3."), 13.2pt, after-kept: true)[An instrument that you can set to zero\.]

#v(2pt, weak: true)

#pm-item("2.", ("1.", "2.", "3."), 13.2pt)[Paper, or the worksheet from #pm-ref("appendix", <pm-app-worksheet>);\.]

#v(2pt, weak: true)

#pm-item("3.", ("1.", "2.", "3."), 13.2pt)[Time for at least four readings\.]

#pagebreak()

#pm-heading(1, label: <pm-sec-methods>)[Methods]
#metadata([Methods])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[This chapter measures the width of a small metal plate and calculates two numbers: the mean, which is the best value, and the standard deviation, which says how much the readings scatter\.]

#v(20pt, weak: true)

#pm-heading(2, label: <pm-sec-measurement>)[Measurement]

#v(18pt, weak: true)

#pm-heading(3)[Preparation]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt, after-kept: true)[We use a caliper#pm-idx(7);, as in #pm-ref("scheme", <pm-sch-caliper>);\. The fixed jaw is part of the scale, and the plate stands between the two jaws\.]

#v(18pt, weak: true)

#pm-figure("scheme", image("../figures/caliper.svg"), width: 226.771654pt, label: <pm-sch-caliper>, base: 26.4pt, caption: [A caliper: the fixed jaw on the left, the sliding jaw on the right, and the plate between them])

#v(12pt, weak: true)

#pm-p("body", base: 26.4pt)[Prepare the measurement in this order:]

#v(6pt, weak: true)

#pm-item("1.", ("1.", "2."), 26.4pt)[Check the instrument:]

#v(2pt, weak: true)

#pm-item("a)", ("a)", "b)", "c)"), 39.6pt)[clean the jaws;]

#v(2pt, weak: true)

#pm-item("b)", ("a)", "b)", "c)"), 39.6pt)[close them and read the zero point#pm-idx(8);;]

#v(2pt, weak: true)

#pm-item("c)", ("a)", "b)", "c)"), 39.6pt)[if the reading is not zero:]

#v(2pt, weak: true)

#pm-item("i)", ("i)", "ii)"), 52.8pt)[clean the jaws again;]

#v(2pt, weak: true)

#pm-item("ii)", ("i)", "ii)"), 52.8pt)[write down the difference and subtract it from every reading\.]

#v(2pt, weak: true)

#pm-item("2.", ("1.", "2."), 26.4pt)[Write down the temperature\.]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt)[The temperature must not change during the measurement, because metal becomes longer when it is warm\. Then take the readings:]

#v(6pt, weak: true)

#pm-item("3.", ("3.", "4.", "5."), 26.4pt)[Open the caliper, place the plate and close the jaws gently\.]

#v(2pt, weak: true)

#pm-item("4.", ("3.", "4.", "5."), 26.4pt)[Write down the reading\.]

#v(2pt, weak: true)

#pm-item("5.", ("3.", "4.", "5."), 26.4pt)[Remove the plate, turn it and start again, until you have $n$ readings\.]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt)[#underline[Always open the caliper between two readings\.]; Otherwise you read the same position twice, and the second reading tells you nothing new\.]

#v(18pt, weak: true)

#pm-heading(3)[Readings]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt, after-kept: true)[#pm-ref("table", <pm-tbl-results>); has the readings of the width\. #pm-ref("figure", <pm-fig-readings>); shows them together with their mean\.]

#v(18pt, weak: true)

#pm-table(("center", "right"),
  ([Reading], [Width, mm]),
  (
    ([1], [20\.1]),
    ([2], [19\.8]),
    ([3], [20\.0]),
    ([4], [20\.1]),
  ), label: <pm-tbl-results>, base: 26.4pt, caption: [Four readings of the width of the plate])

#v(24pt, weak: true)

#pm-figure("figure", image("../figures/readings.svg"), width: 70%, label: <pm-fig-readings>, base: 26.4pt, caption: [The four readings: the dashed line is the mean, the band is one standard deviation wide on each side, and the grid lines are 0\.1 mm apart])

#v(26pt, weak: true)

#pm-heading(2)[Calculation]

#v(18pt, weak: true)

#pm-heading(3)[Mean]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt, after-kept: true)[The mean of the readings $x_1, x_2, ..., x_n$ is]

#v(12pt, weak: true)

#pm-equation($ macron(x) = 1/n sum_(i=1)^n x_i
$, label: <pm-eq-mean>, base: 26.4pt)

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt)[With the values from #pm-ref("table", <pm-tbl-results>);, equation #pm-ref("equation", <pm-eq-mean>); gives $macron(x) = 20.0 thin "mm"$\.]

#v(18pt, weak: true)

#pm-heading(3)[Standard deviation]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt, after-kept: true)[A deviation#pm-idx(9); is the difference between a reading and the mean\. The standard deviation#pm-idx(10); is a typical size of the deviations:]

#v(12pt, weak: true)

#pm-equation($ s = sqrt(1/(n - 1) sum_(i=1)^n (x_i - macron(x))^2)
$, label: <pm-eq-deviation>, base: 26.4pt)

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt)[The sum of the squares is $0.06 thin "mm"^2$; the single steps are in #pm-ref("appendix", <pm-app-deviations>);\. So we have]

#v(12pt, weak: true)

#pm-equation($ s = sqrt((0.06 thin "mm"^2) / 3) = 0.14 thin "mm"
$, numbered: false, base: 26.4pt)

#v(18pt, weak: true)

#pm-heading(3)[Error of the mean]

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt, after-kept: true)[The mean is more reliable than one reading, and it improves with the number of readings\. Its standard error#pm-idx(11); is]

#v(12pt, weak: true)

#pm-equation($ s_macron(x) = s / sqrt(n)
$, label: <pm-eq-standard-error>, base: 26.4pt)

#v(6pt, weak: true)

#pm-p("body", base: 26.4pt)[Here it is $(0.14 \/ 2) thin "mm" = 0.07 thin "mm"$\. The root in equation #pm-ref("equation", <pm-eq-standard-error>); is the bad news of the subject: for half the error you need #text(style: "italic")[four times]; as many readings\.]

#pagebreak()

#pm-heading(1, label: <pm-sec-results>)[Results]
#metadata([Results])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[A result has three parts: a value, its uncertainty#pm-idx(12); and a unit\. If one of them is missing, the reader has to guess\.]

#v(20pt, weak: true)

#pm-heading(2, label: <pm-sec-writing>)[Writing a result]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[For the plate we write]

#v(12pt, weak: true)

#pm-equation($ b = (20.00 plus.minus 0.07) thin "mm"
$, label: <pm-eq-width>, base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[The form follows a few simple rules:]

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[Round the uncertainty to one digit, or to two when the first one is 1\.]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[Round the value to the same decimal place\. #raw("20.00 ± 0.07"); is right; #raw("20 ± 0.07"); and #raw("20.0000 ± 0.07"); are not\.]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[Say what the uncertainty means\. In this book it is one standard error#pm-idx(13);\.]

#v(20pt, weak: true)

#pm-heading(2)[Combining results]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[A plate has a width $b$ and a height $h$, and often we need its area $A = b h$\. Each length has its own uncertainty, $Delta b$ and $Delta h$\. For a product the relative uncertainties are added as squares:]

#v(12pt, weak: true)

#pm-equation($ (Delta A) / A = sqrt(((Delta b) / b)^2 + ((Delta h) / h)^2)
$, label: <pm-eq-product>, base: 13.2pt)

#v(16pt, weak: true)

#pm-box("example", base: 13.2pt)[

#pm-p("example")[#text(weight: "bold")[Example\.]; The width is $20.00 plus.minus 0.07 thin "mm"$ and the height is $35.0 plus.minus 0.1 thin "mm"$\. The area is $700 thin "mm"^2$\. Equation #pm-ref("equation", <pm-eq-product>); gives]

#v(18pt, weak: true)

#pm-equation($ (Delta A) / A = sqrt(0.0035^2 + 0.0029^2) = 0.0045
$, numbered: false)

#v(16pt, weak: true)

#pm-p("example")[so $Delta A = 0.0045 dot 700 thin "mm"^2 = 3 thin "mm"^2$, and the result is $A = 700 plus.minus 3 thin "mm"^2$\.]
]

#v(12pt, weak: true)

#pm-p("body", base: 13.2pt)[For a sum or a difference, the same rule holds for the absolute uncertainty#pm-idx(14);: add the squares and take the root\.]

#v(20pt, weak: true)

#pm-heading(2)[Checking with a program]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[A spreadsheet or a short program saves work when there are many readings\. This one repeats the calculation of #pm-ref("heading", <pm-sec-methods>);]

#v(12pt, weak: true)

#pm-code("from math import sqrt\u{a}from statistics import mean, stdev\u{a}\u{a}readings = [20.1, 19.8, 20.0, 20.1]  # mm\u{a}\u{a}error = stdev(readings) / sqrt(len(readings))\u{a}print(f\"b = {mean(readings):.2f} +/- {error:.2f} mm\")", lang: "python", base: 13.2pt)

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[It prints one line:]

#v(12pt, weak: true)

#pm-code("b = 20.00 +/- 0.07 mm", base: 13.2pt)

#v(20pt, weak: true)

#pm-heading(2, numbered: false)[When a reading looks wrong]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[Sooner or later one reading will be far away from the others\. Such an outlier#pm-idx(15); is tempting to delete\. Resist, and go through this list:]

#v(6pt, weak: true)

#pm-item("1.", ("1.", "2.", "3."), 13.2pt)[Look for a mistake: a wrong unit, a wrong line, two digits exchanged\.]

#v(2pt, weak: true)

#pm-item("2.", ("1.", "2.", "3."), 13.2pt)[If you find one, correct it and write down why\.]

#v(2pt, weak: true)

#pm-item("3.", ("1.", "2.", "3."), 13.2pt)[If you find none, take more readings, keep them all, and mark the strange one with a star (\*)\.]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[A result with an honest, large uncertainty is worth more than a beautiful one that nobody can repeat\.]

#pm-appendix-start()

#pagebreak()

#pm-heading(1, label: <pm-app-deviations>)[Deviations]
#metadata([Deviations])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[#pm-ref("table", <pm-tbl-deviations>); has the steps between the readings in #pm-ref("table", <pm-tbl-results>); and the standard deviation\. The mean is 20\.0 mm\.]

#v(18pt, weak: true)

#pm-table(("center", "right", "right", "right"),
  ([Reading], [Width, mm], [Deviation, mm], [Square, $"mm"^2$]),
  (
    ([1], [20\.1], [0\.1], [0\.01]),
    ([2], [19\.8], [−0\.2], [0\.04]),
    ([3], [20\.0], [0\.0], [0\.00]),
    ([4], [20\.1], [0\.1], [0\.01]),
    ([#text(weight: "bold")[Sum];], [80\.0], [0\.0], [0\.06]),
  ), label: <pm-tbl-deviations>, caption: [Deviations from the mean and their squares])

#v(12pt, weak: true)

#pm-p("body")[The sum of the deviations is always zero\. This is a good check of the calculation by hand:]

#v(12pt, weak: true)

#pm-equation($ sum_(i=1)^n (x_i - macron(x)) = 0
$, label: <pm-eq-check>)

#v(6pt, weak: true)

#pm-p("body")[If equation #pm-ref("equation", <pm-eq-check>); does not hold, there is a mistake in the mean or in one of the differences\.]

#pagebreak()

#set page(..pm-page-layout("landscape"))

#pm-heading(1, label: <pm-app-worksheet>)[Worksheet]
#metadata([Worksheet])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[Copy this page and fill it in with a pencil\. Take the readings from left to right, one row for each object\.]

#v(6pt, weak: true)

#[
#v(6pt)
#grid(
  columns: (auto, 1fr, auto, 1fr, auto, 1fr),
  column-gutter: 6pt,
  align: bottom,
  ..("Date", "Instrument", "Zero point")
    .map(name => (name, line(length: 100%, stroke: 0.5pt)))
    .flatten(),
)
#v(6pt)
]

#v(18pt, weak: true)

#pm-table(("left", "center", "center", "center", "center", "center", "center"),
  ([Object, unit], [Reading 1], [Reading 2], [Reading 3], [Reading 4], [Mean], [Standard error]),
  (
    ([Plate, width, mm], [20\.1], [19\.8], [20\.0], [20\.1], [20\.00], [0\.07]),
    ([ ], [], [], [], [], [], []),
    ([ ], [], [], [], [], [], []),
    ([ ], [], [], [], [], [], []),
    ([ ], [], [], [], [], [], []),
  ), numbered: false, caption: [Worksheet for four readings; the first row is an example])

#v(12pt, weak: true)

#pm-p("body")[With four readings the standard error is half the standard deviation, because $sqrt(4) = 2$\.]

#pagebreak()

#set page(..pm-page-layout("two_columns"))

#pm-heading(1)[Symbols]
#metadata([Symbols])<pm-chapter>

#v(14pt, weak: true)

#pm-p("body", after-kept: true)[The book uses these symbols:]

#v(18pt, weak: true)

#pm-table(("center", "left"),
  ([Symbol], [Meaning]),
  (
    ([$n$], [number of readings]),
    ([$x_i$], [reading number $i$]),
    ([$macron(x)$], [mean]),
    ([$s$], [standard deviation]),
    ([$s_macron(x)$], [standard error]),
    ([$b$, $h$, $A$], [width, height and area of the plate]),
    ([$Delta b$], [uncertainty of $b$]),
  ), label: <pm-tbl-symbols>, caption: [Symbols])

#v(12pt, weak: true)

#pm-p("body")[The symbol $plus.minus$ is read "plus or minus"\. In a program it is often written #raw("+/-");\.]

#colbreak()

#pm-index((
  ([absolute uncertainty], (14,)),
  ([caliper], (7,)),
  ([deviation], (9,)),
  ([error], (2,)),
  ([mean], (1,)),
  ([mistake], (3,)),
  ([outlier], (15,)),
  ([random error], (4,)),
  ([standard deviation], (10,)),
  ([standard error], (11, 13)),
  ([systematic error], (5,)),
  ([uncertainty], (12,)),
  ([zero point], (6, 8)),
))

#pagebreak()

#set page(..pm-page-layout("default"))

#pm-bibliography(bibliography("bibliography.bib", title: none, style: "iso-690-numeric"))
