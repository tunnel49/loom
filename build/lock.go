package build

import (
	"fmt"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// The names by which Temporal's page shows the lock, in plain words.
const (
	// lockType is the type of the lock's workflow, and the name of its bar in a flow's timeline.
	lockType = "Lock the repository"
	// freeSignal is the signal by which a flow frees the lock.
	freeSignal = "Free the repository"
	// locked is the type of the error of a flow that is refused the lock.
	locked = "RepositoryLocked"
)

// Lock is the workflow of a repository's lock. It is named after the repository alone, so that Temporal refuses a second
// one, and it lasts until the flow that holds it frees it with a signal. Its parent is that flow.
func Lock(ctx workflow.Context, repository string) error {
	// A cancelled flow still waits for its step's run to end, and the lock lasts until the flow frees it.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	workflow.GetSignalChannel(uncancelled, freeSignal).Receive(uncancelled, nil)
	return nil
}

// Locking gives a flow the lock of its repository: whichever flow it is, it needs no code of its own for that.
func Locking(flow Flow) Flow {
	return func(ctx workflow.Context, c Change) (Built, error) {
		// The lock is the flow's own to free, also when the flow is cancelled, which the SDK passes on to a child.
		uncancelled, done := workflow.NewDisconnectedContext(ctx)
		defer done()
		lock := workflow.ExecuteChildWorkflow(workflow.WithChildOptions(uncancelled, workflow.ChildWorkflowOptions{
			WorkflowID:        c.Repository,
			ParentClosePolicy: enums.PARENT_CLOSE_POLICY_TERMINATE,
			StaticSummary:     "Holds " + c.Repository + " for " + c.String(),
		}), lockType, c.Repository)
		if err := lock.GetChildWorkflowExecution().Get(uncancelled, nil); err != nil {
			if temporal.IsWorkflowExecutionAlreadyStartedError(err) {
				return Built{}, temporal.NewNonRetryableApplicationError(
					fmt.Sprintf("another flow is open for %s", c.Repository), locked, nil)
			}
			return Built{}, err
		}
		built, err := flow(ctx, c)
		// The lock ends once it is freed. A flow that is cancelled has no more runs by now.
		if sigErr := lock.SignalChildWorkflow(uncancelled, freeSignal, nil).Get(uncancelled, nil); sigErr == nil {
			_ = lock.Get(uncancelled, nil)
		}
		return built, err
	}
}
