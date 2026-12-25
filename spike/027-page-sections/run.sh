#!/usr/bin/env bash
# Spike 027: metadata at page breaks and high headers. Needs typst 0.15.1 and jq.
# Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
result() { typst --color never eval --ignore-system-fonts --input "case=$2" --in "$1" 'query(<result>).first().value' | jq -c .; }
{
  grep -oP '^  "\K[^"]+(?=": \{)' sections.typ | while read -r name; do
    echo "$name: $(result sections.typ "$name")"
  done
  echo "high header: $(result header.typ high)"
} | tee out/results.txt
