// The method of spike 066: break only the words that are wider than the line. Used by lib/pgm-fix.typ,
// which make-fix.py makes from assets/typst/pgm.typ, and by the .typ files of the spike.

// An empty box is a place where Typst can break a line. It has no glyph, so it adds nothing to the text
// of the PDF, and it does not need a font.
#let pm-break = box()

// The functions of a sequence and of styled content, such as text(weight: "bold")[x]. They have no
// names in Typst.
#let pm-sequence = [x#metadata(none)].func()
#let pm-restyle = text(red)[x].func()
// An escaped character, such as \. or \/, is a symbol and not a text.
#let pm-symbol = [\.].func()

// The parts of inline content that pm-chars and pm-cut look into. All other content is one part.
#let pm-inline-kind(it) = {
  let f = it.func()
  if f == pm-sequence { "sequence" } else if f == pm-restyle { "styled" } else if f in (text, pm-symbol) { "text" }
  else if f == raw { "raw" } else if f == [ ].func() { "space" } else if f == linebreak { "space" }
  else if f == underline { "underline" } else if f == smartquote { "quote" }
  else if f in (super, link) { "mark" }
  else if f == metadata { if it.at("label", default: none) == <pm-note> { "mark" } else { "nothing" } }
  else { "object" }
}

// White space where Typst can break a line; not the no-break spaces U+00A0, U+2007 and U+202F.
// A regex is a constant here, because making one is slow.
#let pm-spaces = regex("[ \t\n\u{1680}\u{2000}-\u{2006}\u{2008}-\u{200b}\u{205f}\u{3000}]+")
// Typst can break between any two ideographs, so of three or more in a row only the first and the last can
// be part of a longer word. Small kana are not here: a line cannot start with them.
#let pm-ideograph = "[\p{Han}\p{Hiragana}\p{Katakana}&&[^ぁぃぅぇぉっゃゅょゎァィゥェォッャュョヮヵヶ]]"
#let pm-ideographs = regex(pm-ideograph + "{2,}")
#let pm-one-ideograph = regex("^" + pm-ideograph)
#let pm-words(s) = s.replace(pm-ideographs, it => it.text.first() + " " + it.text.last()).split(pm-spaces)
#let pm-address = regex("://|www\.")

// The characters (grapheme clusters) of inline content. A line break counts as a space, the mark of a
// footnote as a digit that stays with the text before it, and any other object as U+FFFC.
#let pm-chars(it) = {
  let kind = pm-inline-kind(it)
  if kind == "sequence" { it.children.map(pm-chars).join(default: ()) }
  else if kind == "styled" { pm-chars(it.child) }
  else if kind == "underline" { pm-chars(it.body) }
  else if kind in ("text", "raw") { it.text.clusters() }
  else { ((space: " ", quote: "\"", mark: "\u{2060}1", object: "\u{fffc}", nothing: none).at(kind),).filter(c => c != none) }
}

