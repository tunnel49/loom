package build_test

import (
	"cmp"
	"context"
	"maps"
	"net/http/httptest"
	"reflect"
	"testing"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// runReview has the flow review run a commit for issue 41 of a repository in Temporal's test environment.
func runReview(t *testing.T, repository, commit string, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Definitions = cmp.Or(f.definitions, oneReviewer)
	a.Grafana = f.grafana.settings()
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.ReviewCommit, build.Change{Repository: repository, Issue: 41, Commit: commit})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

func reviewStarted(commit string) map[string]string {
	return map[string]string{"step": "review", "repository": "loom-e2e", "issue": "41", "commit": commit}
}

// Scenario: A commit with known faults (spec commit-review). The flow is started by its name, with the commit in
// COMMIT, as the form does.
func TestACommitWithKnownFaults(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{counts: `{"commit":"c0ff33","block":2,"soon":1,"note":5}`}}
	temporal, github := servers(t, f)
	code, out := jobAt(t.Context(), build.Flows, "review", "c0ff33", temporal, github, "41")
	ends(t, code, 0, out, "::notice::", "The review by review found 2 block and 1 soon: "+runURL(101))
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], reviewStarted("c0ff33")) {
		t.Errorf("started %v, want one %v", f.starts, reviewStarted("c0ff33"))
	}
	got, err := runReview(t, "loom-e2e", "c0ff33", &fakeGitHub{review: &fakeReview{counts: `{"block":2,"soon":1}`}})
	want := build.Built{Run: runURL(101), Reviews: []build.Review{{Name: "review", Run: runURL(101), Findings: build.Count{Block: 2, Soon: 1}}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

// Scenario: The same commit again (spec commit-review).
func TestTheSameCommitAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	for range 2 {
		code, out := jobAt(t.Context(), build.Flows, "review", "c0ff33", temporal, github, "41")
		ends(t, code, 0, out, "::notice::")
	}
	if len(f.starts) != 2 || !maps.Equal(f.starts[1], reviewStarted("c0ff33")) {
		t.Errorf("started %v, want two reviews of the commit", f.starts)
	}
}

// Scenario: The review fails (spec commit-review).
func TestTheCommitReviewFails(t *testing.T) {
	_, err := runReview(t, "loom-e2e", "c0ff33", &fakeGitHub{review: &fakeReview{conclusion: "failure"}})
	failsWith(t, err, "ended as failure", runURL(101))
}

// Scenario: The review takes too long (spec commit-review).
func TestTheCommitReviewTakesTooLong(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}}
	_, err := runReview(t, "loom-e2e", "c0ff33", f)
	failsWith(t, err, "took longer than 30m")
	stopped(t, f)
}

// Scenario: What it found can't be read (spec commit-review).
func TestWhatTheCommitReviewFoundCantBeRead(t *testing.T) {
	_, err := runReview(t, "loom-e2e", "c0ff33", &fakeGitHub{review: &fakeReview{counts: "not json"}})
	failsWith(t, err, "what the review found can't be read", runURL(101))
}

// Scenario: No commit (spec commit-review).
func TestNoCommit(t *testing.T) {
	f := &fakeGitHub{}
	_, err := runReview(t, "loom-e2e", "", f)
	failsWith(t, err, "needs a commit")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want nothing", f.starts)
	}
}

// The flow review takes a commit of loom.
func TestTheCommitReviewTakesLoom(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{counts: `{"block":1,"soon":2}`}}
	got, err := runReview(t, "loom", "c0ff33", f)
	if err != nil || len(got.Reviews) != 1 || got.Reviews[0].Run != runURL(101) || got.Reviews[0].Findings != (build.Count{Block: 1, Soon: 2}) || len(f.starts) != 1 {
		t.Errorf("got %+v, %v after %v; want one review of the commit", got, err, f.starts)
	}
}

// Scenario: A repository whose changes aren't reviewed (spec commit-review).
func TestARepositoryWhoseChangesArentReviewed(t *testing.T) {
	f := &fakeGitHub{}
	_, err := runReview(t, "tackler", "c0ff33", f)
	failsWith(t, err, "tackler's changes aren't reviewed")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want nothing", f.starts)
	}
}

// loseReview runs a job of the flow review that is lost while its review runs.
func loseReview(t *testing.T, f *fakeGitHub, temporal, github, commit string) {
	t.Helper()
	ctx, lost := context.WithCancel(t.Context())
	f.endsAfter, f.onRead = 1, lost
	jobAt(ctx, build.Flows, "review", commit, temporal, github, "41")
	if len(f.starts) != 1 {
		t.Fatalf("started %v, want one review", f.starts)
	}
}

// Scenario: The flow's job is run again (spec commit-review).
func TestTheCommitReviewsJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	loseReview(t, f, temporal, github, "c0ff33")
	code, out := jobAt(t.Context(), build.Flows, "review", "c0ff33", temporal, github, "41")
	ends(t, code, 0, out, "The review by review found 0 block and 0 soon: "+runURL(101))
	if len(f.starts) != 1 {
		t.Errorf("started %v, want no second review", f.starts)
	}
}

// Scenario: The next job is for another commit (spec commit-review).
func TestTheNextJobIsForAnotherCommit(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	loseReview(t, f, temporal, github, "c0ff33")
	code, out := jobAt(t.Context(), build.Flows, "review", "beef", temporal, github, "41")
	ends(t, code, 0, out, "Finished review loom-e2e#41 c0ff33 first", runURL(101), runURL(102))
	if len(f.starts) != 2 || !maps.Equal(f.starts[1], reviewStarted("beef")) {
		t.Errorf("started %v, want the review of c0ff33 and then of beef", f.starts)
	}
}

// Scenario: The flow is cancelled (spec commit-review).
func TestTheCommitReviewIsCancelled(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}}
	_, err := runReview(t, "loom-e2e", "c0ff33", f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("review", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.starts) != 1 {
		t.Errorf("got %v after %v, want cancelled during the review", err, f.starts)
	}
	stopped(t, f)
}
