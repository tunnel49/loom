// Command use shows what Temporal bills for the builds in its namespace, and opens an issue when a
// limit is passed.
package main

import (
	"context"
	"os"
	"time"

	"github.com/tunnel49/loom/build"
)

func main() {
	os.Exit(build.ReportUse(context.Background(), time.Now(), os.Getenv, os.Stdout, os.Stderr))
}
