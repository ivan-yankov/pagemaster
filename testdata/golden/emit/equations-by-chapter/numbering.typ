  numbering: (
    heading: (
      levels: (
        ((token: "h1", style: "1"), "."),
        ((token: "h1", style: "1"), ".", (token: "h2", style: "1"), "."),
        ((token: "h1", style: "1"), ".", (token: "h2", style: "1"), ".", (token: "h3", style: "1"), "."),
      ),
      gap: 5pt,
      min_width: 0pt,
    ),
    appendix: (
      pattern: ((token: "n", style: "A"),),
    ),
    equation: (
      pattern: ("(", (token: "h1", style: "1"), ".", (token: "n", style: "1"), ")"),
      reset_on: "h1",
    ),
    figure: (
      pattern: ((token: "h1", style: "1"), ".", (token: "n", style: "1")),
      reset_on: "h1",
      caption_sep: ". ",
    ),
    table: (
      pattern: ((token: "h1", style: "1"), ".", (token: "n", style: "1")),
      reset_on: "h1",
      caption_sep: ". ",
    ),
    scheme: (
      pattern: ((token: "h1", style: "1"), ".", (token: "n", style: "1")),
      reset_on: "h1",
      caption_sep: ". ",
    ),
    list: (
      gap: 5pt,
      marker_min_width: 15pt,
    ),
  ),
