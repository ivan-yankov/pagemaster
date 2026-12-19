// Spike 003, S0.3: summed gaps as explicit weak vertical space.
//
// --input mode=zero      native block and paragraph spacing set to 0pt
//                        (what pgm.typ will do, INV-STY-6)
// --input mode=zeroshow  zero + show-set rules that also zero the spacing
//                        that built-in elements set for themselves
// --input mode=native    Typst defaults (control)
//
// Test blocks are fixed-height (10pt), non-breakable, so a gap is
//   gap = top(B) - top(A) - height(A).
#import "pm-probe.typ": *

#let mode = sys.inputs.at("mode", default: "zero")
#set page(width: 100mm, height: 150mm, margin: 10mm)
#set text(font: "Libertinus Serif", size: 11pt, lang: "en")
#show: body => if mode == "native" { body } else {
  set block(spacing: 0pt)
  set par(spacing: 0pt)
  body
}
#show: body => if mode != "zeroshow" { body } else {
  show heading: set block(spacing: 0pt)
  show list: set block(spacing: 0pt)
  show enum: set block(spacing: 0pt)
  show math.equation: set block(spacing: 0pt)
  show raw: set block(spacing: 0pt)
  show quote: set block(spacing: 0pt)
  show figure: set block(spacing: 0pt)
  show table: set block(spacing: 0pt)
  body
}

#let H = 10pt
// native block spacing 1.2em at 11pt, added to strong v in native mode
#let ns = if mode == "native" { 1.2 * 11pt } else { 0pt }
#let top = 10mm
#let usable = 150mm - 20mm
#let blk(id, h: H) = block(width: 100%, height: h, breakable: false, fill: luma(225))[#mark(id)]
// gap between fixed-height block a (height h) and block b
#let gap(a, b, h: H) = pos(b).y - pos(a).y - h

// ---- first block of the document: a leading weak v is dropped ----------
#v(22pt, weak: true)
#blk("doc-first")
#check("S0.3/doc-start: leading weak v dropped (y = top margin)", () => (pos("doc-first").y, top))

// ---- page 1: sums and adjacent v's ------------------------------------
#blk("a1")
#v(22pt, weak: true)
#blk("b1")
#check("S0.3/sum: one weak v(22pt) = 4pt + 18pt", () => (gap("a1", "b1"), 22pt))

#blk("a2")
#v(4pt, weak: true)
#blk("b2")
#check("S0.3/small: one weak v(4pt)", () => (gap("a2", "b2"), 4pt,
  "in native mode this shows whether weak v replaces the larger block spacing"))

#blk("a3")
#blk("b3")
#check("S0.3/none: no v between blocks", () => (gap("a3", "b3"),
  if mode == "native" { 1.2 * 11pt } else { 0pt }))

#blk("a9")
#v(0pt, weak: true)
#blk("b9")
#check("S0.3/zero-weak: v(0pt,weak) between blocks", () => (gap("a9", "b9"), 0pt,
  "native mode: does a zero weak v suppress the native spacing?"))

#blk("a4")
#v(4pt, weak: true)
#v(18pt, weak: true)
#blk("b4")
#check("S0.3/two-weak: v(4pt,weak) v(18pt,weak) -> max, not sum", () => (gap("a4", "b4"), 18pt))

#blk("a5")
#v(18pt, weak: true)
#v(4pt, weak: true)
#blk("b5")
#check("S0.3/two-weak-rev: v(18pt,weak) v(4pt,weak) -> max", () => (gap("a5", "b5"), 18pt))

#blk("a6")
#v(4pt)
#v(18pt)
#blk("b6")
#check("S0.3/two-strong: v(4pt) v(18pt) -> sum (+ native spacing once)", () => (gap("a6", "b6"), 22pt + ns))

#pagebreak()

#blk("a7")
#v(22pt)
#blk("b7")
#check("S0.3/strong: one strong v(22pt) (+ native spacing once)", () => (gap("a7", "b7"), 22pt + ns))

#blk("a8")
#v(4pt, weak: true)
#v(18pt)
#blk("b8")
#check("S0.3/weak+strong: v(4pt,weak) v(18pt) -> SUM (weak does not collapse with strong)", () => (gap("a8", "b8"), 22pt))

