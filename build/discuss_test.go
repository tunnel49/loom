package build_test

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

var discussStarted = map[string]string{"step": "discuss", "repository": "loom", "issue": "479"}

const failedComment = "The factory couldn't answer this time: [the run](" + jobRunURL + ") says why. Another comment starts a new try."

// wantStartedOnce checks that the step discuss was started this many times, each for issue 479 of loom.
func wantStarted(t *testing.T, d *fakeDiscussion, n int) {
	t.Helper()
	starts := d.startsOfDiscuss()
	if len(starts) != n {
		t.Fatalf("started %v, want the step discuss %d times", starts, n)
	}
	for _, s := range starts {
		if !maps.Equal(s, discussStarted) {
			t.Errorf("started %v, want %v", s, discussStarted)
		}
	}
}

// silent checks that the issue got no comment and no reaction.
func silent(t *testing.T, d *fakeDiscussion) {
	t.Helper()
	for _, r := range d.requests {
		if r == "write" || r == "reaction" {
			t.Errorf("GitHub was asked for %s, want no comment and no reaction", r)
		}
	}
	if len(d.eventsNow()) != 0 {
		t.Errorf("there were %v, want nothing", d.eventsNow())
	}
}

func bodiesOf(cs []*fakeComment) []string {
	var all []string
	for _, c := range cs {
		all = append(all, c.body)
	}
	return all
}

func failureComments(d *fakeDiscussion) int {
	n := 0
	for _, c := range d.answers() {
		if c.body == failedComment {
			n++
		}
	}
	return n
}

// answerNaming is the answer of the sample, naming the comment up to which the agent had read, for step run 101.
func answerNaming(readTo int64, run int) string {
	return fmt.Sprintf(`<!-- loom:answer read-to: %s -->
**The factory's agent answers.** ([run](%s))

**Does it count empty lines?**
Yes, as wc does.

**What I understood**
- Only words count, not characters.

**What I need to know**
1. What about a missing file?
   I suggest: Fail and name it, as the other commands do.

**Still open**
- Whether it reads standard input.
`, commentURL(479, readTo), runURL(run))
}

// Scenario: A question gets an answer (spec issue-discussion).
func TestAQuestionGetsAnAnswer(t *testing.T) {
	d := newDiscussion()
	got, err := runDiscuss(t, d, func(*testsuite.TestWorkflowEnvironment) { d.endsAfter = 2 })
	wantStarted(t, d, 1)
	answers := d.answers()
	if err != nil || len(answers) != 1 || len(d.comments) != 2 {
		t.Fatalf("got %+v, %v with the comments %q", got, err, bodiesOf(d.comments))
	}
	if answers[0].body != answerNaming(4710, 101) {
		t.Errorf("the answer is\n%s\nwant\n%s", answers[0].body, answerNaming(4710, 101))
	}
	if got.Run != runURL(101) || got.Comment != commentURL(479, 5000) {
		t.Errorf("got %+v, want links to the comment and to run 101", got)
	}
}

// Scenario: A question gets an answer (spec issue-discussion): the form starts the flow by the name discuss.
func TestADiscussionIsStartedByItsName(t *testing.T) {
	d := newDiscussion()
	temporal, github := discussServers(t, d)
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "::notice::Built: "+commentURL(479, 5000), runURL(101))
	wantStarted(t, d, 1)
	if len(d.answers()) != 1 {
		t.Errorf("the issue has the comments %q, want one answer", bodiesOf(d.comments))
	}
}

