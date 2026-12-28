#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-toc()

#v(24pt, weak: true)

#pm-lof(([delta],))

#v(24pt, weak: true)

#pm-heading(1, reserve: 8pt)[Alfa#pm-note(1)[1]; #raw("code");]
#metadata([Alfa #"code";])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", noted: true, after-kept: true)[bravo#pm-note(2)[#text(style: "italic")[2]; #raw("c");]; #raw("a\"b\\c"); #text(style: "italic")[it #raw("x");];]

#v(6pt, weak: true)

#pm-item("●", ("●",), 0pt, noted: true)[charlie#pm-note(3)[3];]

#v(18pt, weak: true)

#pm-figure("figure", image("../a.png"), whole: true, caption: [delta#pm-note(4)[4];])

#v(12pt, weak: true)

#pm-item("●", ("●",), 0pt)[]

#v(12pt, weak: true)

#pm-code("if x:\u{a}    return \"y\"\u{a}\u{a}z", lang: "python", base: 0pt, markers: ("●",))

#v(20pt, weak: true)

#pm-heading(2, reserve: 6pt)[Echo#pm-note(5)[5];]

#v(12pt, weak: true)

#pm-code("#x", base: 13.2pt)

#v(6pt, weak: true)

#columns(2)[

#pm-p("body", base: 13.2pt, noted: true, after-kept: true)[foxtrot#pm-note(6)[6];]

#v(12pt, weak: true)

#pm-code("plain", base: 13.2pt)
]

#pagebreak()

#pm-titlepage()[

#pm-p("titlepage", noted: true)[golf#pm-note(7)[7];]
]

#pagebreak()

#pm-table((auto,),
  ([h#pm-note(8)[8];],),
  (
    ([#raw("t");],),
  ), base: 13.2pt, caption: [hotel#pm-note(9)[9];])
