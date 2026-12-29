package prepare_test

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// proposing runs the prepare job for the step propose on issue, with a commit that holds files.
func proposing(t *testing.T, files map[string]string, issue githubtest.Issue) (job, func(string) string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, stepsFile, files, map[string]string{
		"STEP": "propose", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
	})
	return j, func(name string) string { return string(open(t, kms, j, name)) }
}

// Scenario: A Task whose change isn't there yet (spec agent-sandbox).
func TestTaskWhoseChangeIsntThereYet(t *testing.T) {
	j, opened := proposing(t, map[string]string{"internal/run.go": "package run\n"}, naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "The Task to write the OpenSpec Change count-words for, tunnel49/loom-e2e#7:\n\n# Count words\n\n" + naming("count-words").Body + "\n"
	if got := opened("issue.md.sealed"); got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
	// For the pull request's title (spec step-result, "A Task gets a proposal").
	if !strings.Contains(j.outputs, "issue-title=Count words\n") {
		t.Errorf("job outputs = %q, want the issue's title", j.outputs)
	}
}

// Scenario: A Task whose change is there (spec agent-sandbox).
func TestTaskWhoseChangeIsThere(t *testing.T) {
	j, opened := proposing(t, countWords, naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := opened("issue.md.sealed")
	if !strings.Contains(got, "# Count words\n\n"+naming("count-words").Body) {
		t.Errorf("handed on %q, want the Task's title and text", got)
	}
	for _, file := range []string{"To count words", "Two words", "Count words\n- [ ]", "openspec/changes/count-words/"} {
		if strings.Contains(got, file) {
			t.Errorf("handed on %q, which holds the change's %q", got, file)
		}
	}
}

// Scenario: An issue that names no change (spec agent-sandbox), for the step propose; and that every other
// step still takes an issue without one as it is.
func TestProposeWithoutAChange(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"no heading":        {"Count the words.", `"" under ## Change`},
		"the heading alone": {"## Change\n\n## Notes\nNone.", `"" under ## Change`},
		"no name":           {"## Change\n\nSee #3\n", `"See #3" under ## Change, which is no change's name`},
		"another folder":    {"## Change\n\n../specs\n", `"../specs" under ## Change`},
		"the archive":       {"## Change\n\narchive\n", `"archive" under ## Change`},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := proposing(t, countWords, githubtest.Issue{Title: "Count words", Author: "ada", Body: c.body})
			wantRefused(t, j, c.want)
			if !strings.Contains(j.log, "step propose") {
				t.Errorf("the log doesn't name the step:\n%s", j.log)
			}
		})
	}
	t.Run("every other step", func(t *testing.T) {
		issue := githubtest.Issue{Title: "Count words", Author: "ada", Body: "Count the words."}
		j, kms := onIssueIn(t, maps.Clone(countWords), "7", issue)
		if j.code != 0 {
			t.Fatalf("exit code %d:\n%s", j.code, j.log)
		}
		if got, want := string(open(t, kms, j, "issue.md.sealed")), "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nCount the words.\n"; got != want {
			t.Errorf("handed on %q, want %q", got, want)
		}
	})
}

// Case (spec step-result, "The pull request gives the change's reason"): the step propose hands on no reason, even
// when the change it writes is there.
func TestProposeGivesNoReason(t *testing.T) {
	j, _ := proposing(t, countWords, naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if _, ok := j.upload["reason.md.sealed"]; ok {
		t.Error("prepare handed on a reason")
	}
}

// Scenario: The step built no change (spec step-result), case: the step propose hands on no change to archive.
func TestProposeHandsOnNoChange(t *testing.T) {
	j, _ := proposing(t, countWords, naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if _, ok := j.upload["change.md.sealed"]; ok {
		t.Error("prepare handed on a change")
	}
}

// Scenario: A Task whose change is to be written (spec agent-sandbox), on the definition config/sandbox/propose.yaml
// itself, with the change in the commit and without it.
func TestProposeIsGivenTheDiscussion(t *testing.T) {
	definition, err := os.ReadFile("../../config/sandbox/propose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for name, files := range map[string]map[string]string{"change in the commit": countWords, "change not in the commit": commitFiles} {
		t.Run(name, func(t *testing.T) {
			issue := naming("count-words")
			issue.InLoom = true
			issue.Comments = []githubtest.Text{
				say("wren", "Not with -w.", 1),
				say("github-actions[bot]", factoryText, 2),
				say("ada", "Fine, as wc does.", 3),
			}
			j, kms := onDiscussion(t, string(definition), files, issue, map[string]string{"STEP": "propose", "REPOSITORY": "tunnel49/loom"})
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			got := string(open(t, kms, j, "issue.md.sealed"))
			order := []string{"# Count words", "Seen in #3.", "wren wrote this comment (" + loomUrl(0) + "):\n\nNot with -w.", "The factory wrote this answer (" + loomUrl(1) + "):\n\n" + factoryText, "ada wrote this comment (" + loomUrl(2) + "):\n\nFine, as wc does."}
			at := 0
			for _, part := range order {
				i := strings.Index(got[at:], part)
				if i < 0 {
					t.Fatalf("%q is missing or out of order in:\n%s", part, got)
				}
				at += i
			}
			for _, file := range []string{"To count words", "proposal.md", "tasks.md", "openspec/changes/count-words/"} {
				if strings.Contains(got, file) {
					t.Errorf("handed on the change's %q:\n%s", file, got)
				}
			}
		})
	}
}
