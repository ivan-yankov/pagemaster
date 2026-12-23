// Spike 023: the two Typst behaviours backlog 023 relies on and no earlier
// spike verified.
//
// 1. keep: block(sticky: true) and block(breakable: false) also work with
//    `v(gap, weak: true)` between the blocks (spike 004 had block spacing).
// 2. carry: a call carried as labelled metadata and drawn by a show rule sees
//    the styles around it and can be measured, and its show rule can use values
//    measured once in a context around the document.
//
// The keep checks sweep a filler in steps of 1pt, so that the page break falls
// at every place around the gap and the blocks. Input: rule=on|off (off = control).
#let on = sys.inputs.at("rule", default: "on") == "on"

#set page(width: 200pt, height: 140pt, margin: 20pt) // body height 100pt
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 8pt, bottom-edge: -2pt)
#set par(spacing: 0pt, leading: 2pt)
#set block(spacing: 0pt)

#let mark(id) = [#metadata(id)<mark>]
#let p(id, lines: 1, sticky: false, breakable: true) = block(
  width: 100%, sticky: sticky and on, breakable: breakable or not on,
  par(for i in range(lines) { if i > 0 { linebreak() }; [x#mark(id + "/" + str(i))] }),
)
#let gap = v(12pt, weak: true)
#let sweep = range(0, 91)
#let case(name, body) = for h in sweep {
  pagebreak(weak: true)
  block(height: h * 1pt)
  let id = name + "/" + str(h)
  body(id)
}

#case("one", id => p(id + "/a", sticky: true) + gap + p(id + "/b"))
#case("lines", id => p(id + "/a", sticky: true) + gap + p(id + "/b", lines: 5))
#case("chain", id => p(id + "/a", sticky: true) + gap + p(id + "/m", sticky: true) + gap + p(id + "/b"))
#case("together", id => p(id + "/z") + gap + p(id + "/a", lines: 4, breakable: false))

// ---- carry ----
#pagebreak()
#let carried(body) = [#metadata(body)<carried>]
#set text(lang: "bg")
#context {
  let width = measure[xxxx].width
  show <carried>: it => block(width: width, fill: luma(200), it.value)
  [#carried[#context [#metadata((text.lang, text.size))<seen>]x] ]
  context [#metadata(measure(carried[x]).width == width)<measured>]
}

#context {
  let pos = (:)
  for m in query(<mark>) { pos.insert(m.value, m.location().position()) }
  let out(name, value) = [#metadata((name, value))<result>]
  for name in ("one", "lines", "chain") {
    let split = sweep.filter(h => pos.at(name + "/" + str(h) + "/a/0").page != pos.at(name + "/" + str(h) + "/b/0").page)
    out(name + ": page breaks between the kept blocks", split.len())
  }
  let split = sweep.filter(h => pos.at("together/" + str(h) + "/a/0").page != pos.at("together/" + str(h) + "/a/3").page)
  out("together: page breaks inside the block", split.len())
  // The gap is dropped at the top of the page a kept block moves to.
  let top = pos.at("one/0/a/0").y
  let moved = sweep.filter(h => pos.at("together/" + str(h) + "/a/0").page != pos.at("together/" + str(h) + "/z/0").page)
  out("together: blocks moved to a new page", moved.len())
  out("together: moved blocks not at its top", moved.filter(h => pos.at("together/" + str(h) + "/a/0").y != top).len())
  out("carry: lang and size seen in the block", repr(query(<seen>).first().value))
  out("carry: measure() draws the block", query(<measured>).first().value)
}