// Scenario: Several comments in a row (spec issue-discussion): also when GitHub gives them in several answers.
func TestSeveralCommentsInARow(t *testing.T) {
	d := newDiscussion()
	d.comments = nil
	for i := range 230 {
		d.person(int64(100+i), fmt.Sprint("A question, ", i))
	}
	got, err := runDiscuss(t, d)
	if err != nil || got.Comment == "" || len(d.answers()) != 1 {
		t.Fatalf("the first got %+v, %v", got, err)
	}
	if want := answerNaming(329, 101); d.answers()[0].body != want {
		t.Errorf("the answer is\n%s\nwant it to name the last comment", d.answers()[0].body)
	}
	got, err = runDiscuss(t, d)
	if err != nil || !strings.Contains(got.Nothing, "answered") || got.Run != "" {
		t.Errorf("the second got %+v, %v, want it to say that everything is answered", got, err)
	}
	wantStarted(t, d, 1)
	if len(d.answers()) != 1 {
		t.Errorf("the issue has %d answers, want one", len(d.answers()))
	}
	if d.graphql != 6 || !slices.Equal(d.roleAsks, []string{"alice"}) {
		t.Errorf("GitHub was asked for the comments %d times and for the roles of %v, want 3 pages twice and alice once", d.graphql, d.roleAsks)
	}
}

// Scenario: A comment that came while the answer was written (spec issue-discussion).
func TestACommentCameWhileTheAnswerWasWritten(t *testing.T) {
	d := newDiscussion()
	d.person(4711, "And empty files?")
	d.addComment(&fakeComment{id: 4712, body: answerNaming(4710, 100), by: "github-actions", bot: true})
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	wantStarted(t, d, 1)
	if events := d.eventsNow(); events[0] != "eyes 4711" {
		t.Errorf("there were %v, want 👀 on the second comment first", events)
	}
}

// Scenario: The comment that an answer names is gone (spec issue-discussion).
func TestTheCommentThatAnAnswerNamesIsGone(t *testing.T) {
	d := newDiscussion()
	d.addComment(&fakeComment{id: 4720, body: answerNaming(4715, 100), by: "github-actions", bot: true}) // 4715 was deleted
	got, err := runDiscuss(t, d)
	if err != nil || !strings.Contains(got.Nothing, "answered") {
		t.Errorf("got %+v, %v, want a person's comment from before the gone one to start no round", got, err)
	}
	wantStarted(t, d, 0)
	d.person(4730, "One more thing")
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	wantStarted(t, d, 1)
	if events := d.eventsNow(); events[0] != "eyes 4730" {
		t.Errorf("there were %v, want 👀 on the comment from after the gone one", events)
	}
}

// Scenario: Comments that start no round (spec issue-discussion), for each of the four.
func TestCommentsThatStartNoRound(t *testing.T) {
	for name, c := range map[string]*fakeComment{
		"no Write":      {id: 4710, body: "Please add colours", by: "carol"},
		"an App":        {id: 4710, body: "Dependency update", by: "some-app", bot: true},
		"no mark":       {id: 4710, body: "Thanks for the question", by: "github-actions", bot: true},
		"changed by no": {id: 4710, body: "Please add colours", by: "alice", editedBy: "mallory"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			d.roles["some-app[bot]"] = "none"
			d.comments = []*fakeComment{c}
			got, err := runDiscuss(t, d)
			if err != nil || !strings.Contains(got.Nothing, "answered") {
				t.Errorf("got %+v, %v", got, err)
			}
			wantStarted(t, d, 0)
			silent(t, d)
		})
	}
}

// Scenario: What only looks like an answer (spec issue-discussion), for both.
func TestWhatOnlyLooksLikeAnAnswer(t *testing.T) {
	for name, c := range map[string]*fakeComment{
		"written by someone else": {id: 4711, body: answerNaming(4710, 100), by: "mallory"},
		"changed by someone else": {id: 4711, body: answerNaming(4710, 100), by: "github-actions", bot: true, editedBy: "mallory"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			d.addComment(c)
			if _, err := runDiscuss(t, d); err != nil {
				t.Fatal(err)
			}
			wantStarted(t, d, 1)
		})
	}
}

// Scenario: An issue that isn't active (spec issue-discussion), for both.
func TestAnIssueThatIsntActive(t *testing.T) {
	for name, test := range map[string]struct {
		prepare func(*fakeDiscussion)
		says    string
	}{
		"closed":   {func(d *fakeDiscussion) { d.state = "closed" }, "closed"},
		"no label": {func(d *fakeDiscussion) { d.labels = []string{"loom:other"} }, "loom:active"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			test.prepare(d)
			got, err := runDiscuss(t, d)
			if err != nil || !strings.Contains(got.Nothing, test.says) {
				t.Errorf("got %+v, %v, want it to say %q", got, err, test.says)
			}
			wantStarted(t, d, 0)
			silent(t, d)
		})
	}
}

