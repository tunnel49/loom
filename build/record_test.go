package build_test

import (
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// runRecord has the flow record run for issue 9 of loom-e2e in Temporal's test environment.
func runRecord(t *testing.T, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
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
	env.ExecuteWorkflow(build.RecordDecision, build.Change{Repository: "loom-e2e", Issue: 9})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

var recordStarted = map[string]string{"step": "record", "repository": "loom-e2e", "issue": "9"}

// Scenario: A decision gets its record (spec decision-recording).
func TestADecisionGetsItsRecord(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2}
	got, err := runRecord(t, f)
	want := build.Built{Run: runURL(101), PullRequest: pullRequest}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], recordStarted) {
		t.Errorf("started %v, want once %v", f.starts, recordStarted)
	}
}

// Scenario: A decision gets its record (spec decision-recording), when the form starts it by the name record.
func TestARecordIsStartedByItsName(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), build.Flows, "record", temporal, github, "9")
	ends(t, code, 0, out, "::notice::Built: "+pullRequest, runURL(101))
	if len(f.starts) != 1 || f.starts[0]["step"] != "record" || f.starts[0]["issue"] != "9" {
		t.Errorf("started %v, want once %v", f.starts, recordStarted)
	}
}

// Scenario: The pull request can't be read (spec decision-recording).
func TestTheRecordsPullRequestCantBeRead(t *testing.T) {
	f := &fakeGitHub{noArtifact: true}
	got, err := runRecord(t, f)
	if err != nil || got.Run != runURL(101) || got.PullRequest != "" || !strings.Contains(got.NoReview, "run 101 has no artifact pull-request") {
		t.Errorf("got %+v, %v; want a link to the run and a warning that says why", got, err)
	}
	temporal, github := servers(t, &fakeGitHub{noArtifact: true})
	code, out := jobOf(t.Context(), build.Flows, "record", temporal, github, "9")
	ends(t, code, 0, out, "::notice::Built: "+runURL(101), "::warning::", "no artifact pull-request")
}

// Scenario: The agent writes nothing (spec decision-recording).
func TestTheAgentWritesNoRecord(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure"}
	_, err := runRecord(t, f)
	failsWith(t, err, "no record was written", runURL(101), "`act`")
	if len(f.starts) != 1 {
		t.Errorf("started %v, want no second run", f.starts)
	}
	temporal, github := servers(t, &fakeGitHub{conclusion: "failure"})
	code, out := jobOf(t.Context(), build.Flows, "record", temporal, github, "9")
	ends(t, code, 1, out, "::error::no record was written", runURL(101), "`act`")
}

// Scenario: The flow's job is run again (spec decision-recording).
func TestTheRecordFlowsJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lost := func() {
		ctx, cancel := contextWith(t)
		f.endsAfter, f.onRead = 1, cancel
		jobOf(ctx, build.Flows, "record", temporal, github, "9")
	}
	lost()
	code, out := jobOf(t.Context(), build.Flows, "record", temporal, github, "9")
	ends(t, code, 0, out, runURL(101), pullRequest)
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], recordStarted) {
		t.Errorf("started %v, want once %v", f.starts, recordStarted)
	}
}

// Scenario: The flow is cancelled (spec decision-recording).
func TestTheRecordFlowIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := runRecord(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("record", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.starts) != 1 {
		t.Errorf("got %v after %v, want cancelled", err, f.starts)
	}
	stopped(t, f)
}

// Scenario: The flow keeps to a build's rules for its step (spec decision-recording): it stops a step that takes over 2 hours.
func TestTheRecordTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := runRecord(t, f)
	failsWith(t, err, "no record was written", "took longer than 2h")
	stopped(t, f)
}
