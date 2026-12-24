#!/usr/bin/env bash
# Visual check of backlog task 024: heading numbers and the table of contents.
# Two projects that build to a PDF and one that must fail with two errors.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/024
for p in default variants; do
  bin/pgm build "$dir/$p"
  echo "PDF: $dir/$p/build/visual-024-$p.pdf"
done
echo "--- error (must fail with exit code 1)"
code=0
bin/pgm build "$dir/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
