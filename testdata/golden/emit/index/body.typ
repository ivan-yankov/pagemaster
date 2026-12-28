#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-toc()

#v(24pt, weak: true)

#pm-lof(([Fig echo],))

#v(24pt, weak: true)

#pm-lot(([Tab hotel],))

#v(24pt, weak: true)

#pm-index((
  (["q" \#x \[y\] \\], (12,)),
  ([alfa], (1, 9)),
  ([bravo it], (2,)),
  ([charlie], (3,)),
  ([delta], (4,)),
  ([echo], (5,)),
  ([foxtrot], (6,)),
  ([golf], (7,)),
  ([hotel], (8,)),
  ([Матрица], (10,)),
  ([матрица], (11,)),
))

#v(24pt, weak: true)

#pm-heading(1)[One alfa#pm-idx(1);]
#metadata([One alfa])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", after-kept: true)[Text bravo #text(style: "italic")[it];#pm-idx(2);(x) and #text(style: "italic")[charlie#pm-idx(3);];\.]

#v(6pt, weak: true)

#pm-item("●", ("●",), 0pt)[delta#pm-idx(4);]

#v(18pt, weak: true)

#pm-figure("figure", image("../a.png"), caption: [Fig echo#pm-idx(5);])

#v(24pt, weak: true)

#pm-table((auto,),
  ([foxtrot#pm-idx(6);],),
  (
    ([golf#pm-idx(7);],),
  ), caption: [Tab hotel#pm-idx(8);])

#pagebreak()

#pm-titlepage()[

#pm-p("titlepage")[alfa#pm-idx(9);]
]

#pagebreak()

#pm-p("body")[Матрица#pm-idx(10);, матрица#pm-idx(11);, "q" \#x \[y\] \\#pm-idx(12);]
