// Spike 004: measurement helpers (instrumentation only, not part of pgm.typ).
//
// mark(id)     zero-size metadata; its layout position is the evidence.
//              Inside a block it sits at the top-left content corner.
// page-of(id)  physical page of a unique mark (needs context).
// check(...)   records (name, got, expect, pass) as metadata <pm-check>;
//              run.sh reads it with `typst eval --in`.

#let mark(id) = [#metadata(id)<pm-mark>]

#let pos(id) = {
  let r = query(<pm-mark>).filter(m => m.value == id)
  assert(r.len() == 1, message: "mark " + id + " found " + str(r.len()) + " times")
  r.first().location().position()
}

#let page-of(id) = pos(id).page

// f is called in context and returns (got, expect) or (got, expect, note).
#let check(name, f) = context {
  let r = f()
  let got = r.at(0)
  let exp = r.at(1)
  [#metadata((name: name, got: got, expect: exp, pass: got == exp, note: r.at(2, default: "")))<pm-check>]
}

// Record a value without expectation.
#let record(name, f) = context {
  [#metadata((name: name, value: f()))<pm-value>]
}
