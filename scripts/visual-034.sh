#!/usr/bin/env bash
# Visual check of backlog task 034: pgm add in a fresh book, with the resulting
# PDF, and the messages of refused commands.
# Usage: scripts/visual-034.sh book|errors
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
book | errors) ;;
*)
	echo "usage: $0 book|errors" >&2
	exit 2
	;;
esac
make -s build
pgm=$PWD/bin/pgm
dir=build/visual-034-$1
rm -rf "$dir"
"$pgm" init book "$dir" --name "visual-034-$1" --lang en >/dev/null
cp "$dir/pgm.yml" "$dir/pgm.yml.old"

run() {
	echo "\$ pgm add $*"
	local code=0
	(cd "$dir" && "$pgm" add "$@") || code=$?
	echo "exit code: $code"
	echo
}

if [ "$1" = book ]; then
	run chapter getting-started
	run appendix extra-tables
	diff "$dir/pgm.yml.old" "$dir/pgm.yml" || true
	"$pgm" build "$dir"
	echo "PDF: $dir/build/visual-034-book.pdf"
else
	touch "$dir/appendices/z-last.md"
	run appendix extra-tables
	sed -i.bak '/^  - /d; s/^content:.*/content: [chapters\/01-introduction.md]/' "$dir/pgm.yml"
	run chapter getting-started
fi
