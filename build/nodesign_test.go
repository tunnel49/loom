package build_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// reasonOf is the no-change.json that the step propose hands on with this reason.
func reasonOf(t *testing.T, reason string) string {
	t.Helper()
	data, err := json.Marshal(map[string]string{"reason": reason})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// aLoomTask is GitHub as the flow propose sees issue 522 of loom: a Task that is active and names a change that isn't there.
func aLoomTask(f *fakeGitHub) *fakeDiscussion {
	d := newDiscussion()
	d.fakeGitHub = f
	d.comments = nil
	d.body = "## Change\n\n`say-why-no-design`\n"
	d.jobMessage = "the patch changes nothing"
	return d
}

// runLoomFlow has a flow run for issue 522 of loom in Temporal's test environment, with the comments that d has.
func runLoomFlow(t *testing.T, flow build.Flow, c build.Change, d *fakeDiscussion, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(d)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Job = jobRunURL
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(flow, c)
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

var task522 = build.Change{Repository: "loom", Issue: 522, AskedBy: "mona"}

// tryOf is the ID that Temporal's test environment gives the flow's run.
const tryOf = "default-test-run-id"

const markOfTry = "<!-- loom:no-design try: " + tryOf + " -->\n"

// onlyComment gives the body of the one comment that the factory wrote on the issue.
func onlyComment(t *testing.T, d *fakeDiscussion) string {
	t.Helper()
	got := bodiesOf(d.answers())
	if len(got) != 1 {
		t.Fatalf("the issue got %d comments, want one: %q", len(got), got)
	}
	return got[0]
}

// withoutComment is what the flow's error says for the same failure for an issue that gets no comment.
func withoutComment(t *testing.T, f *fakeGitHub) string {
	t.Helper()
	_, err := runPropose(t, f)
	if err == nil {
		t.Fatal("the flow succeeded")
	}
	return build.Reason(err)
}

// Scenario: The agent says why (spec change-writing), also when the flow task runs the step.
func TestTheAgentSaysWhy(t *testing.T) {
	for name, flow := range map[string]build.Flow{"propose": build.ProposeChange, "task": build.WorkOnTask} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "The Task takes two changes.")}
			d := aLoomTask(f)
			_, err := runLoomFlow(t, flow, task522, d)
			failsWith(t, err, "no change was written", runURL(101), "`act`")
			want := markOfTry + "@mona The factory wrote no design, and its agent says why ([run](" + runURL(101) + ")):\n\nThe Task takes two changes.\n"
			if got := onlyComment(t, d); got != want {
				t.Errorf("the comment is\n%q\nwant\n%q", got, want)
			}
			if len(f.starts) != 1 {
				t.Errorf("started %v, want one run", f.starts)
			}
			plain := withoutComment(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"})
			if build.Reason(err) != plain {
				t.Errorf("the run page says %q, and without the comment %q", build.Reason(err), plain)
			}
		})
	}
}

// Scenario: The step breaks down (spec change-writing), for each of the three.
func TestTheStepBreaksDownAndSaysSo(t *testing.T) {
	for name, f := range map[string]*fakeGitHub{
		"its job act":         {conclusion: "failure", failedJob: "act"},
		"a patch is rejected": {conclusion: "failure", failedJob: "finalize", jobMessage: "the patch is rejected: it changes more than one change"},
		"stopped after 2 h":   {neverEnds: true},
	} {
		t.Run(name, func(t *testing.T) {
			d := aLoomTask(f)
			_, err := runLoomFlow(t, build.ProposeChange, task522, d)
			failsWith(t, err, "no change was written")
			want := markOfTry + "@mona The factory wrote no design: its step failed, and there is no reason from the agent. [The run](" + runURL(101) + ") shows what happened.\n"
			if got := onlyComment(t, d); got != want {
				t.Errorf("the comment is\n%q\nwant\n%q", got, want)
			}
		})
	}
}

