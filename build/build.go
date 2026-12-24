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
	"strings"
	"time"

	"go.temporal.io/sdk/activity"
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
	Pull   int    `json:",omitempty"` // the pull request the step works on, if there is one
	Link   string `json:",omitempty"` // where that pull request is
}

// The names by which Temporal shows what a build does. They are in plain words, since they are what someone reads
// who doesn't know the code: no function's name, and not the word "step".
const (
	startType = "Start the GitHub run"
	findType  = "Look for the GitHub run"
	stopType  = "Stop the GitHub run"
	pullType  = "Find the pull request"
	countType = "Count the review's findings"
)

// steps are the steps that a flow runs. Each is waited for by an Activity that has its name, capitalised.
var steps = []string{"implement", "review", "propose"}

// typeOfStep is the name of the Activity that lasts as long as the step's run.
func typeOfStep(name string) string { return strings.ToUpper(name[:1]) + name[1:] }

// summaryLimit is how many bytes Temporal keeps of an Activity's summary.
const summaryLimit = 200

// link gives text as a Markdown link, or as it is when the link doesn't fit in a summary.
func link(text, url string) string {
	if l := "[" + text + "](" + url + ")"; len(l) <= summaryLimit {
		return l
	}
	if len(text) > summaryLimit {
		text = strings.ToValidUTF8(text[:summaryLimit], "")
	}
	return text
}

// about is what the bar that starts the step's run says: what the run works on, linked.
func (s Step) about() string {
	if s.Pull > 0 {
		return link(fmt.Sprintf("%s %s PR %d", s.Name, s.Change.Repository, s.Pull), s.Link)
	}
	return link(s.title(), fmt.Sprintf("https://github.com/tunnel49/%s/issues/%d", s.Change.Repository, s.Change.Issue))
}

// running is what the bar that lasts as long as the step's run says: the change, with a link to the run.
func (s Step) running(id int64) string { return link(s.Change.String()+", GitHub run", runURL(id)) }

func runURL(id int64) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom/actions/runs/%d", id)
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
var reviewed = []string{"loom", "loom-e2e"}

// BuildChange builds one change, has it reviewed and gives what came of it. Once there is a pull request, nothing
// but being cancelled makes it fail.
func BuildChange(ctx workflow.Context, c Change) (Built, error) {
	implement, err := runStep(ctx, Step{Name: "implement", Change: c}, 2*time.Hour, "")
	if err != nil {
		return Built{}, err
	}
	built := Built{Run: implement.URL}
	var pr PullRequest
	reading := every(ctx, 15*time.Second, 2*time.Minute)
	if err := workflow.ExecuteActivity(reading, pullType, implement.ID).Get(ctx, &pr); err != nil {
		return built.without(ctx, "the pull request can't be read from the step's run", err)
	}
	built.PullRequest = pr.url()
	if !slices.Contains(reviewed, c.Repository) {
		return built, nil
	}
	review, err := runStep(ctx, Step{Name: "review", Change: c, Commit: pr.Commit, Pull: pr.Number, Link: pr.url()}, reviewLimit,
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
	var c Count
	reading := every(ctx, 15*time.Second, 2*time.Minute)
	err := workflow.ExecuteActivity(reading, countType, id).Get(ctx, &c)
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
	workflow.SetCurrentDetails(ctx, fmt.Sprintf("%sThe step %s runs: [its run](%s).", sofar, s.Name, runURL(id)))
	r, err := follow(ctx, s, id, limit)
	if err != nil {
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.Type() == stepFailed {
			return run{}, err // the run has ended: there is nothing to stop
		}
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
	return r, nil
}

// stepFailed is the type of the error when the step's run has ended without success.
const stepFailed = "StepFailed"

// start starts the step's run, once, and gives its ID. When GitHub's answer doesn't come, the run may
// have been started all the same, so it looks for that run and never starts another.
func start(ctx workflow.Context, s Step) (int64, error) {
	var id int64
	// GitHub gives whole seconds, and its clock isn't Temporal's.
	since := workflow.Now(ctx).Add(-10 * time.Second)
	once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	err := workflow.ExecuteActivity(labelled(once, s.about()), startType, s).Get(ctx, &id)
	var app *temporal.ApplicationError
	if err == nil || errors.As(err, &app) && app.Type() == refused {
		return id, err
	}
	look := every(ctx, 15*time.Second, 5*time.Minute)
	if notFound := workflow.ExecuteActivity(labelled(look, s.title()), findType, s, since).Get(ctx, &id); notFound != nil {
		return 0, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the step may have been started, but no run of it showed up in 5 minutes: %s; %s",
			Reason(err), Reason(notFound)), "StepLost", nil)
	}
	return id, nil
}

// follow waits until the step's run has ended, in a single try, and gives it. The Activity fails when the run
// didn't succeed, so that Temporal shows its bar as failed. Only a lost job makes it try again, which Temporal notices
// by the heartbeats.
func follow(ctx workflow.Context, s Step, id int64, limit time.Duration) (run, error) {
	var r run
	waiting := labelled(single(ctx, limit), s.running(id))
	err := workflow.ExecuteActivity(waiting, typeOfStep(s.Name), id).Get(ctx, &r)
	return r, err
}

