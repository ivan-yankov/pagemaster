// The PageMaster library. pgm copies it to build/ next to the generated files;
// its only input is resolved.typ (doc 08).
#import "resolved.typ": resolved

// Whether content has a note.
#let pm-has-note(it) = {
  if type(it) == array { return it.any(pm-has-note) }
  if type(it) != content { return false }
  if it.func() == metadata and it.at("label", default: none) == <pm-note> { return true }
  it.fields().values().any(pm-has-note)
}

// Repairs tried for a block with a note after a heading. "block": such a block is drawn as today
// (here simply every one). "reserve": every heading has a reserve; pm-note-room is the space above
// the notes and four lines of a note.
#let pm-repair = sys.inputs.at("repair", default: "none")
#let pm-note-room = 60pt
#let pm-reserve-gap = 8pt // Go: Gap(heading, next block)

// The Typst alignments of the values of align and valign in styles.
#let pm-aligns = (left: left, center: center, right: right, justify: left)
#let pm-valigns = (top: top, center: horizon, bottom: bottom)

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

#let pm-reserve(edges) = {
  let s = resolved.styles.body
  let edge = edges.at(s.font.family)
  let line = (edge.top + edge.bottom).em * s.font.size
  pm-reserve-gap + 3 * line + 2 * s.line_gap
}

// The bodies of the notes in content.
#let pm-notes(it) = {
  if type(it) == array { return it.map(pm-notes).flatten() }
  if type(it) != content { return () }
  if it.func() == metadata and it.at("label", default: none) == <pm-note> { return (it.value.last(),) }
  it.fields().values().map(pm-notes).flatten()
}

// The width of the box of a heading number: the title starts after it. Needs the
// context of the number's own text style.
#let pm-number-width(number) = {
  let heading = resolved.numbering.heading
  calc.max(heading.min_width, measure(number).width + heading.gap)
}

// The width of the box of a list marker: the widest of the markers of its list
// decides, so the texts of one list start at the same x (doc 05, INV-NUM-8).
// Needs the context of the text style of the items.
#let pm-marker-width(markers) = {
  let list = resolved.numbering.list
  calc.max(list.marker_min_width, ..markers.map(m => measure(m).width + list.gap))
}

// The free width of the first line of a paragraph in a region of the given
// width. paragraph(start) returns the paragraph with start before its text. A box
// of 1fr is as wide as the free width; its height carries that width out of
// measure(). Needs context.
#let pm-first-line-rest(width, paragraph) = {
  let height(factor) = measure(width: width, paragraph(
    box(width: 1fr, layout(size => box(height: 1000pt + factor * size.width))),
  )).height
  height(1) - height(0)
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

// Sets the text and paragraph properties of the named style for body. align
// replaces that of the style: left, center, right or justify.
#let pm-styled(style, edges, align: auto, body) = {
  let s = resolved.styles.at(style)
  let edge = edges.at(s.font.family)
  let align = if align == auto { s.align } else { align }
  set text(
    font: s.font.family, size: s.font.size, fill: s.font.color,
    weight: if s.bold { "bold" } else { "regular" },
    style: if s.italic { "italic" } else { "normal" },
    top-edge: edge.top, bottom-edge: -edge.bottom,
  )
  set std.align(pm-aligns.at(align))
  set par(leading: s.line_gap, justify: align == "justify", first-line-indent: 0pt, hanging-indent: 0pt)
  body
}

// Keeps body on one page. A block with breakable: false would not do: Typst does not move
// it out of the last column of a columns() that starts below the top of a page
// (spike/029-layouts).
#let pm-unbreakable(body) = grid(columns: 1fr, grid.cell(breakable: false, body))

// The distance from the edge of a block of the named style to its content.
#let pm-frame-inset(style) = {
  let s = resolved.styles.at(style)
  if s.kind == "box" { s.border.width + s.padding } else { 0pt }
}

// A block with the background, border, padding and keep flags of the named style,
// from start to the right edge of the area. The body is moved by indent inside it.
// breakable replaces the rule of the style. Typst centres a line on the edge of the
// frame, so outset moves the edge by half a line to the inside (doc 04). start is an
// inset and an outset, because a block in pad is not sticky (spike/028-titlepage).
#let pm-frame(style, start: 0pt, indent: 0pt, height: auto, breakable: auto, body) = {
  let s = resolved.styles.at(style)
  let (line, padding) = if s.kind == "box" { (s.border.width, s.padding) } else { (0pt, 0pt) }
  let keep = if breakable == auto { s.keep_together } else { not breakable }
  let frame = block.with(
    width: 100%, height: height, above: 0pt, below: 0pt, fill: s.font.background,
    stroke: if line > 0pt { line + black }, // a line of 0pt would be a hairline
    inset: (left: start + line + padding + indent, rest: line + padding),
    outset: (left: -start - line / 2, rest: -line / 2),
  )
  if keep and height == auto {
    block(width: 100%, above: 0pt, below: 0pt, sticky: s.keep_with_next, pm-unbreakable(frame(body)))
  } else { frame(sticky: s.keep_with_next, breakable: not keep, body) }
}

