// Spike 003: measurement helpers (instrumentation only, not part of pgm.typ).
//
// mark(id)        zero-size metadata; its layout position is the evidence.
//                 In a block (or box) it sits at the top-left content corner.
//                 Pitfall: a bare inline mark before a word that starts a
//                 line is laid out at the END of the previous line (it
//                 sticks to the break opportunity) and its y is the
//                 baseline. Hence words() puts each word in a box.
// words(id, s)    the words of s, each in a box that starts with
//                 mark(id + ":" + i), so the start x of every rendered line
//                 can be found (boxes also disable hyphenation).
// check(...)      records (name, got, expect, pass) as metadata <pm-check>;
//                 run.sh reads it with `typst eval --in`.
// Every value is converted to pt (float, 3 decimals).

#let mark(id) = [#metadata(id)<pm-mark>]

#let words(id, s) = {
  let ws = s.split(" ")
  ws.enumerate().map(((i, w)) => box[#mark(id + ":" + str(i))#w]).join(" ")
}

#let to-pt(v) = if type(v) == length { calc.round(v.pt(), digits: 3) } else { v }

// Position of a unique mark. Needs context.
#let pos(id) = {
  let r = query(<pm-mark>).filter(m => m.value == id)
  assert(r.len() == 1, message: "mark " + id + " found " + str(r.len()) + " times")
  r.first().location().position()
}

// Line starts of a words() run: array of (page, y, x) sorted by page, y,
// x = smallest x of the marks on that line. Needs context.
#let lines(id) = {
  let ms = query(<pm-mark>).filter(m => type(m.value) == str and m.value.starts-with(id + ":"))
  let ps = ms.map(m => m.location().position())
  let keys = ps.map(p => (p.page, calc.round(p.y.pt(), digits: 3))).dedup()
  keys.map(k => {
    let xs = ps.filter(p => p.page == k.at(0) and calc.round(p.y.pt(), digits: 3) == k.at(1)).map(p => p.x.pt())
    (page: k.at(0), y: k.at(1), x: calc.round(calc.min(..xs), digits: 3))
  })
}

// f is a function called in context; it returns (got, expect) or
// (got, expect, note). Numbers are compared with tolerance tol (pt).
#let check(name, f, tol: 0.01) = context {
  let r = f()
  let got = to-pt(r.at(0))
  let exp = to-pt(r.at(1))
  let pass = if type(got) == float or type(got) == int {
    calc.abs(got - exp) <= tol
  } else { got == exp }
  [#metadata((name: name, got: got, expect: exp, pass: pass, note: r.at(2, default: "")))<pm-check>]
}

// Record a measured value (no expectation), e.g. a marker width.
#let record(name, f) = context {
  [#metadata((name: name, value: to-pt(f())))<pm-value>]
}

// Line-start check for a words() run: first line at `first`, every other
// line at `rest`, at least min-lines lines. Lengths are absolute page x;
// first/rest may be functions (called in context, e.g. to measure).
#let check-lines(name, id, first, rest, min-lines: 1) = context {
  let first = if type(first) == function { first() } else { first }
  let rest = if type(rest) == function { rest() } else { rest }
  let ls = lines(id)
  let got = ls.map(l => l.x)
  let exp = range(ls.len()).map(i => to-pt(if i == 0 { first } else { rest }))
  let pass = ls.len() >= min-lines and got.zip(exp).all(((a, b)) => calc.abs(a - b) <= 0.01)
  [#metadata((name: name, got: got, expect: exp, pass: pass,
    note: str(ls.len()) + " lines, pages " + ls.map(l => str(l.page)).dedup().join(",")))<pm-check>]
}
