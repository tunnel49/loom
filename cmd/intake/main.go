// Command intake puts the open pull requests of the Weave board's repositories on the board
// (internal/intake), from a checkout of loom.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/intake"
)

func main() {
	os.Exit(intake.Main(".", os.Getenv, os.Stderr))
}
