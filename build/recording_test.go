package build_test

import (
	"context"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

const asked = `{"asked": true, "why": ""}`

// soon is after the step's run was created, and before is earlier.
func soon() time.Time   { return time.Now().Add(time.Minute) }
func before() time.Time { return time.Now().Add(-time.Hour) }

// Scenario: The design is recorded (spec change-writing).
func TestTheDesignIsRecorded(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "success")}}
	got, err := runPropose(t, f)
	want := build.Built{Run: runURL(101), PullRequest: pullRequest, Recording: recordingPage}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	// The run is made after the server has started, which can take longer than a minute, or it would be older than the step's.
	f = &fakeGitHub{recording: asked}
	temporal, github := servers(t, f)
	f.starling = []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "success")}
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 0, out, pullRequest, runURL(101), recordingPage)
	if strings.Contains(out, "::warning::") {
		t.Errorf("the job warns:\n%s", out)
	}
}

// Scenario: The design is recorded (spec change-writing), case: the run is going when the flow looks first.
func TestTheRecordingTakesAWhile(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "in_progress", "")}}
	f.onStarling = func() {
		if f.starlingReads == 4 {
			f.starling[0]["status"], f.starling[0]["conclusion"] = "completed", "success"
		}
	}
	got, err := runPropose(t, f)
	if err != nil || got.Recording != recordingPage || got.NoRecording != "" || f.starlingReads != 4 {
		t.Errorf("got %+v, %v after %d looks; want the page", got, err, f.starlingReads)
	}
}

// Scenario: The recording fails (spec change-writing).
func TestTheRecordingFails(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "failure")}}
	got, err := runPropose(t, f)
	if err != nil || got.PullRequest != pullRequest || got.Recording != "" ||
		!strings.Contains(got.NoRecording, "wasn't recorded") || !strings.Contains(got.NoRecording, recordingURL) {
		t.Errorf("got %+v, %v; want the pull request and a warning with the run", got, err)
	}
	// The run is made after the server has started, which can take longer than a minute, or it would be older than the step's.
	f = &fakeGitHub{recording: asked}
	temporal, github := servers(t, f)
	f.starling = []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "failure")}
	code, out := jobOf(t.Context(), build.Flows, "propose", temporal, github, "7")
	ends(t, code, 0, out, "::notice::Built: "+pullRequest, "::warning::the design wasn't recorded", recordingURL)
}

// Scenario: The request was refused (spec change-writing).
func TestTheRequestWasRefused(t *testing.T) {
	f := &fakeGitHub{recording: `{"asked": false, "why": "GitHub answered 404 Not Found: Not Found"}`}
	got, err := runPropose(t, f)
	if err != nil || got.PullRequest != pullRequest || !strings.Contains(got.NoRecording, "Not Found") || f.starlingReads != 0 {
		t.Errorf("got %+v, %v after %d looks; want a warning with the message and no wait", got, err, f.starlingReads)
	}
}

// Scenario: No run shows up (spec change-writing), both cases.
func TestNoRunShowsUp(t *testing.T) {
	for name, runs := range map[string][]map[string]any{
		"no run":          nil,
		"it hasn't ended": {recordingRun(9, "loom-e2e#7", soon(), "in_progress", "")},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{recording: asked, starling: runs}
			got, err := runPropose(t, f)
			if err != nil || got.PullRequest != pullRequest || got.Recording != "" || !strings.Contains(got.NoRecording, "30 minutes") {
				t.Errorf("got %+v, %v; want a success with a warning that says so", got, err)
			}
			if runs != nil && !strings.Contains(got.NoRecording, recordingURL) {
				t.Errorf("the warning %q lacks the run", got.NoRecording)
			}
			if f.starlingReads < 50 || f.starlingReads > 70 {
				t.Errorf("looked %d times, want about every 30 seconds for 30 minutes", f.starlingReads)
			}
		})
	}
}

// Scenario: No run shows up (spec change-writing), case: GitHub refuses every look, so the warning says that instead.
func TestTheRecordingsCantBeListed(t *testing.T) {
	f := &fakeGitHub{recording: asked, starlingRefuse: "API rate limit exceeded"}
	got, err := runPropose(t, f)
	if err != nil || got.PullRequest != pullRequest || !strings.Contains(got.NoRecording, "API rate limit exceeded") || strings.Contains(got.NoRecording, "no run") {
		t.Errorf("got %+v, %v; want a success with GitHub's message in the warning", got, err)
	}
}

// Scenario: The design is recorded (spec change-writing), case: no job ran the flow until the time was up.
func TestTheRecordingEndsWhileNoJobRuns(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "completed", "success")}}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	got, err := runPropose(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		env.OnActivity("Wait for the recording", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(
			func(ctx context.Context, c build.Change, since time.Time, limit time.Duration) (build.Recording, error) {
				if limit > 0 {
					return build.Recording{}, temporal.NewTimeoutError(enums.TIMEOUT_TYPE_SCHEDULE_TO_CLOSE, nil)
				}
				return activities(server).Recorded(ctx, c, since, limit)
			})
	})
	if err != nil || got.Recording != recordingPage || got.NoRecording != "" || f.starlingReads != 1 {
		t.Errorf("got %+v, %v after %d looks; want the page, by one more look", got, err, f.starlingReads)
	}
}

// Scenario: An earlier recording of the same Task (spec change-writing).
func TestAnEarlierRecordingIsNotTaken(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(5, "loom-e2e#7", before(), "completed", "success")}}
	got, err := runPropose(t, f)
	if err != nil || got.Recording != "" || !strings.Contains(got.NoRecording, "no run") {
		t.Errorf("got %+v, %v; want that the older run isn't taken", got, err)
	}
}

// Scenario: Nothing to record (spec change-writing).
func TestNothingToRecord(t *testing.T) {
	f := &fakeGitHub{}
	got, err := runPropose(t, f)
	if err != nil || !reflect.DeepEqual(got, build.Built{Run: runURL(101), PullRequest: pullRequest}) || f.starlingReads != 0 {
		t.Errorf("got %+v, %v after %d looks; want the links alone", got, err, f.starlingReads)
	}
}

// Scenario: The flow is cancelled while it waits (spec change-writing).
func TestCancelledWhileTheDesignIsRecorded(t *testing.T) {
	f := &fakeGitHub{recording: asked, starling: []map[string]any{recordingRun(9, "loom-e2e#7", soon(), "in_progress", "")}}
	_, err := runPropose(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.onStarling = func() {
			if f.starlingReads == 3 {
				env.CancelWorkflow()
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	if !temporal.IsCanceledError(err) || f.cancels != 0 || f.starling[0]["status"] != "in_progress" {
		t.Errorf("got %v with %d cancels, want cancelled and the recording left to go on", err, f.cancels)
	}
}
