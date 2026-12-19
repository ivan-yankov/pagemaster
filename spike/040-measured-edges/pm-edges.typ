// Spike 040: shared helpers (instrumentation and test blocks, not pgm.typ).
//
// Based on spike/039-text-edges/pm-edges.typ (same marks, same parts, same
// block kinds), with three changes:
//   1. a new edge mode "measured": constant text edges measured once per
//      font from a fixed probe string (measure-edges below);
//   2. the doc 04 rules are always on: borders inside the frame
//      (outset -stroke/2, table padded by stroke/2) and code padding 2pt;
//   3. font, size and content width are inputs, and every text block holds
//      the whole probe string, so the parts record a no-wrap check.
//
// Measurement model (unchanged from 039). Every test page is a sequence of
// parts laid out one after the other. mark("<page>/<i>") is a zero-size
// metadata before part i; its position is the top of the part. run.sh
// renders each page once per part with every other part hidden (hide()
// keeps the layout), so the inked pixel rows of render i are the ink of
// part i alone.
//
// Inputs (all optional):
//   font=<key>      one of the keys of `families` below
//   size=<n>pt      body text size (default 11pt)
//   edges=measured|new|default
//                   measured: constant top-edge/bottom-edge from the probe
//                   new: "ascender"/"descender" (doc 04 today, backlog 039)
//                   default: Typst defaults (cap-height / baseline)
//   only=all|<i>    which part is painted (index from 0)

// The fixed probe string (backlog 040, method step 1).
#let probe = "ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ"

#let families = (
  libertinus: "Libertinus Serif",
  noto: "Noto Serif",
  dejavumono: "DejaVu Sans Mono",
  dejavuserif: "DejaVu Serif",
  inter: "Inter",
  fira: "Fira Sans",
  crimson: "Crimson Text",
  freeserif: "FreeSerif",
  cardo: "Cardo",
  gelasio: "Gelasio",
)
// The font of code blocks (Typst raw default, embedded).
#let code-family = "DejaVu Sans Mono"

#let font = sys.inputs.at("font", default: "libertinus")
#let family = families.at(font)
#let edges = sys.inputs.at("edges", default: "measured")
#let only = sys.inputs.at("only", default: "all")
#let size = float(sys.inputs.at("size", default: "11pt").trim("pt")) * 1pt
// Content width: 44em of the body size. The widest block (figure caption
// "Figure 1: " + probe in DejaVu Sans Mono) is 39.2em, so nothing has to
// wrap; the no-wrap check in parts() proves it.
#let content-width = if "cw" in sys.inputs { float(sys.inputs.cw.trim("mm")) * 1mm } else { 44 * size }
// rawedges=own (default): code blocks get the edges of their own font;
// rawedges=body: code blocks inherit the body font edges (residual study)
#let rawedges = sys.inputs.at("rawedges", default: "own")
// bottomsign=wrong: bottom-edge set to +bottom (the sign error; Typst then
// puts the bottom edge on the baseline), residual study only
#let bottomsign = sys.inputs.at("bottomsign", default: "right")

#let mark(id) = [#metadata(id)<pm-mark>]
#let to-pt(v) = if type(v) == length { calc.round(v.pt(), digits: 3) } else { v }

// Record a value and a check (got vs expect, numbers in pt).
#let record(name, f) = context [#metadata((name: name, value: to-pt(f())))<pm-value>]
#let check(name, f, tol: 0.001) = context {
  let r = f()
  let got = to-pt(r.at(0))
  let exp = to-pt(r.at(1))
  // compare before rounding (rounding both sides can differ by 0.001)
  let raw(v) = if type(v) == length { v.pt() } else { v }
  let pass = if type(got) == float or type(got) == int { calc.abs(raw(r.at(0)) - raw(r.at(1))) <= tol } else { got == exp }
  [#metadata((name: name, got: got, expect: exp, pass: pass))<pm-check>]
}

// ---- measured edges (method steps 2 and 3) --------------------------------
// Needs context. Measures the probe at 100pt in `fam` (with the normal
// font fallback, so glyphs the font lacks are measured in the font that
// really draws them):
//   top    = height of the probe with top-edge "bounds", bottom-edge "baseline"
//   bottom = height of the probe with top-edge "baseline", bottom-edge "bounds"
// both divided by 100pt, i.e. em ratios.
// Sign convention (verified in e0-edges.typ, check "sign"): a top-edge
// length is measured upwards from the baseline, a bottom-edge length too,
// so a bottom edge below the baseline is negative:
//   set text(top-edge: top * 1em, bottom-edge: -bottom * 1em)
#let measure-edges(fam, p: probe) = {
  let m(t, b) = measure(text(font: fam, size: 100pt, top-edge: t, bottom-edge: b, p)).height / 100pt
  (top: m("bounds", "baseline"), bottom: m("baseline", "bounds"))
}

// Zero native spacing exactly as doc 04 INV-STY-6 prescribes, and select
// the text edges. `#show: setup.with(...)`; can be nested (contact sheet).
#let setup(body, edges: edges, fam: family) = {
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
  if edges == "new" {
    set text(top-edge: "ascender", bottom-edge: "descender")
    body
  } else if edges == "measured" {
    context {
      let e = measure-edges(fam)
      let c = measure-edges(code-family)
      // body font edges; code blocks get the edges of their own font
      set text(top-edge: e.top * 1em, bottom-edge: (if bottomsign == "wrong" { 1 } else { -1 }) * e.bottom * 1em)
      show raw: set text(top-edge: c.top * 1em, bottom-edge: -c.bottom * 1em) if rawedges == "own"
      body
    }
  } else { body }
}

// Lay out parts (array of (name, content)) with exactly one
// v(0pt, weak: true) between neighbours (INV-STY-6 with space = 0).
// Records, per part: its name, its height measured at the content width
// (run.sh checks top(i+1) - top(i) = height(i)), and the no-wrap check:
// the height at the content width equals the height at 30000pt, where
// nothing can wrap. A wrapped line would make the first height larger.
#let parts(page-id, ps, width: content-width) = {
  for (i, (name, c)) in ps.enumerate() {
    if i > 0 { v(0pt, weak: true) }
    mark(page-id + "/" + str(i))
    if only == "all" or only == str(i) { c } else { hide(c) }
    context {
      let h = measure(c, width: width).height
      let hinf = measure(c, width: 30000pt).height
      [#metadata((page: page-id, i: i, name: name, h: to-pt(h), h-nowrap: to-pt(hinf), space: 0))<pm-part>]
    }
  }
  mark(page-id + "/end")
}

// ---- the block kinds (as in 039), doc 04 rules always on ------------------
#let S = 0.8pt
#let so = -S / 2              // borders inside the frame (doc 04)
// code padding (doc 04 base default 2pt); codepad=0pt: residual study only
#let codepad = float(sys.inputs.at("codepad", default: "2pt").trim("pt")) * 1pt
#let k-paragraph(t) = par(t)
#let k-figure(t) = figure(rect(width: 40mm, height: 8mm, stroke: S, outset: so), caption: t)
#let k-table(t) = pad(y: -so, table(columns: 2, stroke: S, t, [Ég]))
#let k-equation(t) = math.equation(block: true, $f_j (y) = p^q + #t$)
#let k-code(t) = if codepad == 0pt { raw(block: true, t) } else {
  block(width: 100%, fill: luma(240), inset: codepad, raw(block: true, t))
}
#let k-box(t) = block(width: 100%, stroke: S, outset: so, inset: 4pt, t)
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
