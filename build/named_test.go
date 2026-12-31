package build_test

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// runNamed has the flow run for the Change c, with the settings in dir, and gives what the flow gave.
func runNamed(t *testing.T, flow build.Flow, f *fakeGitHub, c build.Change, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = configWith(t, goAndRust)
	a.Definitions = oneReviewer
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(flow, c)
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

func buildOf(workflow string) build.Change {
	return build.Change{Repository: "loom-e2e", Issue: 41, Workflow: workflow}
}

// Scenario: Rust is named for a Task that says no kind (spec change-build).
func TestRustIsNamedForATaskThatSaysNoKind(t *testing.T) {
	body := "## What\n\nx\n\n## Change\n\n`count-words`\n"
	f := &fakeGitHub{endsAfter: 1, issueBody: body}
	if _, err := runNamed(t, build.BuildChange, f, buildOf("rust")); err != nil {
		t.Fatal(err)
	}
	got := sandboxesOf(f)
	if got["implement"] != "rust" || got["review"] != "-" || len(got) != 2 {
		t.Errorf("the runs were started in %v, want implement in rust and review in none", got)
	}
	if f.issueBody != body {
		t.Errorf("the issue was changed: %q", f.issueBody)
	}
}

// Scenario: Go is named for a Task that says another kind (spec change-build).
func TestGoIsNamedForATaskThatSaysAnotherKind(t *testing.T) {
	for _, code := range []string{"rust", "cobol"} {
		f := &fakeGitHub{endsAfter: 1, issueBody: "## Code\n\n" + code + "\n"}
		if _, err := runNamed(t, build.BuildChange, f, buildOf("go")); err != nil {
			t.Fatal(err)
		}
		if got := sandboxesOf(f); got["implement"] != "-" {
			t.Errorf("with %s: the runs were started in %v, want implement in none", code, got)
		}
	}
}

// Scenario: The issue is edited after the start (spec change-build). The issue is read only when no workflow is named.
func TestTheIssueIsEditedAfterTheStart(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, issueBody: "## Code\n\ngo\n"}
	if _, err := runNamed(t, build.BuildChange, f, buildOf("rust")); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["implement"] != "rust" {
		t.Errorf("the runs were started in %v, want implement in rust", got)
	}
}

// Scenario: The flow task builds with a named workflow (spec change-build).
func TestTheFlowTaskBuildsWithANamedWorkflow(t *testing.T) {
	f := newTask()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Definitions = oneReviewer
	a.Register(env)
	env.ExecuteWorkflow(build.WorkOnTask, build.Change{Repository: "loom-e2e", Issue: 7, Workflow: "rust"})
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f.fakeGitHub); got["implement"] != "rust" {
		t.Errorf("the runs were started in %v, want implement in rust", got)
	}
}

func runTaskNamed(t *testing.T, f *fakeTask, name string) error {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Definitions = oneReviewer
	a.Register(env)
	env.ExecuteWorkflow(build.WorkOnTask, build.Change{Repository: "loom-e2e", Issue: 7, Workflow: name})
	return env.GetWorkflowError()
}

// Scenario: The flow task finds that the design is due (spec change-build).
func TestTheFlowTaskFindsThatTheDesignIsDue(t *testing.T) {
	f := newTask()
	f.changes = nil
	if err := runTaskNamed(t, f, "rust"); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f.fakeGitHub); got["propose"] != "-" || len(f.started()) != 1 {
		t.Errorf("the runs were started in %v, want propose in none", got)
	}
}

// Scenario: A workflow that loom doesn't have (spec change-build).
func TestAWorkflowThatLoomDoesntHave(t *testing.T) {
	check := func(err error, f *fakeGitHub) {
		t.Helper()
		if err == nil {
			t.Fatal("the flow succeeded")
		}
		for _, want := range []string{"cobol", "go", "rust"} {
			if !strings.Contains(err.Error(), want) && !strings.Contains(build.Reason(err), want) {
				t.Errorf("the flow says %q, want %q", build.Reason(err), want)
			}
		}
		if len(f.starts) != 0 {
			t.Errorf("started %v, want no step", f.starts)
		}
	}
	f := &fakeGitHub{endsAfter: 1}
	_, err := runNamed(t, build.BuildChange, f, buildOf("cobol"))
	check(err, f)
	for _, designDue := range []bool{true, false} {
		g := newTask()
		if designDue {
			g.changes = nil
		}
		check(runTaskNamed(t, g, "cobol"), g.fakeGitHub)
	}
}