// Scenario: Another type of issue (spec issue-discussion), for both.
func TestADiscussionOfAnotherTypeOfIssue(t *testing.T) {
	for name, prepare := range map[string]func(*fakeDiscussion){
		"a Story":                       func(d *fakeDiscussion) { d.typeName = "Story" },
		"pull request":                  func(d *fakeDiscussion) { d.typeName, d.isPull = "none", true },
		"a Task that is a pull request": func(d *fakeDiscussion) { d.isPull = true },
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			prepare(d)
			got, err := runDiscuss(t, d)
			if err != nil || !strings.Contains(got.Nothing, "Tasks only") {
				t.Errorf("got %+v, %v, want it to say that it works on Tasks only", got, err)
			}
			wantStarted(t, d, 0)
			silent(t, d)
		})
	}
}

// Scenario: Another repository (spec issue-discussion).
func TestADiscussionInAnotherRepository(t *testing.T) {
	d := newDiscussion()
	_, err := runDiscussOn(t, "loom-e2e", 7, d)
	failsWith(t, err, "loom's own issues only")
	wantStarted(t, d, 0)
	if d.asks() != 0 {
		t.Errorf("GitHub was asked %v, want nothing", d.requests)
	}
}

// Scenario: The round starts (spec issue-discussion).
func TestTheRoundStarts(t *testing.T) {
	d := newDiscussion()
	d.person(4711, "And empty files?")
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	if want := []string{"eyes 4711", "start 1", "comment 5000"}; !slices.Equal(d.eventsNow(), want) {
		t.Errorf("there were %v, want %v: 👀 on the second comment only, before the run", d.eventsNow(), want)
	}
}

// Scenario: Nothing to say (spec issue-discussion).
func TestNothingToSay(t *testing.T) {
	d := newDiscussion()
	d.parts = map[string]any{}
	got, err := runDiscuss(t, d)
	if err != nil || !got.Quiet || got.Run != runURL(101) || got.Comment != "" {
		t.Errorf("got %+v, %v, want a flow that says that nothing needed an answer and links run 101", got, err)
	}
	if want := []string{"eyes 4710", "start 1"}; !slices.Equal(d.eventsNow(), want) {
		t.Errorf("there were %v, want %v", d.eventsNow(), want)
	}
	// The person's comment still counts as not answered.
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	wantStarted(t, d, 2)
}

// Scenario: Nothing to say (spec issue-discussion): the run page.
func TestNothingToSayOnTheRunPage(t *testing.T) {
	d := newDiscussion()
	d.parts = map[string]any{}
	temporal, github := discussServers(t, d)
	code, out := discussJob(t.Context(), "discuss", temporal, github, "479")
	ends(t, code, 0, out, "::notice::The step found nothing that needed an answer: "+runURL(101))
}

// Scenario: All four parts (spec issue-discussion).
func TestAllFourParts(t *testing.T) {
	d := newDiscussion()
	d.parts = map[string]any{
		"replies":    []any{map[string]any{"asked": "Does it count empty lines?", "reply": "Yes, as wc does."}},
		"understood": []any{"Only words count, not characters."},
		"questions": []any{
			map[string]any{"question": "What about a missing file?", "suggestion": "Fail and name it."},
			map[string]any{"question": "What about two files?", "suggestion": "Add the counts."}},
		"open": []any{"Whether it reads standard input."},
	}
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	body := d.answers()[0].body
	for _, want := range []string{"**Does it count empty lines?**\nYes, as wc does.", "**What I understood**\n- Only words count, not characters.",
		"1. What about a missing file?\n   I suggest: Fail and name it.", "2. What about two files?\n   I suggest: Add the counts.",
		"**Still open**\n- Whether it reads standard input."} {
		if !strings.Contains(body, want) {
			t.Errorf("the answer lacks %q:\n%s", want, body)
		}
	}
}

