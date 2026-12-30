package build_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	commonpb "go.temporal.io/api/common/v1"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	workflowpb "go.temporal.io/api/workflow/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	"github.com/tunnel49/loom/build"
)

// locks records the locks that a flow in Temporal's test environment takes, and when each has ended.
type locks struct {
	mu      sync.Mutex
	started []string // the Workflow ID of each
	ended   []func() // what was true when each ended, as the test checks it
}

// runLocked runs a build of issue 41 of loom-e2e that holds its repository's lock, in Temporal's test environment.
// whenFreed is called when the lock has ended.
func runLocked(t *testing.T, f *fakeGitHub, held *locks, whenFreed func(), prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activitiesOn(server, new(virtualClock))
	a.Register(env)
	env.RegisterWorkflowWithOptions(build.Lock, workflow.RegisterOptions{Name: build.LockType})
	env.SetOnChildWorkflowStartedListener(func(info *workflow.Info, _ workflow.Context, _ converter.EncodedValues) {
		held.mu.Lock()
		defer held.mu.Unlock()
		if info.WorkflowType.Name == build.LockType {
			held.started = append(held.started, info.WorkflowExecution.ID)
		}
	})
	env.SetOnChildWorkflowCompletedListener(func(info *workflow.Info, _ converter.EncodedValue, _ error) {
		if info.WorkflowType.Name == build.LockType && whenFreed != nil {
			whenFreed()
		}
	})
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.Locking(build.BuildChange), build.Change{Repository: "loom-e2e", Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// Scenario: A build that has ended (spec change-build): the lock is the first thing a build does, named after the
// repository alone, and it has ended when the build has.
func TestABuildHoldsTheLock(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2}
	var held locks
	freed := 0
	built, err := runLocked(t, f, &held, func() { freed++ })
	if err != nil || built.Run != runURL(101) {
		t.Fatalf("got %+v, %v", built, err)
	}
	if !slices.Equal(held.started, []string{"loom-e2e"}) || freed != 1 {
		t.Errorf("the locks started are %q and %d ended, want loom-e2e once", held.started, freed)
	}
	if build.LockType != "Lock the repository" {
		t.Errorf("the lock's type is %q", build.LockType)
	}
}

// Scenario: A build is started without the form (spec change-build): the lock is taken already, so no sandbox run starts.
func TestABuildThatIsRefusedTheLock(t *testing.T) {
	f := &fakeGitHub{}
	server := httptest.NewServer(f)
	defer server.Close()
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	activitiesOn(server, new(virtualClock)).Register(env)
	env.RegisterWorkflowWithOptions(build.Lock, workflow.RegisterOptions{Name: build.LockType})
	// A flow that has the lock taken by another, which nothing frees, before it takes its own.
	env.ExecuteWorkflow(func(ctx workflow.Context, c build.Change) (build.Built, error) {
		other := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{WorkflowID: c.Repository})
		if err := workflow.ExecuteChildWorkflow(other, build.LockType, c.Repository).GetChildWorkflowExecution().Get(ctx, nil); err != nil {
			return build.Built{}, err
		}
		return build.Locking(build.BuildChange)(ctx, c)
	}, build.Change{Repository: "loom-e2e", Issue: 42})
	err := env.GetWorkflowError()
	failsWith(t, err, "another flow is open for loom-e2e")
	var app *temporal.ApplicationError
	if !errors.As(err, &app) || app.Type() != "RepositoryLocked" || !app.NonRetryable() {
		t.Errorf("got %v, want the non-retryable RepositoryLocked", err)
	}
	if len(f.starts) != 0 {
		t.Errorf("started %v, want no sandbox run", f.starts)
	}
}

