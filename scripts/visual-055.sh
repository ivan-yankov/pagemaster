#!/usr/bin/env bash
# Visual check of backlog task 055: raw text in math. The first project builds;
# the second has unclosed raw text and must give three errors and no PDF.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/055
bin/pgm build "$dir/closed"
echo "PDF: $dir/closed/build/visual-055.pdf"
echo "--- unclosed raw text: errors expected"
code=0
bin/pgm build "$dir/unclosed" || code=$?
echo "exit code: $code"
find "$dir/unclosed" -name '*.pdf' | sed 's/^/unexpected PDF: /'
