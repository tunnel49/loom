package build_test

import (
	"strings"
	"testing"
)

// reasonComment is the factory's reason for no design, as a comment of github-actions[bot] with the ID.
func reasonComment(id int64) *fakeComment {
	return &fakeComment{id: id, by: "github-actions", bot: true,
		body: "<!-- loom:no-design try: 0197f3c2-5b1e-7c40-9d3a-2f6b8e1a7c55 -->\n@mona The factory wrote no design: its step failed, and there is no reason from the agent.\n"}
}

// decided is a Task whose change isn't written, with the factory's reason for no design and alice's answer to it.
func decided() *fakeDiscussion {
	d := newDiscussion()
	d.fakeGitHub = &fakeGitHub{}
	d.body = "## Change\n\n`say-why-no-design`\n"
	d.comments = []*fakeComment{reasonComment(4700), {id: 4710, body: "Yes, split it like that", by: "alice"}}
	return d
}

// Scenario: The person decides (spec issue-discussion).
func TestThePersonDecides(t *testing.T) {
	d := decided()
	got, err := runDiscuss(t, d)
	if err != nil || got.Started != runURL(901) {
		t.Fatalf("got %+v, %v; want a success with the link to the run that was started", got, err)
	}
	want := map[string]string{"flow": "task", "repository": "loom", "issue": "479", "asked-by": "alice"}
	if len(d.taskStarts) != 1 || !mapsEqual(d.taskStarts[0], want) {
		t.Errorf("started %v, want once %v", d.taskStarts, want)
	}
	if events := strings.Join(d.eventsNow(), ","); events != "eyes 4710,start task" {
		t.Errorf("events %q, want 👀 on her comment and then the start", events)
	}
	wantStarted(t, d, 0)
	if bodies := bodiesOf(d.answers()); len(bodies) != 0 {
		t.Errorf("the issue got %q", bodies)
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// Scenario: There is a design by now (spec issue-discussion), for each of the two.
func TestThereIsADesignByNow(t *testing.T) {
	t.Run("on main", func(t *testing.T) {
		d := decided()
		d.changes = []string{"say-why-no-design"}
		if _, err := runDiscuss(t, d); err != nil {
			t.Fatal(err)
		}
		wantStarted(t, d, 1)
		if len(d.taskStarts) != 0 {
			t.Errorf("the flow task was started: %v", d.taskStarts)
		}
	})
	t.Run("in an open pull request", func(t *testing.T) {
		d := decided()
		d.fakeGitHub.pulls = []map[string]any{pull("tunnel49/loom", 22, "tunnel49-loom-finalize[bot]", "main", "propose/479-say-why", "tunnel49/loom", "ccc")}
		if _, err := runDiscuss(t, d); err != nil {
			t.Fatal(err)
		}
		wantStarted(t, d, 1)
		if len(d.taskStarts) != 0 {
			t.Errorf("the flow task was started: %v", d.taskStarts)
		}
	})
}

// Scenario: Nobody has answered (spec issue-discussion), and the reason alone starts no round and is no answer.
func TestNobodyHasAnsweredTheReason(t *testing.T) {
	d := decided()
	d.comments = []*fakeComment{{id: 4600, body: "Does it count empty lines?", by: "alice"},
		{id: 4650, body: answerNaming(4600, 101), by: "github-actions", bot: true}, reasonComment(4700)}
	got, err := runDiscuss(t, d)
	if err != nil || got.Nothing != "everything on the issue is answered" {
		t.Errorf("got %+v, %v; want a success that says that everything is answered", got, err)
	}
	wantStarted(t, d, 0)
	if len(d.taskStarts) != 0 || len(d.eventsNow()) != 0 {
		t.Errorf("started %v, events %v", d.taskStarts, d.eventsNow())
	}
}

// Scenario: The scenarios that issue-discussion has today still hold: a comment from before the reason is answered by a
// round, as the reason is no answer.
func TestAQuestionFromBeforeTheReasonStillStartsARound(t *testing.T) {
	d := decided()
	d.comments = []*fakeComment{{id: 4600, body: "Does it count empty lines?", by: "alice"}, reasonComment(4700)}
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	wantStarted(t, d, 1)
	if len(d.taskStarts) != 0 {
		t.Errorf("the flow task was started: %v", d.taskStarts)
	}
}

// Scenario: What only looks like the factory's reason (spec issue-discussion): a copy of the mark by a person is no reason, so
// a comment below it starts a round.
func TestACopyOfTheMarkIsNoReason(t *testing.T) {
	d := decided()
	d.comments[0] = &fakeComment{id: 4700, body: reasonComment(0).body, by: "bob"}
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	wantStarted(t, d, 1)
	if len(d.taskStarts) != 0 {
		t.Errorf("the flow task was started: %v", d.taskStarts)
	}
}

// Scenario: GitHub refuses to start the design (spec issue-discussion).
func TestGitHubRefusesToStartTheDesign(t *testing.T) {
	d := decided()
	d.taskRefuse = "Resource not accessible by integration"
	_, err := runDiscuss(t, d)
	failsWith(t, err, "Resource not accessible by integration")
	if got := bodiesOf(d.answers()); len(got) != 1 || got[0] != failedComment {
		t.Errorf("the issue got %q, want the comment that says that the factory couldn't answer", got)
	}
	wantStarted(t, d, 0)
}
