#!/usr/bin/env bash
# Visual check of backlog task 027: page size, header and footer, page number
# sections and {pagebreak}. Writes a small book and a project with a wrong
# placeholder to build/visual-027, builds the first and checks the second.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-027
rm -rf "$out"
mkdir -p "$out/book" "$out/error"
cat >"$out/book/pgm.yml" <<'YML'
template: article
language: en
title: A Small Book
author: [A. Author, B. Author]
content: [main.md]
output: { file: visual-027.pdf }
text: { smart_quotes: true }
YML
cat >"$out/book/layout.yml" <<'YML'
page: a5
layout:
  header: { left: "{title}", right: "{chapter}" }
  footer: { left: "{author}", center: "", right: "{page} of {pages}" }
YML
{
  printf '{pages format=roman start=1}\n\n{toc}\n\n# Preface {-}\n\nRoman page numbers.\n\n{pagebreak}\n\nThe second roman page.\n\n'
  printf '{pages format=arabic start=1}\n\n# The "first" chapter\n\nArabic page numbers start again.\n\n'
  printf '{pagebreak}\n\n{pagebreak}\n\nThe page before this one is empty.\n\n# A long chapter title that needs more than one line in the header\n\nEnd.\n'
} >"$out/book/main.md"
sed 's/visual-027/visual-027-error/' "$out/book/pgm.yml" >"$out/error/pgm.yml"
printf 'layout:\n  footer: { center: "{pgae}" }\n' >"$out/error/layout.yml"
printf 'Text.\n' >"$out/error/main.md"
bin/pgm build "$out/book"
echo "PDF: $out/book/build/visual-027.pdf"
echo "--- error (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
