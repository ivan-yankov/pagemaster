#!/usr/bin/env bash
# Visual check of backlog task 058: messages for margins, a page layout entry and
# columns that leave no room for text, and a page with the most columns allowed.
# Usage: scripts/visual-058.sh margins|entry|columns|limit
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
margins | entry | columns | limit) ;;
*)
	echo "usage: $0 margins|entry|columns|limit" >&2
	exit 2
	;;
esac
make -s build
dir=testdata/visual/058/$1
code=0
bin/pgm build "$dir" || code=$?
echo "exit code: $code"
if [ "$code" -eq 0 ]; then
	echo "PDF: $dir/build/visual-058-$1.pdf"
fi