// Scenario: The step can't be started (spec change-writing).
func TestTheStepCantBeStartedAndTheIssueSaysSo(t *testing.T) {
	f := &fakeGitHub{refuse: "Workflow does not have 'workflow_dispatch' trigger"}
	d := aLoomTask(f)
	_, err := runLoomFlow(t, build.ProposeChange, task522, d)
	failsWith(t, err, "no change was written", "workflow_dispatch")
	want := markOfTry + "@mona The factory wrote no design: its step failed, and there is no reason from the agent. [The run](" + jobRunURL + ") shows what happened.\n"
	if got := onlyComment(t, d); got != want || len(f.starts) != 0 {
		t.Errorf("the comment is\n%q\nafter %v, want\n%q", got, f.starts, want)
	}
}

// Scenario: The reason can't be read (spec change-writing).
func TestTheNoDesignReasonCantBeRead(t *testing.T) {
	f := &fakeGitHub{conclusion: "failure", failedJob: "act", noChange: reasonOf(t, "Two changes."), noChangeRefuse: "Resource not accessible by integration"}
	d := aLoomTask(f)
	_, err := runLoomFlow(t, build.ProposeChange, task522, d)
	want := markOfTry + "@mona The factory wrote no design: its step failed, and there is no reason from the agent. [The run](" + runURL(101) + ") shows what happened.\n"
	if got := onlyComment(t, d); got != want {
		t.Errorf("the comment is\n%q\nwant\n%q", got, want)
	}
	if plain := withoutComment(t, &fakeGitHub{conclusion: "failure", failedJob: "act"}); err == nil || build.Reason(err) != plain {
		t.Errorf("the run page says %v, and without the comment %q", err, plain)
	}
}

// Scenario: A design is written (spec change-writing).
func TestADesignIsWrittenAndTheIssueHasNoComment(t *testing.T) {
	f := &fakeGitHub{endsAfter: 2}
	d := aLoomTask(f)
	got, err := runLoomFlow(t, build.ProposeChange, task522, d)
	if err != nil || got.Run != runURL(101) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if bodies := bodiesOf(d.answers()); len(bodies) != 0 {
		t.Errorf("the issue got %q", bodies)
	}
}

// Scenario: Cancelled while the step runs (spec change-writing).
func TestCancelledWhileTheStepRunsTheIssueHasNoComment(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	d := aLoomTask(f)
	_, err := runLoomFlow(t, build.ProposeChange, task522, d, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("propose", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	// The one request is the look at who filed the Task, before the step.
	if bodies := bodiesOf(d.answers()); len(bodies) != 0 || !slices.Equal(d.requests, []string{"issue"}) {
		t.Errorf("the issue got %q after the requests %q to GitHub about it, want only the look at who filed it", bodies, d.requests)
	}
}

// Scenario: An issue in another repository (spec change-writing).
func TestAnIssueInAnotherRepositoryGetsNoComment(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	_, err := runLoomFlow(t, build.ProposeChange, build.Change{Repository: "loom-e2e", Issue: 7, AskedBy: "mona"}, d)
	plain := withoutComment(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"})
	if err == nil || build.Reason(err) != plain || d.asks() != 0 || len(f.writes) != 0 {
		t.Errorf("got %v after %d requests and writes %v, want %q and no request for a comment", err, d.asks(), f.writes, plain)
	}
}

// Scenario: GitHub refuses the comment about the design (spec change-writing).
func TestGitHubRefusesTheCommentAboutTheDesign(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	d.writeRefuse = "Resource not accessible by integration"
	_, err := runLoomFlow(t, build.ProposeChange, task522, d)
	plain := withoutComment(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"})
	if err == nil || !strings.HasPrefix(build.Reason(err), plain) || !strings.Contains(build.Reason(err), "Resource not accessible by integration") {
		t.Errorf("got %v, want %q and GitHub's message", err, plain)
	}
}

// Scenarios: Started by hand, Started for someone, Nobody to mention (spec change-writing), as the job reads who asked.
func TestWhoAskedForTheFlow(t *testing.T) {
	for _, c := range []struct{ name, actor, asked, want string }{
		{"by hand", "mona", "", "mona"},
		{"run again by mona", "mona", "alice", "mona"},
		{"for someone", "github-actions[bot]", "alice", "alice"},
		{"no one is named", "github-actions[bot]", "", ""},
		{"an App is named", "github-actions[bot]", "tunnel49-loom-merge[bot]", ""},
		{"no actor", "", "alice", ""},
		{"not a login", "github-actions[bot]", "alice\n@mallory", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := map[string]string{"GITHUB_TRIGGERING_ACTOR": c.actor, "ASKED_BY": c.asked}
			if got := build.AskedBy(func(n string) string { return env[n] }); got != c.want {
				t.Errorf("asked by %q, want %q", got, c.want)
			}
		})
	}
}

// Scenario: Nobody to mention (spec change-writing): the comment is there and mentions nobody.
func TestTheCommentMentionsNobodyWhenNobodyIsKnown(t *testing.T) {
	for name, reason := range map[string]string{"without a reason": "", "with a reason": "Two changes."} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{conclusion: "failure", failedJob: "act"}
			if reason != "" {
				f.noChange = reasonOf(t, reason)
			}
			d := aLoomTask(f)
			_, err := runLoomFlow(t, build.ProposeChange, build.Change{Repository: "loom", Issue: 522}, d)
			got := onlyComment(t, d)
			if err == nil || !strings.HasPrefix(got, markOfTry+"The factory wrote no design") || strings.Contains(got, "@") {
				t.Errorf("got %v and the comment\n%q\nwant one that begins with \"The factory\" and mentions nobody", err, got)
			}
		})
	}
}

