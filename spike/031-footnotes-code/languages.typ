// Spike 031, question 5: what Typst does with each name in the file sys.inputs.names as raw(lang:):
// "colour" if a part of the probe is not in the default colour or is bold, "parts" if the lines are only cut
// into parts (known language, nothing to colour), "plain" if the lines are plain text (unknown name).
// The text has comments, strings, numbers and words of many languages, so that some part is found.
#let probe = read("probe.txt")
#let verdict(lang) = {
  show raw.line: it => [#metadata((lang, if repr(it.body).contains("styled(") { 2 } else if it.body.func() != text { 1 } else { 0 }))<line>]
  raw(probe, lang: lang, block: true)
}
#let names = read(sys.inputs.names).split("\n").filter(n => n != "")
#for name in names { verdict(name) }
#context {
  let accepted = (:)
  for it in query(<line>) { let (name, parts) = it.value; accepted.insert(name, calc.max(accepted.at(name, default: 0), parts)) }
  [#metadata(accepted.pairs().map(((name, n)) => name + "\t" + ("plain", "parts", "colour").at(n)).join("\n"))<result>]
}
