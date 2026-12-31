#!/usr/bin/env bash
# Visual check of backlog task 064: the messages for input that would lose content
# or settings. Runs `pgm check`, then `pgm build`. Works in a new temporary
# directory and removes it at the end.
# Usage: scripts/visual-064.sh encoding|bib|no-content|empty|names
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
encoding | bib | no-content | empty | names) ;;
*)
	echo "usage: $0 encoding|bib|no-content|empty|names" >&2
	exit 2
	;;
esac
make -s build
pgm=$PWD/bin/pgm
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
printf 'name: d\nlanguage: en\ncontent: [m.md]\n' >pgm.yml
printf 'Some text.\n' >m.md
case "$1" in
# \317\360 are Cyrillic letters in cp1251.
encoding) printf 'First line.\n\n# \317\360\n' >m.md ;;
bib)
	printf 'bibliography: r.bib\n' >>pgm.yml
	printf 'Text [@a].\n\n{bibliography}\n' >m.md
	printf '@book{a,\n  title = {\317\360}\n}\n' >r.bib
	;;
no-content) : >pgm.yml ;;
empty) : >m.md ;;
names)
	mkdir locales
	printf 'page: { size: a5 }\n' >layout.yaml
	printf '{}\n' | tee styles.yaml >style.yml
	printf 'names: { contents: "MYTOC" }\n' >locales/en.yaml
	;;
esac
for command in check build; do
	echo "pgm $command:"
	code=0
	"$pgm" "$command" . 2>&1 || code=$?
	echo "exit code: $code"
done
if ls build/*.pdf >/dev/null 2>&1; then
	echo "a PDF was written"
else
	echo "no PDF was written"
fi