// A block of the named style with its body at offset. The frame of a box starts there
// too; that of a paragraph style starts at the left edge of the area. Without framed it
// has no frame and no keep flags. breakable is that of pm-frame.
#let pm-block(style, edges, offset: 0pt, framed: true, breakable: auto, body) = pm-styled(style, edges, {
  if not framed {
    block(width: 100%, above: 0pt, below: 0pt, inset: (left: offset), body)
  } else if resolved.styles.at(style).kind == "box" {
    pm-frame(style, start: offset, breakable: breakable, body)
  } else {
    pm-frame(style, indent: offset, breakable: breakable, body)
  }
})

// Draws a block of text with the properties of the named style. The text starts at offset; indent adds a
// first-line indent of one tab_size. A number (none: no number) stands before
// the text, in a box of the width that number-width returns for it; the other
// lines start at the text of the first one (doc 05, INV-NUM-7). With align center
// or right, the number is aligned together with the text, and there is no hanging
// indent; with pinned, the number stays at offset, and all lines are aligned
// between the end of its box and the right edge. hang is the indent of the other lines of a
// text without a number, when it is not aligned center or right. tail ends the last line, see
// pm-add-tail. dest makes the text a link; the link is inside the paragraph,
// because around a block it breaks the sticky rule of the block before it. framed and
// breakable are those of pm-block.
#let pm-draw(
  style, edges, offset: 0pt, indent: false, number: none, number-width: pm-number-width,
  pinned: false, hang: 0pt, tail: none, dest: none, framed: true, breakable: auto, reserve: none, body,
) = {
  let s = resolved.styles.at(style)
  let at-start = s.align in ("left", "justify")
  // The offset of a paragraph without a block is an indent of its lines.
  let bare = pm-repair != "block" and tail == none and breakable == auto and reserve == none and (
    not framed or (s.kind != "box" and s.font.background == none and not s.keep_with_next and not s.keep_together)
  )
  let shift = if bare and at-start { offset } else { 0pt }
  let paragraph(hang, body) = {
    let body = if s.underline { underline(body) } else { body }
    par(
      first-line-indent: (amount: shift + if indent { s.tab_size } else { 0pt }, all: true),
      hanging-indent: shift + if at-start or pinned { hang } else { 0pt },
      if dest == none { body } else { link(dest, body) },
    )
  }
  // The number is measured in the text style of the block.
  let numbered(body) = if number == none { paragraph(hang, body) } else {
    context {
      let width = number-width(number)
      // start stands before the box; shift moves the number to the left.
      let line(start: none, shift: 0pt) = paragraph(width, [#start#box(
        width: width, { set std.align(left); move(dx: -shift, number) },
      )#body])
      if at-start or not pinned { line() } else {
        // Typst aligns the box together with the text of the first line, so the
        // number moves back by the free width to the left of the box.
        layout(size => {
          let rest = pm-first-line-rest(size.width, start => line(start: start))
          line(shift: if s.align == "center" { rest / 2 } else { rest })
        })
      }
    }
  }
  let plain = bare and (at-start or offset == 0pt)
  if plain { return pm-styled(style, edges, numbered(body)) }
  // 2. A sticky block with a note: Typst can move it only as one piece, together with the
  // height of the text that must follow it.
  if reserve != none {
    return pm-styled(style, edges, block(
      width: 100%, above: 0pt, below: 0pt, breakable: false, sticky: s.keep_with_next, fill: s.font.background,
      inset: (left: offset, bottom: reserve), outset: (bottom: -reserve), numbered(body),
    )) + v(-reserve)
  }
  pm-block(style, edges, offset: offset, framed: framed, breakable: breakable, if tail == none { numbered(body) } else {
    layout(size => {
      // Without justification a line breaks only where the next word does not fit.
      let height(body) = measure(width: size.width, { set par(justify: false); numbered(body) }).height
      numbered(pm-add-tail(body, tail, s.align == "justify", height))
    })
  })
}

// A paragraph of the named style that starts at base, the offset of its scope;
// indent adds a first-line indent of one tab_size. The show rule in pm-setup
// draws it, because the edges are known only there (spike/023-block-styles).
#let pm-p(style, base: 0pt, indent: false, body) = [#metadata((style, base, indent, body))<pm-p>]

// A list item in the style list_item: its marker at offset, then the text. markers
// are all markers of the list, for the common start of the texts. An empty body
// draws the marker alone.
#let pm-item(marker, markers, offset, body) = [#metadata((marker, markers, offset, body))<pm-item>]

// True after {appendix}.
#let pm-appendix = state("pm-appendix", false)

// Formats a pattern of resolved.typ. A part is literal text or a token: h1 to
// h6 is a counter of headings, n is own, the counter of the element itself. appendix
// tells whether the element is in the appendix: h1 then has the number style of the
// appendix pattern (doc 05, INV-NUM-3).
#let pm-format(pattern, headings, own, appendix) = pattern.map(part => {
  if type(part) == str { return part }
  if part.token == "n" { return numbering(part.style, own) }
  let style = if part.token == "h1" and appendix {
    resolved.numbering.appendix.pattern.find(p => type(p) != str and p.token == "n").style
  } else { part.style }
  numbering(style, headings.at(int(part.token.slice(1)) - 1, default: 0))
}).join(default: "")

