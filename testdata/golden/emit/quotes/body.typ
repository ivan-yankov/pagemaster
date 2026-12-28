#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-p("body")[Alfa]

#v(12pt, weak: true)

#pm-quote()[

#pm-p("quote")[Bravo #text(style: "italic")[b]; \#x $a^2$]

#v(6pt, weak: true)

#pm-p("quote")[Charlie]

#v(20pt, weak: true)

#pm-heading(2)[Delta]

#v(12pt, weak: true)

#pm-p("quote", base: 13.2pt, after-kept: true)[Echo]

#v(6pt, weak: true)

#pm-item("1)", ("1)", "2)"), 13.2pt)[foxtrot]

#v(2pt, weak: true)

#pm-item("2)", ("1)", "2)"), 13.2pt)[golf]

#v(2pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[hotel]

#v(12pt, weak: true)

#pm-equation($ x
$, base: 13.2pt)

#v(18pt, weak: true)

#pm-figure("figure", image("../a.png"), base: 13.2pt, caption: [India])

#v(24pt, weak: true)

#pm-table((auto,),
  ([Juliett],),
  (
    ([kilo],),
  ), base: 13.2pt)

#v(18pt, weak: true)

#pm-quote(base: 13.2pt)[

#pm-p("quote")[Lima]
]

#v(12pt, weak: true)

#pm-code("mike", base: 13.2pt)

#v(12pt, weak: true)

#pm-p("quote", base: 13.2pt, noted: true)[November#pm-note(1)[Papa];]
]

#v(6pt, weak: true)

#pm-p("body")[Oscar]

#v(6pt, weak: true)

#pm-item("●", ("●",), 0pt)[]

#v(12pt, weak: true)

#pm-quote(base: 0pt, markers: ("●",))[

#pm-p("quote")[Quebec]
]
