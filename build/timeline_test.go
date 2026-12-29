package build_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	sdklog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// runSeen is run that also records the timeline of the build and the time its Activities saw.
func runSeen(t *testing.T, f *fakeGitHub, seen *timeline, clock *virtualClock) (build.Built, error) {
	t.Helper()
	f.clock = clock
	return run(t, f, func(env *testsuite.TestWorkflowEnvironment) { seen.seen(env, clock) })
}

// Scenario: A build that has ended (spec change-build): the names of the bars. Their summaries are in the test of
// Temporal's own page, which needs its server.
func TestTheBarsOfABuild(t *testing.T) {
	var seen timeline
	if _, err := runSeen(t, &fakeGitHub{endsAfter: 2}, &seen, new(virtualClock)); err != nil {
		t.Fatal(err)
	}
	want := []string{"Find the build workflow of the Task", "Start the GitHub run", "Implement", "Save the session", "Find the pull request", "Send it to Grafana",
		"Find the reviewers", "Start the GitHub run", "Review", "Save the session", "Count the review's findings"}
	if !slices.Equal(seen.started, want) {
		t.Errorf("the timeline has %q, want %q", seen.started, want)
	}
	for _, name := range seen.started {
		if strings.Contains(strings.ToLower(name), "step") || strings.Contains(name, "Step") {
			t.Errorf("the bar %q has the word step", name)
		}
	}
}

// Scenario: A bar for anything else (spec change-build).
func TestTheBarsForAnythingElse(t *testing.T) {
	var seen timeline
	// GitHub's answer is lost, so the build looks for the run, and the review takes too long, so it stops it.
	f := &fakeGitHub{loseAnswer: true, review: &fakeReview{neverEnds: true}}
	if _, err := runSeen(t, f, &seen, new(virtualClock)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Look for the GitHub run", "Stop the GitHub run"} {
		if !slices.Contains(seen.started, want) {
			t.Errorf("the timeline has %q, want %q", seen.started, want)
		}
	}
	// Both say, after their name, which run: the title of the step's run.
	step := build.Step{Name: "implement", Change: build.Change{Repository: "loom-e2e", Issue: 41}}
	if got := step.Title(); got != "implement loom-e2e#41" {
		t.Errorf("their summary is %q", got)
	}
}

// Scenario: A step that runs (spec change-build): what its bars say.
// Scenario: A review that runs (spec change-build).
func TestWhatTheBarsOfAStepSay(t *testing.T) {
	change := build.Change{Repository: "loom-e2e", Issue: 41}
	implement := build.Step{Name: "implement", Change: change}
	if got, want := implement.About(), "[implement loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41)"; got != want {
		t.Errorf("the bar that starts it says %q, want %q", got, want)
	}
	if got, want := implement.Running(101), "[loom-e2e#41, GitHub run]("+runURL(101)+")"; got != want {
		t.Errorf("the bar that lasts as long as its run says %q, want %q", got, want)
	}
	review := build.Step{Name: "review", Change: change, Pull: 42, Link: "https://github.com/tunnel49/loom-e2e/pull/42"}
	if got, want := review.About(), "[review loom-e2e PR 42](https://github.com/tunnel49/loom-e2e/pull/42)"; got != want {
		t.Errorf("the bar that starts the review says %q, want %q", got, want)
	}
	if got, want := review.Running(102), "[loom-e2e#41, GitHub run]("+runURL(102)+")"; got != want {
		t.Errorf("the review's bar says %q, want %q", got, want)
	}
	// A summary holds at most 200 bytes.
	long := build.Step{Name: "implement", Change: build.Change{Repository: strings.Repeat("r", 300), Issue: 1}}
	if got := long.About(); len(got) > 200 {
		t.Errorf("a summary of %d bytes", len(got))
	}
}

// Scenario: A step that takes a while (spec change-build).
func TestAStepThatTakesAWhile(t *testing.T) {
	var seen timeline
	clock := new(virtualClock)
	// 20 reads of 30 seconds apart are 10 minutes, and one of them GitHub fails to answer.
	f := &fakeGitHub{endsAfter: 19, failedReads: 1}
	got, err := runSeen(t, f, &seen, clock)
	if err != nil || got.Run != runURL(101) {
		t.Fatalf("got %+v, %v", got, err)
	}
	for i, attempt := range seen.attempts {
		if attempt != 1 {
			t.Errorf("%s was tried %d times: its page shows retries", seen.started[i], attempt)
		}
	}
	if len(seen.beats) == 0 {
		t.Errorf("Temporal got no heartbeat in the minutes that the step took")
	}
	for i := 1; i < len(seen.beats); i++ {
		if seen.beats[i].activity != seen.beats[i-1].activity {
			continue
		}
		if gap := seen.beats[i].at.Sub(seen.beats[i-1].at); gap < 30*time.Second {
			t.Errorf("heartbeats %s apart, want at least 30s", gap)
		}
	}
	// It waited 10 minutes of its own time for the run.
	if waited := clock.now().Sub(time.Time{}); waited < 10*time.Minute {
		t.Errorf("the step waited only %s", waited)
	}
}

