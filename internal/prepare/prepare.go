// Package prepare is the first job of a sandboxed step (docs/sandbox.md, "Three jobs, three
// VMs"): it reads the step's definition from loom's main and packs the step's commit for the
// act job.
package prepare

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// Output is what prepare hands on beside its files.
type Output struct {
	// SHA256 is workspace.tar's SHA-256, in hex, for the act job to check what it unpacks.
	SHA256 string
	// OnMain says that the commit of a step that reviews is on main.
	OnMain bool
	// Placed says what became of the approved change of the signed copy (put.go).
	Placed Placed
}

// ObjectFormat is the file of Run's output that names the object format of the commit's repository,
// sha1 or sha256, for the act job to make its patch in that format.
const ObjectFormat = "object-format"

// Run reads step's definition from loom (in the sandbox that getenv gives as SANDBOX, if any), a checkout of loom's main, never from commit, the
// checkout of the commit the step works on, and writes it to out as definition.yaml, beside
// workspace.tar and object-format, the commit packed by workspace.Pack with the Go modules it needs, which come from
// proxy (modules), and for a step that reviews, what the commit changed (changeDiff, for which getenv gives REPOSITORY, GITHUB_API_URL and GH_TOKEN). A malformed definition, or one with no instructions, or a module that can't be had,
// stops it before anything is written.
func Run(loom, step, commit, out, proxy string, getenv func(string) string) (Output, error) {
	sandbox := ""
	if getenv != nil {
		sandbox = getenv("SANDBOX")
	}
	file, err := definition.File(step, sandbox)
	if err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", file))
	if err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %w", step, err)
	}
	d, err := definition.Parse(data)
	if err != nil {
		return Output{}, fmt.Errorf("prepare: step %q: %s: %w", step, file, err)
	}
	// The default image is the act job's to find; a named one is looked for here, so that nothing is uploaded for a step
	// that can't run.
	if d.Image != "" {
		if _, err := os.Stat(filepath.Join(loom, "config", "sandbox", d.Image)); err != nil {
			return Output{}, fmt.Errorf("prepare: step %q: the image that %s names: %w", step, file, err)
		}
	}
	if strings.TrimSpace(d.Instructions) == "" {
		return Output{}, fmt.Errorf("prepare: step %q: the definition has no instructions for the agent", step)
	}
	var onMain bool
	var base string
	puts := putsChange(step, d, getenv)
	switch {
	case d.Result == definition.Findings:
		if base, onMain, err = changeDiff(commit, getenv); err != nil {
			return Output{}, err
		}
	case puts && step == definition.Fix:
		if base, onMain, err = leftMain(commit, getenv); err != nil {
			return Output{}, err
		}
	}
	var placed Placed
	if puts {
		if placed, err = putChange(step, d, commit, out, base, onMain, getenv); err != nil {
			return Output{}, err
		}
	}
	if err := packages(commit, d, proxy); err != nil {
		return Output{}, err
	}
	format, err := objectFormat(commit)
	if err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(filepath.Join(out, ObjectFormat), []byte(format), 0o644); err != nil {
		return Output{}, err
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
	return Output{SHA256: fmt.Sprintf("%x", h.Sum(nil)), OnMain: onMain, Placed: placed}, f.Close()
}

// objectFormat gives the object format of the repository the commit is checked out of, sha1 or
// sha256. A folder with no .git has none, and gets sha1, which is what git makes a patch in by default.
func objectFormat(commit string) (string, error) {
	if _, err := os.Lstat(filepath.Join(commit, ".git")); os.IsNotExist(err) {
		return "sha1", nil
	}
	var refusal bytes.Buffer
	cmd := exec.Command("git", "-C", commit, "rev-parse", "--show-object-format")
	cmd.Stderr = &refusal
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("prepare: reading the commit's object format: git rev-parse: %w\n%s", err, bytes.TrimSpace(refusal.Bytes()))
	}
	return strings.TrimSpace(string(out)), nil
}
