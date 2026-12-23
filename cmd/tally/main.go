// Command tally counts how often each line occurs on standard input (internal/tally).
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/tally"
)

func main() { os.Exit(tally.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
