package prepare

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/testhook"
)

// testsTold gives what a reviewer of the commit that commit has checked out is told of the result of its tests, with the blank line after
// it, or nothing: the result that the commit's message holds, if it names the commit's own tree. The commit's message is read as
// the checkout has it. When the message names the tree and the result can't be read, it says so in out and the review goes on
// without it. A commit that has no git, or whose message can't be read, has none.
func testsTold(commit string, out io.Writer) string {
	if _, err := os.Lstat(filepath.Join(commit, ".git")); err != nil {
		return ""
	}
	read, err := git(commit, "log", "-1", "--format=%T%n%B")
	if err != nil {
		fmt.Fprintf(out, "prepare: reading the commit, so the commit's tests aren't told to the reviewers: %v\n", err)
		return ""
	}
	tree, message, _ := strings.Cut(read, "\n")
	result, archived, found, err := testhook.FromMessage(message, tree)
	if err != nil {
		fmt.Fprintf(out, "prepare: the result of the commit's tests couldn't be read, so the reviewers are told nothing about them: %v\n", err)
		return ""
	}
	if !found {
		return ""
	}
	return testhook.Told(result, archived)
}
