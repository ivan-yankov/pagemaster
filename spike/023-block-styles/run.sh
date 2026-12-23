#!/usr/bin/env bash
# Spike 023: keep flags across a weak v, and blocks drawn by a show rule on
# labelled metadata. Needs typst 0.15.1 and jq. Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
for rule in on off; do
  echo "rule=$rule"
  typst --color never eval --ignore-system-fonts --input rule=$rule --in keep.typ \
    'query(<result>).map(r => r.value)' | jq -r '.[] | "  \(.[0]): \(.[1])"'
done | tee out/results.txt
