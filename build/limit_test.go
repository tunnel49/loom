package build_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.temporal.io/api/sdk/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

// The time at which the tests' builds begin, and the sentences that their failed jobs have.
var (
	fiveAM  = time.Date(2026, 12, 24, 5, 0, 0, 0, time.UTC)
	twoH    = "Claude's limit is used up until 2026-12-24T07:00:00Z. Claude Code says: You've hit your limit"
	oneH    = "Claude's limit is used up until 2026-12-24T06:00:00Z."
	sixH    = "Claude's limit is used up until 2026-12-24T11:00:00Z."
	noTime  = "Claude's limit is used up."
	passed  = "Claude's limit is used up until 2026-12-24T04:00:00Z."
	exactly = "Claude's limit is used up until 2026-12-24T10:00:00Z."
)

// beginning begins the build at 05:00 UTC, and notes the time at which each run of a step is started, in times.
func beginning(f *fakeGitHub, times *[]time.Time) func(*testsuite.TestWorkflowEnvironment) {
	return func(env *testsuite.TestWorkflowEnvironment) {
		env.SetStartTime(fiveAM)
		f.onStart = func() { *times = append(*times, env.Now().UTC()) }
	}
}

// Scenario: The limit resets in two hours (spec change-build).
func TestTheLimitResetsInTwoHours(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: twoH}}
	var times []time.Time
	var details string
	got, err := run(t, f, beginning(f, &times), func(env *testsuite.TestWorkflowEnvironment) {
		// Within the wait, which no Activity fills, so the query comes from a callback.
		env.RegisterDelayedCallback(func() {
			answer, qerr := env.QueryWorkflow("__temporal_workflow_metadata")
			if qerr != nil {
				t.Error(qerr)
				return
			}
			var metadata sdk.WorkflowMetadata
			if err := answer.Get(&metadata); err != nil {
				t.Error(err)
			}
			details = metadata.CurrentDetails
		}, time.Hour)
	})
	if err != nil || got.Run != runURL(102) || got.NoReview != "" || missing(got) {
		t.Fatalf("got %+v, %v; want the second run, 102", got, err)
	}
	if len(f.startsOf("implement")) != 2 || len(times) < 2 {
		t.Fatalf("started %v", f.starts)
	}
	if reset := time.Date(2026, 12, 24, 7, 0, 0, 0, time.UTC); times[1].Before(reset) || times[0].After(reset) {
		t.Errorf("the runs were started at %v, want the second after %v", times, reset)
	}
	if first, second := f.startsOf("implement")[0], f.startsOf("implement")[1]; len(first) != len(second) ||
		first["repository"] != second["repository"] || first["issue"] != second["issue"] || first["commit"] != second["commit"] {
		t.Errorf("the runs were started with %v and %v", first, second)
	}
	if !strings.Contains(details, "implement") || !strings.Contains(details, "2026-12-24 07:01") {
		t.Errorf("Temporal's page says %q while it waits", details)
	}
}

// Scenario: The limit stops a review (spec change-build), in a build.
func TestTheLimitStopsAReviewInABuild(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{102: oneH}}
	var times []time.Time
	got, err := run(t, f, beginning(f, &times))
	if err != nil || got.Run != runURL(101) || missing(got) || len(got.Reviews) != 1 || got.Reviews[0].Run != runURL(103) {
		t.Fatalf("got %+v, %v; want a link to the second review, 103", got, err)
	}
	reviews := f.startsOf("review")
	if len(f.startsOf("implement")) != 1 || len(reviews) != 2 || reviews[0]["commit"] != "c0ff33" || reviews[1]["commit"] != "c0ff33" {
		t.Errorf("started %v, want implement once and the review twice for c0ff33", f.starts)
	}
	if want := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC); times[len(times)-1].Before(want) {
		t.Errorf("the second review was started at %v", times)
	}
}

// Scenario: The limit stops a review (spec change-build), in the flow review.
func TestTheLimitStopsAReviewInTheFlowReview(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: oneH}}
	var times []time.Time
	got, err := runReview(t, "loom-e2e", "c0ff33", f, beginning(f, &times))
	if err != nil || got.Run != runURL(102) || missing(got) {
		t.Fatalf("got %+v, %v; want the second review, 102", got, err)
	}
	if reviews := f.startsOf("review"); len(reviews) != 2 || reviews[1]["commit"] != "c0ff33" {
		t.Errorf("started %v", f.starts)
	}
}

// Scenario: The limit stops the step twice (spec change-build).
func TestTheLimitStopsTheStepTwice(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: oneH, 102: "Claude's limit is used up until 2026-12-24T06:30:00Z."}}
	var times []time.Time
	_, err := run(t, f, beginning(f, &times))
	failsWith(t, err, "ended as failure", runURL(102), "06:30:00Z")
	if len(f.starts) != 2 {
		t.Errorf("started %v, want two runs", f.starts)
	}
	// A review too: it takes the step as failed, and the build says so.
	f = &fakeGitHub{failRuns: map[int]string{102: oneH, 103: oneH}}
	got, err := run(t, f, beginning(f, &times))
	if err != nil || len(got.Reviews) != 1 || !strings.Contains(got.Reviews[0].Missing, runURL(103)) || len(f.startsOf("review")) != 2 {
		t.Errorf("got %+v, %v; started %v", got, err, f.starts)
	}
}

