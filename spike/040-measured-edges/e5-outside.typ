// Spike 040: characters outside the probe that still overshoot the
// measured edges. Every character of the ranges below (and a few combining
// sequences) is measured at 100pt with "bounds" in the font under test
// (normal fallback, as in the document). A character overshoots when its
// top is above the measured top edge or its bottom below the measured
// bottom edge by more than 0.0005em.
//
// --input font=<key>
// Output (query <pm-over>): one entry per overshooting character with its
// code point(s), top and bottom (em) and the overshoot (em).
// Value (query <pm-value>): number of characters tested.
#import "pm-edges.typ": *

#set text(font: family, lang: "en", hyphenate: false)

#let ranges = (
  (0x21, 0x7E),     // Basic Latin
  (0xA1, 0x24F),    // Latin-1, Latin Extended-A, -B
  (0x370, 0x3FF),   // Greek and Coptic
  (0x400, 0x52F),   // Cyrillic, Cyrillic Supplement
  (0x1E00, 0x1EFF), // Latin Extended Additional (Vietnamese)
  (0x1F00, 0x1FFE), // Greek Extended (polytonic)
  (0x2010, 0x205E), // General Punctuation
  (0x20A0, 0x20C0), // Currency
  (0x2100, 0x214F), // Letterlike
  (0x2190, 0x21FF), // Arrows
  (0x2200, 0x22FF), // Mathematical Operators
)
// unassigned code points inside the ranges (skipped)
#let unassigned = (0x378, 0x379, 0x380, 0x381, 0x382, 0x383, 0x38B, 0x38D, 0x3A2,
  0x1F16, 0x1F17, 0x1F1E, 0x1F1F, 0x1F46, 0x1F47, 0x1F4E, 0x1F4F, 0x1F58, 0x1F5A,
  0x1F5C, 0x1F5E, 0x1F7E, 0x1F7F, 0x1FB5, 0x1FC5, 0x1FD4, 0x1FD5, 0x1FDC, 0x1FF0,
  0x1FF1, 0x1FF5, 0x2065)
// combining sequences (no precomposed form or stacked marks)
#let sequences = ("A\u{30A}\u{301}", "E\u{301}\u{302}", "Q\u{303}", "j\u{30C}", "g\u{327}", "И\u{306}\u{301}", "y\u{323}\u{304}")

#let chars = {
  let out = ()
  for (a, b) in ranges {
    for cp in range(a, b + 1) {
      if cp not in unassigned { out.push(str.from-unicode(cp)) }
    }
  }
  out + sequences
}

#[#metadata((name: "characters tested", value: chars.len()))<pm-value>]
#context {
  let e = measure-edges(family)
  let inprobe = probe.clusters()
  for ch in chars {
    if ch in inprobe { continue }
    let t = measure(text(size: 100pt, top-edge: "bounds", bottom-edge: "baseline", ch)).height / 100pt
    let b = measure(text(size: 100pt, top-edge: "baseline", bottom-edge: "bounds", ch)).height / 100pt
    let ot = t - e.top
    let ob = b - e.bottom
    if ot > 0.0005 or ob > 0.0005 {
      [#metadata((ch: ch, cps: ch.codepoints().map(c => "U+" + upper(str(c.to-unicode(), base: 16))).join(" "),
        top: calc.round(t, digits: 4), bottom: calc.round(b, digits: 4),
        over-top: calc.round(ot, digits: 4), over-bottom: calc.round(ob, digits: 4)))<pm-over>]
    }
  }
}
