package prepare

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// leftMain says where the pull request of the commit that commit has checked out left main, which GitHub's API names
// (REPOSITORY, GITHUB_API_URL, GH_TOKEN), and whether the commit is on main, where it is that commit itself. Else the
// checkout is made to hold the commit where it left main too.
func leftMain(commit string, getenv func(string) string) (base string, onMain bool, err error) {
	head, err := git(commit, "rev-parse", "HEAD")
	if err != nil {
		return "", false, fmt.Errorf("prepare: reading the commit's ID: %w", err)
	}
	head = strings.TrimSpace(head)
	var compared struct {
		MergeBase struct{ SHA string } `json:"merge_base_commit"`
	}
	if err := github.Call(getenv, http.MethodGet, "/repos/"+getenv("REPOSITORY")+"/compare/main..."+head, nil, &compared); err != nil {
		return "", false, fmt.Errorf("prepare: asking GitHub where the commit left main: %w", err)
	}
	from := compared.MergeBase.SHA
	switch {
	case from == "":
		return "", false, fmt.Errorf("prepare: GitHub doesn't say where the commit left main")
	case from == head:
		return head, true, nil
	}
	if _, err := git(commit, "fetch", "--quiet", "--depth=1", "origin", from); err != nil {
		return "", false, fmt.Errorf("prepare: getting the commit where the commit left main: %w", err)
	}
	return from, false, nil
}

// changeDiff writes what the pull request of the commit that commit has checked out changed to change.diff in its
// root, for an agent that reviews it: what changed from the commit where the pull request left main (leftMain). For a commit on main
// that is the commit itself, and the diff is from its first parent, which the checkout holds. It says whether the commit
// is on main, and where the pull request left it.
func changeDiff(commit string, getenv func(string) string) (base string, onMain bool, err error) {
	base, onMain, err = leftMain(commit, getenv)
	if err != nil {
		return "", false, err
	}
	from := base
	if onMain {
		from = "HEAD^"
	}
	diff, err := git(commit, "diff", "--no-ext-diff", "--no-textconv", from, "HEAD", "--")
	if err != nil {
		return "", false, fmt.Errorf("prepare: reading what the commit changed: %w", err)
	}
	return base, onMain, os.WriteFile(filepath.Join(commit, "change.diff"), []byte(diff), 0o644)
}

// git runs git in dir and gives its output. Its failure says what git said.
func git(dir string, args ...string) (string, error) {
	var refusal bytes.Buffer
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Stderr = &refusal
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", args[0], err, bytes.TrimSpace(refusal.Bytes()))
	}
	return string(out), nil
}
