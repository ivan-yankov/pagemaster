#!/usr/bin/env bash
# Runs one case of sweep.typ; the arguments are key=value inputs. Prints one line, in one write,
# so that parallel runs do not mix.
set -u
cd "$(dirname "$0")"
file=$1; shift
args=(); for kv in "$@"; do args+=(--input "$kv"); done
err=$(mktemp); trap 'rm -f "$err"' EXIT
res=$(typst --color never eval --ignore-system-fonts "${args[@]}" --in "$file" 'query(<result>).first().value' 2>"$err" | jq -r 'to_entries | map("\(.key)=[\(.value)]") | join("  ")')
warn=$(grep -E '^(warning|error)' "$err" | sort -u | head -3 | tr '\n' ' ')
printf '%s\n' "$*: ${res:-FAILED} $warn"
