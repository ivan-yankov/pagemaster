#!/usr/bin/env bash
# Visual check of backlog task 059: the message for the front matter key abstract,
# a document changed as its hint says, and several keys that are not allowed.
# Usage: scripts/visual-059.sh abstract|div|keys
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
abstract | div | keys) ;;
*)
	echo "usage: $0 abstract|div|keys" >&2
	exit 2
	;;
esac
make -s build
dir=testdata/visual/059/$1
code=0
bin/pgm build "$dir" || code=$?
echo "exit code: $code"
if [ "$code" -eq 0 ]; then
	echo "PDF: $dir/build/visual-059-$1.pdf"
fi
