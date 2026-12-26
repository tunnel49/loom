package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Flow is a Temporal workflow that the form of build.yaml can start.
type Flow func(workflow.Context, Change) (Built, error)

// Flows are the flows by the name that the form takes. A flow added here needs no change to build.yaml.
var Flows = map[string]Flow{building: BuildChange, "review": ReviewCommit, "propose": ProposeChange, "record": RecordDecision, "task": WorkOnTask,
	"fix": FixPullRequest}

// building is the flow that runs when the form names none.
const building = "build"

// Main runs the job of build.yaml and gives its exit code: it runs the one of flows that FLOW names on ISSUE of
// REPOSITORY (and COMMIT, which the flow review needs) and stays until it has ended. The result goes to out as an annotation, which GitHub shows on the run
// page.
func Main(ctx context.Context, flows map[string]Flow, getenv func(string) string, out io.Writer) int {
	built, err := job(ctx, flows, getenv, out)
	if err != nil {
		annotate(out, "error", Reason(err))
		// A flow that fails because of one review hands on what came of them all.
		var failed *temporal.ApplicationError
		if errors.As(err, &failed) && failed.Type() == reviewFailed {
			if err := failed.Details(&built); err != nil {
				annotate(out, "warning", "what the reviews found can't be read: "+err.Error())
			}
			built.showReviews(out)
		}
		return 1
	}
	built.show(out, "Built")
	return 0
}

// work is what a flow, by its name, is run on.
type work struct {
	Flow   string
	Change Change
}

// name is the Workflow ID of a flow in Temporal: the flow's name, unless it is a build, and the change. The commit isn't
// in it, so that two flows `review` for one issue have the same name.
func (w work) name() string {
	if w.Flow == building {
		return w.Change.String()
	}
	return w.Flow + " " + w.Change.String()
}

func (w work) String() string {
	if w.Flow == building {
		return w.Change.String()
	}
	if w.Change.Commit != "" {
		return w.Flow + " " + w.Change.String() + " " + w.Change.Commit
	}
	return w.Flow + " " + w.Change.String()
}

// typeOf gives the name by which Temporal knows a flow. A build has the one it had before flows had names, so
// that one that is open goes on.
func typeOf(flow string) string {
	if flow == building {
		return "BuildChange"
	}
	return flow
}

// show says what came of a flow, which what names.
func (b Built) show(out io.Writer, what string) {
	if b.Nothing != "" {
		annotate(out, "notice", "No step was started: "+b.Nothing)
		return
	}
	text := what + ": " + b.Run
	if b.PullRequest != "" {
		text = what + ": " + b.PullRequest + "\nThe step's run: " + b.Run
	}
	annotate(out, "notice", text)
	if b.NoReview != "" {
		annotate(out, "warning", b.NoReview)
	}
	if b.Recording != "" {
		annotate(out, "notice", "The recording: "+b.Recording)
	}
	if b.NoRecording != "" {
		annotate(out, "warning", b.NoRecording)
	}
	if b.NoComment != "" {
		annotate(out, "warning", b.NoComment)
	}
	b.showReviews(out)
}

// showReviews says what came of each reviewer.
func (b Built) showReviews(out io.Writer) {
	for _, r := range b.Reviews {
		if r.Missing != "" {
			annotate(out, "warning", fmt.Sprintf("The review by %s has no result: %s", r.Name, r.Missing))
			continue
		}
		annotate(out, "notice", fmt.Sprintf("The review by %s found %d block and %d soon: %s", r.Name, r.Findings.Block, r.Findings.Soon, r.Run))
	}
}

