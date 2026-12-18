// Package prepare is the first job of a sandboxed step (docs/sandbox.md, "Three jobs, three
// VMs"): it reads the step's definition from loom's main and packs the step's commit for the
// sandbox job.
package prepare

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tunnel49/loom/internal/definition"
)

// Output is what prepare hands on.
type Output struct{}

// Run reads step's definition from loom, a checkout of loom's main, never from commit, the
// checkout of the commit the step works on, and writes it to out as definition.yaml. A
// malformed definition stops it before anything is written.
func Run(loom, step, commit, out string) (Output, error) {
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", step+".yaml"))
	if err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	if _, err := definition.Parse(data); err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	return Output{}, os.WriteFile(filepath.Join(out, "definition.yaml"), data, 0o644)
}
