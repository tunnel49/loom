package build_test

import (
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/build"
)

// themeSpans gives the spans of the service theme that Grafana took.
func (g *fakeGrafana) themeSpans() []span {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []span
	for _, s := range g.taken {
		if s.Service == "theme" {
			out = append(out, s)
		}
	}
	return out
}

// themed gives the theme spans of that name, with the title of each Theme, "" for none.
func (g *fakeGrafana) themed(name string) []string {
	var titles []string
	for _, s := range g.themeSpans() {
		if s.Name == name {
			titles = append(titles, s.Theme)
		}
	}
	slices.Sort(titles)
	return titles
}

// theme is an open Theme that lists issues, each as a link.
func theme(n int, title string, issues ...string) fakeTheme {
	body := "The Theme's text, which names loom-e2e#41 in passing.\n\n## Issues\n"
	for _, i := range issues {
		repo, number, _ := strings.Cut(i, "#")
		body += "- [" + i + "](https://github.com/tunnel49/" + repo + "/issues/" + number + "): something\n"
	}
	return fakeTheme{"https://github.com/tunnel49/loom/issues/" + strconv.Itoa(n), "Theme: " + title, body}
}

// Scenario: A Task in two Themes (spec runs-in-grafana).
func TestATaskInTwoThemes(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g,
		parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5"},
		themes:  []fakeTheme{theme(1, "Tests", "weave#5"), theme(2, "Planning", "weave#5"), theme(3, "Governance", "loom#99")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if got, want := g.themed("implement"), []string{"Planning", "Tests"}; !slices.Equal(got, want) {
		t.Fatalf("implement is in the Themes %q, want %q", got, want)
	}
	var step span
	for _, s := range g.taken {
		if s.Service == "step" && s.Name == "implement" {
			step = s
		}
	}
	for _, s := range g.themeSpans() {
		if s.Name != "implement" {
			continue
		}
		if s.Start != step.Start || s.End != step.End || s.Link != runURL(101) || s.Change != "loom-e2e#41" || s.Failed ||
			!s.Themed || s.At != step.Start[:len(step.Start)-6] || s.Parent != "" {
			t.Errorf("the span %+v of implement doesn't have the step's %+v", s, step)
		}
	}
}

// Scenario: A Task in no Theme (spec runs-in-grafana).
func TestATaskInNoTheme(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, themes: []fakeTheme{theme(1, "Tests", "loom#99")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	for _, name := range []string{"implement", "review"} {
		if got := g.themed(name); !slices.Equal(got, []string{""}) {
			t.Errorf("%s is in the Themes %q, want one span without a Theme", name, got)
		}
	}
	for _, s := range g.themeSpans() {
		if s.Name == "implement" && s.Themed {
			t.Errorf("%+v names a Theme", s)
		}
	}
	// The change's own span is still there, once.
	if n := strings.Count(strings.Join(g.names(), ","), "implement"); n != 1 {
		t.Errorf("the change's trace has %d spans of implement, want 1", n)
	}
}

// Scenario: A Theme that nothing was done for (spec runs-in-grafana).
func TestAThemeThatNothingWasDoneFor(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5"},
		themes: []fakeTheme{theme(1, "Tests", "weave#5"), theme(3, "Governance", "loom#99")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if got, want := g.themed("idle"), []string{"", "Governance", "Tests"}; !slices.Equal(got, want) {
		t.Fatalf("the spans without length are for %q, want %q", got, want)
	}
	flow := g.span(t, "build loom-e2e#41")
	for _, s := range g.themeSpans() {
		switch s.Name {
		case "idle":
			if s.At != "0" || s.Link != "" || s.Failed || s.Start != s.End || s.End != flow.End || s.Change != "loom-e2e#41" {
				t.Errorf("the span without length %+v is wrong", s)
			}
		default:
			if s.Themed && s.Theme == "Governance" {
				t.Errorf("Governance has the span %+v of a step", s)
			}
		}
	}
}

// Scenario: An issue that a Theme only mentions (spec runs-in-grafana).
func TestAThemeThatOnlyMentionsTheIssue(t *testing.T) {
	g := newGrafana(t)
	mention := fakeTheme{"https://github.com/tunnel49/loom/issues/1", "Theme: Mentions",
		"See [loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41).\n\n## Issues\n- [loom#99](https://github.com/tunnel49/loom/issues/99)\n\n" +
			"## Later\n- [loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41)\n"}
	if _, err := run(t, &fakeGitHub{grafana: g, themes: []fakeTheme{mention}}); err != nil {
		t.Fatal(err)
	}
	if got := g.themed("implement"); !slices.Equal(got, []string{""}) {
		t.Errorf("implement is in the Themes %q, want none", got)
	}
}

// Scenario: A change is followed (spec runs-in-grafana).
func TestTheTraceOfAChangeHasEachStepOnce(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5"},
		themes: []fakeTheme{theme(1, "Tests", "weave#5"), theme(2, "Planning", "weave#5")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	flow := g.span(t, "build loom-e2e#41")
	var inTrace []string
	for _, s := range g.taken {
		if s.Trace == flow.Trace {
			inTrace = append(inTrace, s.Name)
		}
	}
	slices.Sort(inTrace)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(inTrace, slices.Sorted(slices.Values(want))) {
		t.Errorf("the trace of the change has %q, want %q", inTrace, want)
	}
	traces := map[string]bool{}
	for _, s := range g.themeSpans() {
		traces[s.Trace] = true
	}
	if len(traces) != 1 || traces[flow.Trace] {
		t.Errorf("the Theme spans are in the traces %v, want one other than the change's", traces)
	}
}

// Case: a Theme that lists the Task itself, one that lists an issue two levels above it in another repository, and one
// whose list has smaller headings.
func TestWhereAThemeListsTheTask(t *testing.T) {
	g := newGrafana(t)
	small := theme(3, "Small", "loom#99")
	small.body = "## Issues\n\n### Open\n- [loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41): the task\n\n### Done\n- [loom#99](https://github.com/tunnel49/loom/issues/99)\n\n## Notes\n"
	f := &fakeGitHub{grafana: g,
		parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5", "tunnel49/weave#5": "tunnel49/loom#9"},
		themes:  []fakeTheme{theme(1, "Itself", "loom-e2e#41"), theme(2, "Far", "loom#9"), small, theme(4, "Other", "weave#6")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if got, want := g.themed("implement"), []string{"Far", "Itself", "Small"}; !slices.Equal(got, want) {
		t.Errorf("implement is in the Themes %q, want %q", got, want)
	}
}

// Case: a step that failed is marked as failed in its Themes' spans too.
func TestAFailedStepFailsInItsThemes(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, conclusion: "failure", themes: []fakeTheme{theme(1, "Tests", "loom-e2e#41")}}
	if _, err := run(t, f); err == nil {
		t.Fatal("the build succeeded")
	}
	found := false
	for _, s := range g.themeSpans() {
		if s.Name == "implement" {
			found = true
			if !s.Failed || !strings.Contains(s.Message, "the patch changes nothing") {
				t.Errorf("the span %+v isn't failed with the reason", s)
			}
		}
	}
	if !found {
		t.Error("implement has no span for its Theme")
	}
}

// Scenario: GitHub refuses (spec runs-in-grafana).
func TestGitHubRefusesTheThemes(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, themesRefuse: "Resource not accessible by integration"}
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest {
		t.Fatalf("got %+v, %v; want the build to end well", got, err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Errorf("Grafana has %q, want the steps and no Theme", g.names())
	}
	if spans := g.themeSpans(); len(spans) != 0 {
		t.Errorf("Grafana has the Theme spans %+v, want none", spans)
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "403") || !strings.Contains(g.warnings[0], "Resource not accessible by integration") {
		t.Errorf("the warnings are %q, want one with the status and the text", g.warnings)
	}
}

// Scenario: No settings and no Themes (spec runs-in-grafana).
func TestWithoutSettingsGitHubIsNotAskedForThemes(t *testing.T) {
	f := &fakeGitHub{themesRefuse: "no"}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	var warnings []string
	a := activities(server)
	a.Grafana = build.Grafana{Warn: func(text string) { warnings = append(warnings, text) }}
	for _, s := range []build.Span{{Service: "step", Name: "implement", Change: "loom-e2e#41"}, {Service: "flow", Name: "build", Change: "loom-e2e#41"}} {
		if sent, err := a.SendToGrafana(t.Context(), []build.Span{s}); sent || err != nil {
			t.Fatalf("sent %v, %v", sent, err)
		}
	}
	if f.themeAsks != 0 || len(warnings) != 0 {
		t.Errorf("GitHub was asked %d times, and the warnings are %q; want none", f.themeAsks, warnings)
	}
}
