// Command finalize runs the finalize job of a sandboxed step (internal/finalize) from a checkout of
// loom's main.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/finalize"
)

func main() { os.Exit(finalize.Main(".", os.Getenv, os.Stderr)) }
