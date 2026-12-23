// Package build is the Temporal workflow that builds one change: it runs the step `implement` in the
// sandbox (.github/workflows/sandbox.yaml) on the change's issue, then the step `review` on the commit that came of
// it, and follows each to its end.
package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Change is what a flow works on: an issue of a repository, by its name in tunnel49, and for the flow
// `review` the commit of that repository to review. The commit is empty for a build.
type Change struct {
	Repository string
	Issue      int
	Commit     string `json:",omitempty"`
}

func (c Change) String() string { return fmt.Sprintf("%s#%d", c.Repository, c.Issue) }

// Step is a run of the sandbox: a step's name, the change it is for and, when it isn't the latest on the
// repository's main, the commit it works on.
type Step struct {
	Name   string
	Change Change
	Commit string
}

// title is the title of the step's run: sandbox.yaml's run-name.
func (s Step) title() string { return s.Name + " " + s.Change.String() }

// Built is what came of a build: links to the runs of its steps and to the pull request, and what the review found.
type Built struct {
	Run         string
	PullRequest string
	Review      string
	Findings    Count
	NoReview    string // why a change that should have been reviewed wasn't, or why there is no link to its pull request
}

// Count is how many findings of a review there are of each weight that asks for something.
type Count struct {
	Block int `json:"block"`
	Soon  int `json:"soon"`
}

// PullRequest is what a run hands on of the pull request it opened (its artifact pull-request).
type PullRequest struct {
	Repository string `json:"repository"` // with its owner
	Number     int    `json:"number"`
	Commit     string `json:"commit"` // the one the run pushed
}

func (p PullRequest) url() string {
	return fmt.Sprintf("https://github.com/%s/pull/%d", p.Repository, p.Number)
}

// reviewed are the repositories whose changes are reviewed. A review's findings are public (loom#169).
var reviewed = []string{"loom-e2e"}

// BuildChange builds one change, has it reviewed and gives what came of it. Once there is a pull request, nothing
// but being cancelled makes it fail.
func BuildChange(ctx workflow.Context, c Change) (Built, error) {
	implement, err := runStep(ctx, Step{Name: "implement", Change: c}, 2*time.Hour, "")
	if err != nil {
		return Built{}, err
	}
	built := Built{Run: implement.URL}
	var a *Activities
	var pr PullRequest
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read which pull request was opened")
	if err := workflow.ExecuteActivity(reading, a.OpenedPullRequest, implement.ID).Get(ctx, &pr); err != nil {
		return built.without(ctx, "the pull request can't be read from the step's run", err)
	}
	built.PullRequest = pr.url()
	if !slices.Contains(reviewed, c.Repository) {
		return built, nil
	}
	review, err := runStep(ctx, Step{Name: "review", Change: c, Commit: pr.Commit}, reviewLimit,
		fmt.Sprintf("[Pull request %d](%s) is open. ", pr.Number, pr.url()))
	if err != nil {
		return built.without(ctx, "the change isn't reviewed", err)
	}
	built.Review = review.URL
	if built.Findings, err = findings(ctx, review.ID); err != nil {
		return built.without(ctx, "what the review found can't be read", err)
	}
	return built, nil
}

// findings reads what the review of a run found.
func findings(ctx workflow.Context, id int64) (Count, error) {
	var a *Activities
	var c Count
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read what the review found")
	err := workflow.ExecuteActivity(reading, a.ReviewCount, id).Get(ctx, &c)
	return c, err
}

// reviewLimit is how long a review may take.
const reviewLimit = 30 * time.Minute

// ReviewCommit has a commit that exists reviewed for an issue, by the review that a build runs. It writes no code and
// opens no pull request. What the review finds doesn't make it fail.
func ReviewCommit(ctx workflow.Context, c Change) (Built, error) {
	switch {
	case c.Commit == "":
		return Built{}, temporal.NewNonRetryableApplicationError("the flow review needs a commit, and none is given", "NoCommit", nil)
	case !slices.Contains(reviewed, c.Repository):
		return Built{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("%s's changes aren't reviewed", c.Repository), "NotReviewed", nil)
	}
	review, err := runStep(ctx, Step{Name: "review", Change: c, Commit: c.Commit}, reviewLimit, "")
	if err != nil {
		return Built{}, err
	}
	count, err := findings(ctx, review.ID)
	if err != nil {
		if ctx.Err() != nil {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("what the review found can't be read: %s: %s", Reason(err), review.URL), "ReviewUnread", nil)
	}
	return Built{Run: review.URL, Review: review.URL, Findings: count}, nil
}

// without gives a build that goes without what failed, unless it failed because the build was cancelled.
func (b Built) without(ctx workflow.Context, what string, err error) (Built, error) {
	if ctx.Err() != nil {
		return Built{}, err
	}
	b.NoReview = what + ": " + Reason(err)
	return b, nil
}

// labelled gives the Activities of ctx a summary, which Temporal's page shows in the build's timeline.
func labelled(ctx workflow.Context, summary string) workflow.Context {
	options := workflow.GetActivityOptions(ctx)
	options.Summary = summary
	return workflow.WithActivityOptions(ctx, options)
}

