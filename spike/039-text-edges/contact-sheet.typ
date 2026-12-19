// Spike 039: contact sheet. For each of O1 to O5 the case from
// ocases-def.typ, before (Typst default edges) and after (ascender /
// descender edges), side by side, with the verdict measured by run.sh
// (out/ocases.json). Red hairlines mark the block boundaries; grey bars
// are the fixed-height 10pt test blocks of spike 003.
#import "pm-edges.typ": *
#import "ocases-def.typ": *

#let res = json("out/ocases.json")
#let pairs = json("out/pairs.json")
#set page(width: auto, height: auto, margin: 6mm, fill: white)
#set text(font: "Libertinus Serif", size: 11pt, lang: "en")

#let label-text(id, e) = {
  let r = res.at(id).at(e)
  let tag = if e == "default" { "before (default edges)" } else { "after (ascender/descender)" }
  set text(size: 9pt, font: "DejaVu Sans Mono")
  [*#id #tag*: #r.verdict \ #r.detail]
}

// Every cell is 80mm wide; O5 (a 2cm figure, centred) does not depend on
// the text width.
#let cell(id, e) = {
  let W = 80mm
  block(width: W + 4mm, inset: 2mm, stroke: 0.4pt + luma(160), {
    label-text(id, e)
    v(3mm)
    block(width: W, {
      show: setup.with(edges: e)
      ocase(id, rule: true)
    })
  })
}

#block(width: 168mm, text(size: 9pt)[
  *Spike 039 contact sheet.* Left: Typst default text edges (cap-height /
  baseline). Right: `top-edge: "ascender", bottom-edge: "descender"`. Native
  spacing zeroed (doc 04 INV-STY-6), no space between the blocks. Red
  hairline: block boundary; grey bars: 10pt test blocks of spike 003.
  Verdicts and clearances (ink of the lower block's top minus ink of the
  upper block's bottom, negative = overlap) are measured from 600 ppi
  renders by run.sh (out/ocases-\*.txt); O5 is the glyph against the inner
  edge of its own rectangle border, now sized by its content (the 002
  original with a fixed 0.4cm height is X7 in out/ocases-\*.txt).])
#v(3mm)
#grid(columns: 2, column-gutter: 4mm, row-gutter: 4mm,
  ..("O1", "O2", "O3", "O4", "O5").map(id => (cell(id, "default"), cell(id, "new"))).flatten())

// Overlap counts of the 49-pair gap-0 matrix (out/pairs.json)
#let sets = ("default-centred", "default-inside", "new-centred", "new-inside", "new-inside-pad2", "new-inside-pad3")
#let fonts = (("serif", "Libertinus Serif"), ("noto", "Noto Serif"), ("mono", "DejaVu Sans Mono"))
#v(4mm)
#block(width: 168mm, {
  set text(size: 9pt)
  [*Gap-0 matrix: overlapping pairs out of 49* (7 block kinds, every ordered
  pair, one `v(0pt, weak: true)`). Columns: text edges - strokes (centred
  on the frame edge, as Typst draws them, or inside the frame) - code
  padding. Files: `out/pairs-<font>-<column>.txt`.]
  v(2mm)
  table(columns: 1 + sets.len(), inset: 3pt, align: center,
    [font], ..sets.map(x => raw(x)),
    ..fonts.map(((k, n)) => ([#n], ..sets.map(x => {
      let r = pairs.at("pairs-" + k + "-" + x, default: none)
      if r == none [skipped] else [#r.overlap]
    }))).flatten())
})