// Scenario: A cancelled build waits for its step's run (spec change-build): the lock lasts until the run has ended.
func TestACancelledBuildKeepsTheLockUntilItsRunHasEnded(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	var held locks
	endedBeforeFree := false
	_, err := runLocked(t, f, &held, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		endedBeforeFree = len(f.runs) > 0 && f.runs[0]["status"] == "completed"
	}, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("implement", 5, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	if !endedBeforeFree || f.cancels != 1 {
		t.Errorf("the lock ended before the run did (run ended: %v, cancels: %d)", endedBeforeFree, f.cancels)
	}
}

// dial gives a client of Temporal's local server.
func dial(t *testing.T, address string) client.Client {
	t.Helper()
	c, err := client.Dial(client.Options{HostPort: address, Namespace: "default"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

// eventually calls check until it says true, as Temporal's list lags a moment.
func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if check() {
			return
		}
	}
	t.Fatalf("after 15 seconds still not: %s", what)
}

// listed gives the workflows of Temporal's namespace as "<ID> <type>".
func listed(t *testing.T, c client.Client) []string {
	t.Helper()
	var all []string
	answer, err := c.ListWorkflow(t.Context(), &workflowservice.ListWorkflowExecutionsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range answer.GetExecutions() {
		all = append(all, w.GetExecution().GetWorkflowId()+" "+w.GetType().GetName())
	}
	slices.Sort(all)
	return all
}

// Scenario: The list of workflows (spec change-build).
func TestTheListOfWorkflows(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	if code, out := job(t.Context(), temporal, github, "41"); code != 0 {
		t.Fatal(out)
	}
	if code, out := jobAt(t.Context(), build.Flows, "review", "c0ff33", temporal, github, "41"); code != 0 {
		t.Fatal(out)
	}
	c := dial(t, temporal)
	want := []string{"loom-e2e Lock the repository", "loom-e2e Lock the repository", "loom-e2e#41 BuildChange", "review loom-e2e#41 review"}
	eventually(t, "the list has the builds and their locks", func() bool { return slices.Equal(listed(t, c), want) })
}

// Scenario: A build that has ended (spec change-build): its name and its timeline, which begins with the lock.
func TestABuildThatHasEnded(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	if code, out := job(t.Context(), temporal, github, "41"); code != 0 {
		t.Fatal(out)
	}
	c := dial(t, temporal)
	var bars []string
	events := c.GetWorkflowHistory(t.Context(), "loom-e2e#41", "", false, enums.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for events.HasNext() {
		e, err := events.Next()
		if err != nil {
			t.Fatal(err)
		}
		switch e.GetEventType() {
		case enums.EVENT_TYPE_START_CHILD_WORKFLOW_EXECUTION_INITIATED:
			bars = append(bars, e.GetStartChildWorkflowExecutionInitiatedEventAttributes().GetWorkflowType().GetName())
		case enums.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED:
			if name := e.GetActivityTaskScheduledEventAttributes().GetActivityType().GetName(); name != "Find the reviewers" {
				bars = append(bars, name)
			}
			// Scenario: The job is lost between two parts (spec agent-sessions): a job that takes the flow up hours later
			// still saves the session. The limit is then the flow's own, 48 hours.
			if a := e.GetActivityTaskScheduledEventAttributes(); a.GetActivityType().GetName() == "Save the session" &&
				a.GetScheduleToCloseTimeout().AsDuration() < 24*time.Hour {
				t.Errorf("the session is given up after %v, also while no job runs", a.GetScheduleToCloseTimeout().AsDuration())
			}
		}
	}
	want := []string{"Lock the repository", "Find the build workflow of the Task", "Start the GitHub run", "Implement", "Save the session", "Find the pull request",
		"Send it to Grafana", // once: it finds no settings, so no more is sent
		"Start the GitHub run", "Review", "Save the session", "Count the review's findings"}
	if !slices.Equal(bars, want) {
		t.Errorf("the timeline has %q, want %q", bars, want)
	}
}

// startOther starts a flow of the build's own type under another name, in Temporal itself and not by the form.
func startOther(t *testing.T, c client.Client, issue int) client.WorkflowRun {
	t.Helper()
	run, err := c.ExecuteWorkflow(t.Context(), client.StartWorkflowOptions{
		ID: build.Change{Repository: "loom-e2e", Issue: issue}.String(), TaskQueue: "loom-e2e",
		Memo: map[string]any{"issue": issue, "flow": "build", "commit": ""},
	}, "BuildChange", build.Change{Repository: "loom-e2e", Issue: issue})
	if err != nil {
		t.Fatal(err)
	}
	return run
}

// opens runs the job of a build of issue 41, which gives a moment to act while its step runs. The run ends only after
// release is called, which the test does when it has acted, so that the time between two reads doesn't matter.
func opens(t *testing.T, f *fakeGitHub, temporal, github string) (ended chan int, release func()) {
	t.Helper()
	reading, ended := make(chan struct{}), make(chan int, 1)
	held := make(chan struct{})
	release = sync.OnceFunc(func() { close(held) })
	t.Cleanup(release)
	f.hold = held
	f.onRead = sync.OnceFunc(func() { close(reading) })
	go func() {
		code, _ := job(t.Context(), temporal, github, "41")
		ended <- code
	}()
	<-reading
	return ended, release
}

// Scenario: A build is started without the form (spec change-build).
func TestABuildStartedWithoutTheForm(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1}
	temporal, github := servers(t, f)
	first, release := opens(t, f, temporal, github)
	err := startOther(t, dial(t, temporal), 42).Get(t.Context(), nil)
	release()
	failsWith(t, err, "another flow is open for loom-e2e")
	if code := <-first; code != 0 {
		t.Errorf("the first build's job ended with %d", code)
	}
	if built := f.startsOf("implement"); len(built) != 1 || built[0]["issue"] != "41" {
		t.Errorf("started %v, want only 41", f.starts)
	}
}

// Scenario: A cancelled build waits for its step's run (spec change-build).
func TestACancelledBuildInTemporalWaitsForItsRun(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	// Only the run of issue 41 is cancelled; those that are started after it succeed.
	f.onStart = func() {
		if len(f.starts) > 1 {
			f.conclusion = ""
		}
	}
	temporal, github := servers(t, f)
	first, release := opens(t, f, temporal, github)
	if err := dial(t, temporal).CancelWorkflow(t.Context(), "loom-e2e#41", ""); err != nil {
		t.Fatal(err)
	}
	release()
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "The step's run: "+runURL(102))
	if c := <-first; c != 1 {
		t.Errorf("the cancelled build's job ended with %d", c)
	}
	if f.together || f.cancels != 1 {
		t.Errorf("a run was started while another went on (%v), cancelled %d times", f.together, f.cancels)
	}
}

// Scenario: A build is terminated (spec change-build): the lock is ended by Temporal a moment later.
func TestATerminatedBuild(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1}
	temporal, github := servers(t, f)
	first, release := opens(t, f, temporal, github)
	if err := dial(t, temporal).TerminateWorkflow(t.Context(), "loom-e2e#41", "", "a test", nil); err != nil {
		t.Fatal(err)
	}
	release()
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "::notice::")
	if built := f.startsOf("implement"); len(built) != 2 || built[1]["issue"] != "42" {
		t.Errorf("started %v, want 41 and then 42", f.starts)
	}
	<-first
}

