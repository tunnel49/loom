package build_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// logOf gives the log of a job act: the lines before the session, the lines of the session with a line of the model proxy
// between each, and a line after it. Each line begins with a time and a space.
func logOf(session ...string) string {
	lines := []string{"Prompt: {\"say\":\"nothing\"}", "[proxy] listening on :8080"}
	for _, s := range session {
		lines = append(lines, s, "[proxy] POST /v1/messages 200")
	}
	lines = append(lines, "Post job cleanup.")
	for i, l := range lines {
		lines[i] = fmt.Sprintf("2026-12-24T05:00:%02d.1234567Z %s", i%60, l)
	}
	return strings.Join(lines, "\n") + "\n"
}

var threeLines = []string{`{"type":"system","subtype":"init"}`, `{"type":"assistant","text":"I run ls"}`,
	`{"duration_ms":3,"type":"result","subtype":"success"}`}

// sessionOfSize gives lines of a session that are n bytes of text once joined with line breaks, most of them of 1,000.
func sessionOfSize(n int) []string {
	var lines []string
	for remaining := n; remaining > 0; {
		size := min(remaining, 1000)
		if remaining > 1000 && remaining-size-1 < 60 {
			size = remaining - 61
		}
		head := fmt.Sprintf(`{"type":"assistant","n":%d,"t":"`, len(lines))
		lines = append(lines, head+strings.Repeat("a", size-len(head)-2)+`"}`)
		remaining -= size + 1
	}
	return lines
}

// warnedWith checks that the run page has exactly one warning, which has all the parts.
func warnedWith(t *testing.T, f *fakeGitHub, parts ...string) {
	t.Helper()
	w := f.warned()
	if len(w) != 1 {
		t.Fatalf("the run page has the warnings %q, want one", w)
	}
	for _, p := range parts {
		if !strings.Contains(w[0], p) {
			t.Errorf("the warning %q lacks %q", w[0], p)
		}
	}
}

func noWarning(t *testing.T, f *fakeGitHub) {
	t.Helper()
	if w := f.warned(); len(w) != 0 {
		t.Errorf("the run page has the warnings %q", w)
	}
}

func hasSession(t *testing.T, f *fakeGitHub, repository string, issue int, names []string, text string) {
	t.Helper()
	got, joined := f.saved(repository, issue)
	if !slices.Equal(got, names) {
		t.Errorf("issue %d has the artifacts %q, want %q", issue, got, names)
	}
	if joined != text {
		t.Errorf("the artifacts have %d bytes of text, want %d, which are the session", len(joined), len(text))
	}
}

// Scenario: A step that succeeds (spec agent-sessions), with a last line that begins with another key than type, and with
// lines of the model proxy between those of the session.
func TestTheSessionOfAStepThatSucceeds(t *testing.T) {
	f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)}}
	got, err := runIn(t, "loom", f)
	if err != nil || got.Run != runURL(101) {
		t.Fatalf("got %+v, %v", got, err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines, "\n"))
	noWarning(t, f)
}

// Scenario: A step that fails (spec agent-sessions).
func TestTheSessionOfAStepThatFails(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: "the agent reached the limit of turns"}, logs: map[int]string{101: logOf(threeLines[:2]...)}}
	_, err := runIn(t, "loom", f)
	failsWith(t, err, "ended as failure", "the agent reached the limit of turns")
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines[:2], "\n"))
	noWarning(t, f)
}

// Scenario: A step that takes too long (spec agent-sessions).
func TestTheSessionOfAStepThatTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, logs: map[int]string{101: logOf(threeLines[:2]...)}}
	_, err := runIn(t, "loom", f)
	failsWith(t, err, "took longer than 2h")
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines[:2], "\n"))
	noWarning(t, f)
}

// Scenario: A flow that is cancelled (spec agent-sessions).
func TestTheSessionOfAFlowThatIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, logs: map[int]string{101: logOf(threeLines[:2]...)}}
	_, err := runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) { f.duringReads("implement", 20, env.CancelWorkflow) })
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines[:2], "\n"))
	noWarning(t, f)
}

