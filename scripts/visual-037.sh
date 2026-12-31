#!/usr/bin/env bash
# Visual check of backlog task 037: prints the "From LaTeX to Typst" table of
# the user documentation with the finished formula beside each code.
# Usage: scripts/visual-037.sh bg|en
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
bg | en) ;;
*)
	echo "usage: $0 bg|en" >&2
	exit 2
	;;
esac
make -s build
dir=build/visual-037-$1
rm -rf "$dir"
mkdir -p build
bin/pgm init article "$dir" --lang "$1" >/dev/null
: >"$dir/refs.bib"
awk -F'|' '
	/^<!-- snippet: math-table/ { on = 1; next }
	on && /^\|/ {
		row++
		if (row == 1) { print "| LaTeX | Typst | PDF |"; next }
		if (row == 2) { print "|---|---|---|"; next }
		formula = $3
		gsub(/`/, "$", formula)
		print "|" $2 "|" $3 "|" formula "|"
	}
	on && row && !/^\|/ { exit }
' "docs/user/$1/04-math.md" >"$dir/article.md"
bin/pgm build "$dir"
echo "PDF: $(ls "$dir"/build/*.pdf)"
