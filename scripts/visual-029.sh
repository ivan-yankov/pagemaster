#!/usr/bin/env bash
# Visual check of backlog task 029: page layouts, columns, keep rules, lists of
# figures and tables. Writes a project to build/visual-029 and builds it, then
# checks a project with an unknown layout name.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-029
rm -rf "$out"
mkdir -p "$out/doc" "$out/error"
cp -r testdata/visual/026/images "$out/doc/"
cat >"$out/doc/pgm.yml" <<'YML'
template: article
language: en
title: Layouts and Columns
author: A. Author
content: [main.md]
output: { file: visual-029.pdf }
YML
cat >"$out/doc/layout.yml" <<'YML'
page: a5
layout:
  footer: { center: "{page} of {pages}" }
  page_layouts:
    landscape: { page: { width: 210mm, height: 148mm } }
YML
{
  printf '{lof}\n\n{lot}\n\n{pagebreak}\n\n# Columns\n\n'
  for i in $(seq 1 14); do printf 'Line %s before the columns.\n\n' "$i"; done
  printf '::: {.columns n=2}\n![The tall figure keeps its size](images/tall.svg){#fig:tall}\n\n{colbreak}\n\nText in the second column, next to the figure.\n\n$$ a = b $$ {#eq:one}\n:::\n\nText after the columns, with the full width.\n\n'
  printf '1. ::: {.columns n=2}\n   ![Left](images/plot.svg){#fig:left}\n\n   {colbreak}\n\n   ![Right](images/plot.svg){#fig:right}\n   :::\n\n'
  printf '{layout landscape}\n\n# A landscape page\n\n| Quantity | Value |\n|:--|--:|\n| Mass | 3.5 |\n\n: A wide table {#tbl:wide}\n\n'
  printf '{layout default}\n\n# Portrait again\n\nEnd.\n'
} >"$out/doc/main.md"
sed 's/visual-029/visual-029-error/' "$out/doc/pgm.yml" >"$out/error/pgm.yml"
printf '{layout landscpe}\n\nText.\n' >"$out/error/main.md"
bin/pgm build "$out/doc"
echo "PDF: $out/doc/build/visual-029.pdf"
echo "--- error (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
