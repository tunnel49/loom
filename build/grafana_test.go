package build_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

const grafanaKey = "glc_the-secret-key"

// fakeGrafana is Grafana Cloud's OTLP gateway, which keeps the spans it takes.
type fakeGrafana struct {
	statuses []int             // the answers to the first requests; 200 after them
	text     string            // the text of an answer that isn't 200
	onSpan   func(name string) // called with each span that was taken

	mu       sync.Mutex
	server   *httptest.Server
	requests int
	taken    []span // from the requests that were answered 200
	warnings []string
	bad      []string // what was wrong with a request
}

// span is a span as the fake Grafana read it.
type span struct {
	Service, Name, Trace, ID, Parent string
	Failed                           bool
	Message                          string
	Link, Change                     string
	Title                            string
	Titled                           bool // it has the attribute title
	Block, Soon                      string
	Theme, At                        string
	Themed                           bool // it has the attribute theme
	Pillar, Position                 string
	Pillared                         bool // it has the attribute pillar
	Start, End                       string
}

func newGrafana(t *testing.T, statuses ...int) *fakeGrafana {
	g := &fakeGrafana{statuses: statuses, text: "invalid authentication credentials"}
	g.server = httptest.NewServer(g)
	t.Cleanup(g.server.Close)
	return g
}

// settings are the job's settings for this Grafana. A nil one has none.
func (g *fakeGrafana) settings() build.Grafana {
	if g == nil {
		return build.Grafana{}
	}
	return build.Grafana{URL: g.server.URL + "/otlp", User: "12345", Key: grafanaKey, Warn: func(text string) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.warnings = append(g.warnings, text)
	}}
}

func (g *fakeGrafana) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests++
	user, key, ok := r.BasicAuth()
	if r.Method != "POST" || r.URL.Path != "/otlp/v1/traces" || r.Header.Get("Content-Type") != "application/json" ||
		!ok || user != "12345" || key != grafanaKey {
		g.bad = append(g.bad, r.Method+" "+r.URL.Path+" "+r.Header.Get("Content-Type"))
	}
	if len(g.statuses) > 0 {
		status := g.statuses[0]
		g.statuses = g.statuses[1:]
		if status != 200 {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, g.text)
			return
		}
	}
	var req struct {
		ResourceSpans []struct {
			Resource struct {
				Attributes []attribute
			}
			ScopeSpans []struct {
				Spans []struct {
					TraceID, SpanID, ParentSpanID, Name, StartTimeUnixNano, EndTimeUnixNano string
					Attributes                                                              []attribute
					Status                                                                  *struct {
						Code    int
						Message string
					}
				}
			}
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.bad = append(g.bad, err.Error())
		w.WriteHeader(400)
		return
	}
	for _, rs := range req.ResourceSpans {
		for _, ss := range rs.ScopeSpans {
			for _, s := range ss.Spans {
				got := span{Start: s.StartTimeUnixNano, End: s.EndTimeUnixNano, Service: rs.Resource.Attributes[0].Value.String, Name: s.Name, Trace: s.TraceID, ID: s.SpanID, Parent: s.ParentSpanID}
				if len(s.TraceID) != 32 || len(s.SpanID) != 16 || s.StartTimeUnixNano == "" || s.EndTimeUnixNano == "" {
					g.bad = append(g.bad, "the IDs or the times of "+s.Name)
				}
				if s.Status != nil {
					got.Failed, got.Message = s.Status.Code == 2, s.Status.Message
				}
				for _, a := range s.Attributes {
					switch a.Key {
					case "link":
						got.Link = a.Value.String
					case "title":
						got.Title, got.Titled = a.Value.String, true
					case "change":
						got.Change = a.Value.String
					case "theme":
						got.Theme, got.Themed = a.Value.String, true
					case "pillar":
						got.Pillar, got.Pillared = a.Value.String, true
					case "position":
						got.Position = a.Value.Int
					case "at":
						got.At = a.Value.Int
					case "findings.block":
						got.Block = a.Value.Int
					case "findings.soon":
						got.Soon = a.Value.Int
					}
				}
				g.taken = append(g.taken, got)
				if g.onSpan != nil {
					g.onSpan(got.Name)
				}
			}
		}
	}
}