// laggingList is Temporal just after a flow has ended, while its list still says that the flow runs.
type laggingList struct{ client.Client }

func (laggingList) DescribeWorkflowExecution(_ context.Context, id, _ string) (*workflowservice.DescribeWorkflowExecutionResponse, error) {
	if id == "loom-e2e" {
		return nil, serviceerror.NewNotFound("no lock is held")
	}
	return &workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: &workflowpb.WorkflowExecutionInfo{
		Status: enums.WORKFLOW_EXECUTION_STATUS_COMPLETED}}, nil
}

func (laggingList) ListWorkflow(context.Context, *workflowservice.ListWorkflowExecutionsRequest) (*workflowservice.ListWorkflowExecutionsResponse, error) {
	return &workflowservice.ListWorkflowExecutionsResponse{Executions: []*workflowpb.WorkflowExecutionInfo{{
		Execution: &commonpb.WorkflowExecution{WorkflowId: "loom-e2e#41", RunId: "a-run"},
		Type:      &commonpb.WorkflowType{Name: "BuildChange"},
		Status:    enums.WORKFLOW_EXECUTION_STATUS_RUNNING}}}, nil
}

// Scenario: The build that was left held no lock yet (spec change-build), the case of a list that lags: a flow that has
// ended isn't taken for one that was left, or its old result would be the next job's.
func TestAFlowThatHasEndedIsNotOpen(t *testing.T) {
	if _, found, err := build.OpenFlow(t.Context(), laggingList{}, "loom-e2e"); found || err != nil {
		t.Errorf("found = %v, %v; want none", found, err)
	}
}

// Scenario: Two builds are started at the same moment (spec change-build).
func TestTwoBuildsAreStartedAtTheSameMoment(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1}
	temporal, github := servers(t, f)
	codes := make(chan int, 2)
	for _, issue := range []string{"41", "42"} {
		go func() {
			code, _ := job(t.Context(), temporal, github, issue)
			codes <- code
		}()
	}
	if a, b := <-codes, <-codes; a != 0 || b != 0 {
		t.Errorf("the jobs ended with %d and %d", a, b)
	}
	issues := []string{}
	for _, s := range f.startsOf("implement") {
		issues = append(issues, s["issue"])
	}
	slices.Sort(issues)
	if !slices.Equal(issues, []string{"41", "42"}) || f.together {
		t.Errorf("started %v (together: %v), want 41 and 42 one after the other", f.starts, f.together)
	}
}

// Scenario: The build that was left held no lock yet (spec change-build): it is open, but no worker has run it.
func TestTheBuildThatWasLeftHeldNoLockYet(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	c := dial(t, temporal)
	startOther(t, c, 41)
	eventually(t, "the list shows the build", func() bool {
		return slices.Contains(listed(t, c), "loom-e2e#41 BuildChange")
	})
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "Finished loom-e2e#41 first", "The step's run: "+runURL(103))
	if built := f.startsOf("implement"); len(built) != 2 || built[0]["issue"] != "41" || built[1]["issue"] != "42" {
		t.Errorf("started %v, want 41 and then 42", f.starts)
	}
}
