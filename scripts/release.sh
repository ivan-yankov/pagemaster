#!/usr/bin/env bash
# Builds the release archives and their checksums in dist/ (git-ignored).
# Usage: scripts/release.sh <version>, e.g. 0.1.0 or 0.1.0-rc.1, without "v".
# Needs Go, tar, and sha256sum or shasum.
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:-}
if ! [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
	echo "usage: $0 <version>, e.g. 0.1.0 or 0.1.0-rc.1 (got \"$version\")" >&2
	exit 2
fi

# The embedded fonts, one path per line, as the go:embed line in assets/ names them (D-73). Every
# file that is not a font is a licence, and every family must have one.
fonts=$(go list -f '{{join .EmbedFiles "\n"}}' ./assets | sed -n '/^fonts\//p')
licences=$(sed '/\.ttf$/d' <<<"$fonts")
families() { cut -d / -f 2 <<<"$1" | sort -u; }
if [ -z "$licences" ] || [ "$(families "$licences")" != "$(families "$fonts")" ]; then
	echo "$0: an embedded font family has no licence file in assets/fonts/" >&2
	exit 1
fi

dist=dist
rm -rf "$dist"
mkdir -p "$dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# notices <dir> copies the licences of pgm and of the embedded fonts into dir.
notices() {
	cp LICENSE THIRD-PARTY.md "$1"
	local file family
	while IFS= read -r file; do
		family=$(basename "$(dirname "$file")")
		mkdir -p "$1/licenses/$family"
		cp "assets/$file" "$1/licenses/$family/"
	done <<<"$licences"
}

# build <os> <arch> creates the directory of one archive in $work.
build() {
	CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w -X main.version=$version" \
		-o "$work/pgm_${version}_$1_$2/pgm" ./cmd/pgm
}

for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${platform%/*} arch=${platform#*/}
	build "$os" "$arch"
	name=pgm_${version}_${os}_$arch
	notices "$work/$name"
	tar -czf "$dist/$name.tar.gz" -C "$work" "$name"
done

cd "$dist"
if command -v sha256sum >/dev/null; then
	sha256sum pgm_* >SHA256SUMS
else
	shasum -a 256 pgm_* >SHA256SUMS
fi
cat SHA256SUMS
