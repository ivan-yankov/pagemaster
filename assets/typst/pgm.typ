// The PageMaster library. pgm copies it to build/ next to the generated files;
// its only input is resolved.typ (doc 08).
#import "resolved.typ": resolved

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

// The space below a heading with a note that must be free on its page: gap, the one to the next
// block, and three lines of body (doc 08, How blocks are drawn).
#let pm-reserve(gap, edges) = {
  let s = resolved.styles.body
  let edge = edges.at(s.font.family)
  gap + 3 * (edge.top + edge.bottom).em * s.font.size + 2 * s.line_gap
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

// Keeps body on one page, also where a block with breakable: false does not: Typst does not
// move that out of the last column of a columns() that starts below the top of a page
// (spike/029-layouts). But a note in it can land on the page before its marker
// (spike/031-footnotes-code).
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
// inset and an outset, because a block in pad is not sticky (spike/028-titlepage). cell
// selects how the body is kept on one page: with pm-unbreakable, or as an unbreakable block.
// reserve is free space below the frame that belongs to the block.
#let pm-frame(
  style, start: 0pt, indent: 0pt, height: auto, breakable: auto, cell: false, reserve: 0pt, body,
) = {
  let s = resolved.styles.at(style)
  let (line, padding) = if s.kind == "box" { (s.border.width, s.padding) } else { (0pt, 0pt) }
  let keep = if breakable == auto { s.keep_together } else { not breakable }
  let frame = block.with(
    width: 100%, height: height, above: 0pt, below: 0pt, fill: s.font.background,
    stroke: if line > 0pt { line + black }, // a line of 0pt would be a hairline
    inset: (left: start + line + padding + indent, bottom: line + padding + reserve, rest: line + padding),
    outset: (left: -start - line / 2, bottom: -reserve - line / 2, rest: -line / 2),
  )
  if keep and cell and height == auto {
    block(width: 100%, above: 0pt, below: 0pt, sticky: s.keep_with_next, pm-unbreakable(frame(body)))
  } else { frame(sticky: s.keep_with_next, breakable: not keep, body) }
}

// A block of the named style with its body at offset. The frame of a box starts there
// too; that of a paragraph style starts at the left edge of the area. Without framed it
// has no frame and no keep flags. The other arguments are those of pm-frame.
#let pm-block(style, edges, offset: 0pt, framed: true, body, ..frame) = pm-styled(style, edges, {
  if not framed {
    block(width: 100%, above: 0pt, below: 0pt, inset: (left: offset), body)
  } else if resolved.styles.at(style).kind == "box" {
    pm-frame(style, start: offset, ..frame, body)
  } else {
    pm-frame(style, indent: offset, ..frame, body)
  }
})

// The sum of the margins of the page on two sides. Needs context.
#let pm-margins(a, b) = {
  let margin = page.margin // one value when all sides are equal
  if type(margin) == dictionary { (margin.at(a) + margin.at(b)).length } else { 2 * margin.length }
}

// The width of a column of the page. Typst does not see the lines of a block in layout(), so
// a block with a note cannot use the area of that. Needs context.
#let pm-page-column-width() = {
  let gaps = (page.columns - 1) * resolved.layout.column_gap
  (page.width - pm-margins("left", "right") - gaps) / page.columns
}

// Whether text in the named style needs a block. As a plain paragraph Typst sees its lines, and
// puts a note on the page of its marker (doc 08, How blocks are drawn). The offset is then an
// indent of the lines, which does nothing for align center and right.
#let pm-needs-block(style, offset, framed) = {
  let s = resolved.styles.at(style)
  let flags = s.kind == "box" or s.font.background != none or s.keep_with_next or s.keep_together
  framed and flags or offset != 0pt and s.align in ("center", "right")
}

// Words wider than the line (doc 08, section of the same name; D-72). The library finds them in a
// string with the characters of the content, and cuts and rebuilds the content by offsets in it.

// The functions of a sequence, of styled content such as text(weight: "bold")[x], of a space and
// of an escaped character such as \. have no names in Typst.
#let pm-sequence = [x#metadata(none)].func()
#let pm-restyle = text(red)[x].func()
#let pm-space = [ ].func()
#let pm-symbol = [\.].func()

// The content inside inline content, as an array, or none when it has nothing to look into.
#let pm-inside(it) = {
  let kind = it.func()
  if kind == pm-sequence { it.children }
  else if kind == pm-restyle { (it.child,) }
  else if kind == underline { (it.body,) }
}

// Puts body in the place of what pm-inside returns for it.
#let pm-refill(it, body) = {
  let kind = it.func()
  if kind == pm-restyle { pm-restyle(body, it.styles) } else if kind == underline { underline(body) } else { body }
}

