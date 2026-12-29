package build_test

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/build"
)

const (
	handOver = "Hand over goals, not tasks"
	fixIt    = "Fix the machinery, not the output"
)

// pillarSpans gives the spans of the service pillar that Grafana took.
func (g *fakeGrafana) pillarSpans() []span {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []span
	for _, s := range g.taken {
		if s.Service == "pillar" {
			out = append(out, s)
		}
	}
	return out
}

// forStep gives the pillar spans of the steps, not those without length, by step name.
func (g *fakeGrafana) forStep(name string) []span {
	var out []span
	for _, s := range g.pillarSpans() {
		if s.Name == name {
			out = append(out, s)
		}
	}
	return out
}

// idlePillars gives the pillar spans without length, by position.
func (g *fakeGrafana) idlePillars() map[string]string {
	out := map[string]string{}
	for _, s := range g.forStep("idle") {
		out[s.Position] = s.Pillar
	}
	return out
}

func story() map[string]string { return map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5"} }

// Scenario: A Task whose Story has a principle (spec runs-in-grafana).
func TestATaskWhoseStoryHasAPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: story(), fields: map[string]string{"tunnel49/weave#5": handOver}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	for _, name := range []string{"implement", "review"} {
		got := g.forStep(name)
		step := g.span(t, name)
		if len(got) != 1 || got[0].Pillar != handOver || got[0].Position != "2" || got[0].Start != step.Start || got[0].End != step.End ||
			got[0].Link != step.Link || got[0].Link == "" || got[0].Change != "loom-e2e#41" || got[0].Failed || got[0].Parent != "" {
			t.Errorf("the spans of %s are %+v, want one for %q like the step %+v", name, got, handOver, step)
		}
	}
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Errorf("the change's trace has %q", g.names())
	}
}

// Scenario: A Task with a principle of its own (spec runs-in-grafana).
func TestATaskWithAPrincipleOfItsOwn(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: story(),
		fields: map[string]string{"tunnel49/loom-e2e#41": fixIt, "tunnel49/weave#5": handOver}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	got := g.forStep("implement")
	if len(got) != 1 || got[0].Pillar != fixIt || got[0].Position != "4" {
		t.Errorf("implement has %+v, want one for %q", got, fixIt)
	}
	if slices.Contains(f.fieldAsks, "tunnel49/weave#5") {
		t.Error("the Story was asked although the Task has a principle")
	}
}

// Scenario: The nearest issue above that has a principle (spec runs-in-grafana).
func TestTheNearestIssueAboveThatHasAPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g,
		parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5", "tunnel49/weave#5": "tunnel49/loom#9", "tunnel49/loom#9": "tunnel49/starling#1"},
		fields:  map[string]string{"tunnel49/loom#9": fixIt, "tunnel49/starling#1": handOver}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if got := g.forStep("implement"); len(got) != 1 || got[0].Pillar != fixIt {
		t.Errorf("implement has %+v, want one for %q", got, fixIt)
	}
	if slices.Contains(f.fieldAsks, "tunnel49/starling#1") {
		t.Error("the issue further up was asked")
	}
}

// Scenario: Work for no principle (spec runs-in-grafana).
func TestWorkForNoPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: story()}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	step := g.span(t, "implement")
	got := g.forStep("implement")
	if len(got) != 1 || got[0].Pillared || got[0].Position != "" || got[0].Start != step.Start || got[0].End != step.End {
		t.Errorf("implement has %+v, want one with the step's times and neither principle nor position", got)
	}
}

// Scenario: A failed step and its principle (spec runs-in-grafana).
func TestAFailedStepAndItsPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, conclusion: "failure", fields: map[string]string{"tunnel49/loom-e2e#41": handOver}}
	if _, err := run(t, f); err == nil {
		t.Fatal("the build succeeded")
	}
	got := g.forStep("implement")
	if len(got) != 1 || got[0].Pillar != handOver || !got[0].Failed || !strings.Contains(got[0].Message, "the patch changes nothing") {
		t.Errorf("implement has %+v, want one that failed with the reason", got)
	}
	if len(g.idlePillars()) != 9 {
		t.Errorf("the spans without length are %v, want nine also after a failure", g.idlePillars())
	}
}