type attribute struct {
	Key   string
	Value struct {
		String string `json:"stringValue"`
		Int    string `json:"intValue"`
	}
}

// span gives the span that Grafana took by its name.
func (g *fakeGrafana) span(t *testing.T, name string) span {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	i := slices.IndexFunc(g.taken, func(s span) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("Grafana has no span %q, only %+v", name, g.taken)
	}
	return g.taken[i]
}

// names gives the names of the spans of the change's own trace, not those of the Themes.
func (g *fakeGrafana) names() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	var names []string
	for _, s := range g.taken {
		if s.Service == "theme" || s.Service == "pillar" {
			continue
		}
		names = append(names, s.Name)
	}
	slices.Sort(names)
	return names
}

// wellFormed checks that every request was as Grafana wants it, and that each span came once.
func (g *fakeGrafana) wellFormed(t *testing.T) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.bad) > 0 {
		t.Errorf("the requests were wrong: %v", g.bad)
	}
	seen := map[string]bool{}
	for _, s := range g.taken {
		if seen[s.ID] {
			t.Errorf("Grafana has the span %q twice", s.Name)
		}
		seen[s.ID] = true
	}
}

// Scenario: A build with a review (spec runs-in-grafana).
func TestABuildWithAReviewIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{endsAfter: 2, grafana: g, review: &fakeReview{counts: `{"commit":"c0ff33","block":1,"soon":2,"note":3}`}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Fatalf("Grafana has %q, want %q", g.names(), want)
	}
	flow, implement, opened, review := g.span(t, "build loom-e2e#41"), g.span(t, "implement"), g.span(t, "PR 8 opened"), g.span(t, "review")
	if flow.Service != "flow" || implement.Service != "step" || review.Service != "step" || opened.Service != "pull request" {
		t.Errorf("the services are %q, %q, %q, %q", flow.Service, implement.Service, review.Service, opened.Service)
	}
	for _, s := range []span{implement, opened, review} {
		if s.Parent != flow.ID || s.Trace != flow.Trace || s.Change != "loom-e2e#41" || s.Failed {
			t.Errorf("%+v is not under the build in its trace, for loom-e2e#41", s)
		}
	}
	if flow.Parent != "" || flow.Change != "loom-e2e#41" {
		t.Errorf("the build's span is %+v, want it to have no parent", flow)
	}
	if implement.Link != runURL(101) || review.Link != runURL(102) || opened.Link != pullRequest {
		t.Errorf("the links are %q, %q, %q", implement.Link, review.Link, opened.Link)
	}
	if review.Block != "1" || review.Soon != "2" {
		t.Errorf("the review has %q and %q, want 1 and 2", review.Block, review.Soon)
	}
}

// Scenario: While the build still runs (spec runs-in-grafana).
func TestTheStepAndItsPullRequestAreInGrafanaWhileTheReviewRuns(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g}
	var during []string
	f.onStart = func() {
		if len(f.startsOf("review")) == 1 {
			during = g.names()
		}
	}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if want := []string{"PR 8 opened", "implement"}; !slices.Equal(during, want) {
		t.Errorf("while the review started, Grafana had %q, want %q", during, want)
	}
}

// Scenario: A step that failed (spec runs-in-grafana).
func TestAFailedStepIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	_, err := run(t, &fakeGitHub{conclusion: "failure", grafana: g})
	failsWith(t, err, "the patch changes nothing")
	g.wellFormed(t)
	for _, name := range []string{"implement", "build loom-e2e#41"} {
		if s := g.span(t, name); !s.Failed || !strings.Contains(s.Message, "the patch changes nothing") {
			t.Errorf("the span %q is %+v, want it failed with the reason", name, s)
		}
	}
}

