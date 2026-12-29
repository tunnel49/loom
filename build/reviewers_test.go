package build_test

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/build"
)

// two is loom's definitions with a second reviewer, as the Scenarios have them.
func two(t *testing.T) string {
	return reviewersOf(t, []string{"review", "review-two"}, "implement")
}

func startedSteps(f *fakeGitHub) []string {
	var names []string
	for _, s := range f.starts {
		names = append(names, s["step"])
	}
	slices.Sort(names) // reviewers that start together are started in either order
	return names
}

// Scenario: Two reviewers (spec change-build).
func TestTwoReviewers(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), endsAfter: 1,
		review:  &fakeReview{counts: `{"block":1,"soon":2}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	got, err := run(t, f)
	want := []build.Review{
		{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1, Soon: 2}},
		{Name: "review-two", Run: runURL(103), Findings: build.Count{Soon: 4}},
	}
	if err != nil || !reflect.DeepEqual(got.Reviews, want) {
		t.Errorf("got %+v, %v; want %+v", got.Reviews, err, want)
	}
	if steps := startedSteps(f); !reflect.DeepEqual(steps, []string{"implement", "review", "review-two"}) || !f.together {
		t.Errorf("started %v (together: %v), want the reviewers together", steps, f.together)
	}
	for _, s := range f.starts[1:] {
		if s["commit"] != "c0ff33" || s["repository"] != "loom-e2e" || s["issue"] != "41" {
			t.Errorf("a review was started with %v", s)
		}
	}
}

// Scenario: Two reviewers (spec change-build): the run page.
func TestTheRunPageHasALineForEachReviewer(t *testing.T) {
	dir := two(t)
	f := &fakeGitHub{review: &fakeReview{counts: `{"block":1,"soon":2}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	temporal, github := servers(t, f)
	code, out := jobIn(t, dir, "", temporal, github)
	ends(t, code, 0, out,
		"::notice::The review by review found 1 block and 2 soon: "+runURL(102),
		"::notice::The review by review-two found 0 block and 4 soon: "+runURL(103))
}

// Scenario: One of two reviews fails (spec change-build).
func TestOneOfTwoReviewsFails(t *testing.T) {
	for name, first := range map[string]*fakeReview{
		"fails":          {conclusion: "failure"},
		"takes too long": {neverEnds: true},
		"is refused":     {refuse: "Unexpected inputs provided"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{definitions: two(t), review: first,
				reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
			got, err := run(t, f)
			if err != nil || got.PullRequest != pullRequest || len(got.Reviews) != 2 {
				t.Fatalf("got %+v, %v; want a build with two reviews", got, err)
			}
			if r := got.Reviews[0]; r.Name != "review" || r.Missing == "" || r.Run != "" {
				t.Errorf("the first is %+v, want one with a reason", r)
			}
			if r := got.Reviews[1]; r.Name != "review-two" || r.Missing != "" || r.Findings.Soon != 4 {
				t.Errorf("the second is %+v, want its result", r)
			}
			if len(f.startsOf("review-two")) != 1 {
				t.Errorf("started %v, want the second all the same", startedSteps(f))
			}
		})
	}
}

// Scenario: One of two reviews fails (spec change-build): what the page says.
func TestTheWarningNamesTheReviewThatFailed(t *testing.T) {
	dir := two(t)
	f := &fakeGitHub{review: &fakeReview{conclusion: "failure"},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	temporal, github := servers(t, f)
	code, out := jobIn(t, dir, "", temporal, github)
	ends(t, code, 0, out, "::warning::The review by review has no result: the step ended as failure",
		"::notice::The review by review-two found 0 block and 4 soon: "+runURL(103))
}

// Scenario: The review takes too long (spec change-build): with two reviewers, each is stopped.
func TestEachReviewIsStoppedWhenItTakesTooLong(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{neverEnds: true},
		reviews: map[string]*fakeReview{"review-two": {neverEnds: true}}}
	got, err := run(t, f)
	if err != nil || len(got.Reviews) != 2 || !strings.Contains(got.Reviews[0].Missing, "took longer than 30m") ||
		!strings.Contains(got.Reviews[1].Missing, "took longer than 30m") || f.cancels != 2 {
		t.Errorf("got %+v, %v after %d cancels; want two reviews that took too long", got.Reviews, err, f.cancels)
	}
}

