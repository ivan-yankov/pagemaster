// Question 3, 6, 7, 8: what can stand between the characters of a word that must break. For each one: the
// word in 160pt (run.sh reads its text from the PDF), its width against that of
// the plain word (kerning, ligatures), and the characters whose runs do not break with it.
#set page(width: 200pt, height: auto, margin: 20pt)
#set text(font: "Noto Serif", size: 11pt, hyphenate: false)
#let word = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz"
#let candidates = (
  "nothing": none, "h(0pt)": h(0pt), "h(0.001pt)": h(0.001pt), "U+200B": sym.zws, "soft hyphen": sym.hyph.soft,
  "hide(U+200B)": hide(sym.zws), "box()": box(), "box() twice": box() + box(), "hide(U+200B) in box": box(hide(sym.zws)),
  "U+200B of size 0": text(size: 0pt, sym.zws),
)
#let runs = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~aZ0я測ア。「」、ー–—…«»“”‘’€°№".clusters()
#for (name, sep) in candidates {
  let cut(s) = s.clusters().join(sep)
  [*#name*: ]
  par(cut(word))
  context {
    let failed = runs.filter(c => {
      let run = cut(c * 6)
      // every line is 11pt high
      let all = measure(width: 1pt, text(top-edge: 1em, bottom-edge: 0em, par(leading: 0pt, run))).height
      calc.round(all / 11pt) < 6
    })
    [#metadata((
      name: name, word: measure(word).width, cut: measure(cut(word)).width, ligature: measure("AVAToffice").width,
      ligature-cut: measure(cut("AVAToffice")).width, unbroken: failed.join(" "),
      line: measure(par(cut("ab"))).height - measure(par("ab")).height,
    ))<result>]
  }
}
