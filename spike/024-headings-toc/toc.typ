// Spike 024: the Typst behaviours backlog 024 relies on and no earlier spike
// verified.
//
// 1. gaps: a show rule on outline.entry may return `v(gap, weak: true)` and a
//    block; the gap between two entries is then exactly that v, also next to
//    a v outside of the outline.
// 2. glue: word joiners keep the last word, the leader (a box of 1fr) and the
//    page number on one line, for every title width; the page number ends at
//    the right edge. The joiners are hidden, so that they are not in the text
//    of the PDF (run.sh counts them).
// 3. align: with align center and right, a number in a box of fixed width stays
//    at the left of its box if the alignment is reset inside.
//
// Input: rule=on|off (off = control: no glue, no reset inside the box).
#let on = sys.inputs.at("rule", default: "on") == "on"

#set page(width: 200pt, height: auto, margin: 20pt) // body width 160pt
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 8pt, bottom-edge: -2pt, hyphenate: false)
#set par(spacing: 0pt, leading: 2pt)
#set block(spacing: 0pt)
#show heading: set block(spacing: 0pt)

#let at(label) = query(label).map(m => (m.value, m.location().position()))
#let out(name, value) = [#metadata((name, value))<result>]
#let wj = if on { hide(sym.wj) } else { "" }
#let gaps = (3pt, 7pt, 11pt)

// ---- gaps ----
#block[#metadata("before")<gap>x]
#v(5pt, weak: true)
#{
  show outline.entry: it => {
    v(gaps.at(it.level - 1), weak: true)
    block(width: 100%)[#metadata("entry")<gap>#it.body()]
  }
  outline(title: none, indent: 0pt)
}
#v(9pt, weak: true)
#block[#metadata("after")<gap>x]
#pagebreak()
= a
== b
=== c
= d

// ---- glue ----
#pagebreak()
#let entry(i, title) = par(hanging-indent: 20pt)[#box(width: 20pt)[1.]#title#metadata(i)<end>#wj#box(width: 3pt)#wj#box(width: 1fr, repeat(gap: 1pt)[.])#wj#box(width: 3pt)#wj#[12]#metadata(i)<page>]
#let widths = range(0, 280)
#for i in widths { block(entry(i, [word word #box(width: i * 0.5pt, height: 1pt) last])) }

// ---- align ----
#pagebreak()
#for a in (center, right) {
  set align(a)
  // The marks are in boxes, because a bare one is moved to the line start.
  let mark(id) = box[#metadata(id)<num>]
  let number = [#mark("num")1.]
  block(width: 100%, par(hanging-indent: 0pt)[#mark("box")#box(width: 60pt, if on { set align(left); number } else { number })title])
}

#context {
  let g = at(<gap>).map(((_, p)) => p.y)
  // A line is 10pt high.
  out("gaps before, between and after the entries", repr(g.slice(1).zip(g).map(((b, a)) => b - a - 10pt)))
  let ends = at(<end>)
  let pages = at(<page>)
  out("glue: titles whose page number is on another line than the last word", widths.filter(i => ends.at(i).at(1).y != pages.at(i).at(1).y).len())
  out("glue: page numbers not at the right edge", pages.filter(((_, p)) => calc.abs(p.x.pt() - 180) > 0.01).len())
  let nums = at(<num>).map(((_, p)) => p.x)
  out("align: distance of the number from the left of its box, center and right", repr((nums.at(1) - nums.at(0), nums.at(3) - nums.at(2))))
}
