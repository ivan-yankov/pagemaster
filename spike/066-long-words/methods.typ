// Question 3 and 4: other methods, against pm-fit of lib/break.typ. The width is known here: 300pt.
//  always: a break after every character of a long word, without a look at the width
//  show:   a show rule for long words that measures each match
//  layout: the paragraph in layout(), which gives the width
#import "lib/break.typ": pm-fit, pm-break
#set page(width: 340pt, height: 200pt, margin: 20pt)
#set text(font: "Noto Serif", size: 11pt, hyphenate: false, top-edge: 1em, bottom-edge: 0em)
#set par(leading: 0pt)
#let cut(s) = s.clusters().join(pm-break)
#let long = regex("\S{12,}")
#let methods = (
  plain: b => par(b),
  always: b => par({ show long: it => cut(it.text); b }),
  "show": b => par({ show long: it => context if measure(it).width > 300pt { cut(it.text) } else { it }; b }),
  layout: b => layout(size => par(pm-fit(size.width, b))),
  "pm-fit": b => par(context pm-fit(300pt, b)),
)
#let fits = [Some text before a word that fits on the next line: measurementresultsoftheseries and more]
#let wide = [x #("abcdefgh" * 12) y]
#let mixed = [x #("abcdefgh" * 4)#text(weight: "bold", "abcdefgh" * 3)#("abcdefgh" * 4) y]
#let ends(body) = [#body#metadata(none)<end>]
#for (name, draw) in methods [
  #pagebreak(weak: true)
  #metadata(name)<method>
  #draw(fits)

  #draw(wide)

  #draw(mixed)
]
// The place of a note whose marker is in the second line of a paragraph that crosses the end of the page.
#for (name, draw) in methods { for filler in range(100, 160, step: 4) {
  pagebreak()
  counter(footnote).update(0)
  block(height: filler * 1pt, above: 0pt, below: 0pt)
  set text(costs: (widow: 0%, orphan: 0%))
  draw([First line of the paragraph, long enough to be full, and then more #metadata(name)<marker>#footnote[n#metadata(name)<note>] text in the second line, and again more text for the third line of it, and so on.])
} }
#context {
  let pages(l) = query(l).map(it => (it.value, it.location().page()))
  [#metadata(methods.keys().map(name => {
    let all = pages(<marker>).zip(pages(<note>)).filter(((m, n)) => m.first() == name)
    name + ": note on another page than its marker in " + str(all.filter(((m, n)) => m.last() != n.last()).len()) + " of " + str(all.len()) + " places"
  }).join("\n"))<result>]
}
