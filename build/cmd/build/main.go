// Command build runs the job of .github/workflows/build.yaml (package build).
package main

import (
	"context"
	"os"

	"github.com/tunnel49/loom/build"
)

func main() { os.Exit(build.Main(context.Background(), build.Flows, os.Getenv, os.Stderr)) }
