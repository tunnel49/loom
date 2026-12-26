package prepare_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// git runs git in dir, with an identity, and gives its output.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "protocol.file.allow=always"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commitFile writes a file in dir and commits it.
func commitFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--quiet", "-m", "change "+name)
}

// Scenario: A pull request of two commits (spec review-step), when main was merged into the pull request between its two
// commits: the diff holds what the two commits changed, and nothing of main's. The checkout holds the reviewed commit and
// its parent alone, as a job's does.
func TestReviewDiffWithMainMergedIn(t *testing.T) {
	origin := t.TempDir()
	git(t, origin, "init", "--quiet", "-b", "main")
	commitFile(t, origin, "base.txt", "base\n")
	git(t, origin, "switch", "--quiet", "-c", "pull")
	commitFile(t, origin, "first.txt", "first\n")
	git(t, origin, "switch", "--quiet", "main")
	commitFile(t, origin, "from-main.txt", "main one\n")
	commitFile(t, origin, "from-main-too.txt", "main two\n")
	mergeBase := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "switch", "--quiet", "pull")
	git(t, origin, "merge", "--quiet", "--no-ff", "-m", "merge main", "main")
	commitFile(t, origin, "second.txt", "second\n")
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "--quiet", "--depth=2", "file://"+origin, checkout)
	if exec.Command("git", "-C", checkout, "cat-file", "-e", mergeBase).Run() == nil {
		t.Fatal("the checkout holds the commit where the pull request left main already")
	}
	loom := tree(t, map[string]string{"config/sandbox/r.yaml": "instructions: Review it.\nresult: findings\npermissions:\n  readable: [\"/\"]\n"})
	env := map[string]string{"REPOSITORY": "tunnel49/loom-e2e", "GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHub(t,
		githubtest.Issue{Compare: &githubtest.Compare{MergeBase: func(string) string { return mergeBase }}}, nil)}
	if _, err := prepare.Run(loom, "r", checkout, t.TempDir(), "", func(name string) string { return env[name] }); err != nil {
		t.Fatal(err)
	}
	diff, err := os.ReadFile(filepath.Join(checkout, "change.diff"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"+++ b/first.txt", "+++ b/second.txt"} {
		if !strings.Contains(string(diff), want) {
			t.Errorf("change.diff lacks %q:\n%s", want, diff)
		}
	}
	if strings.Contains(string(diff), "main") || strings.Count(string(diff), "diff --git") != 2 {
		t.Errorf("change.diff holds more than the pull request's two files:\n%s", diff)
	}
}
