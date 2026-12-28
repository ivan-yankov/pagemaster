#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-toc()

#v(24pt, weak: true)

#pm-heading(1)[Alfa $x^2 + alpha$ end]
#metadata([Alfa $x^2 + alpha$ end])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", after-kept: true)[Bravo $x$ mid, 2$y$ and $n$th ($a$, $b$)\.]

#v(6pt, weak: true)

#pm-p("body")[Charlie #text(style: "italic")[it $c$ #text(weight: "bold")[both $d$];]; #underline[under $e$ line]; end\.]

#v(6pt, weak: true)

#pm-item("●", ("●",), 0pt)[Delta $f$ one]

#v(2pt, weak: true)

#pm-item("●", ("●",), 0pt)[Echo $g // note
$ two]

#v(18pt, weak: true)

#pm-figure("figure", image("../fig.png"), caption: [Foxtrot $h$ cap])

#v(24pt, weak: true)

#pm-table((auto, auto),
  ([Golf $i$ head], [Hotel]),
  (
    ([India $j$ cell], [$k$]),
  ), caption: [Juliet $l$ cap])

#v(12pt, weak: true)

#pm-p("body", noted: true)[Kilo $p +
q$ over lines, $/**/ r$ after a no\-break space\.#pm-note(1)[Lima $s$ note];]