// The numbering function of all headings. Typst calls it also for the table of
// contents and references (INV-BE-4).
#let pm-heading-number(..counts) = {
  let counts = counts.pos()
  let pattern = if counts.len() == 1 and pm-appendix.get() { resolved.numbering.appendix.pattern } else {
    resolved.numbering.heading.levels.at(counts.len() - 1)
  }
  pm-format(pattern, counts, counts.last(), pm-appendix.get())
}

// The numbering function of the elements of a kind: equation, figure, table or
// scheme.
#let pm-element-number(kind) = (..counts) => pm-format(
  resolved.numbering.at(kind).pattern, counter(heading).get(), counts.pos().last(), pm-appendix.get(),
)

// Resets the counters of the kinds with reset_on: h1. Typst does not do it at a
// heading (INV-NUM-2).
#let pm-reset-elements() = for kind in ("equation", "figure", "table", "scheme") {
  if resolved.numbering.at(kind).reset_on == "h1" {
    let counted = if kind == "equation" { math.equation } else { figure.where(kind: kind) }
    counter(counted).update(0)
  }
}

// The start of the appendix. It prints nothing.
#let pm-appendix-start() = {
  pm-appendix.update(true)
  counter(heading).update(0)
  pm-reset-elements()
}

// A native heading, drawn in the style h<level>. Without a number it does not
// change the counters. A label (none: no label) must follow the native element
// directly, here and below (INV-BE-4).
#let pm-heading(level, numbered: true, label: none, body) = {
  if numbered and level == 1 { pm-reset-elements() }
  [#heading(level: level, numbering: if numbered { pm-heading-number }, body)#label]
}

// The number of a heading as it is drawn, also in the table of contents: a
// level-1 heading of an appendix has the locale word before it. appendix tells
// whether the heading is in the appendix.
#let pm-heading-prefix(it, number, appendix) = if it.numbering != none {
  if it.level == 1 and appendix { resolved.names.appendix + " " }
  number
}

// A reference: the format refs.<kind> with the number of the element.
#let pm-ref(kind, label) = resolved.refs.at(kind).map(part => {
  if type(part) == str { part }
  else if part.token == "name" { resolved.names.at(kind) }
  else { ref(label, supplement: none) }
}).join()

// The elements below start at base, the offset of their scope. As first block of a
// list item they get the markers of the list, and start at the text of the item.
// The show rules in pm-setup draw them.

// A display equation. body is the native one.
#let pm-equation(numbered: true, label: none, base: 0pt, markers: none, body) = [#metadata((
  numbered, label, base, markers, body,
))<pm-equation>]

// A figure or scheme, as kind says. body is the image in its natural size; width
// is a length or a ratio of the area, auto for the natural one.
#let pm-figure(
  kind, width: auto, numbered: true, label: none, base: 0pt, markers: none, caption: none, body,
) = [#metadata((
  kind, width, numbered, label, base, markers, caption, body,
))<pm-figure>]

// A table. aligns has the alignment of every column, auto for that of the style;
// header is an array of cells, rows an array of such arrays.
#let pm-table(aligns, header, rows, numbered: true, label: none, base: 0pt, markers: none, caption: none) = [#metadata((
  aligns, header, rows, numbered, label, base, markers, caption,
))<pm-table>]

// A fenced div of the named style. body is its blocks.
#let pm-box(style, base: 0pt, markers: none, body) = [#metadata((style, base, markers, body))<pm-box>]

