#!/usr/bin/env python3
"""make-fix.py <pgm.typ>: makes lib/pgm-fix.typ, the library from before task 066 with the method of
lib/break.typ in the places in scope.

The width of the area is handed down as a function without arguments, because the page layout can change
in the middle of a document. It is computed, not asked from layout(): Typst must see the lines."""
import os, sys

src = open(sys.argv[1]).read()

def write(path, text):
    """Replaces the file in one step, because parts of run.sh can run at the same time."""
    part = f"{path}.{os.getpid()}"
    with open(part, "w") as f: f.write(text)
    os.replace(part, path)

def change(old, new):
    global src
    if src.count(old) != 1:
        sys.exit(f"{src.count(old)} times in pgm.typ: {old!r}")
    src = src.replace(old, new)

# pm-draw gets area, the width of the area as a function, or none: words do not break (titles, contents).
change("framed: true, breakable: auto, cell: false, body,\n) = {\n  let s = resolved.styles.at(style)\n  let at-start",
       "framed: true, breakable: auto, cell: false, area: none, body,\n) = {\n  let s = resolved.styles.at(style)\n  let at-start")
change("""  let paragraph(hang, body) = {
    let body = if s.underline""", """  let paragraph(hang, body) = {
    let body = if area == none { body } else {
      let frame = if framed { 2 * pm-frame-inset(style) } else { 0pt }
      context pm-fit(area() - offset - frame - if at-start or pinned { hang } else { 0pt }, body)
    }
    let body = if s.underline""")
# paragraphs
change("#let pm-draw-p(it, edges, framed: true) = {", "#let pm-draw-p(it, edges, area, framed: true) = {")
change("after-kept: after-kept,\n    cell: cell, body,", "after-kept: after-kept,\n    cell: cell, area: area, body,")
# notes: Typst puts them at the width of a column of the page
change("#let pm-draw-note(number, body, edges, dest: none) = {", "#let pm-draw-note(number, body, edges, dest: none, area: pm-page-column-width) = {")
change("""pm-draw("footnote", edges, if dest""", """pm-draw("footnote", edges, area: area, if dest""")
# captions
change("#let pm-draw-caption(it, edges, breakable: auto) = {", "#let pm-draw-caption(it, edges, area, breakable: auto) = {")
change("breakable: breakable, cell: true, number + text)", "breakable: breakable, cell: true, area: area, number + text)")
change("#let pm-table-content(edges) = it => {\n  let caption = pm-draw-caption(it, edges)", "#let pm-table-content(edges, area) = it => {\n  let caption = pm-draw-caption(it, edges, area)")
change("let caption = pm-draw-caption(it, edges, breakable: breakable)", "let caption = pm-draw-caption(it, edges, () => area.width, breakable: breakable)")
change("""pm-draw("caption", edges, caption)).height""", """pm-draw("caption", edges, area: () => area, caption)).height""")
# cells: only Typst knows their width
change("pm-styled(style, edges, align: align, if s.underline { underline(body) } else { body }),",
       """pm-styled(style, edges, align: align, {
        let draw(body) = if s.underline { underline(body) } else { body }
        if fits { draw(body) } else { layout(size => draw(pm-fit(size.width, body))) }
      }),""")