// Scenario: A principle and two Themes (spec runs-in-grafana).
func TestAPrincipleAndTwoThemes(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: story(), fields: map[string]string{"tunnel49/weave#5": handOver},
		themes: []fakeTheme{theme(1, "Tests", "weave#5"), theme(2, "Planning", "weave#5")}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if got := g.forStep("implement"); len(got) != 1 {
		t.Errorf("implement has %d spans for principles, want 1", len(got))
	}
	if got, want := g.themed("implement"), []string{"Planning", "Tests"}; !slices.Equal(got, want) {
		t.Errorf("the Themes of implement are %q, want %q", got, want)
	}
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Errorf("the change's trace has %q", g.names())
	}
	flow := g.span(t, "build loom-e2e#41")
	traces := map[string]bool{}
	for _, s := range g.pillarSpans() {
		traces[s.Trace] = true
	}
	for _, s := range g.themeSpans() {
		if traces[s.Trace] {
			t.Error("a Theme span is in the trace of the principles")
		}
	}
	if len(traces) != 1 || traces[flow.Trace] {
		t.Errorf("the principles are in the traces %v, want one other than the change's", traces)
	}
}

// Scenario: Principles that nothing was done for (spec runs-in-grafana).
func TestPrinciplesThatNothingWasDoneFor(t *testing.T) {
	for name, conclusion := range map[string]string{"well": "", "badly": "failure"} {
		t.Run(name, func(t *testing.T) {
			g := newGrafana(t)
			f := &fakeGitHub{grafana: g, conclusion: conclusion}
			run(t, f)
			g.wellFormed(t)
			want := map[string]string{
				"1": "Expand span and batch by improving the machinery", "2": "Hand over goals, not tasks",
				"3": "The agent sees and acts wherever a human can", "4": "Fix the machinery, not the output",
				"5": "Define and enforce the qualities you care about", "6": "The agent isn't done until the checks pass",
				"7": "Value flows faster as span and batch grow", "8": "Humans spend their time on problems, not on reviewing",
				"9": "No human reads or writes code"}
			got := g.idlePillars()
			if len(got) != 9 {
				t.Fatalf("the spans without length are %v", got)
			}
			for k, v := range want {
				if got[k] != v {
					t.Errorf("position %s is %q, want %q", k, got[k], v)
				}
			}
			flow := g.span(t, "build loom-e2e#41")
			for _, s := range g.forStep("idle") {
				if s.Start != s.End || s.End != flow.End || s.Link != "" || s.Failed || s.Change != "loom-e2e#41" {
					t.Errorf("the span without length %+v is wrong", s)
				}
			}
		})
	}
}

// Scenario: The eighth principle (spec runs-in-grafana).
func TestTheEighthPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, fields: map[string]string{"tunnel49/loom-e2e#41": "Humans spend their time on problems, not reviewing"}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	got := g.forStep("implement")
	if len(got) != 1 || got[0].Pillar != "Humans spend their time on problems, not on reviewing" || got[0].Position != "8" {
		t.Errorf("implement has %+v, want the eighth principle with position 8", got)
	}
}

// Scenario: A value that is none of the nine (spec runs-in-grafana).
func TestAValueThatIsNoneOfTheNine(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, fields: map[string]string{"tunnel49/loom-e2e#41": "Hand over goals"}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	got := g.forStep("implement")
	if len(got) != 1 || got[0].Pillar != "Hand over goals" || got[0].Position != "" {
		t.Errorf("implement has %+v, want the value as it is, without position", got)
	}
	idle := g.idlePillars()
	if len(idle) != 9 {
		t.Errorf("the spans without length are %v, want the nine alone", idle)
	}
	for _, p := range idle {
		if p == "Hand over goals" {
			t.Error("a span without length is for the value that is none of the nine")
		}
	}
}

