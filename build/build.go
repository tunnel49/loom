// Package build is the Temporal workflow that builds one change: it runs the step `implement` in the
// sandbox (.github/workflows/sandbox.yaml) on the change's issue, then every step whose definition has findings as its
// result (the reviewers) on the commit that came of it, all at once, and follows each to its end.
package build

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gopkg.in/yaml.v3"
)

// Change is what a flow works on: an issue of a repository, by its name in tunnel49, and for the flow
// `review` the commit of that repository to review. The commit is empty for a build.
type Change struct {
	Repository string
	Issue      int
	Commit     string `json:",omitempty"`
	// AskedBy is the login of the person who asked for the flow, empty when nobody is known. It goes into the flow when it starts
	// and stays with it, and it doesn't make it another flow.
	AskedBy string `json:",omitempty"`
	// Workflow is the name of the build workflow that the one who started the flow build or task chose, empty when none was
	// named (spec change-build). It goes into the flow when it starts and stays with it. It isn't in the issue.
	Workflow string `json:",omitempty"`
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
	// Sandbox is the sandbox that the step runs in; none when empty (spec change-build).
	Sandbox string `json:",omitempty"`

	counted bool // a review: the span of its run waits in Grafana's list for the findings to be counted
}

// The names by which Temporal shows what a build does. They are in plain words, since they are what someone reads
// who doesn't know the code: no function's name, and not the word "step".
const (
	startType = "Start the GitHub run"
	findType  = "Look for the GitHub run"
	stopType  = "Stop the GitHub run"
	pullType  = "Find the pull request"
	countType = "Count the review's findings"
	// reviewersType is the Activity that reads which steps review, once in a build.
	reviewersType = "Find the reviewers"
)

// steps are the steps that a flow runs besides the reviewers, which loom's definitions name. Each is waited for by an
// Activity that has its name, capitalised.
var steps = []string{"implement", "propose", "record", "fix", "discuss", "split"}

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

// Built is what came of a build: links to the runs of its steps and to the pull request, and what each reviewer found.
type Built struct {
	Run         string
	PullRequest string
	Reviews     []Review // one for each reviewer, in the order they ran
	Nothing     string   `json:",omitempty"` // why a flow that works on a Task started no step
	NoReview    string   // why a change that should have been reviewed wasn't, or why there is no link to its pull request
	Recording   string   `json:",omitempty"` // the page that plays the design, when it was recorded
	NoRecording string   `json:",omitempty"` // why a design that was to be recorded isn't, with the link to its run if there is one
	NoComment   string   `json:",omitempty"` // why the Task's issue has no comment with the page, when it should have one
	Comment     string   `json:",omitempty"` // the comment that a round of the discussion wrote
	Started     string   `json:",omitempty"` // the run of build.yaml that a round started for the flow task, instead of a step
	Quiet       bool     `json:",omitempty"` // a round's step ran and found nothing that needed an answer
	Tasks       []string `json:",omitempty"` // the Tasks that the flow split filed
	// NothingToFile: the flow split's step ran and handed back no Task and nothing unclear.
	NothingToFile bool `json:",omitempty"`
	// TurnedDown: the flow split's step turned the Story down, and the flow wrote the reason in Comment.
	TurnedDown bool `json:",omitempty"`
}

