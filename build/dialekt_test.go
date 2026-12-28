package build_test

import (
	"maps"
	"reflect"
	"testing"

	"github.com/tunnel49/loom/build"
)

// Scenario: Two reviewers (spec change-build), for a build in dialekt.
func TestTwoReviewersInDialekt(t *testing.T) {
	f := &fakeGitHub{definitions: two(t), endsAfter: 1,
		review:  &fakeReview{counts: `{"block":1,"soon":2}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":4}`}}}
	got, err := runIn(t, "dialekt", f)
	want := []build.Review{
		{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1, Soon: 2}},
		{Name: "review-two", Run: runURL(103), Findings: build.Count{Soon: 4}},
	}
	if err != nil || !reflect.DeepEqual(got.Reviews, want) || got.PullRequest != "https://github.com/tunnel49/dialekt/pull/8" {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	if len(f.starts) != 3 || !f.together {
		t.Fatalf("started %v, want the step and both reviews, together", f.starts)
	}
	for _, name := range []string{"review", "review-two"} {
		s := map[string]string{"step": name, "repository": "dialekt", "issue": "41", "commit": "c0ff33"}
		if got := f.startsOf(name); len(got) != 1 || !maps.Equal(got[0], s) {
			t.Errorf("started %v, want %v", got, s)
		}
	}
}

// Scenario: A fix is reviewed (spec pull-request-fix), for a fix in dialekt.
func TestAFixInDialektIsReviewed(t *testing.T) {
	full := "tunnel49/dialekt"
	f := &fakeGitHub{definitions: two(t),
		pulls:   []map[string]any{pull(full, 8, "tunnel49-loom-finalize[bot]", "main", "implement/7-a-title", full, "c0ff33")},
		review:  &fakeReview{counts: `{"block":1,"soon":0}`},
		reviews: map[string]*fakeReview{"review-two": {counts: `{"block":0,"soon":3}`}}}
	got, err := runFixIn(t, "dialekt", f)
	want := build.Built{Run: runURL(101), PullRequest: "https://github.com/" + full + "/pull/8", Reviews: []build.Review{
		{Name: "review", Run: runURL(102), Findings: build.Count{Block: 1}},
		{Name: "review-two", Run: runURL(103), Findings: build.Count{Soon: 3}},
	}}
	if err != nil || !reflect.DeepEqual(got, want) || len(f.starts) != 3 || !f.together {
		t.Fatalf("got %+v, %v after %v; want %+v", got, err, f.starts, want)
	}
	for _, name := range []string{"review", "review-two"} {
		s := map[string]string{"step": name, "repository": "dialekt", "issue": "7", "commit": "beef42"}
		if got := f.startsOf(name); len(got) != 1 || !maps.Equal(got[0], s) {
			t.Errorf("started %v, want %v", got, s)
		}
	}
}

// Scenario: A commit with known faults (spec commit-review), for a commit in dialekt.
func TestTheCommitReviewTakesDialekt(t *testing.T) {
	f := &fakeGitHub{definitions: reviewersOf(t, []string{"review"}, "implement"), review: &fakeReview{counts: `{"block":2,"soon":1}`}}
	got, err := runReview(t, "dialekt", "c0ff33", f)
	want := []build.Review{{Name: "review", Run: runURL(101), Findings: build.Count{Block: 2, Soon: 1}}}
	s := map[string]string{"step": "review", "repository": "dialekt", "issue": "41", "commit": "c0ff33"}
	if err != nil || !reflect.DeepEqual(got.Reviews, want) || len(f.starts) != 1 || !maps.Equal(f.starts[0], s) {
		t.Errorf("got %+v, %v after %v; want %+v", got, err, f.starts, want)
	}
}