// The text of an element that is only text, otherwise none. Raw text prints a tab as spaces up to the
// next even column, but other text prints nothing for it.
#let pm-string(it) = if it.func() in (text, pm-symbol, raw) {
  if it.func() != raw or "\t" not in it.text { return it.text }
  it.text.split("\t").reduce((start, part) => {
    start + " " * (2 - calc.rem(start.clusters().len(), 2)) + part
  })
}

// What stands in pm-text for a reference and for a citation: private characters.
#let pm-ref-char = "\u{e000}"
#let pm-cite-char = "\u{e001}"

// The characters of inline content. The mark of a footnote is a digit that stays with the text
// around it; a formula and all that is not known here is one U+FFFC.
#let pm-text(it) = {
  let inside = pm-inside(it)
  let kind = it.func()
  if inside != none { inside.map(pm-text).join(default: "") }
  else if kind in (text, pm-symbol, raw) { pm-string(it) }
  else if kind in (pm-space, linebreak) { " " }
  else if kind == smartquote { "\"" }
  else if kind in (super, link) or it.at("label", default: none) == <pm-note> { "\u{2060}1\u{2060}" }
  else if kind == metadata { "" }
  else if kind == ref { pm-ref-char }
  else if kind == cite { pm-cite-char }
  else { "\u{fffc}" }
}

// The part from..to of inline content.
#let pm-slice(it, from, to) = {
  let inside = pm-inside(it)
  let string = pm-string(it)
  if inside != none {
    let start = 0
    let parts = for child in inside {
      let end = start + pm-text(child).len()
      if start < to and end > from { (pm-slice(child, from - start, to - start),) }
      start = end
    }
    pm-refill(it, if parts != none { parts.join() })
  } else if string != none {
    let part = string.slice(calc.max(from, 0), calc.min(to, string.len()))
    if it.func() == raw { raw(part) } else { part }
  } else { it }
}

// The size of inline content in lines of the given width, broken by Typst alone. Typst finds the
// text of a measured citation by the same group of citations in the document, and stops when there
// is none, so body must have the whole group. Needs context.
#let pm-measure-lines(width, body) = measure(width: width, {
  set par(justify: false, linebreaks: "simple")
  body
})

// Text that is wider than its line by no more than this counts as fitting.
#let pm-rounding = 0.0001pt

// Whether something in inline content is wider than a line of the given width, although Typst
// breaks where it can. The size that measure() returns is never wider than the area, so the area
// is a bit wider than the line. Needs context.
#let pm-overflows(width, body) = pm-measure-lines(width + 2 * pm-rounding, body).width > width + pm-rounding

// The places in a text where Typst can break a line by itself, as offsets. In lines of no width,
// the start of the text has one line more from the character after such a place on. A reference
// or citation is like a digit here. Needs context.
#let pm-own-breaks(string) = {
  let chars = string.clusters()
  let printed = string.replace(regex("[" + pm-ref-char + pm-cite-char + "]"), "1").clusters()
  let lines(count) = int(calc.round(pm-measure-lines(0pt, {
    set text(size: 1pt, top-edge: 1em, bottom-edge: 0em)
    set par(leading: 0pt)
    printed.slice(0, count).join()
  }).height.pt()))
  // The places after the first low characters and before the last of high. a and b are the lines
  // of so many characters.
  let find(low, high, a, b) = {
    if a >= b { return () }
    // In a long part of an address with letters and digits, one character can give a place after
    // each of the characters before it.
    if high - low == 1 { return range(calc.max(1, low - (b - a) + 1), low + 1) }
    let middle = calc.quo(low + high, 2)
    let m = lines(middle)
    find(low, middle, a, m) + find(middle, high, m, b)
  }
  find(1, chars.len(), lines(1), lines(chars.len())).map(count => chars.slice(0, count).join().len())
}

// The runs of characters in which Typst does not break everywhere: without white space, except
// no-break spaces and those at a bracket or punctuation mark that stays with the word next to
// it or before a citation, and without two ideographs side by side. Typst joins citations with
// spaces between them to one group, and prints no space before one that is superscript. A line
// cannot start with small kana, so they are not among the ideographs.
#let pm-run = {
  let space = "[ \t\n\u{1680}\u{2000}-\u{2006}\u{2008}-\u{200b}\u{205f}\u{3000}]+"
  let kana = "ぁぃぅぇぉっゃゅょゎァィゥェォッャュョヮヵヶ"
  let ideograph = "[\p{Han}\p{Hiragana}\p{Katakana}&&[^" + kana + "]]"
  let other = "[^" + space.slice(1, -2) + "\p{Han}\p{Hiragana}\p{Katakana}]|[" + kana + "]"
  let others = "(?:" + space + pm-cite-char + "|[(\[{]" + space + "|" + space + "[)\]},.:;!?/]|" + other + ")+"
  regex(ideograph + "?" + others + "(?:" + ideograph + others + ")*" + ideograph + "?")
}

// Whether the offset place in string is next to a formula, reference or citation.
#let pm-at-object(string, place) = {
  let pair = string.slice(0, place).last() + string.slice(place).first()
  pair.contains(regex("[\u{fffc}" + pm-ref-char + pm-cite-char + "]"))
}

