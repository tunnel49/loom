package build_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// fakeTask answers what the flow task asks of a Task in loom-e2e, and leaves the sandbox runs to a fakeGitHub.
// A Task is issue 7: active, of the type Task, and naming the change count-words, unless a test says otherwise.
type fakeTask struct {
	*fakeGitHub
	state     string   // of the issue; open if empty
	labels    []string // loom:active if nil
	typeName  string   // Task if empty; "none" for an issue without a type
	body      string   // the issue's text; names count-words if empty
	pulls     []fakePull
	changes   []string // folders in openspec/changes on main
	archive   []string // folders in openspec/changes/archive on main
	blockers  []fakeIssue
	pullsFail bool // GitHub refuses to list the pull requests

	mu2     sync.Mutex
	asked   []string
	pullGet int
}

type fakePull struct {
	login, ref string
	number     int
}

type fakeIssue struct {
	number int
	state  string
}

func (f *fakeTask) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const repo = "/repos/tunnel49/loom-e2e/"
	path := r.URL.Path
	if !strings.HasPrefix(path, repo) {
		f.fakeGitHub.ServeHTTP(w, r)
		return
	}
	f.mu2.Lock()
	defer f.mu2.Unlock()
	f.asked = append(f.asked, r.URL.RequestURI())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(page, 1)
	pageOf := func(n int) (from, to int) { return min((page-1)*100, n), min(page*100, n) }
	switch rest := strings.TrimPrefix(path, repo); {
	case rest == "issues/7":
		labels := []any{}
		for _, l := range cmpOr(f.labels, []string{"loom:active"}) {
			labels = append(labels, map[string]any{"name": l})
		}
		var typ any
		if f.typeName != "none" {
			typ = map[string]any{"name": cmpOr([]string{f.typeName}, []string{"Task"})[0]}
			if f.typeName == "" {
				typ = map[string]any{"name": "Task"}
			}
		}
		answer(w, 200, map[string]any{"number": 7, "state": cmpOr([]string{f.state}, []string{"open"})[0], "type": typ, "labels": labels,
			"body": cmpOr([]string{f.body}, []string{"## Change\n\n`count-words`\n"})[0]})
	case rest == "pulls":
		if f.pullsFail {
			answer(w, 502, map[string]any{"message": "Server Error"})
			return
		}
		from, to := pageOf(len(f.pulls))
		list := []any{}
		for _, p := range f.pulls[from:to] {
			list = append(list, map[string]any{"html_url": fmt.Sprintf("https://github.com/tunnel49/loom-e2e/pull/%d", p.number),
				"user": map[string]any{"login": p.login}, "head": map[string]any{"ref": p.ref}})
		}
		answer(w, 200, list)
	case rest == "issues/7/dependencies/blocked_by":
		from, to := pageOf(len(f.blockers))
		list := []any{}
		for _, b := range f.blockers[from:to] {
			list = append(list, map[string]any{"state": b.state, "html_url": fmt.Sprintf("https://github.com/tunnel49/loom-e2e/issues/%d", b.number)})
		}
		answer(w, 200, list)
	case rest == "contents/openspec/changes" || rest == "contents/openspec/changes/archive":
		names := f.changes
		if strings.HasSuffix(rest, "archive") {
			names = f.archive
		}
		if names == nil {
			answer(w, 404, map[string]any{"message": "Not Found"})
			return
		}
		list := []any{}
		for _, n := range names {
			list = append(list, map[string]any{"name": n, "type": "dir"})
		}
		if !strings.HasSuffix(rest, "archive") {
			list = append(list, map[string]any{"name": "archive", "type": "dir"})
		}
		answer(w, 200, list)
	default:
		answer(w, 404, map[string]any{"message": "Not Found"})
	}
}

func cmpOr[T comparable](v, d []T) []T {
	if len(v) == 0 || v[0] == *new(T) {
		return d
	}
	return v
}

// started gives the inputs of the runs that were started.
func (f *fakeTask) started() []map[string]string { return f.fakeGitHub.starts }

