#!/usr/bin/env bash
# Spike 024: gaps between outline entries, leader and page number, and the
# number box of aligned headings. Needs typst 0.15.1, jq and pdftotext. Writes
# out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
for rule in on off; do
  echo "rule=$rule"
  typst --color never eval --ignore-system-fonts --input rule=$rule --in toc.typ \
    'query(<result>).map(r => r.value)' | jq -r '.[] | "  \(.[0]): \(.[1])"'
  pdf=$(mktemp)
  typst --color never compile --ignore-system-fonts --input rule=$rule --format pdf toc.typ "$pdf"
  # || true: grep fails when it finds nothing.
  echo "  glue: word joiners in the text of the PDF: $(pdftotext -enc UTF-8 "$pdf" - | { grep -o $'\u2060' || true; } | wc -l)"
  rm -f "$pdf"
done | tee out/results.txt
