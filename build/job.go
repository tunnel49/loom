package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
)

// Main runs the job of build.yaml and gives its exit code: it builds ISSUE of REPOSITORY and stays
// until the build has ended. The result goes to out as an annotation, which GitHub shows on the run
// page.
func Main(ctx context.Context, getenv func(string) string, out io.Writer) int {
	url, err := job(ctx, getenv, out)
	if err != nil {
		annotate(out, "error", Reason(err))
		return 1
	}
	annotate(out, "notice", "Built: "+url)
	return 0
}

func job(ctx context.Context, getenv func(string) string, out io.Writer) (string, error) {
	issue, err := strconv.Atoi(getenv("ISSUE"))
	if err != nil {
		return "", fmt.Errorf("the issue is not a number: %w", err)
	}
	options := client.Options{
		HostPort:  getenv("TEMPORAL_ADDRESS"),
		Namespace: getenv("TEMPORAL_NAMESPACE"),
		Logger:    log.NewStructuredLogger(slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelWarn}))),
	}
	if key := getenv("TEMPORAL_API_KEY"); key != "" { // Temporal's local server takes none
		options.Credentials = client.NewAPIKeyStaticCredentials(key)
	}
	temporal, err := client.DialContext(ctx, options)
	if err != nil {
		return "", err
	}
	defer temporal.Close()

	change := Change{Repository: getenv("REPOSITORY"), Issue: issue}
	w := worker.New(temporal, change.Repository, worker.Options{})
	w.RegisterWorkflow(BuildChange)
	w.RegisterActivity(&Activities{GitHub: GitHub{URL: getenv("GITHUB_API_URL"),
		Repository: getenv("GITHUB_REPOSITORY"), Ref: getenv("GITHUB_REF_NAME"), Token: getenv("GH_TOKEN")}})
	if err := w.Start(); err != nil {
		return "", err
	}
	defer w.Stop()
	return build(ctx, temporal, change, out)
}

// build builds the change and gives the link to its step's run. The repository is the Workflow ID, so
// Temporal has only one build of it open. One that is open already was left by a lost job: it is
// finished first, and is the build asked for when it is for the same issue.
func build(ctx context.Context, temporal client.Client, change Change, out io.Writer) (string, error) {
	var url string
	for {
		started, err := temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID: change.Repository, TaskQueue: change.Repository,
			WorkflowExecutionErrorWhenAlreadyStarted: true,
			WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
			Memo:                                     map[string]any{"issue": change.Issue},
		}, BuildChange, change)
		if err == nil {
			err = started.Get(ctx, &url)
			return url, err
		}
		var open *serviceerror.WorkflowExecutionAlreadyStarted
		if !errors.As(err, &open) {
			return "", err
		}
		left, err := temporal.DescribeWorkflowExecution(ctx, change.Repository, open.RunId)
		if err != nil {
			return "", err
		}
		var issue int
		memo := left.GetWorkflowExecutionInfo().GetMemo().GetFields()["issue"]
		if err := converter.GetDefaultDataConverter().FromPayload(memo, &issue); err != nil {
			return "", err
		}
		err = temporal.GetWorkflow(ctx, change.Repository, open.RunId).Get(ctx, &url)
		if issue == change.Issue || ctx.Err() != nil {
			return url, err
		}
		if err != nil {
			annotate(out, "warning", fmt.Sprintf("The build of #%d, which an earlier job left, failed: %s", issue, Reason(err)))
		} else {
			annotate(out, "notice", fmt.Sprintf("Finished #%d first, which an earlier job left: %s", issue, url))
		}
	}
}

// annotation escapes text as GitHub reads it in a workflow command, so that all of it is on the run
// page.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

func annotate(out io.Writer, level, text string) {
	fmt.Fprintf(out, "::%s::%s\n", level, annotation.Replace(text))
}
