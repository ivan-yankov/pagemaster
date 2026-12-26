#!/usr/bin/env bash
# Visual check of backlog task 031: footnotes, code blocks, inline code, images. Writes
# projects to build/visual-031: one that builds to a PDF, and one with wrong images and an
# unknown code language (errors and a warning).
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-031
rm -rf "$out"
mkdir -p "$out/ok" "$out/error/build"
cat >"$out/ok/pgm.yml" <<'YML'
template: article
language: en
title: Footnotes and code
author: A. Author
content: [main.md]
output: { file: visual-031.pdf }
YML
cat >"$out/ok/layout.yml" <<'YML'
page: a5
layout:
  header: { left: "{title}", right: "{chapter}" }
YML
cat >"$out/ok/styles.yml" <<'YML'
styles:
  titlepage: { align: center, valign: center, border: { width: 1pt }, padding: 10pt }
YML
cat >"$out/ok/main.md" <<'MD'
::: {.titlepage}
Footnotes and code[^title]
:::

[^title]: This note belongs to the title page.

{toc}

# Using `pgm build` here[^head]

[^head]: The note of the heading. It is not in the table of contents.

A paragraph with a note[^one] and with `inline code` between words, *also `in italics`* and **`in bold`**.

[^one]: A longer note, so that its text needs a second line at the bottom of the page and shows the line spacing.

- an item with a note[^item]
- ```go
  // the marker stands alone above this block
  func main() {}
  ```
- the last item

[^item]: The note of the item, with `code` in it.

# Code

```python
def area(r):
	"""A tab at the start of the line."""

	return 3.14159 * r ** 2  # a comment that is long enough to wrap at the right edge of the page
```

The text after the block.

{pagebreak}

::: {.columns n=2}
The first column has a note[^col] of its own.

{colbreak}

The second column has no note.
:::

[^col]: The note of a column stands at the bottom of the page, at full width.
MD
sed 's/visual-031/visual-031-error/' "$out/ok/pgm.yml" >"$out/error/pgm.yml"
touch "$out/error/build/plot.png"
cat >"$out/error/main.md" <<'MD'
![Missing](img/none.png)

![In build](build/plot.png)

![Outside](../other/plot.png)

```golang
x := 1
```
MD
bin/pgm build "$out/ok"
echo "PDF: $out/ok/build/visual-031.pdf"
echo "--- wrong images and an unknown language (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
