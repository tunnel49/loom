// Command signed-task gets the newest approved copy of a Task, for .github/actions/signed-task.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/signedtask"
)

func main() { os.Exit(signedtask.Main(os.Getenv, os.Stdout)) }
