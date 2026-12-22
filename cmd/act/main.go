// Command act runs the act job of a sandboxed step (internal/act) from a checkout of loom's main.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/act"
)

func main() { os.Exit(act.Main(".", os.Getenv, os.Stderr)) }
