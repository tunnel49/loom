// Command factory-merge runs the workflow factory-merge (internal/factorymerge) from a checkout of loom's
// main: the check of every condition, or, with the argument merge, the merge that may follow it.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/factorymerge"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "merge" {
		os.Exit(factorymerge.Merge(os.Getenv, os.Stderr))
	}
	os.Exit(factorymerge.Check(".", os.Getenv, os.Stderr))
}
