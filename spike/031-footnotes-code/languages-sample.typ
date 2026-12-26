// Spike 031, question 5: a sample to look at. Left: accepted names; right: rejected ones.
#set page(width: 400pt, height: auto, margin: 10pt)
#set text(font: "Libertinus Serif", size: 9pt)
#let show-one(l) = [*#l* #raw("def f(x): # note\n  return \"s\" + 12 // c", lang: l, block: true)]
#grid(columns: (1fr, 1fr), gutter: 6pt,
  ..("python", "PY", "c++", "bash", "typescript", "typ", "typc", "typm", "yml").zip(
    ("foo", "python2", "golang", "shell", "console", "csharp", "text", "source.python", "none")).flatten().map(show-one))
