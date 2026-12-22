// Command prepare runs the prepare job of a sandboxed step (internal/prepare) from a checkout of
// loom's main.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/prepare"
)

func main() { os.Exit(prepare.Main(".", os.Getenv, os.Stderr)) }