// Whether the offset place in string is between two citations of a group.
#let pm-in-group(string, place) = {
  string.slice(place).starts-with(pm-cite-char) and string.slice(0, place).trim().ends-with(pm-cite-char)
}

// The words of inline content that must break: from and to are offsets in pm-text(body). loose:
// the word is wider than width. Typst does not always break where pm-own-breaks says next to a
// formula, reference or citation, so the words around one count as one word when all of them fit
// alone, but not together. A break changes how Typst reads the rest of an address, so the
// words after a loose one, up to the next space, are in the result too, with after-loose. Needs
// the context of the text style of body.
#let pm-wide-words(width, body) = {
  let string = pm-text(body)
  // No character is wider than 2em, so nearly all texts need no measure(). Bytes are quick to
  // count, and there are at least as many as characters. A reference or citation can be of any width.
  let known = not string.contains(pm-ref-char) and not string.contains(pm-cite-char)
  let enough = if known { width / (2 * text.size.to-absolute()) } else { 0 }
  if calc.max(..string.split(" ").map(str.len)) <= enough or not pm-overflows(width, body) { return () }
  let words = ()
  for run in string.matches(pm-run) {
    if run.text.len() <= enough or not pm-overflows(width, pm-slice(body, run.start, run.end)) { continue }
    let own = pm-own-breaks(run.text).filter(i => not pm-in-group(run.text, i))
    let sure = own.filter(i => not pm-at-object(run.text, i))
    let edges(places) = (0, ..places, run.text.len()).map(i => run.start + i).windows(2)
    let wide((from, to)) = to - from > enough and pm-overflows(width, pm-slice(body, from, to))
    let after-loose = false
    for joined in edges(sure) {
      let parts = edges(own).filter(((from, to)) => from >= joined.first() and to <= joined.last())
      let loose = (false,) * parts.len()
      // In an address Typst breaks before a formula or not, depending on the text before it.
      let in-address = parts.len() > 1 and not after-loose
      if sure.len() == 0 or wide(joined) or in-address and wide((run.start, joined.last())) {
        if parts.len() > 1 { loose = parts.map(wide) }
        if true not in loose { (parts, loose) = ((joined,), (true,)) }
      }
      for ((from, to), loose) in parts.zip(loose) {
        if loose or after-loose { words.push((from: from, to: to, loose: loose, after-loose: after-loose)) }
        after-loose = after-loose or loose
      }
    }
  }
  words
}

// An empty box is a place where Typst can break a line. It adds nothing to the text of the PDF.
#let pm-break = box()

// There is no break next to these: quotation marks, whose form depends on their neighbours, and
// the mark of a footnote.
#let pm-tight-class = "[\"'“”„‟‘’‚‛«»‹›\u{2060}]"
#let pm-tight = regex(pm-tight-class)
#let pm-tight-joined = regex("\u{0}*(" + pm-tight-class + ")\u{0}*")

// Text with a break between its characters.
#let pm-loose(text) = {
  let joined = text.clusters().join("\u{0}").replace(pm-tight-joined, it => it.captures.first())
  joined.split("\u{0}").join(pm-break)
}

// Whether there can be a break in string at the offset place: not before a combining mark or
// a space, and not in a group of citations or after the space before it.
#let pm-can-break(string, place) = {
  let (before, after) = (string.slice(0, place).last(), string.slice(place).first())
  let pair = before + after
  let in-cites = after == pm-cite-char and before in (" ", pm-cite-char)
  after != " " and pair.clusters().len() == 2 and not pair.contains(pm-tight) and not in-cites
}

// Inline content with the breaks for words, the result of pm-wide-words. all is pm-text of the
// whole content, and start the offset of it in all.
#let pm-add-breaks(it, all, words, start: 0) = {
  let inside = pm-inside(it)
  if inside != none {
    let start = start
    let parts = for child in inside {
      (pm-add-breaks(child, all, words, start: start),)
      start += pm-text(child).len()
    }
    return pm-refill(it, if parts != none { parts.join() })
  }
  // The break before the character at the offset place, if there is one.
  let break-before(word, place) = {
    let breaks = if place > word.from { word.loose } else { word.after-loose }
    if breaks and pm-can-break(all, place) { pm-break }
  }
  let string = pm-string(it)
  let end = start + pm-text(it).len()
  let words = words.filter(word => word.from < end and word.to > start)
  if words.len() == 0 { return it }
  if string == none { return break-before(words.first(), start) + it }
  let done = start
  let parts = for word in words {
    let (from, to) = (calc.max(word.from, start), calc.min(word.to, end))
    all.slice(done, from)
    break-before(word, from)
    if word.loose { pm-loose(all.slice(from, to)) } else { all.slice(from, to) }
    done = to
  }
  parts += all.slice(done, end)
  if it.func() != raw { return parts }
  // It stays one raw element, so that the tagged PDF has one Code.
  show raw: _ => parts
  raw(it.text)
}

