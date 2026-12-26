#!/usr/bin/env bash
# Visual check of backlog task 056: inline math of normal height and tall, in
# paragraphs, a bold heading, the table of contents, a list and a table.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/056
bin/pgm build "$dir"
echo "PDF:   $dir/build/visual-056.pdf"
echo "Typst: $dir/build/body.typ"