// Scenario: The flow for a commit (spec change-build).
func TestTheFlowForACommitRunsEveryReviewer(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{counts: `{"block":1,"soon":0}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":3}`}}}
	got, err := runReview(t, "loom-e2e", "c0ff33", f)
	if err != nil || len(got.Reviews) != 2 || got.Reviews[0].Findings.Block != 1 || got.Reviews[1].Findings.Soon != 3 {
		t.Errorf("got %+v, %v; want a line for each", got.Reviews, err)
	}
	for _, s := range f.starts {
		if !maps.Equal(s, map[string]string{"step": s["step"], "repository": "loom-e2e", "issue": "41", "commit": "c0ff33"}) {
			t.Errorf("started %v", s)
		}
	}
	if steps := startedSteps(f); !reflect.DeepEqual(steps, []string{"review", "review-two"}) || !f.together {
		t.Errorf("started %v, want both", steps)
	}
}

// Scenario: The flow for a commit (spec change-build): it fails when one of its reviews does, after running the other.
func TestTheFlowFailsWhenOneReviewDoes(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), review: &fakeReview{conclusion: "failure"}}
	_, err := runReview(t, "loom-e2e", "c0ff33", f)
	failsWith(t, err, "review: ", "ended as failure", runURL(101))
	if steps := startedSteps(f); !reflect.DeepEqual(steps, []string{"review", "review-two"}) || !f.together {
		t.Errorf("started %v, want the second after the first failed", steps)
	}
	f = &fakeGitHub{definitions: two(t), review: &fakeReview{neverEnds: true}}
	_, err = runReview(t, "loom-e2e", "c0ff33", f)
	failsWith(t, err, "took longer than 30m")
	if len(f.startsOf("review-two")) != 1 {
		t.Errorf("started %v, want the second after the first took too long", startedSteps(f))
	}
}

// Case: with the definitions on main, the steps that review are found and implement, propose and trial aren't.
func TestTheStepsThatReviewAreFound(t *testing.T) {
	a := &build.Activities{Definitions: "../config/sandbox"}
	got, err := a.Reviewers(t.Context())
	if err != nil || !slices.Contains(got, "review") {
		t.Errorf("got %v, %v; want review among loom's reviewers", got, err)
	}
	for _, name := range []string{"implement", "fix", "propose", "trial"} {
		if slices.Contains(got, name) {
			t.Errorf("got %v, want no %s", got, name)
		}
	}
	a = &build.Activities{Definitions: two(t)}
	if got, _ := a.Reviewers(t.Context()); !reflect.DeepEqual(got, []string{"review", "review-two"}) {
		t.Errorf("got %v, want review and review-two", got)
	}
	a = &build.Activities{Definitions: reviewersOf(t, nil, "implement", "propose", "trial")}
	if got, _ := a.Reviewers(t.Context()); len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
	if _, err := (&build.Activities{Definitions: t.TempDir() + "/none"}).Reviewers(t.Context()); err == nil {
		t.Error("a directory that isn't there gave no error")
	}
}

// Case: a definition that can't be read is named, and not passed over as if it were no reviewer.
func TestADefinitionThatCannotBeRead(t *testing.T) {
	dir := two(t)
	if err := os.WriteFile(filepath.Join(dir, "broken.yaml"), []byte("result: [findings\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeGitHub{definitions: dir}
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest || !strings.Contains(got.NoReview, "broken.yaml") || len(f.starts) != 1 {
		t.Errorf("got %+v, %v after %v; want a build that names the definition", got, err, f.starts)
	}
}

// Scenario: The flow for a commit (spec change-build): the page has a line for each review, also when the flow fails.
func TestTheRunPageOfAFlowThatFails(t *testing.T) {
	dir := two(t)
	f := &fakeGitHub{review: &fakeReview{conclusion: "failure"},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	temporal, github := servers(t, f)
	code, out := jobWith(t.Context(), build.Flows, "review", "c0ff33", dir, temporal, github, "41")
	ends(t, code, 1, out, "::error::review: the step ended as failure",
		"::warning::The review by review has no result: the step ended as failure",
		"::notice::The review by review-two found 0 block and 4 soon: "+runURL(102))
}

// Case: a build without a reviewer says so and succeeds.
func TestABuildWithoutAReviewer(t *testing.T) {
	f := &fakeGitHub{definitions: reviewersOf(t, nil, "implement")}
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest || len(got.Reviews) != 0 || !strings.Contains(got.NoReview, "no step has findings") || len(f.starts) != 1 {
		t.Errorf("got %+v, %v after %v", got, err, f.starts)
	}
}
