// Command testhook is the hook that runs a step's Go tests when the agent says that it is done (spec agent-sandbox). It is
// built by the act job and mounted in the agent's container.
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/testhook"
)

func main() { os.Exit(testhook.Main(os.Args[1:], os.Stdin, os.Stdout)) }
