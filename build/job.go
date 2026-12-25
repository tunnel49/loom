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
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Flow is a Temporal workflow that the form of build.yaml can start.
type Flow func(workflow.Context, Change) (Built, error)

// Flows are the flows by the name that the form takes. A flow added here needs no change to build.yaml.
var Flows = map[string]Flow{building: BuildChange, "review": ReviewCommit, "propose": ProposeChange, "task": WorkOnTask}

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
		w.RegisterWorkflowWithOptions(flow, workflow.RegisterOptions{Name: typeOf(name)})
	}
	(&Activities{GitHub: GitHub{URL: getenv("GITHUB_API_URL"),
		Repository: getenv("GITHUB_REPOSITORY"), Ref: getenv("GITHUB_REF_NAME"), Token: getenv("GH_TOKEN")},
		Definitions: getenv("DEFINITIONS")}).Register(w)
	if err := w.Start(); err != nil {
		return Built{}, err
	}
	defer w.Stop()
	return finish(ctx, temporal, asked, out)
}

// finish runs the flow that is asked for to its end and gives what came of it. The repository is the Workflow ID, so
// Temporal has only one flow of it open. One that is open already was left by a lost job: it is
// finished first, and is the one asked for when it is the same flow for the same issue.
func finish(ctx context.Context, temporal client.Client, asked work, out io.Writer) (Built, error) {
	change := asked.Change
	for {
		var built Built
		started, err := temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID: change.Repository, TaskQueue: change.Repository,
			WorkflowExecutionTimeout:                 6 * time.Hour, // as long as its job may last
			WorkflowExecutionErrorWhenAlreadyStarted: true,
			WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
			Memo:                                     map[string]any{"issue": change.Issue, "flow": asked.Flow, "commit": change.Commit},
			StaticSummary:                            asked.String(),
			StaticDetails: fmt.Sprintf("Runs the flow %s on [%s](https://github.com/tunnel49/%s/issues/%d).",
				asked.Flow, change, change.Repository, change.Issue),
		}, typeOf(asked.Flow), change)
		if err == nil {
			err = started.Get(ctx, &built)
			return built, err
		}
		var open *serviceerror.WorkflowExecutionAlreadyStarted
		if !errors.As(err, &open) {
			return Built{}, err
		}
		left, err := temporal.DescribeWorkflowExecution(ctx, change.Repository, open.RunId)
		if err != nil {
			return Built{}, err
		}
		first := work{Flow: building, Change: Change{Repository: change.Repository}}
		memo := left.GetWorkflowExecutionInfo().GetMemo().GetFields()
		if err := converter.GetDefaultDataConverter().FromPayload(memo["issue"], &first.Change.Issue); err != nil {
			return Built{}, err
		}
		// A build from before flows had names has none.
		if name := memo["flow"]; name != nil {
			if err := converter.GetDefaultDataConverter().FromPayload(name, &first.Flow); err != nil {
				return Built{}, err
			}
		}
		// Nor has a build from before the commit.
		if commit := memo["commit"]; commit != nil {
			if err := converter.GetDefaultDataConverter().FromPayload(commit, &first.Change.Commit); err != nil {
				return Built{}, err
			}
		}
		err = temporal.GetWorkflow(ctx, change.Repository, open.RunId).Get(ctx, &built)
		if first == asked || ctx.Err() != nil {
			return built, err
		}
		if err != nil {
			annotate(out, "warning", fmt.Sprintf("%s, which an earlier job left, failed: %s", first, Reason(err)))
		} else {
			built.show(out, fmt.Sprintf("Finished %s first, which an earlier job left", first))
		}
	}
}

// annotation escapes text as GitHub reads it in a workflow command, so that all of it is on the run
// page.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

func annotate(out io.Writer, level, text string) {
	fmt.Fprintf(out, "::%s::%s\n", level, annotation.Replace(text))
}
