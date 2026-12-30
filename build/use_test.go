package build_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/tunnel49/loom/build"
)

// temporalServer starts Temporal's local server, the program that LOOM_TEMPORAL names. Without it the
// test is skipped, but fails in ci.
func temporalServer(t *testing.T) *testsuite.DevServer {
	t.Helper()
	program := os.Getenv("LOOM_TEMPORAL")
	if program == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("LOOM_TEMPORAL is not set")
		}
		t.Skip("no Temporal server: LOOM_TEMPORAL is not set")
	}
	t.Parallel()
	// Tests that run against Temporal's server wait for a lost job (4 heartbeats, two minutes at 30 seconds) and between tries. They run
	// after the serial tests, which check the 30 seconds with a stand-in clock, have ended, but only if the test is parallel:
	// a test with subtests that call this has to call t.Parallel itself before them, as a subtest's t.Parallel
	// waits only for its parent.
	build.ShortenWaits(t)
	var lastErr error
	for try := 1; try <= startTries; try++ {
		ctx, cancel := context.WithCancel(context.Background())
		watch := &watchForAddressInUse{out: os.Stderr, cancel: cancel}
		server, err := testsuite.StartDevServer(ctx, testsuite.DevServerOptions{ExistingPath: program, LogLevel: "error", Stderr: watch})
		if err == nil {
			// The context stays valid until the test has ended.
			t.Cleanup(func() {
				_ = server.Stop()
				cancel()
			})
			return server
		}
		cancel()
		if !watch.seen() {
			t.Fatal(err)
		}
		lastErr = err
		t.Logf("the server found its port taken (try %d of %d): %v", try, startTries, err)
	}
	t.Fatalf("the server found its port taken in each of %d tries: %v", startTries, lastErr)
	return nil
}

// startTries is how many times a server is started when another one has taken a port that it picks itself.
const startTries = 5

// watchForAddressInUse passes what the server writes on to out, looks for "address already in use" in it, also when the words are
// split over two writes, and cancels the context of that start when it finds them.
type watchForAddressInUse struct {
	out    io.Writer
	cancel context.CancelFunc
	mu     sync.Mutex
	tail   string
	found  bool
}

const addressInUse = "address already in use"

func (w *watchForAddressInUse) Write(p []byte) (int, error) {
	w.mu.Lock()
	text := w.tail + string(p)
	if !w.found && strings.Contains(text, addressInUse) {
		w.found = true
		w.cancel()
	}
	if len(text) >= len(addressInUse) {
		text = text[len(text)-len(addressInUse)+1:]
	}
	w.tail = text
	w.mu.Unlock()
	return w.out.Write(p)
}

func (w *watchForAddressInUse) seen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.found
}

// Scenario: none (a helper of the tests in build/, no spec scenario): the writer finds the words in one write, split over two, and not
// when they are not there.
func TestTheWriterFindsAddressInUse(t *testing.T) {
	for name, tc := range map[string]struct {
		writes []string
		found  bool
	}{
		"in one write":    {[]string{"failed listening: bind: address already in use\n"}, true},
		"split over two":  {[]string{"bind: address already", " in use\n"}, true},
		"split over many": {[]string{"bind: addr", "ess alre", "ady in", " use"}, true},
		"not there":       {[]string{"bind: address ", "taken\n", "already in the log, in use"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			cancelled := false
			w := &watchForAddressInUse{out: &out, cancel: func() { cancelled = true }}
			for _, s := range tc.writes {
				if n, err := w.Write([]byte(s)); err != nil || n != len(s) {
					t.Fatalf("Write = %d, %v", n, err)
				}
			}
			if w.seen() != tc.found || cancelled != tc.found {
				t.Errorf("seen = %v, cancelled = %v, want %v", w.seen(), cancelled, tc.found)
			}
			if out.String() != strings.Join(tc.writes, "") {
				t.Errorf("passed on %q", out.String())
			}
		})
	}
}

// aBuild runs a stand-in for a build of loom-e2e to its end: a workflow with one Activity that
// succeeds at the given try, one second apart. onTry is told of each try, and says how long after it the next one
// comes when that isn't a second.
func aBuild(t *testing.T, server *testsuite.DevServer, succeedsAt int32, onTry func(client.WorkflowRun, int32) time.Duration) {
	t.Helper()
	aBuildNamed(t, server, "loom-e2e", "loom-e2e", false, succeedsAt, onTry)
}

