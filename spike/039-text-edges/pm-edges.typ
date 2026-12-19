// Spike 039: shared helpers (instrumentation and test blocks, not pgm.typ).
//
// Measurement model. Every test page is a sequence of "parts" (blocks)
// laid out one after the other in the main flow. Each part is preceded by
// mark("<page>/<i>"), a zero-size metadata in the flow: its layout position
// is the top of the part (backlog 003 pm-probe). run.sh reads all marks with
// `typst eval --in ... 'query(<pm-mark>)'`.
//
// Ink is measured outside Typst: run.sh renders each page once per part
// with --input only=<i>; every other part is wrapped in hide(), which keeps
// the layout identical but paints nothing. The rows with ink (non-white
// pixels) in render i are the vertical ink extent of part i. A part
// overlaps its neighbour when its ink crosses the boundary (the top mark
// of the next part), or when the ink of the next part starts above it.
//
// Inputs (all optional):
//   edges=default|new   default: Typst defaults (cap-height / baseline)
//                       new: top-edge "ascender", bottom-edge "descender"
//   font=serif|noto|mono  Libertinus Serif | Noto Serif | DejaVu Sans Mono
//                       (Libertinus and DejaVu are embedded in the Typst
//                       binary, as in backlog 003; Noto Serif comes from
//                       --font-path, see run.sh)
//   only=all|<i>        which part is painted (index from 0)
//   strokes=centred|inside  see the block kinds below
//   codepad=0pt|<n>pt   code block padding, see k-code

#let edges = sys.inputs.at("edges", default: "default")
#let font = sys.inputs.at("font", default: "serif")
#let only = sys.inputs.at("only", default: "all")
#let family = if font == "mono" { "DejaVu Sans Mono" } else if font == "noto" { "Noto Serif" } else { "Libertinus Serif" }

// Test text with ascenders, descenders, accented capitals and Cyrillic.
#let T = "fgjpqy ÉÅ рдуцщ бвйф"

#let mark(id) = [#metadata(id)<pm-mark>]
#let to-pt(v) = if type(v) == length { calc.round(v.pt(), digits: 3) } else { v }

// Record a value (no expectation) and a check (got vs expect, in pt).
#let record(name, f) = context [#metadata((name: name, value: to-pt(f())))<pm-value>]
#let check(name, f, tol: 0.01) = context {
  let r = f()
  let got = to-pt(r.at(0))
  let exp = to-pt(r.at(1))
  let pass = if type(got) == float or type(got) == int { calc.abs(got - exp) <= tol } else { got == exp }
  [#metadata((name: name, got: got, expect: exp, pass: pass, note: r.at(2, default: "")))<pm-check>]
}

// Zero native spacing exactly as doc 04 INV-STY-6 prescribes, and select
// the text edges. Applied as `#show: setup`.
#let setup(body, edges: edges) = {
  set block(spacing: 0pt)
  set par(spacing: 0pt)
  show heading: set block(spacing: 0pt)
  show quote: set block(spacing: 0pt)
  show list: set block(spacing: 0pt)
  show enum: set block(spacing: 0pt)
  show math.equation: set block(spacing: 0pt)
  show raw: set block(spacing: 0pt)
  show figure: set block(spacing: 0pt)
  show table: set block(spacing: 0pt)
  set text(top-edge: "ascender", bottom-edge: "descender") if edges == "new"
  body
}

// Lay out parts (array of (name, content)) with exactly one
// v(0pt, weak: true) between neighbours (INV-STY-6 with space = 0), or no v
// at all when v0: false (the O cases rebuild the original files).
// Records, per part: its name and its height measured with measure() at
// the content width, so run.sh can check top(i+1) - top(i) = height(i) + space
// (no hidden spacing at the boundary).
// rule: true draws a red hairline at each boundary (contact sheet only).
// space: the length of the one weak v (0pt in the pair matrix).
#let parts(page-id, ps, v0: true, width: 84mm, rule: false, space: 0pt) = {
  for (i, (name, c)) in ps.enumerate() {
    if i > 0 and v0 { v(space, weak: true) }
    if i > 0 and rule { place(line(length: 100%, stroke: 0.3pt + red)) }
    mark(page-id + "/" + str(i))
    if only == "all" or only == str(i) { c } else { hide(c) }
    context {
      [#metadata((page: page-id, i: i, name: name, h: to-pt(measure(c, width: width).height),
        space: if i > 0 and v0 { to-pt(space) } else { 0 }))<pm-part>]
    }
  }
  mark(page-id + "/end")
}

// ---- the six block kinds of the acceptance list (plus box0) --------------
// Each kind is (text) => content; the pair matrix passes T, so the text
// at both edges of every text-bearing block is T.
// strokes=centred (Typst default: a stroke is centred on the frame edge, so
// half of it lies outside the block) or inside (outset -stroke/2 on rect and
// block, the table padded by stroke/2: the whole stroke inside the frame).
#let strokes = sys.inputs.at("strokes", default: "centred")
#let S = 0.8pt
#let so = if strokes == "inside" { -S / 2 } else { 0pt }
#let k-paragraph(t) = par(t)
// figure: image-like body (a stroked rectangle) and a caption (text at the
// bottom edge). Numbering is Typst-native.
#let k-figure(t) = figure(rect(width: 40mm, height: 8mm, stroke: S, outset: so), caption: t)
// table: stroked grid, text in cells
#let k-table(t) = pad(y: -so, table(columns: 2, stroke: S, t, [Ég]))
// display equation with ascenders and descenders, Cyrillic as text
#let k-equation(t) = math.equation(block: true, $f_j (y) = p^q + "ÉÅ рдуцщ бвйф"$)
// code block (Typst raw, DejaVu Sans Mono 0.8em by default). codepad > 0:
// the code style has a visible padding: a shaded block with that inset on
// every side around the raw block (the shade is lighter than the ink
// threshold of run.sh, so only glyphs and borders count as ink).
#let codepad = float(sys.inputs.at("codepad", default: "0pt").trim("pt")) * 1pt
#let k-code(t) = if codepad == 0pt { raw(block: true, t) } else {
  block(width: 100%, fill: luma(240), inset: codepad, raw(block: true, t))
}
// box: kind: box style with a visible border and padding
#let k-box(t) = block(width: 100%, stroke: S, outset: so, inset: 4pt, t)
// box0: kind: box with border 0 and padding 0 (like the title page style)
#let k-box0(t) = block(width: 100%, stroke: none, inset: 0pt, t)

#let kinds = (
  ("paragraph", k-paragraph),
  ("figure", k-figure),
  ("table", k-table),
  ("equation", k-equation),
  ("code", k-code),
  ("box", k-box),
  ("box0", k-box0),
)
