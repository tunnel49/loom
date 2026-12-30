package prepare_test

import (
	"fmt"
	"maps"
	"os/exec"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/gittest"
)

const (
	before = "2026-12-09T12:00:00Z" // before the pull request's newest commit
	made   = "2026-12-10T12:00:00Z" // when it was committed
	after1 = "2026-12-11T12:00:00Z"
	after2 = "2026-12-12T12:00:00Z"
	after3 = "2026-12-13T12:00:00Z"
	after4 = "2026-12-14T12:00:00Z"
	prURL  = "https://github.com/tunnel49/loom-e2e/pull/8"
)

var fixRoles = map[string]string{"ada": "admin", "wren": "write", "tim": "triage", "eve": "read", "dependabot[bot]": "none", "tunnel49-loom-finalize[bot]": "none"}

// fixing runs the prepare job for the step fix on issue (a number, or empty), with a commit that holds files and is the
// newest of pull request 8 of loom-e2e, as change makes it from the pull request that has that commit. It gives the
// job, a way to read what it handed on, and the commit's ID.
func fixing(t *testing.T, files map[string]string, issue string, tell githubtest.Issue, change func(p *githubtest.Pull)) (job, func(string) string, string) {
	t.Helper()
	return fixingWith(t, files, issue, tell, change, nil)
}

// fixingWith is fixing with more in the job's environment.
func fixingWith(t *testing.T, files map[string]string, issue string, tell githubtest.Issue, change func(p *githubtest.Pull), more map[string]string) (job, func(string) string, string) {
	t.Helper()
	commit := t.TempDir()
	gittest.Commit(t, commit, files)
	out, err := exec.Command("git", "-C", commit, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.TrimSpace(string(out))
	p := &githubtest.Pull{State: "open", Author: "tunnel49-loom-finalize[bot]", Branch: "implement/7-count-words", Base: "main",
		Head: sha, CommittedAt: made}
	change(p)
	kms := envelopetest.CloudKMS(t, "", 0)
	env := map[string]string{
		"STEP": "fix", "COMMIT_DIR": commit, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": issue, "GITHUB_REPOSITORY": "tunnel49/loom",
		"GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHubWith(t, tell, fixRoles, p),
	}
	maps.Copy(env, more)
	j := runOn(t, kms, stepsFile, nil, env)
	return j, func(name string) string { return string(open(t, kms, j, name)) }, sha
}

// told is what the job hands on to the agent beside the issue, for texts.
func told(texts ...string) string {
	s := "\nWhat was written on the pull request " + prURL + " since its newest commit, oldest first:\n"
	for _, t := range texts {
		s += "\n" + t + "\n"
	}
	return s
}

func someone() githubtest.Issue {
	return githubtest.Issue{Title: "Count words", Body: "As wc does.", Author: "ada"}
}

const issueText = "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nAs wc does.\n"

// Scenario: A pull request the factory opened (spec fix-step).
func TestFixOnAPullRequestOfTheFactorys(t *testing.T) {
	j, opened, _ := fixing(t, map[string]string{"internal/run.go": "package run\n"}, "7", someone(), func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{{Body: "The test fails in ci.", Author: "wren", At: after1}}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := opened("issue.md.sealed"), issueText+told("wren wrote this comment:\n\nThe test fails in ci."); got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
	if got := opened("workspace.tar.sealed"); !strings.Contains(got, "internal/run.go") {
		t.Error("the agent doesn't get the files of the commit")
	}
	if !strings.Contains(j.outputs, "issue-title=Count words\n") {
		t.Errorf("job outputs = %q, want the issue's title", j.outputs)
	}
}

// Scenario: A commit that is no such pull request's (spec fix-step), each of its cases.
func TestFixOnACommitThatIsNoSuchPullRequests(t *testing.T) {
	text := []githubtest.Text{{Body: "Wrong.", Author: "wren", At: after1}}
	for name, c := range map[string]func(p *githubtest.Pull){
		"main's newest":         func(p *githubtest.Pull) { p.Head = strings.Repeat("a", 40) },
		"an older one":          func(p *githubtest.Pull) { p.Older, p.Head = []string{p.Head}, strings.Repeat("a", 40) },
		"opened by a person":    func(p *githubtest.Pull) { p.Author = "ada" },
		"closed":                func(p *githubtest.Pull) { p.State = "closed" },
		"another issue's":       func(p *githubtest.Pull) { p.Branch = "implement/8-count-words" },
		"another step's":        func(p *githubtest.Pull) { p.Branch = "propose/7-count-words" },
		"to another branch":     func(p *githubtest.Pull) { p.Base = "next" },
		"a branch of the issue": func(p *githubtest.Pull) { p.Branch = "implement/70-count-words" },
	} {
		t.Run(name, func(t *testing.T) {
			j, _, sha := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) { p.Comments = text; c(p) })
			wantRefused(t, j, "commit "+sha+": no open pull request of the factory's for tunnel49/loom-e2e#7 ends in it")
		})
	}
	t.Run("no issue", func(t *testing.T) {
		j, _, _ := fixing(t, nil, "", someone(), func(p *githubtest.Pull) { p.Comments = text })
		wantRefused(t, j, "there is no issue")
	})
}