// ---- page 2: real paragraphs ------------------------------------------
#pagebreak()
#let long = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua."
#let lead = 0.65 * 11pt
#par(words("p1", long))
#v(22pt, weak: true)
#par(words("p2", long))
#par(words("p3", long))
#par(words("p4", long))
#check("S0.3/par-sum: paragraph, weak v(22pt), paragraph", () => {
  let l1 = lines("p1")
  let l2 = lines("p2")
  let pitch = l1.at(1).y - l1.at(0).y          // line height + leading
  let inter = l2.at(0).y - l1.last().y         // line height + gap
  (inter - pitch + lead.pt(), 22.0, "gap = inter-paragraph pitch - line pitch + leading")
})
#check("S0.3/par-none: paragraph, paragraph (no v): gap (leading is NOT added)", () => {
  let l3 = lines("p3")
  let l4 = lines("p4")
  let pitch = l3.at(1).y - l3.at(0).y
  let inter = l4.at(0).y - l3.last().y
  (inter - pitch + lead.pt(), if mode == "native" { 1.2 * 11 } else { 0.0 })
})

// Same without v, but the text edges are the font's ascender/descender
// (instead of the default cap-height/baseline). Record the pitches.
#[
  #set text(top-edge: "ascender", bottom-edge: "descender")
  #par(words("q1", long))
  #par(words("q2", long))
]
#record("S0.3/pitch: line pitch inside a paragraph (default edges)", () => {
  let l = lines("p3"); (l.at(1).y - l.at(0).y) * 1pt })
#record("S0.3/pitch: paragraph to paragraph, no v (default edges)", () =>
  (lines("p4").at(0).y - lines("p3").last().y) * 1pt)
#record("S0.3/pitch: line pitch inside a paragraph (ascender/descender edges)", () => {
  let l = lines("q1"); (l.at(1).y - l.at(0).y) * 1pt })
#record("S0.3/pitch: paragraph to paragraph, no v (ascender/descender edges)", () =>
  (lines("q2").at(0).y - lines("q1").last().y) * 1pt)
#check("S0.3/par-edges: no v, ascender/descender edges: pitch = measured ascender+descender height", () => {
  let h = measure(text(top-edge: "ascender", bottom-edge: "descender")[Hg]).height
  ((lines("q2").at(0).y - lines("q1").last().y) * 1pt, h + ns)
})

// ---- page breaks -------------------------------------------------------
// pb1: 5pt left, the v does not fit
#pagebreak()
#blk("pb1-a", h: usable - 5pt)
#v(22pt, weak: true)
#blk("pb1-b")
#check("S0.3/page-break (5pt left): B on next page", () => (pos("pb1-b").page - pos("pb1-a").page, 1))
#check("S0.3/page-break (5pt left): B at top margin (gap dropped)", () => (pos("pb1-b").y, top))

// pb2: 30pt left, the v fits, the block does not
#pagebreak()
#blk("pb2-a", h: usable - 30pt)
#v(22pt, weak: true)
#blk("pb2-b")
#check("S0.3/page-break (30pt left): B on next page", () => (pos("pb2-b").page - pos("pb2-a").page, 1))
#check("S0.3/page-break (30pt left): B at top margin (gap dropped)", () => (pos("pb2-b").y, top))

// pb3: 40pt left, both fit (control)
#pagebreak()
#blk("pb3-a", h: usable - 40pt)
#v(22pt, weak: true)
#blk("pb3-b")
#check("S0.3/page-break control (40pt left): same page", () => (pos("pb3-b").page - pos("pb3-a").page, 0))
#check("S0.3/page-break control (40pt left): gap 22pt", () => (gap("pb3-a", "pb3-b", h: usable - 40pt), 22pt))

// pb4: strong v at a page break (comparison)
#pagebreak()
#blk("pb4-a", h: usable - 5pt)
#v(22pt)
#blk("pb4-b")
#check("S0.3/page-break strong v that does not fit: B at top of next page", () => (pos("pb4-b").y, top))

// pb5: weak v right after an explicit page break
#pagebreak()
#v(22pt, weak: true)
#blk("pb5-b")
#check("S0.3/after pagebreak(): weak v dropped", () => (pos("pb5-b").y, top))

// pb6: paragraph text across a page break
#pagebreak()
#blk("pb6-a", h: usable - 12pt)
#v(22pt, weak: true)
#par(words("pb6", long))
#check("S0.3/page-break before a paragraph: first line at top of next page", () => {
  let l = lines("pb6")
  (l.at(0).y, top.pt(), "page " + str(l.at(0).page) + " vs filler page " + str(pos("pb6-a").page))
})

