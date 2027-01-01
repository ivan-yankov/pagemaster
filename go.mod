module github.com/ivan-yankov/pagemaster

go 1.22

// For CI and the release binaries: a supported Go that writes LC_UUID into macOS binaries.
toolchain go1.27.5

require (
	github.com/yuin/goldmark v1.8.8
	go.yaml.in/yaml/v3 v3.0.6
)
