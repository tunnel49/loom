package definition_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/answers"
	"github.com/tunnel49/loom/internal/definition"
)

// sandboxFile gives a file of loom's own config/sandbox.
func sandboxFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// instructionsOf gives the instructions of loom's own step.
func instructionsOf(t *testing.T, step string) string {
	t.Helper()
	d, err := definition.Parse([]byte(sandboxFile(t, step+".yaml")))
	if err != nil {
		t.Fatal(err)
	}
	return d.Instructions
}

func wantTold(t *testing.T, what, text string, told ...string) {
	t.Helper()
	for _, s := range told {
		if !strings.Contains(text, s) {
			t.Errorf("%s lacks %q", what, s)
		}
	}
}

// Scenario: The approved Change (spec agent-sandbox), with loom's own prompt.md and fix.yaml; the form's words are
// checked in the schema of internal/answers.
// Case: the prompts for findings, answers and Tasks begin with "You carry out one Step of a software factory" too.
func TestPromptsAndFixHaveOurTerms(t *testing.T) {
	for _, f := range []string{"prompt.md", "prompt-findings.md", "prompt-answer.md", "prompt-tasks.md"} {
		wantTold(t, f, sandboxFile(t, f), "You carry out one Step of a software factory")
	}
	wantTold(t, "prompt.md", sandboxFile(t, "prompt.md"), "says what the Step has to deliver", "files that the Step doesn't need are missing")
	wantTold(t, "fix", instructionsOf(t, "fix"), "The Change below is already built in this repository",
		"something other than the Change that was approved", "your change puts right what the thread says")
	wantTold(t, "the form of fix", answers.Schema, "something other than the approved Change", "your change puts right what the thread says")
}

// Scenario: Any change to files (spec agent-sandbox), with loom's own review-with-history.yaml.
func TestReviewWithHistoryKeepsAnyChangeInLowerCase(t *testing.T) {
	got := instructionsOf(t, "review-with-history")
	wantTold(t, "review-with-history", got, "Review the change in change.diff", "the agent that wrote the change never saw",
		"the Change is what was approved", "that the Change doesn't mention")
}

// Scenario: A name that code reads (spec agent-sandbox), with loom's own split.yaml.
func TestSplitKeepsTheNameOfItsField(t *testing.T) {
	got := instructionsOf(t, "split")
	wantTold(t, "split", got, "change: a name for its OpenSpec Change", "the names of the Changes that have to be done before it")
}
