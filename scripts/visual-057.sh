#!/usr/bin/env bash
# Visual check of backlog task 057: a short quote, a quote with a list, a heading
# and elements, nested quotes and quotes in list items.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/057
bin/pgm build "$dir"
echo "PDF:   $dir/build/visual-057.pdf"
echo "Typst: $dir/build/body.typ"