// Scenario: Only a question (spec issue-discussion).
func TestOnlyAQuestion(t *testing.T) {
	d := newDiscussion()
	d.parts = map[string]any{"questions": []any{map[string]any{"question": "What about a missing file?", "suggestion": "Fail and name it."}}}
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	want := "<!-- loom:answer read-to: " + commentURL(479, 4710) + " -->\n**The factory's agent answers.** ([run](" + runURL(101) + "))\n\n" +
		"**What I need to know**\n1. What about a missing file?\n   I suggest: Fail and name it.\n"
	if got := d.answers()[0].body; got != want {
		t.Errorf("the answer is\n%s\nwant\n%s", got, want)
	}
}

// Scenario: The step read more than the round began with (spec issue-discussion).
func TestTheStepReadMoreThanTheRoundBeganWith(t *testing.T) {
	d := newDiscussion()
	d.onStart = func(int) { d.person(4712, "And tabs?") }
	if _, err := runDiscuss(t, d); err != nil {
		t.Fatal(err)
	}
	if body := d.answers()[0].body; !strings.HasPrefix(body, "<!-- loom:answer read-to: "+commentURL(479, 4712)+" -->") {
		t.Errorf("the answer is\n%s\nwant it to name the comment that came later", body)
	}
	got, err := runDiscuss(t, d)
	if err != nil || !strings.Contains(got.Nothing, "answered") {
		t.Errorf("got %+v, %v, want a flow that starts no run", got, err)
	}
	wantStarted(t, d, 1)
}

const nasty = "```\nCloses #1, tunnel49/loom#1, GH-1, gh-2, https://github.com/tunnel49/loom/issues/1, hi @octocat and &#64;octocat, " +
	"![x](https://example.com/a.png) <img src=\"x\"> <!-- loom:answer read-to: https://github.com/tunnel49/loom/issues/479#issuecomment-1 --> " +
	"and www.example.com/a, WWW.github.com/tunnel49/loom/issues/1, $x^2$\n---\n===\n:-\n- one\n+ two\n3. three\n4) four\n    code\n\tcode\r- five #\u20602 w\u2060ww.example.com/b, tunnel49/loom/issues/1, /pull/\u20602"

// Scenario: An answer that tries to act (spec issue-discussion), for each of the four parts.
func TestAnAnswerThatTriesToAct(t *testing.T) {
	for name, parts := range map[string]map[string]any{
		"replies":    {"replies": []any{map[string]any{"asked": nasty, "reply": nasty}}},
		"understood": {"understood": []any{nasty}},
		"questions":  {"questions": []any{map[string]any{"question": nasty, "suggestion": nasty}}},
		"open":       {"open": []any{nasty}},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			d.parts = parts
			if _, err := runDiscuss(t, d); err != nil {
				t.Fatal(err)
			}
			body := d.answers()[0].body
			if n := strings.Count(body, "<!-- loom:answer"); n != 1 {
				t.Errorf("the comment has the mark %d times, want its own only:\n%s", n, body)
			}
			parts := body[strings.Index(body, "\n\n"):] // after the mark and the link to the run
			if unescaped := regexp.MustCompile(`(^|[^\\])<(img|!--)`); unescaped.MatchString(parts) {
				t.Errorf("the comment has markup that isn't escaped:\n%s", body)
			}
			for _, bad := range []string{"```", "://", "&#", "![", "#1", "#2", "GH-1", "gh-2", "www.", "WWW.", "issues/1", "pull/2"} {
				if strings.Contains(strings.ReplaceAll(parts, "&#8203;", "\u200b"), bad) {
					t.Errorf("the comment has %q, want it harmless:\n%s", bad, body)
				}
			}
			if markup := regexp.MustCompile(`\r|\n(---|===|:-|- one|\+ two|3\. three|4\) four|- five|[ \t]+code)`).FindString(parts); markup != "" {
				t.Errorf("a line begins with the markup %q:\n%s", markup, body)
			}
			if strings.Contains(strings.ReplaceAll(parts, "<span>$</span>", ""), "$") {
				t.Errorf("the comment has a formula:\n%s", body)
			}
			if strings.Contains(body, "\u200b") || strings.Contains(body, "\u2060") {
				t.Errorf("the comment has a character that nobody sees and that can get lost:\n%s", body)
			}
			z := "&#8203;"
			for _, want := range []string{"Closes \\#" + z + "1", "tunnel49/loom\\#" + z + "1", "GH-" + z + "1", "gh-" + z + "2", "https:" + z + "//github.com",
				"@" + z + "octocat", "\\&\\#" + z + "64;octocat", "\\!\\[x\\]", "\\<img src=\"x\"\\>", "\\<\\!-- loom:answer",
				"www" + z + ".example.com/a", "WWW" + z + ".github.com", "<span>$</span>x^2<span>$</span>", "\\---", "\\===", "\\:-", "\\- one", "\\+ two",
				"3\\. three", "4\\) four", "\\- five", "\\#" + z + "2", "www" + z + ".example.com/b", "tunnel49/loom/issues/" + z + "1", "/pull/" + z + "2"} {
				if !strings.Contains(body, want) {
					t.Errorf("the comment lacks %q:\n%s", want, body)
				}
			}
			if strings.Contains(strings.ReplaceAll(body, "@"+z, ""), "@") {
				t.Errorf("a name follows an @ in\n%s", body)
			}
		})
	}
}

