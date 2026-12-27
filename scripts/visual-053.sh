#!/usr/bin/env bash
# Visual check of backlog task 053: messages of pgm for a missing font, a font
# name with a line break, a character without a glyph and an empty --typst-path.
# Usage: scripts/visual-053.sh fonts|glyph|path
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/053
code=0
case "${1:-}" in
fonts) bin/pgm build "$dir/fonts" || code=$? ;;
glyph) bin/pgm build "$dir/glyph" || code=$? ;;
path) bin/pgm doctor --typst-path "" || code=$? ;;
*)
	echo "usage: $0 fonts|glyph|path" >&2
	exit 2
	;;
esac
echo "exit code: $code"
