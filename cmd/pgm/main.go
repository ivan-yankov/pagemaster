// Command pgm is the PageMaster CLI. Wiring only; all logic is in internal/cli.
package main

import (
	"os"

	"github.com/ivan-yankov/pagemaster/internal/cli"
)

// version is set at build time: -ldflags "-X main.version=<v>".
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, version))
}