// Inline content in which every word wider than width can break after any of its characters.
// Without such a word it is body itself. Needs the context of the text style of body.
#let pm-fit(width, body) = {
  let body = [#body]
  let words = pm-wide-words(width, body)
  if words.len() == 0 { body } else { pm-add-breaks(body, pm-text(body), words) }
}

// Draws text with the properties of the named style, as a plain paragraph where that is
// possible, otherwise as a block. The text starts at offset; indent adds a
// first-line indent of one tab_size. A number (none: no number) stands before
// the text, in a box of the width that number-width returns for it; the other
// lines start at the text of the first one (doc 05, INV-NUM-7). With align center
// or right, the number is aligned together with the text, and there is no hanging
// indent; with pinned, the number stays at offset, and all lines are aligned
// between the end of its box and the right edge. hang is the indent of the other lines of a
// text without a number, when it is not aligned center or right. tail ends the last line, see
// pm-add-tail. dest makes the text a link; the link is inside the paragraph,
// because around a block it breaks the sticky rule of the block before it. noted tells
// that the text has a note. A plain paragraph then allows a single line at the start or the end
// of a page: Typst keeps two lines together only after it has placed the note of the first one,
// so the lines would move to the next page without their note. after-kept tells
// that the block before has keep_with_next: a plain paragraph with a note could leave it
// alone on its page. reserve, if not none, keeps the text in one piece with that much space
// below it, which v() then takes back: so a sticky block with a note moves to the next page
// together with the note. framed, breakable and cell are those of pm-block. area returns the width
// of the area; words that are wider than their line then break. With none they stick out.
#let pm-draw(
  style, edges, offset: 0pt, indent: false, number: none, number-width: pm-number-width,
  pinned: false, hang: 0pt, tail: none, dest: none, noted: false, after-kept: false, reserve: none,
  framed: true, breakable: auto, cell: false, area: none, body,
) = {
  let s = resolved.styles.at(style)
  let at-start = s.align in ("left", "justify")
  let hanging(hang) = if at-start or pinned { hang } else { 0pt }
  // Without the number, which is not a part of the first word.
  let fitted(hang, body) = if area == none { body } else {
    let outside = offset + hanging(hang) + if framed { 2 * pm-frame-inset(style) } else { 0pt }
    context pm-fit(area() - outside, body)
  }
  let plain = (
    tail == none and breakable == auto and reserve == none and not after-kept
      and not pm-needs-block(style, offset, framed)
  )
  let shift = if plain { offset } else { 0pt }
  let paragraph(hang, body) = {
    let body = if s.underline { underline(body) } else { body }
    par(
      first-line-indent: (amount: shift + if indent { s.tab_size } else { 0pt }, all: true),
      hanging-indent: shift + hanging(hang),
      if dest == none { body } else { link(dest, body) },
    )
  }
  // The number is measured in the text style of the block.
  let numbered(body) = if number == none { paragraph(hang, fitted(hang, body)) } else {
    context {
      let width = number-width(number)
      // start stands before the box; shift moves the number to the left.
      let line(start: none, shift: 0pt) = paragraph(width, [#start#box(
        width: width, { set std.align(left); move(dx: -shift, number) },
      )#fitted(width, body)])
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
  if plain {
    return pm-styled(style, edges, {
      set text(costs: (widow: 0%, orphan: 0%)) if noted
      numbered(body)
    })
  }
  if reserve != none {
    let kept = pm-block(style, edges, offset: offset, breakable: false, reserve: reserve, numbered(body))
    return kept + v(-reserve)
  }
  let frame = (offset: offset, framed: framed, breakable: breakable, cell: cell)
  pm-block(style, edges, ..frame, if tail == none { numbered(body) } else {
    layout(size => {
      // Without justification a line breaks only where the next word does not fit.
      let height(body) = measure(width: size.width, { set par(justify: false); numbered(body) }).height
      numbered(pm-add-tail(body, tail, s.align == "justify", height))
    })
  })
}

// Arguments of the blocks below that the emitter computes, most of them from the neighbours
// (doc 08, How blocks are drawn). noted: the text has a footnote. after-kept: a block with keep_with_next stands directly
// before, or the block is the first one of a .columns div. cell: how keep_together works, see
// pm-frame.

// A paragraph of the named style that starts at base, the offset of its scope;
// indent adds a first-line indent of one tab_size. The show rule in pm-container
// draws it, because the edges are known only there (spike/023-block-styles).
#let pm-p(style, base: 0pt, indent: false, noted: false, after-kept: false, cell: false, body) = [#metadata((
  style, base, indent, noted, after-kept, cell, body,
))<pm-p>]