// Scenario: A step that failed (spec runs-in-grafana): it is sent before the wait for Claude's limit, not hours later.
func TestAStepThatTheLimitStoppedIsInGrafanaDuringTheWait(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{failRuns: map[int]string{101: twoH}, grafana: g}
	var times []time.Time
	var during []string
	if _, err := run(t, f, beginning(f, &times), func(env *testsuite.TestWorkflowEnvironment) {
		env.RegisterDelayedCallback(func() { during = g.names() }, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"implement"}; !slices.Equal(during, want) {
		t.Errorf("an hour into the wait Grafana had %q, want %q", during, want)
	}
}

// Scenario: A second build of the same issue (spec runs-in-grafana).
func TestTwoBuildsOfAnIssueAreOneTrace(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{conclusion: "failure", grafana: g}
	named := func(id string) func(*testsuite.TestWorkflowEnvironment) {
		return func(env *testsuite.TestWorkflowEnvironment) {
			env.SetStartWorkflowOptions(client.StartWorkflowOptions{ID: id})
		}
	}
	if _, err := run(t, f, named("first")); err == nil {
		t.Fatal("the first build succeeded")
	}
	f.conclusion = ""
	if _, err := run(t, f, named("second")); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	g.mu.Lock()
	defer g.mu.Unlock()
	var builds, steps []span
	for _, s := range g.taken {
		if s.Service == "flow" {
			builds = append(builds, s)
		}
		if s.Service == "step" && s.Name == "implement" {
			steps = append(steps, s)
		}
	}
	if len(builds) != 2 || len(steps) != 2 || builds[0].Trace != builds[1].Trace || builds[0].ID == builds[1].ID {
		t.Fatalf("Grafana has %+v and %+v, want two builds in one trace", builds, steps)
	}
	if !builds[0].Failed || builds[1].Failed {
		t.Errorf("the builds are %+v, want the first failed and the second not", builds)
	}
	for _, s := range steps {
		if i := slices.IndexFunc(builds, func(b span) bool { return b.ID == s.Parent }); i < 0 || s.Failed != builds[i].Failed {
			t.Errorf("the step %+v isn't under its own build", s)
		}
	}
}

// Scenario: The other flows (spec runs-in-grafana): propose.
func TestAProposalIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	if _, err := runPropose(t, &fakeGitHub{grafana: g}); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "propose", "propose loom-e2e#7"}; !slices.Equal(g.names(), want) {
		t.Errorf("Grafana has %q, want %q", g.names(), want)
	}
	if flow := g.span(t, "propose loom-e2e#7"); g.span(t, "propose").Parent != flow.ID || flow.Service != "flow" {
		t.Errorf("the step isn't under the flow %+v", flow)
	}
}

// Scenario: The other flows (spec runs-in-grafana): record.
func TestARecordIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	if _, err := runRecord(t, &fakeGitHub{grafana: g}); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "record", "record loom-e2e#9"}; !slices.Equal(g.names(), want) {
		t.Errorf("Grafana has %q, want %q", g.names(), want)
	}
	if flow := g.span(t, "record loom-e2e#9"); g.span(t, "record").Parent != flow.ID || flow.Service != "flow" {
		t.Errorf("the step isn't under the flow %+v", flow)
	}
}

// Scenario: The other flows (spec runs-in-grafana): review.
func TestAReviewIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	if _, err := runReview(t, "loom-e2e", "c0ff33", &fakeGitHub{grafana: g}); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"review", "review loom-e2e#41"}; !slices.Equal(g.names(), want) {
		t.Errorf("Grafana has %q, want %q", g.names(), want)
	}
	if flow := g.span(t, "review loom-e2e#41"); g.span(t, "review").Parent != flow.ID {
		t.Errorf("the step isn't under the flow %+v", flow)
	}
}

// Scenario: A build that is cancelled (spec runs-in-grafana).
func TestACancelledBuildIsInGrafana(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{neverEnds: true, grafana: g}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("implement", 20, env.CancelWorkflow)
	})
	if err == nil {
		t.Fatal("the build wasn't cancelled")
	}
	g.wellFormed(t)
	for _, name := range []string{"implement", "build loom-e2e#41"} {
		if s := g.span(t, name); !s.Failed {
			t.Errorf("the span %q is %+v, want it failed", name, s)
		}
	}
}

// Scenario: No settings (spec runs-in-grafana).
func TestWithoutSettingsNothingIsSent(t *testing.T) {
	g := newGrafana(t)
	settings := build.Grafana{Warn: g.settings().Warn}
	if settings.URL != "" {
		t.Fatal("the settings aren't empty")
	}
	sent, err := (&build.Activities{Grafana: settings}).SendToGrafana(t.Context(), []build.Span{{Name: "x"}})
	if err != nil || sent.OK || g.requests != 0 || len(g.warnings) != 0 {
		t.Errorf("sent %v, %v after %d requests and %q", sent, err, g.requests, g.warnings)
	}
	// A whole build without them says nothing either.
	if _, err := run(t, &fakeGitHub{}); err != nil {
		t.Fatal(err)
	}
}

