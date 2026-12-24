#!/usr/bin/env bash
# Visual check of backlog task 026: equations, figures, schemes, tables, the
# appendix and references. Builds copies of testdata/visual/026 in
# build/demo-elements, one for each language of the labels.
# Usage: scripts/demo-elements.sh [en|bg]...   (default: both)
set -euo pipefail
cd "$(dirname "$0")/.."
[ $# -gt 0 ] || set -- en bg
for lang in "$@"; do
  case $lang in
    en | bg) ;;
    *) echo "unknown language: $lang (want en or bg)" >&2; exit 2 ;;
  esac
done
for lang in "$@"; do
  out=build/demo-elements/$lang
  rm -rf "$out"
  mkdir -p "$out"
  cp -r testdata/visual/026/. "$out/"
  sed -i.bak "s/^language: en.*/language: $lang/" "$out/pgm.yml"
  go run ./cmd/pgm build "$out"
  echo "PDF: $out/build/demo-elements.pdf"
done
