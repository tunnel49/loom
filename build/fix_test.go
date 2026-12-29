package build_test

import (
	"cmp"
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// pull is an open pull request as GitHub lists it. It is in the repository in, and its head is in repo.
func pull(in string, number int, login, base, head, repo, sha string) map[string]any {
	return map[string]any{"number": number, "user": map[string]any{"login": login},
		"base": map[string]any{"ref": base, "repo": map[string]any{"full_name": in}},
		"head": map[string]any{"ref": head, "sha": sha, "repo": map[string]any{"full_name": repo}}}
}

// factoryPull is the factory's pull request for issue 7 of loom-e2e, ending in sha.
func factoryPull(number int, sha string) map[string]any {
	return pull("tunnel49/loom-e2e", number, "tunnel49-loom-finalize[bot]", "main", "implement/7-a-title", "tunnel49/loom-e2e", sha)
}

var fixPull = "https://github.com/tunnel49/loom-e2e/pull/8"

var fixStarted = map[string]string{"step": "fix", "repository": "loom-e2e", "issue": "7", "commit": "c0ff33"}

// runFix has the flow fix run for issue 7 of loom-e2e in Temporal's test environment.
func runFix(t *testing.T, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	return runFixIn(t, "loom-e2e", f, prepare...)
}

// runFixIn is runFix for a repository.
func runFixIn(t *testing.T, repository string, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	f.inFlow = true
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Definitions = cmp.Or(f.definitions, oneReviewer)
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.FixPullRequest, build.Change{Repository: repository, Issue: 7})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// Scenario: A pull request is fixed (spec pull-request-fix).
func TestAPullRequestIsFixed(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2, pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	got, err := runFix(t, f)
	if err != nil || got.Run != runURL(101) || got.PullRequest != fixPull {
		t.Errorf("got %+v, %v; want links to %s and run 101", got, err, fixPull)
	}
	if fixes := f.startsOf("fix"); len(fixes) != 1 || !maps.Equal(fixes[0], fixStarted) {
		t.Errorf("started %v, want the fix once, %v", f.starts, fixStarted)
	}
}

// Scenario: A pull request is fixed (spec pull-request-fix), when the form starts it by the name fix.
func TestAFixIsStartedByItsName(t *testing.T) {
	f := &fakeGitHub{pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), build.Flows, "fix", temporal, github, "7")
	ends(t, code, 0, out, "::notice::Built: "+fixPull, runURL(101))
	if fixes := f.startsOf("fix"); len(fixes) != 1 || !maps.Equal(fixes[0], fixStarted) {
		t.Errorf("started %v, want the fix once, %v", f.starts, fixStarted)
	}
}

// Scenario: Other pull requests are open (spec pull-request-fix), for each of the four.
func TestOtherPullRequestsAreOpen(t *testing.T) {
	others := map[string]map[string]any{
		"a person's": pull("tunnel49/loom-e2e", 20, "someone", "main", "implement/7-a-title", "tunnel49/loom-e2e", "aaa"),
		"issue 70":   pull("tunnel49/loom-e2e", 21, "tunnel49-loom-finalize[bot]", "main", "implement/70-a-title", "tunnel49/loom-e2e", "bbb"),
		"propose":    pull("tunnel49/loom-e2e", 22, "tunnel49-loom-finalize[bot]", "main", "propose/7-a-title", "tunnel49/loom-e2e", "ccc"),
		"a fork":     pull("tunnel49/loom-e2e", 23, "tunnel49-loom-finalize[bot]", "main", "implement/7-a-title", "someone/loom-e2e", "ddd"),
		"not main":   pull("tunnel49/loom-e2e", 24, "tunnel49-loom-finalize[bot]", "develop", "implement/7-a-title", "tunnel49/loom-e2e", "eee"),
	}
	for name, other := range others {
		t.Run(name, func(t *testing.T) {
			// Alone, it is no pull request of the factory's for the issue.
			f := &fakeGitHub{pulls: []map[string]any{other}}
			_, err := runFix(t, f)
			failsWith(t, err, "has no open pull request of the factory's")
			if len(f.starts) != 0 {
				t.Errorf("started %v, want none", f.starts)
			}
			// Beside the factory's own, it isn't touched, and doesn't make two.
			f = &fakeGitHub{pulls: []map[string]any{other, factoryPull(8, "c0ff33")}}
			got, err := runFix(t, f)
			if err != nil || got.PullRequest != fixPull || len(f.startsOf("fix")) != 1 || !maps.Equal(f.startsOf("fix")[0], fixStarted) {
				t.Errorf("got %+v, %v after %v, want only pull request 8", got, err, f.starts)
			}
		})
	}
}