// Scenario: The step fails (spec issue-discussion).
func TestTheStepFails(t *testing.T) {
	d := newDiscussion()
	d.conclusion, d.jobMessage = "failure", "Closes #1"
	_, err := runDiscuss(t, d)
	failsWith(t, err, "Closes #1", runURL(101))
	if bodies := bodiesOf(d.answers()); !slices.Equal(bodies, []string{failedComment}) {
		t.Errorf("the issue got %q, want the one comment that says that the factory couldn't answer", bodies)
	}
}

// Scenario: What the step hands back can't be read (spec issue-discussion).
func TestWhatTheStepHandsBackCantBeRead(t *testing.T) {
	for name, prepare := range map[string]func(*fakeDiscussion){
		"no artifact": func(d *fakeDiscussion) { d.noArtifact = true },
		"not json":    func(d *fakeDiscussion) { d.rawAnswer = "<html>" },
		"read to nothing": func(d *fakeDiscussion) {
			d.rawAnswer = `{"replies":[],"understood":["x"],"questions":[],"open":[],"needed":true,"read_to":"https://example.com/"}`
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			prepare(d)
			_, err := runDiscuss(t, d)
			failsWith(t, err, "can't be read", runURL(101))
			if bodies := bodiesOf(d.answers()); !slices.Equal(bodies, []string{failedComment}) {
				t.Errorf("the issue got %q, want the one comment that says that the factory couldn't answer", bodies)
			}
		})
	}
}

// Scenario: GitHub doesn't give the discussion (spec issue-discussion), for each of the three.
func TestGitHubDoesntGiveTheDiscussion(t *testing.T) {
	for name, prepare := range map[string]func(*fakeDiscussion){
		"the issue":    func(d *fakeDiscussion) { d.issueRefuse = "Resource not accessible by integration" },
		"the comments": func(d *fakeDiscussion) { d.commentsRefuse = "Resource not accessible by integration" },
		"a role":       func(d *fakeDiscussion) { d.roleRefuse = "Resource not accessible by integration" },
	} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			prepare(d)
			_, err := runDiscuss(t, d)
			failsWith(t, err, "Resource not accessible by integration")
			wantStarted(t, d, 0)
			if bodies := bodiesOf(d.answers()); !slices.Equal(bodies, []string{failedComment}) {
				t.Errorf("the issue got %q, want the one comment that says that the factory couldn't answer", bodies)
			}
		})
	}
}