// Scenario: A build with reviews (spec agent-sessions).
func TestTheSessionsOfABuildWithReviews(t *testing.T) {
	logs := map[int]string{}
	for id := 101; id <= 103; id++ {
		logs[id] = logOf(fmt.Sprintf(`{"type":"assistant","run":%d}`, id))
	}
	f := &fakeGitHub{logs: logs, definitions: two(t)}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	names, text := f.saved("loom", 41)
	slices.Sort(names) // the reviews are saved as they end, in either order
	if want := []string{"implement run 101", "review run 102", "review-two run 103"}; !slices.Equal(names, want) {
		t.Errorf("the artifacts are %q, want %q", names, want)
	}
	for _, id := range []int{101, 102, 103} {
		if want := fmt.Sprintf(`{"type":"assistant","run":%d}`, id); strings.Count(text, want) != 1 {
			t.Errorf("the texts are %q, want %q once", text, want)
		}
	}
}

// Scenario: The other flows (spec agent-sessions): review, propose, record and fix.
func TestTheSessionsOfTheOtherFlows(t *testing.T) {
	logs := func() map[int]string { return map[int]string{101: logOf(threeLines...)} }
	want := strings.Join(threeLines, "\n")
	f := &fakeGitHub{logs: logs()}
	if _, err := runReview(t, "loom-e2e", "c0ff33", f); err != nil {
		t.Error(err)
	}
	hasSession(t, f, "loom-e2e", 41, []string{"review run 101"}, want)
	f = &fakeGitHub{logs: logs()}
	if _, err := runPropose(t, f); err != nil {
		t.Error(err)
	}
	hasSession(t, f, "loom-e2e", 7, []string{"propose run 101"}, want)
	f = &fakeGitHub{logs: logs()}
	if _, err := runRecord(t, f); err != nil {
		t.Error(err)
	}
	hasSession(t, f, "loom-e2e", 9, []string{"record run 101"}, want)
	f = &fakeGitHub{logs: logs(), pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	if _, err := runFix(t, f); err != nil {
		t.Error(err)
	}
	hasSession(t, f, "loom-e2e", 7, []string{"fix run 101"}, want)
}

// Scenario: A step that runs again after Claude's limit (spec agent-sessions).
func TestTheSessionsOfAStepThatRunsAgain(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: twoH}, logs: map[int]string{101: logOf(threeLines[:1]...), 102: logOf(threeLines[1:]...)}}
	var times []time.Time
	if _, err := runIn(t, "loom", f, beginning(f, &times)); err != nil {
		t.Fatal(err)
	}
	names, text := f.saved("loom", 41)
	if want := []string{"implement run 101", "implement run 102"}; !slices.Equal(names, want) {
		t.Errorf("the artifacts are %q, want %q", names, want)
	}
	if text != threeLines[0]+strings.Join(threeLines[1:], "\n") {
		t.Errorf("the texts are %q", text)
	}
}