// Scenario: Nothing to fix (spec pull-request-fix).
func TestNothingToFix(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure", failedJob: "prepare", jobMessage: "nothing on the pull request says what to fix",
		pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err := runFix(t, f)
	failsWith(t, err, "nothing on the pull request says what to fix", "prepare", runURL(101), fixPull)
	if len(f.starts) != 1 {
		t.Errorf("started %v, want once", f.starts)
	}
}

// Scenario: No open pull request (spec pull-request-fix).
func TestNoOpenPullRequest(t *testing.T) {
	f := &fakeGitHub{} // none is open: one that is merged or closed isn't listed
	_, err := runFix(t, f)
	failsWith(t, err, "loom-e2e#7 has no open pull request of the factory's")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want none", f.starts)
	}
}

// Scenario: Two open pull requests (spec pull-request-fix).
func TestTwoOpenPullRequests(t *testing.T) {
	f := &fakeGitHub{pulls: []map[string]any{factoryPull(9, "aaa"), factoryPull(8, "bbb")}}
	_, err := runFix(t, f)
	failsWith(t, err, "https://github.com/tunnel49/loom-e2e/pull/8", "https://github.com/tunnel49/loom-e2e/pull/9", "one has to be closed first")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want none", f.starts)
	}
}

// Scenario: GitHub refuses the list (spec pull-request-fix).
func TestGitHubRefusesTheList(t *testing.T) {
	f := &fakeGitHub{pullsRefuse: "Resource not accessible by integration"}
	_, err := runFix(t, f)
	failsWith(t, err, "Resource not accessible by integration")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want none", f.starts)
	}
}

// Scenario: The flow's job is run again (spec pull-request-fix).
func TestTheFixJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	temporal, github := servers(t, f)
	ctx, cancel := contextWith(t)
	f.endsAfter, f.onRead = 1, cancel
	jobOf(ctx, build.Flows, "fix", temporal, github, "7")
	f.onRead = nil
	code, out := jobOf(t.Context(), build.Flows, "fix", temporal, github, "7")
	ends(t, code, 0, out, runURL(101), fixPull)
	if fixes := f.startsOf("fix"); len(fixes) != 1 || !maps.Equal(fixes[0], fixStarted) {
		t.Errorf("started %v, want the fix once, %v", f.starts, fixStarted)
	}
}

// Scenario: The flow is cancelled (spec pull-request-fix).
func TestTheFixIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err := runFix(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("fix", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.starts) != 1 {
		t.Errorf("got %v after %v, want cancelled", err, f.starts)
	}
	stopped(t, f)
}

// Scenario: The flow keeps to a build's rules for its step (spec pull-request-fix): it stops a step over 2 hours.
func TestTheFixTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err := runFix(t, f)
	if !strings.Contains(build.Reason(err), "took longer than 2h") {
		t.Errorf("got %v", err)
	}
	stopped(t, f)
}

// reviewOf is what a review of the fix's pushed commit started with.
func reviewOf(commit string) map[string]string {
	return map[string]string{"step": "review", "repository": "loom-e2e", "issue": "7", "commit": commit}
}

// Scenario: A fix is reviewed (spec pull-request-fix): the pushed commit, and not the one the fix began with.
func TestAFixIsReviewed(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), pulls: []map[string]any{factoryPull(8, "c0ff33")},
		review:  &fakeReview{counts: `{"block":1,"soon":0}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":3}`}}}
	got, err := runFix(t, f)
	want := build.Built{Run: runURL(101), PullRequest: fixPull, Reviews: []build.Review{
		{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1}},
		{Name: "review-two", Run: runURL(103), Findings: build.Count{Soon: 3}},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	second := reviewOf("beef42")
	second["step"] = "review-two"
	if len(f.starts) != 3 || !maps.Equal(f.starts[0], fixStarted) || len(f.startsOf("review")) != 1 ||
		!maps.Equal(f.startsOf("review")[0], reviewOf("beef42")) || len(f.startsOf("review-two")) != 1 ||
		!maps.Equal(f.startsOf("review-two")[0], second) || !f.together {
		t.Errorf("started %v (together: %v), want the fix and then both reviews of beef42, together", f.starts, f.together)
	}
}

// Scenario: A fix is reviewed (spec pull-request-fix): the run page.
func TestTheRunPageOfAReviewedFix(t *testing.T) {
	f := &fakeGitHub{pulls: []map[string]any{factoryPull(8, "c0ff33")}, review: &fakeReview{counts: `{"block":1,"soon":2}`}}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), build.Flows, "fix", temporal, github, "7")
	ends(t, code, 0, out, "::notice::Built: "+fixPull, runURL(101),
		"::notice::The review by review found 1 block and 2 soon: "+runURL(102))
}