// Scenario: A start after a round that failed (spec issue-discussion).
func TestAStartAfterARoundThatFailed(t *testing.T) {
	d := newDiscussion()
	d.conclusion = "failure"
	if _, err := runDiscuss(t, d); err == nil {
		t.Fatal("the first round succeeded")
	}
	d.conclusion = ""
	got, err := runDiscuss(t, d)
	if err != nil || got.Comment == "" {
		t.Fatalf("got %+v, %v", got, err)
	}
	wantStarted(t, d, 2)
	if want := []string{"eyes 4710", "start 1", "comment 5000", "start 2", "comment 5001"}; !slices.Equal(d.eventsNow(), want) {
		t.Errorf("there were %v, want %v: both rounds for the same comment", d.eventsNow(), want)
	}
	if want := answerNaming(4710, 102); d.answers()[1].body != want {
		t.Errorf("the answer is\n%s\nwant\n%s", d.answers()[1].body, want)
	}
}

// Scenario: GitHub refuses the comment (spec issue-discussion).
func TestGitHubRefusesTheComment(t *testing.T) {
	d := newDiscussion()
	d.conclusion, d.jobMessage, d.writeRefuse = "failure", "the agent gave up", "Resource not accessible by integration"
	_, err := runDiscuss(t, d)
	failsWith(t, err, "the agent gave up", "Resource not accessible by integration")
	if len(d.answers()) != 0 {
		t.Errorf("the issue got %q, want nothing", bodiesOf(d.answers()))
	}
}

// Scenario: GitHub's answer is lost (spec issue-discussion), for both comments.
func TestGitHubsAnswerIsLost(t *testing.T) {
	t.Run("the answer", func(t *testing.T) {
		d := newDiscussion()
		d.lostReplies = 1
		got, err := runDiscuss(t, d)
		if err != nil || got.Comment != commentURL(479, 5000) || len(d.answers()) != 1 {
			t.Errorf("got %+v, %v with the comments %q, want the answer once", got, err, bodiesOf(d.answers()))
		}
	})
	t.Run("that the round failed", func(t *testing.T) {
		d := newDiscussion()
		d.conclusion, d.lostReplies = "failure", 1
		_, err := runDiscuss(t, d)
		failsWith(t, err, "the step ended as failure")
		if failureComments(d) != 1 || len(d.answers()) != 1 {
			t.Errorf("the issue got %q, want the comment once", bodiesOf(d.answers()))
		}
	})
}

// Scenario: GitHub's answer is lost (spec issue-discussion): GitHub then refuses to give the comments, once or for good.
func TestGitHubsAnswerIsLostAndThenRefuses(t *testing.T) {
	for name, refusals := range map[string]int{"once": 1, "for good": 0} {
		t.Run(name, func(t *testing.T) {
			d := newDiscussion()
			d.lostReplies = 1
			d.onWrite = func() {
				d.mu.Lock()
				defer d.mu.Unlock()
				d.commentsRefuse, d.refusals = "Resource not accessible by integration", refusals
			}
			got, err := runDiscuss(t, d)
			if refusals == 1 && (err != nil || got.Comment != commentURL(479, 5000) || got.Run != runURL(101)) {
				t.Errorf("got %+v, %v, want the answer that is on the issue", got, err)
			}
			if refusals == 0 {
				failsWith(t, err, "the answer can't be written", "the comment that says so can't be written", "Resource not accessible by integration")
			}
			if len(d.answers()) != 1 || failureComments(d) != 0 {
				t.Errorf("the issue got %q, want the answer only", bodiesOf(d.answers()))
			}
		})
	}
}

// Scenario: The step takes too long (spec issue-discussion).
func TestTheDiscussionStepTakesTooLong(t *testing.T) {
	d := newDiscussion()
	d.hold("479")
	_, err := runDiscuss(t, d)
	failsWith(t, err, "took longer than 2h")
	if !slices.Equal(bodiesOf(d.answers()), []string{failedComment}) || d.runs[0].conclusion != "cancelled" {
		t.Errorf("the issue got %q and the run %q, want the comment and a run that was cancelled", bodiesOf(d.answers()), d.runs[0].conclusion)
	}
}