// aBuildNamed is aBuild under a Workflow ID, for the repository that is the Task Queue. A build that holds a lock does
// so as the flows do.
func aBuildNamed(t *testing.T, server *testsuite.DevServer, id, repository string, locking bool, succeedsAt int32, onTry func(client.WorkflowRun, int32) time.Duration) {
	t.Helper()
	c := server.Client()
	w := worker.New(c, repository, worker.Options{})
	started := make(chan client.WorkflowRun, 1)
	flow := func(ctx workflow.Context, _ build.Change) (build.Built, error) {
		return build.Built{}, workflow.ExecuteActivity(workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 10 * time.Second,
			RetryPolicy:         &temporal.RetryPolicy{InitialInterval: time.Second, BackoffCoefficient: 1},
		}), "try").Get(ctx, nil)
	}
	if locking {
		flow = build.Locking(flow)
	}
	w.RegisterWorkflowWithOptions(flow, workflow.RegisterOptions{Name: "build"})
	w.RegisterWorkflowWithOptions(build.Lock, workflow.RegisterOptions{Name: build.LockType})
	w.RegisterActivityWithOptions(func(ctx context.Context) error {
		n := activity.GetInfo(ctx).Attempt
		var next time.Duration
		if onTry != nil {
			run := <-started
			started <- run
			next = onTry(run, n)
		}
		if n < succeedsAt {
			return temporal.NewApplicationErrorWithOptions("not yet", "", temporal.ApplicationErrorOptions{NextRetryDelay: next})
		}
		return nil
	}, activity.RegisterOptions{Name: "try"})
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()
	run, err := c.ExecuteWorkflow(t.Context(), client.StartWorkflowOptions{ID: id, TaskQueue: repository}, "build", build.Change{Repository: repository, Issue: 1})
	if err != nil {
		t.Fatal(err)
	}
	started <- run
	_ = run.Get(t.Context(), nil)
}

// fakeIssues is the part of GitHub that keeps loom's issues.
type fakeIssues struct{ opened []issue }

type issue struct {
	Title, Body string
	Assignees   []string
}

func (f *fakeIssues) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Header.Get("Authorization") != "Bearer a-token":
		answer(w, 401, map[string]any{"message": "Bad credentials"})
	case r.Method == "GET" && r.URL.Path == "/search/issues":
		q := r.URL.Query().Get("q")
		if !strings.Contains(q, "repo:tunnel49/loom ") || strings.Contains(q, "state:") {
			answer(w, 422, map[string]any{"message": "searched for " + q})
			return
		}
		// GitHub's search is loose, so it gives issues with other titles too.
		items := []map[string]any{{"title": "Temporal passed something else"}}
		for _, i := range f.opened {
			items = append(items, map[string]any{"title": i.Title})
		}
		answer(w, 200, map[string]any{"items": items})
	case r.Method == "POST" && r.URL.Path == "/repos/tunnel49/loom/issues":
		var i issue
		_ = json.NewDecoder(r.Body).Decode(&i)
		f.opened = append(f.opened, i)
		answer(w, 201, map[string]any{})
	default:
		answer(w, 404, map[string]any{"message": "no " + r.Method + " " + r.URL.Path})
	}
}

// at is a point in the current month that is after every build of the test.
func at() time.Time { return time.Now().UTC().Add(time.Second) }

// report runs the report and gives its exit code, what it shows and what it says went wrong. settings
// replace the usual ones, with which no limit is near.
func report(t *testing.T, address string, f *fakeIssues, now time.Time, settings map[string]string) (int, string, string) {
	t.Helper()
	github := httptest.NewServer(f)
	defer github.Close()
	env := map[string]string{
		"TEMPORAL_ADDRESS": address, "TEMPORAL_NAMESPACE": "default",
		"TEMPORAL_PRICE": "55", "TEMPORAL_CREDIT": "150",
		"TEMPORAL_CREDIT_ENDS": now.AddDate(0, 0, 60).Format(time.DateOnly),
		"GITHUB_API_URL":       github.URL, "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": "a-token",
		"GITHUB_TRIGGERING_ACTOR": "an-operator", "REPOSITORY": "loom-e2e",
	}
	for name, value := range settings {
		env[name] = value
	}
	var out, problems bytes.Buffer
	code := build.ReportUse(t.Context(), now, func(name string) string { return env[name] }, &out, &problems)
	return code, out.String(), problems.String()
}