// Scenario: A review of the fix fails (spec pull-request-fix).
func TestAReviewOfTheFixFails(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), pulls: []map[string]any{factoryPull(8, "c0ff33")},
		review:  &fakeReview{conclusion: "failure"},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	got, err := runFix(t, f)
	if err != nil || got.PullRequest != fixPull || len(got.Reviews) != 2 {
		t.Fatalf("got %+v, %v; want a flow that succeeds with two reviews", got, err)
	}
	if r := got.Reviews[0]; r.Name != "review" || r.Run != "" || !strings.Contains(r.Missing, "ended as failure") {
		t.Errorf("the first is %+v, want one with a reason", r)
	}
	if r := got.Reviews[1]; r.Name != "review-two" || r.Missing != "" || r.Findings.Soon != 4 {
		t.Errorf("the second is %+v, want its result", r)
	}
	if len(f.startsOf("review-two")) != 1 {
		t.Errorf("started %v, want the second all the same", f.starts)
	}
	temporal, github := servers(t, &fakeGitHub{pulls: f.pulls, review: &fakeReview{conclusion: "failure"}})
	code, out := jobOf(t.Context(), build.Flows, "fix", temporal, github, "7")
	ends(t, code, 0, out, "::warning::The review by review has no result: the step ended as failure")
}

// Scenario: The pushed commit can't be read (spec pull-request-fix).
func TestThePushedCommitCantBeRead(t *testing.T) {
	f := &fakeGitHub{noArtifact: true, pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	got, err := runFix(t, f)
	if err != nil || got.Run != runURL(101) || got.PullRequest != fixPull || len(got.Reviews) != 0 ||
		!strings.Contains(got.NoReview, "run 101 has no artifact pull-request") {
		t.Errorf("got %+v, %v; want a flow that says why there is no review", got, err)
	}
	if len(f.starts) != 1 {
		t.Errorf("started %v, want no review", f.starts)
	}
}

// Scenario: Nothing was fixed (spec pull-request-fix).
func TestNothingWasFixed(t *testing.T) {
	f := &fakeGitHub{conclusion: "failure", failedJob: "act", pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err := runFix(t, f)
	failsWith(t, err, "nothing was fixed", runURL(101))
	if len(f.starts) != 1 || len(f.startsOf("review")) != 0 {
		t.Errorf("started %v, want only the fix", f.starts)
	}
}

// Scenario: A fix in another repository (spec pull-request-fix).
func TestAFixInAnotherRepository(t *testing.T) {
	for _, repository := range []string{"tackler", "temple"} {
		t.Run(repository, func(t *testing.T) {
			full := "tunnel49/" + repository
			f := &fakeGitHub{pulls: []map[string]any{
				pull(full, 8, "tunnel49-loom-finalize[bot]", "main", "implement/7-a-title", full, "c0ff33")}}
			got, err := runFixIn(t, repository, f)
			want := build.Built{Run: runURL(101), PullRequest: "https://github.com/" + full + "/pull/8"}
			if err != nil || !reflect.DeepEqual(got, want) || len(f.starts) != 1 {
				t.Errorf("got %+v, %v after %v; want %+v and no review", got, err, f.starts, want)
			}
		})
	}
}

// Scenario: The flow is cancelled during a review (spec pull-request-fix).
func TestTheFixIsCancelledDuringAReview(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}, pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err := runFix(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("review", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.startsOf("review")) != 1 {
		t.Errorf("got %v after %v, want cancelled during the review", err, f.starts)
	}
	stopped(t, f)
}

// Scenario: The job is lost during a review (spec pull-request-fix).
func TestTheJobIsLostDuringAReviewOfTheFix(t *testing.T) {
	f := &fakeGitHub{pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	temporal, github := servers(t, f)
	ctx, lost := contextWith(t)
	f.endsAfter = 5
	f.duringReads("review", 1, lost)
	jobOf(ctx, build.Flows, "fix", temporal, github, "7")
	if len(f.startsOf("review")) != 1 {
		t.Fatalf("started %v, want the fix and one review", f.starts)
	}
	f.onRead = nil
	code, out := jobOf(t.Context(), build.Flows, "fix", temporal, github, "7")
	ends(t, code, 0, out, fixPull, "The review by review found 0 block and 0 soon: "+runURL(102))
	if len(f.starts) != 2 || len(f.startsOf("fix")) != 1 || len(f.startsOf("review")) != 1 {
		t.Errorf("started %v, want neither started a second time", f.starts)
	}
}
