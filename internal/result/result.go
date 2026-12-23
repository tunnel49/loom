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
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/definition"
)

// Result is what checking a patch found.
type Result struct {
	// Changed lists the added, changed or deleted paths.
	Changed []string
	// Outside lists those of them the policy doesn't allow.
	Outside []string
	// Refused is git's reason when it refuses to apply the patch, such as a write through a
	// link; nothing else is checked then.
	Refused string
}

// Passed reports whether the patch may be pushed: it changes something, all of it allowed.
func (r Result) Passed() bool { return len(r.Changed) > 0 && len(r.Outside) == 0 && r.Refused == "" }

// git runs git in the checkout, reading no configuration but the checkout's and this call's,
// with no hook and no attribute. Attributes are read from git's empty tree, never from the checkout
// or the patch, so no filter or other conversion runs.
func git(checkout string, stdin []byte, args ...string) ([]byte, error) {
	// Its name depends on the repository's object format, SHA-1 or SHA-256.
	emptyTree, err := run(checkout, nil, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return nil, fmt.Errorf("git hash-object: %w", err)
	}
	out, err := run(checkout, stdin, append([]string{"--attr-source=" + strings.TrimSpace(string(emptyTree)),
		"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

// run runs git in the checkout, reading no configuration but the checkout's.
func run(checkout string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", checkout}, args...)...)
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=/nonexistent",
		"PATH=" + os.Getenv("PATH")}
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}
	return out, nil
}

// changed gives the paths that differ between the checkout's index and the step's commit.
func changed(checkout string) ([]string, error) {
	out, err := git(checkout, nil, "diff", "--cached", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// Check applies the patch to the index of the checkout of the step's commit, never writing its
// working tree, and checks the paths the result changed, never the patch's headers.
func Check(d definition.Definition, checkout string, patch []byte) (Result, error) {
	if len(patch) == 0 { // git would refuse it as no patch at all
		return Result{}, nil
	}
	// First without the patch, so that what is wrong with git or the checkout isn't blamed on the patch.
	if _, err := changed(checkout); err != nil {
		return Result{}, err
	}
	if _, err := git(checkout, patch, "apply", "--cached", "--binary", "-"); err != nil {
		return Result{Refused: err.Error()}, nil
	}
	paths, err := changed(checkout)
	if err != nil {
		return Result{}, err
	}
	r := Result{Changed: paths}
	for _, p := range paths {
		if !d.Allowed(p) {
			r.Outside = append(r.Outside, p)
		}
	}
	return r, nil
}

// Push commits the checkout's index, as Check left it, on top of the step's commit and pushes
// it to the step's branch on remote, never forced, so the branch only moves forward from the
// step's commit. The commit's modes come from git's index, never from the sandbox.
func Push(checkout, remote, branch, message string) error {
	tree, err := git(checkout, nil, "write-tree")
	if err != nil {
		return err
	}
	commit, err := git(checkout, []byte(message), "-c", "user.name=Loom", "-c",
		"user.email=loom@users.noreply.github.com", "commit-tree", strings.TrimSpace(string(tree)), "-p", "HEAD")
	if err != nil {
		return err
	}
	_, err = git(checkout, nil, "push", "--quiet", remote,
		strings.TrimSpace(string(commit))+":refs/heads/"+branch)
	return err
}

// PullRequestBody writes the pull request's body from its fixed template. The agent's summary
// is the only text from the agent in it, inside a code fence longer than the longest run of
// backticks in the summary, so the summary can't close the fence and add live links, images,
// mentions or closing keywords.
func PullRequestBody(summary string) string {
	note := ""
	if len(summary) > SummaryLimit {
		cut := SummaryLimit
		for cut > 0 && !utf8.RuneStart(summary[cut]) {
			cut--
		}
		summary = summary[:cut]
		note = fmt.Sprintf("\n(The summary was cut at %d bytes.)\n", SummaryLimit)
	}
	fence := strings.Repeat("`", max(3, longestRun(summary, '`')+1))
	return "Opened by Loom's sandbox from an agent step. Review the diff; the agent's summary " +
		"below is its own text, shown as written.\n" + fence + "text\n" + summary + "\n" + fence + "\n" + note
}

// SummaryLimit is the most bytes of the agent's summary the body holds.
const SummaryLimit = 16 << 10

// longestRun is the length of the longest run of c in s.
func longestRun(s string, c byte) int {
	longest, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}
