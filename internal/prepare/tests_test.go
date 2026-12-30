package prepare_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/testhook"
)

var reviewers = []string{"review", "review-general", "review-with-history"}

// buildTestIssue is the issue that the reviewers are told, and what they are told of it.
var buildTestIssue = githubtest.Issue{Title: "Greet by name", Body: "Greet by name.", Author: "ada"}

const toldIssue = "The issue to work on, tunnel49/loom-e2e#7:\n\n# Greet by name\n\nGreet by name.\n"

// Both folders passed, and the Change was archived.
var bothPassed = testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Passed}, {Folder: "build", Status: testhook.Passed}}}

// history adds the commits of a test to origin, a repository that holds a first commit.
type history func(t *testing.T, origin string)

func mainOf(loom string, env map[string]string, log io.Writer) int {
	return prepare.Main(loom, func(name string) string { return env[name] }, log)
}

// reviewed runs the prepare job of each reviewer on a checkout, as a job has it, of the last two commits that origin has after h, with
// the commit on main when onMain, and gives what each was told, the decrypted issue.md, and the job's log.
func reviewed(t *testing.T, h history, onMain bool) (told map[string]string, logs map[string]string) {
	t.Helper()
	origin := t.TempDir()
	git(t, origin, "init", "--quiet", "-b", "main")
	commitFile(t, origin, "base.txt", "base\n")
	h(t, origin)
	told, logs = map[string]string{}, map[string]string{}
	for _, step := range reviewers {
		checkout := filepath.Join(t.TempDir(), "checkout")
		git(t, origin, "clone", "--quiet", "--depth=2", "file://"+origin, checkout)
		head := git(t, checkout, "rev-parse", "HEAD")
		parent := git(t, checkout, "rev-parse", "HEAD^")
		issue := buildTestIssue
		issue.Compare = &githubtest.Compare{MergeBase: func(string) string {
			if onMain {
				return head
			}
			return parent
		}}
		definition, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", step+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		loom := tree(t, map[string]string{"config/sandbox/" + step + ".yaml": string(definition)})
		kms := envelopetest.CloudKMS(t, "", 0)
		upload, outputs := t.TempDir(), filepath.Join(t.TempDir(), "outputs")
		env := map[string]string{
			"STEP": step, "COMMIT_DIR": checkout, "UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token, "ARTIFACT_KEY": kms.Key,
			"CLOUDKMS_API_URL": kms.URL, "GITHUB_OUTPUT": outputs, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7",
			"GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token, "SIGNATURE_NEEDED": "false",
			"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
		}
		var log strings.Builder
		if code := mainOf(loom, env, &log); code != 0 {
			t.Fatalf("%s: exit code %d:\n%s", step, code, log.String())
		}
		sealed, err := os.ReadFile(filepath.Join(upload, "issue.md.sealed"))
		if err != nil {
			t.Fatal(err)
		}
		plain, err := envelope.Open(t.Context(), kms, sealed)
		if err != nil {
			t.Fatal(err)
		}
		told[step], logs[step] = string(plain), log.String()
	}
	return told, logs
}

// built commits what finalize pushes for implement: a file, and a message that holds r for the commit's own tree, as finalize writes it.
func built(t *testing.T, origin string, r testhook.Result, archived bool) {
	t.Helper()
	commitFile(t, origin, "built.txt", "built\n")
	tree := git(t, origin, "rev-parse", "HEAD^{tree}")
	git(t, origin, "commit", "--amend", "--quiet", "-m", "feat: greet by name\n\n"+testhook.Message(r, tree, archived))
}

// sameForAll checks that the three reviewers were told the same of the tests, before the issue, and gives it.
func sameForAll(t *testing.T, told map[string]string) string {
	t.Helper()
	var first string
	for _, step := range reviewers {
		got, _, found := strings.Cut(told[step], toldIssue)
		if !found || !strings.HasPrefix(told[step], got) {
			t.Fatalf("%s: the issue isn't told after the tests:\n%s", step, told[step])
		}
		if step == reviewers[0] {
			first = got
		} else if got != first {
			t.Errorf("%s is told %q, %s %q", step, got, reviewers[0], first)
		}
	}
	return first
}

// Scenario: The tests passed (spec agent-sandbox): all three reviewers are told the same, with the words of the proposal, before the Change or issue.
func TestReviewersAreToldThatTheTestsPassed(t *testing.T) {
	told, _ := reviewed(t, func(t *testing.T, origin string) { built(t, origin, bothPassed, true) }, false)
	want := "When the agent that built this commit said that it was done, the factory ran all Go tests in the root and in `build/`. All passed.\n\n" +
		"The tests ran in that agent's sandbox. Tests that lack something there, such as gVisor or a file that the agent wasn't given, skip themselves.\n\n" +
		"After that run the factory merged the Change into `openspec/specs/` and moved it to `openspec/changes/archive/`. Tests that read files there have not run on them as they are now.\n\n"
	if got := sameForAll(t, told); got != want {
		t.Errorf("told %q, want %q", got, want)
	}
}

