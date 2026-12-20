// Spike 004, S0.6 (part 2): two-column layout with figures and equations.
//
// Page 400pt x 400pt, margin 20pt -> body width 360pt.
// Two columns, gutter 20pt -> column width 170pt.
// A layout() call inside each element records the width it is given
// (column = 170pt, full width = 360pt). The x of the equation numbers is
// read from the PDF by run.sh (pdftotext -bbox).
//
// Page 1-2: page-level columns (set page(columns: 2)) = whole document.
// Page 3:   columns(2)[...] function = a `.columns n=2` div inside a
//           one-column document.

#import "probe.typ": *

#set page(width: 400pt, height: 400pt, margin: 20pt, columns: 2)
#set columns(gutter: 20pt)
#set text(font: "Libertinus Serif", size: 10pt, lang: "bg")
#set par(justify: true)
#set math.equation(numbering: "(1)")
#set rect(inset: 0pt)  // so a probe inside a rect sees the full rect width

#let width-probe(name) = layout(size => [#metadata((name: name, value: size.width.pt()))<pm-value>])
#let wcheck(name, expect) = check(name, () => {
  let r = query(<pm-value>).filter(v => v.value.name == name)
  (if r.len() == 1 { r.first().value.value } else { "missing" }, expect)
})
#let body = [Текст в колона. Това е обикновен абзац, който запълва колоната, за да се вижда къде е тя. ]

#body #body

// F1: figure in flow (placement none, default scope column).
#figure(
  rect(width: 100%, height: 30pt, fill: luma(220))[#width-probe("F1 figure in flow")],
  caption: [Фигура в колоната],
)
#wcheck("F1 figure in flow", 170.0)

// F2 (scope parent without placement) is an error: see err-figure-parent-noplacement.typ.

// F3: floating figure spanning both columns.
#figure(
  placement: top, scope: "parent",
  rect(width: 100%, height: 30pt, fill: luma(180))[#width-probe("F3 figure placement top, scope parent")],
  caption: [Фигура през двете колони (float)],
)
#wcheck("F3 figure placement top, scope parent", 360.0)

#body

// E1: display equation in flow: spans one column, number at the column edge.
$ a^2 + b^2 = c^2 $ <eq-col>

#body

// E2: display equation spanning both columns: only as a parent-scoped float.
#place(bottom, scope: "parent", float: true)[
  #block(width: 100%)[#width-probe("E2 equation in parent float")
    $ integral_0^1 x^2 dif x = 1/3 $ <eq-wide>]
]
#wcheck("E2 equation in parent float", 360.0)

#body #body #body

#colbreak()
#body
// Reference both equations to see the numbering order.
Препратки: @eq-col, @eq-wide.

#pagebreak()
#set page(columns: 1)

= Div `.columns n=2` (columns function)

#body

#columns(2)[
  #body
  // F4: figure in columns(): column width.
  #figure(
    rect(width: 100%, height: 20pt, fill: luma(220))[#width-probe("F4 figure in columns()")],
    caption: [Фигура в columns()],
  )
  #wcheck("F4 figure in columns()", 170.0)
  // F5: parent-scoped float inside columns(): spans the columns() container.
  #figure(
    placement: top, scope: "parent",
    rect(width: 100%, height: 20pt, fill: luma(180))[#width-probe("F5 figure parent float in columns()")],
    caption: [Плаваща фигура през колоните на columns()],
  )
  #wcheck("F5 figure parent float in columns()", 360.0)
  $ e^(i pi) + 1 = 0 $ <eq-div>
  #body #body
]

#body
