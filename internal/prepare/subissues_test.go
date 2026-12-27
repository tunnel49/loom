package prepare_test

import (
	"github.com/tunnel49/loom/internal/envelope"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const subIssuing = "sub-issues: true\n" + stepsFile

// storyOf is an issue of repository with the sub-issues.
func storyOf(repository string, subs ...githubtest.SubIssue) githubtest.Issue {
	return githubtest.Issue{Title: "Count words", Body: "As wc does.", Author: "ada", InLoom: repository == "tunnel49/loom", SubIssues: subs}
}

// Scenarios: Open and closed sub-issues, No sub-issues (spec agent-sandbox).
func TestOpenAndClosedSubIssues(t *testing.T) {
	story := storyOf("tunnel49/loom-e2e",
		githubtest.SubIssue{Number: 12, State: "OPEN", Title: "Count once", Body: "Once TEXT-A.", Author: "ada"},
		githubtest.SubIssue{Number: 13, State: "CLOSED", Reason: "NOT_PLANNED", Title: "Count twice", Body: "Twice TEXT-B.", Author: "wren"})
	j, kms := onDiscussion(t, subIssuing, commitFiles, story, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	order := []string{"# Count words\n\nAs wc does.", "tunnel49/loom#12 (open)", "# Count once\n\nOnce TEXT-A.", "tunnel49/loom#13 (closed as not planned)", "# Count twice\n\nTwice TEXT-B."}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, got)
		}
		at += i
	}
}

func TestNoSubIssues(t *testing.T) {
	j, kms := onDiscussion(t, subIssuing, commitFiles, storyOf("tunnel49/loom-e2e"), nil)
	if got := string(open(t, kms, j, "issue.md.sealed")); j.code != 0 || !strings.HasSuffix(got, "\nThe issue has no sub-issues.\n") {
		t.Errorf("exit code %d, told %q", j.code, got)
	}
}

// A step that doesn't ask for them is told nothing of them.
func TestSubIssuesNotAskedFor(t *testing.T) {
	story := storyOf("tunnel49/loom-e2e", githubtest.SubIssue{Number: 12, State: "OPEN", Title: "Count once", Author: "ada"})
	j, kms := onDiscussion(t, stepsFile, commitFiles, story, nil)
	if got := string(open(t, kms, j, "issue.md.sealed")); j.code != 0 || strings.Contains(got, "sub-issue") || strings.Contains(got, "Count once") {
		t.Errorf("exit code %d, told %q", j.code, got)
	}
}

// Scenario: A sub-issue that the factory filed (spec agent-sandbox), and the same by that name in another repository, or changed.
func TestASubIssueThatTheFactoryFiled(t *testing.T) {
	for name, c := range map[string]struct {
		repository string
		sub        githubtest.SubIssue
		told       bool
	}{
		"in loom":               {"tunnel49/loom", githubtest.SubIssue{Number: 12, State: "OPEN", Title: "Count once", Body: "Once TEXT-A.", Author: "github-actions[bot]"}, true},
		"changed by someone":    {"tunnel49/loom", githubtest.SubIssue{Number: 12, State: "OPEN", Title: "Count once", Body: "Once TEXT-A.", Author: "github-actions[bot]", Editor: "eve"}, false},
		"in another repository": {"tunnel49/loom-e2e", githubtest.SubIssue{Number: 12, Repository: "loom-e2e", State: "OPEN", Title: "Count once", Body: "Once TEXT-A.", Author: "github-actions[bot]"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			j, kms := discussOnWith(t, c.repository, storyOf(c.repository, c.sub))
			got := string(open(t, kms, j, "issue.md.sealed"))
			if j.code != 0 || strings.Contains(got, "TEXT-A") != c.told {
				t.Errorf("exit code %d, told %q; want the text told: %v", j.code, got, c.told)
			}
		})
	}
}

func discussOnWith(t *testing.T, repository string, story githubtest.Issue) (job, envelope.KMS) {
	t.Helper()
	return onDiscussion(t, subIssuing, commitFiles, story, map[string]string{"STEP": "s", "REPOSITORY": repository})
}

// Scenario: A sub-issue that nobody vouches for (spec agent-sandbox), for each way of not being vouched for.
func TestASubIssueThatNobodyVouchesFor(t *testing.T) {
	for name, sub := range map[string]githubtest.SubIssue{
		"written by someone without Write": {Number: 12, State: "OPEN", Title: "Count TEXT-A", Body: "Once TEXT-B.", Author: "eve"},
		"changed by someone":               {Number: 12, State: "OPEN", Title: "Count TEXT-A", Body: "Once TEXT-B.", Author: "wren", Editor: "eve"},
		"written by an App":                {Number: 12, State: "OPEN", Title: "Count TEXT-A", Body: "Once TEXT-B.", Author: "tunnel49-bot[bot]"},
	} {
		t.Run(name, func(t *testing.T) {
			j, kms := discussOnWith(t, "tunnel49/loom-e2e", storyOf("tunnel49/loom-e2e", sub))
			got := string(open(t, kms, j, "issue.md.sealed"))
			if j.code != 0 || !strings.Contains(got, "tunnel49/loom#12 (open)") || strings.Contains(got, "TEXT-") {
				t.Errorf("exit code %d, told %q; want the number and state and no text", j.code, got)
			}
			if !strings.Contains(j.log, "who lacks Write") || !strings.Contains(j.log, "tunnel49/loom#12") || strings.Contains(j.log, "TEXT-") {
				t.Errorf("the log doesn't name the writer, or holds the text:\n%s", j.log)
			}
		})
	}
}

// Scenario: Sub-issues that can't be read (spec agent-sandbox).
func TestSubIssuesThatCantBeRead(t *testing.T) {
	story := storyOf("tunnel49/loom-e2e")
	story.SubIssuesRefusal = "Resource not accessible by integration"
	j, _ := discussOnWith(t, "tunnel49/loom-e2e", story)
	if j.code == 0 || !strings.Contains(j.log, "Resource not accessible by integration") || len(j.upload) > 0 {
		t.Errorf("exit code %d, uploads %v, log:\n%s", j.code, j.upload, j.log)
	}
}