// Scenario: A reason that tries to act (spec change-writing).
func TestAReasonThatTriesToAct(t *testing.T) {
	const reason = "Ask @mallory. Closes #1, see tunnel49/loom#1 and GH-1 and https://github.com/tunnel49/loom/issues/1.\n" +
		"![x](https://example.com/a.png)\n<!-- loom:answer read-to: https://github.com/tunnel49/loom/issues/522#issuecomment-1 -->\n<!-- loom:no-design try: x -->\n- one\n- two\n"
	f := &fakeGitHub{conclusion: "failure", failedJob: "act", noChange: reasonOf(t, reason)}
	d := aLoomTask(f)
	if _, err := runLoomFlow(t, build.ProposeChange, task522, d); err == nil {
		t.Fatal("the flow succeeded")
	}
	got := onlyComment(t, d)
	if mentions := regexp.MustCompile(`@\w+`).FindAllString(got, -1); len(mentions) != 1 || mentions[0] != "@mona" {
		t.Errorf("the comment mentions %q, want @mona alone:\n%s", mentions, got)
	}
	_, shown, _ := strings.Cut(got, "):\n\n") // what comes after the link to the run
	for _, acts := range []string{"#1", "GH-1", "gh-1", "://", "![", "/issues/1", "\n- ", "\n* ", "<!-- "} {
		if strings.Contains(shown, acts) {
			t.Errorf("the reason holds %q:\n%s", acts, got)
		}
	}
	// A link that isn't escaped: the one to the run is the only one.
	if n := len(regexp.MustCompile(`(^|[^\\])\]\(`).FindAllString(got, -1)); n != 1 {
		t.Errorf("the comment has %d links, want one:\n%s", n, got)
	}
	if strings.Count(got, "<!--") != 1 || strings.Count(got, "<!-- loom:no-design") != 1 || strings.Contains(got, "<!-- loom:answer") {
		t.Errorf("the comment has another mark than its own:\n%s", got)
	}
}