func job(ctx context.Context, flows map[string]Flow, getenv func(string) string, out io.Writer) (Built, error) {
	asked := work{Flow: getenv("FLOW"), Change: Change{Repository: getenv("REPOSITORY"), Commit: getenv("COMMIT")}}
	if asked.Flow == "" {
		asked.Flow = building
	}
	if flows[asked.Flow] == nil {
		return Built{}, fmt.Errorf("there is no flow %q; the flows are: %s", asked.Flow,
			strings.Join(slices.Sorted(maps.Keys(flows)), ", "))
	}
	var err error
	if asked.Change.Issue, err = strconv.Atoi(getenv("ISSUE")); err != nil {
		return Built{}, fmt.Errorf("the issue is not a number: %w", err)
	}
	temporal, err := dial(ctx, getenv, out)
	if err != nil {
		return Built{}, err
	}
	defer temporal.Close()

	// A build needs one Activity every 30 seconds, and each is billed. A fault that repeats itself is
	// held to one a second, by Temporal.
	w := worker.New(temporal, asked.Change.Repository, worker.Options{TaskQueueActivitiesPerSecond: 1})
	// All of them, since the job may have to finish another flow first.
	for name, flow := range flows {
		w.RegisterWorkflowWithOptions(Locking(flow), workflow.RegisterOptions{Name: typeOf(name)})
	}
	w.RegisterWorkflowWithOptions(Lock, workflow.RegisterOptions{Name: lockType})
	(&Activities{GitHub: GitHub{URL: getenv("GITHUB_API_URL"),
		Repository: getenv("GITHUB_REPOSITORY"), Ref: getenv("GITHUB_REF_NAME"), Token: getenv("GH_TOKEN")},
		Definitions: getenv("DEFINITIONS"),
		Grafana: Grafana{URL: getenv("GRAFANA_OTLP_URL"), User: getenv("GRAFANA_OTLP_USER"), Key: getenv("GRAFANA_KEY"),
			Warn: func(text string) { annotate(out, "warning", text) }}}).Register(w)
	if err := w.Start(); err != nil {
		return Built{}, err
	}
	defer w.Stop()
	return finish(ctx, temporal, asked, out)
}

// finish runs the flow that is asked for to its end and gives what came of it. A flow that is open in the repository
// was left by a lost job, or is another job's: it is finished first, and is the one asked for when it is the same flow
// for the same issue and commit. The flow is started only then, and when the lock refuses it, which happens when another
// flow was started at the same moment, the job finishes that one and starts its own again.
func finish(ctx context.Context, temporal client.Client, asked work, out io.Writer) (Built, error) {
	change := asked.Change
	for {
		open, found, err := openFlow(ctx, temporal, change.Repository)
		if err != nil {
			return Built{}, err
		}
		if !found {
			open, err = begin(ctx, temporal, asked)
			if err != nil {
				return Built{}, err
			}
		}
		first, built, err := await(ctx, temporal, open)
		switch {
		case first == asked && refusedLock(err):
			// Another flow holds the lock: the next round finishes it. When it has just ended, or is ending, wait a moment.
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return Built{}, ctx.Err()
			}
		case first == asked || ctx.Err() != nil:
			return built, err
		case err != nil:
			annotate(out, "warning", fmt.Sprintf("%s, which an earlier job left, failed: %s", first, Reason(err)))
		default:
			built.show(out, fmt.Sprintf("Finished %s first, which an earlier job left", first))
		}
	}
}

// begin starts the flow, or gives the one of the same name that is open.
func begin(ctx context.Context, temporal client.Client, asked work) (client.WorkflowRun, error) {
	change := asked.Change
	run, err := temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: asked.name(), TaskQueue: change.Repository,
		WorkflowExecutionTimeout:                 48 * time.Hour, // implement and each of four reviews may run twice, with 5 hours' wait for Claude's limit between: 33 hours
		WorkflowExecutionErrorWhenAlreadyStarted: true,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		Memo:                                     map[string]any{"issue": change.Issue, "flow": asked.Flow, "commit": change.Commit},
		StaticSummary:                            asked.String(),
		StaticDetails: fmt.Sprintf("Runs the flow %s on [%s](https://github.com/tunnel49/%s/issues/%d).",
			asked.Flow, change, change.Repository, change.Issue),
	}, typeOf(asked.Flow), change)
	var already *serviceerror.WorkflowExecutionAlreadyStarted
	if errors.As(err, &already) { // a flow of the same name, which a lost job left and the list doesn't show yet
		return temporal.GetWorkflow(ctx, asked.name(), already.RunId), nil
	}
	return run, err
}