// pb7: start of a container flow (block)
#pagebreak()
#blk("pb7-out", h: 5pt)
#block(stroke: 0.5pt, inset: 0pt, width: 100%)[
  #v(22pt, weak: true)
  #blk("pb7-in")
]
#check("S0.3/container start: weak v at the start of a block is dropped (only native spacing remains)", () => (gap("pb7-out", "pb7-in", h: 5pt), ns))

// ---- column breaks -----------------------------------------------------
#pagebreak()
#columns(2, gutter: 10pt)[
  #blk("cb1-a", h: usable - 5pt)
  #v(22pt, weak: true)
  #blk("cb1-b")
]
#check("S0.3/column-break (5pt left): B in column 2 (x moved)", () => (pos("cb1-b").x - pos("cb1-a").x, (80mm - 10pt) / 2 + 10pt))
#check("S0.3/column-break (5pt left): B at column top (gap dropped)", () => (pos("cb1-b").y, top))

#pagebreak()
#columns(2, gutter: 10pt)[
  #blk("cb2-a", h: usable - 30pt)
  #v(22pt, weak: true)
  #blk("cb2-b")
]
#check("S0.3/column-break (30pt left): B in column 2", () => (pos("cb2-b").x - pos("cb2-a").x, (80mm - 10pt) / 2 + 10pt))
#check("S0.3/column-break (30pt left): B at column top (gap dropped)", () => (pos("cb2-b").y, top))

#pagebreak()
#columns(2, gutter: 10pt)[
  #blk("cb3-a", h: 20pt)
  #colbreak()
  #v(22pt, weak: true)
  #blk("cb3-b")
]
#check("S0.3/after colbreak(): weak v dropped", () => (pos("cb3-b").y, top))

// page-level columns (set page(columns: 2))
#set page(columns: 2)
#blk("cb4-a", h: usable - 5pt)
#v(22pt, weak: true)
#blk("cb4-b")
#check("S0.3/page columns: B at top of column 2", () => (pos("cb4-b").y, top))
#check("S0.3/page columns: same page", () => (pos("cb4-b").page - pos("cb4-a").page, 0))
#set page(columns: 1)

// ---- native elements: is their own spacing zeroed? ---------------------
// spacing(E) = top(next) - top(prev) - H - height(E)
#pagebreak()
#let tw = 80mm
#let elems = (
  ("heading", heading(level: 1)[Heading]),
  ("list", list[one][two]),
  ("enum", enum[one][two]),
  ("equation", math.equation(block: true, $x = y$)),
  ("raw", raw(block: true, "code")),
  ("quote", quote(block: true)[Quote]),
  ("figure", figure(rect(width: 10pt, height: 10pt))),
  ("table", table(columns: 1)[cell]),
  ("block", block[plain block]),
  ("par", par[A paragraph]),
)
// Expected spacing. zero: block/par spacing zeroed, but heading and quote
// keep the spacing their built-in show-set rules give them.
#let exp-el = (
  zeroshow: (:),
  zero: (heading: 28.05pt, quote: 46.2pt),
  native: (heading: 28.05pt, quote: 46.2pt, list: 26.4pt, enum: 26.4pt,
    equation: 26.4pt, raw: 26.4pt, figure: 26.4pt, table: 26.4pt, block: 26.4pt, par: 26.4pt),
)
#for (i, (name, e)) in elems.enumerate() {
  blk("el-" + name + "-a")
  e
  blk("el-" + name + "-b")
  check("S0.3/element " + name + ": spacing above+below", () => {
    let h = measure(e, width: tw).height
    let d = pos("el-" + name + "-b").y - pos("el-" + name + "-a").y - H - h
    (d, exp-el.at(mode).at(name, default: 0pt), "mode " + mode)
  })
  if calc.rem(i, 4) == 3 { pagebreak() }
}

// ---- native elements with explicit weak v above (22pt) and below (8pt) --
// Does an explicit weak v replace the element's own spacing?
#pagebreak()
#for (i, (name, e)) in elems.enumerate() {
  blk("ev-" + name + "-a")
  v(22pt, weak: true)
  e
  v(8pt, weak: true)
  blk("ev-" + name + "-b")
  check("S0.3/element " + name + " with weak v 22pt/8pt: spacing above+below", () => {
    let h = measure(e, width: tw).height
    let d = pos("ev-" + name + "-b").y - pos("ev-" + name + "-a").y - H - h
    (d, 30pt, "mode " + mode)
  })
  if calc.rem(i, 4) == 3 { pagebreak() }
}
