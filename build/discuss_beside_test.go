package build_test

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/api/enums/v1"
)

// open checks that the workflow of the name is still open.
func open(t *testing.T, temporal, name string) {
	t.Helper()
	left, err := dial(t, temporal).DescribeWorkflowExecution(t.Context(), name, "") //nolint:staticcheck // the newer call wraps the same answer
	if err != nil {
		t.Fatal(err)
	}
	if status := left.GetWorkflowExecutionInfo().GetStatus(); status != enums.WORKFLOW_EXECUTION_STATUS_RUNNING {
		t.Errorf("%s is %s, want it open", name, status)
	}
}

// discussionBesides gives a discussion whose runs have the IDs from 401, beside a fake GitHub for the builds.
func discussionBesides(f *fakeGitHub) *fakeDiscussion {
	d := newDiscussion()
	d.fakeGitHub, d.firstRun = f, 401
	return d
}

// inBackground runs the job of a flow for an issue of loom, and gives the channel that its exit code arrives on.
func inBackground(t *testing.T, flow, temporal, github, issue string) chan int {
	t.Helper()
	ended := make(chan int, 1)
	go func() {
		code, _ := jobFor(t.Context(), flow, "loom", temporal, github, issue)
		ended <- code
	}()
	return ended
}

func stillOpen(t *testing.T, ended chan int, what string) {
	t.Helper()
	select {
	case code := <-ended:
		t.Errorf("%s has ended with %d", what, code)
	default:
	}
}

// Scenario: A build is open (spec issue-discussion).
func TestARoundWhileABuildIsOpen(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	d := discussionBesides(f)
	temporal, github := discussServers(t, d)
	started := make(chan struct{})
	f.onStart = sync.OnceFunc(func() { close(started) })
	build := inBackground(t, "", temporal, github, "41")
	<-started
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "::notice::Built: "+commentURL(479, 5000), runURL(401))
	stillOpen(t, build, "the build")
	open(t, temporal, "loom#41")
	f.mu.Lock()
	f.neverEnds = false
	f.mu.Unlock()
	if code := <-build; code != 0 {
		t.Errorf("the build's job ended with %d", code)
	}
}

// Scenario: A build is started (spec issue-discussion).
func TestABuildWhileARoundIsOpen(t *testing.T) {
	f := &fakeGitHub{}
	d := discussionBesides(f)
	d.hold("479")
	temporal, github := discussServers(t, d)
	reading := make(chan struct{})
	d.onRead = func(int, int) {
		select {
		case <-reading:
		default:
			close(reading)
		}
	}
	round := inBackground(t, "discuss", temporal, github, "479")
	<-reading
	code, out := jobFor(t.Context(), "", "loom", temporal, github, "41")
	ends(t, code, 0, out, "The step's run: "+runURL(101))
	stillOpen(t, round, "the round")
	open(t, temporal, "discuss loom#479")
	d.release("479")
	if code := <-round; code != 0 {
		t.Errorf("the round's job ended with %d", code)
	}
}

// Scenario: Two discussions (spec issue-discussion).
func TestTwoDiscussions(t *testing.T) {
	d := newDiscussion()
	d.hold("479")
	temporal, github := discussServers(t, d)
	reading := make(chan struct{})
	d.onRead = func(int, int) {
		select {
		case <-reading:
		default:
			close(reading)
		}
	}
	first := inBackground(t, "discuss", temporal, github, "479")
	<-reading
	code, out := discussJob(t.Context(), "discuss", temporal, github, "480")
	ends(t, code, 0, out, "::notice::Built: ")
	issues := []string{}
	for _, s := range d.startsOfDiscuss() {
		issues = append(issues, s["issue"])
	}
	if !slices.Equal(issues, []string{"479", "480"}) {
		t.Errorf("the steps were started for %v, want 479 and then 480", issues)
	}
	stillOpen(t, first, "the round of issue 479")
	d.release("479")
	if code := <-first; code != 0 {
		t.Errorf("the first round's job ended with %d", code)
	}
}

// loseRound runs a job for the flow that is lost while the step of its round runs. The step's run ends at the next read.
func loseRound(t *testing.T, d *fakeDiscussion, temporal, github string) {
	t.Helper()
	ctx, lost := contextWith(t)
	d.endsAfter = 1
	d.onRead = func(run, n int) {
		if run == 1 && n == 1 {
			lost()
		}
	}
	discussJob(ctx, "discuss", temporal, github, "479")
	d.mu.Lock()
	d.onRead = nil
	d.mu.Unlock()
	wantStarted(t, d, 1)
}