// A title page. The emitter writes the page breaks around it.
#let pm-titlepage(body) = [#metadata(body)<pm-titlepage>]

// Returns draw(offset) with the offset of an element: base, or the text of the list
// item when there are markers.
#let pm-at-offset(edges, base, markers, draw) = if markers == none { draw(base) } else {
  // The markers are measured in the text style of the items.
  pm-styled("list_item", edges, context draw(base + pm-marker-width(markers)))
}

// Draws an element in a block of the named style. breakable is that of pm-block.
#let pm-draw-element(style, edges, base, markers, breakable: auto, body) = pm-at-offset(
  edges, base, markers, offset => pm-block(style, edges, offset: offset, breakable: breakable, body),
)

// Draws a note below the text.
#let pm-draw-note(number, body, edges, dest: none) = {
  let mark = super(numbering("1", number))
  pm-draw("footnote", edges, (if dest == none { mark } else { link(dest, mark) }) + body)
}

// Draws a paragraph from the metadata of pm-p. framed is that of pm-block.
#let pm-draw-p(it, edges, framed: true) = {
  let (style, base, indent, body) = it.value
  pm-draw(style, edges, offset: base, indent: indent, framed: framed, body)
}

// Draws the caption of a native figure: word, number, separator and text, or only
// the text without a number (doc 05, Captions). Needs the context of the figure.
// breakable is that of pm-block.
#let pm-draw-caption(it, edges, breakable: auto) = {
  let text = if it.caption != none { it.caption.body }
  let number = if it.numbering != none {
    resolved.names.at(it.kind) + " " + counter(figure.where(kind: it.kind)).display(it.numbering)
    if text != none { resolved.numbering.at(it.kind).caption_sep }
  }
  if number != none or text != none { pm-draw("caption", edges, breakable: breakable, number + text) }
}

// A native figure around body. draw(it) returns what is printed for it. Typst
// centres the content of a figure and keeps it on one page, so the alignment of
// the named style and the page breaks are set again (spike/026-elements).
#let pm-native-figure(kind, style, numbered, label, caption, draw, body) = {
  show figure: it => context {
    set std.align(pm-aligns.at(resolved.styles.at(style).align))
    set block(breakable: true)
    draw(it)
  }
  [#figure(
    kind: kind, supplement: resolved.names.at(kind), caption: caption,
    numbering: if numbered { pm-element-number(kind) }, body,
  )#label]
}

// Draws the content of a table: the caption, then the grid.
#let pm-table-content(edges) = it => {
  let caption = pm-draw-caption(it, edges)
  if caption != none { caption + v(resolved.styles.caption.spacing.after_other, weak: true) }
  it.body
}

// The size of an image in an area of the given width, not limited by the height.
// Needs context.
#let pm-image-size(image, width, area) = {
  if width == auto { return measure(width: area, image) }
  let natural = measure(image)
  let width = if type(width) == ratio { width * area } else { width }
  (width: width, height: width * (natural.height / natural.width))
}

// The height of the text area of the page. The area of layout() would not do: in
// the last column of a columns() it is only what is left on the page (spike/029-layouts). Needs context.
#let pm-page-body-height() = {
  let margin = page.margin // one value when all sides are equal
  let (top, bottom) = if type(margin) == dictionary { (margin.top, margin.bottom) } else { (margin, margin) }
  page.height - top.length - bottom.length
}

// Draws the content of a figure or scheme: the image, then the caption. An image
// that is too high for one page with its caption is reduced. A caption that is too
// long for one page breaks, and the figure with it, whatever the styles say; the
// image then has the size it has alone on a page (doc 03, Figures). inset is the
// distance from the edges of the text area to the figure, in the boxes around it.
#let pm-figure-content(width, inset, edges) = it => layout(area => {
  let height = pm-page-body-height() - 2 * inset
  let caption(breakable: auto) = {
    let caption = pm-draw-caption(it, edges, breakable: breakable)
    if caption != none { v(resolved.styles.caption.spacing.before_other) + caption }
  }
  let rest = height - measure(width: area.width, caption()).height
  let fits = rest > 0pt
  let size = pm-image-size(it.body, width, area.width)
  let factor = calc.min(1, (if fits { rest } else { height }) / size.height)
  let content = {
    block(breakable: false, width: size.width * factor, height: size.height * factor, {
      set image(width: 100%, height: 100%) // without it a small image is not enlarged
      it.body
    })
    caption(breakable: if fits { auto } else { true })
  }
  if fits and resolved.styles.figure.keep_together { pm-unbreakable(content) } else { content }
})

