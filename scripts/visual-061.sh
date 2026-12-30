#!/usr/bin/env bash
# Visual check of backlog task 061: the message for a pgm.yml directly in a local
# template. Works in a new temporary directory and removes it at the end.
# Usage: scripts/visual-061.sh init|check|build
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
init | check | build) ;;
*)
	echo "usage: $0 init|check|build" >&2
	exit 2
	;;
esac
make -s build
pgm=$PWD/bin/pgm
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
if [ "$1" = init ]; then
	project=.
	mkdir -p templates/my/scaffold
	printf 'name: {{name}}\n' >templates/my/scaffold/pgm.yml
else
	"$pgm" init article project >/dev/null
	project=project
	mkdir -p project/templates/my
	sed -i.bak 's/^template:.*/template: my/' project/pgm.yml
fi
printf 'output: { file: other.pdf }\nnosuch: 1\n' >"$project/templates/my/pgm.yml"
code=0
case "$1" in
init) "$pgm" init my d || code=$? ;;
check) "$pgm" check --strict project || code=$? ;;
build) "$pgm" build project || code=$? ;;
esac
echo "exit code: $code"
if [ -e d ] || [ -e project/build ]; then
	echo "files were written"
else
	echo "nothing was written"
fi