// A list item in the style list_item: its marker at offset, then the text. markers
// are all markers of the list, for the common start of the texts. An empty body
// draws the marker alone.
#let pm-item(marker, markers, offset, noted: false, after-kept: false, cell: false, body) = [#metadata((
  marker, markers, offset, noted, after-kept, cell, body,
))<pm-item>]

// A footnote. number identifies the note; the one that is printed comes from Typst. The show
// rule in pm-setup draws it, except where the note is hidden, as in the table of contents.
#let pm-note(number, body) = [#metadata((number, body))<pm-note>]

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
// directly, here and below (INV-BE-4). reserve is for a heading with a note: the gap to the
// next block, see pm-reserve; false when a page break follows: the heading is then in one piece
// without a reserve (spike/069-page-starts). The supplement, which is never printed, carries reserve and cell
// to the show rule.
#let pm-heading(level, numbered: true, label: none, reserve: none, cell: false, body) = {
  if numbered and level == 1 { pm-reset-elements() }
  [#heading(
    level: level, numbering: if numbered { pm-heading-number }, supplement: metadata((reserve, cell)), body,
  )#label]
}

// The number of a heading as it is drawn, also in the table of contents: a
// level-1 heading of an appendix has the locale word before it. appendix tells
// whether the heading is in the appendix.
#let pm-heading-prefix(it, number, appendix) = if it.numbering != none {
  if it.level == 1 and appendix { resolved.names.appendix + " " }
  number
}

// The values of reserve and cell of pm-heading. A native heading that pm-heading did not make
// has the defaults.
#let pm-heading-arguments(it) = {
  if type(it.supplement) == content { it.supplement.at("value", default: (none, false)) } else { (none, false) }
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
#let pm-equation(numbered: true, label: none, base: 0pt, markers: none, cell: false, body) = [#metadata((
  numbered, label, base, markers, cell, body,
))<pm-equation>]

// A figure or scheme, as kind says. body is the image in its natural size; width
// is a length or a ratio of the area, auto for the natural one. whole: the figure is one
// unbreakable block, whatever its style says, because its caption has a note.
#let pm-figure(
  kind, width: auto, numbered: true, label: none, base: 0pt, markers: none, whole: false, cell: false,
  caption: none, body,
) = [#metadata((
  kind, width, numbered, label, base, markers, whole, cell, caption, body,
))<pm-figure>]

// A table. aligns has the alignment of every column, auto for that of the style;
// header is an array of cells, rows an array of such arrays.
#let pm-table(
  aligns, header, rows, numbered: true, label: none, base: 0pt, markers: none, cell: false, caption: none,
) = [#metadata((
  aligns, header, rows, numbered, label, base, markers, cell, caption,
))<pm-table>]

// A code block. text has no tabs; lang is a language that Typst knows, or none.
#let pm-code(text, lang: none, base: 0pt, markers: none, cell: false) = [#metadata((
  text, lang, base, markers, cell,
))<pm-code>]

// A fenced div of the named style. body is its blocks.
#let pm-box(style, base: 0pt, markers: none, cell: false, body) = [#metadata((
  style, base, markers, cell, body,
))<pm-box>]

// A block quote: a fenced div of style quote, one indent_step further to the right.
#let pm-quote(base: 0pt, markers: none, cell: false, body) = pm-box(
  "quote", base: base + resolved.layout.indent_step, markers: markers, cell: cell, body,
)

// A title page. The emitter writes the page breaks around it.
#let pm-titlepage(body) = [#metadata(body)<pm-titlepage>]

// Returns draw(offset) with the offset of an element: base, or the text of the list
// item when there are markers.
#let pm-at-offset(edges, base, markers, draw) = if markers == none { draw(base) } else {
  // The markers are measured in the text style of the items.
  pm-styled("list_item", edges, context draw(base + pm-marker-width(markers)))
}

// Draws an element in a block of the named style. breakable and cell are those of pm-block.
#let pm-draw-element(style, edges, base, markers, breakable: auto, cell: false, body) = pm-at-offset(
  edges, base, markers,
  offset => pm-block(style, edges, offset: offset, breakable: breakable, cell: cell, body),
)

// Draws a paragraph from the metadata of pm-p. area is that of pm-container, here and below;
// framed is that of pm-block.
#let pm-draw-p(it, edges, area, framed: true) = {
  let (style, base, indent, noted, after-kept, cell, body) = it.value
  pm-draw(
    style, edges, offset: base, indent: indent, framed: framed, noted: noted, after-kept: after-kept,
    cell: cell, area: area, body,
  )
}

// Draws a list item from the metadata of pm-item.
#let pm-draw-item(it, edges, area) = {
  let (marker, markers, offset, noted, after-kept, cell, body) = it.value
  pm-draw(
    "list_item", edges, offset: offset, number: marker,
    number-width: _ => pm-marker-width(markers), pinned: true,
    noted: noted, after-kept: after-kept, cell: cell, area: area, body,
  )
}

