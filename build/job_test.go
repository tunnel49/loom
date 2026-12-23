package build_test

import (
	"bytes"
	"context"
	"net"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// job runs the job of build.yaml for an issue of loom-e2e and gives its exit code and output.
func job(ctx context.Context, temporal, github, issue string) (int, string) {
	env := map[string]string{
		"TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"REPOSITORY": "loom-e2e", "ISSUE": issue,
	}
	var out bytes.Buffer
	code := build.Main(ctx, func(name string) string { return env[name] }, &out)
	return code, out.String()
}

// servers starts Temporal's local server, the program that LOOM_TEMPORAL names, and the fake GitHub,
// and gives their addresses. Without LOOM_TEMPORAL the test is skipped, but fails in ci.
func servers(t *testing.T, f *fakeGitHub) (temporal, github string) {
	t.Helper()
	program := os.Getenv("LOOM_TEMPORAL")
	if program == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("LOOM_TEMPORAL is not set")
		}
		t.Skip("no Temporal server: LOOM_TEMPORAL is not set")
	}
	t.Parallel()
	server, err := testsuite.StartDevServer(t.Context(), testsuite.DevServerOptions{ExistingPath: program, LogLevel: "error"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Stop() })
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

// Scenario: A build that succeeds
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

// Scenario: A build that fails
func TestABuildThatFails(t *testing.T) {
	temporal, github := servers(t, &fakeGitHub{conclusion: "failure"})
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 1, out, "::error::", "the step ended as failure", runURL(101))
}

// Scenario: Temporal can't be reached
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

// Scenario: The job is run again
func TestTheJobIsRunAgain(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lose(t, f, temporal, github, "41")
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 0, out, runURL(101))
	startedOnce(t, f)
}

// Scenario: The next job is for another issue
func TestTheNextJobIsForAnotherIssue(t *testing.T) {
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	lose(t, f, temporal, github, "41")
	code, out := job(t.Context(), temporal, github, "42")
	ends(t, code, 0, out, "#41", runURL(101), "Built: "+runURL(102))
	if len(f.starts) != 2 || f.starts[1]["issue"] != "42" {
		t.Errorf("started %v, want 41 and then 42", f.starts)
	}
}

// Scenario: Another issue's build is open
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
	ends(t, code, 0, out, "Built: "+runURL(102))
	if code := <-first; code != 0 {
		t.Errorf("the first build's job ended with %d", code)
	}
	if f.together {
		t.Error("both steps ran at the same time")
	}
}
