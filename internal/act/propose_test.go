package act_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// propose gives the propose step as loom's main defines it, for a commit of a small Go repository that has a
// change waiting, an archived one, a spec and a decision record.
func propose(t *testing.T) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "propose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return step{definition: string(d), commit: map[string]string{
		"FACTORY.md":                                       "Run the tests with `go test ./...`.\n",
		"go.mod":                                           "module example.com/greet\n\ngo 1.27\n",
		"internal/greet/greet.go":                          "package greet\n",
		"docs/decisions/0001-a/adr.md":                     "# Greet\n",
		"openspec/config.yaml":                             "schema: spec-driven\n",
		"openspec/specs/greet/spec.md":                     "# greet\n",
		"openspec/changes/greet-twice/proposal.md":         "## Why\n",
		"openspec/changes/archive/2026-12-01-old/tasks.md": "- [x] Done\n",
	}}
}

// countWordsTask is a Task in loom-e2e that names a change which the commit lacks.
var countWordsTask = githubtest.Issue{Title: "Count words", Author: "ada", Body: "Count the words.\n\n## Change\n\ncount-words\n"}

// onProposal gives the environment of the prepare job for the step propose and countWordsTask.
func onProposal(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"STEP": "propose", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, countWordsTask, map[string]string{"ada": "admin"}),
	}
}

// Scenario: A Task whose change is there (spec agent-sandbox), through the step's agent: it is told the Task and
// not the change's files.
func TestProposeAgentIsNotToldTheChange(t *testing.T) {
	s := propose(t)
	s.commit = maps.Clone(s.commit)
	s.commit["openspec/changes/count-words/proposal.md"] = "## Why\nSECRET PROPOSAL\n"
	j := runStep(t, s, onProposal(t), nil)
	told, _, _ := strings.Cut(j.log[strings.Index(j.log, "told: "):], "<end>\n")
	if j.code != 0 || !strings.Contains(told, "Count the words.") || strings.Contains(told, "SECRET PROPOSAL") {
		t.Errorf("exit code %d; want an agent told the Task and not the change:\n%s", j.code, told)
	}
}

// toldPropose runs the step propose on countWordsTask and gives what its agent is told.
func toldPropose(t *testing.T) string {
	t.Helper()
	j := runStep(t, propose(t), onProposal(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told, _, _ := strings.Cut(j.log[strings.Index(j.log, "told: "):], "<end>\n")
	return told
}

// Scenario: Told to follow the discussion (spec propose-step).
func TestProposeToldToFollowTheDiscussion(t *testing.T) {
	told := toldPropose(t)
	for _, want := range []string{"The Task's discussion", "what a person wrote last counts", "What the factory wrote is a suggestion until a person agrees", "the account that Claude's sessions write with"} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told)
		}
	}
}

// Scenario: Told to leave open questions to a person (spec propose-step).
func TestProposeToldToLeaveOpenQuestionsToAPerson(t *testing.T) {
	want := "a question that the work can't go on without is still open in the discussion"
	if told := toldPropose(t); !strings.Contains(told, want) {
		t.Errorf("the agent isn't told %q:\n%s", want, told)
	}
}