// row gives the Actions and the cost that the report shows in the row with this name.
func row(t *testing.T, out, name string) (int, string) {
	t.Helper()
	m := regexp.MustCompile(`(?m)^\| ` + name + ` \| (\d+) \| (\$[\d.]+) \|$`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no row %q in:\n%s", name, out)
	}
	n, _ := strconv.Atoi(m[1])
	return n, m[2]
}

func opened(t *testing.T, f *fakeIssues, title string, parts ...string) {
	t.Helper()
	if len(f.opened) != 1 || f.opened[0].Title != title {
		t.Fatalf("opened %+v, want one issue %q", f.opened, title)
	}
	if a := f.opened[0].Assignees; len(a) != 1 || a[0] != "an-operator" {
		t.Errorf("assigned to %v", a)
	}
	for _, p := range parts {
		if !strings.Contains(f.opened[0].Body, p) {
			t.Errorf("the issue says %q, want %q", f.opened[0].Body, p)
		}
	}
}

// Scenario: A build that tried several times (spec temporal-use).
// Scenario: Below every limit (spec temporal-use).
func TestABuildThatTriedSeveralTimes(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)
	aBuild(t, server, 3, nil)
	f := &fakeIssues{}
	code, out, problems := report(t, server.FrontendHostPort(), f, at(), nil)
	if code != 0 || problems != "" {
		t.Fatalf("ended with %d: %s", code, problems)
	}
	if n, cost := row(t, out, "The last build of loom-e2e"); n != 4 || cost != "$0.0002" {
		t.Errorf("the last build has %d Actions for %s, want 4 for $0.0002", n, cost)
	}
	for _, name := range []string{"This month", "All builds kept"} {
		if n, _ := row(t, out, name); n != 6 {
			t.Errorf("%s has %d Actions, want 6", name, n)
		}
	}
	if len(f.opened) != 0 {
		t.Errorf("opened %+v", f.opened)
	}
}

// Scenario: A build that held a lock (spec temporal-use).
func TestABuildThatHeldALock(t *testing.T) {
	server := temporalServer(t)
	aBuildNamed(t, server, "loom-e2e#41", "loom-e2e", true, 1, nil)
	code, out, problems := report(t, server.FrontendHostPort(), &fakeIssues{}, at(), nil)
	if code != 0 || problems != "" {
		t.Fatalf("ended with %d: %s", code, problems)
	}
	// The build's start and its try, and the lock's start and its signal.
	for _, name := range []string{"The last build of loom-e2e", "This month", "All builds kept"} {
		if n, _ := row(t, out, name); n != 4 {
			t.Errorf("%s has %d Actions, want 4", name, n)
		}
	}
}

// Scenario: Builds with the old and the new name (spec temporal-use).
func TestBuildsWithTheOldAndTheNewName(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)                                        // loom-e2e: 2 Actions
	aBuildNamed(t, server, "loom-e2e#41", "loom-e2e", false, 2, nil) // 3 Actions, the last of loom-e2e
	aBuildNamed(t, server, "loom#7", "loom", false, 1, nil)          // 2 Actions, of another repository
	_, out, _ := report(t, server.FrontendHostPort(), &fakeIssues{}, at(), nil)
	if n, _ := row(t, out, "The last build of loom-e2e"); n != 3 {
		t.Errorf("the last build has %d Actions, want 3", n)
	}
	if n, _ := row(t, out, "All builds kept"); n != 7 {
		t.Errorf("all builds have %d Actions, want 7", n)
	}
}

