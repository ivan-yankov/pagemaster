.PHONY: build test vet golden-update

build:
	go build -o bin/pgm ./cmd/pgm

test:
	go test ./...

vet:
	go vet ./...

golden-update:
	go test ./... -update
