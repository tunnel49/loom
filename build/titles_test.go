package build_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tunnel49/loom/build"
)

// titled checks that every span Grafana took has the title, and says how many there were.
func (g *fakeGrafana) titled(t *testing.T, title string) int {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, s := range g.taken {
		if !s.Titled || s.Title != title {
			t.Errorf("the span %q of %s has the title %q (present: %v), want %q", s.Name, s.Service, s.Title, s.Titled, title)
		}
	}
	return len(g.taken)
}

// Scenario: A build of an issue with a title (spec runs-in-grafana).
// Also the spans for the Themes, those without length included.
func TestABuildOfAnIssueWithATitle(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, themes: []fakeTheme{theme(1, "Tests", "loom-e2e#41"), theme(2, "Planning", "weave#5")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if n := g.titled(t, "Tally counts words too"); n == 0 {
		t.Fatal("Grafana has no spans")
	}
	for _, name := range []string{"build loom-e2e#41", "implement", "PR 8 opened"} {
		if s := g.span(t, name); s.Change != "loom-e2e#41" {
			t.Errorf("the span %q names the change %q", name, s.Change)
		}
	}
	if len(g.themed("idle")) == 0 || len(g.themed("implement")) == 0 {
		t.Errorf("Grafana has no Theme spans, idle %q and implement %q", g.themed("idle"), g.themed("implement"))
	}
	if f.titleAsks != 1 {
		t.Errorf("GitHub was asked for the title %d times, want once", f.titleAsks)
	}
}

// Scenario: The title changes while a build runs (spec runs-in-grafana).
func TestTheTitleChangesWhileABuildRuns(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, title: "Tally counts words"}
	starts := 0
	f.onStart = func() {
		if starts++; starts == 2 {
			f.title = "Tally counts words too"
		}
	}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if starts < 2 {
		t.Fatalf("only %d runs were started, the title didn't change", starts)
	}
	g.wellFormed(t)
	if g.requests < 2 {
		t.Fatalf("Grafana got %d requests, want the spans sent in several", g.requests)
	}
	g.titled(t, "Tally counts words")
}

// Scenario: GitHub doesn't give the title (spec runs-in-grafana).
func TestGitHubDoesNotGiveTheTitle(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, titleRefuse: "Resource not accessible by integration"}
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest {
		t.Fatalf("got %+v, %v; want the build to end well", got, err)
	}
	g.wellFormed(t)
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.taken) == 0 {
		t.Fatal("Grafana has no spans")
	}
	for _, s := range g.taken {
		if s.Titled {
			t.Errorf("the span %q has the title %q, want none", s.Name, s.Title)
		}
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "403") || !strings.Contains(g.warnings[0], "Resource not accessible by integration") {
		t.Errorf("the warnings are %q, want one with the status and the text", g.warnings)
	}
}

// Scenario: No settings and no title (spec runs-in-grafana).
func TestWithoutSettingsGitHubIsNotAskedForTheTitle(t *testing.T) {
	f := &fakeGitHub{titleRefuse: "no"}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	var warnings []string
	a := activities(server)
	a.Grafana = build.Grafana{Warn: func(text string) { warnings = append(warnings, text) }}
	if sent, err := a.SendToGrafana(t.Context(), []build.Span{{Service: "flow", ID: "1", Name: "build", Change: "loom-e2e#41"}}); sent || err != nil {
		t.Fatalf("sent %v, %v", sent, err)
	}
	if f.titleAsks != 0 || len(warnings) != 0 {
		t.Errorf("GitHub was asked %d times, and the warnings are %q; want none", f.titleAsks, warnings)
	}
}
