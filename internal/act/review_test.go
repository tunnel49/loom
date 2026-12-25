package act_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
)

// review gives the review step as loom's main defines it, for a commit that changed one of its two files.
func review(t *testing.T) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "review.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return step{definition: string(d),
		parent: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n\nconst Name = \"warp\"\n"},
		commit: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n\nconst Name = \"weft\"\n"}}
}

const handed = `{"findings":[{"weight":"block","place":"internal/greet/greet.go:3","problem":"It greets nobody."}]}`

// Scenarios: What the review agent finds, The review's model, A review that finds something (spec
// review-step), The prompt of a step that hands back findings (spec agent-sandbox). The stand-in for
// Claude Code changes every file it can.
func TestReview(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackAs(t, j, "findings.sealed"); got != handed {
		t.Errorf("findings = %s, want %s", got, handed)
	}
	for _, want := range []string{"./docs/notes.md\n", "./internal/greet/greet.go\n", "./change.diff\n", greetIssue.Body,
		"model: claude-opus-5-6\n", "tools: Bash,Read\n", "system prompt: " + findingsPrompt} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	diff, err := os.ReadFile(filepath.Join(j.workspace, "change.diff"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for line := range strings.Lines(string(diff)) {
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	want := []string{"--- a/internal/greet/greet.go", "+++ b/internal/greet/greet.go", `-const Name = "warp"`, `+const Name = "weft"`}
	if !slices.Equal(lines, want) {
		t.Errorf("change.diff has the lines %q, want %q", lines, want)
	}
	for name, content := range review(t).commit {
		if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content {
			t.Errorf("%s = %q, %v; want it as it was", name, got, err)
		}
	}
}

// Scenario: The review's effort (spec review-step).
func TestReviewEffort(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if !strings.Contains(j.log, "effort: high\n") {
		t.Errorf("want the agent started with the effort high:\n%s", j.log)
	}
}

// Scenario: A definition with an effort (spec agent-sandbox).
func TestDefinitionWithAnEffort(t *testing.T) {
	s := trial
	s.definition = "effort: xhigh\n" + trialFile
	if j := runStep(t, s, nil, nil); !strings.Contains(j.log, "effort: xhigh\n") {
		t.Errorf("want the agent started with the effort xhigh:\n%s", j.log)
	}
}

// Scenario: A definition without one (spec agent-sandbox).
func TestDefinitionWithoutAnEffort(t *testing.T) {
	if j := run(t, nil); strings.Contains(j.log, "effort:") {
		t.Errorf("want the agent started without a level:\n%s", j.log)
	}
}

// Scenario: Another step's model (spec review-step).
func TestAnotherStepsModel(t *testing.T) {
	if j := run(t, nil); !strings.Contains(j.log, "model: sonnet\n") {
		t.Errorf("want the agent on Sonnet:\n%s", j.log)
	}
}

// Scenario: No findings handed back (spec review-step).
func TestNoFindingsHandedBack(t *testing.T) {
	t.Setenv("ANSWER", `,"result":"All is well."`)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if j.code == 0 || !strings.Contains(j.log, "::error::act: the agent stopped without handing back a list of findings") {
		t.Errorf("exit code %d; want a failure that says there are no findings:\n%s", j.code, j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenarios: The agent answers in another form, What the review agent finds (spec review-step), in the containers for real.
func TestReviewInItsContainer(t *testing.T) {
	finding := func(weight string) modelproxytest.ToolCall {
		return modelproxytest.ToolCall{Name: "StructuredOutput", Input: map[string]any{"findings": []any{
			map[string]any{"weight": weight, "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}}}}
	}
	j, a := stepInContainers(t, review(t), onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cat change.diff; echo x >> docs/notes.md; echo x > new.md"}},
		finding("grave"), finding("block")))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 {
		t.Fatalf("the model got %d requests, want 3:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, `+const Name = \"weft\"`) || strings.Count(got[1].Text, "Permission denied") != 2 {
		t.Errorf("want the change shown and both writes refused:\n%s", got[1].Text)
	}
	if !strings.Contains(got[2].Text, "Output does not match required schema: /findings/0/weight") {
		t.Errorf("the agent wasn't told what is wrong with its answer:\n%s", got[2].Text)
	}
	// Claude Code gives the fields in an order of its own.
	found, err := findings.Parse([]byte(handedBackAs(t, j, "findings.sealed")))
	want := []findings.Finding{{Weight: "block", Place: "internal/greet/greet.go:3", Problem: "It greets nobody."}}
	if err != nil || !slices.Equal(found, want) {
		t.Errorf("findings = %+v, %v; want %+v", found, err, want)
	}
}

// Scenario: The sign-in runs out during a review (spec step-artifacts). Cloud KMS works for the four
// decryptions and the one key, then answers 401 to everything.
func TestSignInRunsOutDuringAReview(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), map[string]string{"CLOUDKMS_API_URL": envelopetest.ExpiringCloudKMS(t, 5).URL})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackAs(t, j, "findings.sealed"); got != handed {
		t.Errorf("findings = %s, want %s", got, handed)
	}
}

// sandboxStep reads the definition of a step as loom's main has it.
func sandboxStep(t *testing.T, name string) string {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

// Scenario: The same question on another model (spec review-step).
func TestSecondModelDiffersInModelAlone(t *testing.T) {
	a, err := definition.Parse([]byte(sandboxStep(t, "review")))
	if err != nil {
		t.Fatal(err)
	}
	b, err := definition.Parse([]byte(sandboxStep(t, "review-second-model")))
	if err != nil {
		t.Fatal(err)
	}
	if b.Model != "claude-fable-5-2" {
		t.Errorf("model = %q, want claude-fable-5-2", b.Model)
	}
	b.Model = a.Model
	if !reflect.DeepEqual(a, b) {
		t.Errorf("the definitions differ beside the model:\n%+v\n%+v", a, b)
	}
}

// Scenario: The general review (spec review-step).
func TestGeneralReviewDefinition(t *testing.T) {
	a, err := definition.Parse([]byte(sandboxStep(t, "review")))
	if err != nil {
		t.Fatal(err)
	}
	g, err := definition.Parse([]byte(sandboxStep(t, "review-general")))
	if err != nil {
		t.Fatal(err)
	}
	if a.Model != g.Model || a.Effort != g.Effort || a.Result != g.Result || !reflect.DeepEqual(a.Permissions, g.Permissions) {
		t.Errorf("model, effort, result or files differ:\n%+v\n%+v", a, g)
	}
	if g.Effort != "high" || g.Result != definition.Findings {
		t.Errorf("effort %q, result %q", g.Effort, g.Result)
	}
	const fact = "a commit's id has 64 hexadecimal digits"
	if !strings.Contains(strings.ToLower(g.Instructions), fact) {
		t.Errorf("the general review's instructions lack the fact about 64 digits")
	}
	if strings.Contains(strings.ToLower(a.Instructions), "64 hexadecimal") {
		t.Errorf("review is told the facts")
	}
}

// Scenario: What a general review is given (spec review-step).
func TestGeneralReviewIsGiven(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	s := review(t)
	s.definition = sandboxStep(t, "review-general")
	j := runStep(t, s, onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{"./docs/notes.md\n", "./internal/greet/greet.go\n", "./change.diff\n", greetIssue.Body,
		"model: claude-opus-5-6\n", "effort: high\n", "64 hexadecimal digits"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	diff, err := os.ReadFile(filepath.Join(j.workspace, "change.diff"))
	if err != nil || !strings.Contains(string(diff), `+const Name = "weft"`) || strings.Contains(string(diff), "notes.md") {
		t.Errorf("change.diff = %q, %v; want only the one file's change", diff, err)
	}
	for name, content := range s.commit {
		if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content {
			t.Errorf("%s = %q, %v; want it as it was", name, got, err)
		}
	}
}

// refusal is the last line of Claude Code when the model refused: the exit code is 1.
const refusal = `{"type":"result","subtype":"success","is_error":true,"stop_reason":"refusal","result":"refused"}`

// Scenario: The reviewer's model refuses (spec review-step).
func TestReviewerModelRefuses(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	t.Setenv("LAST_LINE", refusal)
	t.Setenv("EXIT", "1")
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if j.code == 0 || !strings.Contains(j.log, "::error::act: the model claude-opus-5-6 refused the request") {
		t.Errorf("exit code %d; want a failure that names the model and says it refused:\n%s", j.code, j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenario: No other model for a review (spec review-step).
func TestReviewStaysOnItsModel(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if !strings.Contains(j.log, `settings: {"switchModelsOnFlag":false}`+"\n") {
		t.Errorf("want Claude Code told not to switch models:\n%s", j.log)
	}
}

// Scenario: A step that isn't a review (spec review-step).
func TestPatchStepToldNothingOfRefusals(t *testing.T) {
	j := run(t, nil)
	if strings.Contains(j.log, "settings:") {
		t.Errorf("want Claude Code told nothing about refusals:\n%s", j.log)
	}
}
