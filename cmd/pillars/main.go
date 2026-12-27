// Command pillars scores the project's pillars from one week of pull requests (internal/pillars).
package main

import (
	"os"
	"time"

	"github.com/tunnel49/loom/internal/pillars"
)

func main() {
	os.Exit(pillars.Main(os.Args[1:], os.Getenv, time.Now, os.Stdout, os.Stderr))
}
