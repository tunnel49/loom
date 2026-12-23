package act_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/moduletest"
)

// implement gives the implement step as loom's main defines it, for the commit of a small Go
// repository laid out as loom-e2e is.
func implement(t *testing.T) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "implement.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return step{definition: string(d), commit: map[string]string{
		".github/workflows/ci.yaml":    "name: ci\n",
		"CLAUDE.md":                    "@FACTORY.md\n\nEvery change needs a proposal.\n",
		"FACTORY.md":                   "Run the tests with `go test ./...`.\n",
		"docs/notes.md":                "notes\n",
		"go.mod":                       "module example.com/greet\n\ngo 1.27\n",
		"cmd/greet/main.go":            "package main\n\nimport \"example.com/greet/internal/greet\"\n\nfunc main() { println(greet.Greeting()) }\n",
		"internal/greet/greet.go":      "package greet\n\nfunc Greeting() string { return \"hello\" }\n",
		"go.sum":                       "",
		"tests/greet_test.go":          "package tests\n",
		"tofu/0-org/main.tf":           "# greet\n",
		"config/greet.yaml":            "greeting: hello\n",
		"images/greet/Containerfile":   "FROM scratch\n",
		"apps/greet.json":              "{}\n",
		"README.md":                    "# greet\n",
		"docs/decisions/0001-a/adr.md": "# Greet\n",
		"openspec/config.yaml":         "schema: spec-driven\n",
		"openspec/specs/greet/spec.md": "# greet\n",

		"openspec/changes/greet-twice/proposal.md": "## Why\n",
	}}
}

// greetIssue is an issue in loom-e2e that holds one scenario.
var greetIssue = githubtest.Issue{Title: "Greet by name", Author: "ada",
	Body: "#### Scenario: A name is given\n- **WHEN** `greet` runs with `weft`\n- **THEN** it prints `hello weft`"}

// toldGreetIssue is what an agent is told of greetIssue.
var toldGreetIssue = "The issue to work on, tunnel49/loom-e2e#7:\n\n# Greet by name\n\n" + greetIssue.Body + "\n"

// onGreetIssue gives the environment of the prepare job for greetIssue.
func onGreetIssue(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, greetIssue, map[string]string{"ada": "admin"}),
	}
}

// Scenarios: What the agent finds, What the agent can change (spec implement-step). The stand-in for Claude Code changes every
// file it can, so the patch names those.
func TestWhatTheImplementAgentFinds(t *testing.T) {
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	var found []string
	for line := range strings.Lines(j.log) {
		if name, ok := strings.CutPrefix(line, "./"); ok {
			found = append(found, strings.TrimSpace(name))
		}
	}
	open := []string{"README.md", "apps/greet.json", "cmd/greet/main.go", "config/greet.yaml", "docs/notes.md", "images/greet/Containerfile",
		"internal/greet/greet.go", "tests/greet_test.go", "tofu/0-org/main.tf"}
	want := append([]string{".github/workflows/ci.yaml", "FACTORY.md", "go.mod", "go.sum", "openspec/specs/greet/spec.md"}, open...)
	slices.Sort(want)
	if slices.Sort(found); !slices.Equal(found, want) {
		t.Errorf("the agent found %q, want %q", found, want)
	}
	if got := changed(handedBack(t, j)); !slices.Equal(got, open) {
		t.Errorf("the agent could change %q, want %q", got, open)
	}
	if !strings.Contains(j.log, greetIssue.Body) {
		t.Errorf("the agent wasn't told the issue's scenario:\n%s", j.log)
	}
}

