#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-ref, pm-toc, pm-appendix-start

#pm-p("body")[See #pm-ref("equation", <pm-eq-one>);, #pm-ref("equation", <pm-eq-four>);, #pm-ref("equation", <pm-eq-seven>); and #pm-ref("equation", <pm-eq-nine>);\.]

#v(12pt, weak: true)

#pm-equation($ "zero"
$)

#v(24pt, weak: true)

#pm-heading(1)[Alfa]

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

#v(14pt, weak: true)

#pm-equation($ "six"
$)

#v(24pt, weak: true)

#pm-heading(1)[Delta]

#v(14pt, weak: true)

#pm-equation($ "seven"
$, label: <pm-eq-seven>)

#pm-appendix-start()

#v(24pt, weak: true)

#pm-heading(1)[Echo]

#v(14pt, weak: true)

#pm-equation($ "eight"
$)

#v(6pt, weak: true)

#pm-equation($ "nine"
$, label: <pm-eq-nine>)
