// Command api-credits signs the job act in to Claude's API with the plan's monthly API credits (internal/apicredits).
package main

import (
	"os"

	"github.com/tunnel49/loom/internal/apicredits"
)

func main() { os.Exit(apicredits.Main("https://api.anthropic.com", os.Getenv, os.Stdout)) }