// Draws the grid of a table. The look is fixed (doc 05, Captions). Typst centres a
// line on the edge of the frame, so half a line of padding keeps it inside.
#let pm-draw-table(aligns, header, rows, edges) = {
  let line = 0.5pt
  let row(style, cells) = {
    let s = resolved.styles.at(style)
    cells.zip(aligns).map(((body, align)) => table.cell(
      align: pm-aligns.at(if align == auto { s.align } else { align }) + pm-valigns.at(s.valign),
      fill: s.font.background,
      pm-styled(style, edges, align: align, if s.underline { underline(body) } else { body }),
    ))
  }
  pad(line / 2, table(
    columns: aligns.len(), stroke: line, inset: 5pt,
    table.header(..row("table_header", header)),
    ..rows.map(cells => row("table_cell", cells)).flatten(),
  ))
}

// Draws a figure or scheme from the metadata of pm-figure. inset is that of
// pm-container.
#let pm-draw-figure(it, edges, inset, whole: false) = {
  let (kind, width, numbered, label, base, markers, caption, body) = it.value
  let inset = inset + pm-frame-inset("figure")
  // The content decides about page breaks, because it knows the page height.
  let native = pm-native-figure(
    kind, "figure", numbered, label, caption, pm-figure-content(width, inset, edges), body,
  )
  let single = pm-repair != "block" and whole and markers == none and pm-has-note(caption)
  context {
    let margin = page.margin // one value when all sides are equal
    let sides = if type(margin) == dictionary { margin.left + margin.right } else { 2 * margin }
    let area = page.width - sides.length
    if single and measure(width: area - base, pm-draw("caption", edges, caption)).height < pm-page-body-height() / 2 {
      pm-styled("figure", edges, block(width: 100%, breakable: false, above: 0pt, below: 0pt, inset: (left: base), native))
    } else { pm-draw-element("figure", edges, base, markers, breakable: true, native) }
  }
}

// Draws the blocks in body whose look depends on the div around them. style is that of
// the div, or none for the document. Its frame and keep flags are those of its paragraphs
// too, so they are not applied again (doc 04, Spacing model). inset is the distance from
// the edges of the text area to the div; it is handed down in show rules, because
// measure() does not see the updates of a state (spike/029-layouts).
#let pm-container(style: none, inset: 0pt, edges, body) = {
  let inset = if style == none { inset } else { inset + pm-frame-inset(style) }
  show <pm-p>: it => pm-draw-p(it, edges, framed: style == none)
  show <pm-figure>: it => pm-draw-figure(it, edges, inset, whole: style == none)
  show <pm-box>: it => {
    let (style, base, markers, body) = it.value
    pm-at-offset(edges, base, markers, offset => pm-frame(
      style, start: offset, pm-container(style: style, inset: inset, edges, body),
    ))
  }
  body
}

// Draws a title page on an empty page: a box as high as the page body, with the content
// placed by valign. Content that does not fit continues on the next pages. The marks
// tell on which pages the title page is.
#let pm-draw-titlepage-plain(edges, body) = layout(area => {
  let mark = [#metadata(none)<pm-titlepage-mark>]
  let frame(height, body) = pm-frame("titlepage", height: height, body)
  let body = pm-container(style: "titlepage", edges, body)
  // measure() returns at most the height that it gets. So the free height below the
  // content is carried out as a width (spike/028-titlepage).
  let free = measure(height: area.height, {
    block(width: area.width, frame(auto, body))
    block(height: 1fr, layout(rest => block(width: area.width + rest.height)))
  }).width - area.width
  let content = mark + body + mark
  if free > 0pt {
    frame(100%, std.align(pm-valigns.at(resolved.styles.titlepage.valign), content))
  } else { frame(auto, content) }
})

#let pm-draw-titlepage(edges, body) = context {
  let notes = pm-notes(body)
  if notes.len() == 0 { return pm-draw-titlepage-plain(edges, body) }
  let mark = [#metadata(none)<pm-titlepage-mark>]
  let content = mark + pm-container(style: "titlepage", edges, body) + mark
  let margin = page.margin // one value when all sides are equal
  let sides = if type(margin) == dictionary { margin.left + margin.right } else { 2 * margin }
  let width = page.width - sides.length
  let before = counter(footnote).get().first()
  let entries = notes.enumerate().map(((i, body)) => (
    footnote.entry.gap + measure(width: width, pm-draw-note(before + i + 1, body, edges)).height
  )).sum()
  let need = (
    measure(width: width, pm-frame("titlepage", content)).height + entries
      + footnote.entry.clearance + measure(width: width, footnote.entry.separator).height
  )
  if need <= pm-page-body-height() {
    pm-frame("titlepage", height: 1fr, std.align(pm-valigns.at(resolved.styles.titlepage.valign), content))
  } else { content }
}