// Scenario: A line that GitHub masked (spec agent-sessions).
func TestAMaskedLine(t *testing.T) {
	masked := []string{`{"type":"user","text":"the key is ***","x":***}`, `{"type":"result","a":1}`}
	f := &fakeGitHub{logs: map[int]string{101: logOf(masked...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(masked, "\n"))
}

// Scenario: A session larger than one part (spec agent-sessions).
func TestASessionLargerThanOnePart(t *testing.T) {
	lines := sessionOfSize(1_400_000)
	session := strings.Join(lines, "\n")
	if len(session) != 1_400_000 {
		t.Fatalf("the test's session has %d bytes", len(session))
	}
	f := &fakeGitHub{logs: map[int]string{101: logOf(lines...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, session)
	for _, a := range f.artifacts {
		if len(a.Body) > 1_000_000 {
			t.Errorf("%s has %d bytes", a.Name, len(a.Body))
		}
	}
	noWarning(t, f)
}

// Scenario: A session larger than one part (spec agent-sessions): one of exactly the size of a part is one artifact.
func TestASessionOfExactlyOnePart(t *testing.T) {
	lines := sessionOfSize(1_000_000)
	f := &fakeGitHub{logs: map[int]string{101: logOf(lines...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(lines, "\n"))
	// And one byte more is two.
	lines = sessionOfSize(1_000_001)
	f = &fakeGitHub{logs: map[int]string{101: logOf(lines...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, strings.Join(lines, "\n"))
}

// Scenario: A character at the cut (spec agent-sessions).
func TestACharacterAtTheCut(t *testing.T) {
	line := `{"type":"assistant","text":"` + strings.Repeat("a", 999_999-len(`{"type":"assistant","text":"`)) + "é" + strings.Repeat("b", 500) + `"}`
	if line[999_999:1_000_001] != "é" {
		t.Fatal("the test's é isn't at the cut")
	}
	f := &fakeGitHub{logs: map[int]string{101: logOf(line)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, line)
	for _, a := range f.artifacts {
		if !utf8.ValidString(a.Body) || len(a.Body) > 1_000_000 {
			t.Errorf("%s isn't whole characters of at most 1,000,000 bytes", a.Name)
		}
	}
	if !strings.HasPrefix(f.artifacts[1].Body, "é") {
		t.Errorf("the é isn't whole at the start of the second part")
	}
}

// Scenario: A session larger than one part (spec agent-sessions): Temporal keeps nothing of the session.
func TestNothingOfTheSessionIsInTemporal(t *testing.T) {
	marker := "UNIQUE-TEXT-OF-THE-SESSION"
	lines := append([]string{`{"type":"assistant","text":"` + marker + `"}`}, sessionOfSize(1_200_000)...)
	f := &fakeGitHub{logs: map[int]string{101: logOf(lines...)}, answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	var inputs []string
	_, err := runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) {
		env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, args converter.EncodedValues) {
			if info.ActivityType.Name == "Save the session" {
				var s build.Session
				if err := args.Get(&s); err != nil {
					t.Error(err)
				}
				inputs = append(inputs, fmt.Sprintf("%+v", s))
			}
		})
	})
	if err != nil || len(inputs) == 0 {
		t.Fatalf("got %v, with %d saves", err, len(inputs))
	}
	for _, in := range inputs {
		if len(in) > 500 || strings.Contains(in, marker) {
			t.Errorf("the Activity is given %q", in)
		}
	}
	if w := f.warned(); len(w) != 1 || strings.Contains(w[0], marker) || len(w[0]) > 1000 {
		t.Errorf("the warning is %q", w)
	}
}

// Scenario: The job act never ran (spec agent-sessions), both ways.
func TestTheJobActNeverRan(t *testing.T) {
	for _, how := range []string{"skipped", "no machine"} {
		f := &fakeGitHub{actJob: how, failRuns: map[int]string{101: "prepare failed"}}
		_, err := runIn(t, "loom", f)
		failsWith(t, err, "ended as failure")
		if names, _ := f.saved("loom", 41); len(names) != 0 {
			t.Errorf("%s: the issue has %q", how, names)
		}
		noWarning(t, f)
	}
}

// Scenario: The agent never started (spec agent-sessions).
func TestTheAgentNeverStarted(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: "no key"}, logs: map[int]string{101: logOf()}}
	_, err := runIn(t, "loom", f)
	failsWith(t, err, "ended as failure", "no key")
	if names, _ := f.saved("loom", 41); len(names) != 0 {
		t.Errorf("the issue has %q", names)
	}
	noWarning(t, f)
}

// Scenario: GitHub throttles the writes (spec agent-sessions).
func TestGitHubThrottlesTheWrites(t *testing.T) {
	lines := sessionOfSize(1_400_000)
	f := &fakeGitHub{clock: new(virtualClock), logs: map[int]string{101: logOf(lines...)},
		answers: []artifactAnswer{{status: 201, saved: true}, {status: 429, message: "rate limited", retryAfter: 60}}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, strings.Join(lines, "\n"))
	if len(f.posts) != 3 || f.posts[2].Sub(f.posts[1]) < 60*time.Second {
		t.Errorf("the writes were at %v, want the third 60 seconds after the second", f.posts)
	}
	noWarning(t, f)
}

// Scenario: GitHub's answer is lost (spec agent-sessions), also when the issue has more artifacts than a page of the list.
func TestGitHubsAnswerIsLostAndSaved(t *testing.T) {
	for _, filler := range []int{0, 250} {
		f := &fakeGitHub{filler: filler, logs: map[int]string{101: logOf(threeLines...)},
			answers: []artifactAnswer{{status: 502, message: "Bad Gateway", saved: true}}}
		if _, err := runIn(t, "loom", f); err != nil {
			t.Fatal(err)
		}
		hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines, "\n"))
		noWarning(t, f)
		if want := filler/100 + 1; f.lists != want {
			t.Errorf("with %d other artifacts the list was read %d times, want %d", filler, f.lists, want)
		}
	}
}

// Scenario: GitHub's answer is lost (spec agent-sessions): an answer that doesn't come, so that nothing is saved, saves it.
func TestGitHubsAnswerIsLostAndNothingSaved(t *testing.T) {
	f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)}, answers: []artifactAnswer{{status: 503, message: "Unavailable"}}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines, "\n"))
	noWarning(t, f)
}

