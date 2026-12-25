#!/usr/bin/env bash
# Spike 028: content that is higher than the page body, and sticky blocks in pad. Needs typst 0.15.1 and jq.
# Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
{
grep -oP '^  "\K[^"]+(?=": )' titlepage.typ | while read -r name; do
  echo "$name: $(typst --color never eval --ignore-system-fonts --input "case=$name" --in titlepage.typ \
    'query(<result>).first().value' | jq -c .)"
done
echo "sticky: $(typst --color never eval --ignore-system-fonts --in sticky.typ 'query(<result>).first().value')"
} | tee out/results.txt
