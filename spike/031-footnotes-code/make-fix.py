"""Makes lib/pgm-fix.typ from lib/pgm.typ: the three changes tried for question 1."""
src = open("lib/pgm.typ").read()

def sub(old, new):
    global src
    assert src.count(old) == 1, (src.count(old), old)
    src = src.replace(old, new)

# 1. A paragraph without frame, keep flags and tail is no block, so that Typst sees its lines.
sub("""  pm-block(style, edges, offset: offset, framed: framed, breakable: breakable, if tail == none { numbered(body) } else {""",
"""  let plain = bare and (at-start or offset == 0pt)
  if plain { return pm-styled(style, edges, numbered(body)) }
  // 2. A sticky block with a note: Typst can move it only as one piece, together with the
  // height of the text that must follow it.
  if reserve != none {
    pm-styled(style, edges, block(
      width: 100%, above: 0pt, below: 0pt, breakable: false, sticky: s.keep_with_next, fill: s.font.background,
      inset: (left: offset, bottom: reserve), outset: (bottom: -reserve), numbered(body),
    ))
    return v(-reserve)
  }
  pm-block(style, edges, offset: offset, framed: framed, breakable: breakable, if tail == none { numbered(body) } else {""")
sub("tail: none, dest: none, framed: true, breakable: auto, body,\n) = {\n  let s = resolved.styles.at(style)\n  let at-start = s.align in (\"left\", \"justify\")\n",
"""tail: none, dest: none, framed: true, breakable: auto, reserve: none, body,
) = {
  let s = resolved.styles.at(style)
  let at-start = s.align in ("left", "justify")
  // The offset of a paragraph without a block is an indent of its lines.
  let bare = pm-repair != "block" and tail == none and breakable == auto and reserve == none and (
    not framed or (s.kind != "box" and s.font.background == none and not s.keep_with_next and not s.keep_together)
  )
  let shift = if bare and at-start { offset } else { 0pt }
""")
sub("first-line-indent: (amount: if indent { s.tab_size } else { 0pt }, all: true)",
    "first-line-indent: (amount: shift + if indent { s.tab_size } else { 0pt }, all: true)")
sub("hanging-indent: if at-start or pinned { hang } else { 0pt },", "hanging-indent: shift + if at-start or pinned { hang } else { 0pt },")
# the early return of a value inside a code block that already has content: join it
src = src.replace("    pm-styled(style, edges, block(\n      width: 100%, above: 0pt, below: 0pt, breakable: false, sticky",
                  "    return pm-styled(style, edges, block(\n      width: 100%, above: 0pt, below: 0pt, breakable: false, sticky")
src = src.replace("""numbered(body),
    ))
    return v(-reserve)""", """numbered(body),
    )) + v(-reserve)""")
sub("""        it, if it.numbering != none { counter(heading).display(it.numbering) }, pm-appendix.get(),
      ),
      it.body,""", """        it, if it.numbering != none { counter(heading).display(it.numbering) }, pm-appendix.get(),
      ),
      reserve: if pm-has-note(it.body) { pm-reserve(edges) } else if pm-repair == "reserve" { pm-reserve(edges) + pm-note-room },
      it.body,""")
# Three lines of body text and the gap before them.
sub("// The width of the box of a heading number:", """#let pm-reserve(edges) = {
  let s = resolved.styles.body
  let edge = edges.at(s.font.family)
  let line = (edge.top + edge.bottom).em * s.font.size
  pm-reserve-gap + 3 * line + 2 * s.line_gap
}

// The width of the box of a heading number:""")
sub("// The Typst alignments of the values", """// Whether content has a note.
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

// The Typst alignments of the values""")
# 3. A figure on the page itself is one piece, unless its caption is too long for a page.
sub("""  pm-draw-element("figure", edges, base, markers, breakable: true, pm-native-figure(
    kind, "figure", numbered, label, caption, pm-figure-content(width, inset, edges), body,
  ))""", """  let native = pm-native-figure(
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
  }""")
sub("#let pm-draw-figure(it, edges, inset) = {", "#let pm-draw-figure(it, edges, inset, whole: false) = {")
sub("show <pm-figure>: it => pm-draw-figure(it, edges, inset)", "show <pm-figure>: it => pm-draw-figure(it, edges, inset, whole: style == none)")
# 4. A title page with notes. It is not drawn in layout(), because Typst must see the box itself: a box
# of 1fr is as high as the space above the notes. If text and notes do not fit on one page, there is
# no box, because Typst loses lines of a breakable box with a long note (lost.typ).
sub("""#let pm-draw-titlepage(edges, body) = layout(area => {""", """#let pm-draw-titlepage(edges, body) = context {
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

#let pm-draw-titlepage-plain(edges, body) = layout(area => {""")
sub("""      pm-draw("footnote", edges, link(loc, super(numbering(it.note.numbering, ..counter(footnote).at(loc)))) + it.note.body)""",
    """      pm-draw-note(counter(footnote).at(loc).first(), it.note.body, edges, dest: loc)""")
sub("// The width of the box of a heading number:", """// The bodies of the notes in content.
#let pm-notes(it) = {
  if type(it) == array { return it.map(pm-notes).flatten() }
  if type(it) != content { return () }
  if it.func() == metadata and it.at("label", default: none) == <pm-note> { return (it.value.last(),) }
  it.fields().values().map(pm-notes).flatten()
}

// The width of the box of a heading number:""")
sub("// Draws a list item", "// Draws a list item") if "// Draws a list item" in src else None
sub("// Draws a paragraph from the metadata of pm-p.", """// Draws a note below the text.
#let pm-draw-note(number, body, edges, dest: none) = {
  let mark = super(numbering("1", number))
  pm-draw("footnote", edges, (if dest == none { mark } else { link(dest, mark) }) + body)
}

// Draws a paragraph from the metadata of pm-p.""")
# plain must be defined before its use
i = src.index("#let pm-draw-titlepage(edges, body) = context {"); j = src.index("#let pm-draw-titlepage-plain"); k = src.index("\n})\n", j) + 4
src = src[:i] + src[j:k] + "\n" + src[i:j].rstrip() + "\n" + src[k:]
open("lib/pgm-fix.typ", "w").write(src)
