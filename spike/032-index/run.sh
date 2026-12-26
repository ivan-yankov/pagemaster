#!/usr/bin/env bash
# Spike 032: marks of index terms (marks.typ): copies in the outline and in repeated table
# headers, page breaks next to a mark, and quotes and spaces next to it. Needs typst 0.15.1
# and jq. Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
grep -oP '^  "\K[^"]+(?=": )' marks.typ | while read -r name; do
  echo "$name: $(typst --color never eval --ignore-system-fonts --input "case=$name" --in marks.typ \
    'query(<result>).first().value' | jq -c .)"
done >out/results.txt
