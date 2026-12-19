// Spike 002: minimal stand-in for the numbering part of assets/typst/pgm.typ.
//
// A pattern is pre-parsed (by Go, statically) into an array of parts:
//   a string           -> literal text
//   (t: "h1", s: "I")  -> token {h1:roman}
//   (t: "n",  s: "1")  -> token {n}
// Styles map to Typst numbering patterns: arabic "1", roman "I",
// roman_lower "i", alpha "a", alpha_upper "A".
//
// Only the numbering *functions* are generated; counters, references and
// the outline are Typst-native (D-09).

// True after the appendix start marker.
#let pm-appendix = state("pm-appendix", false)

// Format one pre-parsed pattern.
//   hs   : heading counter values at the element (array, 1-based levels)
//   own  : the element's own counter value ({n})
//   appx : appendix pattern if inside an appendix (replaces {h1}), else none
#let pm-format(pat, hs, own, appx: none) = {
  pat.map(p => {
    if type(p) == str { p } else if p.t == "n" {
      numbering(p.s, own)
    } else {
      let k = int(p.t.slice(1))
      let v = hs.at(k - 1, default: 0)
      if k == 1 and appx != none {
        // Inside an appendix {h1} is the appendix number in the appendix
        // pattern's own style (its {n} token).
        pm-format(appx, (v,), v)
      } else {
        numbering(p.s, v)
      }
    }
  }).join()
}

// Heading numbering function: one pattern per level, last repeats.
// Must be called in a context (Typst calls numbering functions of
// headings in the context of the heading, also from outline and ref).
#let pm-heading-numbering(levels, appx) = (..nums) => {
  let n = nums.pos()
  let k = n.len()
  let inappx = pm-appendix.get()
  if inappx and k == 1 {
    pm-format(appx, n, n.last())
  } else {
    let pat = levels.at(calc.min(k, levels.len()) - 1)
    pm-format(pat, n, n.last(), appx: if inappx { appx } else { none })
  }
}

// Element numbering function (equation, figure kinds): own counter plus
// heading values read from the context location.
#let pm-elem-numbering(pat, appx) = (..nums) => {
  let own = nums.pos().last()
  let hs = counter(heading).get()
  let inappx = pm-appendix.get()
  pm-format(pat, hs, own, appx: if inappx { appx } else { none })
}

// Element kinds that reset at h1 (reset_on: h1). Go emits this list.
#let pm-reset-h1(kinds) = {
  for k in kinds {
    if k == "equation" { counter(math.equation).update(0) }
    else { counter(figure.where(kind: k)).update(0) }
  }
}

// Level-1 heading as Go would emit it: resets first, then the heading.
// The label is passed as a *label value* and attached directly after the
// element inside the function. A label written after the call
// (`#pm-h1[..] <x>`) attaches to the returned sequence and fails with
// "cannot reference sequence".
#let pm-h1(body, resets: (), lbl: none, ..args) = {
  pm-reset-h1(resets)
  [#heading(level: 1, ..args, body)#lbl]
}

// Appendix start marker: switch state, restart heading counter, reset
// all h1-dependent element counters.
#let pm-appendix-start(resets: ()) = {
  pm-appendix.update(true)
  counter(heading).update(0)
  pm-reset-h1(resets)
}