// Review is what came of one reviewer: its run and what it found, or why it has no result.
type Review struct {
	Name     string
	Run      string `json:",omitempty"`
	Findings Count
	Missing  string `json:",omitempty"` // why there is no result; empty when there is one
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
var reviewed = []string{"loom", "loom-e2e", "dialekt"}

// BuildChange builds one change, has it reviewed and gives what came of it. Once there is a pull request, nothing
// but being cancelled makes it fail.
func BuildChange(ctx workflow.Context, c Change) (Built, error) {
	return traced(func(ctx workflow.Context, c Change) (Built, error) {
		if err := checkAuthor(ctx, c); err != nil {
			return Built{}, err
		}
		return buildChange(ctx, c)
	}, building)(ctx, c)
}

func buildChange(ctx workflow.Context, c Change) (Built, error) {
	sandbox, err := sandboxOf(ctx, c)
	if err != nil {
		return Built{}, err
	}
	implement, err := runStepWaiting(ctx, Step{Name: "implement", Change: c, Sandbox: sandbox}, 2*time.Hour, "")
	if err != nil {
		return Built{}, err
	}
	built := Built{Run: implement.URL}
	var pr PullRequest
	reading := every(ctx, 15*time.Second, 2*time.Minute)
	err = workflow.ExecuteActivity(reading, pullType, implement.ID).Get(ctx, &pr)
	if err == nil {
		trackerOf(ctx).opened(implement.ID, pr)
	}
	trackerOf(ctx).flush(ctx)
	if err != nil {
		return built.without(ctx, "the pull request can't be read from the step's run", err)
	}
	built.PullRequest = pr.url()
	if !slices.Contains(reviewed, c.Repository) {
		return built, nil
	}
	return built.reviewed(ctx, c, pr, sandbox)
}

// reviewed has the commit that a step pushed to the pull request pr reviewed, by every reviewer at once, and
// gives the build with what each found. The reviewers run in sandbox, the one that wrote the commit ran in (none when empty).
// Nothing but being cancelled makes it fail.
func (built Built) reviewed(ctx workflow.Context, c Change, pr PullRequest, sandbox string) (Built, error) {
	names, err := reviewers(ctx)
	if err != nil {
		return built.without(ctx, "the reviewers can't be read", err)
	}
	if len(names) == 0 {
		built.NoReview = "the change isn't reviewed: " + noReviewers
		return built, nil
	}
	reviews, err := reviewAll(ctx, names, func(name string) Step {
		return Step{Name: name, Change: c, Commit: pr.Commit, Pull: pr.Number, Link: pr.url(), Sandbox: sandbox}
	}, fmt.Sprintf("[Pull request %d](%s) is open. ", pr.Number, pr.url()))
	if err != nil {
		return Built{}, err
	}
	built.Reviews = reviews
	return built, nil
}

// reviewAll starts every reviewer at once and ends when the last has ended, with the reviews in the order of the names.
// Only a flow that is cancelled gives an error, once every review has ended.
func reviewAll(ctx workflow.Context, names []string, step func(string) Step, sofar string) ([]Review, error) {
	ctx = workflow.WithValue(ctx, boardKey{}, &board{sofar: sofar, lines: map[string]string{}})
	reviews := make([]Review, len(names))
	errs := make([]error, len(names))
	ended := 0
	for i, name := range names {
		workflow.Go(ctx, func(ctx workflow.Context) {
			defer func() { ended++ }()
			s := step(name)
			s.counted = true
			reviews[i], errs[i] = review(ctx, s, sofar)
		})
	}
	_ = workflow.Await(ctx, func() bool { return ended == len(names) })
	// A cancelled flow stops the wait above, so the reviews are waited for in a context that isn't.
	if ended < len(names) {
		uncancelled, done := workflow.NewDisconnectedContext(ctx)
		defer done()
		_ = workflow.Await(uncancelled, func() bool { return ended == len(names) })
	}
	if err := failure(errs); err != nil {
		return nil, err
	}
	return reviews, nil
}

// failure is the error of the reviews that Temporal gets. Temporal closes a flow as cancelled if the error holds a
// cancellation anywhere, so one that holds a real failure leaves the cancellations out: only those errors are joined.
// If every error only says that the flow was cancelled, it is the first.
func failure(errs []error) error {
	var real []error
	var first error
	for _, err := range errs {
		if err == nil {
			continue
		}
		if first == nil {
			first = err
		}
		if !temporal.IsCanceledError(err) {
			real = append(real, err)
		}
	}
	if len(real) == 0 {
		return first
	}
	return errors.Join(real...)
}

// board is what Temporal's page says of the reviews that run side by side: a line for each that isn't done.
type board struct {
	sofar string
	lines map[string]string
}

type boardKey struct{}

// show sets the line of a reviewer, or removes it when text is empty, and has the page say all of them in the order of
// their names.
func (b *board) show(ctx workflow.Context, name, text string) {
	if text == "" {
		delete(b.lines, name)
	} else {
		b.lines[name] = text
	}
	names := make([]string, 0, len(b.lines))
	for n := range b.lines {
		names = append(names, n)
	}
	slices.Sort(names)
	out := b.sofar
	for i, n := range names {
		if i > 0 {
			out += " "
		}
		out += b.lines[n]
	}
	if len(names) > 0 {
		workflow.SetCurrentDetails(ctx, out)
	}
}

// say has Temporal's page say what step s does: after sofar, or as one line of the board when s is a reviewer that runs
// beside others.
func say(ctx workflow.Context, s Step, sofar, text string) {
	if b, _ := ctx.Value(boardKey{}).(*board); b != nil && s.counted {
		b.show(ctx, s.Name, text)
		return
	}
	workflow.SetCurrentDetails(ctx, sofar+text)
}

// unsay removes the line of a reviewer that is done.
func unsay(ctx workflow.Context, s Step) {
	if b, _ := ctx.Value(boardKey{}).(*board); b != nil && s.counted {
		b.show(ctx, s.Name, "")
	}
}

// noReviewers is what a build says when no definition has findings as its result.
const noReviewers = "no step has findings as its result"

// reviewers reads which steps review: those whose definition on loom's main has findings as its result.
func reviewers(ctx workflow.Context) ([]string, error) {
	var names []string
	once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	err := workflow.ExecuteActivity(once, reviewersType).Get(ctx, &names)
	return names, err
}

// review runs one reviewer and counts its findings. What goes wrong with it is in the Review it gives, since another
// reviewer runs all the same; only a build that is cancelled gives an error.
func review(ctx workflow.Context, s Step, sofar string) (Review, error) {
	defer trackerOf(ctx).flush(ctx)
	defer unsay(ctx, s)
	r := Review{Name: s.Name}
	done, err := runStepWaiting(ctx, s, reviewLimit, sofar)
	if err != nil {
		if ctx.Err() != nil {
			return r, err
		}
		r.Missing = Reason(err)
		return r, nil
	}
	r.Run = done.URL
	defer trackerOf(ctx).settle(done.ID) // whatever the count comes to, the span goes out
	if r.Findings, err = findings(ctx, done.ID); err != nil {
		if ctx.Err() != nil {
			return r, err
		}
		r.Missing = fmt.Sprintf("what the review found can't be read: %s: %s", Reason(err), done.URL)
		return r, nil
	}
	trackerOf(ctx).found(done.ID, r.Findings)
	return r, nil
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

// reviewFailed is the type of the error of a flow whose review failed. Its details are the Built with every review.
const reviewFailed = "ReviewFailed"

// ReviewCommit has a commit that exists reviewed for an issue, by the reviewers that a build runs. It writes no code and
// opens no pull request. What they find doesn't make it fail, but a review that fails does, once the others have run.
func ReviewCommit(ctx workflow.Context, c Change) (Built, error) {
	return traced(reviewCommit, "review")(ctx, c)
}

func reviewCommit(ctx workflow.Context, c Change) (Built, error) {
	switch {
	case c.Commit == "":
		return Built{}, temporal.NewNonRetryableApplicationError("the flow review needs a commit, and none is given", "NoCommit", nil)
	case !slices.Contains(reviewed, c.Repository):
		return Built{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("%s's changes aren't reviewed", c.Repository), "NotReviewed", nil)
	}
	// The flow review goes by ## Code alone, whatever workflow was named (spec change-build).
	c.Workflow = ""
	sandbox, err := sandboxOf(ctx, c)
	if err != nil {
		return Built{}, err
	}
	names, err := reviewers(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError("the reviewers can't be read: "+Reason(err), "ReviewersUnread", nil)
	}
	if len(names) == 0 {
		return Built{}, temporal.NewNonRetryableApplicationError(noReviewers, "NoReviewers", nil)
	}
	var built Built
	var failed []string
	reviews, err := reviewAll(ctx, names, func(name string) Step { return Step{Name: name, Change: c, Commit: c.Commit, Sandbox: sandbox} }, "")
	if err != nil {
		return Built{}, err
	}
	for _, r := range reviews {
		built.Reviews = append(built.Reviews, r)
		if r.Missing != "" {
			failed = append(failed, r.Name+": "+r.Missing)
		}
		if built.Run == "" {
			built.Run = r.Run
		}
	}
	if len(failed) > 0 {
		return Built{}, temporal.NewNonRetryableApplicationError(strings.Join(failed, "; "), reviewFailed, nil, built)
	}
	return built, nil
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

// limitSentence is the sentence that the act job's error holds when Claude's limit stopped its agent, with the time in
// UTC at which the limit resets when Claude Code gave one (internal/act). Another job's error can quote what the agent
// wrote, such as a file's name, so it doesn't count.
var limitSentence = regexp.MustCompile(`(?s)its job act failed: .*?Claude's limit is used up(?: until (\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ))?\.`)

// limitWait is how far off a reset may be for a build to wait for it, and limitMargin how long after it the build
// starts the step again: GitHub's clock, Temporal's and Anthropic's differ a little.
const (
	limitWait   = 5 * time.Hour
	limitMargin = time.Minute
)

// limitReset gives the time at which Claude's limit resets, when err is the failure of a step whose job's error says
// that the limit is used up until then.
func limitReset(err error) (time.Time, bool) {
	var app *temporal.ApplicationError
	if !errors.As(err, &app) || app.Type() != stepFailed {
		return time.Time{}, false
	}
	m := limitSentence.FindStringSubmatch(app.Message())
	if m == nil || m[1] == "" {
		return time.Time{}, false
	}
	t, perr := time.Parse(time.RFC3339, m[1])
	return t, perr == nil
}

// runStepWaiting is runStep, but when Claude's limit stopped the step's run and resets within 5 hours, it waits until
// then and runs the step once more on the same inputs. A second run that fails fails the step, whatever the reason.
func runStepWaiting(ctx workflow.Context, s Step, limit time.Duration, sofar string) (run, error) {
	r, err := runStep(ctx, s, limit, sofar)
	if err == nil || ctx.Err() != nil {
		return r, err
	}
	reset, ok := limitReset(err)
	now := workflow.Now(ctx)
	if !ok || reset.Sub(now) > limitWait {
		return r, err
	}
	if wait := reset.Add(limitMargin).Sub(now); wait > 0 {
		trackerOf(ctx).flush(ctx) // Grafana mostly doesn't find what reaches it hours late
		say(ctx, s, sofar, fmt.Sprintf("Claude's limit is used up: the step %s waits until %s UTC to run again.",
			s.Name, reset.Add(limitMargin).UTC().Format("2006-01-02 15:04")))
		summary := fmt.Sprintf("%s waits for Claude's limit until %s UTC", s.title(), reset.Add(limitMargin).UTC().Format("2006-01-02 15:04"))
		if err := workflow.NewTimerWithOptions(ctx, wait, workflow.TimerOptions{Summary: summary}).Get(ctx, nil); err != nil {
			return run{}, err
		}
	}
	return runStep(ctx, s, limit, sofar)
}

// runStep runs a step and gives its run once it has succeeded. Temporal's page says so meanwhile, after sofar.
func runStep(ctx workflow.Context, s Step, limit time.Duration, sofar string) (r run, err error) {
	var id int64
	// The run is known once it was started, also when it failed: the flow may need to read what it handed on, or link it.
	defer func() {
		if err != nil && id != 0 {
			r = run{ID: id, URL: runURL(id)}
		}
	}()
	var ended time.Time
	unended := false
	began := workflow.Now(ctx)
	defer func() { trackerOf(ctx).step(s, id, began, ended, err) }()
	// Saving the session comes after the step's span has its end, which is when the run ended.
	defer func() {
		ended = workflow.Now(ctx)
		if id != 0 {
			saveSession(ctx, s, id, unended)
		}
	}()
	// A step doesn't outlive its build: these go on when the build is cancelled.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	say(ctx, s, sofar, "Starting the step "+s.Name+".")
	if id, err = start(uncancelled, s); err != nil {
		return run{}, err
	}
	say(ctx, s, sofar, fmt.Sprintf("The step %s runs: [its run](%s).", s.Name, runURL(id)))
	if r, err = follow(ctx, s, id, limit); err != nil {
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.Type() == stepFailed {
			return run{}, err // the run has ended: there is nothing to stop
		}
		if !temporal.IsCanceledError(err) {
			err = temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("the step took longer than %s and was stopped: %s", limit, Reason(err)), "TookTooLong", nil)
		}
		if stopErr := stop(uncancelled, s, id); stopErr != nil {
			unended = true
			return run{}, temporal.NewNonRetryableApplicationError(
				fmt.Sprintf("%s; stopping it failed: %s", Reason(err), Reason(stopErr)), "StillRunning", nil)
		}
		// The time also passes while no job runs the build, so the run may have succeeded before it was to be stopped.
		if ctx.Err() == nil {
			if r, followErr := follow(ctx, s, id, 2*time.Minute); followErr == nil {
				return r, nil
			}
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
const heartbeatEvery = 30 * time.Second

// waitDivisor divides the waits that a test against Temporal's server would otherwise sit through: the heartbeat, the
// pause before a lost job's Activity is tried again, and the interval and limit of `every`. Only those tests set it (see
// ShortenWaits). It is atomic because the Activities and the flows read it while tests run at once.
var waitDivisor atomic.Int64

// shorter gives d divided by waitDivisor: d itself in production.
func shorter(d time.Duration) time.Duration {
	return d / time.Duration(max(waitDivisor.Load(), 1))
}

// heartbeat is how often an Activity that waits tells Temporal that it lives: 30 seconds.
func heartbeat() time.Duration { return shorter(heartbeatEvery) }

// single has an Activity that waits last up to limit within one try. It is tried again only when its job is lost.
func single(ctx workflow.Context, limit time.Duration) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout:    limit,
		ScheduleToCloseTimeout: limit,
		HeartbeatTimeout:       4 * heartbeat(),
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: shorter(15 * time.Second), BackoffCoefficient: 1,
			MaximumAttempts: 100, NonRetryableErrorTypes: []string{stepFailed}}, // unset, Temporal's test environment stops at 10
	})
}

// every has an Activity tried until it succeeds or the limit has passed. No Worker is needed between
// two attempts, and they don't add to the workflow's history.
func every(ctx workflow.Context, interval, limit time.Duration) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout:    30 * time.Second,
		ScheduleToCloseTimeout: shorter(limit),
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: shorter(interval), BackoffCoefficient: 1,
			MaximumAttempts: int32(limit/interval) + 1}, // unset, Temporal's test environment stops at 10
	})
}

