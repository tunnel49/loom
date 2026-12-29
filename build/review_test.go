package build_test

import (
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/sdk/v1"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

const pullRequest = "https://github.com/tunnel49/loom-e2e/pull/8"

// Scenario: A review with findings (spec change-build).
func TestAReviewWithFindings(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2, review: &fakeReview{counts: `{"commit":"c0ff33","block":1,"soon":2,"note":3}`}}
	got, err := run(t, f)
	want := build.Built{Run: runURL(101), PullRequest: pullRequest,
		Reviews: []build.Review{{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1, Soon: 2}}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	started := map[string]string{"step": "review", "repository": "loom-e2e", "issue": "41", "commit": "c0ff33"}
	if reviews := f.startsOf("review"); len(reviews) != 1 || !maps.Equal(reviews[0], started) || f.together {
		t.Errorf("started %v, want one review, %v, after the step", f.starts, started)
	}
}

// wantNoReview checks that the build succeeded with its pull request, and says why there is no review.
func wantNoReview(t *testing.T, f *fakeGitHub, why ...string) {
	t.Helper()
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest || len(got.Reviews) != 1 || got.Reviews[0].Run != "" {
		t.Errorf("got %+v, %v; want a build without a review", got, err)
	}
	for _, w := range why {
		if len(got.Reviews) == 1 && !strings.Contains(got.Reviews[0].Missing, w) {
			t.Errorf("it says %q, want %q", got.Reviews[0].Missing, w)
		}
	}
}

// Scenario: The review fails (spec change-build).
func TestTheReviewFails(t *testing.T) {
	wantNoReview(t, &fakeGitHub{review: &fakeReview{conclusion: "failure"}}, "ended as failure", runURL(102),
		"its job finalize failed: the patch changes nothing")
	wantNoReview(t, &fakeGitHub{review: &fakeReview{refuse: "Unexpected inputs provided"}}, "Unexpected inputs provided")
}

// Scenario: The review takes too long (spec change-build).
func TestTheReviewTakesTooLong(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}}
	wantNoReview(t, f, "took longer than 30m")
	stopped(t, f)
}

// Scenario: The pull request can't be read (spec change-build).
func TestThePullRequestCantBeRead(t *testing.T) {
	f := &fakeGitHub{noArtifact: true}
	got, err := run(t, f)
	if err != nil || got.Run != runURL(101) || !strings.Contains(got.NoReview, "run 101 has no artifact pull-request") {
		t.Errorf("got %+v, %v; want a build that says why there is no review", got, err)
	}
	if len(f.starts) != 1 {
		t.Errorf("started %v, want no review", f.starts)
	}
}

// Scenario: The build is cancelled during its review (spec change-build).
func TestTheBuildIsCancelledDuringItsReview(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("review", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || len(f.startsOf("review")) != 1 {
		t.Errorf("got %v after %v, want cancelled during the review", err, f.starts)
	}
	stopped(t, f)
}

// Scenario: A change to loom (spec change-build).
func TestAChangeToLoom(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2, review: &fakeReview{counts: `{"commit":"c0ff33","block":1,"soon":2,"note":3}`}}
	got, err := runIn(t, "loom", f)
	want := build.Built{Run: runURL(101), PullRequest: "https://github.com/tunnel49/loom/pull/8",
		Reviews: []build.Review{{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1, Soon: 2}}}}
	started := map[string]string{"step": "review", "repository": "loom", "issue": "41", "commit": "c0ff33"}
	if reviews := f.startsOf("review"); err != nil || !reflect.DeepEqual(got, want) || len(reviews) != 1 || !maps.Equal(reviews[0], started) {
		t.Errorf("got %+v, %v after %v; want %+v and one review, %v", got, err, f.starts, want, started)
	}
}

// Scenario: Another repository (spec change-build).
func TestAnotherRepository(t *testing.T) {
	for _, repository := range []string{"tackler", "temple"} {
		t.Run(repository, func(t *testing.T) {
			f := &fakeGitHub{}
			got, err := runIn(t, repository, f)
			want := build.Built{Run: runURL(101), PullRequest: "https://github.com/tunnel49/" + repository + "/pull/8"}
			if err != nil || !reflect.DeepEqual(got, want) || len(f.starts) != 1 {
				t.Errorf("got %+v, %v after %v; want %+v and no review", got, err, f.starts, want)
			}
		})
	}
}