func runTask(t *testing.T, f *fakeTask, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Definitions = t.TempDir()
	if err := os.WriteFile(filepath.Join(a.Definitions, "review.yaml"), []byte("result: findings\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.WorkOnTask, build.Change{Repository: "loom-e2e", Issue: 7})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

func newTask() *fakeTask {
	return &fakeTask{fakeGitHub: &fakeGitHub{endsAfter: 1}, changes: []string{"count-words"}, archive: []string{}}
}

// nothingStarted checks that the flow succeeded without starting a step and said why, with every part in its reason.
func nothingStarted(t *testing.T, f *fakeTask, got build.Built, err error, parts ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("the flow failed: %v", err)
	}
	if len(f.started()) != 0 {
		t.Errorf("started %v, want no step", f.started())
	}
	if got.Run != "" || got.PullRequest != "" {
		t.Errorf("got %+v, want no links to a run", got)
	}
	for _, p := range parts {
		if !strings.Contains(got.Nothing, p) {
			t.Errorf("the flow says %q, want %q", got.Nothing, p)
		}
	}
}

func startedStep(t *testing.T, f *fakeTask, step string) {
	t.Helper()
	if s := f.started(); len(s) == 0 || s[0]["step"] != step || s[0]["issue"] != "7" {
		t.Errorf("started %v, want the step %s first, for issue 7", s, step)
	}
	for _, s := range f.started() {
		if s["step"] == "propose" && step != "propose" {
			t.Errorf("started %v, want no propose", f.started())
		}
	}
}

// Scenario: The change is approved (spec active-tasks).
func TestTheChangeIsApproved(t *testing.T) {
	f := newTask()
	got, err := runTask(t, f)
	if err != nil || got.Run != runURL(101) || got.PullRequest != pullRequest {
		t.Errorf("got %+v, %v; want links to the build", got, err)
	}
	startedStep(t, f, "implement")
}

// Scenario: The change isn't written yet (spec active-tasks), also when its name is in backticks.
func TestTheChangeIsntWrittenYet(t *testing.T) {
	for name, body := range map[string]string{
		"plain":     "Words.\n\n## Change\ncount-words\n",
		"backticks": "## Change\n\n`count-words`\n\n## More\nx\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newTask()
			f.body, f.changes = body, []string{"other-change"}
			got, err := runTask(t, f)
			if err != nil || got.Run != runURL(101) || got.PullRequest != pullRequest {
				t.Errorf("got %+v, %v; want links to the run and its pull request", got, err)
			}
			if len(f.started()) != 1 {
				t.Errorf("started %v, want one run", f.started())
			}
			startedStep(t, f, "propose")
		})
	}
}

// Scenario: A blocked Task without a change (spec active-tasks).
func TestABlockedTaskWithoutAChange(t *testing.T) {
	f := newTask()
	f.changes = nil
	f.blockers = []fakeIssue{{9, "open"}}
	_, err := runTask(t, f)
	if err != nil {
		t.Fatal(err)
	}
	startedStep(t, f, "propose")
}

// Scenario: An issue without the label (spec active-tasks), and a closed issue.
func TestAnIssueWithoutTheLabel(t *testing.T) {
	f := newTask()
	f.labels = []string{"loom:queued"}
	got, err := runTask(t, f)
	nothingStarted(t, f, got, err, "isn't active")

	f = newTask()
	f.state = "closed"
	got, err = runTask(t, f)
	nothingStarted(t, f, got, err, "closed")
}

// Scenario: Another type of issue (spec active-tasks), and an issue without a type.
func TestAnotherTypeOfIssue(t *testing.T) {
	for _, typ := range []string{"Story", "none"} {
		f := newTask()
		f.typeName = typ
		got, err := runTask(t, f)
		nothingStarted(t, f, got, err, "Tasks only")
	}
}

// Scenario: The change waits for approval (spec active-tasks), also when the code's pull request is open.
func TestTheChangeWaitsForApproval(t *testing.T) {
	for _, branch := range []string{"propose/7-count-words", "implement/7-count-words"} {
		f := newTask()
		f.changes = nil
		f.pulls = []fakePull{{"tunnel49-loom-finalize[bot]", branch, 12}}
		got, err := runTask(t, f)
		nothingStarted(t, f, got, err, "https://github.com/tunnel49/loom-e2e/pull/12")
	}
}

