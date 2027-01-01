#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-titlepage()[

#pm-box("doctitle")[

#pm-p("doctitle")[How Tall Is That Tree?]
]

#v(28pt, weak: true)

#pm-p("titlepage")[Anna Example]

#v(12pt, weak: true)

#pm-p("titlepage")[20 May 2026]
]

#pagebreak()

#pm-heading(1, numbered: false)[The question]
#metadata([The question])<pm-chapter>

#v(16pt, weak: true)

#pm-p("body", after-kept: true)[How can we measure a tree from the ground?]

#v(12pt, weak: true)

#pm-item("•", ("•",), 0pt)[We cannot reach the top]

#v(12pt, weak: true)

#pm-item("•", ("•",), 0pt)[We have only]

#v(12pt, weak: true)

#pm-item("–", ("–",), 22.4pt)[a tape measure]

#v(12pt, weak: true)

#pm-item("–", ("–",), 22.4pt)[a phone that shows angles]

#pagebreak()

#pm-heading(2, numbered: false)[The idea]

#v(22pt, weak: true)

#pm-figure("figure", image("../figures/tree.svg"), width: 65%, label: <pm-fig-tree>, base: 22.4pt, caption: [The line of sight and the level line from the eye])

#pagebreak()

#pm-heading(2, numbered: false)[The formula]

#v(16pt, weak: true)

#pm-p("body", base: 22.4pt, after-kept: true)[The distance $d$, the angle $alpha$ in #pm-ref("figure", <pm-fig-tree>); and the height of the eye $e$ give the height $h$:]

#v(18pt, weak: true)

#pm-equation($ h = d tan alpha + e
$, label: <pm-eq-height>, base: 22.4pt)

#v(12pt, weak: true)

#pm-p("body", base: 22.4pt)[The tree must stand upright on level ground\.]

#pagebreak()

#pm-heading(2, numbered: false)[Three readings]

#v(16pt, weak: true)

#pm-p("body", base: 22.4pt, after-kept: true)[The eye is 1\.6 m above the ground\.]

#v(18pt, weak: true)

#pm-table(("right", "right", "right"),
  ([Distance, m], [Angle], [Height, m]),
  (
    ([15], [48\.1°], [18\.3]),
    ([20], [39\.5°], [18\.1]),
    ([25], [33\.7°], [18\.3]),
  ), label: <pm-tbl-readings>, base: 22.4pt, caption: [Results of equation #pm-ref("equation", <pm-eq-height>);])

#pagebreak()

#pm-heading(2, numbered: false)[The calculation]

#v(22pt, weak: true)

#pm-code("from math import radians, tan\u{a}from statistics import mean\u{a}\u{a}readings = [(15, 48.1), (20, 39.5), (25, 33.7)]\u{a}heights = [d * tan(radians(a)) + 1.6\u{a}           for d, a in readings]\u{a}print(f\"{mean(heights):.1f} m\")", lang: "python", base: 22.4pt)

#v(12pt, weak: true)

#pm-p("body", base: 22.4pt)[The program prints #raw("18.2 m");\.]

#pagebreak()

#pm-heading(1, numbered: false)[The result]
#metadata([The result])<pm-chapter>

#v(16pt, weak: true)

#pm-p("body", after-kept: true)[#text(weight: "bold")[The tree is about 18 m tall\.];]

#v(12pt, weak: true)

#pm-item("1.", ("1.", "2.", "3."), 0pt)[Measure from two or more distances]

#v(12pt, weak: true)

#pm-item("2.", ("1.", "2.", "3."), 0pt, noted: true)[Stand about as far away as the tree is tall#pm-note(1)[Near 45° an error of 1° in the angle changes the height by about 0\.6 m\.];]

#v(12pt, weak: true)

#pm-item("3.", ("1.", "2.", "3."), 0pt)[Add the height of your eye]