// Scenario: GitHub refuses the field (spec runs-in-grafana).
func TestGitHubRefusesThePrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, fieldsRefuse: "Resource not accessible by integration",
		themes: []fakeTheme{theme(1, "Tests", "loom-e2e#41")}}
	got, err := run(t, f)
	if err != nil || got.PullRequest != pullRequest {
		t.Fatalf("got %+v, %v; want the build to end well", got, err)
	}
	g.wellFormed(t)
	if want := []string{"PR 8 opened", "build loom-e2e#41", "implement", "review"}; !slices.Equal(g.names(), slices.Sorted(slices.Values(want))) {
		t.Errorf("Grafana has %q, want the steps", g.names())
	}
	if got := g.themed("implement"); !slices.Equal(got, []string{"Tests"}) {
		t.Errorf("the Themes of implement are %q, want Tests", got)
	}
	if len(g.forStep("implement"))+len(g.forStep("review")) != 0 || len(g.idlePillars()) != 9 {
		t.Errorf("the principle spans are %+v, want only the nine without length", g.pillarSpans())
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "principles") || !strings.Contains(g.warnings[0], "403") ||
		!strings.Contains(g.warnings[0], "Resource not accessible by integration") {
		t.Errorf("the warnings are %q, want one with the status and the text", g.warnings)
	}
}

// Scenario: GitHub refuses the issue above (spec runs-in-grafana).
func TestGitHubRefusesThePrincipleOfTheIssueAbove(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: story(), fieldsRefuse: "Resource not accessible by integration", fieldsRefuseAt: "tunnel49/weave#5"}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if n := len(g.forStep("implement")) + len(g.forStep("review")); n != 0 {
		t.Errorf("%d spans say which principle a step worked for, or that it was none", n)
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "principles") || !strings.Contains(g.warnings[0], "403") ||
		!strings.Contains(g.warnings[0], "Resource not accessible by integration") {
		t.Errorf("the warnings are %q, want one about the principles with the status and the text", g.warnings)
	}
}

// Scenario: GitHub doesn't answer about the principle (spec runs-in-grafana).
func TestGitHubHangsWhenAskedForThePrinciple(t *testing.T) {
	g := newGrafana(t)
	server := httptest.NewServer(&fakeGitHub{fieldsHang: true, themes: []fakeTheme{theme(1, "Tests", "loom-e2e#41")}})
	t.Cleanup(server.Close)
	a := activities(server)
	a.Grafana = g.settings()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	sent, err := a.SendToGrafana(ctx, []build.Span{{Service: "step", Name: "implement", Change: "loom-e2e#41"}})
	if !sent.OK || err != nil {
		t.Fatalf("sent %v, %v; want the step sent", sent, err)
	}
	if got := g.names(); !slices.Equal(got, []string{"implement"}) || len(g.pillarSpans()) != 0 || len(g.themed("implement")) != 1 {
		t.Errorf("Grafana has %q and the principle spans %+v, want the step and its Themes only", got, g.pillarSpans())
	}
	if len(g.warnings) != 1 || !strings.Contains(g.warnings[0], "principles") {
		t.Errorf("the warnings are %q, want one about the principles", g.warnings)
	}
}

// Case: GitHub refuses at the first step only. The next step has its principle, and GitHub isn't asked again after that.
func TestGitHubGivesThePrincipleLater(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{fieldsRefuse: "try again", fields: map[string]string{"tunnel49/loom-e2e#41": handOver}}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	a := activities(server)
	a.Grafana = g.settings()
	send := func(name string) {
		if sent, err := a.SendToGrafana(t.Context(), []build.Span{{Service: "step", Name: name, Change: "loom-e2e#41"}}); !sent.OK || err != nil {
			t.Fatalf("sent %v, %v", sent, err)
		}
	}
	send("implement")
	f.fieldsRefuse = ""
	send("review")
	asked := len(f.fieldAsks)
	send("review-general")
	if len(g.forStep("implement")) != 0 || len(g.forStep("review")) != 1 || len(g.forStep("review-general")) != 1 {
		t.Errorf("the principle spans are %+v", g.pillarSpans())
	}
	if len(g.warnings) != 1 || len(f.fieldAsks) != asked {
		t.Errorf("the warnings are %q, and GitHub was asked %d times more; want one and none", g.warnings, len(f.fieldAsks)-asked)
	}
}