// Scenario: GitHub's reply is lost (spec change-writing).
func TestTheCommentIsWrittenOnceWhenGitHubsReplyIsLost(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	d.lostReplies = 1
	_, err := runLoomFlow(t, build.ProposeChange, task522, d)
	plain := withoutComment(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"})
	if got := bodiesOf(d.answers()); len(got) != 1 || err == nil || build.Reason(err) != plain {
		t.Errorf("the issue got %q and the flow ended with %v, want one comment and %q", got, err, plain)
	}
}

// Scenario: Another job goes on with the flow (spec change-writing), as far as a test without Temporal's server can show it:
// the comment of this try is on the issue already, and it names who asked, so that the flow, which carries who asked, writes
// no second one.
func TestTheCommentOfThisTryIsThereAlready(t *testing.T) {
	f := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	if _, err := runLoomFlow(t, build.ProposeChange, task522, d); err == nil {
		t.Fatal("the flow succeeded")
	}
	first := onlyComment(t, d)
	// The same try, goes on in a job of alice's, who is not who asked.
	f2 := &fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")}
	d.fakeGitHub = f2
	if _, err := runLoomFlow(t, build.ProposeChange, build.Change{Repository: "loom", Issue: 522, AskedBy: "alice"}, d); err == nil {
		t.Fatal("the flow succeeded")
	}
	if got := onlyComment(t, d); got != first || !strings.Contains(got, "@mona") || strings.Contains(got, "alice") {
		t.Errorf("the comment is\n%q\nwant the first, which mentions mona", got)
	}
}

// Scenario: A second try (spec change-writing): another flow has another run ID, so the first comment doesn't count.
func TestASecondTryHasItsOwnComment(t *testing.T) {
	d := aLoomTask(&fakeGitHub{endsAfter: 1, conclusion: "failure", noChange: reasonOf(t, "Two changes.")})
	d.comments = append(d.comments, &fakeComment{id: 4999, by: "github-actions", bot: true,
		body: "<!-- loom:no-design try: 0197f3c2-5b1e-7c40-9d3a-2f6b8e1a7c55 -->\n@mona The factory wrote no design, and its agent says why ([run](" + runURL(100) + ")):\n\nTwo changes.\n"})
	if _, err := runLoomFlow(t, build.ProposeChange, task522, d); err == nil {
		t.Fatal("the flow succeeded")
	}
	all := d.comments
	if len(all) != 2 || !strings.HasPrefix(all[1].body, markOfTry) || !strings.Contains(all[1].body, runURL(101)) || !strings.Contains(all[0].body, runURL(100)) {
		t.Errorf("the issue has %d comments, want two, each with the link to its own run", len(all))
	}
}

// proposeJob runs the job of build.yaml for the flow propose on issue 522 of loom, started by actor, for the person that the
// workflow names.
func proposeJob(ctx context.Context, temporal, github, actor, asked string) (int, string) {
	env := map[string]string{"DEFINITIONS": oneReviewer,
		"TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"GITHUB_SERVER_URL": "https://github.com", "GITHUB_RUN_ID": "202",
		"FLOW": "propose", "REPOSITORY": "loom", "ISSUE": "522",
		"GITHUB_TRIGGERING_ACTOR": actor, "ASKED_BY": asked,
	}
	var out bytes.Buffer
	code := build.Main(ctx, build.Flows, func(name string) string { return env[name] }, &out)
	return code, out.String()
}

// Scenario: Started for someone (spec change-writing), as the job gives it to the flow in Temporal.
func TestAJobStartedForSomeoneMentionsThem(t *testing.T) {
	f := &fakeGitHub{conclusion: "failure", failedJob: "act", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	temporal, github := discussServers(t, d)
	code, out := proposeJob(t.Context(), temporal, github, "github-actions[bot]", "alice")
	ends(t, code, 1, out, "::error::no change was written", runURL(101))
	if got := onlyComment(t, d); !strings.Contains(got, "@alice The factory wrote no design, and its agent says why") || strings.Contains(got, "mona") {
		t.Errorf("the comment is %q", got)
	}
}

// Scenario: Another job goes on with the flow (spec change-writing): mona's job is lost while the step runs, and a job that
// alice starts finishes the flow.
func TestAnotherJobGoesOnWithTheFlow(t *testing.T) {
	f := &fakeGitHub{conclusion: "failure", failedJob: "act", noChange: reasonOf(t, "Two changes.")}
	d := aLoomTask(f)
	temporal, github := discussServers(t, d)
	ctx, cancel := context.WithCancel(t.Context())
	f.endsAfter, f.onRead = 1, cancel
	proposeJob(ctx, temporal, github, "mona", "")
	f.onRead = nil
	code, out := proposeJob(t.Context(), temporal, github, "alice", "")
	ends(t, code, 1, out, "::error::no change was written")
	if got := onlyComment(t, d); !strings.HasPrefix(got, "<!-- loom:no-design try: ") || !strings.Contains(got, "@mona ") || strings.Contains(got, "alice") {
		t.Errorf("the comment is %q, want one that mentions mona", got)
	}
	if len(f.starts) != 1 {
		t.Errorf("started %v, want one run of the step", f.starts)
	}
}
