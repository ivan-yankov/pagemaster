#!/usr/bin/env bash
# one.sh <pgm> <project> <library> <pdf>: builds a project with the real pgm, then compiles its build/ again
# with another library and the same flags as pgm. "-" as library: only pgm build.
set -eu
pgm=$1 dir=$2 lib=$3 pdf=$4
(cd "$dir" && "$pgm" build >&2)
name=$(sed -n 's/^name: *"\?\([^"]*\)"\?.*/\1/p' "$dir/pgm.yml")
if [ "$lib" = - ]; then cp "$dir/build/$name.pdf" "$pdf"; exit; fi
cp "$lib" "$dir/build/pgm.typ"
fonts=(); [ ! -d "$dir/fonts" ] || fonts=(--font-path fonts)
abs=$(realpath -m "$pdf")
(cd "$dir" && typst --color never compile --root . --creation-timestamp 0 "${fonts[@]}" build/main.typ "$abs")
