package finalize_test

import (
	"strings"
	"testing"
)

// Scenario: The reason of a named change (spec step-result): finalize's two runs.
func TestReasonIsInTheDescription(t *testing.T) {
	const reason = "A pull request gives no reason, so a reviewer opens the issue.\n\nIt needs:\n- the Why\n- a link"
	g, j := bothRunsWithReason(t, "", reason, "")
	if j.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit code %d, %d pull requests:\n%s", j.code, len(g.opened), j.log)
	}
	want := "## Why\n" + reason + "\n\n[tunnel49/loom-e2e#7](" + g.url + "/tunnel49/loom-e2e/issues/7) asks for it.\n\n## How"
	if body := g.opened[0].Body; !strings.Contains(body, want) {
		t.Errorf("the description lacks\n%s\nit is:\n%s", want, body)
	}
	// Scenario: The repo's check of the title and description (spec step-result), with the reason in it.
	checkConventions(t, g.opened[0])
}

// Scenarios: An issue that names no change, A proposal without a reason (spec step-result): no reason came
// from prepare, so the Why only links the issue.
func TestNoReasonLeavesTheWhy(t *testing.T) {
	g, j := bothRunsWithReason(t, "", "", "")
	if j.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit code %d, %d pull requests:\n%s", j.code, len(g.opened), j.log)
	}
	want := "## Why\n[tunnel49/loom-e2e#7](" + g.url + "/tunnel49/loom-e2e/issues/7) asks for it.\n\n## How"
	if body := g.opened[0].Body; !strings.Contains(body, want) {
		t.Errorf("the description lacks\n%s\nit is:\n%s", want, body)
	}
}
