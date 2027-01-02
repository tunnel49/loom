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
		"tests/greet_test.go":          "package tests\n\nimport \"testing\"\n\nfunc TestGreet(t *testing.T) {}\n",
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
	// The commit is on main.
	issue := greetIssue
	issue.Compare = &githubtest.Compare{MergeBase: func(commit string) string { return commit }}
	return map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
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
	const main = `package main

import "example.com/greet/internal/greet"

func main() { println(greet.Greeting("weft")) }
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
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/cmd/greet/main.go", "content": main}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "go test ./internal/..."}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 7 {
		t.Fatalf("the model got %d requests, want 7:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, "Permission denied") {
		t.Errorf("the change to the spec wasn't refused:\n%s", j.log)
	}
	if !strings.Contains(got[6].Text, `ok  \texample.com/greet/internal/greet`) {
		t.Errorf("the agent didn't get the passing tests:\n%s", j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"cmd/greet/main.go", "internal/greet/greet.go", "internal/greet/greet_test.go"}; !slices.Equal(got, want) {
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

// buildModule adds to the commit of s a Go module in build/ that uses the module moduletest's proxy has, and gives the
// environment for the prepare job.
func buildModule(t *testing.T, s step) map[string]string {
	t.Helper()
	s.commit["build/go.mod"] = strings.Replace(moduletest.GoMod, "example.com/loomed", "example.com/loomed/build", 1)
	s.commit["build/go.sum"] = moduletest.GoSum
	s.commit["build/flow.go"] = "package build\n\nimport _ \"example.com/thread\"\n"
	s.commit["build/cmd/flow/main.go"] = "package main\n\nfunc main() {}\n"
	env := onGreetIssue(t)
	env["GOPROXY"] = moduletest.Proxy(t)
	return env
}

// Scenario: The agent changes the module in build/ (spec implement-step), also for a change under build/cmd/, in the
// containers for real.
func TestImplementInTheBuildModule(t *testing.T) {
	s := implement(t)
	env := buildModule(t, s)
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/flow.go", "content": "package build\n\nconst Name = \"flow\"\n"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/flow_test.go", "content": "package build_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/thread\"\n)\n\nfunc TestFlow(t *testing.T) {\n\tif thread.Colour != \"red\" {\n\t\tt.Error(thread.Colour)\n\t}\n}\n"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/cmd/flow/main.go", "content": "package main\n\nfunc main() { println(\"flow\") }\n"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cd build && go test ./..."}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 5 {
		t.Fatalf("the model got %d requests, want 5:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[4].Text, `ok  \texample.com/loomed/build`) {
		t.Errorf("the agent didn't get the passing test:\n%s", j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"build/cmd/flow/main.go", "build/flow.go", "build/flow_test.go"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenario: The agent changes the module's test data (spec implement-step), in the containers for real.
func TestImplementChangesTheTestDataOfBuild(t *testing.T) {
	s := implement(t)
	env := buildModule(t, s)
	s.commit["build/testdata/colour.txt"] = "blue\n"
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/testdata/colour.txt", "content": "red\n"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/testdata/more/other.txt", "content": "x\n"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/build/data_test.go", "content": "package build_test\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestData(t *testing.T) {\n\tb, err := os.ReadFile(\"testdata/colour.txt\")\n\tif err != nil || string(b) != \"red\\n\" {\n\t\tt.Error(string(b), err)\n\t}\n}\n"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cd build && go test ./..."}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 5 {
		t.Fatalf("the model got %d requests, want 5:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[4].Text, `ok  \texample.com/loomed/build`) {
		t.Errorf("the agent didn't get the passing test:\n%s", j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"build/data_test.go", "build/testdata/colour.txt", "build/testdata/more/other.txt"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenario: The agent changes a dependency (spec implement-step), in the containers for real.
func TestImplementCannotChangeADependency(t *testing.T) {
	s := implement(t)
	env := buildModule(t, s)
	j, a := stepInContainers(t, s, env, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo '// x' >> build/go.mod"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo '// x' >> build/vendor/example.com/thread/thread.go"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 {
		t.Fatalf("the model got %d requests, want 3:\n%s", len(got), j.log)
	}
	for i, file := range []string{"build/go.mod", "build/vendor/example.com/thread/thread.go"} {
		if !strings.Contains(got[i+1].Text, file+": Permission denied") {
			t.Errorf("the change to %s wasn't refused:\n%s", file, got[i+1].Text)
		}
	}
	if got := changed(handedBack(t, j)); len(got) != 0 {
		t.Errorf("the patch changes %q, want nothing", got)
	}
}

// Case (spec implement-step, "The implement step opens the module in build/"): the definition opens the code in build/
// for change, its module files and dependencies for reading only, and its policy allows what the agent can change.
func TestImplementDefinitionOfBuild(t *testing.T) {
	d, err := definition.Parse([]byte(implement(t).definition))
	if err != nil {
		t.Fatal(err)
	}
	for name, writable := range map[string]bool{"build/flow.go": true, "build/cmd/flow/main.go": true, "build/cmd/flow/x/y.go": true,
		"build/testdata/one-reviewer/a.yaml": true, "build/testdata/new/b.txt": true,
		"build/go.mod": false, "build/go.sum": false, "build/vendor/example.com/thread/thread.go": false, "build/vendor/modules.txt": false,
		"build/internal/x.go": false} {
		if d.Writable(name) != writable || d.Allowed(name) != writable {
			t.Errorf("%s: writable %t, allowed %t, want %t", name, d.Writable(name), d.Allowed(name), writable)
		}
	}
	for _, name := range []string{"build/go.mod", "build/go.sum", "build/vendor/example.com/thread/thread.go"} {
		if !d.Readable(name) {
			t.Errorf("%s isn't readable", name)
		}
	}
}

// Scenario: A new folder (spec agent-sandbox), for a scenario that needs a new package and command, in the containers for real.
// Case (spec agent-sandbox, "Files deleted, renamed and moved"): a file that is executable in the commit, as all of them are
// here, still is once Claude Code's Edit has changed it.
func TestImplementANewPackage(t *testing.T) {
	j, _ := stepInContainers(t, implement(t), onGreetIssue(t), modelproxytest.Model("It has a package for names.",
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/internal/name/name.go", "content": "package name\n"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "mkdir cmd/name && printf 'package main\\n\\nfunc main() {}\\n' > cmd/name/main.go"}},
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/cmd/greet/main.go"}},
		modelproxytest.ToolCall{Name: "Edit", Input: map[string]any{
			"file_path": "/workspace/cmd/greet/main.go", "old_string": "func main()", "new_string": "// main greets.\nfunc main()"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	patch := handedBack(t, j)
	if got, want := changed(patch), []string{"cmd/greet/main.go", "cmd/name/main.go", "internal/name/name.go"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q:\n%s", got, want, j.log)
	}
	if strings.Contains(patch, "\nold mode ") {
		t.Errorf("the edited file isn't executable any more:\n%s", patch)
	}
}

// Scenario: The reason of a named change (spec step-result), from prepare through the act job: it is handed on beside
// the patch, encrypted.
func TestReasonIsHandedOn(t *testing.T) {
	s := implement(t)
	for name, content := range map[string]string{
		"proposal.md": "## Why\nIt greets\nnobody by name.\n\nTask: #7\n", "tasks.md": "# Tasks\n", "specs/greet/spec.md": "# greet\n",
	} {
		s.commit["openspec/changes/greet-by-name/"+name] = content
	}
	env := onGreetIssue(t)
	env["GITHUB_API_URL"] = githubtest.GitHub(t, githubtest.Issue{Title: "Greet by name", Author: "ada",
		Body: "## Change\n\ngreet-by-name\n"}, map[string]string{"ada": "admin"})
	j := runStep(t, s, env, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackFile(t, j, "reason.md.sealed"); got != "It greets nobody by name." {
		t.Errorf("reason = %q", got)
	}
	// Scenario: A change that is done (spec step-result): the name of the change goes on too, for finalize.
	if got := handedBackFile(t, j, "change.md.sealed"); got != "greet-by-name" {
		t.Errorf("change = %q", got)
	}
	handedBackFile(t, j, "patch.sealed")
}

// Scenario: The pull request brings the approved change (spec approved-change), the part of the act job: what prepare hands
// on for finalize to put in again goes on as it is, encrypted.
func TestApprovedChangeIsHandedOn(t *testing.T) {
	s := implement(t)
	s.first = true // a checkout
	dir := t.TempDir()
	env := onGreetIssue(t)
	for name, content := range map[string]string{"text.md": "Greet by name.", "change.md": "+dialekt/spec/greet.feature=x\n", "put": "#!/bin/sh\nexit 0\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env["STEP"] = "implement"
	env["SIGNATURE_NEEDED"], env["SIGNED_TITLE"], env["SIGNED_FILE"] = "true", "Greet by name", filepath.Join(dir, "text.md")
	env["SIGNED_CHANGE"], env["PUT_CHANGE"] = filepath.Join(dir, "change.md"), filepath.Join(dir, "put")
	j := runStep(t, s, env, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackFile(t, j, "approved-change.sealed"); !strings.Contains(got, "dialekt/spec/greet.feature") {
		t.Errorf("approved change = %q, want the approved text", got)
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
		// Only this line is there for every change: a deletion, an empty file and a binary one have no "+++ b/<name>".
		// A patch has no renames, so both names are the same.
		if names, ok := strings.CutPrefix(line, "diff --git a/"); ok {
			names = strings.TrimSuffix(names, "\n")
			paths[names[:(len(names)-len(" b/"))/2]] = true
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
