// Questions 3 and 9: a word just under and just over the width of the line, alone, after other text and
// before it, aligned left and justified. The width of the line changes in small steps around the width of
// the word. For each step: how many lines "x word y" has, and whether the positions are those of plain Typst.
#import "lib/break.typ": pm-fit
#set page(width: 400pt, height: auto, margin: 20pt)
#set text(font: "Noto Serif", size: 11pt, hyphenate: false, top-edge: 1em, bottom-edge: 0em)
#set par(leading: 0pt)
#let word = "measurementresultsofthefirstseries"
#context {
  let w = measure(word).width
  for (name, body) in ("word": [#word], "x word y": [x #word y], "code": raw(word), "x (word), y": [x (#word), y],
    "emphasis": [x meas#text(weight: "bold")[urement]results#text(style: "italic")[ofthe]firstseries y]) {
    let w = calc.max(..body.fields().at("children", default: (body,)).filter(c => c != [ ]).map(c => measure(c).width))
    if name == "x (word), y" { w = measure([(#word),]).width }
    if name == "emphasis" { w = measure([meas#text(weight: "bold")[urement]results#text(style: "italic")[ofthe]firstseries]).width }
    for justify in (false, true) {
      let result = (-20, -1, -0.1, -0.01, -0.001, 0, 0.001, 0.01, 0.1, 1, 9, 20).map(d => {
        let width = w + d * 1pt
        let size(body) = measure(width: width, par(justify: justify, body))
        let plain = size(body)
        let fit = size(context pm-fit(width, body))
        let changed = pm-fit(width, body) != body
        str(d) + ":" + str(calc.round(plain.height / 11pt)) + ">" + str(calc.round(fit.height / 11pt)) + if changed { "*" }
      })
      [#metadata(name + (if justify { ", justified: " } else { ", left: " }) + result.join("  "))<result>]
    }
  }
}
