package prepare_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const answering = "result: answer\n" + asking

// factoryText is an answer of the factory, with the mark.
const factoryText = "<!-- loom:answer\nread_to: https://example.test/c/1 -->\nThe factory's reply TEXT-F."

// discussOn runs the prepare job for the step "discuss" on issue 7 of repository, with the discussion asked for.
func discussOn(t *testing.T, repository string, commit map[string]string, issue githubtest.Issue) (job, envelope.KMS) {
	t.Helper()
	issue.InLoom = repository == "tunnel49/loom"
	return onDiscussion(t, answering, commit, issue, map[string]string{"STEP": "discuss", "REPOSITORY": repository})
}

func loomUrl(i int) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom/issues/7#issuecomment-%d", 4_000_000_000+i)
}

// Scenario: The factory's own answer (spec agent-sandbox).
func TestTheFactorysOwnAnswer(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{
		say("wren", "Not with -w.", 1), say("github-actions[bot]", factoryText, 2), say("ada", "The second one, please.", 3)}}
	j, kms := discussOn(t, "tunnel49/loom", commitFiles, issue)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	order := []string{"wren wrote this comment (" + loomUrl(0) + "):\n\nNot with -w.",
		"The factory wrote this answer (" + loomUrl(1) + "):\n\n" + factoryText + "\n",
		"ada wrote this comment (" + loomUrl(2) + "):\n\nThe second one, please."}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, got)
		}
		at += i
	}
	if strings.Contains(got, "github-actions[bot] wrote") {
		t.Errorf("the answer is told as written by the App:\n%s", got)
	}
	if string(open(t, kms, j, "read-to.md.sealed")) != loomUrl(2) {
		t.Errorf("read-to = %q, want the newest comment's address", open(t, kms, j, "read-to.md.sealed"))
	}
}

// noDesignText is the factory's reason for no design, with the mark.
const noDesignText = "<!-- loom:no-design try: 0197f3c2-5b1e-7c40-9d3a-2f6b8e1a7c55 -->\n@mona The factory wrote no design TEXT-N."

// Scenario: The factory's reason for no design (spec agent-sandbox).
func TestTheFactorysReasonForNoDesign(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{
		say("github-actions[bot]", noDesignText, 1), say("ada", "Yes, split it.", 2)}}
	j, kms := discussOn(t, "tunnel49/loom", commitFiles, issue)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	order := []string{"The factory wrote no design for this Task, and said why (" + loomUrl(0) + "):\n\n" + noDesignText + "\n",
		"ada wrote this comment (" + loomUrl(1) + "):\n\nYes, split it."}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, got)
		}
		at += i
	}
	if strings.Contains(got, "wrote this answer") || strings.Contains(got, "github-actions[bot] wrote") {
		t.Errorf("the reason is told as an answer, or as written by the App:\n%s", got)
	}
	if got := string(open(t, kms, j, "read-to.md.sealed")); got != loomUrl(1) {
		t.Errorf("read-to = %q, want the person's comment", got)
	}
	// Alone, it names no comment that was read.
	issue.Comments = issue.Comments[:1]
	j, kms = discussOn(t, "tunnel49/loom", commitFiles, issue)
	if got := open(t, kms, j, "read-to.md.sealed"); len(got) != 0 {
		t.Errorf("read-to = %q, want none", got)
	}
}

