package prepare_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const actions = "github-actions"

var (
	ciFailed = githubtest.Check{ID: 11, Name: "ci", App: actions, Conclusion: "failure", Log: "step 1\nFAIL: TestCount\n"}
	titleOK  = githubtest.Check{ID: 12, Name: "pr-title", App: actions, Conclusion: "success", Log: "PASS-TITLE\n"}
)

const failedHead = "\nThe checks that failed on the pull request's newest commit:\n"

func withChecks(cs ...githubtest.Check) func(p *githubtest.Pull) {
	return func(p *githubtest.Pull) { p.Checks = cs }
}

// Scenario: A failed check (spec fix-step). The log is behind a redirect to another host, which takes no token.
func TestFixToldOfAFailedCheck(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(ciFailed, titleOK))
	want := issueText + failedHead + "\nThe check ci failed; its log:\n\nstep 1\nFAIL: TestCount\n"
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q\n%s", j.code, got, want, j.log)
	}
	if strings.Contains(opened("issue.md.sealed"), "pr-title") || strings.Contains(opened("issue.md.sealed"), "PASS-TITLE") {
		t.Error("the agent is told of the check that passed")
	}
}

// Case (spec fix-step, "A failed check"): a failed check and a comment, and the model gets both, the comment first.
func TestFixToldOfAFailedCheckAndAComment(t *testing.T) {
	j, opened, _ := fixing(t, nil, "7", someone(), func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{{Body: "Please fix ci.", Author: "wren", At: after1}}
		p.Checks = []githubtest.Check{ciFailed}
	})
	want := issueText + told("wren wrote this comment:\n\nPlease fix ci.") + failedHead + "\nThe check ci failed; its log:\n\nstep 1\nFAIL: TestCount\n"
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q\n%s", j.code, got, want, j.log)
	}
}

// Scenario: A long log (spec fix-step).
func TestFixToldOfALongLog(t *testing.T) {
	var log strings.Builder
	for i := 0; log.Len() < 40<<10; i++ {
		fmt.Fprintf(&log, "line %05d of the log\n", i)
	}
	c := ciFailed
	c.Log = log.String()
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(c))
	got := opened("issue.md.sealed")
	_, shown, _ := strings.Cut(got, "The check ci failed; the end of its log, whose beginning is left out:\n\n")
	if j.code != 0 || shown == "" {
		t.Fatalf("exit code %d, handed on %.300q\n%s", j.code, got, j.log)
	}
	if len(shown) > 32<<10 || len(shown) < 32<<10-100 {
		t.Errorf("the agent gets %d bytes of the log, want at most 32 KiB and not much less", len(shown))
	}
	if !strings.HasPrefix(shown, "line ") || !strings.HasSuffix(c.Log, shown) {
		t.Errorf("what the agent gets isn't the end of the log from a line's start: %.40q", shown)
	}
}

// Scenario: A check that was run again (spec fix-step).
func TestFixNotToldOfACheckThatWasRunAgain(t *testing.T) {
	first := githubtest.Check{ID: 5, Name: "ci", App: actions, Conclusion: "failure", Log: "OLD-FAILURE\n"}
	again := githubtest.Check{ID: 15, Name: "ci", App: actions, Conclusion: "success"}
	for name, cs := range map[string][]githubtest.Check{"newest last": {first, again}, "newest first": {again, first}} {
		t.Run(name, func(t *testing.T) {
			j, _, _ := fixing(t, nil, "7", someone(), withChecks(cs...))
			wantRefused(t, j, prURL+" says what to fix")
			if strings.Contains(j.log, "OLD-FAILURE") {
				t.Error("the log holds the old failure")
			}
		})
	}
}

// Scenario: A failed check outside GitHub Actions (spec fix-step).
func TestFixToldOfAFailedCheckOutsideActions(t *testing.T) {
	c := githubtest.Check{ID: 21, Name: "lint", App: "some-app", Conclusion: "failure"}
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(c))
	want := issueText + failedHead + "\nThe check lint failed. It has no log, as it didn't run in GitHub Actions.\n"
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q\n%s", j.code, got, want, j.log)
	}
}

