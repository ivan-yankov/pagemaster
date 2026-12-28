#!/usr/bin/env bash
# Visual check of backlog task 051: hard line breaks and raw Typst. Builds one
# project to a PDF and one that must fail: with a Typst error inside a raw block,
# and with --no-raw.
# Usage: scripts/visual-051.sh [ok|typst-error|no-raw]...   (default: all)
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/051
must_fail() {
  local code=0
  "$@" || code=$?
  echo "exit code: $code"
  [ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
}
[ $# -gt 0 ] || set -- ok typst-error no-raw
for part in "$@"; do
  case $part in
    ok)
      bin/pgm build "$dir/ok"
      echo "PDF: $dir/ok/build/visual-051-ok.pdf" ;;
    typst-error) must_fail bin/pgm build "$dir/error" ;;
    no-raw) must_fail bin/pgm check --no-raw "$dir/error" ;;
    *) echo "unknown part: $part (want ok, typst-error or no-raw)" >&2; exit 2 ;;
  esac
done