// Scenario: Someone changes the factory's answer (spec agent-sandbox), for each of the two.
func TestSomeoneChangesTheFactorysAnswer(t *testing.T) {
	for editor, wantTold := range map[string]bool{"wren": true, "eve": false} {
		t.Run(editor, func(t *testing.T) {
			changed := say("github-actions[bot]", factoryText, 2)
			changed.Editor, changed.EditedAt = editor, "2026-12-03T05:00:00Z"
			issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{changed}}
			j, kms := discussOn(t, "tunnel49/loom", commitFiles, issue)
			got := string(open(t, kms, j, "issue.md.sealed"))
			if j.code != 0 || strings.Contains(got, "The factory wrote") {
				t.Fatalf("exit code %d; the model is told the comment as the factory's:\n%s", j.code, got)
			}
			if wantTold {
				if !strings.Contains(got, "wren wrote this comment ("+loomUrl(0)+"):\n\n"+factoryText) {
					t.Errorf("the model isn't given the text as wren's:\n%s", got)
				}
				return
			}
			if strings.Contains(got, "TEXT-F") || !strings.Contains(j.log, "eve, who lacks Write") || strings.Contains(j.log, "TEXT-F") {
				t.Errorf("told %q, log:\n%s", got, j.log)
			}
			if got := open(t, kms, j, "read-to.md.sealed"); len(got) != 0 {
				t.Errorf("read-to = %q, want none", got)
			}
		})
	}
}

// Scenario: What only looks like the factory's answer (spec agent-sandbox), for each mark.
func TestWhatOnlyLooksLikeTheFactorysAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		repository, author, body, log string
	}{
		"no mark":                 {"tunnel49/loom", "github-actions[bot]", "No mark TEXT-A.", "github-actions[bot], who lacks Write"},
		"no Write":                {"tunnel49/loom", "eve", factoryText, "eve, who lacks Write"},
		"another repository":      {"tunnel49/loom-e2e", "github-actions[bot]", factoryText, "github-actions[bot], who lacks Write"},
		"a user of that name":     {"tunnel49/loom", "github-actions", factoryText, "github-actions"},
		"the mark not at start":   {"tunnel49/loom", "github-actions[bot]", "Text.\n" + factoryText, "github-actions[bot], who lacks Write"},
		"no-design, no Write":     {"tunnel49/loom", "eve", noDesignText, "eve, who lacks Write"},
		"no-design, elsewhere":    {"tunnel49/loom-e2e", "github-actions[bot]", noDesignText, "github-actions[bot], who lacks Write"},
		"no-design, not at start": {"tunnel49/loom", "github-actions[bot]", "Text.\n" + noDesignText, "github-actions[bot], who lacks Write"},
	} {
		t.Run(name, func(t *testing.T) {
			issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{say(c.author, c.body, 1)}}
			if c.author == "github-actions" {
				roles["github-actions"] = "none"
				defer delete(roles, "github-actions")
			}
			j, kms := discussOn(t, c.repository, commitFiles, issue)
			got := string(open(t, kms, j, "issue.md.sealed"))
			if j.code != 0 || strings.Contains(got, "TEXT-") || strings.Contains(got, "wrote this answer") || strings.Contains(got, "<!--") {
				t.Errorf("exit code %d, told %q; want none of it", j.code, got)
			}
			if !strings.Contains(j.log, c.log) || strings.Contains(j.log, "TEXT-") {
				t.Errorf("the log doesn't name who wrote it, or holds its text:\n%s", j.log)
			}
		})
	}
}

// Scenario: A Task whose change isn't written yet (spec discuss-step).
func TestATaskWhoseChangeIsNotWrittenYet(t *testing.T) {
	j, kms := discussOn(t, "tunnel49/loom-e2e", commitFiles, naming("count-words"))
	got := string(open(t, kms, j, "issue.md.sealed"))
	want := "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nSeen in #3.\n\n## Change\n\ncount-words\n"
	if j.code != 0 || !strings.HasPrefix(got, want) {
		t.Errorf("exit code %d, told %q; want the issue's title and text\n%s", j.code, got, j.log)
	}
	if _, ok := j.upload["change.md.sealed"]; ok {
		t.Error("the step is handed a change to build")
	}
}

