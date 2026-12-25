package build_test

import (
	"context"
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// runPropose has the flow propose run for issue 7 of loom-e2e in Temporal's test environment.
func runPropose(t *testing.T, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	return runProposeOf(t, build.Change{Repository: "loom-e2e", Issue: 7}, f, prepare...)
}

// runProposeOf has the flow propose run for the Task c.
func runProposeOf(t *testing.T, c build.Change, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Grafana = f.grafana.settings()
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.ProposeChange, c)
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

var proposeStarted = map[string]string{"step": "propose", "repository": "loom-e2e", "issue": "7"}

// Scenario: A Task gets its change (spec change-writing).
func TestATaskGetsItsChange(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2}
	got, err := runPropose(t, f)
	want := build.Built{Run: runURL(101), PullRequest: pullRequest}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], proposeStarted) {
		t.Errorf("started %v, want once %v", f.starts, proposeStarted)
	}
}

// Scenario: A Task gets its change (spec change-writing), when the form starts it by the name propose.
func TestAProposalIsStartedByItsName(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 0, out, "::notice::Built: "+pullRequest, runURL(101))
	if len(f.starts) != 1 || f.starts[0]["step"] != "propose" || f.starts[0]["issue"] != "7" {
		t.Errorf("started %v, want once %v", f.starts, proposeStarted)
	}
}

// Scenario: The pull request can't be read (spec change-writing).
func TestTheProposalsPullRequestCantBeRead(t *testing.T) {
	f := &fakeGitHub{noArtifact: true}
	got, err := runPropose(t, f)
	if err != nil || got.Run != runURL(101) || got.PullRequest != "" || !strings.Contains(got.NoReview, "run 101 has no artifact pull-request") {
		t.Errorf("got %+v, %v; want a link to the run and a warning that says why", got, err)
	}
	temporal, github := servers(t, &fakeGitHub{noArtifact: true})
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 0, out, "::notice::Built: "+runURL(101), "::warning::", "no artifact pull-request")
}

// Scenario: The agent writes nothing (spec change-writing).
func TestTheAgentWritesNothing(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure"}
	_, err := runPropose(t, f)
	failsWith(t, err, "no change was written", runURL(101), "`act`")
	if len(f.starts) != 1 {
		t.Errorf("started %v, want no second run", f.starts)
	}
	temporal, github := servers(t, &fakeGitHub{conclusion: "failure"})
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 1, out, "::error::no change was written", runURL(101), "`act`")
}

// Scenario: The flow's job is run again (spec change-writing).
func TestTheProposalsJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lost := func() {
		ctx, cancel := contextWith(t)
		f.endsAfter, f.onRead = 1, cancel
		jobOf(ctx, build.Flows, "propose", temporal, github, "7")
	}
	lost()
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 0, out, runURL(101), pullRequest)
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], proposeStarted) {
		t.Errorf("started %v, want once %v", f.starts, proposeStarted)
	}
}

// Scenario: The flow is cancelled (spec change-writing).
func TestTheProposalIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := runPropose(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("propose", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.starts) != 1 {
		t.Errorf("got %v after %v, want cancelled", err, f.starts)
	}
	stopped(t, f)
}

// Scenario: The flow keeps to a build's rules for its step (spec change-writing): it stops a step that takes over 2 hours.
func TestTheProposalTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := runPropose(t, f)
	failsWith(t, err, "no change was written", "took longer than 2h")
	stopped(t, f)
}

func contextWith(t *testing.T) (context.Context, context.CancelFunc) {
	return context.WithCancel(t.Context())
}
