#!/usr/bin/env bash
# Visual check of backlog task 035: builds a copy of an example project, so
# that examples/ stays clean.
# Usage: scripts/visual-035.sh article|book
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
article | book) ;;
*)
	echo "usage: $0 article|book" >&2
	exit 2
	;;
esac
make -s build
dir=build/visual-035-$1
rm -rf "$dir"
mkdir -p build
cp -R "examples/$1" "$dir"
bin/pgm check "$dir"
bin/pgm build "$dir"
echo "PDF: $(ls "$dir"/build/*.pdf)"
