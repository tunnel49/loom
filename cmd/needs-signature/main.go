// Command needs-signature says whether a job may go on only with the signed copy of its Task (internal/signedbuilds).
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/signedbuilds"
)

func main() { os.Exit(signedbuilds.Main(".", os.Getenv, os.Stdout)) }