// refusedLock says whether a flow ended because another flow holds its repository's lock.
func refusedLock(err error) bool {
	var app *temporal.ApplicationError
	return errors.As(err, &app) && app.Type() == locked
}

// openFlow gives the flow that is open in the repository, if one is. The lock's parent is the flow that holds it, which
// Temporal gives without delay. A flow that was lost before it held the lock is only in Temporal's list, which can lag
// a moment: it is among the open workflows of the repository's Task Queue.
func openFlow(ctx context.Context, temporal client.Client, repository string) (client.WorkflowRun, bool, error) {
	lock, err := temporal.DescribeWorkflowExecution(ctx, repository, "")
	var missing *serviceerror.NotFound
	switch {
	case errors.As(err, &missing):
	case err != nil:
		return nil, false, err
	case lock.GetWorkflowExecutionInfo().GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_RUNNING:
		if parent := lock.GetWorkflowExecutionInfo().GetParentExecution(); parent != nil {
			open, err := temporal.DescribeWorkflowExecution(ctx, parent.GetWorkflowId(), parent.GetRunId())
			if err != nil {
				return nil, false, err
			}
			if open.GetWorkflowExecutionInfo().GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_RUNNING {
				return temporal.GetWorkflow(ctx, parent.GetWorkflowId(), parent.GetRunId()), true, nil
			}
		}
	}
	query := fmt.Sprintf("TaskQueue = %q AND ExecutionStatus = 'Running'", repository)
	var page []byte
	for {
		answer, err := temporal.ListWorkflow(ctx, &workflowservice.ListWorkflowExecutionsRequest{Query: query, NextPageToken: page})
		if err != nil {
			return nil, false, err
		}
		for _, w := range answer.GetExecutions() {
			if w.GetParentExecution() != nil || w.GetType().GetName() == lockType {
				continue
			}
			// The list still shows a flow for a moment after it has ended. Its old result would pass for the asked one's.
			id, run := w.GetExecution().GetWorkflowId(), w.GetExecution().GetRunId()
			open, err := temporal.DescribeWorkflowExecution(ctx, id, run)
			if err != nil {
				return nil, false, err
			}
			if open.GetWorkflowExecutionInfo().GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_RUNNING {
				return temporal.GetWorkflow(ctx, id, run), true, nil
			}
		}
		if page = answer.GetNextPageToken(); len(page) == 0 {
			return nil, false, nil
		}
	}
}

// await waits until a flow has ended and gives it, as its memo says, with what came of it.
func await(ctx context.Context, temporal client.Client, open client.WorkflowRun) (work, Built, error) {
	left, err := temporal.DescribeWorkflowExecution(ctx, open.GetID(), open.GetRunID())
	if err != nil {
		return work{}, Built{}, err
	}
	info := left.GetWorkflowExecutionInfo()
	first := work{Flow: building, Change: Change{Repository: info.GetTaskQueue()}}
	memo := info.GetMemo().GetFields()
	if err := converter.GetDefaultDataConverter().FromPayload(memo["issue"], &first.Change.Issue); err != nil {
		return work{}, Built{}, err
	}
	if name := memo["flow"]; name != nil {
		if err := converter.GetDefaultDataConverter().FromPayload(name, &first.Flow); err != nil {
			return work{}, Built{}, err
		}
	}
	if commit := memo["commit"]; commit != nil {
		if err := converter.GetDefaultDataConverter().FromPayload(commit, &first.Change.Commit); err != nil {
			return work{}, Built{}, err
		}
	}
	var built Built
	err = open.Get(ctx, &built)
	return first, built, err
}

// annotation escapes text as GitHub reads it in a workflow command, so that all of it is on the run
// page.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

func annotate(out io.Writer, level, text string) {
	fmt.Fprintf(out, "::%s::%s\n", level, annotation.Replace(text))
}
