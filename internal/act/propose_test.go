package act_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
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

// Scenarios: What the propose agent is asked, Told to leave decisions (spec propose-step). The stand-in for Claude
// Code says what it was told and its model.
func TestWhatTheProposeAgentIsAsked(t *testing.T) {
	j := runStep(t, propose(t), onProposal(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	task := "The Task to write the OpenSpec change count-words for, tunnel49/loom-e2e#7:\n\n# Count words\n\n" + countWordsTask.Body + "\n"
	told, _, _ := strings.Cut(j.log[strings.Index(j.log, "told: "):], "<end>\n")
	if !strings.HasSuffix(told, "\n\n"+task) {
		t.Errorf("the agent was told %q, want the step's instructions and then %q", told, task)
	}
	for _, want := range []string{"Write the OpenSpec change that the Task below names under `## Change`",
		"Write nothing, and report why, if the Task takes more than one change, or rests on a choice that binds later changes too and that `docs/decisions/` doesn't settle. Say then how you would split it, or what a person has to decide."} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent wasn't told %q:\n%s", want, told)
		}
	}
	if !strings.Contains(j.log, "model: claude-opus-5-6\n") {
		t.Errorf("want the agent on claude-opus-5-6:\n%s", j.log)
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

// Scenarios: What the propose agent can change, A Task gets its change (spec propose-step). The stand-in for Claude Code
// changes every file it can.
func TestWhatTheProposeAgentCanChange(t *testing.T) {
	s := propose(t)
	j := runStep(t, s, onProposal(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	var found []string
	for line := range strings.Lines(j.log) {
		if name, ok := strings.CutPrefix(line, "./"); ok {
			found = append(found, strings.TrimSpace(name))
		}
	}
	var want []string
	for name := range s.commit {
		want = append(want, name)
	}
	slices.Sort(want)
	if slices.Sort(found); !slices.Equal(found, want) {
		t.Errorf("the agent found %q, want every file of the commit: %q", found, want)
	}
	want = []string{"openspec/changes/archive/2026-12-01-old/tasks.md", "openspec/changes/greet-twice/proposal.md"}
	if got := changed(handedBack(t, j)); !slices.Equal(got, want) {
		t.Errorf("the agent could change %q, want %q", got, want)
	}
}
