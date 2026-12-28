package act_test

import (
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

// Scenario: A change that keeps the tests passing (spec agent-sandbox), as far as the act job goes: with folders named, it
// has Claude Code call the hook at the start and after each batch of tools, with those folders.
func TestHookIsGivenWithFolders(t *testing.T) {
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{`settings: {"hooks":{`, `"SessionStart"`, `"PostToolBatch"`, `/opt/loom/testhook session-start`, `/opt/loom/testhook after-batch . build"`} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %s:\n%s", want, j.log)
		}
	}
}

// Scenario: What the agent is told of the tests (spec implement-step).
func TestImplementAgentIsToldOfTheTests(t *testing.T) {
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	want := "After each turn in which you change a file, `go test ./...` runs by itself in the root and in `build/`, where there is a Go\n" +
		"module, and you get the result. Run tests yourself when you want something else."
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

// Scenario: The agent breaks a test in build/ (spec implement-step), in the containers for real. Case (spec agent-sandbox, "The
// agent gets the tests' result after a change"): in the agent's container, an agent that breaks a test gets its name and output,
// and a change of a file by Bash counts.
func TestImplementBreaksATestInBuild(t *testing.T) {
	s := implement(t)
	env := buildModule(t, s)
	s.commit["build/flow.go"] = "package build\n\nimport _ \"example.com/thread\"\n\nconst Name = \"flow\"\n"
	s.commit["build/flow_test.go"] = "package build_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/loomed/build\"\n)\n\nfunc TestFlowName(t *testing.T) {\n\tif build.Name != \"flow\" {\n\t\tt.Errorf(\"the name is %q\", build.Name)\n\t}\n}\n"
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/build/flow.go"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "printf 'package build\\n\\nimport _ \"example.com/thread\"\\n\\nconst Name = \"other\"\\n' > build/flow.go"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo '// ok' >> README.md"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 4 {
		t.Fatalf("the model got %d requests, want 4, the hook using no turn:\n%s", len(got), j.log)
	}
	if strings.Contains(got[1].Text, "TestFlowName") {
		t.Errorf("the tests ran after a turn that changed nothing")
	}
	for _, want := range []string{"TestFlowName", `the name is`} {
		if !strings.Contains(got[2].Text, want) {
			t.Errorf("the agent isn't told %q after it broke the test:\n%s", want, got[2].Text)
		}
	}
}

// Scenario: A change that keeps the tests passing (spec agent-sandbox), in the containers for real.
func TestImplementKeepsTestsPassing(t *testing.T) {
	j, a := stepInContainers(t, implement(t), onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo '// more' >> internal/greet/greet.go"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 2 || !strings.Contains(got[1].Text, "The Go tests pass in .") {
		t.Errorf("want 2 requests, the second saying the tests pass, got %d:\n%s", len(got), j.log)
	}
}
