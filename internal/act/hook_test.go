package act_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
)

// Scenario: A definition that names no folders (spec agent-sandbox): the agent is given no hook.
func TestNoHookWithoutFolders(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Contains(j.log, "settings:") || strings.Contains(j.log, "testhook") {
		t.Errorf("the agent is given a hook:\n%s", j.log)
	}
}

// Scenario: All tests pass (spec agent-sandbox), as far as the act job goes: with folders named, it
// has Claude Code call the hook at the start and when the agent says that it is done, with those folders.
func TestHookIsGivenWithFolders(t *testing.T) {
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{`settings: {"hooks":{`, `"SessionStart"`, `"Stop"`, `/opt/loom/testhook session-start`, `/opt/loom/testhook stop . build"`} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %s:\n%s", want, j.log)
		}
	}
}

// Scenario: What the agent is told of the tests (spec implement-step), with the words of the proposal.
func TestImplementAgentIsToldOfTheTests(t *testing.T) {
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	want := "When you say that you are done, all Go tests run in the root and in `build/`. Where the repository has a `config/golangci.yaml`, the lines you changed that no test runs are then looked up too, and what the linters find in what you changed. You hear of it only if there is something to put right."
	told, _, _ := strings.Cut(j.log, "\nsystem prompt:")
	if !strings.Contains(told, strings.ReplaceAll(want, "\n", "\n")) {
		t.Errorf("the agent isn't told of the tests:\n%s", told)
	}
	d, err := definition.Parse([]byte(implement(t).definition))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(d.TestDirs(), " "); got != ". build" {
		t.Errorf("the implement step's folders are %q", got)
	}
}

// Scenario: The agent is done while a test in build/ fails (spec implement-step), in the containers for real; and The agent
// changes files over several turns, A test fails and The agent needs several tries (spec agent-sandbox): the agent breaks a test
// with Bash, says that it is done, and hears of the test's name and output and is asked for its whole report again; it puts the
// test right, and the job succeeds with the tests having run twice.
// This test needs the agent's container, so it skips itself in the sandbox and runs in ci.
func TestImplementBreaksATestInBuild(t *testing.T) {
	s := implement(t)
	env := buildModule(t, s)
	s.commit["build/flow.go"] = "package build\n\nimport _ \"example.com/thread\"\n\nconst Name = \"flow\"\n"
	s.commit["build/flow_test.go"] = "package build_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/loomed/build\"\n)\n\nfunc TestFlowName(t *testing.T) {\n\tif build.Name != \"flow\" {\n\t\tt.Errorf(\"the name is %q\", build.Name)\n\t}\n}\n"
	broken := modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "printf 'package build\\n\\nimport _ \"example.com/thread\"\\n\\nconst Name = \"other\"\\n' > build/flow.go"}}
	fixed := modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "printf 'package build\\n\\nimport _ \"example.com/thread\"\\n\\nconst Name = \"flow\"\\n' > build/flow.go"}}
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/build/flow.go"}},
		broken,
		modelproxytest.ToolCall{}, // says that it is done while the test is broken
		fixed,
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	var told []string
	for _, r := range got {
		if strings.Contains(r.Text, "TestFlowName") {
			told = append(told, r.Text)
		}
	}
	if len(told) == 0 {
		t.Fatalf("the agent is never told of the failing test:\n%s", j.log)
	}
	for _, want := range []string{"TestFlowName", "the name is", "give your whole report again, with what still fails"} {
		if !strings.Contains(told[0], want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told[0])
		}
	}
	if strings.Contains(got[len(got)-1].Text, "tests passed") {
		t.Errorf("the agent is told that the tests passed")
	}
	if len(got) != 5 {
		t.Errorf("the model got %d requests, want 5:\n%s", len(got), j.log)
	}
	// Claude Code's own log has each line twice, in "output" and "stderr": count the lines of the log. A run that takes over
	// a second also has a line "hook_progress" with what it has written so far.
	failedRuns, passedRuns := 0, 0
	for line := range strings.Lines(j.log) {
		if !strings.Contains(line, `"subtype":"hook_response"`) {
			continue
		}
		if strings.Contains(line, "the Go tests failed in build: Failing tests: TestFlowName") {
			failedRuns++
		}
		if strings.Contains(line, "the Go tests passed in") {
			passedRuns++
		}
	}
	if failedRuns != 1 || passedRuns != 1 {
		t.Errorf("the log has %d lines for a failed run and %d for a run that passed, want 1 and 1:\n%s", failedRuns, passedRuns, j.log)
	}
}

