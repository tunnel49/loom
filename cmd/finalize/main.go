// Command finalize runs the finalize job of a sandboxed step (internal/finalize) from a checkout of
// loom's main: the check of the patch, or, with the argument open-pull-request, what follows it.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/finalize"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "open-pull-request" {
		os.Exit(finalize.OpenPullRequest(os.Getenv, os.Stderr))
	}
	os.Exit(finalize.Main(".", os.Getenv, os.Stderr))
}