// Activities are what a build does outside Temporal.
type Activities struct {
	GitHub GitHub
	// Definitions is the directory of the steps' definitions on loom's main: config/sandbox, which the job has beside
	// build/. ../config/sandbox when empty.
	Definitions string
	// Config is the directory config of loom's main, which the job has beside build/. ../config when empty.
	Config string
	// Job is the address of the run of the job that runs the Activities, which a comment can link. Empty when it isn't known.
	Job string
	// Warn is called with the text of a warning for the run page of the flow. Nothing when nil.
	Warn func(string)
	// Answer is how long GitHub may take for one answer when a session is saved. A minute when zero.
	Answer time.Duration
	// SessionsClientID is the client ID of the App that saves the sessions of issues in other repositories than loom. Those
	// sessions are saved with the job's own token when empty.
	SessionsClientID string
	// IDTokenURL and IDTokenRequest are ACTIONS_ID_TOKEN_REQUEST_URL and ACTIONS_ID_TOKEN_REQUEST_TOKEN of the job. The
	// second is never printed or kept.
	IDTokenURL, IDTokenRequest string
	Clock                      Clock // the time that waiting is measured by; the real one when empty
	Grafana                    Grafana

	warned   grafanaWarned
	themes   themeCache
	pillars  pillarCache
	untitled sync.Once // warns once that GitHub gave no title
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
	named(a.FactoryPullRequests, fixType)
	named(a.FindDiscussion, discussionType)
	named(a.SetEyes, eyesType)
	named(a.StepAnswer, answerType)
	named(a.WriteAnswer, writeType)
	named(a.SayFailed, failedType)
	named(a.NoDesignReason, noReasonType)
	named(a.SayNoDesign, noDesignType)
	named(a.StartTask, startTaskType)
	named(a.FindStory, storyType)
	named(a.StepTasks, tasksType)
	named(a.StorySubIssues, knownType)
	named(a.FileTask, fileType)
	named(a.LinkSubIssue, subLinkType)
	named(a.BlockTask, blockType)
	named(a.WriteSplit, splitCommentType)
	named(a.ReviewCount, countType)
	named(a.Reviewers, reviewersType)
	named(a.FindPhase, phaseType)
	named(a.CheckAuthor, authorType)
	named(a.FindWorkflow, workflowType)
	named(a.AskedRecording, askedType)
	named(a.Recorded, recordedType)
	named(a.CommentPage, commentType)
	named(a.SendToGrafana, grafanaType)
	named(a.SaveSession, saveType)
	// Every definition's step, so that a build that goes on in a job of a later main finds its reviewers' Activities.
	names, _, _ := a.definitions() // what is wrong with one shows when a build looks for its reviewers
	for _, name := range slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(steps), names...)))) {
		named(a.StepResult, typeOfStep(name))
	}
}

