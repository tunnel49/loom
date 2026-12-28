// Command untested-lines names the changed lines of a Go module that no test runs (spec untested-lines).
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/untestedlines"
)

func main() { os.Exit(untestedlines.Main(os.Args[1:], os.Stdout)) }