change("#let pm-draw-table(aligns, header, rows, edges) = {\n  let line = 0.5pt\n", """#let pm-draw-table(aligns, header, rows, edges, width) = {
  let line = 0.5pt
  let inset = 5pt
  // Typst makes a column as wide as its longest text, or at least as wide as an equal part of the table.
  // So a word that fits in such a part needs no layout().
  let least = (width - line) / aligns.len() - 2 * inset
  let longest(style, cells) = measure(pm-styled(style, edges, cells.map(pm-word-lines).join(linebreak()))).width
  let fits = calc.max(longest("table_header", header), longest("table_cell", rows.flatten())) <= least
""")
change("stroke: line, inset: 5pt,", "stroke: line, inset: inset,")
# containers hand the width down
change("#let pm-container(style: none, inset: 0pt, edges, body) = {", "#let pm-container(style: none, inset: 0pt, area: pm-page-column-width, edges, body) = {")
change("pm-draw-p(it, edges, framed: style == none)", "pm-draw-p(it, edges, area, framed: style == none)")
change("pm-container(style: style, inset: inset, edges, body),\n    ))\n  }\n",
       """pm-container(
        style: style, inset: inset, area: () => area() - offset - 2 * pm-frame-inset(style), edges, body,
      ),
    ))
  }
  // The rule of the container outside sees the columns too, after this one. They are made again with a
  // label, so that only the innermost rule counts.
  show columns: it => if it.at("label", default: none) == <pm-columns> { it } else {
    let area = () => (area() - (it.count - 1) * resolved.layout.column_gap) / it.count
    show <pm-p>: it => pm-draw-p(it, edges, area, framed: style == none)
    show <pm-item>: it => pm-draw-item(it, edges, area)
    show <pm-table>: it => pm-draw-table-element(it, edges, area)
    show <pm-box>: draw-box.with(area)
    [#columns(it.count, gutter: it.gutter, it.body)<pm-columns>]
  }
""")
change("""  show <pm-box>: it => {
    let (style, base, markers, cell, body) = it.value
""", """  show <pm-item>: it => pm-draw-item(it, edges, area)
  show <pm-table>: it => pm-draw-table-element(it, edges, area)
  let draw-box(area, it) = {
    let (style, base, markers, cell, body) = it.value
""")
change("  // The rule of the container outside", "  show <pm-box>: draw-box.with(area)\n  // The rule of the container outside")
change("""pm-container(style: "titlepage", edges, body)""", """pm-container(
    style: "titlepage", area: () => pm-page-column-width() - 2 * pm-frame-inset("titlepage"), edges, body,
  )""")

# the items and tables move from pm-setup to the container
def cut(start, end):
    global src
    i = src.index(start); j = src.index(end, i)
    part, src = src[i:j], src[:i] + src[j:]
    return part
item = cut("    show <pm-item>: it => {", "    show heading: it => {")
table = cut("    show <pm-table>: it => {", "    show <pm-toc>:")
def function(name, part):
    body = "\n".join(l[4:] for l in part.rstrip().split("\n")[1:])
    return f"#let {name}(it, edges, area) = {{\n{body}\n\n"
item = function("pm-draw-item", item).replace("cell: cell, body,", "cell: cell, area: area, body,")
table = function("pm-draw-table-element", table)
assert "area: area" in item
assert table.count("pm-draw-table(aligns, header, rows, edges)") == 1
table = table.replace("pm-draw-table(aligns, header, rows, edges)", "pm-draw-table(aligns, header, rows, edges, table-area)")
table = table.replace("pm-table-content(edges)", 'pm-table-content(edges, () => table-area)')
# the caption starts at the offset of the table, which is known only in pm-at-offset
table = table.replace("""  pm-draw-element("table", edges, base, markers, cell: cell, pm-native-figure(""",
"""  pm-at-offset(edges, base, markers, offset => context {
    let table-area = area() - offset - 2 * pm-frame-inset("table")
    pm-block("table", edges, offset: offset, cell: cell, pm-native-figure(""")
table = table.rstrip()
assert table.endswith("))\n}"), table[-30:]
table = table[:-2].rstrip() + "\n  })\n}\n\n"
marker = "// Draws the blocks in body whose look depends on the div around them."
change(marker, item + table + marker)
# the method itself, before its first user
lib = open("lib/break.typ").read()
change("// Draws text with the properties of the named style, as a plain paragraph", lib[lib.index("// An empty box"):] + "\n// Draws text with the properties of the named style, as a plain paragraph")
# pm-page-column-width is a default value of functions before it
widths = cut("// The sum of the margins of the page on two sides.", "// The height of the text area of the page.")
column = cut("// The width of a column of the page. Typst", "// Draws the content of a figure or scheme: the image")
change("// Whether text in the named style needs a block.", widths + column + "// Whether text in the named style needs a block.")
write("lib/pgm-fix.typ", src)

# lib/pgm-more.typ: the same method in the places that are not in scope, to see whether it works there.
change("cell: false, area: none, body,", "cell: false, area: pm-page-column-width, body,")
change("if s.underline { underline(text) } else { text }\n    }", "let text = layout(size => pm-fit(size.width, text))\n      if s.underline { underline(text) } else { text }\n    }")
change("      if resolved.styles.bibliography.underline {", """      // Typst puts the number of an entry in a column of its own; 3em is a guess for its width.
      show link: it => context pm-fit(pm-page-column-width() - 3 * text.size.to-absolute(), it.body)
      if resolved.styles.bibliography.underline {""")
change("raw(text, lang: lang, block: true, align: align))", """{
        show raw.line: it => pm-fit(pm-page-column-width() - base - 2 * pm-frame-inset("code"), it.body)
        raw(text, lang: lang, block: true, align: align)
      })""")
write("lib/pgm-more.typ", src)