// Scenarios: A review with findings, The review fails (spec change-build), on the run page.
func TestTheRunPage(t *testing.T) {
	// Its subtests start Temporal's server, so they run after the serial tests only if this test is parallel too.
	t.Parallel()
	built := "::notice::Built: " + pullRequest + "%0AThe step's run: " + runURL(101) + "\n"
	for name, c := range map[string]struct {
		review fakeReview
		says   string
	}{
		"findings": {fakeReview{counts: `{"block":1,"soon":2}`}, "::notice::The review by review found 1 block and 2 soon: " + runURL(102) + "\n"},
		"a failed review": {fakeReview{conclusion: "failure"},
			"::warning::The review by review has no result: the step ended as failure: " + runURL(102) +
				"; its job finalize failed: the patch changes nothing\n"},
	} {
		t.Run(name, func(t *testing.T) {
			temporal, github := servers(t, &fakeGitHub{review: &c.review})
			code, out := job(t.Context(), temporal, github, "41")
			if code != 0 || out != built+c.says {
				t.Errorf("the job ended with %d and says %q, want %q", code, out, built+c.says)
			}
		})
	}
}

// Scenario: A build that has ended (spec change-build).
func TestTemporalsPageOfABuild(t *testing.T) {
	server := temporalServer(t)
	github := httptest.NewServer(&fakeGitHub{})
	t.Cleanup(github.Close)
	if code, out := job(t.Context(), server.FrontendHostPort(), github.URL, "41"); code != 0 {
		t.Fatal(out)
	}
	read := converter.GetDefaultDataConverter().FromPayload
	about, err := server.Client().DescribeWorkflow(t.Context(), "loom-e2e#41", "")
	if err != nil {
		t.Fatal(err)
	}
	if label, err := about.GetStaticSummary(); err != nil || label != "loom-e2e#41" {
		t.Errorf("label = %q, %v", label, err)
	}
	var named []string
	events := server.Client().GetWorkflowHistory(t.Context(), "loom-e2e#41", "", false, enums.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for events.HasNext() {
		event, err := events.Next()
		if err != nil {
			t.Fatal(err)
		}
		if event.GetEventType() != enums.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED {
			continue
		}
		var summary string
		if err := read(event.GetUserMetadata().GetSummary(), &summary); err != nil {
			t.Fatal(err)
		}
		named = append(named, event.GetActivityTaskScheduledEventAttributes().GetActivityType().GetName()+" • "+summary)
	}
	pull := "[review loom-e2e PR 8](" + pullRequest + ")"
	want := "Find the build workflow of the Task • Find the build workflow of loom-e2e#41, Start the GitHub run • [implement loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41), " +
		"Implement • [loom-e2e#41, GitHub run](" + runURL(101) + "), Save the session • implement loom-e2e#41: the session of the run 101, Find the pull request • , " +
		"Send it to Grafana • Send loom-e2e#41 to Grafana, Find the reviewers • , Start the GitHub run • " + pull + ", Review • [loom-e2e#41, GitHub run](" + runURL(102) + "), Save the session • review loom-e2e#41: the session of the run 102, " +
		"Count the review's findings • "
	if got := strings.Join(named, ", "); got != want {
		t.Errorf("the timeline names\n%s\nwant\n%s", got, want)
	}
}

// Scenario: A build that runs its review (spec change-build).
// Scenario: A review that runs (spec change-build).
func TestTemporalsPageDuringAReview(t *testing.T) {
	f := &fakeGitHub{review: &fakeReview{neverEnds: true}}
	var details string
	_, _ = run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("review", 3, func() {
			answer, err := env.QueryWorkflow("__temporal_workflow_metadata")
			if err != nil {
				t.Error(err)
				return
			}
			var metadata sdk.WorkflowMetadata
			if err := answer.Get(&metadata); err != nil {
				t.Error(err)
			}
			details = metadata.CurrentDetails
			env.CancelWorkflow()
		})
	})
	if want := "[Pull request 8](" + pullRequest + ") is open. The step review runs: [its run](" + runURL(102) + ")."; details != want {
		t.Errorf("Temporal's page says %q, want %q", details, want)
	}
}
