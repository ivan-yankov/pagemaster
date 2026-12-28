#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-p("body")[See #pm-ref("figure", <pm-fig-a>);#pm-ref("scheme", <pm-sch-b>);, #text(style: "italic")[#pm-ref("table", <pm-tbl-c>);]; and #pm-ref("appendix", <pm-app-d>);(x)\.]

#v(18pt, weak: true)

#pm-figure("figure", image("../chapters/img/a b.png"), width: 72pt, label: <pm-fig-a>, caption: [A #text(style: "italic")[b]; \#c #pm-ref("equation", <pm-eq-e>);])

#v(6pt, weak: true)

#pm-figure("scheme", image("../b.png"), width: 0.5%, label: <pm-sch-b>)

#v(6pt, weak: true)

#pm-figure("figure", image("../../c.png"), numbered: false)

#v(24pt, weak: true)

#pm-table((auto, "left", "center", "right"),
  ([h], [#text(style: "italic")[i];], [j], [k]),
  (
    ([\$1], [\[x\]], [], [\=]),
  ), label: <pm-tbl-c>, caption: [T])

#v(26pt, weak: true)

#pm-heading(2)[s]

#v(12pt, weak: true)

#pm-equation($ x // y
$, label: <pm-eq-e>, base: 13.2pt)

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[]

#v(12pt, weak: true)

#pm-equation($ z
$, numbered: false, base: 13.2pt, markers: ("●",))

#v(18pt, weak: true)

#pm-figure("figure", image("../chapters/a.png"), base: 13.2pt)

#v(12pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[]

#v(18pt, weak: true)

#pm-table((auto,),
  ([h],),
  (), base: 13.2pt, markers: ("●",))

#pm-appendix-start()

#v(30pt, weak: true)

#pm-heading(1, label: <pm-app-d>)[Data]
#metadata([Data])<pm-chapter>