// Draws a footnote below the text: its number, a link to the marker at dest, then body.
// Typst gives it the width of a column of the page.
#let pm-draw-note(number, body, edges, dest: none) = {
  let mark = super(numbering("1", number))
  pm-draw("footnote", edges, area: pm-page-column-width, if dest == none { mark } else { link(dest, mark) } + body)
}

// The native footnote of a marker. A repeated table header repeats its markers: only the first
// one makes the note, and the others refer to it. Needs context.
#let pm-native-note(number, body) = {
  let label = label("pm-note-" + str(number))
  let same = query(selector(<pm-note-mark>).before(here())).filter(it => it.value == number)
  if same.len() > 1 { footnote(label) } else [#footnote(body)#label]
}

// Draws the caption of a native figure: word, number, separator and text, or only
// the text without a number (doc 05, Captions). Needs the context of the figure.
// breakable is that of pm-block.
#let pm-draw-caption(it, edges, area, breakable: auto) = {
  let text = if it.caption != none { it.caption.body }
  let number = if it.numbering != none {
    resolved.names.at(it.kind) + " " + counter(figure.where(kind: it.kind)).display(it.numbering)
    if text != none { resolved.numbering.at(it.kind).caption_sep }
  }
  if number != none or text != none {
    pm-draw("caption", edges, breakable: breakable, cell: true, area: area, number + text)
  }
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
#let pm-table-content(edges, area) = it => {
  let caption = pm-draw-caption(it, edges, area)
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
#let pm-page-body-height() = page.height - pm-margins("top", "bottom")

// Draws the content of a figure or scheme: the image, then the caption. An image
// that is too high for one page with its caption is reduced. A caption that is too
// long for one page breaks, and the figure with it, whatever the styles say; the
// image then has the size it has alone on a page (doc 03, Figures). inset is the
// distance from the edges of the text area to the figure, in the boxes around it. With whole
// the block around the content keeps it together.
#let pm-figure-content(width, inset, edges, whole) = it => layout(area => {
  let height = pm-page-body-height() - 2 * inset
  let caption(breakable: auto) = {
    let caption = pm-draw-caption(it, edges, () => area.width, breakable: breakable)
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
  if fits and not whole and resolved.styles.figure.keep_together { pm-unbreakable(content) } else { content }
})

// The grid of a table of the given width. The look is fixed (doc 05, Captions). Typst centres a
// line on the edge of the frame, so half a line of padding keeps it inside. Needs context.
#let pm-table-grid(aligns, header, rows, edges, width) = {
  let line = 0.5pt
  let inset = 5pt
  // Typst makes a column as wide as its longest text, or at least as wide as an equal share. So
  // only a table with a word wider than that needs layout(), which gives the width of a cell.
  let share = (width - line) / aligns.len() - 2 * inset
  let fits(style, cells) = measure(pm-styled(style, edges, context {
    if pm-overflows(share, cells.join(linebreak())) { box(width: 1pt) }
  })).width == 0pt
  let all-fit = fits("table_header", header) and fits("table_cell", rows.flatten())
  let row(style, cells) = {
    let s = resolved.styles.at(style)
    let draw(body) = if s.underline { underline(body) } else { body }
    cells.zip(aligns).map(((body, align)) => table.cell(
      align: pm-aligns.at(if align == auto { s.align } else { align }) + pm-valigns.at(s.valign),
      fill: s.font.background,
      pm-styled(style, edges, align: align, if all-fit { draw(body) } else {
        layout(size => draw(pm-fit(size.width, body)))
      }),
    ))
  }
  pad(line / 2, table(
    columns: aligns.len(), stroke: line, inset: inset,
    table.header(..row("table_header", header)),
    ..rows.map(cells => row("table_cell", cells)).flatten(),
  ))
}

// Draws a table from the metadata of pm-table.
#let pm-draw-table(it, edges, area) = {
  let (aligns, header, rows, numbered, label, base, markers, cell, caption) = it.value
  pm-at-offset(edges, base, markers, offset => {
    let width() = area() - offset - 2 * pm-frame-inset("table")
    pm-block("table", edges, offset: offset, cell: cell, pm-native-figure(
      "table", "table", numbered, label, caption, pm-table-content(edges, width),
      context pm-table-grid(aligns, header, rows, edges, width()),
    ))
  })
}

// Draws a figure or scheme from the metadata of pm-figure. inset is that of
// pm-container.
#let pm-draw-figure(it, edges, inset) = {
  let (kind, width, numbered, label, base, markers, whole, cell, caption, body) = it.value
  let frame = pm-frame-inset("figure")
  let inset = inset + frame
  // Without whole the content decides about page breaks, because it knows the page height.
  let draw(whole) = pm-draw-element("figure", edges, base, markers, breakable: not whole, pm-native-figure(
    kind, "figure", numbered, label, caption, pm-figure-content(width, inset, edges, whole), body,
  ))
  if not whole { return draw(false) }
  // A long caption must be able to break.
  context {
    let area = pm-page-column-width() - base - 2 * frame
    draw(measure(width: area, pm-draw("caption", edges, area: () => area, caption)).height < pm-page-body-height() / 2)
  }
}