// Scenario: A build that was cancelled between two tries (spec temporal-use).
func TestABuildThatWasCancelledBetweenTwoTries(t *testing.T) {
	server := temporalServer(t)
	c := server.Client()
	aBuild(t, server, 100, func(run client.WorkflowRun, try int32) time.Duration {
		if try < 3 {
			return 0
		}
		// The fourth try is an hour away, so that however slow the machine is, the build is cancelled before it.
		go func() {
			for ; t.Context().Err() == nil; time.Sleep(50 * time.Millisecond) {
				d, err := c.DescribeWorkflowExecution(t.Context(), run.GetID(), run.GetRunID()) //nolint:staticcheck // the newer call wraps the same answer
				if err == nil && len(d.GetPendingActivities()) == 1 && d.GetPendingActivities()[0].GetAttempt() == 4 {
					_ = c.CancelWorkflow(t.Context(), run.GetID(), run.GetRunID())
					return
				}
			}
		}()
		return time.Hour
	})
	_, out, _ := report(t, server.FrontendHostPort(), &fakeIssues{}, at(), nil)
	if n, _ := row(t, out, "The last build of loom-e2e"); n != 4 {
		t.Errorf("%d Actions, want 4", n)
	}
}

// Scenario: Builds of an earlier month (spec temporal-use).
func TestBuildsOfAnEarlierMonth(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)
	_, out, _ := report(t, server.FrontendHostPort(), &fakeIssues{}, at().AddDate(0, 1, 5), nil)
	if n, _ := row(t, out, "This month"); n != 0 {
		t.Errorf("this month has %d Actions, want 0", n)
	}
	if n, _ := row(t, out, "All builds kept"); n != 2 {
		t.Errorf("all builds have %d Actions, want 2", n)
	}
}

// Scenario: The use can't be read (spec temporal-use).
func TestTheUseCantBeRead(t *testing.T) {
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()
	code, _, problems := report(t, closed.Addr().String(), &fakeIssues{}, at(), nil)
	if code != 1 || !strings.Contains(problems, "connection refused") {
		t.Errorf("ended with %d: %s", code, problems)
	}
}

// Scenario: The month passes 1 dollar (spec temporal-use).
// Scenario: The issue exists already (spec temporal-use).
func TestTheMonthPassesOneDollar(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)
	f, now := &fakeIssues{}, at()
	for range 2 { // two Actions at 0.60 dollars
		if code, _, problems := report(t, server.FrontendHostPort(), f, now, map[string]string{"TEMPORAL_PRICE": "600000"}); code != 0 {
			t.Fatal(problems)
		}
		opened(t, f, "Temporal passed $1 in "+now.Format("January 2006"), "2 Actions", "$1.20")
	}
}

// Scenario: Half the credit is used (spec temporal-use).
func TestHalfTheCreditIsUsed(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)
	settings := map[string]string{"TEMPORAL_PRICE": "400000", "TEMPORAL_CREDIT": "1"} // $0.80 of $1
	f := &fakeIssues{}
	if code, _, problems := report(t, server.FrontendHostPort(), f, at(), settings); code != 0 {
		t.Fatal(problems)
	}
	opened(t, f, "Half of Temporal's credit is used", "$0.80", "$0.20")

	settings["TEMPORAL_CREDIT_ENDS"] = at().AddDate(0, 0, -1).Format(time.DateOnly)
	f = &fakeIssues{}
	report(t, server.FrontendHostPort(), f, at(), settings)
	if len(f.opened) != 0 {
		t.Errorf("after the credit has ended, opened %+v", f.opened)
	}
}

// Scenario: The credit ends soon (spec temporal-use).
func TestTheCreditEndsSoon(t *testing.T) {
	server := temporalServer(t)
	aBuild(t, server, 1, nil)
	for days, want := range map[int]int{14: 1, 15: 0} {
		f, ends := &fakeIssues{}, at().AddDate(0, 0, days).Format(time.DateOnly)
		if code, _, problems := report(t, server.FrontendHostPort(), f, at(), map[string]string{"TEMPORAL_CREDIT_ENDS": ends}); code != 0 {
			t.Fatal(problems)
		}
		if want == 1 {
			opened(t, f, "Temporal's credit ends on "+ends, "$0.0001")
		} else if len(f.opened) != 0 {
			t.Errorf("%d days before the end, opened %+v", days, f.opened)
		}
	}
}