// Scenario: Comments on a pull request (spec fix-step).
func TestFixTold(t *testing.T) {
	texts := func(p *githubtest.Pull) {
		// Out of order, to show that the oldest comes first.
		p.OnLines = []githubtest.Text{{Body: "This panics\non an empty line.", Author: "wren", At: after3, Path: "internal/tally/tally.go", Line: 12}}
		p.Reviews = []githubtest.Text{
			{Body: "Please look again.", Author: "ada", At: after2},
			{Body: "", Author: "ada", At: after4}, // says nothing beside its comments on lines
		}
		p.Comments = []githubtest.Text{{Body: "The test fails in ci.", Author: "wren", At: after1}}
	}
	want := told(
		"wren wrote this comment:\n\nThe test fails in ci.",
		"ada wrote this review:\n\nPlease look again.",
		"wren wrote this comment on internal/tally/tally.go, line 12:\n\nThis panics\non an empty line.",
	)
	t.Run("an issue that names a change", func(t *testing.T) {
		j, opened, _ := fixing(t, countWords, "7", naming("count-words"), texts)
		if j.code != 0 {
			t.Fatalf("exit code %d:\n%s", j.code, j.log)
		}
		change := "The OpenSpec Change to build, count-words, for tunnel49/loom-e2e#7:\n\n" +
			"openspec/changes/count-words/proposal.md\n\n## Why\nTo count words.\n\n" +
			"openspec/changes/count-words/specs/lines/spec.md\n\n#### Scenario: Two lines\n\n" +
			"openspec/changes/count-words/specs/words/spec.md\n\n#### Scenario: Two words\n\n" +
			"openspec/changes/count-words/tasks.md\n\n- [ ] Count words\n"
		if got := opened("issue.md.sealed"); got != change+want {
			t.Errorf("handed on %q, want %q", got, change+want)
		}
	})
	t.Run("an issue that names none", func(t *testing.T) {
		j, opened, _ := fixing(t, nil, "7", someone(), texts)
		if got := opened("issue.md.sealed"); j.code != 0 || got != issueText+want {
			t.Errorf("exit code %d, handed on %q, want %q", j.code, got, issueText+want)
		}
	})
}

// Scenario: Comments from before the newest commit (spec fix-step), and the case of one from before that was changed after.
func TestFixToldOnlyOfAfterTheNewestCommit(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{
			{Body: "Old news.", Author: "wren", At: before},
			{Body: "Fresh.", Author: "wren", At: after1},
			{Body: "Changed after.", Author: "ada", At: before, Editor: "wren", EditedAt: after2},
		}
	})
	want := issueText + told("wren wrote this comment:\n\nFresh.", "wren wrote this comment:\n\nChanged after.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
	}
}

// Scenario: Someone without Write (spec fix-step).
func TestFixLeavesOutWhatSomeoneWithoutWriteWrote(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{
			{Body: "From wren, who writes.", Author: "wren", At: after1},
			{Body: "SECRET-TIM", Author: "tim", At: after1},
			{Body: "SECRET-BOT", Author: "dependabot[bot]", At: after2},
			{Body: "SECRET-EDIT", Author: "wren", At: before, Editor: "eve", EditedAt: after3},
		}
	})
	if want := issueText + told("wren wrote this comment:\n\nFrom wren, who writes."); j.code != 0 || opened("issue.md.sealed") != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, opened("issue.md.sealed"), want)
	}
	for _, who := range []string{"tim", "dependabot[bot]", "eve"} {
		if !strings.Contains(j.log, who+", who lacks Write") {
			t.Errorf("the log doesn't name %s:\n%s", who, j.log)
		}
	}
	if strings.Contains(j.log, "SECRET") || strings.Contains(j.log, "wren, who") {
		t.Errorf("the log holds what someone without Write wrote, or names someone with Write as left out:\n%s", j.log)
	}
}