// Scenario: A reset that is far off (spec change-build), for a build and for the flow review.
func TestAResetThatIsFarOff(t *testing.T) {
	for name, message := range map[string]string{"six hours": sixH, "no time": noTime} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{failRuns: map[int]string{101: message}}
			var times []time.Time
			_, err := run(t, f, beginning(f, &times))
			failsWith(t, err, message)
			if len(f.starts) != 1 {
				t.Errorf("started %v, want one run", f.starts)
			}
			f = &fakeGitHub{failRuns: map[int]string{101: message}}
			_, err = runReview(t, "loom-e2e", "c0ff33", f, beginning(f, &times))
			failsWith(t, err, message)
			if len(f.starts) != 1 {
				t.Errorf("started %v, want one run", f.starts)
			}
		})
	}
}

// Case: a reset in 5 hours is waited for, and one that has passed gives a second run at once.
func TestAResetThatHasPassed(t *testing.T) {
	for name, c := range map[string]struct {
		message string
		after   time.Duration // the second run begins at least this long after the build did
	}{"passed": {passed, 0}, "five hours": {exactly, 5 * time.Hour}} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{failRuns: map[int]string{101: c.message}}
			var times []time.Time
			got, err := run(t, f, beginning(f, &times))
			if err != nil || got.Run != runURL(102) || len(times) < 2 {
				t.Fatalf("got %+v, %v; started %v", got, err, f.starts)
			}
			if gap := times[1].Sub(times[0]); gap < c.after || (c.after == 0 && gap > time.Minute) {
				t.Errorf("the second run began %v after the first", gap)
			}
		})
	}
}

// Case: a sentence that isn't the job's own, such as the agent's report that quotes one, is no reason to wait.
func TestOnlyAFailedStepsErrorCounts(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: "the patch changes nothing"}}
	var times []time.Time
	_, err := run(t, f, beginning(f, &times))
	failsWith(t, err, "the patch changes nothing")
	if len(f.starts) != 1 {
		t.Errorf("started %v", f.starts)
	}
}

// Scenario: Another job's error has the words (spec change-build).
func TestAnotherJobsErrorHasTheWords(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: "the policy doesn't allow \"docs/" + twoH + "\""}, failedJob: "finalize"}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) { env.SetStartTime(fiveAM) })
	failsWith(t, err, "the policy doesn't allow")
	if len(f.starts) != 1 {
		t.Errorf("started %v", f.starts)
	}
}

// Scenario: A build that is cancelled while it waits (spec change-build).
func TestABuildCancelledWhileItWaits(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: twoH}}
	var times []time.Time
	_, err := run(t, f, beginning(f, &times), func(env *testsuite.TestWorkflowEnvironment) {
		env.RegisterDelayedCallback(env.CancelWorkflow, time.Hour)
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	if len(f.starts) != 1 {
		t.Errorf("started %v, want one run", f.starts)
	}
}

// Scenario: The scenarios of "A build starts its step at most once" hold for each of the two runs (spec change-build).
func TestEachOfTheTwoRunsIsStartedOnce(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: oneH}}
	// GitHub's answer to the second start is lost, and its run is listed late.
	second := 0
	got, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		env.SetStartTime(fiveAM)
		f.onStart = func() {
			if second++; second == 2 {
				f.loseAnswer, f.listedAfter = true, 3
			}
		}
	})
	if err != nil || got.Run != runURL(102) || len(f.startsOf("implement")) != 2 {
		t.Errorf("got %+v, %v; started %v", got, err, f.starts)
	}
	// GitHub refuses the second start: the build fails with its message.
	f = &fakeGitHub{failRuns: map[int]string{101: oneH}}
	n := 0
	f.onStart = func() {
		if n++; n == 1 {
			f.refuse = "Unexpected inputs provided"
		}
	}
	_, err = run(t, f, func(env *testsuite.TestWorkflowEnvironment) { env.SetStartTime(fiveAM) })
	failsWith(t, err, "Unexpected inputs provided")
	if len(f.starts) != 1 {
		t.Errorf("started %v", f.starts)
	}
}

// Scenario: The job is lost while the build waits (spec change-build). It needs Temporal's server, and waits for real:
// the reset was 45 seconds ago, so the build starts the second run a minute after it, in 15 seconds.
func TestTheJobIsLostWhileTheBuildWaits(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f) // it may wait here for other tests, so the reset is reckoned after it
	reset := time.Now().Add(-45 * time.Second).UTC().Truncate(time.Second)
	f.failRuns = map[int]string{101: "Claude's limit is used up until " + reset.Format("2006-01-02T15:04:05Z") + "."}
	ctx, lost := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		job(ctx, temporal, github, "41")
	}()
	// The first run has ended and the build has taken it in: it waits now.
	for failed := false; !failed; time.Sleep(50 * time.Millisecond) {
		f.mu.Lock()
		failed = len(f.runs) > 0 && f.runs[0]["conclusion"] == "failure"
		f.mu.Unlock()
	}
	time.Sleep(time.Second)
	lost()
	<-done
	f.mu.Lock()
	once := len(f.starts) == 1
	f.mu.Unlock()
	if !once {
		t.Fatalf("started %v before the job was lost", f.starts)
	}
	time.Sleep(time.Until(reset.Add(time.Minute + time.Second)))
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 0, out, runURL(102))
	if got := f.startsOf("implement"); len(got) != 2 {
		t.Errorf("started %v, want implement twice", f.starts)
	}
}