// definitions gives the names of the steps that have a definition, and of those whose result is findings.
func (a *Activities) definitions() (all, reviewers []string, err error) {
	dir := cmp.Or(a.Definitions, "../config/sandbox")
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, nil, err
	}
	var wrong []error
	// A definition for a sandbox is named <step>-<sandbox>, for a sandbox that a build workflow runs in. It isn't a step of
	// its own: review-general is a step, and general no sandbox.
	var sandboxes []string
	if workflows, err := readWorkflows(cmp.Or(a.Config, "../config")); err != nil {
		wrong = append(wrong, err)
	} else {
		for _, w := range workflows {
			if w.Sandbox != "" {
				sandboxes = append(sandboxes, w.Sandbox)
			}
		}
	}
	isVariant := func(name string) bool {
		for _, sandbox := range sandboxes {
			if base, ok := strings.CutSuffix(name, "-"+sandbox); ok && slices.Contains(files, filepath.Join(dir, base+".yaml")) {
				return true
			}
		}
		return false
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".yaml")
		all = append(all, name)
		data, err := os.ReadFile(file)
		if err != nil {
			wrong = append(wrong, err)
			continue
		}
		var d struct {
			Result string `yaml:"result"`
		}
		if err := yaml.Unmarshal(data, &d); err != nil {
			wrong = append(wrong, fmt.Errorf("%s: %w", filepath.Base(file), err))
		}
		if d.Result == "findings" && !isVariant(name) {
			reviewers = append(reviewers, name)
		}
	}
	slices.Sort(all)
	slices.Sort(reviewers)
	return all, reviewers, errors.Join(wrong...)
}

// Reviewers gives the steps that review, by name: those whose definition has findings as its result. It fails when a
// definition can't be read, since that one may be a reviewer.
func (a *Activities) Reviewers(ctx context.Context) ([]string, error) {
	dir := cmp.Or(a.Definitions, "../config/sandbox")
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("the definitions can't be read: %w", err)
	}
	_, names, err := a.definitions()
	return names, err
}

// wait calls try every 30 seconds until it says it is done, and tells Temporal that it lives. What try gives when it
// isn't done is only tried again, and an error goes to the job's log.
func (a *Activities) wait(ctx context.Context, try func() (done bool, err error)) error {
	var last time.Time
	for {
		if now := a.Clock.now(); last.IsZero() || now.Sub(last) >= heartbeat() {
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
		if err := a.Clock.sleep(ctx, heartbeat()); err != nil {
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
	if s.Sandbox != "" {
		inputs["sandbox"] = s.Sandbox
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
	var cancelled *temporal.CanceledError
	if errors.As(err, &cancelled) {
		var more string
		if cancelled.HasDetails() && cancelled.Details(&more) == nil && more != "" {
			return "the build was cancelled; " + more
		}
		return "the build was cancelled"
	}
	return err.Error()
}