// The number of pages from first to last, inclusive, that are title pages. Needs context.
#let pm-title-pages(first, last) = query(<pm-titlepage-mark>).map(it => it.location().page()).chunks(2).map(
  ((start, end)) => calc.max(0, calc.min(end, last) - calc.max(start, first) + 1),
).sum(default: 0)

// The number of those that page numbers skip (doc 06, INV-PAGE-4). Needs context.
#let pm-skipped-pages(first, last) = if resolved.layout.titlepage.counts { 0 } else { pm-title-pages(first, last) }

// Starts a section of page numbers on the current page: start is the number of this
// page, format the numbering of Typst. The emitter writes the page break before it.
#let pm-pages(format, start) = [#metadata((format: format, start: start))<pm-pages>]

// The number of the page at location in the format of its section, or that of the
// last page of the section. It is computed from the physical pages, because an update
// of counter(page) comes too late for the header of the same page. Needs context.
#let pm-page-number(location, last: false) = {
  let sections = (
    (page: 1, ..resolved.layout.page_numbering),
    ..query(<pm-pages>).map(it => (page: it.location().page(), ..it.value)),
  )
  let place = location.page()
  let section = sections.filter(s => s.page <= place).last()
  if last {
    let next = sections.find(s => s.page > place)
    let end = if next == none { counter(page).final().first() } else { next.page - 1 }
    place = calc.max(place, end) // the end is not known in the first layout pass
  }
  numbering(section.format, section.start + (place - section.page) - pm-skipped-pages(section.page, place))
}

// The text of {chapter}: the first level-1 heading that starts on the page, else the
// last one before it (doc 06). Typst can put the metadata after a heading on the next
// page (spike/027-page-sections), so the page is that of the heading. Needs context.
#let pm-chapter() = {
  let current = here().page()
  let start = 1
  let chapter = none
  for it in query(heading.where(level: 1).or(<pm-chapter>)) {
    if it.func() == heading {
      start = it.location().page()
    } else if start <= current {
      chapter = it.value
      if start == current { break }
    }
  }
  chapter
}

// A text of the header or footer. A part is literal text or a placeholder; Go has
// replaced those of the document metadata. Needs context.
#let pm-running-text(parts) = parts.map(part => {
  if type(part) == str { part }
  else if part.token == "page" { pm-page-number(here()) }
  else if part.token == "pages" { pm-page-number(here(), last: true) }
  else { pm-chapter() }
}).join()

// The header or the footer, as config, its part of resolved.layout, says. The
// columns depend only on which texts are configured (doc 06, Placement). Title pages
// have none.
#let pm-running(config, edges) = context {
  let slots = ("left", "center", "right")
  let used = slots.filter(slot => config.at(slot).len() > 0)
  let page = here().page()
  if used.len() > 0 and (config.first_page == "same" or page > 1) and pm-title-pages(page, page) == 0 {
    let columns = if used.len() == 1 { used } else if "center" in used { slots } else { ("left", "right") }
    let s = resolved.styles.at(config.style)
    let cell(slot) = {
      let text = [#pm-running-text(config.at(slot))]
      if s.underline { underline(text) } else { text }
    }
    pm-styled(config.style, edges, align: "left", block(width: 100%, fill: s.font.background, grid(
      columns: (1fr,) * columns.len(), column-gutter: 1em,
      align: columns.map(slot => pm-aligns.at(slot)),
      ..columns.map(cell),
    )))
  }
}

// The offset of a heading or of its entry in the table of contents.
#let pm-heading-offset(level) = (level - 1) * resolved.layout.indent_step

// The table of contents: the title, then one entry for each heading. The show
// rule in pm-setup draws it.
#let pm-toc() = [#metadata(none)<pm-toc>]

// The lists of figures and of tables. captions has the caption of every numbered figure or
// table, or none, in document order and without footnotes. The show rule in pm-setup draws
// them.
#let pm-lof(captions) = [#metadata(("figure", captions))<pm-list>]
#let pm-lot(captions) = [#metadata(("table", captions))<pm-list>]

// The mark of the index term with this number. The show rule in pm-setup turns it into the
// <pm-idx> that pm-draw-index looks for, except where the mark is hidden, as in the copies
// of headings in the table of contents (spike/032-index).
#let pm-idx(number) = [#metadata(number)<pm-term>]