// stop stops the step's run and waits until it has ended, which isn't a failure of the step.
func stop(ctx workflow.Context, s Step, id int64) error {
	return workflow.ExecuteActivity(labelled(single(ctx, 10*time.Minute), s.title()), stopType, id).Get(ctx, nil)
}

// heartbeat is how often an Activity that waits tells Temporal that it lives. Temporal bills each one that reaches it.
const heartbeat = 30 * time.Second

// single has an Activity that waits last up to limit within one try. It is tried again only when its job is lost.
func single(ctx workflow.Context, limit time.Duration) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout:    limit,
		ScheduleToCloseTimeout: limit,
		HeartbeatTimeout:       4 * heartbeat,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: 15 * time.Second, BackoffCoefficient: 1,
			MaximumAttempts: 100, NonRetryableErrorTypes: []string{stepFailed}}, // unset, Temporal's test environment stops at 10
	})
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
type Activities struct {
	GitHub GitHub
	Clock  Clock // the time that waiting is measured by; the real one when empty
}

// Clock is time as an Activity that waits sees it, which a test can replace.
type Clock struct {
	Now   func() time.Time
	Sleep func(context.Context, time.Duration) error
}

func (c Clock) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

func (c Clock) sleep(ctx context.Context, d time.Duration) error {
	if c.Sleep != nil {
		return c.Sleep(ctx, d)
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// registry is where Activities are registered: a Worker, or Temporal's test environment.
type registry interface {
	RegisterActivityWithOptions(a any, options activity.RegisterOptions)
}

// Register registers the Activities under the names that Temporal's page shows.
func (a *Activities) Register(r registry) {
	named := func(f any, name string) { r.RegisterActivityWithOptions(f, activity.RegisterOptions{Name: name}) }
	named(a.StartStep, startType)
	named(a.FindStep, findType)
	named(a.StopStep, stopType)
	named(a.OpenedPullRequest, pullType)
	named(a.ReviewCount, countType)
	for _, name := range steps {
		named(a.StepResult, typeOfStep(name))
	}
}

// wait calls try every 30 seconds until it says it is done, and tells Temporal that it lives. What try gives when it
// isn't done is only tried again, and an error goes to the job's log.
func (a *Activities) wait(ctx context.Context, try func() (done bool, err error)) error {
	var last time.Time
	for {
		if now := a.Clock.now(); last.IsZero() || now.Sub(last) >= heartbeat {
			activity.RecordHeartbeat(ctx)
			last = now
		}
		done, err := try()
		if done {
			return err
		}
		var answer *badAnswer
		if err != nil && !(errors.As(err, &answer) && answer.status == 404) { // a 404 comes for a moment after GitHub has started a run
			activity.GetLogger(ctx).Warn("Trying again in 30 seconds", "Error", err)
		}
		if err := a.Clock.sleep(ctx, heartbeat); err != nil {
			return err
		}
	}
}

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

// StepResult waits until the step's run has ended and gives it. It fails when the run didn't succeed, with the job that
// failed and its message.
func (a *Activities) StepResult(ctx context.Context, id int64) (run, error) {
	var r run
	err := a.wait(ctx, func() (bool, error) {
		var err error
		if r, err = a.GitHub.read(ctx, id); err != nil || r.Status != "completed" {
			return false, err
		}
		return true, a.conclude(ctx, r)
	})
	return r, err
}

// conclude gives the error that a run which has ended carries, if it didn't succeed.
func (a *Activities) conclude(ctx context.Context, r run) error {
	if r.Conclusion == "success" {
		return nil
	}
	text := fmt.Sprintf("the step ended as %s: %s", r.Conclusion, r.URL)
	if r.Conclusion == "failure" {
		if job, message, err := a.GitHub.reason(ctx, r.ID); err != nil {
			text += "; the reason couldn't be read: " + err.Error()
		} else {
			text += fmt.Sprintf("; its job %s failed: %s", job, message)
		}
	}
	// Benign: a step that failed is no failure of the Worker's, so the SDK doesn't log it. The build says it.
	return temporal.NewApplicationErrorWithOptions(text, stepFailed,
		temporal.ApplicationErrorOptions{NonRetryable: true, Category: temporal.ApplicationErrorCategoryBenign})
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

// StopStep asks GitHub to cancel the step's run and waits until it has ended, however it did.
func (a *Activities) StopStep(ctx context.Context, id int64) error {
	cancelled := false
	return a.wait(ctx, func() (bool, error) {
		if !cancelled {
			err := a.GitHub.cancel(ctx, id)
			var answer *badAnswer
			if err != nil && !(errors.As(err, &answer) && answer.status == 409) { // 409: it has already ended
				return false, err
			}
			cancelled = true
		}
		r, err := a.GitHub.read(ctx, id)
		return err == nil && r.Status == "completed", err
	})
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
