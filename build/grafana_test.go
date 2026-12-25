package build_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	"github.com/tunnel49/loom/build"
)

// fakeGrafana is Grafana Cloud's OTLP gateway: it keeps the spans it was sent.
type fakeGrafana struct {
	status int // the answer; 200 if 0
	mu     sync.Mutex
	spans  []span
	auths  []string
	paths  []string
}

type span struct {
	TraceID      string `json:"traceId"`
	SpanID       string `json:"spanId"`
	ParentSpanID string `json:"parentSpanId"`
	Name         string `json:"name"`
	Attributes   []struct {
		Key   string `json:"key"`
		Value struct {
			String string `json:"stringValue"`
		} `json:"value"`
	} `json:"attributes"`
	Status struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"status"`
}

func (s span) attr(key string) string {
	for _, a := range s.Attributes {
		if a.Key == key {
			return a.Value.String
		}
	}
	return ""
}

func (g *fakeGrafana) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	var body struct {
		ResourceSpans []struct {
			ScopeSpans []struct {
				Spans []span `json:"spans"`
			} `json:"scopeSpans"`
		} `json:"resourceSpans"`
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.paths = append(g.paths, r.URL.Path)
	user, key, _ := r.BasicAuth()
	g.auths = append(g.auths, user+":"+key)
	if json.Unmarshal(data, &body) == nil {
		for _, rs := range body.ResourceSpans {
			for _, ss := range rs.ScopeSpans {
				g.spans = append(g.spans, ss.Spans...)
			}
		}
	}
	if g.status != 0 {
		w.WriteHeader(g.status)
	}
}

func (g *fakeGrafana) named(prefix string) []span {
	var found []span
	for _, s := range g.spans {
		if strings.HasPrefix(s.Name, prefix) {
			found = append(found, s)
		}
	}
	return found
}

// runSent runs the flow on issue 41 of loom-e2e, as the job does, with Grafana at the address of g (nowhere when nil).
func runSent(t *testing.T, f *fakeGitHub, g *fakeGrafana, flow build.Flow) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	a := activities(server)
	a.Definitions = reviewersOf(t, []string{"review"})
	if g != nil {
		grafana := httptest.NewServer(g)
		t.Cleanup(grafana.Close)
		a.Grafana = build.Grafana{URL: grafana.URL + "/otlp", User: "1234", Key: "the-key"}
	}
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a.Register(env)
	env.RegisterWorkflowWithOptions(build.Reporting(flow), workflow.RegisterOptions{Name: "BuildChange"})
	env.ExecuteWorkflow("BuildChange", build.Change{Repository: "loom-e2e", Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// Scenario: A step has ended (spec grafana-runs).
func TestAStepThatEndedIsSent(t *testing.T) {
	g := new(fakeGrafana)
	if _, err := runSent(t, &fakeGitHub{endsAfter: 1}, g, build.BuildChange); err != nil {
		t.Fatal(err)
	}
	implement := g.named("implement loom-e2e#41")
	if len(implement) != 1 {
		t.Fatalf("Grafana got %d spans of implement, want 1: %+v", len(implement), g.spans)
	}
	if got := implement[0].attr("loom.run"); got != runURL(101) {
		t.Errorf("the span links to the run %q, want %q", got, runURL(101))
	}
	if got := implement[0].attr("loom.pull_request"); got != "https://github.com/tunnel49/loom-e2e/pull/8" {
		t.Errorf("the span links to the pull request %q", got)
	}
	review := g.named("review loom-e2e#41")
	if len(review) != 1 || review[0].attr("loom.pull_request") == "" || review[0].attr("loom.run") != runURL(102) {
		t.Errorf("the review's span is %+v", review)
	}
	for _, p := range g.paths {
		if p != "/otlp/v1/traces" {
			t.Errorf("a span was sent to %q", p)
		}
	}
	for _, a := range g.auths {
		if a != "1234:the-key" {
			t.Errorf("a span was sent as %q", a)
		}
	}
}

// Scenario: A step has failed (spec grafana-runs).
func TestAStepThatFailedIsSent(t *testing.T) {
	g := new(fakeGrafana)
	f := &fakeGitHub{conclusion: "failure", jobMessage: "the patch changes nothing"}
	if _, err := runSent(t, f, g, build.BuildChange); err == nil {
		t.Fatal("the build succeeded")
	}
	implement := g.named("implement loom-e2e#41")
	if len(implement) != 1 || implement[0].Status.Code != 2 || !strings.Contains(implement[0].Status.Message, "the patch changes nothing") {
		t.Errorf("the span of implement is %+v", implement)
	}
	if implement[0].attr("loom.run") != runURL(101) {
		t.Errorf("the failed span has no link to the run")
	}
}

// Scenario: The flow has ended (spec grafana-runs): it is sent as one trace with its steps.
func TestTheFlowIsSentAsOneTrace(t *testing.T) {
	g := new(fakeGrafana)
	if _, err := runSent(t, &fakeGitHub{}, g, build.BuildChange); err != nil {
		t.Fatal(err)
	}
	root := g.named("BuildChange loom-e2e#41")
	if len(root) != 1 || root[0].ParentSpanID != "" || root[0].Status.Code != 1 ||
		root[0].attr("loom.run") != runURL(101) || root[0].attr("loom.pull_request") == "" {
		t.Fatalf("the flow's span is %+v", root)
	}
	if len(g.spans) != 3 {
		t.Fatalf("Grafana got %d spans, want 3", len(g.spans))
	}
	for _, s := range g.spans {
		if s.TraceID != root[0].TraceID || len(s.TraceID) != 32 || len(s.SpanID) != 16 {
			t.Errorf("the span %q is of trace %q", s.Name, s.TraceID)
		}
		if s.SpanID != root[0].SpanID && s.ParentSpanID != root[0].SpanID {
			t.Errorf("the span %q isn't a child of the flow's", s.Name)
		}
	}
	// Another flow on the same issue is in the same trace.
	g2 := new(fakeGrafana)
	if _, err := runSent(t, &fakeGitHub{}, g2, build.BuildChange); err != nil {
		t.Fatal(err)
	}
	if g2.spans[0].TraceID != root[0].TraceID {
		t.Errorf("a second flow on the issue has another trace")
	}
}

// Scenario: A flow that failed is sent (spec grafana-runs).
func TestAFlowThatFailedIsSent(t *testing.T) {
	g := new(fakeGrafana)
	f := &fakeGitHub{conclusion: "failure"}
	if _, err := runSent(t, f, g, build.BuildChange); err == nil {
		t.Fatal("the build succeeded")
	}
	if root := g.named("BuildChange loom-e2e#41"); len(root) != 1 || root[0].Status.Code != 2 {
		t.Errorf("the flow's span is %+v", root)
	}
}

// Scenario: Grafana can't be reached (spec grafana-runs).
func TestGrafanaThatCantBeReachedChangesNothing(t *testing.T) {
	for name, g := range map[string]*fakeGrafana{"refuses": {status: 401}, "fails": {status: 503}} {
		t.Run(name, func(t *testing.T) {
			built, err := runSent(t, &fakeGitHub{}, g, build.BuildChange)
			if err != nil || built.Run != runURL(101) || missing(built) || built.NoReview != "" {
				t.Errorf("got %+v, %v; want a build that ended as without Grafana", built, err)
			}
			if len(g.spans) == 0 {
				t.Error("Grafana was never asked")
			}
		})
	}
	t.Run("is gone", func(t *testing.T) {
		server := httptest.NewServer(new(fakeGrafana))
		gone := server.URL
		server.Close()
		f := &fakeGitHub{}
		gh := httptest.NewServer(f)
		t.Cleanup(gh.Close)
		a := activities(gh)
		a.Definitions = reviewersOf(t, []string{"review"})
		a.Grafana = build.Grafana{URL: gone, User: "1", Key: "k"}
		env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
		a.Register(env)
		env.ExecuteWorkflow(build.Reporting(build.BuildChange), build.Change{Repository: "loom-e2e", Issue: 41})
		if err := env.GetWorkflowError(); err != nil {
			t.Errorf("the build failed: %v", err)
		}
	})
}

// Scenario: Grafana isn't set (spec grafana-runs).
func TestWithoutGrafanaNothingIsSent(t *testing.T) {
	built, err := runSent(t, &fakeGitHub{}, nil, build.BuildChange)
	if err != nil || built.Run != runURL(101) {
		t.Errorf("got %+v, %v", built, err)
	}
}
