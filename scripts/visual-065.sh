#!/usr/bin/env bash
# Visual check of backlog task 065: the messages for attributes and info string
# text that would have no effect. Runs `pgm check`, then `pgm build`. Works in a
# new temporary directory and removes it at the end.
# Usage: scripts/visual-065.sh heading|math|code|all
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
heading | math | code | all) ;;
*)
	echo "usage: $0 heading|math|code|all" >&2
	exit 2
	;;
esac
make -s build
pgm=$PWD/bin/pgm
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
printf 'name: d\nlanguage: en\ncontent: [m.md]\n' >pgm.yml
heading='# U {color=red width=3}'
math='$$ x $$ {.big size=3}'
code='```python {.numberLines} title="x.py"
x = 1
```'
case "$1" in
heading) printf '%s\n' "$heading" >m.md ;;
math) printf '%s\n' "$math" >m.md ;;
code) printf '%s\n' "$code" >m.md ;;
all) printf '%s\n\n%s\n\n%s\n' "$heading" "$math" "$code" >m.md ;;
esac
echo "m.md:"
cat m.md
for command in check build; do
	echo "pgm $command:"
	status=0
	"$pgm" "$command" . 2>&1 || status=$?
	echo "exit code: $status"
done
if ls build/*.pdf >/dev/null 2>&1; then
	echo "a PDF was written"
else
	echo "no PDF was written"
fi