// Scenario: GitHub's answer is lost (spec agent-sessions): GitHub takes the artifact and then says nothing. The Activity
// stops waiting by itself, before Temporal takes its job for lost.
func TestGitHubSaysNothing(t *testing.T) {
	f := &fakeGitHub{patience: 500 * time.Millisecond, logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 201, saved: true, silent: 2 * time.Second}}}
	tries := 0
	began := time.Now()
	_, err := runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) {
		env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, args converter.EncodedValues) {
			var s build.Session
			if info.ActivityType.Name == "Save the session" && args.Get(&s) == nil && s.Run == 101 {
				tries++
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took >= 2*time.Second || tries != 1 {
		t.Errorf("it took %v and %d tries of the Activity, want one that doesn't wait for GitHub's 2 seconds", took, tries)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines, "\n"))
	noWarning(t, f)
}

// Scenario: The job is lost between two parts (spec agent-sessions), also when the issue has more artifacts than a page.
func TestTheJobIsLostBetweenTwoParts(t *testing.T) {
	for _, filler := range []int{0, 250} {
		lines := sessionOfSize(1_400_000)
		f := &fakeGitHub{filler: filler, lostAfter: 1, logs: map[int]string{101: logOf(lines...)}}
		var attempts []int32
		_, err := runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) {
			env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
				if info.ActivityType.Name == "Save the session" {
					attempts = append(attempts, info.Attempt)
				}
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		// The third is the save of the review's run, which has no session to save.
		if !slices.Equal(attempts, []int32{1, 2, 1}) {
			t.Errorf("the session was saved in the tries %v", attempts)
		}
		hasSession(t, f, "loom", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, strings.Join(lines, "\n"))
		noWarning(t, f)
	}
}

// Scenario: The job is lost between two parts (spec agent-sessions): without an earlier try, the list isn't read.
func TestTheListIsReadOnlyAfterAnEarlierTry(t *testing.T) {
	f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	if f.lists != 0 {
		t.Errorf("the list was read %d times", f.lists)
	}
}

// Scenario: The log comes late (spec agent-sessions).
func TestTheLogComesLate(t *testing.T) {
	f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)}, logAnswers: []int{404}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	if f.logReads != 2 {
		t.Errorf("the log was asked for %d times, want 2", f.logReads)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, strings.Join(threeLines, "\n"))
	noWarning(t, f)
}

// Scenario: GitHub refuses the artifact (spec agent-sessions), with each of the answers that are final.
func TestGitHubRefusesTheArtifact(t *testing.T) {
	for _, status := range []int{422, 403, 404, 410} {
		f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)}, answers: []artifactAnswer{{status: status, message: "Validation Failed"}}}
		got, err := runIn(t, "loom", f)
		if err != nil || got.PullRequest == "" || len(got.Reviews) != 1 || got.Reviews[0].Missing != "" {
			t.Errorf("%d: got %+v, %v; want the build to go on with its review", status, got, err)
		}
		warnedWith(t, f, "implement", "loom#41", "Validation Failed", runURL(101), strconv.Itoa(status))
		if names, _ := f.saved("loom", 41); len(names) != 0 {
			t.Errorf("%d: the issue has %q", status, names)
		}
		if len(f.starts) != 2 {
			t.Errorf("%d: started %v", status, f.starts)
		}
	}
}