// Scenario: Only some of the settings (spec runs-in-grafana).
func TestWithSomeSettingsAWarningNamesTheMissingOne(t *testing.T) {
	g := newGrafana(t)
	var warnings []string
	a := &build.Activities{Grafana: build.Grafana{URL: g.server.URL + "/otlp", User: "12345",
		Warn: func(text string) { warnings = append(warnings, text) }}}
	for range 3 { // a build sends more than once, and the page has one warning
		if sent, err := a.SendToGrafana(t.Context(), []build.Span{{Name: "x"}}); sent.OK || err != nil {
			t.Fatalf("sent %v, %v", sent, err)
		}
	}
	if g.requests != 0 || len(warnings) != 1 || !strings.Contains(warnings[0], "GRAFANA_KEY") || strings.Contains(warnings[0], "GRAFANA_OTLP") {
		t.Errorf("%d requests and the warnings %q, want none, and one that names GRAFANA_KEY", g.requests, warnings)
	}
}

// Scenario: Grafana refuses the key (spec runs-in-grafana).
func TestAKeyThatGrafanaRefuses(t *testing.T) {
	g := newGrafana(t, 401, 401, 401, 401, 401, 401)
	got, err := run(t, &fakeGitHub{grafana: g})
	if err != nil || got.PullRequest != pullRequest || got.Run != runURL(101) {
		t.Errorf("got %+v, %v; want the build to succeed with its links", got, err)
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "401") || !strings.Contains(g.warnings[0], g.text) {
		t.Errorf("the warnings are %q, want one with the status and Grafana's text", g.warnings)
	}
	for _, w := range g.warnings {
		if strings.Contains(w, grafanaKey) {
			t.Errorf("the warning %q has the key", w)
		}
	}
}

// Scenario: Grafana refuses the key (spec runs-in-grafana): the key is not in what the job says, and what the warning
// says is on the run page.
func TestTheKeyIsNotInTheJobsLog(t *testing.T) {
	g := newGrafana(t, 401, 401, 401, 401, 401, 401)
	g.text = "the key " + grafanaKey + " is wrong" // an answer that quotes it
	f := &fakeGitHub{}
	temporal, github := servers(t, f)
	env := map[string]string{"DEFINITIONS": oneReviewer, "TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"REPOSITORY": "loom-e2e", "ISSUE": "41",
		"GRAFANA_OTLP_URL": g.server.URL + "/otlp", "GRAFANA_OTLP_USER": "12345", "GRAFANA_KEY": grafanaKey}
	var out strings.Builder
	code := build.Main(t.Context(), build.Flows, func(name string) string { return env[name] }, &out)
	ends(t, code, 0, out.String(), "::notice::", "::warning::Grafana didn't take the runs: it answered 401")
	if strings.Count(out.String(), "::warning::") != 1 || strings.Contains(out.String(), grafanaKey) {
		t.Errorf("the job says %q, want one warning and no key", out.String())
	}
}

// Scenario: Grafana fails once (spec runs-in-grafana).
func TestGrafanaFailsOnce(t *testing.T) {
	g := newGrafana(t, 503)
	g.text = "try later"
	if _, err := run(t, &fakeGitHub{grafana: g}); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Errorf("Grafana has %q, want each of %q once", g.names(), want)
	}
	if len(g.warnings) != 0 || g.requests != 4 {
		t.Errorf("the warnings are %q after %d requests, want none after 4: three sends, and the first twice", g.warnings, g.requests)
	}
}

// Case: a Grafana that is down for good is tried for one minute and then given up, once for the whole build.
func TestGrafanaThatStaysDown(t *testing.T) {
	g := newGrafana(t, slices.Repeat([]int{503}, 100)...)
	got, err := run(t, &fakeGitHub{grafana: g})
	if err != nil || got.PullRequest != pullRequest {
		t.Errorf("got %+v, %v; want the build to succeed", got, err)
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "503") {
		t.Errorf("the warnings are %q, want one with the status", g.warnings)
	}
	if g.requests < 2 || g.requests > 7 {
		t.Errorf("%d requests were made in a minute, want a few", g.requests)
	}
}
