{layout landscape}

# Worksheet {#app:worksheet}

Copy this page and fill it in with a pencil. Take the readings from left to right, one row for each object.

```{=typst}
#v(6pt)
#grid(
  columns: (auto, 1fr, auto, 1fr, auto, 1fr),
  column-gutter: 6pt,
  align: bottom,
  ..("Date", "Instrument", "Zero point")
    .map(name => (name, line(length: 100%, stroke: 0.5pt)))
    .flatten(),
)
#v(6pt)
```

| Object, unit | Reading 1 | Reading 2 | Reading 3 | Reading 4 | Mean | Standard error |
|:-------------|:---------:|:---------:|:---------:|:---------:|:----:|:--------------:|
| Plate, width, mm | 20.1 | 19.8 | 20.0 | 20.1 | 20.00 | 0.07 |
| &nbsp; | | | | | | |
| &nbsp; | | | | | | |
| &nbsp; | | | | | | |
| &nbsp; | | | | | | |

: Worksheet for four readings; the first row is an example {-}

With four readings the standard error is half the standard deviation, because $sqrt(4) = 2$.
