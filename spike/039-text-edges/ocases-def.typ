// Spike 039: the overlap cases O1 to O5 seen in the outputs of spikes 002
// and 003, rebuilt 1:1 (same font, size, content, no v between the blocks
// as in the original files). Used by e2-ocases.typ (measurement) and
// contact-sheet.typ (picture). X1 and X2 are the two zero-gap cases of the
// same 003 pages that only touch (no ink overlap with their original
// text); they are measured as well.
//
//   O1  003 s03-spacing.typ page 3 (S0.3 par-none): paragraph p3 -> p4
//   O2  003 s03-spacing.typ page 21 (element "par"): blk -> par -> blk
//   O3  003 s03-spacing.typ page 21 (element "block"): blk -> block -> blk
//   O4  003 s03-spacing.typ page 19 (element "equation"): blk -> $x = y$ -> blk
//   O5  002 t2-elements.typ, fig(): figure body rect(width: 2cm)[f]; the
//       glyph against the rectangle's own border (part 0 = border, part 1 =
//       glyph, caption only in the "all" render). Experiment defect fixed
//       (follow-up): the rect is sized by its content (no fixed height), so
//       it is always tall enough for its text.
//   X7  O5 exactly as in 002, rect(width: 2cm, height: 0.4cm)[f]: the fixed
//       height is lower than inset 5pt + one line (kept for the record)
//   X1  003 s03-spacing.typ page 19 (element "list"): blk -> list -> blk
//   X2  003 s03-spacing.typ page 20 (element "raw"): blk -> raw -> blk
//   X3, X4  stroked box / table pairs with the stroke inside the frame
//   X5, X6  the current D-18 rule for comparison: paragraph T, one weak v of
//       B.line_gap (0.65em = 7.15pt, gap 0), paragraph T; X5 Libertinus
//       Serif, X6 DejaVu Sans Mono
//
// O1 to O4, X1, X2 need an 80mm text width (s03: 100mm page, 10mm margin);
// O5 is centred in a 12cm text width in 002 (14cm page, 1cm margin).
#import "pm-edges.typ": *

// 003 fixed-height test block (s03-spacing.typ blk)
#let blk = block(width: 100%, height: 10pt, breakable: false, fill: luma(225))
#let long = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua."

// X3, X4: not from 002/003. A stroked box or table at gap 0 next to a
// stroked one, with the stroke kept inside the block frame: a block with
// outset = -stroke/2, a table padded by stroke/2. Text T, 0.8pt strokes.
#let bx-in = block(width: 100%, stroke: 0.8pt, outset: -0.4pt, inset: 4pt, T)
#let tb-in = pad(y: 0.4pt, table(columns: 2, stroke: 0.8pt, T, [Ég]))

#let o-ids = ("O1", "O2", "O3", "O4", "O5", "X1", "X2", "X3", "X4", "X5", "X6", "X7")
#let o-width = (O5: 12cm, X7: 12cm)

#let ocase(id, rule: false) = {
  let W = o-width.at(id, default: 80mm)
  let P = parts.with(v0: false, width: W, rule: rule)
  if id == "O1" { P(id, (("par p3", par(long)), ("par p4", par(long)))) }
  else if id == "O2" { P(id, (("blk", blk), ("par", par[A paragraph]), ("blk", blk))) }
  else if id == "O3" { P(id, (("blk", blk), ("block", block[plain block]), ("blk", blk))) }
  else if id == "O4" { P(id, (("blk", blk), ("equation", math.equation(block: true, $x = y$)), ("blk", blk))) }
  else if id == "X1" { P(id, (("blk", blk), ("list", list[one][two]), ("blk", blk))) }
  else if id == "X2" { P(id, (("blk", blk), ("raw", raw(block: true, "code")), ("blk", blk))) }
  else if id == "X3" { P(id, (("box in", bx-in), ("box in", bx-in))) }
  else if id == "X4" { P(id, (("table in", tb-in), ("table in", tb-in))) }
  else if id in ("X5", "X6") {
    set text(font: if id == "X6" { "DejaVu Sans Mono" } else { "Libertinus Serif" })
    parts(id, (("par T", par(T)), ("par T", par(T))), width: W, rule: rule, space: 7.15pt)
  }
  else if id in ("O5", "X7") {
    let show-part(i) = only == "all" or only == str(i)
    // the caption incl. its "Figure 1:" supplement is painted only in "all"
    show figure.caption: it => if only == "all" { it } else { hide(it) }
    let body = if show-part(1) [f] else { hide[f] }
    let stroke = if show-part(0) { auto } else { none }
    let r = if id == "O5" { rect(width: 2cm, stroke: stroke, body) }
            else { rect(width: 2cm, height: 0.4cm, stroke: stroke, body) }
    mark(id + "/0")
    figure(r, caption: [Fig one one])
    mark(id + "/end")
    // h: the laid-out rect height (content-sized for O5)
    context [#metadata((page: id, i: 0, name: "rect border", h: to-pt(measure(r).height), rect: true))<pm-part>]
    [#metadata((page: id, i: 1, name: "glyph f", h: 0, rect: true))<pm-part>]
  }
}
