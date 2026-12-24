#!/usr/bin/env bash
# Spike 026: captions, block equations, image sizes and sticky blocks. Needs
# typst 0.15.1 and jq. Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
typst --color never eval --ignore-system-fonts --in elements.typ \
  'query(<result>).map(r => r.value)' | jq -r '.[] | "\(.[0]): \(.[1])"' | tee out/results.txt