// Scenario: The change waits for approval (spec active-tasks), when the open pull request is for issue 41, or isn't the factory's.
func TestAnotherIssuesPullRequestDoesntWait(t *testing.T) {
	f := newTask()
	f.changes = nil
	f.pulls = []fakePull{
		{"tunnel49-loom-finalize[bot]", "propose/41-count-words", 12},
		{"someone", "propose/7-count-words", 13},
		{"tunnel49-loom-finalize[bot]", "fix/7-count-words", 14},
	}
	if _, err := runTask(t, f); err != nil {
		t.Fatal(err)
	}
	startedStep(t, f, "propose")
}

// Scenario: The change waits for approval (spec active-tasks), when there are more open pull requests than one answer holds.
func TestTheChangeWaitsAmongManyPullRequests(t *testing.T) {
	f := newTask()
	f.changes = nil
	for i := range 130 {
		f.pulls = append(f.pulls, fakePull{"someone", fmt.Sprintf("feature-%d", i), 100 + i})
	}
	f.pulls = append(f.pulls, fakePull{"tunnel49-loom-finalize[bot]", "propose/7-count-words", 300})
	got, err := runTask(t, f)
	nothingStarted(t, f, got, err, "pull/300")
}

// Scenario: The change is approved and the Task is blocked (spec active-tasks).
func TestTheChangeIsApprovedAndTheTaskIsBlocked(t *testing.T) {
	f := newTask()
	f.blockers = []fakeIssue{{9, "open"}, {10, "closed"}}
	got, err := runTask(t, f)
	nothingStarted(t, f, got, err, "issues/9")
	if strings.Contains(got.Nothing, "issues/10") {
		t.Errorf("the flow says %q, which links a closed issue", got.Nothing)
	}
}

// Scenario: The blocking issue is closed (spec active-tasks).
func TestTheBlockingIssueIsClosed(t *testing.T) {
	f := newTask()
	f.blockers = []fakeIssue{{9, "closed"}}
	if _, err := runTask(t, f); err != nil {
		t.Fatal(err)
	}
	startedStep(t, f, "implement")
}

// Scenario: The change is built already (spec active-tasks), also when another archived change ends in the same words.
func TestTheChangeIsBuiltAlready(t *testing.T) {
	f := newTask()
	f.changes = nil
	f.archive = []string{"2026-12-01-count-words"}
	got, err := runTask(t, f)
	nothingStarted(t, f, got, err, "is built")

	f = newTask()
	f.changes = nil
	f.archive = []string{"2026-12-01-more-count-words", "2026-12-01-count-words-again", "count-words"}
	if _, err := runTask(t, f); err != nil {
		t.Fatal(err)
	}
	startedStep(t, f, "propose")
}

// Scenario: A Task that names no change (spec active-tasks).
func TestATaskThatNamesNoChange(t *testing.T) {
	for _, body := range []string{"Count the words.\n", "## Change\n\n## Limits\n", "## Change\nTBD\n", "## Change\narchive\n", "## Change\n../specs\n"} {
		f := newTask()
		f.body = body
		f.changes = append(f.changes, "archive")
		_, err := runTask(t, f)
		failsWith(t, err, "names no change")
		if len(f.started()) != 0 {
			t.Errorf("%q: started %v, want no step", body, f.started())
		}
	}
}

// Scenario: GitHub doesn't answer (spec active-tasks).
func TestGitHubDoesntSayWhichPullRequestsAreOpen(t *testing.T) {
	f := newTask()
	f.pullsFail = true
	_, err := runTask(t, f)
	failsWith(t, err, "Server Error")
	if len(f.started()) != 0 {
		t.Errorf("started %v, want no step", f.started())
	}
}

// Scenario: An active Task gets the phase that is due (spec active-tasks), when the form starts the flow by its name.
func TestTheFormStartsTheFlowTask(t *testing.T) {
	f := newTask()
	f.changes = nil
	temporal := temporalServer(t)
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	code, out := jobOf(t.Context(), build.Flows, "task", temporal.FrontendHostPort(), gh.URL, "7")
	ends(t, code, 0, out, "::notice::Built: "+pullRequest, runURL(101))

	g := newTask()
	g.labels = []string{"x"}
	gh2 := httptest.NewServer(g)
	t.Cleanup(gh2.Close)
	code, out = jobOf(t.Context(), build.Flows, "task", temporal.FrontendHostPort(), gh2.URL, "7")
	ends(t, code, 0, out, "No step was started", "isn't active")
}
