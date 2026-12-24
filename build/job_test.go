package build_test

import (
	"bytes"
	"cmp"
	"context"
	"maps"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.temporal.io/sdk/workflow"

	"github.com/tunnel49/loom/build"
)

// job runs the job of build.yaml for an issue of loom-e2e and gives its exit code and output.
func job(ctx context.Context, temporal, github, issue string) (int, string) {
	return jobOf(ctx, build.Flows, "", temporal, github, issue)
}

// jobOf is job when the form names a flow, one of flows.
func jobOf(ctx context.Context, flows map[string]build.Flow, flow, temporal, github, issue string) (int, string) {
	return jobAt(ctx, flows, flow, "", temporal, github, issue)
}

// jobAt is jobOf when the form gives a commit too.
func jobAt(ctx context.Context, flows map[string]build.Flow, flow, commit, temporal, github, issue string) (int, string) {
	return jobWith(ctx, flows, flow, commit, "", temporal, github, issue)
}

// jobIn runs the job of a build of issue 41 with the definitions in dir.
func jobIn(t *testing.T, dir, commit, temporal, github string) (int, string) {
	t.Helper()
	return jobWith(t.Context(), build.Flows, "", commit, dir, temporal, github, "41")
}

func jobWith(ctx context.Context, flows map[string]build.Flow, flow, commit, definitions, temporal, github, issue string) (int, string) {
	env := map[string]string{"DEFINITIONS": cmp.Or(definitions, oneReviewer),
		"TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"FLOW": flow, "REPOSITORY": "loom-e2e", "ISSUE": issue, "COMMIT": commit,
	}
	var out bytes.Buffer
	code := build.Main(ctx, flows, func(name string) string { return env[name] }, &out)
	return code, out.String()
}

// servers starts Temporal's local server and the fake GitHub, and gives their addresses.
func servers(t *testing.T, f *fakeGitHub) (temporal, github string) {
	t.Helper()
	server := temporalServer(t)
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	return server.FrontendHostPort(), gh.URL
}

func ends(t *testing.T, code, want int, out string, parts ...string) {
	t.Helper()
	if code != want {
		t.Errorf("the job ended with %d, want %d", code, want)
	}
	for _, p := range parts {
		if !strings.Contains(out, p) {
			t.Errorf("the job says %q, want %q", out, p)
		}
	}
}

// Scenario: A build that succeeds (spec change-build).
func TestABuildThatSucceeds(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 0, out, "::notice::", runURL(101))
	if strings.Contains(out, "level=") {
		t.Errorf("a build without trouble logs %s", out)
	}
	startedOnce(t, f)
}

// Scenario: A build that fails (spec change-build).
func TestABuildThatFails(t *testing.T) {
	temporal, github := servers(t, &fakeGitHub{conclusion: "failure"})
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 1, out, "::error::", "the step ended as failure", runURL(101))
}

// Scenario: Temporal can't be reached (spec change-build).
func TestTemporalCantBeReached(t *testing.T) {
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()
	code, out := job(t.Context(), closed.Addr().String(), "http://127.0.0.1:1", "41")
	ends(t, code, 1, out, "::error::", "connection refused")
}

// lose runs a job that is lost while its build's step runs.
func lose(t *testing.T, f *fakeGitHub, temporal, github, issue string) {
	t.Helper()
	ctx, lost := context.WithCancel(t.Context())
	f.endsAfter, f.onRead = 1, lost
	job(ctx, temporal, github, issue)
	startedOnce(t, f)
}

// Scenario: The job is run again (spec change-build).
func TestTheJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lose(t, f, temporal, github, "41")
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 0, out, runURL(101))
	startedOnce(t, f)
}

// Scenario: The next job is for another issue (spec change-build).
func TestTheNextJobIsForAnotherIssue(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lose(t, f, temporal, github, "41")
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "#41", runURL(101), "The step's run: "+runURL(103))
	if built := f.startsOf("implement"); len(built) != 2 || built[1]["issue"] != "42" {
		t.Errorf("started %v, want 41 and then 42", f.starts)
	}
}

// Scenario: Another issue's build is open (spec change-build).
func TestAnotherIssuesBuildIsOpen(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1}
	temporal, github := servers(t, f)
	reading := make(chan struct{})
	f.onRead = sync.OnceFunc(func() { close(reading) })
	first := make(chan int)
	go func() {
		code, _ := job(t.Context(), temporal, github, "41")
		first <- code
	}()
	<-reading
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "The step's run: "+runURL(103))
	if code := <-first; code != 0 {
		t.Errorf("the first build's job ended with %d", code)
	}
	if f.together {
		t.Error("both steps ran at the same time")
	}
}

// withAnother gives the flows and one more, `check`, which ends with the link that it is given.
func withAnother(link string) map[string]build.Flow {
	flows := maps.Clone(build.Flows)
	flows["check"] = func(_ workflow.Context, c build.Change) (build.Built, error) {
		return build.Built{Run: link + "/" + c.String()}, nil
	}
	return flows
}

// Scenario: Another flow is started (spec change-build).
func TestAnotherFlowIsStarted(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), withAnother("https://example.com"), "check", temporal, github, "41")
	ends(t, code, 0, out, "::notice::", "https://example.com/loom-e2e#41")
	if len(f.starts) != 0 {
		t.Errorf("the flow check started %v, a build's step", f.starts)
	}
}

// Scenario: Another flow is started (spec change-build): the form's `build` is what it starts when it names none.
func TestABuildIsStartedByItsName(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	code, out := jobOf(t.Context(), build.Flows, "build", temporal, github, "41")
	ends(t, code, 0, out, "Built: ", runURL(101))
	startedOnce(t, f)
}

// Scenario: A flow that loom doesn't have (spec change-build). Nothing listens at either address.
func TestAFlowThatLoomDoesntHave(t *testing.T) {
	code, out := jobOf(t.Context(), withAnother(""), "bulid", "127.0.0.1:1", "http://127.0.0.1:1", "41")
	ends(t, code, 1, out, "::error::", `"bulid"`, "build, check")
	if strings.Contains(out, "refused") {
		t.Errorf("the job called Temporal: %s", out)
	}
}

// Scenario: The next job is for another flow (spec change-build).
func TestTheNextJobIsForAnotherFlow(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lose(t, f, temporal, github, "41")
	code, out := jobOf(t.Context(), withAnother("https://example.com"), "check", temporal, github, "41")
	ends(t, code, 0, out, "Finished loom-e2e#41 first", runURL(101), "https://example.com/loom-e2e#41")
	startedOnce(t, f)
}
