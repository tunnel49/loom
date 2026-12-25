package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/workflow/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/log"
)

// ReportUse shows on out, as Markdown, what Temporal bills for the builds in its namespace, and opens
// an issue when a limit is passed. It gives the command's exit code. What went wrong goes to problems.
func ReportUse(ctx context.Context, now time.Time, getenv func(string) string, out, problems io.Writer) int {
	if err := reportUse(ctx, now.UTC(), getenv, out, problems); err != nil {
		fmt.Fprintf(problems, "Temporal's use can't be reported: %s\n", err)
		return 1
	}
	return 0
}

func reportUse(ctx context.Context, now time.Time, getenv func(string) string, out, problems io.Writer) error {
	// The price is in dollars per million Actions, support included.
	price, err1 := strconv.ParseFloat(getenv("TEMPORAL_PRICE"), 64)
	credit, err2 := strconv.ParseFloat(getenv("TEMPORAL_CREDIT"), 64)
	creditEnds, err3 := time.Parse(time.DateOnly, getenv("TEMPORAL_CREDIT_ENDS"))
	if err := errors.Join(err1, err2, err3); err != nil {
		return err
	}
	temporal, err := dial(ctx, getenv, problems)
	if err != nil {
		return err
	}
	defer temporal.Close()

	repository := getenv("REPOSITORY")
	thisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	// A lock counts with the build that held it, which may come later in the list.
	type counted struct {
		start   time.Time
		n       int
		isBuild bool // of this repository, and no lock
	}
	var builds, locks []counted
	byRun := map[string]int{} // the index in builds, by run
	var parents []string      // the run of each lock's parent, as in locks
	err = eachBuild(ctx, temporal, func(b *workflow.WorkflowExecutionInfo) error {
		n, parent, err := actions(ctx, temporal, b, now)
		if err != nil {
			return err
		}
		c := counted{start: b.GetStartTime().AsTime(), n: n}
		if b.GetType().GetName() == lockType {
			locks, parents = append(locks, c), append(parents, parent)
			return nil
		}
		c.isBuild = ofRepository(b.GetExecution().GetWorkflowId(), repository)
		builds = append(builds, c)
		byRun[b.GetExecution().GetRunId()] = len(builds) - 1
		return nil
	})
	if err != nil {
		return err
	}
	for i, l := range locks {
		if held, ok := byRun[parents[i]]; ok {
			builds[held].n += l.n
		} else {
			builds = append(builds, l) // its build is no longer kept
		}
	}
	var last, month, all int
	var lastStart time.Time
	for _, b := range builds {
		all += b.n
		if !b.start.Before(thisMonth) {
			month += b.n
		}
		if b.isBuild && b.start.After(lastStart) {
			last, lastStart = b.n, b.start
		}
	}

	cost := func(actions int) float64 { return float64(actions) * price / 1e6 }
	fmt.Fprintf(out, "## Temporal's use\n\n| | Actions | At list price |\n|---|---|---|\n")
	fmt.Fprintf(out, "| The last build of %s | %d | %s |\n", repository, last, dollars(cost(last)))
	fmt.Fprintf(out, "| This month | %d | %s |\n", month, dollars(cost(month)))
	fmt.Fprintf(out, "| All builds kept | %d | %s |\n\n", all, dollars(cost(all)))
	fmt.Fprintf(out, "Counted from the builds' histories, without storage. The credit is %s, until %s.\n",
		dollars(credit), creditEnds.Format(time.DateOnly))

	gh := GitHub{URL: getenv("GITHUB_API_URL"), Repository: getenv("GITHUB_REPOSITORY"), Token: getenv("GH_TOKEN")}
	warn := func(title, text string) error {
		return gh.openIssueOnce(ctx, title, text+
			" The numbers are counted from the builds' histories; what is billed is on"+
			" [Temporal's usage page](https://cloud.temporal.io/usage).", getenv("GITHUB_TRIGGERING_ACTOR"))
	}
	if cost(month) > 1 {
		err = warn("Temporal passed $1 in "+now.Format("January 2006"), fmt.Sprintf(
			"This month's builds used %d Actions, %s at list price.", month, dollars(cost(month))))
	}
	lasts := now.Before(creditEnds.AddDate(0, 0, 1)) // to the end of its last day
	if lasts && cost(all) > credit/2 {
		err = errors.Join(err, warn("Half of Temporal's credit is used", fmt.Sprintf(
			"All builds together cost %s at list price. That leaves %s of the credit, which ends on %s.",
			dollars(cost(all)), dollars(max(0, credit-cost(all))), creditEnds.Format(time.DateOnly))))
	}
	if lasts && !now.Before(creditEnds.AddDate(0, 0, -14)) {
		err = errors.Join(err, warn("Temporal's credit ends on "+creditEnds.Format(time.DateOnly), fmt.Sprintf(
			"After that day Temporal's use is billed. This month's is %d Actions so far, %s at list price.",
			month, dollars(cost(month)))))
	}
	return err
}

// dollars gives an amount in cents, or in hundredths of a cent when it is below a dollar's cent.
func dollars(amount float64) string {
	if amount > 0 && amount < 0.01 {
		return fmt.Sprintf("$%.4f", amount)
	}
	return fmt.Sprintf("$%.2f", amount)
}

