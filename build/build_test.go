package build_test

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// fakeGitHub answers the GitHub Actions calls a build makes. What it does depends on how often it was
// asked, not on the time, which Temporal's test environment skips.
type fakeGitHub struct {
	refuse      string // refuses to start a run, with this message
	loseAnswer  bool   // starts the first run, then answers 502
	listedAfter int    // how many times the list of runs lacks the new run
	endsAfter   int    // how many reads find a run still going
	neverEnds   bool   // unless it is cancelled
	conclusion  string // how the run ends; success if empty
	failedReads int    // how many reads are answered with 502 first
	endedFirst  bool   // refuses to cancel the run, since it has ended
	noArtifact  bool   // implement's run has no artifact
	review      *fakeReview
	onStart     func() // called while a run is being started
	onRead      func() // called when a run is read

	mu      sync.Mutex
	runs    []map[string]any // newest first, as GitHub lists them
	starts  []map[string]string
	cancels int

	together bool // a run was started while another was going
}

// fakeReview is how the review's run goes: as a success that found nothing, if nil.
type fakeReview struct {
	refuse     string // refuses to start it, with this message
	conclusion string // how it ends; success if empty
	neverEnds  bool   // unless it is cancelled
	counts     string // its review.json
}

const runs = "/repos/tunnel49/loom/actions/runs/"

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer a-token" {
		answer(w, 401, map[string]any{"message": "Bad credentials"})
		return
	}
	switch path := r.URL.Path; {
	case r.Method == "POST" && path == "/repos/tunnel49/loom/actions/workflows/sandbox.yaml/dispatches":
		var body struct {
			Ref    string
			Inputs map[string]string
			Return bool `json:"return_run_details"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if f.refuse != "" || body.Ref != "main" || !body.Return {
			answer(w, 422, map[string]any{"message": f.refuse})
			return
		}
		if body.Inputs["step"] == "review" && f.review != nil {
			if f.review.refuse != "" {
				answer(w, 422, map[string]any{"message": f.review.refuse})
				return
			}
			f.neverEnds, f.conclusion = f.review.neverEnds, f.review.conclusion
		}
		if len(f.starts) > 0 && f.runs[0]["status"] != "completed" {
			f.together = true
		}
		f.starts = append(f.starts, body.Inputs)
		id := 100 + len(f.starts)
		f.add(id, fmt.Sprintf("%s %s#%s", body.Inputs["step"], body.Inputs["repository"], body.Inputs["issue"]), time.Now())
		if f.onStart != nil {
			f.onStart()
		}
		if f.loseAnswer {
			f.loseAnswer = false
			answer(w, 502, map[string]any{"message": "Server Error"})
			return
		}
		answer(w, 200, map[string]any{"workflow_run_id": id})
	case r.Method == "GET" && path == "/repos/tunnel49/loom/actions/workflows/sandbox.yaml/runs":
		list := f.runs
		if f.listedAfter != 0 {
			f.listedAfter--
			list = slices.DeleteFunc(slices.Clone(list), func(r map[string]any) bool { return r["id"].(int) > 100 })
		}
		answer(w, 200, map[string]any{"workflow_runs": list})
	case r.Method == "GET" && len(f.runs) > 0 && path == runs+fmt.Sprint(f.runs[0]["id"]):
		if f.onRead != nil {
			f.onRead()
		}
		if f.failedReads > 0 {
			f.failedReads--
			answer(w, 502, map[string]any{"message": "Server Error"})
			return
		}
		run := f.runs[0]
		if f.endsAfter > 0 {
			f.endsAfter--
		} else if !f.neverEnds && run["status"] != "completed" {
			run["status"], run["conclusion"] = "completed", "success"
			if f.conclusion != "" {
				run["conclusion"] = f.conclusion
			}
		}
		answer(w, 200, run)
	case r.Method == "GET" && len(f.runs) > 0 && path == runs+fmt.Sprintf("%d/artifacts", f.runs[0]["id"]):
		// The artifact's ID is the run's.
		list := []any{map[string]any{"id": f.runs[0]["id"]}}
		wanted := map[string]string{"implement": "pull-request", "propose": "pull-request", "review": "review"}[f.starts[len(f.starts)-1]["step"]]
		if r.URL.Query().Get("name") != wanted || f.noArtifact {
			list = []any{}
		}
		answer(w, 200, map[string]any{"artifacts": list})
	case r.Method == "GET" && len(f.runs) > 0 && path == fmt.Sprintf("/repos/tunnel49/loom/actions/artifacts/%d/zip", f.runs[0]["id"]):
		http.Redirect(w, r, "/stored", http.StatusFound)
	case r.Method == "GET" && path == "/stored":
		last := f.starts[len(f.starts)-1]
		name, content := "pull-request.json", fmt.Sprintf(`{"repository":"tunnel49/%s","number":8,"commit":"c0ff33","step":"implement","issue":41}`, last["repository"])
		if last["step"] == "review" {
			name, content = "review.json", `{"commit":"c0ff33","block":0,"soon":0,"note":0}`
			if f.review != nil && f.review.counts != "" {
				content = f.review.counts
			}
		}
		z := zip.NewWriter(w)
		file, _ := z.Create(name)
		_, _ = file.Write([]byte(content))
		_ = z.Close()
	case r.Method == "POST" && len(f.runs) > 0 && path == runs+fmt.Sprintf("%d/cancel", f.runs[0]["id"]):
		f.cancels++
		f.neverEnds, f.endsAfter, f.conclusion = false, 1, "cancelled" // it takes a moment
		if f.endedFirst {
			answer(w, 409, map[string]any{"message": "Cannot cancel a workflow run that is completed."})
			return
		}
		answer(w, 202, map[string]any{})
	default:
		answer(w, 404, map[string]any{"message": "Not Found"})
	}
}

func (f *fakeGitHub) add(id int, title string, created time.Time) {
	f.runs = append([]map[string]any{{"id": id, "display_title": title, "status": "in_progress",
		"created_at": created.UTC().Format(time.RFC3339), "html_url": runURL(id)}}, f.runs...)
}

func runURL(id int) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom/actions/runs/%d", id)
}

func answer(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func activities(server *httptest.Server) *build.Activities {
	return &build.Activities{GitHub: build.GitHub{
		URL: server.URL, Repository: "tunnel49/loom", Ref: "main", Token: "a-token"}}
}

// run builds issue 41 of loom-e2e in Temporal's test environment and gives the build's result.
func run(t *testing.T, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	return runIn(t, "loom-e2e", f, prepare...)
}

// runIn is run for another repository.
func runIn(t *testing.T, repository string, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	env.RegisterActivity(activities(server))
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.BuildChange, build.Change{Repository: repository, Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// startedOnce checks that the step implement was started once, and before any other.
func startedOnce(t *testing.T, f *fakeGitHub) {
	t.Helper()
	want := map[string]string{"step": "implement", "repository": "loom-e2e", "issue": "41"}
	if len(f.starts) == 0 || !maps.Equal(f.starts[0], want) || len(f.startsOf("implement")) != 1 {
		t.Errorf("started %v, want once %v", f.starts, want)
	}
}

// startsOf gives what each run of a step was started with.
func (f *fakeGitHub) startsOf(step string) []map[string]string {
	return slices.DeleteFunc(slices.Clone(f.starts), func(s map[string]string) bool { return s["step"] != step })
}

func succeeds(t *testing.T, f *fakeGitHub) {
	t.Helper()
	built, err := run(t, f)
	if err != nil || built.Run != runURL(101) || built.NoReview != "" {
		t.Errorf("got %+v, %v; want a link to run 101", built, err)
	}
}

func failsWith(t *testing.T, err error, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if err == nil || !strings.Contains(build.Reason(err), p) {
			t.Errorf("got %v, want it to say %q", err, p)
		}
	}
}

// Scenario: The step succeeds (spec change-build).
func TestTheStepSucceeds(t *testing.T) {
	f := &fakeGitHub{endsAfter: 3}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The step doesn't succeed (spec change-build).
func TestTheStepDoesntSucceed(t *testing.T) {
	for _, conclusion := range []string{"failure", "cancelled"} {
		_, err := run(t, &fakeGitHub{endsAfter: 1, conclusion: conclusion})
		failsWith(t, err, conclusion, runURL(101))
	}
}

// Scenario: GitHub refuses to start the step (spec change-build).
func TestGitHubRefusesToStartTheStep(t *testing.T) {
	f := &fakeGitHub{refuse: "Unexpected inputs provided"}
	_, err := run(t, f)
	failsWith(t, err, "Unexpected inputs provided")
	if len(f.starts) != 0 || strings.Contains(build.Reason(err), "may have been started") {
		t.Errorf("started %v, and says %v", f.starts, err)
	}
}

// Case: a read that GitHub fails to answer is tried again
func TestAFailedReadIsTriedAgain(t *testing.T) {
	succeeds(t, &fakeGitHub{failedReads: 2})
}

// Case: GitHub doesn't know a run yet right after it was started, which is no error to report
func TestARunThatGitHubDoesntKnowYet(t *testing.T) {
	server := httptest.NewServer(&fakeGitHub{})
	t.Cleanup(server.Close)
	a := activities(server)
	env := new(testsuite.WorkflowTestSuite).NewTestActivityEnvironment()
	env.RegisterActivity(a)
	_, err := env.ExecuteActivity(a.StepResult, int64(101))
	var app *temporal.ApplicationError
	if !errors.As(err, &app) || app.Category() != temporal.ApplicationErrorCategoryBenign || app.NonRetryable() {
		t.Errorf("got %v, want a benign error that is tried again", err)
	}
}

// Scenario: GitHub's answer is lost (spec change-build).
func TestAnswerLost(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: GitHub's answer is lost and the run is listed late (spec change-build).
func TestAnswerLostAndRunListedLate(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: 10}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The run never shows up (spec change-build).
func TestTheRunNeverShowsUp(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: -1}
	_, err := run(t, f)
	failsWith(t, err, "Server Error", "may have been started")
	startedOnce(t, f)
}

// Scenario: An earlier run of the same issue (spec change-build).
func TestAnEarlierRunOfTheSameIssue(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: 3}
	f.add(99, "implement loom-e2e#41", time.Now().Add(-time.Minute))
	f.add(98, "implement loom-e2e#42", time.Now().Add(time.Second))
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The step takes too long (spec change-build).
func TestTheStepTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f)
	failsWith(t, err, "took longer than 2h")
	stopped(t, f)
}

// Scenario: The build is cancelled (spec change-build).
func TestTheBuildIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		env.RegisterDelayedCallback(env.CancelWorkflow, time.Hour)
	})
	if !temporal.IsCanceledError(err) || build.Reason(err) != "the build was cancelled" {
		t.Errorf("got %v, want cancelled", err)
	}
	stopped(t, f)
}

// Scenario: The build is cancelled while its step is being started (spec change-build).
func TestTheBuildIsCancelledWhileItsStepIsBeingStarted(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.onStart = func() { env.CancelWorkflow(); time.Sleep(100 * time.Millisecond) }
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	stopped(t, f)
}

// Scenario: The step ends just before it is stopped (spec change-build).
func TestTheStepEndsJustBeforeItIsStopped(t *testing.T) {
	_, err := run(t, &fakeGitHub{neverEnds: true, endedFirst: true})
	failsWith(t, err, "took longer than 2h")
	if strings.Contains(build.Reason(err), "Cannot cancel") {
		t.Errorf("got %v", err)
	}
}

// stopped checks that the build stopped its step's run and waited for it to end.
func stopped(t *testing.T, f *fakeGitHub) {
	t.Helper()
	if f.cancels != 1 || f.runs[0]["status"] != "completed" {
		t.Errorf("the run was cancelled %d times and is %s", f.cancels, f.runs[0]["status"])
	}
}
