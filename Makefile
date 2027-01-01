.PHONY: build test vet golden-update release

# The version comes from the git tag, without the leading "v" (doc 12); "dev" without git.
VERSION ?= $(or $(patsubst v%,%,$(shell git describe --tags --always --dirty 2>/dev/null)),dev)

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pgm ./cmd/pgm

test:
	go test ./...

vet:
	go vet ./...

# Only the packages whose tests define -update; the others fail on it.
golden-update:
	go test ./internal/cli ./internal/emit ./internal/fonts ./internal/md -update

# Archives and checksums in dist/. Needs a tag, or VERSION=<version>.
release:
	scripts/release.sh "$(VERSION)"