// Scenario: Some tests failed (spec agent-sandbox).
func TestReviewersAreToldWhatFailed(t *testing.T) {
	failing := testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Passed}, {Folder: "build", Status: testhook.Failed,
		Tests: []string{"TestFlowName"}, Packages: []string{"example.com/loomed/build"}, NoBuild: []string{"example.com/loomed/build"}}}}
	told, _ := reviewed(t, func(t *testing.T, origin string) { built(t, origin, failing, false) }, false)
	got := sameForAll(t, told)
	for _, want := range []string{"In the root all passed.", "In `build/` these tests failed: `TestFlowName`.", "`example.com/loomed/build` (didn't build)."} {
		if !strings.Contains(got, want) {
			t.Errorf("told %q, lacking %q", got, want)
		}
	}
	// Scenario: The Change wasn't archived (spec agent-sandbox): nothing is told of what the factory changed afterwards.
	if strings.Contains(got, "openspec") || strings.Contains(got, "All passed") {
		t.Errorf("told %q", got)
	}
}

// Scenarios: A commit without a result, A later commit, A commit that was changed under the same message, A commit on main that carries a
// result (spec agent-sandbox): the reviewers are told the issue and nothing of a test run.
func TestReviewersAreToldNothingOfTests(t *testing.T) {
	cases := map[string]struct {
		h      history
		onMain bool
	}{
		"a commit that a person wrote": {func(t *testing.T, origin string) { commitFile(t, origin, "x.txt", "x\n") }, false},
		"a later commit": {func(t *testing.T, origin string) {
			built(t, origin, bothPassed, true)
			commitFile(t, origin, "later.txt", "later\n")
		}, false},
		"a commit that was changed under the same message": {func(t *testing.T, origin string) {
			built(t, origin, bothPassed, true)
			if err := os.WriteFile(filepath.Join(origin, "built.txt"), []byte("changed\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			git(t, origin, "add", ".")
			git(t, origin, "commit", "--amend", "--quiet", "--no-edit")
		}, false},
		"a commit on main": {func(t *testing.T, origin string) { built(t, origin, bothPassed, true) }, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			told, logs := reviewed(t, c.h, c.onMain)
			for _, step := range reviewers {
				if !strings.HasPrefix(told[step], toldIssue) {
					t.Errorf("%s is told %q, want the issue first and nothing of tests", step, told[step])
				}
				if strings.Contains(logs[step], "couldn't be read") {
					t.Errorf("%s: the log says %q", step, logs[step])
				}
			}
		})
	}
}

// Scenario: A result that is garbled (spec agent-sandbox): the review goes on, the reviewers are told nothing of the tests, and the log says that the
// result couldn't be read.
func TestGarbledResultIsLeftOut(t *testing.T) {
	garbled := func(t *testing.T, origin string) {
		commitFile(t, origin, "built.txt", "built\n")
		tree := git(t, origin, "rev-parse", "HEAD^{tree}")
		git(t, origin, "commit", "--amend", "--quiet", "-m", "feat: greet\n\nTests-Tree: "+tree+"\nTests-Folder: build passed\n")
	}
	told, logs := reviewed(t, garbled, false)
	for _, step := range reviewers {
		if !strings.HasPrefix(told[step], toldIssue) {
			t.Errorf("%s is told %q, want the issue first and nothing of tests", step, told[step])
		}
		if !strings.Contains(logs[step], "the result of the commit's tests couldn't be read") {
			t.Errorf("%s: the log doesn't say that the result couldn't be read:\n%s", step, logs[step])
		}
	}
}

// Scenarios: A commit without a result, A result that is garbled (spec agent-sandbox): a checkout without git, and one whose commit can't be
// read, tell nothing, and the log says so for the second.
func TestToldNothingWhenTheCommitCantBeRead(t *testing.T) {
	var log strings.Builder
	if got := prepare.TestsTold(t.TempDir(), &log); got != "" || log.Len() != 0 {
		t.Errorf("told %q, logged %q", got, log.String())
	}
	broken := t.TempDir()
	if err := os.Mkdir(filepath.Join(broken, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := prepare.TestsTold(broken, &log); got != "" || !strings.Contains(log.String(), "reading the commit") {
		t.Errorf("told %q, logged %q", got, log.String())
	}
}

// Case: changeDiff fails when the checkout isn't a commit, when GitHub doesn't say where the commit left main, and when that commit can't be had.
func TestReviewDiffFailures(t *testing.T) {
	loom := tree(t, map[string]string{"config/sandbox/r.yaml": "instructions: Review it.\nresult: findings\npermissions:\n  readable: [\"/\"]\n"})
	origin := t.TempDir()
	git(t, origin, "init", "--quiet", "-b", "main")
	commitFile(t, origin, "base.txt", "base\n")
	commitFile(t, origin, "next.txt", "next\n")
	for name, c := range map[string]struct {
		checkout  func(t *testing.T) string
		mergeBase string
		want      string
	}{
		"no commit":       {func(t *testing.T) string { return t.TempDir() }, "x", "reading the commit's ID"},
		"no merge base":   {func(t *testing.T) string { return cloneOf(t, origin) }, "", "doesn't say where"},
		"merge base gone": {func(t *testing.T) string { return cloneOf(t, origin) }, strings.Repeat("1", 40), "getting the commit where"},
	} {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{"REPOSITORY": "tunnel49/loom-e2e", "GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHub(t,
				githubtest.Issue{Compare: &githubtest.Compare{MergeBase: func(string) string { return c.mergeBase }}}, nil)}
			_, err := prepare.Run(loom, "r", c.checkout(t), t.TempDir(), "", func(name string) string { return env[name] })
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("the error is %v, want %q in it", err, c.want)
			}
		})
	}
}

func cloneOf(t *testing.T, origin string) string {
	t.Helper()
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "--quiet", "--depth=1", "file://"+origin, checkout)
	return checkout
}
