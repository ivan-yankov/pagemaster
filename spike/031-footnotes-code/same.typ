// Positions of blocks without notes, to compare two versions of the library.
#import sys.inputs.at("lib"): *
#show: pm-setup
#let m(n) = box(width: 0pt, height: 0pt)[#metadata(n)<m>]
#let t(n) = [#m(n)#lorem(37)#m(n + "e")]
#for i in range(40) {
  let k = str(i) + "."
  pm-heading(1)[Head #m(k + "h") #lorem(calc.rem(i, 9) + 1)]
  v(8pt, weak: true)
  pm-p("body")[#t(k + "a") #lorem(i * 3)]
  v(6pt, weak: true)
  pm-p("body", base: 13pt, indent: true)[#t(k + "b")]
  v(6pt, weak: true)
  pm-item([1.], ([1.], [10.]), 13pt)[#t(k + "c")]
  v(2pt, weak: true)
  pm-item([10.], ([1.], [10.]), 13pt)[#t(k + "d")]
  v(6pt, weak: true)
  pm-figure("figure", rect(height: 30pt), caption: [Cap #m(k + "f")])
  v(18pt, weak: true)
}
#context [#metadata(query(<m>).map(it => { let p = it.location().position(); it.value + " " + str(p.page) + " " + str(calc.round(p.x.pt(), digits: 2)) + " " + str(calc.round(p.y.pt(), digits: 2)) }).join("\n"))<result>]