// Scenario: The next build of the same Task (spec change-build).
func TestTheNextBuildOfTheSameTask(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1}
	temporal, github := servers(t, f)
	code, out := jobNamed(t.Context(), "", "rust", temporal, github, "41")
	ends(t, code, 0, out)
	if got := f.startsOf("implement"); len(got) != 1 || got[0]["sandbox"] != "rust" {
		t.Fatalf("started %v, want implement in rust", f.starts)
	}
	code, out = jobNamed(t.Context(), "", "", temporal, github, "41")
	ends(t, code, 0, out)
	if got := f.startsOf("implement"); len(got) != 2 || got[1]["sandbox"] != "" {
		t.Errorf("started %v, want the second implement in no sandbox", f.starts)
	}
}

// Scenario: A fix with a named workflow (spec change-build).
func TestAFixWithANamedWorkflow(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, pulls: []map[string]any{
		pull("tunnel49/loom-e2e", 8, "tunnel49-loom-finalize[bot]", "main", "implement/41-a-title", "tunnel49/loom-e2e", "c0ff33")}}
	c := build.Change{Repository: "loom-e2e", Issue: 41, Workflow: "rust"}
	if _, err := runNamed(t, build.FixPullRequest, f, c); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["fix"] != "-" {
		t.Errorf("the runs were started in %v, want fix in none", got)
	}
}

// jobNamed is jobOf with the workflow that the form names.
func jobNamed(ctx context.Context, flow, workflow, temporal, github, issue string) (int, string) {
	env := map[string]string{"DEFINITIONS": oneReviewer,
		"TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"FLOW": flow, "REPOSITORY": "loom-e2e", "ISSUE": issue, "WORKFLOW": workflow,
	}
	var out bytes.Buffer
	code := build.Main(ctx, build.Flows, func(name string) string { return env[name] }, &out)
	return code, out.String()
}

// loseNamed runs a job with the workflow that is lost while its build's step runs.
func loseNamed(t *testing.T, f *fakeGitHub, temporal, github, workflow string) {
	t.Helper()
	ctx, lost := context.WithCancel(t.Context())
	f.endsAfter, f.onRead = 1, lost
	jobNamed(ctx, "", workflow, temporal, github, "41")
	if got := f.startsOf("implement"); len(got) != 1 || got[0]["sandbox"] != "rust" {
		t.Fatalf("started %v, want one implement in rust", f.starts)
	}
}

// leaveNamed starts the build with the workflow, through Temporal's client and with no worker, so that it is left before its step is started.
func leaveNamed(t *testing.T, temporalAddress, workflow string) {
	t.Helper()
	c, err := client.Dial(client.Options{HostPort: temporalAddress, Namespace: "default"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	change := build.Change{Repository: "loom-e2e", Issue: 41, Workflow: workflow}
	_, err = c.ExecuteWorkflow(t.Context(), client.StartWorkflowOptions{
		ID: change.String(), TaskQueue: "loom-e2e",
		Memo: map[string]any{"issue": change.Issue, "flow": "build", "commit": change.Commit, "workflow": change.Workflow},
	}, "BuildChange", change)
	if err != nil {
		t.Fatal(err)
	}
}

// Scenario: The next job names another workflow (spec change-build).
func TestTheNextJobNamesAnotherWorkflow(t *testing.T) {
	t.Parallel()
	for _, next := range []string{"go", ""} {
		t.Run("next "+next, func(t *testing.T) {
			f := &fakeGitHub{}
			temporal, github := servers(t, f)
			leaveNamed(t, temporal, "rust")
			code, out := jobNamed(t.Context(), "", next, temporal, github, "41")
			ends(t, code, 0, out, "Finished loom-e2e#41 first", runURL(101), "The step's run: "+runURL(103))
			got := f.startsOf("implement")
			if len(got) != 2 || got[0]["sandbox"] != "rust" || got[1]["sandbox"] != "" {
				t.Errorf("with %q: started %v, want implement in rust, then in none", next, f.starts)
			}
		})
	}
}

// Scenario: The job with a named workflow is run again (spec change-build).
func TestTheJobWithANamedWorkflowIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	loseNamed(t, f, temporal, github, "rust")
	code, out := jobNamed(t.Context(), "", "rust", temporal, github, "41")
	ends(t, code, 0, out, runURL(101))
	if got := f.startsOf("implement"); len(got) != 1 {
		t.Errorf("started %v, want no second run", f.starts)
	}
}