// Scenario: A Task whose change is there (spec discuss-step), also when it is in the archive alone.
func TestATaskWhoseChangeIsThere(t *testing.T) {
	for name, commit := range map[string]map[string]string{"beside the archive": countWords, "in the archive alone": archivedIn("2026-12-23")} {
		t.Run(name, func(t *testing.T) {
			j, kms := discussOn(t, "tunnel49/loom-e2e", merge(commit, commitFiles), naming("count-words"))
			got := string(open(t, kms, j, "issue.md.sealed"))
			if j.code != 0 || !strings.Contains(got, "# Count words") || strings.Contains(got, "proposal.md") || strings.Contains(got, "OpenSpec Change to build") {
				t.Errorf("exit code %d, told %q; want the issue's title and text, and no change", j.code, got)
			}
			if _, ok := j.upload["change.md.sealed"]; ok {
				t.Error("the step is handed a change to build")
			}
			// What the agent can read of it: the definition is main's, with no more files opened for the change.
			if def := string(open(t, kms, j, "definition.yaml.sealed")); def != answering {
				t.Errorf("the definition was changed: %q", def)
			}
		})
	}
}

// Scenario: An issue without a change to name (spec discuss-step), for each of the two.
func TestAnIssueWithoutAChangeToName(t *testing.T) {
	bodies := map[string]string{"no heading": "As wc does.", "not a name": "As wc does.\n\n## Change\n\nSee the comments, Not A Name!\n"}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			issue := githubtest.Issue{Title: "Count words", Author: "ada", Body: body, Comments: []githubtest.Text{say("wren", "Hm.", 1)}}
			j, kms := discussOn(t, "tunnel49/loom-e2e", commitFiles, issue)
			got := string(open(t, kms, j, "issue.md.sealed"))
			want := "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\n" + body + "\n"
			if j.code != 0 || !strings.HasPrefix(got, want) || !strings.Contains(got, "wren wrote this comment") {
				t.Errorf("exit code %d, told %q\n%s", j.code, got, j.log)
			}
		})
	}
}

// Scenarios: An issue that names a change, A change that isn't in the commit (spec agent-sandbox) still hold for a step
// that is given the discussion and isn't discuss.
func TestOtherStepsStillGetTheirChange(t *testing.T) {
	issue := naming("count-words")
	issue.Comments = []githubtest.Text{say("wren", "Hm.", 1)}
	j, kms := onDiscussion(t, asking, countWords, issue, map[string]string{"STEP": "review-with-history"})
	if got := string(open(t, kms, j, "issue.md.sealed")); j.code != 0 || !strings.HasPrefix(got, "The OpenSpec Change to build, count-words") {
		t.Errorf("exit code %d, told %q", j.code, got)
	}
	j, _ = onDiscussion(t, asking, commitFiles, issue, map[string]string{"STEP": "review-with-history"})
	wantRefused(t, j, "names the change count-words, which the commit lacks")
}

// Scenario: No comment to name (spec step-result): the job hands on read-to as an empty file for an answer, and for no
// other step.
func TestPrepareHandsOnWhatItRead(t *testing.T) {
	j, kms := discussOn(t, "tunnel49/loom-e2e", commitFiles, githubtest.Issue{Title: "Count words", Author: "ada"})
	if _, ok := j.upload["read-to.md.sealed"]; !ok || len(open(t, kms, j, "read-to.md.sealed")) != 0 {
		t.Errorf("uploaded %d files, read-to: %q", len(j.upload), j.upload["read-to.md.sealed"])
	}
	if strings.Contains(string(j.upload["read-to.md.sealed"]), "tunnel49") {
		t.Error("read-to is plaintext")
	}
	j, _ = onDiscussion(t, asking, commitFiles, githubtest.Issue{Title: "Count words", Author: "ada"}, nil)
	if _, ok := j.upload["read-to.md.sealed"]; ok {
		t.Error("a step whose result isn't an answer hands on read-to")
	}
}

// Scenario: A comment that was left out (spec step-result), as far as prepare reads: the address is that of the newest
// comment told.
func TestReadToIsTheNewestCommentTold(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{
		say("wren", "Kept.", 1), say("eve", "Dropped.", 2)}}
	j, kms := discussOn(t, "tunnel49/loom-e2e", commitFiles, issue)
	if got := string(open(t, kms, j, "read-to.md.sealed")); got != url(0) {
		t.Errorf("read-to = %q, want %q", got, url(0))
	}
}
