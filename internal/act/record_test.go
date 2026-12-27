package act_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// recordIssue is an issue in loom-e2e that settles a decision.
var recordIssue = githubtest.Issue{Title: "Where counts are kept", Author: "ada", Body: "Decision: counts are kept in the table `counts`.\n"}

// onRecord runs the step record as loom's main defines it, on recordIssue, for a commit that holds files, and has the agent
// try to write the files in tries.
func onRecord(t *testing.T, files map[string]string, tries ...string) job {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "record.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRY_WRITE", strings.Join(tries, "\n"))
	t.Setenv("ANSWER", `,"structured_output":{"report":"Done."}`)
	return runStep(t, step{definition: string(d), commit: files, parent: files}, map[string]string{
		"STEP": "record", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, recordIssue, map[string]string{"ada": "admin"}),
	}, nil)
}

func found(log string) []string {
	var names []string
	for line := range strings.Lines(log) {
		if name, ok := strings.CutPrefix(line, "./"); ok {
			names = append(names, strings.TrimSpace(name))
		}
	}
	slices.Sort(names)
	return names
}

// Scenario: What the record agent is asked (spec record-step).
// Scenario: Told to leave open what is open (spec record-step).
// Scenario: Told to say what is decided and why (spec record-step).
func TestRecordAgentIsAsked(t *testing.T) {
	j := onRecord(t, map[string]string{"README.md": "# Greet\n"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	_, rest, _ := strings.Cut(j.log, "told: ")
	told, _, _ := strings.Cut(rest, "<end>\n")
	for _, want := range []string{
		"Write the decision record for the decision that the issue below settles, in `docs/decisions/`",
		"Write nothing, and report what is open, if the issue doesn't settle the choice or settles more than one.",
		"# Where counts are kept\n\n" + recordIssue.Body,
		"They are for someone who has read neither the issue nor the record",
		"title: the decision, as a statement that makes sense when read alone",
		"what: what holds from now on, in two or three sentences",
		"why: what made a decision necessary and why it is this one, as far as the issue says, in two or three sentences",
		"name no issue, pull request, person or address in them",
		"If you wrote no record, hand back the report alone.",
	} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent was told %q, which lacks %q", told, want)
		}
	}
	if !strings.Contains(j.log, "model: claude-opus-5-6\n") {
		t.Errorf("the agent didn't run on claude-opus-5-6:\n%s", j.log)
	}
}

// Scenario: An issue gets its record (spec record-step).
func TestIssueGetsRecord(t *testing.T) {
	files := map[string]string{"docs/decisions/README.md": "# Rules\n", "docs/decisions/0001-a/adr.md": "# A\n"}
	j := onRecord(t, files, "docs/decisions/0002-counts/adr.md", "docs/decisions/README.md")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"docs/decisions/0002-counts/adr.md", "docs/decisions/README.md"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenario: What the record agent can change (spec record-step).
func TestRecordAgentChangesOnlyRecords(t *testing.T) {
	files := map[string]string{
		"docs/decisions/README.md": "# Rules\n", "docs/sandbox.md": "sandbox\n", "internal/greet/greet.go": "package greet\n",
		"openspec/changes/greet-twice/proposal.md": "## Why\n",
	}
	j := onRecord(t, files, "internal/greet/greet.go", "docs/sandbox.md", "openspec/changes/greet-twice/proposal.md", "docs/decisions/0002-counts/adr.md")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := found(j.log), slices.Sorted(func(yield func(string) bool) {
		for name := range files {
			if !yield(name) {
				return
			}
		}
	}); !slices.Equal(got, want) {
		t.Errorf("the agent found %q, want %q", got, want)
	}
	if got, want := changed(handedBack(t, j)), []string{"docs/decisions/0002-counts/adr.md"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
	for name, content := range files {
		if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content {
			t.Errorf("%s = %q, %v; want it as it was", name, got, err)
		}
	}
}

// Scenario: Told to say what is decided and why (spec record-step): the whole of the added text, word for word.
func TestRecordAgentIsToldWhatToHandBack(t *testing.T) {
	j := onRecord(t, map[string]string{"README.md": "# Greet\n"})
	told, _, _ := strings.Cut(j.log[strings.Index(j.log, "told: "):], "<end>\n")
	want := `Hand back, in the form you are asked for, your report and the title, What and Why of the pull request. They are for someone who has read neither the issue nor the record:

- title: the decision, as a statement that makes sense when read alone
- what: what holds from now on, in two or three sentences
- why: what made a decision necessary and why it is this one, as far as the issue says, in two or three sentences

Write these three in plain text, and name no issue, pull request, person or address in them. If you wrote no record, hand back the report alone.
`
	if j.code != 0 || !strings.Contains(told, want) {
		t.Errorf("exit code %d; want an agent told, word for word:\n%s\nit was told:\n%s", j.code, want, told)
	}
}
