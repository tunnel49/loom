package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// The Activities that follow a recording of a design, by the names that Temporal's page shows.
const (
	askedType    = "Read whether a recording was asked for"
	recordedType = "Wait for the recording"
	commentType  = "Comment the page on the Task"
)

// recordingLimit is how long the flow waits for the run that records a design.
const recordingLimit = 30 * time.Minute

// recordingRepository is where designs are recorded.
const recordingRepository = "tunnel49/starling"

// Asked is what the step's run says of its request that a design is recorded (its file recording.json).
type Asked struct {
	Asked bool   `json:"asked"`
	Why   string `json:"why"` // GitHub's message, when the request failed
	// Given is false when the run says nothing: no recording was asked for.
	Given bool `json:"given"`
}

// Recording is what came of the run that records a design, as far as the flow saw.
type Recording struct {
	Run   string // the run's address; empty when none showed up
	Ended bool
	Done  string // how it ended
	Why   string // why the last look at GitHub failed, if it did
}

// pageOf is where the recording of the Task's design is played.
func pageOf(c Change) string {
	return fmt.Sprintf("https://tunnel49.github.io/starling/%s-%d.html", c.Repository, c.Issue)
}

// recorded follows the recording of the design that the step run asked for, if it did, and says on the build what came
// of it. Nothing but being cancelled makes it fail, and a recording that goes on is left to go on.
func (b Built) recorded(ctx workflow.Context, c Change, step run) (Built, error) {
	var asked Asked
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read whether a recording was asked for")
	if err := workflow.ExecuteActivity(reading, askedType, step.ID).Get(ctx, &asked); err != nil {
		if ctx.Err() != nil {
			return Built{}, err
		}
		b.NoRecording = "it can't be told whether the design was recorded: " + Reason(err)
		return b, nil
	}
	switch {
	case !asked.Given:
		return b, nil
	case !asked.Asked:
		b.NoRecording = "the design wasn't recorded: the request to " + recordingRepository + " failed: " + asked.Why
		return b, nil
	}
	summary := link("Recording of "+c.String(), pageOf(c))
	workflow.SetCurrentDetails(ctx, fmt.Sprintf("The design is recorded: [the page](%s) will be there.", pageOf(c)))
	var r Recording
	err := workflow.ExecuteActivity(labelled(single(ctx, recordingLimit+time.Minute), summary), recordedType, c, step.Created, recordingLimit).Get(ctx, &r)
	var late *temporal.TimeoutError
	if errors.As(err, &late) && ctx.Err() == nil {
		// The time also passes while no job runs the flow, so the recording may be there: one more look.
		err = workflow.ExecuteActivity(labelled(single(ctx, 2*time.Minute), summary), recordedType, c, step.Created, time.Duration(0)).Get(ctx, &r)
	}
	if err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		b.NoRecording = "it can't be told whether the design was recorded: " + Reason(err)
		return b, nil
	}
	switch {
	case r.Why != "" && !r.Ended:
		b.NoRecording = strings.TrimSpace(fmt.Sprintf("it can't be told whether the design was recorded: after %d minutes the last look at the runs of %s failed: %s %s",
			int(recordingLimit.Minutes()), recordingRepository, r.Why, r.Run))
	case r.Run == "":
		b.NoRecording = fmt.Sprintf("the design wasn't recorded: after %d minutes there is no run of %s for it", int(recordingLimit.Minutes()), recordingRepository)
	case !r.Ended:
		b.NoRecording = fmt.Sprintf("the design wasn't recorded: after %d minutes its run hasn't ended: %s", int(recordingLimit.Minutes()), r.Run)
	case r.Done != "success":
		b.NoRecording = fmt.Sprintf("the design wasn't recorded: its run ended as %s: %s", r.Done, r.Run)
	default:
		b.Recording = pageOf(c)
		return b.commented(ctx, c)
	}
	return b, nil
}

// commented has the page of the recorded design linked in a comment on the Task's issue, which only a Task in loom has.
// Why it can't is a warning on the build; nothing but being cancelled makes it fail.
func (b Built) commented(ctx workflow.Context, c Change) (Built, error) {
	if c.Repository != "loom" {
		return b, nil
	}
	var why string
	err := workflow.ExecuteActivity(labelled(single(ctx, 5*time.Minute), "Comment the page on "+c.String()), commentType, c, b.PullRequest).Get(ctx, &why)
	if err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		why = Reason(err)
	}
	if why != "" {
		b.NoComment = "the page of the design isn't linked on the Task's issue: " + why
	}
	return b, nil
}

// commentMark is in the comment that the flow makes, and in no one else's: a person who writes the page's address
// doesn't make the flow's comment unneeded.
const commentMark = "<!-- loom: the page of the recorded design -->"

// CommentPage comments the page of the recorded design of c, a Task in loom, on its issue, unless the flow's comment
// with that address is there already. It leaves the issue's title and text. It gives GitHub's message when GitHub refuses,
// and fails when GitHub doesn't answer as it should, so that Temporal tries again: then it looks for the comment first.
func (a *Activities) CommentPage(ctx context.Context, c Change, pullRequest string) (string, error) {
	issue := fmt.Sprintf("/repos/%s/issues/%d/comments", a.GitHub.Repository, c.Issue)
	page := pageOf(c)
	for n := 1; ; n++ {
		var comments []struct {
			Body string `json:"body"`
		}
		if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("%s?per_page=100&page=%d", issue, n), nil, &comments); err != nil {
			return refusal(err)
		}
		for _, m := range comments {
			if strings.Contains(m.Body, commentMark) && strings.Contains(m.Body, page) {
				return "", nil
			}
		}
		if len(comments) < 100 {
			break
		}
	}
	body := fmt.Sprintf("The design is recorded: listen to it at %s\n\nIt is in %s.\n\n%s", page, pullRequest, commentMark)
	if err := a.GitHub.call(ctx, "POST", issue, map[string]string{"body": body}, nil); err != nil {
		return refusal(err)
	}
	return "", nil
}

// refusal gives GitHub's message when err is that it refused, and err itself when another try can go better.
func refusal(err error) (string, error) {
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status/100 == 4 {
		return err.Error(), nil
	}
	return "", err
}

// AskedRecording reads what the run of a step says of the recording. A run that says nothing asked for none.
func (a *Activities) AskedRecording(ctx context.Context, id int64) (Asked, error) {
	var asked Asked
	data, err := a.GitHub.artifact(ctx, id, "pull-request", "recording.json")
	if errors.Is(err, fs.ErrNotExist) {
		return Asked{}, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &asked)
	}
	asked.Given = err == nil
	return asked, err
}

// Recorded waits for the run of tunnel49/starling that records the design of c, which was created after since, for up to
// limit. It gives the run it found, if any, and how it stands.
func (a *Activities) Recorded(ctx context.Context, c Change, since time.Time, limit time.Duration) (Recording, error) {
	title := c.String()
	began := a.Clock.now()
	var found Recording
	err := a.wait(ctx, func() (bool, error) {
		runs, err := a.GitHub.listRecordings(ctx, recordingRepository)
		found.Why = ""
		if err != nil {
			found.Why = err.Error()
		} else {
			for _, r := range runs {
				if r.Title == title && !r.Created.Before(since) {
					found = Recording{Run: r.URL, Ended: r.Status == "completed", Done: r.Conclusion}
					break
				}
			}
		}
		if found.Ended || a.Clock.now().Sub(began) >= limit {
			return true, nil
		}
		return false, err
	})
	return found, err
}
