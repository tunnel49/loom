// Package patch records the agent's workspace before it starts and, once it has stopped, makes
// the patch of its changes: the only thing that leaves the sandbox (docs/sandbox.md, "What
// crosses between jobs: a patch, not the workspace").
package patch

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// emptyTree is git's empty tree. Attributes are read from it, never from the workspace.
const emptyTree = "4b825dc642cb6eb5a25d68b35b5e4f2e04e53c62"

// git runs git on the workspace with the repository kept in store, outside it. No configuration
// but this call's is read, and nothing in the workspace (attributes, ignore files, hooks) changes
// what git does.
func git(workspace, store string, index string, args ...string) ([]byte, error) {
	base := []string{
		"--git-dir=" + store, "--work-tree=" + workspace, "--attr-source=" + emptyTree,
		"-c", "core.hooksPath=/dev/null", "-c", "core.excludesFile=/dev/null",
		"-c", "core.fsmonitor=false", "-c", "core.symlinks=true", "-c", "core.fileMode=true",
		"-c", "core.autocrlf=false", "-c", "safe.directory=*",
	}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=/nonexistent",
		"GIT_INDEX_FILE=" + filepath.Join(store, index), "PATH=" + os.Getenv("PATH")}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", args[0], err, stderr.String())
	}
	return out, nil
}

// snapshot adds every file of the workspace, ignored or not, to the named index and returns its
// tree.
func snapshot(workspace, store, index string) (string, error) {
	if _, err := git(workspace, store, index, "add", "--all", "--force", "."); err != nil {
		return "", err
	}
	tree, err := git(workspace, store, index, "write-tree")
	return strings.TrimSpace(string(tree)), err
}

// Record records the workspace as handed in, in the folder store.
func Record(workspace, store string) error {
	if _, err := git(workspace, store, "index", "init", "--quiet"); err != nil {
		return err
	}
	tree, err := snapshot(workspace, store, "index")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(store, "recorded"), []byte(tree), 0o644)
}

// noGit refuses any entry named .git in the workspace, before git looks at it: git would take
// one for a repository of its own.
func noGit(workspace string) error {
	return filepath.WalkDir(workspace, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.Name() != ".git" {
			return err
		}
		rel, _ := filepath.Rel(workspace, p)
		return errors.New("the agent made " + filepath.ToSlash(rel) + "; no patch is made")
	})
}

// Diff returns the patch from the recorded workspace to its current state: binary, without
// rename detection. A link is recorded as a link, its target as text, and never followed. An
// entry named .git anywhere in the workspace fails it before any patch is made.
func Diff(workspace, store string) ([]byte, error) {
	if err := noGit(workspace); err != nil {
		return nil, err
	}
	recorded, err := os.ReadFile(filepath.Join(store, "recorded"))
	if err != nil {
		return nil, err
	}
	tree, err := snapshot(workspace, store, "index-after")
	if err != nil {
		return nil, err
	}
	return git(workspace, store, "index-after", "diff-tree", "-p", "--binary", "--no-renames", "--full-index", string(recorded), tree)
}