// Scenario: GitHub refuses the artifact (spec agent-sessions): it is asked once.
func TestGitHubIsAskedOnce(t *testing.T) {
	f := &fakeGitHub{clock: new(virtualClock), logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	if len(f.posts) != 1 {
		t.Errorf("GitHub was asked to save it %d times", len(f.posts))
	}
}

// Scenario: A failed step whose session can't be saved (spec agent-sessions).
func TestAFailedStepWhoseSessionCantBeSaved(t *testing.T) {
	f := &fakeGitHub{failRuns: map[int]string{101: "the agent reached the limit of turns"}, logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	_, err := runIn(t, "loom", f)
	failsWith(t, err, "ended as failure", "the agent reached the limit of turns")
	warnedWith(t, f, "Validation Failed")
	// A flow that is cancelled.
	f = &fakeGitHub{neverEnds: true, logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	_, err = runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) { f.duringReads("implement", 20, env.CancelWorkflow) })
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	warnedWith(t, f, "Validation Failed")
}

// Scenario: A failed step whose session can't be saved (spec agent-sessions): the run page of the job has both.
func TestTheRunPageHasTheReasonAndTheWarning(t *testing.T) {
	f := &fakeGitHub{conclusion: "failure", logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	temporal, github := servers(t, f)
	code, out := job(t.Context(), temporal, github, "41")
	ends(t, code, 1, out, "::error::", "the step ended as failure", "::warning::", "Validation Failed", runURL(101))
}

// Scenario: An issue in another repository (spec agent-sessions).
func TestAnIssueInAnotherRepository(t *testing.T) {
	f := &fakeGitHub{logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 403, message: "Resource not accessible by integration"}}}
	got, err := run(t, f)
	if err != nil || got.Run != runURL(101) || len(got.Reviews) != 1 {
		t.Errorf("got %+v, %v", got, err)
	}
	warnedWith(t, f, "Resource not accessible by integration", "loom-e2e#41")
}

// Scenario: The log can't be read (spec agent-sessions).
func TestTheLogCantBeRead(t *testing.T) {
	status := make([]int, 1000)
	for i := range status {
		status[i] = 404
	}
	clock := new(virtualClock)
	f := &fakeGitHub{clock: clock, logs: map[int]string{101: logOf(threeLines...)}, logAnswers: status}
	got, err := runIn(t, "loom", f)
	if err != nil || got.Run != runURL(101) {
		t.Fatalf("got %+v, %v", got, err)
	}
	warnedWith(t, f, "Not Found", "implement", runURL(101))
	if f.logReads < 20 || f.logReads > 60 {
		t.Errorf("the log was asked for %d times", f.logReads)
	}
	if names, _ := f.saved("loom", 41); len(names) != 0 {
		t.Errorf("the issue has %q", names)
	}
}

// Scenario: A run that can't be stopped (spec agent-sessions).
func TestARunThatCantBeStopped(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, noCancel: true, logs: map[int]string{101: logOf(threeLines...)}}
	_, err := runIn(t, "loom", f)
	failsWith(t, err, "took longer than 2h", "stopping it failed")
	warnedWith(t, f, "the run hasn't ended", "implement", "loom#41", runURL(101))
	if names, _ := f.saved("loom", 41); len(names) != 0 {
		t.Errorf("the issue has %q", names)
	}
}

// Scenario: Saving takes a while (spec agent-sessions): the step's span ends when the run ended, before its session is saved.
func TestSavingTakesAWhile(t *testing.T) {
	g := newGrafana(t)
	f := &fakeGitHub{grafana: g, logs: map[int]string{101: logOf(threeLines...)}}
	var ended, saving time.Time
	_, err := runIn(t, "loom", f, func(env *testsuite.TestWorkflowEnvironment) {
		env.SetStartTime(fiveAM)
		env.SetOnActivityCompletedListener(func(info *activity.Info, _ converter.EncodedValue, _ error) {
			if info.ActivityType.Name == "Implement" {
				ended = env.Now()
			}
		})
		env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
			if info.ActivityType.Name == "Save the session" && saving.IsZero() {
				saving = env.Now()
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	step := g.span(t, "implement")
	if step.End != strconv.FormatInt(ended.UnixNano(), 10) || ended.IsZero() || saving.Before(ended) {
		t.Errorf("the step's span ends at %s, the run ended at %v and its session was saved from %v", step.End, ended, saving)
	}
}
