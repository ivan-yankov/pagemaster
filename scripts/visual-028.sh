#!/usr/bin/env bash
# Visual check of backlog task 028: title page, boxes, abstract, vertical
# alignment of table cells. Writes projects to build/visual-028 and builds them:
# the same document with title pages left out of the page numbers and counted.
# Then it checks a project with a misplaced title page.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-028
rm -rf "$out"
mkdir -p "$out/skipped" "$out/counted" "$out/error"
cat >"$out/skipped/pgm.yml" <<'YML'
template: article
language: en
title: A Small Report
author: A. Author
content: [main.md]
output: { file: visual-028.pdf }
YML
cat >"$out/skipped/layout.yml" <<'YML'
page: a5
layout:
  header: { left: "{title}", right: "{chapter}" }
  footer: { center: "{page} of {pages}" }
YML
cat >"$out/skipped/styles.yml" <<'YML'
styles:
  titlepage: { align: center, border: { width: 1pt }, padding: 10pt }
  doctitle: { based_on: body, font: { size: 24pt }, bold: true, align: center, spacing: { after_other: 12pt } }
  note:
    kind: box
    based_on: body
    font: { background: "#e8f0ff" }
    border: { width: 1pt }
    padding: 8pt
    valign: top
    spacing: { before_other: 10pt, after_other: 10pt }
  table_header: { valign: bottom }
  table_cell: { valign: center }
YML
cat >"$out/skipped/main.md" <<'MD'
::: {.titlepage}
::: {.doctitle}
A Small Report
:::
A. Author
:::

{toc}

::: {.abstract}
The abstract is a div with its own style.

It has two paragraphs.
:::

# Boxes

The text before the box.

::: {.note}
The first paragraph in the box.

- an item in the box
- another item

The last paragraph in the box.
:::

The text after the box.

## Cells

This paragraph starts at the offset of its heading.

::: {.note}
This box starts at the same offset.
:::

| Short | A header that is long enough to need more than one line in its column |
|---|---|
| middle | A cell with a long text that takes several lines, so that the short cell next to it has free space above and below |
MD
cp "$out"/skipped/* "$out/counted/"
sed -i 's/visual-028/visual-028-counted/' "$out/counted/pgm.yml"
echo '  titlepage: { counts: true }' >>"$out/counted/layout.yml"
cp "$out/skipped/pgm.yml" "$out/error/"
printf 'Text.\n\n- item\n\n  ::: {.titlepage}\n  Title\n  :::\n' >"$out/error/main.md"
for p in skipped counted; do bin/pgm build "$out/$p"; done
echo "PDF: $out/skipped/build/visual-028.pdf"
echo "PDF: $out/counted/build/visual-028-counted.pdf"
echo "--- error (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