// Scenario: The flow is cancelled (spec issue-discussion).
func TestTheDiscussionIsCancelled(t *testing.T) {
	d := newDiscussion()
	d.hold("479")
	_, err := runDiscuss(t, d, func(env *testsuite.TestWorkflowEnvironment) {
		d.onRead = func(_, n int) {
			if n == 5 {
				env.CancelWorkflow()
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	if !slices.Equal(bodiesOf(d.answers()), []string{failedComment}) || d.runs[0].conclusion != "cancelled" || d.runs[0].status != "completed" {
		t.Errorf("the issue got %q and the run is %+v, want the comment and a run that was cancelled", bodiesOf(d.answers()), d.runs[0])
	}
}

// Scenario: Cancelled while the answer is written (spec issue-discussion).
func TestCancelledWhileTheAnswerIsWritten(t *testing.T) {
	d := newDiscussion()
	got, err := runDiscuss(t, d, func(env *testsuite.TestWorkflowEnvironment) {
		d.onWrite = func() {
			env.CancelWorkflow()
			time.Sleep(100 * time.Millisecond)
		}
	})
	if err != nil || got.Comment != commentURL(479, 5000) {
		t.Errorf("got %+v, %v, want the answer", got, err)
	}
	if len(d.answers()) != 1 || failureComments(d) != 0 {
		t.Errorf("the issue got %q, want the answer only", bodiesOf(d.answers()))
	}
}

// Scenario: GitHub refuses the comment (spec issue-discussion): of a round that is cancelled.
func TestGitHubRefusesTheCommentOfACancelledRound(t *testing.T) {
	d := newDiscussion()
	d.hold("479")
	d.writeRefuse = "Resource not accessible by integration"
	_, err := runDiscuss(t, d, func(env *testsuite.TestWorkflowEnvironment) {
		d.onRead = func(_, n int) {
			if n == 5 {
				env.CancelWorkflow()
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	if !temporal.IsCanceledError(err) || !strings.Contains(build.Reason(err), "cancelled; the comment that says so can't be written: ") ||
		!strings.Contains(build.Reason(err), "Resource not accessible by integration") {
		t.Errorf("got %q (%v), want cancelled, with GitHub's own message", build.Reason(err), err)
	}
}

// Scenario: Claude's limit is used up (spec issue-discussion).
func TestClaudesLimitIsUsedUpOnADiscussion(t *testing.T) {
	d := newDiscussion()
	d.conclusion, d.jobMessage = "failure", "Claude's limit is used up until 2026-12-24T07:00:00Z."
	_, err := runDiscuss(t, d)
	failsWith(t, err, "Claude's limit is used up until 2026-12-24T07:00:00Z.")
	wantStarted(t, d, 1)
	if !slices.Equal(bodiesOf(d.answers()), []string{failedComment}) {
		t.Errorf("the issue got %q, want the comment", bodiesOf(d.answers()))
	}
}

// Scenario: 👀 shows that a round works on a comment (spec issue-discussion): a reaction that GitHub refuses stops the round.
func TestAReactionThatGitHubRefuses(t *testing.T) {
	d := newDiscussion()
	d.eyesRefuse = "Resource not accessible by integration"
	_, err := runDiscuss(t, d)
	failsWith(t, err, "👀 can't be set", "Resource not accessible by integration")
	wantStarted(t, d, 0)
}

// Scenario: A round that fails says so on the issue (spec issue-discussion): the comment is no answer, so it covers nothing.
func TestTheFailureCommentIsNoAnswer(t *testing.T) {
	if strings.HasPrefix(failedComment, "<!-- loom:answer") {
		t.Fatal("the comment begins with the mark of an answer")
	}
	d := newDiscussion()
	d.conclusion = "failure"
	for range 2 {
		if _, err := runDiscuss(t, d); err == nil {
			t.Fatal("a round succeeded")
		}
	}
	wantStarted(t, d, 2)
	if failureComments(d) != 2 {
		t.Errorf("the issue got %q, want one comment for each round", bodiesOf(d.answers()))
	}
}
