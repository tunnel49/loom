package act_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/answers"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const reviewer = "tunnel49-loom-finalize[bot]"

// fixing gives the step fix as loom's main defines it, with the environment of the prepare job for pull request 8 of
// loom-e2e, which has the threads and the comments.
func fixing(t *testing.T, threads []githubtest.Thread, comments []githubtest.Text) (step, map[string]string) {
	t.Helper()
	s := implement(t)
	s.definition = sandboxStep(t, "fix")
	s.first = true
	p := &githubtest.Pull{State: "open", Author: reviewer, Branch: "implement/7-greet-by-name", Base: "main",
		CommittedAt: "2026-12-10T12:00:00Z", Threads: threads, Comments: comments}
	env := onGreetIssue(t)
	env["STEP"] = "fix"
	env["GITHUB_API_URL"] = githubtest.GitHubWith(t, greetIssue, map[string]string{"ada": "admin", "wren": "write"}, p)
	return s, env
}

func twoThreads() []githubtest.Thread {
	return []githubtest.Thread{
		{Comments: []githubtest.Text{{Body: "It greets nobody.", Author: reviewer, At: "2026-12-09T12:00:00Z", Path: "internal/greet/greet.go", Line: 3}}},
		{Comments: []githubtest.Text{{Body: "No test.", Author: reviewer, At: "2026-12-09T12:00:00Z", Path: "tests/greet_test.go", Line: 1}}},
	}
}

// Scenario: The agent is told how to answer (spec fix-step).
func TestTheFixAgentIsToldHowToAnswer(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":{"report":"Done.","answers":[]}`)
	s, env := fixing(t, twoThreads(), nil)
	j := runStep(t, s, env, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{
		"wrote this in thread 5058081001 on internal/greet/greet.go, line 3:", "wrote this in thread 5058081002 on tests/greet_test.go, line 1:",
		"`fixed`: your change puts right", "`person`: a person has to decide", "asks for something other than the change that was approved",
		"form: " + answers.Schema,
	} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	var form map[string]any
	if err := json.Unmarshal([]byte(answers.Schema), &form); err != nil {
		t.Fatal(err)
	}
	props := form["properties"].(map[string]any)
	if props["report"] == nil || props["answers"] == nil {
		t.Errorf("the form is %v, want a report and the answers", form)
	}
}

// Scenario: No open threads (spec fix-step).
func TestTheFixAgentHasNoOpenThreads(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":{"report":"I fixed it.","answers":[]}`)
	s, env := fixing(t, nil, []githubtest.Text{{Body: "The test fails.", Author: "wren", At: "2026-12-11T12:00:00Z"}})
	j := runStep(t, s, env, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Contains(j.log, "wrote this in thread") {
		t.Errorf("the agent is told of a thread:\n%s", j.log)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "I fixed it." {
		t.Errorf("report = %q, want the agent's words", got)
	}
	if got := handedBackFile(t, j, "answers.sealed"); got != "[]" {
		t.Errorf("answers = %s, want none", got)
	}
}

// Scenario: A fix's answers are handed on (spec step-artifacts).
func TestAFixsAnswersAreHandedOn(t *testing.T) {
	handed := `{"answers":[{"thread":5058081001,"state":"fixed","words":"Now it greets."},{"thread":5058081002,"state":"person","words":"Not in the change."}],"report":"Changed greet."}`
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	s, env := fixing(t, twoThreads(), nil)
	j := runStep(t, s, env, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	files, err := os.ReadDir(j.upload)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	for _, want := range []string{"patch.sealed", "report.sealed", "answers.sealed"} {
		if _, err := os.Stat(filepath.Join(j.upload, want)); err != nil {
			t.Errorf("the job uploads %v, want %s among them", names, want)
		}
	}
	if patch := handedBackFile(t, j, "patch.sealed"); !strings.Contains(patch, "diff --git") {
		t.Errorf("patch = %q, want a diff", patch)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "Changed greet." {
		t.Errorf("report = %q, want the agent's words", got)
	}
	want := `[{"thread":5058081001,"state":"fixed","words":"Now it greets."},{"thread":5058081002,"state":"person","words":"Not in the change."}]`
	if got := handedBackFile(t, j, "answers.sealed"); got != want {
		t.Errorf("answers = %s, want %s", got, want)
	}
	for _, name := range []string{"report.sealed", "answers.sealed"} {
		sealed, _ := os.ReadFile(filepath.Join(j.upload, name))
		if strings.Contains(string(sealed), "greet") {
			t.Errorf("%s is plaintext", name)
		}
	}
}

// The form that the agent hands back must be right: otherwise the step fails and uploads nothing.
func TestAFixWithoutItsFormUploadsNothing(t *testing.T) {
	for name, answer := range map[string]string{
		"no form":      ``,
		"another form": `,"structured_output":{"findings":[]}`,
		"a bad state":  `,"structured_output":{"report":"x","answers":[{"thread":1,"state":"maybe","words":"w"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ANSWER", answer)
			s, env := fixing(t, twoThreads(), nil)
			j := runStep(t, s, env, nil)
			files, _ := os.ReadDir(j.upload)
			if j.code == 0 || len(files) != 0 {
				t.Errorf("exit code %d, uploads %v; want a failure and nothing:\n%s", j.code, files, j.log)
			}
		})
	}
}
