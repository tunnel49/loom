package build_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "go.temporal.io/api/sdk/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// Scenario: The second reviewer ends first (spec change-build).
func TestTheSecondReviewerEndsFirst(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{counts: `{"block":1,"soon":2}`, after: "review-two"},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	got, err := run(t, f)
	if err != nil || len(got.Reviews) != 2 || got.Reviews[0].Name != "review" || got.Reviews[1].Name != "review-two" ||
		got.Reviews[0].Run != runURL(102) || got.Reviews[1].Run != runURL(103) {
		t.Fatalf("got %+v, %v; want review before review-two", got.Reviews, err)
	}
	if i, j := slices.Index(f.ended, 103), slices.Index(f.ended, 102); i < 0 || j < 0 || i > j {
		t.Errorf("the runs ended in the order %v, want 103 first", f.ended)
	}
}

// Scenario: The flow for a commit (spec change-build): when both reviews fail, the flow fails once both have ended, and
// names them in the order of their names, whichever ended first.
func TestTheFlowForACommitWhenBothReviewsFail(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{conclusion: "failure", endsAfter: 8},
		reviews: map[string]*fakeReview{"review-two": {conclusion: "failure"}}}
	_, err := runReview(t, "loom-e2e", "c0ff33", f)
	reason := build.Reason(err)
	a, b := strings.Index(reason, "review: "), strings.Index(reason, "review-two: ")
	if err == nil || a < 0 || b < a {
		t.Fatalf("got %v, want review and then review-two", err)
	}
	if !slices.Contains(f.ended, 101) || !slices.Contains(f.ended, 102) {
		t.Errorf("the runs ended are %v, want both", f.ended)
	}
}

// Scenario: Claude's limit stops two reviews (spec change-build).
func TestTheLimitStopsTwoReviews(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), failRuns: map[int]string{102: oneH, 103: oneH}}
	var times []time.Time
	got, err := run(t, f, beginning(f, &times))
	if err != nil || len(got.Reviews) != 2 || missing(got) {
		t.Fatalf("got %+v, %v; want two reviews", got, err)
	}
	for _, name := range []string{"review", "review-two"} {
		starts := f.startsOf(name)
		if len(starts) != 2 || starts[0]["commit"] != "c0ff33" || starts[1]["commit"] != "c0ff33" {
			t.Errorf("started %v, want %s twice for c0ff33", f.starts, name)
		}
	}
	if want := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC); times[len(times)-1].Before(want) || times[len(times)-2].Before(want) {
		t.Errorf("the second runs were started at %v, want them after %v", times, want)
	}
}

// Scenario: Claude's limit stops two reviews (spec change-build): when it stops only one, the other goes on meanwhile and isn't
// started again.
func TestTheLimitStopsOneOfTwoReviews(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), failRuns: map[int]string{102: oneH},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	var times []time.Time
	got, err := run(t, f, beginning(f, &times))
	if err != nil || len(got.Reviews) != 2 || missing(got) || got.Reviews[1].Findings.Soon != 4 {
		t.Fatalf("got %+v, %v; want two reviews", got, err)
	}
	if len(f.startsOf("review")) != 2 || len(f.startsOf("review-two")) != 1 {
		t.Errorf("started %v, want review twice and review-two once", f.starts)
	}
	// review-two had ended before the first was started again.
	if i := slices.Index(f.ended, 103); i < 0 || slices.Index(f.ended, 104) < i {
		t.Errorf("the runs ended in the order %v, want 103 first", f.ended)
	}
}

