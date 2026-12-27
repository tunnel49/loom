package build

import (
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// recordLimit is how long the step record may take.
const recordLimit = 2 * time.Hour

// RecordDecision runs the step record on an issue and gives links to its run and to the pull request it opened. It runs
// no other step. It fails when the step doesn't succeed, which is how the agent's writing nothing shows.
func RecordDecision(ctx workflow.Context, c Change) (Built, error) {
	return traced(recordDecision, "record")(ctx, c)
}

func recordDecision(ctx workflow.Context, c Change) (Built, error) {
	step, err := runStep(ctx, Step{Name: "record", Change: c}, recordLimit, "")
	if err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		text := "no record was written: " + Reason(err)
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.Type() == "StepFailed" {
			text += "; the log of its job `act` has the agent's reason"
		}
		return Built{}, temporal.NewNonRetryableApplicationError(text, "NoRecord", nil)
	}
	built := Built{Run: step.URL}
	var a *Activities
	var pr PullRequest
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read which pull request was opened")
	err = workflow.ExecuteActivity(reading, a.OpenedPullRequest, step.ID).Get(ctx, &pr)
	if err == nil {
		trackerOf(ctx).opened(step.ID, pr)
	}
	trackerOf(ctx).flush(ctx)
	if err != nil {
		return built.without(ctx, "there is no link to the record's pull request, since it can't be read from the step's run", err)
	}
	built.PullRequest = pr.url()
	return built, nil
}