// The alphabetical index. entries has the text of every entry and the numbers of its
// terms, in the order of the index. The show rule in pm-setup draws it.
#let pm-index(entries) = [#metadata(entries)<pm-index>]

// The bibliography. body is the native one, without a title; it is made in body.typ, so that
// Typst reports an unknown style there. The show rule in pm-setup draws it.
#let pm-bibliography(body) = [#metadata(body)<pm-bibliography>]

// The end of an entry for the element at target: the leader and the page number, if the
// page has one.
#let pm-toc-tail(target) = {
  let glue = hide(sym.wj)
  let leader = if resolved.layout.toc.leader == "dots" { repeat(gap: 0.15em)[.] }
  box(width: 1fr, leader) + glue + box(width: 0.3em) + glue
  if pm-skipped-pages(target.page(), target.page()) == 0 { pm-page-number(target) }
}

// Draws the table of contents. Needs context.
#let pm-draw-toc(edges) = {
  let toc = resolved.layout.toc
  let headings = query(heading.where(outlined: true)).filter(h => h.level <= toc.depth)
  // The entries are copies of the headings.
  show <pm-term>: none
  show <pm-note>: none
  show cite: none
  show outline.entry: it => {
    let place = it.element.location()
    let i = headings.position(h => h.location() == place)
    let before = if i == 0 { "toc_title" } else { "toc_" + str(headings.at(i - 1).level) }
    let style = "toc_" + str(it.level)
    v(toc.gaps.at(before).at(style), weak: true)
    pm-draw(
      style, edges, offset: pm-heading-offset(it.level),
      number: pm-heading-prefix(it.element, it.prefix(), pm-appendix.at(place)),
      tail: pm-toc-tail(place), dest: place, it.body(),
    )
  }
  pm-draw("toc_title", edges, resolved.names.contents)
  outline(title: none, depth: toc.depth, indent: 0pt)
}

// Draws the list of figures or tables. The number of an element is that at its place, not
// at the list. Needs context.
#let pm-draw-list(kind, captions, edges) = {
  let gaps = resolved.layout.toc.gaps
  let elements = query(figure.where(kind: kind)).filter(it => it.numbering != none)
  pm-draw("toc_title", edges, resolved.names.at("list_of_" + kind + "s"))
  for (i, (element, caption)) in elements.zip(captions).enumerate() {
    let place = element.location()
    let number = pm-format(
      resolved.numbering.at(kind).pattern, counter(heading).at(place),
      counter(figure.where(kind: kind)).at(place).last(), pm-appendix.at(place),
    )
    v(gaps.at(if i == 0 { "toc_title" } else { "toc_2" }).toc_2, weak: true)
    pm-draw(
      "toc_2", edges, number: resolved.names.at(kind) + " " + number, tail: pm-toc-tail(place), dest: place, caption,
    )
  }
}

// The place of every index term, by its number as a string. A table header that is repeated
// on the next pages repeats its marks, so the first place counts. Needs context.
#let pm-term-places() = {
  let places = (:)
  for it in query(<pm-idx>) {
    let number = str(it.value)
    if number not in places { places.insert(number, it.location()) }
  }
  places
}

// Draws the alphabetical index: the title, then for each entry its text and the numbers of
// its pages, each page once and without the title pages that are not counted. Needs context.
#let pm-draw-index(entries, edges) = {
  let gaps = resolved.layout.toc.gaps
  let places = pm-term-places()
  pm-draw("toc_title", edges, resolved.names.index)
  for (i, (text, terms)) in entries.enumerate() {
    // In the first layout pass no place is known.
    let pages = terms.map(n => places.at(str(n), default: none)).filter(place => place != none)
      .sorted(key: place => place.page()).dedup(key: place => place.page())
      .filter(place => pm-skipped-pages(place.page(), place.page()) == 0)
    v(gaps.at(if i == 0 { "toc_title" } else { "toc_2" }).toc_2, weak: true)
    pm-draw(
      "toc_2", edges, hang: resolved.layout.indent_step,
      text + pages.map(place => ", " + link(place, pm-page-number(place))).join(),
    )
  }
}

// Whether the document has citations. In the first layout pass none is known yet; it counts
// as one that has them, which saves a pass (spike/030-bibliography). Needs context.
#let pm-has-citations() = query(cite).len() > 0 or query(<pm-bibliography>).len() == 0

// Draws the bibliography: the title, then the list as one block, if there are citations.
// Typst draws the entries: numeric styles use the spacing of paragraphs between them, and
// author-date styles that of blocks. Needs context.
#let pm-draw-bibliography(body, edges) = {
  let gaps = resolved.layout.bibliography.gaps
  pm-draw("toc_title", edges, resolved.names.bibliography)
  if pm-has-citations() {
    v(gaps.title, weak: true)
    pm-block("bibliography", edges, {
      set par(spacing: gaps.entry)
      set block(spacing: gaps.entry)
      if resolved.styles.bibliography.underline { underline(body) } else { body }
    })
  }
}

