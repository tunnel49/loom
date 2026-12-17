// Package result judges an agent step's patch against its definition in finalize, on the result
// of applying it to finalize's own checkout of the step's commit (docs/sandbox.md, "Finalize
// decides on the result, not on the patch text"; spec step-result).
package result

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
)

// Result is what judging a patch found.
type Result struct {
	// Outside lists the added, changed or deleted paths the policy doesn't allow.
	Outside []string
	// Unsafe lists the entries the result may hold only where the definition names their path.
	Unsafe []Entry
	// Refused is git's reason when it refuses to apply the patch, such as a write through a
	// link; nothing else is judged then.
	Refused string
}

// Entry is a path the result holds and what it is.
type Entry struct {
	Path string
	Kind string // "symlink", "submodule" or "executable"
}

// Passed reports whether the patch may be pushed.
func (r Result) Passed() bool { return len(r.Outside) == 0 && len(r.Unsafe) == 0 && r.Refused == "" }

// kinds names the modes an entry may have only where the definition names its path.
var kinds = map[string]string{"120000": "symlink", "160000": "submodule", "100755": "executable"}

// emptyTree is git's empty tree. Attributes are read from it, never from the checkout or the
// patch, so no filter or other conversion runs.
const emptyTree = "4b825dc642cb6eb5a25d68b35b5e4f2e04e53c62"

// git runs git in the checkout, reading no configuration but the checkout's and this call's,
// with no hook and no attribute.
func git(checkout string, stdin []byte, args ...string) ([]byte, error) {
	base := []string{"-C", checkout, "--attr-source=" + emptyTree,
		"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}
	cmd := exec.Command("git", append(base, args...)...)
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

// inside reports whether a link at a repository path, with its target as text, stays inside the
// repository and reaches neither .git nor a protected name. The target is never followed.
func inside(link, target string) bool {
	if target == "" || path.IsAbs(target) || strings.ContainsRune(target, 0) {
		return false
	}
	to := path.Join(path.Dir(link), target)
	return to != ".." && !strings.HasPrefix(to, "../") && !definition.Protected(to)
}

// Judge applies the patch to the index of the checkout of the step's commit, never writing its
// working tree, and judges the paths the result changed, never the patch's headers.
func Judge(d definition.Definition, checkout string, patch []byte) (Result, error) {
	if _, err := git(checkout, patch, "apply", "--cached", "--binary", "-"); err != nil {
		return Result{Refused: err.Error()}, nil
	}
	out, err := git(checkout, nil, "diff", "--cached", "--raw", "--no-renames", "-z", "HEAD")
	if err != nil {
		return Result{}, err
	}
	var r Result
	// Each change is ":<old mode> <new mode> <old id> <new id> <status>" then its path.
	fields := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		header, p := strings.Fields(fields[i]), fields[i+1]
		if len(header) != 5 {
			return Result{}, fmt.Errorf("git diff: unexpected change %q", fields[i])
		}
		if !d.Allowed(p) {
			r.Outside = append(r.Outside, p)
		}
		// Only a new entry of such a mode counts: content changed under the same mode doesn't.
		kind, ok := kinds[header[1]]
		if !ok || header[0] == ":"+header[1] || d.Named(p) {
			continue
		}
		if kind == "symlink" {
			target, err := git(checkout, nil, "cat-file", "blob", header[3])
			if err != nil {
				return Result{}, err
			}
			if inside(p, string(target)) {
				continue
			}
		}
		r.Unsafe = append(r.Unsafe, Entry{Path: p, Kind: kind})
	}
	return r, nil
}
