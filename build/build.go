// Package build is the Temporal workflow that builds one change: it runs the step `implement` in the
// sandbox (.github/workflows/sandbox.yaml) on the change's issue and follows it to its end.
package build

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Change is what a build works on: an issue of a repository, by its name in tunnel49.
type Change struct {
	Repository string
	Issue      int
}

// BuildChange builds one change and gives the link to its step's run.
func BuildChange(ctx workflow.Context, c Change) (string, error) {
	// A step doesn't outlive its build: these go on when the build is cancelled.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	id, err := start(uncancelled, c)
	if err != nil {
		return "", err
	}
	const limit = 2 * time.Hour
	r, err := follow(ctx, id, limit)
	if err != nil {
		if !temporal.IsCanceledError(err) {
			err = temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("the step took longer than %s and was stopped: %s", limit, Reason(err)), "TookTooLong", nil)
		}
		if stopErr := stop(uncancelled, id); stopErr != nil {
			return "", temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("%s; stopping it failed: %s", Reason(err), Reason(stopErr)), "StillRunning", nil)
		}
		return "", err
	}
	if r.Conclusion != "success" {
		return "", temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("the step ended as %s: %s", r.Conclusion, r.URL), "StepFailed", nil)
	}
	return r.URL, nil
}

// start starts the step's run, once, and gives its ID. When GitHub's answer doesn't come, the run may
// have been started all the same, so it looks for that run and never starts another.
func start(ctx workflow.Context, c Change) (int64, error) {
	var a *Activities
	var id int64
	// GitHub gives whole seconds, and its clock isn't Temporal's.
	since := workflow.Now(ctx).Add(-10 * time.Second)
	once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	err := workflow.ExecuteActivity(once, a.StartStep, c).Get(ctx, &id)
	var app *temporal.ApplicationError
	if err == nil || errors.As(err, &app) && app.Type() == refused {
		return id, err
	}
	look := every(ctx, 15*time.Second, 5*time.Minute)
	if notFound := workflow.ExecuteActivity(look, a.FindStep, c, since).Get(ctx, &id); notFound != nil {
		return 0, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the step may have been started, but no run of it showed up in 5 minutes: %s; %s",
			Reason(err), Reason(notFound)), "StepLost", nil)
	}
	return id, nil
}

// follow waits until the step's run has ended and gives it.
func follow(ctx workflow.Context, id int64, limit time.Duration) (run, error) {
	var a *Activities
	var r run
	err := workflow.ExecuteActivity(every(ctx, 30*time.Second, limit), a.StepResult, id).Get(ctx, &r)
	return r, err
}

// stop stops the step's run and waits until it has ended.
func stop(ctx workflow.Context, id int64) error {
	var a *Activities
	if err := workflow.ExecuteActivity(every(ctx, 30*time.Second, 10*time.Minute), a.StopStep, id).Get(ctx, nil); err != nil {
		return err
	}
	_, err := follow(ctx, id, 10*time.Minute)
	return err
}

// every has an Activity tried until it succeeds or the limit has passed. No Worker is needed between
// two attempts, and they don't add to the workflow's history.
func every(ctx workflow.Context, interval, limit time.Duration) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout:    30 * time.Second,
		ScheduleToCloseTimeout: limit,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: interval, BackoffCoefficient: 1,
			MaximumAttempts: int32(limit/interval) + 1}, // unset, Temporal's test environment stops at 10
	})
}

// Activities are what a build does outside Temporal.
type Activities struct{ GitHub GitHub }

// StartStep starts the step's run and gives its ID.
func (a *Activities) StartStep(ctx context.Context, c Change) (int64, error) {
	id, err := a.GitHub.start(ctx, map[string]string{
		"step": "implement", "repository": c.Repository, "issue": strconv.Itoa(c.Issue)})
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status/100 == 4 {
		return 0, temporal.NewNonRetryableApplicationError(err.Error(), refused, nil)
	}
	return id, err
}

// refused is the type of the error when GitHub has said that it didn't start the step.
const refused = "Refused"

// FindStep gives the ID of the step's run that was started since, and fails until GitHub lists it.
func (a *Activities) FindStep(ctx context.Context, c Change, since time.Time) (int64, error) {
	runs, err := a.GitHub.list(ctx)
	if err != nil {
		return 0, err
	}
	title := fmt.Sprintf("implement %s#%d", c.Repository, c.Issue) // sandbox.yaml's run-name
	for _, r := range runs {
		if r.Title == title && !r.Created.Before(since) {
			return r.ID, nil
		}
	}
	return 0, fmt.Errorf("GitHub lists no new run titled %q", title)
}

// StepResult gives the step's run once it has ended, and fails until then.
func (a *Activities) StepResult(ctx context.Context, id int64) (run, error) {
	r, err := a.GitHub.read(ctx, id)
	var answer *badAnswer
	switch {
	case errors.As(err, &answer) && answer.status == 404: // for a moment after GitHub has started it
		return r, notEnded(err.Error())
	case err == nil && r.Status != "completed":
		return r, notEnded("the step hasn't ended: " + r.URL)
	}
	return r, err
}

// notEnded is an error that the SDK doesn't log as a failure.
func notEnded(why string) error {
	return temporal.NewApplicationErrorWithOptions(why, "NotEnded",
		temporal.ApplicationErrorOptions{Category: temporal.ApplicationErrorCategoryBenign})
}

// StopStep asks GitHub to cancel the step's run.
func (a *Activities) StopStep(ctx context.Context, id int64) error {
	err := a.GitHub.cancel(ctx, id)
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status == 409 { // it has already ended
		return nil
	}
	return err
}

// Reason gives what a build's error says, without what Temporal puts around it.
func Reason(err error) string {
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		return app.Message()
	}
	if temporal.IsCanceledError(err) {
		return "the build was cancelled"
	}
	return err.Error()
}