// Scenario: Nothing to fix (spec fix-step).
func TestFixWithNothingToFix(t *testing.T) {
	for name, c := range map[string]func(p *githubtest.Pull){
		"nothing written": func(p *githubtest.Pull) {},
		"all before":      func(p *githubtest.Pull) { p.Comments = []githubtest.Text{{Body: "Old.", Author: "wren", At: before}} },
		"no review text":  func(p *githubtest.Pull) { p.Reviews = []githubtest.Text{{Body: " \n", Author: "wren", At: after1}} },
	} {
		t.Run(name, func(t *testing.T) {
			j, _, _ := fixing(t, nil, "7", someone(), c)
			wantRefused(t, j, prURL+" says what to fix")
		})
	}
	t.Run("only by someone without Write", func(t *testing.T) {
		j, _, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
			p.Comments = []githubtest.Text{{Body: "SECRET", Author: "tim", At: after1}}
		})
		if j.code == 0 || !strings.Contains(j.log, "::error::prepare: nothing on "+prURL) || strings.Contains(j.log, "SECRET") || len(j.upload) > 0 {
			t.Errorf("exit code %d, %d files to upload; want a failure that links the pull request:\n%s", j.code, len(j.upload), j.log)
		}
	})
}

// Scenario: Comments that can't be read (spec fix-step).
func TestFixCommentsThatCantBeRead(t *testing.T) {
	for name, c := range map[string]struct {
		change func(p *githubtest.Pull)
		want   string
	}{
		"the pull request": {func(p *githubtest.Pull) { p.Refusal = "Resource not accessible by integration" }, "Resource not accessible by integration"},
		"its comments":     {func(p *githubtest.Pull) { p.Refused = "comments" }, "Resource not accessible by integration"},
		"a writer's role": {func(p *githubtest.Pull) {
			p.Comments = []githubtest.Text{{Body: "x", Author: "ghost", At: after1}}
		}, "ghost is not a user"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _, _ := fixing(t, nil, "7", someone(), c.change)
			wantRefused(t, j, c.want)
		})
	}
}

// Case (spec fix-step, "Comments on a pull request"): more comments than GitHub gives in one answer.
func TestFixWithMoreCommentsThanOneAnswer(t *testing.T) {
	const n = 2*githubtest.PageSize + 50
	var texts []string
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		for i := range n {
			at := fmt.Sprintf("2026-12-11T12:%02d:%02dZ", i/60, i%60)
			p.Comments = append(p.Comments, githubtest.Text{Body: fmt.Sprintf("comment %d", i), Author: "wren", At: at})
			texts = append(texts, fmt.Sprintf("wren wrote this comment:\n\ncomment %d", i))
		}
	})
	if want := issueText + told(texts...); j.code != 0 || opened("issue.md.sealed") != want {
		t.Errorf("exit code %d; want all %d comments handed on, in order:\n%.300s", j.code, n, j.log)
	}
}

const app = "tunnel49-loom-finalize[bot]"

func inThread(text string) string {
	return "\nThe open threads of the reviewers on the pull request " + prURL + ", each with what was written in it, oldest first:\n\n" + text + "\n"
}

// Scenario: A reviewer's thread is all there is (spec fix-step).
func TestFixToldAReviewersThread(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{{Body: "Off by one.", Author: app, At: before, Path: "internal/tally/tally.go", Line: 12}}}}
	})
	want := issueText + inThread(app+" wrote this in thread 5058081001 on internal/tally/tally.go, line 12:\n\nOff by one.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q:\n%s", j.code, got, want, j.log)
	}
}

// Scenario: A person has answered in the thread (spec fix-step).
func TestFixToldAnAnswerInAThread(t *testing.T) {
	for name, at := range map[string]string{"before the commit": before, "after the commit": after1} {
		t.Run(name, func(t *testing.T) {
			j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
				p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{
					{Body: "Off by one.", Author: app, At: before, Path: "a.go", Line: 3},
					{Body: "Not so.", Author: "wren", At: at, Path: "a.go", Line: 3},
				}}}
			})
			want := issueText + inThread(app+" wrote this in thread 5058081001 on a.go, line 3:\n\nOff by one.\n\nwren wrote this in thread 5058081001 on a.go, line 3:\n\nNot so.")
			if got := opened("issue.md.sealed"); j.code != 0 || got != want {
				t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
			}
		})
	}
}

