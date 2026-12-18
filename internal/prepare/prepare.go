// Package prepare is the first job of a sandboxed step (docs/sandbox.md, "Three jobs, three
// VMs"): it reads the step's definition from loom's main and packs the step's commit for the
// sandbox job.
package prepare

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// Output is what prepare hands on beside its files.
type Output struct {
	// SHA256 is workspace.tar's SHA-256, in hex, for the sandbox job to check what it unpacks.
	SHA256 string
}

// Run reads step's definition from loom, a checkout of loom's main, never from commit, the
// checkout of the commit the step works on, and writes it to out as definition.yaml, beside
// workspace.tar, the commit packed by workspace.Pack. A malformed definition stops it before
// anything is written.
func Run(loom, step, commit, out string) (Output, error) {
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", step+".yaml"))
	if err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	if _, err := definition.Parse(data); err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	if err := os.WriteFile(filepath.Join(out, "definition.yaml"), data, 0o644); err != nil {
		return Output{}, err
	}
	f, err := os.Create(filepath.Join(out, "workspace.tar"))
	if err != nil {
		return Output{}, err
	}
	h := sha256.New()
	if err := workspace.Pack(commit, io.MultiWriter(f, h)); err != nil {
		f.Close()
		return Output{}, fmt.Errorf("prepare: packing the commit: %w", err)
	}
	return Output{SHA256: fmt.Sprintf("%x", h.Sum(nil))}, f.Close()
}