// Scenario: No settings and no principle (spec runs-in-grafana).
func TestWithoutSettingsGitHubIsNotAskedForThePrinciple(t *testing.T) {
	f := &fakeGitHub{fieldsRefuse: "no"}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	var warnings []string
	a := activities(server)
	a.Grafana = build.Grafana{Warn: func(text string) { warnings = append(warnings, text) }}
	for _, s := range []build.Span{{Service: "step", Name: "implement", Change: "loom-e2e#41"}, {Service: "flow", Name: "build", Change: "loom-e2e#41"}} {
		if sent, err := a.SendToGrafana(t.Context(), []build.Span{s}); sent.OK || err != nil {
			t.Fatalf("sent %v, %v", sent, err)
		}
	}
	if len(f.fieldAsks) != 0 || len(warnings) != 0 {
		t.Errorf("GitHub was asked %d times, and the warnings are %q; want none", len(f.fieldAsks), warnings)
	}
}

// Case: several steps sent together while GitHub refuses. GitHub is asked once, and the run page has one warning.
func TestGitHubIsAskedOnceForStepsSentTogether(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{fieldsRefuse: "no"}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	a := activities(server)
	a.Grafana = g.settings()
	steps := []build.Span{{Service: "step", Name: "implement", Change: "loom-e2e#41"}, {Service: "step", Name: "review", Change: "loom-e2e#41"}}
	if sent, err := a.SendToGrafana(t.Context(), steps); !sent.OK || err != nil {
		t.Fatalf("sent %v, %v", sent, err)
	}
	if len(f.fieldAsks) != 1 || len(g.warnings) != 1 || len(g.forStep("implement"))+len(g.forStep("review")) != 0 {
		t.Errorf("GitHub was asked %d times, the warnings are %q, the spans %+v; want one question, one warning, no step span",
			len(f.fieldAsks), g.warnings, g.pillarSpans())
	}
}

// Case: a change that names no issue. It has no principle that could be looked up, and the run page says so once.
func TestAChangeWithoutAnIssueHasNoPrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	a := activities(server)
	a.Grafana = g.settings()
	if sent, err := a.SendToGrafana(t.Context(), []build.Span{{Service: "step", Name: "implement", Change: "loom-e2e"}}); !sent.OK || err != nil {
		t.Fatalf("sent %v, %v", sent, err)
	}
	if len(f.fieldAsks) != 0 || len(g.forStep("implement")) != 0 || !slices.ContainsFunc(g.warnings, func(w string) bool { return strings.Contains(w, "principles") && strings.Contains(w, "no issue") }) {
		t.Errorf("GitHub was asked %d times, the warnings are %q, the spans %+v; want a warning about the principles", len(f.fieldAsks), g.warnings, g.pillarSpans())
	}
}

// Case: a loop of parents. Asking stops at the same number of levels as for the Themes, and the step has no principle.
func TestALoopOfParentsEndsTheSearchForThePrinciple(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, parents: map[string]string{"tunnel49/loom-e2e#41": "tunnel49/weave#5", "tunnel49/weave#5": "tunnel49/loom-e2e#41"}}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	if got := g.forStep("implement"); len(got) != 1 || got[0].Pillared || len(f.fieldAsks) > 2*(20+1) {
		t.Errorf("implement has %+v after %d questions, want one without a principle after at most 42", got, len(f.fieldAsks))
	}
}