// Case (spec fix-step, "A failed check"): a check that ran out of time. A job of GitHub Actions ends as cancelled
// then, and only GitHub's note on it says why; another App's check ends as timed_out.
func TestFixToldOfACheckThatRanOutOfTime(t *testing.T) {
	late := ciFailed
	late.Conclusion = "cancelled"
	late.Notes = []string{"The job has exceeded the maximum execution time of 15m0s", "The operation was canceled."}
	stopped := githubtest.Check{ID: 13, Name: "stopped", App: actions, Conclusion: "cancelled", Log: "HALF-A-LOG\n",
		Notes: []string{"The operation was canceled."}}
	other := githubtest.Check{ID: 14, Name: "lint", App: "some-app", Conclusion: "timed_out"}
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(late, stopped, other))
	want := issueText + failedHead + "\nThe check ci ran out of time; its log:\n\nstep 1\nFAIL: TestCount\n" +
		"\nThe check lint ran out of time. It has no log, as it didn't run in GitHub Actions.\n"
	if got := opened("issue.md.sealed"); j.code != 0 || got != want {
		t.Errorf("exit code %d, handed on %q, want %q\n%s", j.code, got, want, j.log)
	}
}

// Case (spec fix-step, "A long log"): many long logs. The agent's command gets the whole prompt as one argument, which
// Linux limits to 128 KiB, so each check still gets a part and a short log stays whole.
func TestFixToldOfManyLongLogs(t *testing.T) {
	cs := []githubtest.Check{ciFailed}
	for i := range 6 {
		cs = append(cs, githubtest.Check{ID: int64(20 + i), Name: fmt.Sprintf("long-%d", i), App: actions, Conclusion: "failure",
			Log: strings.Repeat("a line of the log\n", 4<<10) + fmt.Sprintf("END-%d\n", i)})
	}
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(cs...))
	got := opened("issue.md.sealed")
	if j.code != 0 || len(got) > 70<<10 {
		t.Errorf("exit code %d, handed on %d bytes, want at most 70 KiB\n%s", j.code, len(got), j.log)
	}
	if !strings.Contains(got, "The check ci failed; its log:\n\nstep 1\nFAIL: TestCount\n") {
		t.Error("the short log isn't whole")
	}
	for i := range 6 {
		if !strings.Contains(got, fmt.Sprintf("a line of the log\nEND-%d\n", i)) {
			t.Errorf("the end of the log of long-%d is missing", i)
		}
	}
}

// Scenario: Nothing to fix (spec fix-step), with a check that is still running.
func TestFixWithNothingToFixWhileACheckRuns(t *testing.T) {
	running := githubtest.Check{ID: 31, Name: "slow", App: actions, Status: "in_progress"}
	cancelled := githubtest.Check{ID: 32, Name: "gone", App: actions, Conclusion: "cancelled"}
	j, _, _ := fixing(t, nil, "7", someone(), withChecks(running, titleOK, cancelled))
	wantRefused(t, j, prURL+" says what to fix")
	if !strings.Contains(j.log, "still running: slow") || strings.Contains(j.log, "pr-title") {
		t.Errorf("the log doesn't name just the running check:\n%s", j.log)
	}
}

// Scenario: A log that can't be read (spec fix-step).
func TestFixChecksThatCantBeRead(t *testing.T) {
	for name, c := range map[string]func(p *githubtest.Pull){
		"the checks": func(p *githubtest.Pull) {
			p.Checks, p.ChecksRefusal = []githubtest.Check{ciFailed}, "Resource not accessible by integration"
		},
		"why it was cancelled": func(p *githubtest.Pull) {
			bad := ciFailed
			bad.Conclusion, bad.NotesRefusal = "cancelled", "Not for this token."
			p.Checks = []githubtest.Check{bad}
		},
		"a log": func(p *githubtest.Pull) {
			bad := ciFailed
			bad.LogRefusal = "Must have admin rights to Repository."
			p.Checks = []githubtest.Check{bad}
			p.Comments = []githubtest.Text{{Body: "Fix it.", Author: "wren", At: after1}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			j, _, _ := fixing(t, nil, "7", someone(), c)
			want := "Resource not accessible by integration"
			switch name {
			case "why it was cancelled":
				want = "Not for this token."
			case "a log":
				want = "Must have admin rights to Repository."
			}
			wantRefused(t, j, want)
		})
	}
}

// Case (spec fix-step, "A failed check"): more checks than GitHub gives in one answer.
func TestFixWithMoreChecksThanOneAnswer(t *testing.T) {
	var cs []githubtest.Check
	for i := range 2*githubtest.PageSize + 5 {
		cs = append(cs, githubtest.Check{ID: int64(100 + i), Name: fmt.Sprintf("check-%d", i), App: actions, Conclusion: "success"})
	}
	last := githubtest.Check{ID: 1000, Name: "late", App: actions, Conclusion: "failure", Log: "LATE-FAILURE\n"}
	j, opened, _ := fixing(t, nil, "7", someone(), withChecks(append(cs, last)...))
	if got := opened("issue.md.sealed"); j.code != 0 || !strings.Contains(got, "The check late failed; its log:\n\nLATE-FAILURE\n") {
		t.Errorf("exit code %d, handed on %.300q\n%s", j.code, got, j.log)
	}
}
