package prepare

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// changeDiff writes what the commit that commit has checked out changed from its first parent to
// change.diff in its root, for an agent that reviews it. The checkout holds that parent too.
func changeDiff(commit string) error {
	var refusal bytes.Buffer
	cmd := exec.Command("git", "-C", commit, "diff", "--no-ext-diff", "--no-textconv", "HEAD^", "HEAD", "--")
	cmd.Stderr = &refusal
	diff, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("prepare: reading what the commit changed: git diff: %w\n%s", err, bytes.TrimSpace(refusal.Bytes()))
	}
	return os.WriteFile(filepath.Join(commit, "change.diff"), diff, 0o644)
}
