package build_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tunnel49/loom/build"
)

var loomTask = build.Change{Repository: "loom", Issue: 654}

const (
	loomPage        = "https://tunnel49.github.io/starling/loom-654.html"
	loomPullRequest = "https://github.com/tunnel49/loom/pull/8"
)

// recordedLoom is a fake GitHub where the design of issue 654 in loom is recorded.
func recordedLoom() *fakeGitHub {
	return &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom#654", soon(), "completed", "success")}}
}

// Scenario: The first recording (spec change-writing).
func TestTheFirstRecordingIsCommented(t *testing.T) {
	f := recordedLoom()
	f.comments = []string{"someone else's comment"}
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.Recording != loomPage || got.NoComment != "" {
		t.Fatalf("got %+v, %v; want the page and no warning", got, err)
	}
	if len(f.comments) != 2 || !strings.Contains(f.comments[1], loomPage) || !strings.Contains(f.comments[1], loomPullRequest) {
		t.Errorf("comments %q, want a new one with the page and the pull request", f.comments)
	}
	if want := []string{"POST /repos/tunnel49/loom/issues/654/comments"}; fmt.Sprint(f.writes) != fmt.Sprint(want) {
		t.Errorf("GitHub was asked for %v, want only %v: the issue's text stays", f.writes, want)
	}
}

// Scenario: The design is recorded again (spec change-writing).
func TestARecordedDesignIsNotCommentedTwice(t *testing.T) {
	f := recordedLoom()
	if _, err := runProposeOf(t, loomTask, f); err != nil {
		t.Fatal(err)
	}
	f.starlingReads = 0
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.Recording != loomPage || got.NoComment != "" || len(f.comments) != 1 {
		t.Errorf("got %+v, %v with comments %q; want the page and still one comment", got, err, f.comments)
	}
}

// Scenario: The design is recorded again (spec change-writing), case: the comment is not among the first hundred.
func TestTheCommentIsNotAmongTheFirstHundred(t *testing.T) {
	f := recordedLoom()
	if _, err := runProposeOf(t, loomTask, f); err != nil {
		t.Fatal(err)
	}
	own := f.comments[0]
	f.comments = nil
	for i := range 150 {
		f.comments = append(f.comments, fmt.Sprint("comment ", i))
	}
	f.comments[120] = own
	f.writes = nil
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.NoComment != "" || len(f.comments) != 150 || len(f.writes) != 0 {
		t.Errorf("got %+v, %v with %d comments and writes %v; want no new comment", got, err, len(f.comments), f.writes)
	}
}

// Scenario: A person has written the address (spec change-writing).
func TestAPersonsCommentIsNotTheFlows(t *testing.T) {
	f := recordedLoom()
	f.comments = []string{"I'll listen to " + loomPage}
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.NoComment != "" || len(f.comments) != 2 || !strings.Contains(f.comments[1], loomPullRequest) {
		t.Errorf("got %+v, %v with comments %q; want the flow's own comment too", got, err, f.comments)
	}
}

// Scenario: The recording failed (spec change-writing).
func TestNoCommentWhenTheRecordingFailed(t *testing.T) {
	f := recordedLoom()
	f.starling = []map[string]any{recordingRun(9, "loom#654", soon(), "completed", "failure")}
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.Recording != "" || len(f.comments) != 0 || len(f.writes) != 0 || got.NoComment != "" {
		t.Errorf("got %+v, %v with comments %q and writes %v; want none", got, err, f.comments, f.writes)
	}
}

// Scenario: A Task in another repository (spec change-writing).
func TestNoCommentForATaskInAnotherRepository(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "success")}}
	got, err := runPropose(t, f)
	if err != nil || got.Recording != recordingPage || got.NoComment != "" || len(f.writes) != 0 {
		t.Errorf("got %+v, %v with writes %v; want the page, no request for a comment and no warning", got, err, f.writes)
	}
}

// Scenario: GitHub refuses the comment (spec change-writing).
func TestRefusedCommentIsAWarning(t *testing.T) {
	const message = "Resource not accessible by integration"
	f := recordedLoom()
	f.commentRefuse = message
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.PullRequest != loomPullRequest || got.Recording != loomPage || !strings.Contains(got.NoComment, message) {
		t.Errorf("got %+v, %v; want a success with the links and a warning with %q", got, err, message)
	}
}

// Scenario: The first recording (spec change-writing), case: GitHub has a short trouble when the comment is made.
func TestTheCommentIsTriedAgain(t *testing.T) {
	f := recordedLoom()
	f.commentFails = 2
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.NoComment != "" || len(f.comments) != 1 {
		t.Errorf("got %+v, %v with comments %q; want one comment and no warning", got, err, f.comments)
	}
}

// Scenario: GitHub refuses the comment (spec change-writing), case: GitHub's trouble lasts.
func TestTroubleThatLastsIsAWarning(t *testing.T) {
	f := recordedLoom()
	f.commentFails = 1000
	got, err := runProposeOf(t, loomTask, f)
	if err != nil || got.Recording != loomPage || !strings.Contains(got.NoComment, "Bad Gateway") {
		t.Errorf("got %+v, %v; want a success with the page and a warning with GitHub's message", got, err)
	}
}