// Case: what GitHub answers while a step is waited for is in the job's log, also when the build goes on.
func TestGitHubsErrorIsLogged(t *testing.T) {
	for status, c := range map[int]struct {
		f    *fakeGitHub
		logs bool
	}{502: {&fakeGitHub{failedReads: 1}, true}, 404: {&fakeGitHub{unknownFor: 1}, false}} {
		gh := httptest.NewServer(c.f)
		defer gh.Close()
		var log bytes.Buffer
		var suite testsuite.WorkflowTestSuite
		suite.SetLogger(sdklog.NewStructuredLogger(slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelWarn}))))
		env := suite.NewTestActivityEnvironment()
		activitiesOn(gh, new(virtualClock)).Register(env)
		if _, err := env.ExecuteActivity("Start the GitHub run", build.Step{Name: "implement", Change: build.Change{Repository: "loom-e2e", Issue: 41}}); err != nil {
			t.Fatal(err)
		}
		if _, err := env.ExecuteActivity("Implement", int64(101)); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(log.String(), fmt.Sprintf("GitHub answered %d", status)); got != c.logs {
			t.Errorf("%d: the log is %q", status, log.String())
		}
	}
}

// Scenario: A step that failed (spec change-build): the bar of the step is failed, with the job, its message and a link.
func TestAStepThatFailed(t *testing.T) {
	var seen timeline
	_, err := runSeen(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"}, &seen, new(virtualClock))
	var failed *temporal.ActivityError
	var app *temporal.ApplicationError
	if !errors.As(err, &failed) || failed.ActivityType().Name != "Implement" || !errors.As(err, &app) || app.Type() != "StepFailed" {
		t.Fatalf("got %v, want the failure of the bar Implement", err)
	}
	failsWith(t, err, "finalize", "the patch changes nothing", runURL(101))
	if !app.NonRetryable() || count(seen.started, "Implement") != 1 {
		t.Errorf("the bar was tried %d times, want once", count(seen.started, "Implement"))
	}
	// Without Grafana's settings, what it does after that is saving the session and the one send that finds there is
	// nothing to send to.
	if want := []string{"Find the build workflow of the Task", "Start the GitHub run", "Implement", "Save the session", "Send it to Grafana"}; !slices.Equal(seen.started, want) {
		t.Errorf("the build did %q after its step failed, want %q", seen.started, want)
	}
}

// Scenario: A step that failed (spec change-build): the run was cancelled in GitHub, and no job gives a reason.
func TestAStepThatWasCancelledInGitHub(t *testing.T) {
	var seen timeline
	f := &fakeGitHub{endsAfter: 1, conclusion: "cancelled", noJobs: true}
	_, err := runSeen(t, f, &seen, new(virtualClock))
	var failed *temporal.ActivityError
	if !errors.As(err, &failed) || failed.ActivityType().Name != "Implement" {
		t.Fatalf("got %v, want the failure of the bar Implement", err)
	}
	failsWith(t, err, "ended as cancelled", runURL(101))
	if f.cancels != 0 {
		t.Errorf("the build cancelled a run that had ended")
	}
}

// Scenario: The build is cancelled (spec change-build): a run that the build stopped is no failure of the step.
func TestARunThatTheBuildStoppedIsNoFailure(t *testing.T) {
	var seen timeline
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		seen.seen(env, new(virtualClock))
		f.duringReads("implement", 5, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || !slices.Contains(seen.started, "Stop the GitHub run") {
		t.Errorf("got %v after %q, want a cancelled build that stopped the run", err, seen.started)
	}
	stopped(t, f)
	if f.runs[0]["conclusion"] != "cancelled" || strings.Contains(build.Reason(err), "ended as") {
		t.Errorf("the run ended as %v: %v", f.runs[0]["conclusion"], err)
	}
}

func count(list []string, one string) int {
	n := 0
	for _, e := range list {
		if e == one {
			n++
		}
	}
	return n
}