// Scenario: All tests pass (spec agent-sandbox), in the containers for real: the agent is told nothing, so the model gets no
// further request. Skips itself in the sandbox and runs in ci.
func TestImplementKeepsTestsPassing(t *testing.T) {
	j, a := stepInContainers(t, implement(t), onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo '// more' >> internal/greet/greet.go"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := a.Requests(); len(got) != 2 {
		t.Errorf("want 2 requests, got %d:\n%s", len(got), j.log)
	}
	if !strings.Contains(j.log, "the Go tests passed in .") {
		t.Errorf("the log has no line for the run:\n%s", j.log)
	}
}

// Scenario: The agent is done with an untested line and a finding (spec implement-step), and A new line without a test, A new finding,
// The agent adds the test and The agent can end with lines and findings left (spec agent-sandbox): in the containers for real, with
// loom's config/golangci.yaml and the golangci-lint of the image. The agent adds a function that no test runs and that ignores
// the error of os.WriteFile, says that it is done, hears of both, puts both right and the job succeeds with the tests having run twice.
// This test needs the agent's container, so it skips itself in the sandbox and runs in ci.
func TestImplementUntestedLineAndFinding(t *testing.T) {
	s := implement(t)
	list, err := os.ReadFile(filepath.Join("..", "..", "config", "golangci.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s.commit["config/golangci.yaml"] = string(list)
	write := func(name, content string) modelproxytest.ToolCall {
		return modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/greet/" + name, "content": content}}
	}
	j, a := stepInContainers(t, s, onGreetIssue(t), modelproxytest.Model("Done.",
		write("save.go", "package greet\n\nimport \"os\"\n\nfunc Save(path string) {\n\tos.WriteFile(path, []byte(Greeting()), 0o600)\n}\n"),
		modelproxytest.ToolCall{}, // says that it is done
		write("save.go", "package greet\n\nimport \"os\"\n\nfunc Save(path string) error {\n\treturn os.WriteFile(path, []byte(Greeting()), 0o600)\n}\n"),
		// The list has testpackage: a test in its own package, as ci would have it.
		write("save_test.go", "package greet_test\n\nimport (\n\t\"path/filepath\"\n\t\"testing\"\n\n\t\"example.com/greet/internal/greet\"\n)\n\nfunc TestSave(t *testing.T) {\n\tif err := greet.Save(filepath.Join(t.TempDir(), \"x\")); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"),
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 5 {
		t.Fatalf("the model got %d requests, want 5:\n%s", len(got), j.log)
	}
	for _, want := range []string{"internal/greet/save.go:6", "run by no test", "(errcheck)", "give your whole report again, with what is left"} {
		if !strings.Contains(got[2].Text, want) {
			t.Errorf("the agent isn't told %q after it said that it is done:\n%s", want, got[2].Text)
		}
	}
	// A request holds the whole conversation: the hook spoke once if its words are in the last request once.
	if n := strings.Count(got[len(got)-1].Text, "Stop hook feedback:"); n != 1 {
		t.Errorf("the agent heard of its checks %d times, want 1:\n%s", n, got[len(got)-1].Text)
	}
	// Claude Code's log has each line of the hook twice, in "output" and "stderr": count the log's lines for a run.
	runs, counted := 0, 0
	for line := range strings.Lines(j.log) {
		if !strings.Contains(line, `"subtype":"hook_response"`) {
			continue
		}
		if strings.Contains(line, "the Go tests passed in .") {
			runs++
		}
		if strings.Contains(line, "1 changed line that no test runs, 1 new finding") {
			counted++
		}
	}
	if runs != 2 {
		t.Errorf("the log has %d lines for runs, want 2:\n%s", runs, j.log)
	}
	if counted != 1 {
		t.Errorf("the log counts what the agent was told of in %d lines, want 1:\n%s", counted, j.log)
	}
}
