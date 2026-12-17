// Package result checks an agent step's patch against its definition in finalize, on the result
// of applying it to finalize's own checkout of the step's commit (docs/sandbox.md, "Finalize
// decides on the result, not on the patch text"; spec step-result).
package result

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
)

// Result is what checking a patch found.
type Result struct {
	// Outside lists the added, changed or deleted paths the policy doesn't allow.
	Outside []string
}

// Passed reports whether the patch may be pushed.
func (r Result) Passed() bool { return len(r.Outside) == 0 }

// git runs git in the checkout, reading no configuration but this call's.
func git(checkout string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", checkout}, args...)...)
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=/nonexistent",
		"PATH=" + os.Getenv("PATH")}
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", args[0], err, stderr.String())
	}
	return out, nil
}

// Check applies the patch to the checkout of the step's commit and checks the paths the result
// changed, never the patch's headers.
func Check(d definition.Definition, checkout string, patch []byte) (Result, error) {
	if _, err := git(checkout, patch, "apply", "--index", "--binary", "-"); err != nil {
		return Result{}, err
	}
	out, err := git(checkout, nil, "diff", "--cached", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil {
		return Result{}, err
	}
	var r Result
	for _, p := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if p != "" && !d.Allowed(p) {
			r.Outside = append(r.Outside, p)
		}
	}
	return r, nil
}