// Draws the blocks in body whose look depends on the container around them. style is that of
// the div, or none for the document. Its frame and keep flags are those of its paragraphs
// too, so they are not applied again (doc 04, Spacing model). inset is the distance from
// the edges of the text area to the content of the div. area returns the width of the area for
// the blocks; it is a function, because the page layout can change in the document. Both are
// handed down in show rules, because measure() does not see the updates of a state
// (spike/029-layouts).
#let pm-container(style: none, inset: 0pt, area: pm-page-column-width, edges, body) = {
  show <pm-p>: it => pm-draw-p(it, edges, area, framed: style == none)
  show <pm-item>: it => pm-draw-item(it, edges, area)
  show <pm-table>: it => pm-draw-table(it, edges, area)
  show <pm-figure>: it => pm-draw-figure(it, edges, inset)
  show <pm-box>: it => {
    let (style, base, markers, cell, body) = it.value
    let frame = pm-frame-inset(style)
    pm-at-offset(edges, base, markers, offset => pm-frame(
      style, start: offset, cell: cell,
      pm-container(style: style, inset: inset + frame, area: () => area() - offset - 2 * frame, edges, body),
    ))
  }
  // Columns are a container with a narrower area. The label tells the rules of the containers
  // outside, which see the columns after this one, that they are done.
  show columns: it => if it.at("label", default: none) == <pm-columns> { it } else {
    let column() = (area() - (it.count - 1) * resolved.layout.column_gap) / it.count
    pm-container(
      style: style, inset: inset, area: column, edges,
      [#columns(it.count, gutter: it.gutter, it.body)<pm-columns>],
    )
  }
  body
}

// The texts of the notes in content, also in the metadata of the blocks above.
#let pm-notes(it) = {
  if type(it) == array { return it.map(pm-notes).join(default: ()) }
  if type(it) != content { return () }
  if it.at("label", default: none) == <pm-note> { return (it.value.last(),) }
  pm-notes(it.fields().values())
}

// The height that notes take from a text area of the given width, with the gaps above them. The
// separator has no height. Needs context.
#let pm-notes-height(notes, width, edges) = {
  if notes.len() == 0 { return 0pt }
  let before = counter(footnote).get().first()
  let heights = notes.enumerate(start: before + 1).map(((number, body)) => (
    measure(width: width, pm-draw-note(number, body, edges)).height + footnote.entry.gap
  ))
  footnote.entry.clearance + heights.sum()
}

// Draws a title page on an empty page: a box as high as the page body, or as the space above
// the notes, with the content placed by valign. Content that does not fit continues on the
// next pages; with notes it then has no box, because Typst loses lines of a box that breaks
// and has a long note (spike/031-footnotes-code/lost.typ). It is not drawn in layout(),
// because there Typst does not see the notes. The marks tell on which pages the title page is.
#let pm-draw-titlepage(edges, body) = context {
  let mark = [#metadata(none)<pm-titlepage-mark>]
  let frame(height, body) = pm-frame("titlepage", height: height, cell: true, body)
  let notes = pm-notes(body)
  let inset = pm-frame-inset("titlepage")
  let area() = pm-page-column-width() - 2 * inset
  let body = pm-container(style: "titlepage", inset: inset, area: area, edges, body)
  let width = pm-page-column-width()
  let height = pm-page-body-height() - pm-notes-height(notes, width, edges)
  // measure() returns at most the height that it gets. So the free height below the
  // content is carried out as a width (spike/028-titlepage).
  let free = if height > 0pt {
    measure(height: height, {
      block(width: width, frame(auto, body))
      block(height: 1fr, layout(rest => block(width: width + rest.height)))
    }).width - width
  } else { 0pt }
  let content = mark + body + mark
  // Content that does not fit can leave a rounding rest instead of 0pt. Less than 0.01pt is
  // no free space; the box is then as high as its content, which looks the same.
  if free > 0.01pt {
    frame(1fr, std.align(pm-valigns.at(resolved.styles.titlepage.valign), content))
  } else if notes.len() > 0 { content } else { frame(auto, content) }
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

// The text of {chapter}: the first chapter title that starts on the page, else the last one
// before it (doc 06). A chapter title is a level-1 heading or the title of a directive, see
// pm-draw-title. Typst can put the metadata <pm-chapter> after a heading on the next page
// (spike/027-page-sections), so the page is that of the heading. The metadata <pm-title>
// stands in the title itself, so the page is its own. Needs context.
#let pm-chapter() = {
  let current = here().page()
  let start = 1
  let chapter = none
  for it in query(heading.where(level: 1).or(<pm-chapter>).or(<pm-title>)) {
    let is-heading = it.func() == heading
    if is-heading or it.label == <pm-title> { start = it.location().page() }
    if not is-heading and start <= current {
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

// The lists below keep the blocks of keep_together in a cell, as in a .columns div: they have no
// notes, and the title before the first entry has keep_with_next.

// Draws the title of a directive, for example of {toc}. It is not a heading, but it sets
// {chapter} (doc 06, D-69): the metadata is in the paragraph of the title, before the text, so
// it is always on the page of its first line. An empty title prints nothing and does not count.
#let pm-draw-title(title, edges) = pm-draw("toc_title", edges, cell: true, {
  if title != "" [#metadata(title)<pm-title>]
  title
})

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
      style, edges, cell: true, offset: pm-heading-offset(it.level),
      number: pm-heading-prefix(it.element, it.prefix(), pm-appendix.at(place)),
      tail: pm-toc-tail(place), dest: place, it.body(),
    )
  }
  pm-draw-title(resolved.names.contents, edges)
  outline(title: none, depth: toc.depth, indent: 0pt)
}