// The characters from..to of inline content, with a break before those in breaks (a dictionary by
// number as a string). at is the number of the first character of it. Without breaks (none) the result is
// for measure(): Typst rejects a citation that only measure() sees, so it is left out.
#let pm-cut(it, at, from, to, breaks) = {
  let kind = pm-inline-kind(it)
  if kind != "nothing" and (at >= to or at + pm-chars(it).len() <= from) { return }
  if kind == "sequence" {
    let at = at
    let parts = ()
    for child in it.children {
      parts.push(pm-cut(child, at, from, to, breaks))
      at += pm-chars(child).len()
    }
    return parts.join(default: [])
  }
  if kind == "styled" { return pm-restyle(pm-cut(it.child, at, from, to, breaks), it.styles) }
  if kind == "underline" { return underline(pm-cut(it.body, at, from, to, breaks)) }
  if kind == "nothing" { return if from <= at and at <= to { it } }
  if kind not in ("text", "raw") {
    if breaks == none and it.func() == cite { return }
    return if from <= at and at < to { if breaks != none and str(at) in breaks { pm-break }; it }
  }
  let run = ""
  let parts = ()
  for (i, c) in it.text.clusters().enumerate(start: at) {
    if i < from or i >= to { continue }
    if breaks != none and str(i) in breaks {
      if run != "" { parts.push([#run]) }
      parts.push(pm-break)
      run = ""
    }
    run += c
  }
  if run != "" { parts.push([#run]) }
  let parts = parts.join(default: [])
  if kind != "raw" { return parts }
  // One raw element, so that the tagged PDF has one Code. Only its text is replaced.
  show raw: _ => parts
  raw(it.text)
}

// Where Typst itself can break the text chars, which has no spaces: the numbers of the characters after
// such a place. Typst is asked with a line of no width: the start of the text up to a character has one
// line more than the start up to the character before it. Needs context.
#let pm-own-breaks(chars) = {
  let lines(from, to) = measure(width: 0pt, {
    set text(size: 1pt, top-edge: 1em, bottom-edge: 0em)
    set par(leading: 0pt, justify: false, linebreaks: "simple", first-line-indent: 0pt, hanging-indent: 0pt)
    chars.slice(from, to).join()
  }).height
  // The places in the characters low..high of the text that starts at from; a and b are its heights
  // up to low and up to high.
  let find(from, low, high, a, b) = {
    if b - a < 0.5pt { return () }
    if high - low == 1 { return (low,) }
    let middle = calc.quo(low + high, 2)
    let m = lines(from, middle)
    find(from, low, middle, a, m) + find(from, middle, high, m, b)
  }
  // In an address the rules depend on all text before the place. Other text starts again at every place
  // that is found, so the time does not grow with the square of the length.
  let count = chars.len()
  let address = chars.join().contains(pm-address)
  let found = ()
  let from = 0
  let step = if address { count } else { 64 }
  let high = 1
  while high < count {
    let low = high
    high = calc.min(count, low + step)
    let places = find(from, low, high, lines(from, low), lines(from, high))
    found += places
    if places.len() > 0 and not address { from = places.last(); high = calc.max(from + 1, calc.min(high, count)) }
  }
  found
}

// Inline content with a line break for every space. A show rule for the spaces would not do: it also
// changes what a context in the text measures, and in a text of a page Typst reports "maximum grouping
// depth exceeded".
#let pm-word-lines(it) = {
  let kind = pm-inline-kind(it)
  let split(make) = pm-words(it.text).map(make).join(linebreak(), default: [])
  if kind == "sequence" { it.children.map(pm-word-lines).join(default: []) }
  else if kind == "styled" { pm-restyle(pm-word-lines(it.child), it.styles) }
  else if kind == "underline" { underline(pm-word-lines(it.body)) }
  else if kind == "space" { linebreak() }
  else if kind == "text" { split(s => [#s]) }
  else if kind == "raw" { split(s => raw(s)) }
  else if it.func() != cite { it } // Typst rejects a citation that only measure() sees
}

// The number of characters of the longest word in inline content, at least. Bytes are enough, except for
// a word that seems long.
#let pm-longest(it, enough) = {
  let text(it) = {
    let kind = pm-inline-kind(it)
    if kind == "sequence" { it.children.map(text).join(default: "") }
    else if kind == "styled" { text(it.child) }
    else if kind == "underline" { text(it.body) }
    else if kind in ("text", "raw") { it.text }
    else { (space: " ", quote: "\"", mark: "123", object: " ", nothing: "").at(kind) }
  }
  calc.max(0, ..pm-words(text(it)).map(w => if w.len() > enough { w.clusters().len() } else { w.len() }))
}

// Inline content with a break after every character of each word that is wider than width. Without such
// a word it returns body itself. A word is the text between two places where Typst can break. It is
// called in the text style of body. Needs context.
#let pm-fit(width, body) = {
  if type(body) != content { body = [#body] }
  let wide(content) = measure(content).width > width + 0.0001pt
  // Two quick ways out for nearly all texts. No character is wider than 2em. Then every word on a line of
  // its own.
  let enough = calc.floor(width / (2 * text.size.to-absolute()))
  if pm-longest(body, enough) <= enough or not wide(pm-word-lines(body)) { return body }
  let chars = pm-chars(body)
  let count = chars.len()
  let breaks = (:)
  let from = 0
  for to in range(1, count + 1) {
    if from >= count { break }
    if chars.at(from).contains(pm-spaces) { from = to; continue }
    let space = to < count and chars.at(to).contains(pm-spaces)
    let ideographs = to < count and chars.at(to).contains(pm-one-ideograph) and chars.at(to - 1).contains(pm-one-ideograph)
    if to < count and not space and not ideographs { continue }
    if to - from > enough and wide(pm-cut(body, 0, from, to, none)) {
      let edges = (from, ..pm-own-breaks(chars.slice(from, to)).map(i => from + i), to)
      let broken = false
      for (a, b) in edges.windows(2) {
        // A break changes how Typst reads the rest of an address, so its own breaks are kept.
        // Not at an object: Typst breaks there anyway, and citations side by side are one group.
        if broken and "\u{fffc}" not in chars.slice(a - 1, a + 1) { breaks.insert(str(a), true) }
        if not wide(pm-cut(body, 0, a, b, none)) { continue }
        broken = true
        for i in range(a + 1, b) {
          let (before, c) = (chars.at(i - 1), chars.at(i))
          // Not before a combining mark in other emphasis, the mark of a note or a quote, whose form
          // depends on the character before it.
          if (before + c).clusters().len() == 2 and c not in ("\"",) { breaks.insert(str(i), true) }
        }
      }
    }
    from = if space { to + 1 } else { to }
  }
  if breaks.len() == 0 { body } else { pm-cut(body, 0, 0, count, breaks) }
}
