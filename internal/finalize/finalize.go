// Package finalize is the last job of a sandboxed step (docs/sandbox.md, "Three jobs, three VMs"):
// it checks the act job's patch against the step's definition, and opens a pull request with it when the
// step works on an issue.
package finalize

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/result"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It checks the
// patch in ARTIFACT_DIR on COMMIT_DIR, a checkout of the commit that step STEP worked on, and leaves its
// changes in the index there. What it found goes to out as one annotation, which GitHub shows on the run page.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	files, err := check(loom, getenv)
	if err != nil {
		annotate(out, "error", err.Error())
		return 1
	}
	annotate(out, "notice", fmt.Sprintf("The patch is within the policy of step %s. It changes:\n%s", getenv("STEP"), list(files)))
	return 0
}

// check gives the files the patch changes, if the step may change them.
func check(loom string, getenv func(string) string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", getenv("STEP")+".yaml"))
	if err != nil {
		return nil, err
	}
	d, err := definition.Parse(data)
	if err != nil {
		return nil, err
	}
	kms, err := envelope.LoomKey(loom, getenv)
	if err != nil {
		return nil, err
	}
	sealed, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "patch.sealed"))
	if err != nil {
		return nil, err
	}
	patch, err := envelope.Open(context.Background(), kms, sealed)
	if err != nil {
		return nil, fmt.Errorf("finalize: decrypting the patch: %w", err)
	}
	r, err := result.Check(d, getenv("COMMIT_DIR"), patch)
	if err != nil {
		return nil, err
	}
	switch {
	case r.Passed():
		return r.Changed, nil
	case r.Refused != "":
		return nil, fmt.Errorf("the patch is rejected: it can't be applied to the step's commit: %s", r.Refused)
	case len(r.Outside) > 0:
		return nil, fmt.Errorf("the patch is rejected: the policy of step %s doesn't allow a change to:\n%s", getenv("STEP"), list(r.Outside))
	}
	return nil, errors.New("the patch changes nothing: the agent's report, at the end of its output in the act job's log, may say why")
}

// list gives the paths, one per line and quoted: the agent chose them.
func list(paths []string) string {
	lines := make([]string, len(paths))
	for i, p := range paths {
		lines[i] = fmt.Sprintf("%q", p)
	}
	return strings.Join(lines, "\n")
}

// annotation escapes text as GitHub reads it in a workflow command: all of it is on the run page,
// and no line of it is a command of its own.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// annotate prints text as a GitHub workflow command that puts it on the run page.
func annotate(out io.Writer, command, text string) {
	fmt.Fprintf(out, "::%s::%s\n", command, annotation.Replace(text))
}