// The arguments of `set page` for the named page layout; "default" is the document's own.
#let pm-page-layout(name) = {
  let layout = resolved.layout.page_layouts.at(name)
  (..layout.page, margin: layout.margins, columns: layout.columns)
}

// Applies the document-wide settings; used as `#show: pm-setup`.
#let pm-setup(body) = {
  // The header ends 30% of the top margin above the text area, and the footer
  // starts 30% of the bottom margin below it.
  set page(..pm-page-layout("default"), header-ascent: 30%, footer-descent: 30%)
  set columns(gutter: resolved.layout.column_gap) // also for the columns of a page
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
    set page(
      header: pm-running(resolved.layout.header, edges), footer: pm-running(resolved.layout.footer, edges),
    )
    show <pm-titlepage>: it => pm-draw-titlepage(edges, it.value)
    show <pm-note>: it => {
      let (n, body) = it.value
      [#metadata(n)<pm-note-place>]
      context {
        let first = query(<pm-note-place>).find(m => m.value == n)
        let me = query(selector(<pm-note-place>).before(here())).last(default: none)
        let l = label("pm-note-" + str(n))
        if first == none or me == none or first.location() == me.location() [#footnote(body)#l] else { footnote(l) }
      }
    }
    set footnote.entry(gap: 2pt, clearance: 6pt)
    show footnote.entry: it => {
      let loc = it.note.location()
      pm-draw-note(counter(footnote).at(loc).first(), it.note.body, edges, dest: loc)
    }
    show raw.where(block: false): it => { set text(font: resolved.styles.code.font.family, size: 1.25em, top-edge: edges.at(resolved.styles.code.font.family).top, bottom-edge: -edges.at(resolved.styles.code.font.family).bottom); it }
    show <pm-code>: it => {
      let (lang, base, markers, body) = it.value
      let al = pm-aligns.at(resolved.styles.code.align)
      show raw.where(block: true): set text(font: resolved.styles.code.font.family, size: 1.25em)
      pm-draw-element("code", edges, base, markers, raw(body, lang: lang, block: true, tab-size: 4, align: al))
    }
    show <pm-item>: it => {
      let (marker, markers, offset, body) = it.value
      pm-draw(
        "list_item", edges, offset: offset, number: marker,
        number-width: _ => pm-marker-width(markers), pinned: true, body,
      )
    }
    show heading: it => pm-draw(
      "h" + str(it.level), edges, offset: pm-heading-offset(it.level),
      number: pm-heading-prefix(
        it, if it.numbering != none { counter(heading).display(it.numbering) }, pm-appendix.get(),
      ),
      reserve: if pm-has-note(it.body) { pm-reserve(edges) } else if pm-repair == "reserve" { pm-reserve(edges) + pm-note-room },
      it.body,
    )
    show <pm-equation>: it => {
      let (numbered, label, base, markers, body) = it.value
      pm-draw-element("equation", edges, base, markers, {
        // Typst centres the formula, whatever the alignment around it is.
        show math.equation.where(block: true): set std.align(pm-aligns.at(resolved.styles.equation.align))
        set math.equation(numbering: if numbered { pm-element-number("equation") })
        // The rows of a formula have no text edges, so line_gap would be too
        // small between them. This is the gap that Typst uses.
        set par(leading: 0.65em)
        [#body#label]
      })
    }
    show <pm-table>: it => {
      let (aligns, header, rows, numbered, label, base, markers, caption) = it.value
      pm-draw-element("table", edges, base, markers, pm-native-figure(
        "table", "table", numbered, label, caption, pm-table-content(edges),
        pm-draw-table(aligns, header, rows, edges),
      ))
    }
    show <pm-toc>: pm-draw-toc(edges)
    show <pm-list>: it => {
      let (kind, captions) = it.value
      pm-draw-list(kind, captions, edges)
    }
    show <pm-term>: it => [#metadata(it.value)<pm-idx>]
    show <pm-index>: it => pm-draw-index(it.value, edges)
    show <pm-bibliography>: it => pm-draw-bibliography(it.value, edges)
    pm-container(edges, body)
  }
}
#let pm-note(n, body) = [#metadata((n, body))<pm-note>]
#let pm-code(lang, body, base: 0pt, markers: none) = [#metadata((lang, base, markers, body))<pm-code>]
