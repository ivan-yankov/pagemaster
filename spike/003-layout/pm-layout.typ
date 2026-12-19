// Spike 003: minimal stand-in for the layout part of assets/typst/pgm.typ
// (lists, body paragraphs in a scope, headings). Layout model of
// docs/design/05-numbering-and-lists.md:
//
//   marker_x(k) = base + (k-1) * indent_step
//   text_x(k)   = marker_x(k) + max(marker_min_width, measured(marker) + gap)
//
// Go knows base, k and the marker strings of a list level (it numbers
// list items itself); Typst measures the marker widths at layout time.
//
// Primitives: pad(left: marker_x) moves the whole block; inside,
// par(hanging-indent: H, first-line-indent: 0pt) indents every line but
// the first by H; the first line starts with box(width: H)[marker], so the
// text on the first line also starts at H. All offsets are absolute
// lengths (pt).
#import "pm-probe.typ": mark

// Width that the marker column of one list level takes: the widest
// marker of the level + gap, at least min-width (INV-NUM-8). Needs context
// (measure uses the text style active where it is called).
#let pm-marker-col(markers, gap, min-width) = {
  let w = calc.max(..markers.map(m => measure(m).width))
  (col: calc.max(min-width, w + gap), widest: w, wide: w + gap > min-width)
}

// One list item. markers: all markers of the item's level in this list
// (Go emits the same array on every item of the level); marker: this one.
// id is instrumentation only.
#let pm-item(id, base: 0pt, level: 1, step: 0pt, gap: 0pt, min-width: 0pt,
             markers: (), marker: "", body) = context {
  let mx = base + (level - 1) * step
  let c = pm-marker-col(markers, gap, min-width)
  if c.wide {
    // W-NUM-WIDE cannot be raised by Typst; record it for `pgm` to query.
    [#metadata((id: id, widest: c.widest, col: c.col))<pm-w-num-wide>]
  }
  pad(left: mx, par(first-line-indent: 0pt, hanging-indent: c.col,
    [#box(width: c.col)[#mark(id + "/m")#marker]#body]))
}

// A body paragraph in a scope: starts at base; tab adds a first-line indent
// (INV-NUM-9). all: true so it applies also to the first paragraph after a
// heading or a list item.
#let pm-body(base: 0pt, tab: none, body) = pad(left: base,
  par(hanging-indent: 0pt, first-line-indent: (amount: if tab == none { 0pt } else { tab }, all: true), body))

// Heading show rule. The heading number is Typst-native (counter(heading),
// spike 002); its width is measured in the heading's own text style.
// marker_x = (level-1) * step; H = max(min-width, measured(number) + gap).
#let pm-heading-show(step: 0pt, gap: 0pt, min-width: 0pt, sizes: (16pt, 13pt, 11pt), it) = {
  let k = it.level
  set text(size: sizes.at(k - 1, default: sizes.last()), weight: "bold")
  block(above: 0pt, below: 0pt, sticky: true, context {
    let num = counter(heading).display(it.numbering)
    let w = measure(num).width
    let col = calc.max(min-width, w + gap)
    [#metadata((level: k, num: num, width: w, col: col))<pm-heading-num>]
    pad(left: (k - 1) * step, par(first-line-indent: 0pt, hanging-indent: col, justify: false,
      [#box(width: col)[#mark("h:" + num + "/m")#num]#it.body]))
  })
}
