package prepare_test

import (
	"maps"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// withProposal is countWords with this proposal.
func withProposal(proposal string) map[string]string {
	files := maps.Clone(countWords)
	files["openspec/changes/count-words/proposal.md"] = proposal
	return files
}

// Scenario: The reason of a named change (spec step-result): what prepare hands on.
func TestReasonOfANamedChange(t *testing.T) {
	proposal := "## Why\n\nA pull request gives no reason, so whoever reviews it\nhas to open the issue.\n\n" +
		"Task: [loom#543](https://example.com/543), part of\n[loom#453](https://example.com/453).\n\n" +
		"## What Changes\n\n- Something else.\n"
	j, kms := onIssueIn(t, withProposal(proposal), "7", naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "A pull request gives no reason, so whoever reviews it has to open the issue."
	if got := string(open(t, kms, j, "reason.md.sealed")); got != want {
		t.Errorf("reason = %q, want %q", got, want)
	}
}

// Case (spec step-result, "The reason of a named change"): paragraphs and the items of a list stay, each on one line.
func TestReasonWithParagraphsAndAList(t *testing.T) {
	proposal := "# Change\n\n## Why\nFirst paragraph,\nin two lines.\n\nIt needs:\n- one item\n  that goes on\n- another\n1. numbered\n\n" +
		"Tasks: a link\nto the Task.\n\nLast paragraph.\n## Impact\nNo.\n"
	j, kms := onIssueIn(t, withProposal(proposal), "7", naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "First paragraph, in two lines.\n\nIt needs:\n- one item that goes on\n- another\n1. numbered\n\nLast paragraph."
	if got := string(open(t, kms, j, "reason.md.sealed")); got != want {
		t.Errorf("reason = %q, want %q", got, want)
	}
}

// Scenario: An issue that names no change (spec step-result): no reason, and none from the issue's text.
func TestNoReasonWithoutAChange(t *testing.T) {
	j, _ := onIssue(t, "7", githubtest.Issue{Title: "Count words", Body: "## Why\nBecause.\n", Author: "ada"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if _, ok := j.upload["reason.md.sealed"]; ok {
		t.Error("prepare handed on a reason")
	}
}

// Scenario: A proposal without a reason (spec step-result).
func TestNoReasonInTheProposal(t *testing.T) {
	for name, proposal := range map[string]string{
		"nothing under the heading": "## Why\n\n## What Changes\nA lot.\n",
		"only the Task":             "## Why\n\nTask: a link.\n",
		"no heading":                "Because.\n",
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssueIn(t, withProposal(proposal), "7", naming("count-words"))
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if _, ok := j.upload["reason.md.sealed"]; ok {
				t.Error("prepare handed on a reason")
			}
		})
	}
}

// Scenarios: A change that is done, The step built no change (spec step-result): what prepare hands on for finalize,
// the name of the change that the issue names, and none when it names none.
func TestChangeNameIsHandedOn(t *testing.T) {
	j, kms := onIssueIn(t, withProposal("## Why\nBecause.\n"), "7", naming("count-words"))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := string(open(t, kms, j, "change.md.sealed")); got != "count-words" {
		t.Errorf("change = %q, want count-words", got)
	}
	j, _ = onIssue(t, "7", githubtest.Issue{Title: "Count words", Body: "Count.\n", Author: "ada"})
	if _, ok := j.upload["change.md.sealed"]; ok {
		t.Error("prepare handed on a change for an issue that names none")
	}
}
