package build

import (
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// proposeLimit is how long the step propose may take.
const proposeLimit = 2 * time.Hour

// ProposeChange runs the step propose on a Task and gives links to its run and to the pull request it opened. It runs
// no other step. It fails when the step doesn't succeed, which is how the agent's writing nothing shows.
func ProposeChange(ctx workflow.Context, c Change) (Built, error) {
	return traced(func(ctx workflow.Context, c Change) (Built, error) {
		if err := checkAuthor(ctx, c); err != nil {
			return Built{}, err
		}
		return proposeChange(ctx, c)
	}, "propose")(ctx, c)
}

func proposeChange(ctx workflow.Context, c Change) (Built, error) {
	step, err := runStep(ctx, Step{Name: "propose", Change: c}, proposeLimit, "")
	if err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		text := "no change was written: " + Reason(err)
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.Type() == "StepFailed" {
			text += "; the log of its job `act` has the agent's reason"
		}
		// Only when the comment can't be written is something added to what the run page says.
		more, err := sayNoDesign(ctx, c, step)
		if err != nil {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(text+more, "NoChange", nil)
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
		return built.without(ctx, "there is no link to the change's pull request, since it can't be read from the step's run", err)
	}
	built.PullRequest = pr.url()
	return built.recorded(ctx, c, step)
}