// dial connects to the namespace that the environment names.
func dial(ctx context.Context, getenv func(string) string, problems io.Writer) (client.Client, error) {
	options := client.Options{
		HostPort:  getenv("TEMPORAL_ADDRESS"),
		Namespace: getenv("TEMPORAL_NAMESPACE"),
		Logger:    log.NewStructuredLogger(slog.New(slog.NewTextHandler(problems, &slog.HandlerOptions{Level: slog.LevelWarn}))),
	}
	if key := getenv("TEMPORAL_API_KEY"); key != "" { // Temporal's local server takes none
		options.Credentials = client.NewAPIKeyStaticCredentials(key)
	}
	return client.DialContext(ctx, options)
}

// eachBuild calls do with every workflow that the namespace still keeps.
func eachBuild(ctx context.Context, temporal client.Client, do func(*workflow.WorkflowExecutionInfo) error) error {
	var page []byte
	for {
		answer, err := temporal.ListWorkflow(ctx, &workflowservice.ListWorkflowExecutionsRequest{NextPageToken: page})
		if err != nil {
			return err
		}
		for _, b := range answer.GetExecutions() {
			if err := do(b); err != nil {
				return err
			}
		}
		if page = answer.GetNextPageToken(); len(page) == 0 {
			return nil
		}
	}
}

// actions counts what Temporal bills for a workflow: its start, its timers and signals, and every try
// of its Activities (https://docs.temporal.io/evaluate/cloud/actions). A build has nothing else.
// It gives the run of the workflow's parent too, if it has one.
func actions(ctx context.Context, temporal client.Client, b *workflow.WorkflowExecutionInfo, now time.Time) (int, string, error) {
	type waiting struct {
		since, until time.Time
		interval     time.Duration
		most         int32
	}
	n, end := 0, now
	parent := b.GetParentExecution().GetRunId()
	open := map[int64]*waiting{} // Activities whose tries aren't in the history (yet), by their event
	events := temporal.GetWorkflowHistory(ctx, b.GetExecution().GetWorkflowId(), b.GetExecution().GetRunId(),
		false, enums.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for events.HasNext() {
		e, err := events.Next()
		if err != nil {
			return 0, "", err
		}
		if b.GetCloseTime() != nil {
			end = e.GetEventTime().AsTime()
		}
		switch e.GetEventType() {
		case enums.EVENT_TYPE_WORKFLOW_EXECUTION_STARTED:
			n++
			if parent == "" {
				parent = e.GetWorkflowExecutionStartedEventAttributes().GetParentWorkflowExecution().GetRunId()
			}
		case enums.EVENT_TYPE_TIMER_STARTED, enums.EVENT_TYPE_WORKFLOW_EXECUTION_SIGNALED:
			n++
		case enums.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED:
			retry := e.GetActivityTaskScheduledEventAttributes().GetRetryPolicy()
			open[e.GetEventId()] = &waiting{since: e.GetEventTime().AsTime(),
				interval: retry.GetInitialInterval().AsDuration(), most: retry.GetMaximumAttempts()}
		case enums.EVENT_TYPE_ACTIVITY_TASK_CANCEL_REQUESTED:
			if a := open[e.GetActivityTaskCancelRequestedEventAttributes().GetScheduledEventId()]; a != nil {
				a.until = e.GetEventTime().AsTime()
			}
		case enums.EVENT_TYPE_ACTIVITY_TASK_STARTED: // written when the last try has ended
			started := e.GetActivityTaskStartedEventAttributes()
			n += int(started.GetAttempt())
			delete(open, started.GetScheduledEventId())
		}
	}
	// The history doesn't tell the tries of an Activity that still goes on, or was cancelled between
	// two of them. There can't have been more than its interval allows.
	for _, a := range open {
		if a.until.IsZero() {
			a.until = end
		}
		tries := 1
		if a.interval > 0 {
			tries += int(a.until.Sub(a.since) / a.interval)
		}
		if a.most > 0 {
			tries = min(tries, int(a.most))
		}
		n += tries
	}
	return n, parent, nil
}

// ofRepository says whether a workflow of this name is a flow of the repository: named after it alone, as builds were
// before they were named after their issue, or after it and an issue, with the flow's name before that.
func ofRepository(id, repository string) bool {
	return regexp.MustCompile(`(^|.* )` + regexp.QuoteMeta(repository) + `(#\d+)?$`).MatchString(id)
}

// openIssueOnce opens an issue unless there is one with this title, open or closed.
func (g GitHub) openIssueOnce(ctx context.Context, title, body, assignee string) error {
	var found struct {
		Items []struct{ Title string }
	}
	q := fmt.Sprintf(`repo:%s is:issue in:title "%s"`, g.Repository, title)
	if err := g.call(ctx, "GET", "/search/issues?q="+url.QueryEscape(q), nil, &found); err != nil {
		return err
	}
	for _, i := range found.Items {
		if i.Title == title {
			return nil
		}
	}
	return g.call(ctx, "POST", "/repos/"+g.Repository+"/issues",
		map[string]any{"title": title, "body": body, "assignees": []string{assignee}}, nil)
}
