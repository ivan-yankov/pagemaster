# Hard line breaks {-}

Two spaces: this is line one.  
This is line two.

Backslash: this is line one.\
(This is line two, in brackets.)

One line end only: this text
stays on one line.

- An item, line one.  
  The same item, line two.

# Raw Typst {-}

Black paragraph before the raw block.

```{=typst}
#set text(fill: red)
Red text from raw Typst. #box(width: 2cm, height: 8pt, fill: blue)
```

Black paragraph after it, with literal #text and *emphasis*.