// Scenario: The build is cancelled during its review (spec change-build): with two reviews that run.
func TestTheBuildIsCancelledDuringTwoReviews(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{neverEnds: true},
		reviews: map[string]*fakeReview{"review-two": {neverEnds: true}}}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		reads := map[int]int{}
		f.onReadRun = func(id int) {
			reads[id]++
			if reads[102] >= 2 && reads[103] >= 2 && f.cancels == 0 {
				env.CancelWorkflow()
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	if !temporal.IsCanceledError(err) {
		t.Fatalf("got %v, want cancelled", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancels != 2 || f.run(102)["status"] != "completed" || f.run(103)["status"] != "completed" {
		t.Errorf("%d runs were cancelled; 102 is %v and 103 %v", f.cancels, f.run(102)["status"], f.run(103)["status"])
	}
}

// detailsAt reads what Temporal's page says at a time after the build began.
func detailsAt(t *testing.T, env *testsuite.TestWorkflowEnvironment, after time.Duration, into *string) {
	env.RegisterDelayedCallback(func() {
		answer, err := env.QueryWorkflow("__temporal_workflow_metadata")
		if err != nil {
			t.Error(err)
			return
		}
		var metadata sdk.WorkflowMetadata
		if err := answer.Get(&metadata); err != nil {
			t.Error(err)
		}
		*into = metadata.CurrentDetails
	}, after)
}

// Scenario: A build with several reviews (spec change-build): every review that waits for Claude's limit is named, with the time
// until which it waits, and one that has ended no longer is.
func TestThePageNamesEachReviewThatIsNotDone(t *testing.T) {
	dir := reviewersOf(t, []string{"review", "review-three", "review-two"}, "implement")
	f := &fakeGitHub{definitions: dir, failRuns: map[int]string{}}
	var times []time.Time
	// The reviews start in either order, so each run gets its reset when it is started.
	limits := map[string]string{"review-two": oneH, "review-three": twoH}
	f.onStart = func() {
		if reset, ok := limits[f.starts[len(f.starts)-1]["step"]]; ok && len(f.startsOf(f.starts[len(f.starts)-1]["step"])) == 1 {
			f.failRuns[f.runs[0]["id"].(int)] = reset
		}
	}
	var waiting, later string
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		own := f.onStart
		beginning(f, &times)(env)
		noted := f.onStart
		f.onStart = func() { noted(); own() }
		detailsAt(t, env, 30*time.Minute, &waiting)
		detailsAt(t, env, 90*time.Minute, &later)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(waiting, "review-two waits until 2026-12-24 06:01") || !strings.Contains(waiting, "review-three waits until 2026-12-24 07:01") {
		t.Errorf("Temporal's page says %q at first, want both that wait", waiting)
	}
	if strings.Contains(waiting, "step review runs") || strings.Contains(waiting, "step review waits") {
		t.Errorf("Temporal's page says %q, but the first review has ended", waiting)
	}
	if strings.Contains(later, "review-two") || !strings.Contains(later, "review-three waits until 2026-12-24 07:01") {
		t.Errorf("Temporal's page says %q later, want only the one that still waits", later)
	}
}

// Scenario: A build that runs its review (spec change-build): the page names each review that runs, with a link.
func TestThePageLinksEachReviewThatRuns(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{endsAfter: 5}, reviews: map[string]*fakeReview{"review-two": {endsAfter: 5}}}
	var seen string
	both := func(page string) bool {
		return strings.Contains(page, "review runs: [its run]("+runURL(102)+")") && strings.Contains(page, "review-two runs: [its run]("+runURL(103)+")")
	}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		// A run may be read before the page has its link, so it keeps the first page that has both, or else the last.
		f.onReadRun = func(id int) {
			if both(seen) {
				return
			}
			answer, err := env.QueryWorkflow("__temporal_workflow_metadata")
			if err != nil {
				return
			}
			var metadata sdk.WorkflowMetadata
			if answer.Get(&metadata) == nil {
				seen = metadata.CurrentDetails
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[Pull request 8](" + pullRequest + ") is open.", "review runs: [its run](" + runURL(102) + ")", "review-two runs: [its run](" + runURL(103) + ")"} {
		if !strings.Contains(strings.ReplaceAll(seen, "The step ", ""), want) {
			t.Errorf("Temporal's page says %q, want it to say %q", seen, want)
		}
	}
}

// Scenario: A build with a review (spec runs-in-grafana): with two reviews that end at the same moment, Grafana has each
// once, with its own numbers.
func TestTwoReviewsThatEndTogetherAreInGrafanaOnceEach(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{definitions: two(t), grafana: g, review: &fakeReview{counts: `{"block":1,"soon":2}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review", "review-two"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Fatalf("Grafana has %q, want %q", g.names(), want)
	}
	if one, two := g.span(t, "review"), g.span(t, "review-two"); one.Block != "1" || one.Soon != "2" || two.Block != "0" || two.Soon != "4" {
		t.Errorf("the reviews have %q and %q, and %q and %q; want 1 and 2, and 0 and 4", one.Block, one.Soon, two.Block, two.Soon)
	}
}

// Scenario: While the build still runs (spec runs-in-grafana): with two reviews, the one that has ended is in Grafana while
// the other still runs.
func TestAReviewThatHasEndedIsInGrafanaWhileTheOtherRuns(t *testing.T) {
	g := newGrafana(t)
	begun, begins := context.WithCancel(t.Context())    // review-two runs
	arrived, arrives := context.WithCancel(t.Context()) // Grafana has review
	g.onSpan = func(name string) {
		if name == "review" { // of the step, its Theme and its Pillar
			arrives()
		}
	}
	// The order is given, and no time is measured: review-two still runs when it is read first, and its wait for the next read
	// ends when Grafana has review. A flow that sent review only later would never end.
	var during []string
	f := &fakeGitHub{definitions: two(t), grafana: g, review: &fakeReview{counts: `{"block":1,"soon":2}`},
		reviews: map[string]*fakeReview{"review-two": {endsAfter: 1}}, clock: &virtualClock{onSleep: func(waiting string) {
			switch waiting {
			case "Review": // the fake lets it end once review-two has been started
				<-begun.Done()
			case "Review-two":
				begins()
				<-arrived.Done()
				during = g.names()
			}
		}}}
	noLimit := func(env *testsuite.TestWorkflowEnvironment) { env.SetTestTimeout(24 * time.Hour) } // else 3 seconds without news fail it
	if _, err := run(t, f, noLimit); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(during, "review") || slices.Contains(during, "review-two") {
		t.Errorf("while review-two ran, Grafana had %q, want review and not review-two", during)
	}
	if r := g.span(t, "review"); r.Block != "1" || r.Soon != "2" {
		t.Errorf("review has %q and %q, want 1 and 2", r.Block, r.Soon)
	}
}

// Scenario: The build is cancelled during its review (spec change-build): when stopping the second review fails, the
// build's error says so, however the reviews are named.
func TestACancelFailureOfTheSecondReviewIsNotLost(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{neverEnds: true}, cancelRefused: "review-two",
		reviews: map[string]*fakeReview{"review-two": {neverEnds: true}}}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		reads := map[int]int{}
		f.onReadRun = func(id int) {
			reads[id]++
			if reads[102] >= 2 && reads[103] >= 2 && f.cancels == 0 {
				env.CancelWorkflow()
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	if err == nil || !strings.Contains(err.Error(), "stopping it failed") {
		t.Fatalf("got %v, want the failure to stop review-two", err)
	}
	if temporal.IsCanceledError(err) {
		t.Errorf("the error %v is a cancellation, so Temporal would close the flow as plainly cancelled", err)
	}
}

// Scenario: The job is run again (spec change-build): when the job is lost while two reviews run, neither is started a
// second time, and the build gives both reviews.
func TestTheJobIsRunAgainWhileTwoReviewsRun(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{counts: `{"block":1,"soon":2}`, endsAfter: 1},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`, endsAfter: 1}}}
	temporal, github := servers(t, f)
	ctx, lost := contextWith(t)
	f.onRead = func() {
		if len(f.startsOf("review")) > 0 && len(f.startsOf("review-two")) > 0 {
			lost()
			time.Sleep(100 * time.Millisecond)
		}
	}
	jobWith(ctx, build.Flows, "", "", f.definitions, temporal, github, "41")
	if len(f.startsOf("review")) != 1 || len(f.startsOf("review-two")) != 1 {
		t.Fatalf("started %v, want both reviews running when the job is lost", f.starts)
	}
	f.onRead = nil
	code, out := jobIn(t, f.definitions, "", temporal, github)
	ends(t, code, 0, out, runURL(101),
		"The review by review found 1 block and 2 soon: "+runURL(102),
		"The review by review-two found 0 block and 4 soon: "+runURL(103))
	if len(f.starts) != 3 || len(f.startsOf("implement")) != 1 || len(f.startsOf("review")) != 1 || len(f.startsOf("review-two")) != 1 {
		t.Errorf("started %v, want each started once", f.starts)
	}
}
