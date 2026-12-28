#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-p("body")[See #pm-ref("equation", <pm-eq-one>);, #pm-ref("equation", <pm-eq-four>);, #pm-ref("equation", <pm-eq-seven>); and #pm-ref("equation", <pm-eq-nine>);\.]

#v(12pt, weak: true)

#pm-equation($ "zero"
$)

#v(24pt, weak: true)

#pm-heading(1)[Alfa]
#metadata([Alfa])<pm-chapter>

#v(14pt, weak: true)

#pm-equation($ "one"
$, label: <pm-eq-one>)

#v(6pt, weak: true)

#pm-equation($ "two"
$)

#v(6pt, weak: true)

#pm-equation($ "three"
$, numbered: false)

#v(6pt, weak: true)

#pm-equation($ "four"
$, label: <pm-eq-four>)

#v(20pt, weak: true)

#pm-heading(2)[Bravo]

#v(12pt, weak: true)

#pm-equation($ "five"
$, base: 12pt)

#v(24pt, weak: true)

#pm-heading(1, numbered: false)[Charlie]
#metadata([Charlie])<pm-chapter>

#v(14pt, weak: true)

#pm-equation($ "six"
$)

#v(24pt, weak: true)

#pm-heading(1)[Delta]
#metadata([Delta])<pm-chapter>

#v(14pt, weak: true)

#pm-equation($ "seven"
$, label: <pm-eq-seven>)

#pm-appendix-start()

#v(24pt, weak: true)

#pm-heading(1)[Echo]
#metadata([Echo])<pm-chapter>

#v(14pt, weak: true)

#pm-equation($ "eight"
$)

#v(6pt, weak: true)

#pm-equation($ "nine"
$, label: <pm-eq-nine>)