// Scenario: Another comment while a round is open (spec issue-discussion).
func TestAnotherCommentWhileARoundIsOpen(t *testing.T) {
	d := newDiscussion()
	d.readTos = map[int]string{1: commentURL(479, 4710)} // the first step had read no further
	temporal, github := discussServers(t, d)
	loseRound(t, d, temporal, github)
	d.person(4712, "And tabs?")
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "Finished discuss loom#479 first", "::notice::Built: "+commentURL(479, 5001))
	want := []string{"eyes 4710", "start 1", "comment 5000", "eyes 4712", "start 2", "comment 5001"}
	if !slices.Equal(d.eventsNow(), want) {
		t.Errorf("there were %v, want %v: the second run only after the first round had ended", d.eventsNow(), want)
	}
	// The step names the newest comment that it told its agent, which is the first round's answer: it stands after the later comment.
	if body := d.answers()[1].body; !strings.HasPrefix(body, "<!-- loom:answer read-to: "+commentURL(479, 5000)+" -->") {
		t.Errorf("the second answer is\n%s\nwant it to have read up to the first round's answer", body)
	}
	code, out = discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "everything on the issue is answered")
	wantStarted(t, d, 2)
}

// Scenario: The job is run again (spec issue-discussion).
func TestTheRoundsJobIsRunAgain(t *testing.T) {
	d := newDiscussion()
	temporal, github := discussServers(t, d)
	loseRound(t, d, temporal, github)
	left, err := dial(t, temporal).DescribeWorkflowExecution(t.Context(), "discuss loom#479", "") //nolint:staticcheck // the newer call wraps the same answer
	if err != nil {
		t.Fatal(err)
	}
	if stays := left.GetExecutionConfig().GetWorkflowExecutionTimeout().AsDuration(); stays != 48*time.Hour {
		t.Errorf("the round stays open for %s, want 48 hours", stays)
	}
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "Finished discuss loom#479 first", "everything on the issue is answered")
	wantStarted(t, d, 1)
	if len(d.answers()) != 1 {
		t.Errorf("the issue got %q, want one answer", bodiesOf(d.answers()))
	}
}

// Scenario: The next job is for a discussion (spec change-build).
func TestTheNextJobIsForADiscussion(t *testing.T) {
	f := &fakeGitHub{}
	d := discussionBesides(f)
	temporal, github := discussServers(t, d)
	ctx, lost := contextWith(t)
	f.endsAfter, f.onRead = 1, lost
	jobFor(ctx, "", "loom", temporal, github, "41")
	f.onRead = nil
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "::notice::Built: "+commentURL(479, 5000))
	if strings.Contains(out, "loom#41") {
		t.Errorf("the job for the discussion says %q, want it to leave the build alone", out)
	}
	open(t, temporal, "loom#41")
	code, out = jobFor(t.Context(), "", "loom", temporal, github, "42")
	ends(t, code, 0, out, "Finished loom#41 first")
	if built := f.startsOf("implement"); len(built) != 2 || built[0]["issue"] != "41" || built[1]["issue"] != "42" {
		t.Errorf("started %v, want 41 and then 42", f.starts)
	}
}

// Scenario: A round in Temporal and in Grafana (spec issue-discussion): Temporal's list.
func TestARoundInTemporal(t *testing.T) {
	d := newDiscussion()
	temporal, github := discussServers(t, d)
	if code, out := discussJob(t.Context(), "discuss", temporal, github, "479"); code != 0 {
		t.Fatal(out)
	}
	if got := listed(t, dial(t, temporal)); !slices.Equal(got, []string{"discuss loom#479 discuss"}) {
		t.Errorf("Temporal lists %q, want the round and no lock", got)
	}
}

// Scenario: A round in Temporal and in Grafana (spec issue-discussion): Grafana's spans.
func TestARoundInGrafana(t *testing.T) {
	g := newGrafana(t)
	d := discussionBesides(&fakeGitHub{grafana: g})
	d.firstRun = 0
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	g.wellFormed(t)
	if want := []string{"discuss", "discuss loom#479"}; !slices.Equal(g.names(), want) {
		t.Fatalf("Grafana has %q, want %q", g.names(), want)
	}
	flow, step := g.span(t, "discuss loom#479"), g.span(t, "discuss")
	if flow.Service != "flow" || step.Service != "step" || step.Parent != flow.ID || step.Link != runURL(101) || step.Failed || flow.Failed {
		t.Errorf("the spans are %+v and %+v, want the step under the round, with a link to run 101", flow, step)
	}
}
