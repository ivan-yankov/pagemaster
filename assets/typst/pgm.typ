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

// The width of the box of a heading number: the title starts after it. Needs the
// context of the number's own text style.
#let pm-number-width(number) = {
  let heading = resolved.numbering.heading
  calc.max(heading.min_width, measure(number).width + heading.gap)
}

// Puts tail, which ends at the right edge, after body. The last word of body
// stays with it, unless the two are wider than a line: then tail has a line of
// its own (doc 06). height returns the height of such content in the block. The
// word joiners are hidden, because they would otherwise be part of the text of
// the PDF (spike/024-headings-toc).
#let pm-add-tail(body, tail, justify, height) = {
  let glue = hide(sym.wj)
  let joined = glue + body + glue + box(width: 0.3em) + glue + tail
  // The tiny box goes to a new line exactly when the line before it is overfull.
  let probe = sym.zws + box(width: 0.01pt, height: 1pt)
  if height(joined + probe) > height(joined) {
    body + linebreak(justify: justify) + tail
  } else { joined }
}

// Draws a block of text with the properties of the named style. Box properties
// are not applied yet (backlog 028). The text starts at offset; indent adds a
// first-line indent of one tab_size. A number (none: no number) stands before
// the text, in a box as wide as the number and the gap, or min_width;
// the other lines start at the text of the first one (doc 05, INV-NUM-7). tail
// ends the last line, see pm-add-tail. dest makes the text a link; the link is
// inside the paragraph, because around a block it breaks the sticky rule of the
// block before it.
#let pm-draw(style, edges, offset: 0pt, indent: false, number: none, tail: none, dest: none, body) = {
  let s = resolved.styles.at(style)
  let edge = edges.at(s.font.family)
  set text(
    font: s.font.family, size: s.font.size, fill: s.font.color,
    weight: if s.bold { "bold" } else { "regular" },
    style: if s.italic { "italic" } else { "normal" },
    top-edge: edge.top, bottom-edge: -edge.bottom,
  )
  set std.align((left: left, center: center, right: right, justify: left).at(s.align))
  set par(
    leading: s.line_gap, justify: s.align == "justify",
    first-line-indent: (amount: if indent { s.tab_size } else { 0pt }, all: true),
  )
  let lines(hang, body) = {
    let body = if s.underline { underline(body) } else { body }
    pad(left: offset, par(
      hanging-indent: if s.align in ("left", "justify") { hang } else { 0pt },
      if dest == none { body } else { link(dest, body) },
    ))
  }
  // The number is measured in the text style set above.
  let numbered(body) = if number == none { lines(0pt, body) } else {
    context {
      let width = pm-number-width(number)
      lines(width, [#box(width: width, { set std.align(left); number })#body])
    }
  }
  let content = if tail == none { numbered(body) } else {
    layout(size => {
      // Without justification a line breaks only where the next word does not fit.
      let height(body) = measure(width: size.width, { set par(justify: false); numbered(body) }).height
      numbered(pm-add-tail(body, tail, s.align == "justify", height))
    })
  }
  block(
    width: 100%, above: 0pt, below: 0pt, fill: s.font.background,
    sticky: s.keep_with_next, breakable: not s.keep_together,
    content,
  )
}

// A paragraph of the named style that starts at base, the offset of its scope;
// indent adds a first-line indent of one tab_size. The show rule in pm-setup
// draws it, because the edges are known only there (spike/023-block-styles).
#let pm-p(style, base: 0pt, indent: false, body) = [#metadata((style, base, indent, body))<pm-p>]

// Formats a pattern of resolved.typ. A part is literal text or a token: h1 to
// h6 is a counter of counts, n is the last one.
#let pm-format(pattern, counts) = pattern.map(part => {
  if type(part) == str { return part }
  let count = if part.token == "n" { counts.last() } else {
    counts.at(int(part.token.slice(1)) - 1, default: 0)
  }
  numbering(part.style, count)
}).join(default: "")

// The numbering function of all headings. Typst calls it also for the table of
// contents and references (INV-BE-4).
#let pm-heading-number(..counts) = {
  let counts = counts.pos()
  pm-format(resolved.numbering.heading.levels.at(counts.len() - 1), counts)
}

// A native heading, drawn in the style h<level>. Without a number it does not
// change the counters.
#let pm-heading(level, numbered: true, body) = heading(
  level: level, numbering: if numbered { pm-heading-number }, body,
)

// The offset of a heading or of its entry in the table of contents.
#let pm-heading-offset(level) = (level - 1) * resolved.layout.indent_step

// The table of contents: the title, then one entry for each heading. The show
// rule in pm-setup draws it.
#let pm-toc() = [#metadata(none)<pm-toc>]

// The end of an entry: the leader and the page number.
#let pm-toc-tail(entry) = {
  let glue = hide(sym.wj)
  let leader = if resolved.layout.toc.leader == "dots" { repeat(gap: 0.15em)[.] }
  box(width: 1fr, leader) + glue + box(width: 0.3em) + glue + entry.page()
}

// Draws the table of contents. Needs context.
#let pm-draw-toc(edges) = {
  let toc = resolved.layout.toc
  let headings = query(heading.where(outlined: true)).filter(h => h.level <= toc.depth)
  show outline.entry: it => {
    let place = it.element.location()
    let i = headings.position(h => h.location() == place)
    let before = if i == 0 { "toc_title" } else { "toc_" + str(headings.at(i - 1).level) }
    let style = "toc_" + str(it.level)
    v(toc.gaps.at(before).at(style), weak: true)
    pm-draw(
      style, edges, offset: pm-heading-offset(it.level), number: it.prefix(),
      tail: pm-toc-tail(it), dest: place, it.body(),
    )
  }
  pm-draw("toc_title", edges, resolved.names.contents)
  outline(title: none, depth: toc.depth, indent: 0pt)
}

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
      let (style, base, indent, body) = it.value
      pm-draw(style, edges, offset: base, indent: indent, body)
    }
    show heading: it => pm-draw(
      "h" + str(it.level), edges, offset: pm-heading-offset(it.level),
      number: if it.numbering != none { counter(heading).display(it.numbering) }, it.body,
    )
    show <pm-toc>: pm-draw-toc(edges)
    body
  }
}
