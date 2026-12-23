// The PageMaster library. pgm copies it to build/ next to the generated files;
// its only input is resolved.typ (doc 08).
#import "resolved.typ": resolved

// The characters the text edges are measured from (doc 04, "Probe string").
#let pm-builtin-probe = "ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ"
#let pm-probe = (pm-builtin-probe + resolved.text.edge_probe_extra).replace(regex("\s"), "")

// The text edges of a font family in em: the largest top and the largest
// bottom, independently, of its four variants. Needs context.
#let pm-measure-edges(family) = {
  let largest(top-edge, bottom-edge) = {
    let heights = ()
    for weight in ("regular", "bold") {
      for style in ("normal", "italic") {
        heights.push(measure(text(
          font: family, weight: weight, style: style, size: 100pt,
          top-edge: top-edge, bottom-edge: bottom-edge, pm-probe,
        )).height)
      }
    }
    calc.max(..heights) / 100pt * 1em
  }
  (top: largest("bounds", "baseline"), bottom: largest("baseline", "bounds"))
}

// The edges of every family used by a style, by family. Needs context.
#let pm-all-edges() = {
  let edges = (:)
  for style in resolved.styles.values() {
    let family = style.font.family
    if family not in edges { edges.insert(family, pm-measure-edges(family)) }
  }
  edges
}

// Draws a block of text with the properties of the named style. Box properties
// are not applied yet (backlog 028).
#let pm-draw(style, indent, edges, body) = {
  let s = resolved.styles.at(style)
  let edge = edges.at(s.font.family)
  set text(
    font: s.font.family, size: s.font.size, fill: s.font.color,
    weight: if s.bold { "bold" } else { "regular" },
    style: if s.italic { "italic" } else { "normal" },
    top-edge: edge.top, bottom-edge: -edge.bottom,
  )
  set align((left: left, center: center, right: right, justify: left).at(s.align))
  set par(
    leading: s.line_gap, justify: s.align == "justify",
    first-line-indent: (amount: if indent { s.tab_size } else { 0pt }, all: true),
  )
  block(
    width: 100%, above: 0pt, below: 0pt, fill: s.font.background,
    sticky: s.keep_with_next, breakable: not s.keep_together,
    par(if s.underline { underline(body) } else { body }),
  )
}

// A paragraph of the named style; indent adds a first-line indent of one
// tab_size. The show rule in pm-setup draws it, because the edges are known
// only there (spike/023-block-styles).
#let pm-p(style, indent: false, body) = [#metadata((style, indent, body))<pm-p>]

// A native heading, drawn in the style h<level>. It has no number yet
// (backlog 024).
#let pm-heading(level, body) = heading(level: level, body)

// Applies the document-wide settings; used as `#show: pm-setup`. Page size and
// margins are not applied yet (backlog 027).
#let pm-setup(body) = {
  set text(hyphenate: resolved.text.hyphenation)
  set smartquote(enabled: resolved.text.smart_quotes)
  set text(lang: resolved.language) if resolved.language != none
  // No native spacing: the emitter writes every gap (doc 04, INV-STY-6).
  set block(spacing: 0pt)
  set par(spacing: 0pt)
  show heading: set block(spacing: 0pt)
  show quote: set block(spacing: 0pt)
  // Without any font Typst exits with 0 and writes a PDF without text. pgm
  // recognises this message (E-FONT-NONE, doc 08), so keep both in step.
  context assert(measure(text(size: 100pt, "x")).width > 0pt, message: "pgm: no usable font")
  // The language can change glyphs, so this context comes after `set text(lang:)`.
  // It runs once per document, not once per block.
  context {
    let edges = pm-all-edges()
    show <pm-p>: it => {
      let (style, indent, body) = it.value
      pm-draw(style, indent, edges, body)
    }
    show heading: it => pm-draw("h" + str(it.level), false, edges, it.body)
    body
  }
}
