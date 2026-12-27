// Command design-page turns a change's design.md into one web page that plays its summary and script
// (internal/designpage). A person runs it from a checkout of loom; no step runs it.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/designpage"
)

func main() { os.Exit(designpage.Main(os.Args[1:], os.Getenv, os.Stderr)) }