// Scenario: A resolved thread (spec fix-step).
func TestFixLeavesOutAResolvedThread(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{
			{Resolved: true, Comments: []githubtest.Text{
				{Body: "RESOLVED", Author: app, At: before, Path: "a.go", Line: 1},
				{Body: "No, the name is right.", Author: "wren", At: after1, Path: "a.go", Line: 1}, // answered, then resolved
			}},
			{Comments: []githubtest.Text{{Body: "Open.", Author: app, At: before, Path: "b.go", Line: 2}}},
		}
	})
	want := issueText + inThread(app+" wrote this in thread 5058081002 on b.go, line 2:\n\nOpen.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
	}
}

// Scenario: A thread on a whole file (spec fix-step).
func TestFixToldAThreadOnAWholeFile(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{{Body: "No tests.", Author: app, At: before, Path: "a.go"}}}}
	})
	want := issueText + inThread(app+" wrote this in thread 5058081001 on a.go, on no line:\n\nNo tests.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
	}
}

// Scenario: A thread whose line is gone (spec fix-step).
func TestFixToldAThreadWhoseLineIsGone(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{{Body: "Off by one.", Author: app, At: before, Path: "a.go", Line: 12, Outdated: true}}}}
	})
	want := issueText + inThread(app+" wrote this in thread 5058081001 on a.go, line 12 of an older commit:\n\nOff by one.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
	}
}

// Scenario: Someone without Write in a reviewer's thread (spec fix-step).
func TestFixLeavesOutSomeoneWithoutWriteInAThread(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{
			{Body: "Off by one.", Author: app, At: before, Path: "a.go", Line: 3},
			{Body: "SECRET-EVE", Author: "eve", At: after1, Path: "a.go", Line: 3},
		}}}
	})
	want := issueText + inThread(app+" wrote this in thread 5058081001 on a.go, line 3:\n\nOff by one.")
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, got, want)
	}
	if !strings.Contains(j.log, "eve, who lacks Write") || strings.Contains(j.log, "SECRET") {
		t.Errorf("the log doesn't name eve alone:\n%s", j.log)
	}
}

// Scenario: Someone without Write (spec fix-step), also for a thread that another App started.
func TestFixLeavesOutAThreadOfAnotherApp(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{
			{Body: "From wren.", Author: "wren", At: after1},
			{Body: "SECRET-APP-COMMENT", Author: app, At: after1}, // the App, but outside a thread of its own
		}
		p.Threads = []githubtest.Thread{{Comments: []githubtest.Text{
			{Body: "SECRET-BOT", Author: "dependabot[bot]", At: after2, Path: "a.go", Line: 3},
			{Body: "SECRET-ANSWER", Author: app, At: after3, Path: "a.go", Line: 3},
		}}}
	})
	if want := issueText + told("wren wrote this comment:\n\nFrom wren."); j.code != 0 || opened("issue.md.sealed") != want {
		t.Errorf("exit code %d, handed on %q, want %q", j.code, opened("issue.md.sealed"), want)
	}
	if !strings.Contains(j.log, "dependabot[bot], who lacks Write") || strings.Contains(j.log, "SECRET") {
		t.Errorf("the log doesn't name the App alone:\n%s", j.log)
	}
}

// Scenario: Nothing to fix (spec fix-step), also when the reviewers' threads are all resolved.
func TestFixWithOnlyResolvedThreads(t *testing.T) {
	j, _, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{{Resolved: true, Comments: []githubtest.Text{{Body: "SECRET", Author: app, At: after1, Path: "a.go", Line: 1}}}}
	})
	if j.code == 0 || !strings.Contains(j.log, "::error::prepare: nothing on "+prURL+" says what to fix") || len(j.upload) > 0 {
		t.Errorf("exit code %d, %d files to upload; want a failure that links the pull request:\n%s", j.code, len(j.upload), j.log)
	}
	if strings.Contains(j.log, "SECRET") {
		t.Errorf("the log holds the thread's text:\n%s", j.log)
	}
}
