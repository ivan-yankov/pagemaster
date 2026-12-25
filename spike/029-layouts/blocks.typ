// Unbreakable blocks in columns() that starts below the top of a page, sticky blocks
// around a grid, and what layout(), page.margin and measure() give. The page body is
// 100pt high; 60pt of it are filled before the columns, and the kept block needs 60pt.
// The marks are "name page:y"; y of the top of the page body is 50.
#let m(name) = [#metadata(name)<m>]
#let line(name, height: 20pt) = block(height: height, width: 10pt, m(name))
#let lines = { line("k1"); line("k2"); line("k3") }
#let cell(body) = grid(columns: 1fr, grid.cell(breakable: false, body))
#let note(value) = [#metadata(value)<note>]
#let col(body, last: true) = { line("fill", height: 60pt); columns(2, if last { colbreak() } + body); m("after") }
#let next = block(breakable: false, line("next", height: 20pt))
#let counted = state("counted", 0)
#let cases = (
  "block, first column": { col(last: false, block(breakable: false, lines)) },
  "block, last column": { col(block(breakable: false, lines)) },
  "block with a height, last column": { col(block(breakable: false, height: 60pt, lines)) },
  "grid cell, first column": { col(last: false, cell(lines)) },
  "grid cell, last column": { col(cell(lines)) },
  "grid cell in a block, last column": { col(block(cell(lines))) },
  "grid cell in an unbreakable block, last column": { col(block(breakable: false, cell(lines))) },
  "grid cell, not in columns": { line("fill", height: 60pt); cell(lines) },
  "sticky block around a grid cell": { line("fill", height: 60pt); block(sticky: true, cell(line("h"))); next; line("last") },
  "sticky block around a grid cell, no room for the next": { line("fill", height: 70pt); block(sticky: true, cell(line("h"))); next },
  "the same, not sticky": { line("fill", height: 70pt); block(cell(line("h"))); next },
  "sticky inside a grid cell only": { line("fill", height: 70pt); cell(block(sticky: true, line("h"))); next },
  "sticky block around a grid cell, last column": { col(line("a", height: 10pt) + block(sticky: true, cell(line("h"))) + next) },
  "layout() at the top": { layout(size => note(repr(size))) },
  "layout() after text": { line("fill", height: 60pt); layout(size => note(repr(size))) },
  "layout() in columns after text": { line("fill", height: 60pt); columns(2, layout(size => note(repr(size)))) },
  "layout() in a block in columns after text": { line("fill", height: 60pt); columns(2, block(layout(size => note(repr(size))))) },
  "layout() in the last column after text": { line("fill", height: 60pt); columns(2, colbreak() + block(layout(size => note(repr(size))))) },
  "layout() in an unbreakable block in columns after text": { line("fill", height: 60pt); columns(2, block(breakable: false, layout(size => note(repr(size))))) },
  "layout() in a grid cell in columns after text": { line("fill", height: 60pt); columns(2, cell(layout(size => note(repr(size))))) },
  "layout() in a block on a page with columns after text": { set page(columns: 2); line("fill", height: 60pt); block(layout(size => note(repr(size)))) },
  "page.margin, all equal": { context note(repr(page.margin)) },
  "page.margin, not equal": { set page(margin: (top: 40pt, bottom: 60pt, x: 50pt)); context note(repr(page.margin)) },
  "state in measure()": { context note(repr(measure({ counted.update(30); context block(height: counted.get() * 1pt) }).height)) },
  "show rule in measure()": { context note(repr(measure({ show <x>: _ => block(height: 30pt); [#metadata(none)<x>] }).height)) },
)
#set page(width: 200pt, height: 200pt, margin: 50pt)
#set block(spacing: 0pt)
#cases.at(sys.inputs.case)
#context [#metadata(
  query(<note>).map(it => it.value.replace(regex("\s+"), " "))
    + query(<m>).map(it => { let p = it.location().position(); it.value + " " + str(p.page) + ":" + str(calc.round(p.y.pt())) })
)<result>]