// Draws the list of figures or tables. The number of an element is that at its place, not
// at the list. Needs context.
#let pm-draw-list(kind, captions, edges) = {
  let gaps = resolved.layout.toc.gaps
  let elements = query(figure.where(kind: kind)).filter(it => it.numbering != none)
  pm-draw-title(resolved.names.at("list_of_" + kind + "s"), edges)
  for (i, (element, caption)) in elements.zip(captions).enumerate() {
    let place = element.location()
    let number = pm-format(
      resolved.numbering.at(kind).pattern, counter(heading).at(place),
      counter(figure.where(kind: kind)).at(place).last(), pm-appendix.at(place),
    )
    v(gaps.at(if i == 0 { "toc_title" } else { "toc_2" }).toc_2, weak: true)
    pm-draw(
      "toc_2", edges, cell: true, number: resolved.names.at(kind) + " " + number,
      tail: pm-toc-tail(place), dest: place, caption,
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
  pm-draw-title(resolved.names.index, edges)
  for (i, (text, terms)) in entries.enumerate() {
    // In the first layout pass no place is known.
    let pages = terms.map(n => places.at(str(n), default: none)).filter(place => place != none)
      .sorted(key: place => place.page()).dedup(key: place => place.page())
      .filter(place => pm-skipped-pages(place.page(), place.page()) == 0)
    v(gaps.at(if i == 0 { "toc_title" } else { "toc_2" }).toc_2, weak: true)
    pm-draw(
      "toc_2", edges, cell: true, hang: resolved.layout.indent_step,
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
  pm-draw-title(resolved.names.bibliography, edges)
  if pm-has-citations() {
    v(gaps.title, weak: true)
    pm-block("bibliography", edges, cell: true, {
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
    // The gaps of Typst around the separator and between notes (INV-BE-3).
    set footnote.entry(clearance: resolved.footnote.gaps.body, gap: resolved.footnote.gaps.footnote)
    show footnote.entry: it => {
      let place = it.note.location()
      pm-draw-note(counter(footnote).at(place).first(), it.note.body, edges, dest: place)
    }
    show <pm-note>: it => {
      let (number, body) = it.value
      [#metadata(number)<pm-note-mark>] + context pm-native-note(number, body)
    }
    // Code has its own font with the edges of it; 1.25em cancels the 0.8em of Typst.
    let code = resolved.styles.code.font.family
    show raw: set text(
      font: code, size: 1.25em, top-edge: edges.at(code).top, bottom-edge: -edges.at(code).bottom,
    )
    show <pm-code>: it => {
      let (text, lang, base, markers, cell) = it.value
      let align = pm-aligns.at(resolved.styles.code.align)
      pm-draw-element("code", edges, base, markers, cell: cell, raw(text, lang: lang, block: true, align: align))
    }
    show <pm-titlepage>: it => pm-draw-titlepage(edges, it.value)
    show heading: it => {
      let (reserve, cell) = pm-heading-arguments(it)
      pm-draw(
        "h" + str(it.level), edges, offset: pm-heading-offset(it.level),
        number: pm-heading-prefix(
          it, if it.numbering != none { counter(heading).display(it.numbering) }, pm-appendix.get(),
        ),
        reserve: if reserve == false { 0pt } else if reserve != none { pm-reserve(reserve, edges) }, cell: cell, it.body,
      )
    }
    show <pm-equation>: it => {
      let (numbered, label, base, markers, cell, body) = it.value
      pm-draw-element("equation", edges, base, markers, cell: cell, {
        // Typst centres the formula, whatever the alignment around it is.
        show math.equation.where(block: true): set std.align(pm-aligns.at(resolved.styles.equation.align))
        set math.equation(numbering: if numbered { pm-element-number("equation") })
        // The rows of a formula have no text edges, so line_gap would be too
        // small between them. This is the gap that Typst uses.
        set par(leading: 0.65em)
        [#body#label]
      })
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
