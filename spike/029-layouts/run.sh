#!/usr/bin/env bash
# Spike 029: page breaks around `set page` and column breaks (breaks.typ), unbreakable
# blocks in columns() (blocks.typ) and the tags of a grid (tags.typ). Needs typst 0.15.1,
# jq and pdfinfo. Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
{
  for file in breaks.typ blocks.typ; do
    echo "== $file"
    grep -oP '^  "\K[^"]+(?=": \{)' "$file" | while read -r name; do
      echo "$name: $(typst --color never eval --ignore-system-fonts --input "case=$name" --in "$file" \
        'query(<result>).first().value' | jq -c .)"
    done
  done
  echo "== tags.typ"
  for grid in yes no; do
    typst --color never compile --ignore-system-fonts --input "grid=$grid" tags.typ "$tmp/$grid.pdf"
    pdfinfo -struct-text "$tmp/$grid.pdf" 2>/dev/null | grep -v '^ *\(Object\|/Placement\)' >"$tmp/$grid.txt"
  done
  echo "-- with a grid"
  cat "$tmp/yes.txt"
  echo "-- without a grid"
  cat "$tmp/no.txt"
} >out/results.txt
