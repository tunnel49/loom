package build_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

const workflowsSpec = "change-build"

const goAndRust = `go:
  takes: {code: [go]}
rust:
  takes: {code: [rust]}
  sandbox: rust
`

// configWith writes a config directory with the given build-workflows.yaml, and a task-authors.yaml.
func configWith(t *testing.T, workflows string) string {
	t.Helper()
	dir := settings(t, defaultSetting)
	if err := os.WriteFile(filepath.Join(dir, "build-workflows.yaml"), []byte(workflows), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// runIn config has the flow run for issue 41 (or 7 for a fix) of loom-e2e, with the config directory dir.
func runConfigured(t *testing.T, flow build.Flow, f *fakeGitHub, dir string, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = dir
	a.Definitions = oneReviewer
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(flow, build.Change{Repository: "loom-e2e", Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// sandboxesOf gives the input sandbox of each run that was started, by step; "-" for a run that was given none.
func sandboxesOf(f *fakeGitHub) map[string]string {
	got := map[string]string{}
	for _, s := range f.starts {
		sandbox, ok := s["sandbox"]
		if !ok {
			sandbox = "-"
		}
		got[s["step"]] = sandbox
	}
	return got
}

// Scenario: A Task about Rust (spec change-build).
func TestATaskAboutRust(t *testing.T) {
	for _, code := range []string{"rust", "`rust`"} {
		f := &fakeGitHub{endsAfter: 1, issueBody: "## What\n\nx\n\n## Code\n\n" + code + "\n\n## Change\n\n`count-words`\n"}
		if _, err := runConfigured(t, build.BuildChange, f, configWith(t, goAndRust)); err != nil {
			t.Fatal(err)
		}
		got := sandboxesOf(f)
		if got["implement"] != "rust" || got["review"] != "-" || len(got) != 2 {
			t.Errorf("with %s: the runs were started in %v, want implement in rust and review in none", code, got)
		}
	}
}

// Scenario: A Task about Rust in loom's own settings (spec change-build). The file as it is in loom.
func TestATaskAboutRustInLoomsOwnSettings(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, issueBody: "## Code\n\nrust\n\n## Change\n\n`count-words`\n"}
	if _, err := runConfigured(t, build.BuildChange, f, filepath.Join("..", "config")); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["implement"] != "rust" {
		t.Errorf("the runs were started in %v, want implement in rust", got)
	}
}

// Scenario: A Task that says no kind (spec change-build).
func TestATaskThatSaysNoKind(t *testing.T) {
	for _, body := range []string{"", "## Change\n\n`count-words`\n"} {
		f := &fakeGitHub{endsAfter: 1, issueBody: body}
		// The file as it is in loom, which is today's workflow only.
		if _, err := runConfigured(t, build.BuildChange, f, filepath.Join("..", "config")); err != nil {
			t.Fatal(err)
		}
		if len(f.starts) == 0 || !equalInputs(f.startsOf("implement"), map[string]string{"step": "implement", "repository": "loom-e2e", "issue": "41"}) {
			t.Errorf("started %v, want implement with the inputs it had before, and no sandbox", f.starts)
		}
	}
}

func equalInputs(got []map[string]string, want map[string]string) bool {
	if len(got) != 1 || len(got[0]) != len(want) {
		return false
	}
	for k, v := range want {
		if got[0][k] != v {
			return false
		}
	}
	return true
}

// Scenario: A fix for a Task about Rust (spec change-build).
func TestAFixForATaskAboutRust(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, issueBody: "## Code\n\nrust\n", pulls: []map[string]any{
		pull("tunnel49/loom-e2e", 8, "tunnel49-loom-finalize[bot]", "main", "implement/41-a-title", "tunnel49/loom-e2e", "c0ff33")}}
	if _, err := runConfigured(t, build.FixPullRequest, f, configWith(t, goAndRust)); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["fix"] != "rust" {
		t.Errorf("the runs were started in %v, want fix in rust", got)
	}
}

// Scenario: A kind that no workflow takes (spec change-build).
func TestAKindThatNoWorkflowTakes(t *testing.T) {
	for name, flow := range map[string]build.Flow{"build": build.BuildChange, "fix": build.FixPullRequest} {
		f := &fakeGitHub{issueBody: "## Code\n\ncobol\n", pulls: []map[string]any{
			pull("tunnel49/loom-e2e", 8, "tunnel49-loom-finalize[bot]", "main", "implement/41-a-title", "tunnel49/loom-e2e", "c0ff33")}}
		_, err := runConfigured(t, flow, f, configWith(t, goAndRust))
		refused(t, name, f, err, "cobol", "go, rust")
	}
}

// Scenario: Two workflows that take the same kind (spec change-build).
func TestTwoWorkflowsThatTakeTheSameKind(t *testing.T) {
	f := &fakeGitHub{issueBody: "## Code\n\ngo\n"}
	_, err := runConfigured(t, build.BuildChange, f, configWith(t, goAndRust+"also-rust:\n  takes: {code: [rust]}\n"))
	refused(t, "build", f, err, "also-rust and rust")

	// The same settings start no step when a workflow is named either.
	f = &fakeGitHub{}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = configWith(t, goAndRust+"also-rust:\n  takes: {code: [rust]}\n")
	a.Definitions = oneReviewer
	a.Register(env)
	env.ExecuteWorkflow(build.BuildChange, buildOf("rust"))
	refused(t, "build naming rust", f, env.GetWorkflowError(), "also-rust and rust")
}

// Scenario: An issue that can't be read (spec change-build).
func TestAnIssueThatCantBeRead(t *testing.T) {
	f := &fakeGitHub{issueRefuse: "Resource not accessible by integration"}
	_, err := runConfigured(t, build.BuildChange, f, configWith(t, goAndRust))
	refused(t, "build", f, err, "Resource not accessible by integration")
}

// A settings file that can't be used stops the build too.
func TestSettingsThatCantBeUsed(t *testing.T) {
	for _, text := range []string{"go:\n  takes: {code: [Go]}\n", "Go:\n  takes: {code: [go]}\n", "go:\n  takes: {code: [go]}\n  sandbox: ../x\n", "go:\n  takes: {code: [go]}\n  other: 1\n"} {
		f := &fakeGitHub{}
		_, err := runConfigured(t, build.BuildChange, f, configWith(t, text))
		refused(t, "build", f, err, "build-workflows.yaml")
	}
}

// A settings file that isn't there stops the build too.
func TestSettingsThatAreNotThere(t *testing.T) {
	dir := configWith(t, goAndRust)
	if err := os.Remove(filepath.Join(dir, "build-workflows.yaml")); err != nil {
		t.Fatal(err)
	}
	f := &fakeGitHub{}
	_, err := runConfigured(t, build.BuildChange, f, dir)
	refused(t, "build", f, err, "build-workflows.yaml")
}

// A heading ## Code with nothing under it but the next heading counts as go.
func TestAHeadingCodeWithNothingUnderIt(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, issueBody: "## Code\n\n## Change\n\n`count-words`\n"}
	if _, err := runConfigured(t, build.BuildChange, f, configWith(t, goAndRust)); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["implement"] != "-" {
		t.Errorf("the runs were started in %v, want implement in none, as for go", got)
	}
}

// A build that is cancelled while GitHub keeps refusing the issue ends as cancelled, and starts no step.
func TestABuildCancelledWhileGitHubRefusesTheIssue(t *testing.T) {
	f := &fakeGitHub{issueRefuse: "Bad Gateway"}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		env.RegisterDelayedCallback(env.CancelWorkflow, 20*time.Second)
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	if len(f.starts) != 0 {
		t.Errorf("started %v, want nothing", f.starts)
	}
}

// A line under ## Code that names no kind, such as a bare fence, stops the build instead of counting as go.
func TestAFencedKindUnderCode(t *testing.T) {
	f := &fakeGitHub{issueBody: "## Code\n\n```\nrust\n```\n\n## Change\n\n`count-words`\n"}
	_, err := runConfigured(t, build.BuildChange, f, configWith(t, goAndRust))
	refused(t, "build", f, err, "## Code")
}