// runStep runs a step and gives its run once it has succeeded. Temporal's page says so meanwhile, after sofar.
func runStep(ctx workflow.Context, s Step, limit time.Duration, sofar string) (run, error) {
	// A step doesn't outlive its build: these go on when the build is cancelled.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	workflow.SetCurrentDetails(ctx, sofar+"Starting the step "+s.Name+".")
	id, err := start(uncancelled, s)
	if err != nil {
		return run{}, err
	}
	workflow.SetCurrentDetails(ctx, fmt.Sprintf("%sThe step %s runs: [its run](https://github.com/tunnel49/loom/actions/runs/%d).", sofar, s.Name, id))
	r, err := follow(ctx, s, id, limit)
	if err != nil {
		if !temporal.IsCanceledError(err) {
			err = temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("the step took longer than %s and was stopped: %s", limit, Reason(err)), "TookTooLong", nil)
		}
		if stopErr := stop(uncancelled, s, id); stopErr != nil {
			return run{}, temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("%s; stopping it failed: %s", Reason(err), Reason(stopErr)), "StillRunning", nil)
		}
		return run{}, err
	}
	if r.Conclusion != "success" {
		return run{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("the step ended as %s: %s", r.Conclusion, r.URL), "StepFailed", nil)
	}
	return r, nil
}

// start starts the step's run, once, and gives its ID. When GitHub's answer doesn't come, the run may
// have been started all the same, so it looks for that run and never starts another.
func start(ctx workflow.Context, s Step) (int64, error) {
	var a *Activities
	var id int64
	// GitHub gives whole seconds, and its clock isn't Temporal's.
	since := workflow.Now(ctx).Add(-10 * time.Second)
	once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	err := workflow.ExecuteActivity(labelled(once, "Start "+s.title()), a.StartStep, s).Get(ctx, &id)
	var app *temporal.ApplicationError
	if err == nil || errors.As(err, &app) && app.Type() == refused {
		return id, err
	}
	look := every(ctx, 15*time.Second, 5*time.Minute)
	if notFound := workflow.ExecuteActivity(labelled(look, "Look for the run of "+s.title()), a.FindStep, s, since).Get(ctx, &id); notFound != nil {
		return 0, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the step may have been started, but no run of it showed up in 5 minutes: %s; %s",
			Reason(err), Reason(notFound)), "StepLost", nil)
	}
	return id, nil
}

// follow waits until the step's run has ended and gives it.
func follow(ctx workflow.Context, s Step, id int64, limit time.Duration) (run, error) {
	var a *Activities
	var r run
	waiting := labelled(every(ctx, 30*time.Second, limit), "Wait for "+s.title())
	err := workflow.ExecuteActivity(waiting, a.StepResult, id).Get(ctx, &r)
	return r, err
}

// stop stops the step's run and waits until it has ended.
func stop(ctx workflow.Context, s Step, id int64) error {
	var a *Activities
	if err := workflow.ExecuteActivity(labelled(every(ctx, 30*time.Second, 10*time.Minute), "Stop "+s.title()), a.StopStep, id).Get(ctx, nil); err != nil {
		return err
	}
	_, err := follow(ctx, s, id, 10*time.Minute)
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
func (a *Activities) StartStep(ctx context.Context, s Step) (int64, error) {
	inputs := map[string]string{"step": s.Name, "repository": s.Change.Repository, "issue": strconv.Itoa(s.Change.Issue)}
	if s.Commit != "" {
		inputs["commit"] = s.Commit
	}
	id, err := a.GitHub.start(ctx, inputs)
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status/100 == 4 {
		return 0, temporal.NewNonRetryableApplicationError(err.Error(), refused, nil)
	}
	return id, err
}

// refused is the type of the error when GitHub has said that it didn't start the step.
const refused = "Refused"

// FindStep gives the ID of the step's run that was started since, and fails until GitHub lists it.
func (a *Activities) FindStep(ctx context.Context, s Step, since time.Time) (int64, error) {
	runs, err := a.GitHub.list(ctx)
	if err != nil {
		return 0, err
	}
	for _, r := range runs {
		if r.Title == s.title() && !r.Created.Before(since) {
			return r.ID, nil
		}
	}
	return 0, fmt.Errorf("GitHub lists no new run titled %q", s.title())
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

// OpenedPullRequest gives the pull request that a run opened.
func (a *Activities) OpenedPullRequest(ctx context.Context, id int64) (PullRequest, error) {
	var pr PullRequest
	data, err := a.GitHub.artifact(ctx, id, "pull-request", "pull-request.json")
	if err == nil {
		err = json.Unmarshal(data, &pr)
	}
	return pr, err
}

// ReviewCount gives how many findings the review of a run has.
func (a *Activities) ReviewCount(ctx context.Context, id int64) (Count, error) {
	var c Count
	data, err := a.GitHub.artifact(ctx, id, "review", "review.json")
	if err == nil {
		err = json.Unmarshal(data, &c)
	}
	return c, err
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
