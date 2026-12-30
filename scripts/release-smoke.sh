#!/usr/bin/env bash
# Smoke test of one release archive (.tar.gz) on the platform it is built for:
# runs pgm version, pgm doctor, pgm setup typst, and pgm doctor again, with an
# empty PGM_HOME. Needs the internet, tar and xz.
# Usage: scripts/release-smoke.sh <archive> <version>
set -euo pipefail
if [ $# -ne 2 ]; then
	echo "usage: $0 <archive> <version>" >&2
	exit 2
fi
archive=$1 version=$2

work=$(cd "$(mktemp -d)" && pwd) # pwd: TMPDIR can end in a slash
trap 'rm -rf "$work"' EXIT
tar -xzf "$archive" -C "$work"
pgm=$work/$(basename "$archive" .tar.gz)/pgm
export PGM_HOME=$work/home
cd "$work"

fail() {
	echo "smoke test failed: $*" >&2
	exit 1
}

echo '$ pgm version'
out=$("$pgm" version)
echo "$out"
[ "$(head -n 1 <<<"$out")" = "pgm $version" ] || fail "the version is not $version"

# Exit code 3 is right without Typst (doc 09); 0 means that PATH has the pinned one.
echo '$ pgm doctor'
code=0
"$pgm" doctor || code=$?
echo "exit code $code"
[ "$code" -eq 0 ] || [ "$code" -eq 3 ] || fail "pgm doctor before the setup"

echo '$ pgm setup typst'
"$pgm" setup typst

echo '$ pgm doctor'
out=$("$pgm" doctor) || fail "pgm doctor after the setup"
echo "$out"
grep -qF "($PGM_HOME/bin/typst)" <<<"$out" || fail "pgm doctor does not use the installed Typst"
echo "exit code 0"