// Scenarios: An issue with one scenario, The agent changes the spec (spec implement-step), in the
// containers for real.
func TestImplementAScenario(t *testing.T) {
	const code = `package greet

func Greeting(name string) string { return "hello " + name }
`
	const test = `package greet_test

import (
	"testing"

	"example.com/greet/internal/greet"
)

func TestNameIsGiven(t *testing.T) {
	if got := greet.Greeting("weft"); got != "hello weft" {
		t.Error(got)
	}
}
`
	j, a := stepInContainers(t, implement(t), onGreetIssue(t), modelproxytest.Model("It greets by name.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo changed >> openspec/specs/greet/spec.md"}},
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/internal/greet/greet.go"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/greet/greet.go", "content": code}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/greet/greet_test.go", "content": test}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "go test ./internal/..."}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 6 {
		t.Fatalf("the model got %d requests, want 6:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, "Permission denied") {
		t.Errorf("the change to the spec wasn't refused:\n%s", j.log)
	}
	if !strings.Contains(got[5].Text, `ok  \texample.com/greet/internal/greet`) {
		t.Errorf("the agent didn't get the passing tests:\n%s", j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"internal/greet/greet.go", "internal/greet/greet_test.go"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenarios: A Go module that needs another module, git at the workspace's root, A file opened by its name (spec
// agent-sandbox), in the containers for real.
func TestImplementWithAnotherModule(t *testing.T) {
	s := implement(t)
	s.commit["go.mod"] = moduletest.GoMod
	s.commit["go.sum"] = moduletest.GoSum
	s.commit["cmd/greet/main.go"] = "package main\n\nfunc main() {}\n"
	s.commit["internal/loomed/loomed_test.go"] = moduletest.Test
	env := onGreetIssue(t)
	env["GOPROXY"] = moduletest.Proxy(t)
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "go test ./internal/loomed"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "git init"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo more >> README.md; go build -o program ./cmd/greet"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/name/name.go", "content": "package name\n"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 5 {
		t.Fatalf("the model got %d requests, want 5:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, `ok  \texample.com/loomed/internal/loomed`) {
		t.Errorf("the agent didn't get the passing test:\n%s", j.log)
	}
	if !strings.Contains(got[2].Text, "/workspace/.git: Permission denied") {
		t.Errorf("git init wasn't refused:\n%s", j.log)
	}
	if !strings.Contains(got[3].Text, "program: permission denied") {
		t.Errorf("a program built at the root wasn't refused:\n%s", j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"README.md", "internal/name/name.go"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenario: A new folder (spec agent-sandbox), for a scenario that needs a new package and command, in the containers for real.
func TestImplementANewPackage(t *testing.T) {
	j, _ := stepInContainers(t, implement(t), onGreetIssue(t), modelproxytest.Model("It has a package for names.",
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/name/name.go", "content": "package name\n"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "mkdir cmd/name && printf 'package main\\n\\nfunc main() {}\\n' > cmd/name/main.go"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"cmd/name/main.go", "internal/name/name.go"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q:\n%s", got, want, j.log)
	}
}

// Case (spec implement-step, "The implement step opens the code, its configuration and its documentation"): the
// step's policy allows a change to a file exactly when the agent can make it.
func TestImplementPolicy(t *testing.T) {
	s := implement(t)
	d, err := definition.Parse([]byte(s.definition))
	if err != nil {
		t.Fatal(err)
	}
	for name := range s.commit {
		if d.Allowed(name) != d.Writable(name) {
			t.Errorf("%s: allowed %t, writable %t", name, d.Allowed(name), d.Writable(name))
		}
	}
}

// changed gives the paths a patch changes, sorted.
func changed(patch string) []string {
	paths := map[string]bool{}
	for line := range strings.Lines(patch) {
		if name, ok := strings.CutPrefix(line, "+++ b/"); ok {
			paths[strings.TrimSpace(name)] = true
		}
	}
	return slices.Sorted(maps.Keys(paths))
}

// Case (spec step-result, "A patch within the policy"): the policy of `trial` allows a change to a
// file exactly when its agent can make it.
func TestTrialPolicy(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "trial.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := definition.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"README.md", "docs/README.md", "docs/design.md", "CLAUDE.md"} {
		if d.Allowed(name) != d.Writable(name) {
			t.Errorf("%s: allowed %t, writable %t", name, d.Allowed(name), d.Writable(name))
		}
	}
}
