package finalize_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixBranch = "implement/7-count-words"

// pull is pull request 8 of loom-e2e as REST gives it, opened by the App for issue 7, with head as its newest commit.
func pull(state, head string) map[string]any {
	return map[string]any{
		"number": 8, "state": state, "html_url": "https://github.com/tunnel49/loom-e2e/pull/8",
		"user": map[string]any{"login": "loom-finalize[bot]"},
		"base": map[string]any{"ref": "main"},
		"head": map[string]any{"ref": fixBranch, "sha": head, "repo": map[string]any{"full_name": "tunnel49/loom-e2e"}},
	}
}

// fixing makes a GitHub whose branch of pull request 8 is at the step's commit, which is returned with the checkout
// of it, and runs the second part of the job for the step fix. change is run on GitHub and the pull request first.
func fixing(t *testing.T, change func(g *gitHub, c, start string)) (g *gitHub, c, start string, j job, upload string) {
	t.Helper()
	c, upload = checkout(t), t.TempDir()
	g = newGitHub(t, c)
	git(t, c, "push", "--quiet", g.repo, "HEAD:refs/heads/"+fixBranch)
	start = strings.TrimSpace(string(git(t, c, "rev-parse", "HEAD")))
	g.containing = []map[string]any{pull("open", start)}
	change(g, c, start)
	temp := t.TempDir()
	if err := os.WriteFile(filepath.Join(temp, "agent-report.md"), []byte("I fixed it."), 0o600); err != nil {
		t.Fatal(err)
	}
	j = g.open(t, c, map[string]string{"STEP": "fix", "UPLOAD_DIR": upload, "RUNNER_TEMP": temp})
	return
}

// Scenario: A fix on a pull request (spec step-result).
func TestFixOnAPullRequest(t *testing.T) {
	g, _, start, j, _ := fixing(t, func(*gitHub, string, string) {})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := j.onRunPage(t, "notice"); !strings.Contains(got, "https://github.com/tunnel49/loom-e2e/pull/8") {
		t.Errorf("run page = %q, want pull request 8's address", got)
	}
	if got, want := string(git(t, g.repo, "log", "--format=%an <%ae> %s", start+".."+fixBranch)),
		"loom-finalize[bot] <49+loom-finalize[bot]@users.noreply.github.com> fix: count words\n"; got != want {
		t.Errorf("commits on the branch = %q, want %q", got, want)
	}
	if got, want := string(git(t, g.repo, "diff", "--name-only", start, fixBranch)), "internal/run/a_test.go\n"; got != want {
		t.Errorf("the branch changes %q, want %q", got, want)
	}
	if branches := strings.Fields(string(git(t, g.repo, "branch", "--format=%(refname:short)"))); len(branches) != 2 {
		t.Errorf("branches = %v, want main and %s alone", branches, fixBranch)
	}
	if len(g.opened) != 0 {
		t.Errorf("opened %+v, want no pull request", g.opened)
	}
	if len(g.comments) != 1 || !strings.Contains(g.comments[0], "I fixed it.") {
		t.Errorf("comments = %q, want one with the agent's report", g.comments)
	}
}

// Scenario: What a fix hands on (spec step-result).
func TestFixHandsOn(t *testing.T) {
	g, _, _, j, upload := fixing(t, func(*gitHub, string, string) {})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	pushed := strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch)))
	want := `{"repository":"tunnel49/loom-e2e","number":8,"commit":"` + pushed + `","step":"fix","issue":7}` + "\n"
	if got := handedOn(t, upload)["pull-request.json"]; got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: Someone pushed in the meantime (spec step-result).
func TestFixOnAMovedPullRequest(t *testing.T) {
	var newer string
	g, _, _, j, upload := fixing(t, func(g *gitHub, c, start string) {
		other := filepath.Join(t.TempDir(), "other")
		git(t, c, "clone", "--quiet", "--branch="+fixBranch, g.repo, other)
		git(t, other, "commit", "--quiet", "--allow-empty", "-m", "someone else's")
		git(t, other, "push", "--quiet", "origin", "HEAD")
		newer = strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch)))
		g.containing = []map[string]any{pull("open", newer)}
	})
	if j.code == 0 || !strings.Contains(j.log, "has moved") || !strings.Contains(j.log, "pull/8") {
		t.Errorf("exit code %d, want a failure that says the pull request has moved:\n%s", j.code, j.log)
	}
	if got := strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch))); got != newer {
		t.Errorf("the branch is at %s, want %s: nothing pushed", got, newer)
	}
	if len(handedOn(t, upload)) != 0 || len(g.comments) != 0 {
		t.Errorf("handed on %v, commented %q; want nothing", handedOn(t, upload), g.comments)
	}
}

// Scenario: Someone pushed in the meantime (spec step-result), case: the list isn't up to date, and the push finds out.
func TestFixPushRefusedOnAMovedBranch(t *testing.T) {
	var newer string
	g, _, _, j, _ := fixing(t, func(g *gitHub, c, start string) {
		other := filepath.Join(t.TempDir(), "other")
		git(t, c, "clone", "--quiet", "--branch="+fixBranch, g.repo, other)
		git(t, other, "commit", "--quiet", "--allow-empty", "-m", "someone else's")
		git(t, other, "push", "--quiet", "origin", "HEAD")
		newer = strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch)))
	})
	if j.code == 0 || !strings.Contains(j.log, "may have moved") {
		t.Errorf("exit code %d, want a refused push:\n%s", j.code, j.log)
	}
	if got := strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch))); got != newer {
		t.Errorf("the branch is at %s, want %s", got, newer)
	}
}

// Scenario: The pull request was closed in the meantime (spec step-result).
func TestFixOnAClosedPullRequest(t *testing.T) {
	for name, state := range map[string]string{"closed": "closed", "merged": "closed"} {
		t.Run(name, func(t *testing.T) {
			g, _, start, j, upload := fixing(t, func(g *gitHub, c, start string) {
				// Closed without a merge, GitHub no longer lists it by its commit.
				g.containing = nil
				g.closed = []map[string]any{pull(state, start)}
			})
			if j.code == 0 || !strings.Contains(j.log, "no longer open") {
				t.Errorf("exit code %d, want a failure that says the pull request is no longer open:\n%s", j.code, j.log)
			}
			if got := strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch))); got != start {
				t.Errorf("the branch is at %s, want %s: nothing pushed", got, start)
			}
			if len(handedOn(t, upload)) != 0 {
				t.Errorf("handed on %v, want nothing", handedOn(t, upload))
			}
		})
	}
}

// Case: no pull request of the factory's has the commit.
func TestFixWithoutAPullRequest(t *testing.T) {
	g, _, start, j, _ := fixing(t, func(g *gitHub, c, start string) {
		other := pull("open", start)
		other["user"] = map[string]any{"login": "ada"}
		g.containing = []map[string]any{other}
	})
	if j.code == 0 || !strings.Contains(j.log, start) {
		t.Errorf("exit code %d, want a failure that names the commit:\n%s", j.code, j.log)
	}
	if got := strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch))); got != start {
		t.Errorf("the branch is at %s, want %s: nothing pushed", got, start)
	}
}

// Scenario: An issue becomes a pull request (spec step-result): the step implement still opens one.
func TestImplementStillOpensOne(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	g.containing = []map[string]any{pull("open", "x")}
	if j := g.open(t, c, nil); j.code != 0 || len(g.opened) != 1 {
		t.Errorf("exit code %d, %d pull requests; want one:\n%s", j.code, len(g.opened), j.log)
	}
}
