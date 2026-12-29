package prepare_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/gittest"
)

const asking = "discussion: true\n" + stepsFile

var roles = map[string]string{"ada": "admin", "wren": "write", "eve": "read", "tunnel49-bot[bot]": "none", "github-actions[bot]": "none"}

// say is a comment by author, on the day of the given hour.
func say(author, body string, hour int) githubtest.Text {
	return githubtest.Text{Body: body, Author: author, At: fmt.Sprintf("2026-12-03T%02d:00:00Z", hour)}
}

// onDiscussion runs the prepare job for a step with definition on issue 7, with the roles above, and the commit files.
func onDiscussion(t *testing.T, definition string, files map[string]string, issue githubtest.Issue, more map[string]string) (job, envelope.KMS) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	env := map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, roles),
	}
	for k, v := range more {
		env[k] = v
	}
	return runOn(t, kms, definition, files, env), kms
}

// url is the address that the stand-in GitHub gives the comment at index i of an issue of loom-e2e.
func url(i int) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom-e2e/issues/7#issuecomment-%d", 4_000_000_000+i)
}

var commitFiles = map[string]string{"internal/run.go": "package run\n"}

// Scenario: A Task with a discussion (spec agent-sandbox).
// Scenario: Any change to files (spec agent-sandbox): the line before the issue says "which the Change above was written for".
func TestATaskWithADiscussion(t *testing.T) {
	issue := naming("count-words")
	issue.Comments = []githubtest.Text{say("wren", "Not with -w.", 1), say("ada", "Fine, as wc does.", 2)}
	j, kms := onDiscussion(t, asking, countWords, issue, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	order := []string{"The OpenSpec Change to build, count-words", "proposal.md", "tasks.md", "which the Change above was written for:\n\n# Count words", "Seen in #3.", "wren wrote this comment (" + url(0) + "):\n\nNot with -w.", "ada wrote this comment (" + url(1) + "):\n\nFine, as wc does."}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, got)
		}
		at += i
	}
	if strings.Contains(got, "design.md") || strings.Contains(got, "Another change") {
		t.Errorf("handed on more than the change:\n%s", got)
	}
}

// Scenario: An issue that names a change (spec agent-sandbox) for a step that doesn't ask for the discussion: comments
// are not read.
func TestAStepThatDoesNotAskGetsNoComment(t *testing.T) {
	issue := naming("count-words")
	issue.Comments = []githubtest.Text{say("wren", "Not with -w.", 1)}
	j, kms := onDiscussion(t, stepsFile, countWords, issue, nil)
	got := string(open(t, kms, j, "issue.md.sealed"))
	if j.code != 0 || strings.Contains(got, "Not with -w.") || strings.Contains(got, "# Count words") {
		t.Errorf("exit code %d, handed on %q", j.code, got)
	}
}

// Scenario: An issue that names no change (spec agent-sandbox).
func TestADiscussionOnAnIssueWithoutAChange(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Body: "As wc does.", Author: "ada", Comments: []githubtest.Text{say("wren", "Not with -w.", 1)}}
	j, kms := onDiscussion(t, asking, commitFiles, issue, nil)
	want := "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nAs wc does.\n"
	got := string(open(t, kms, j, "issue.md.sealed"))
	if !strings.HasPrefix(got, want) || strings.Count(got, "As wc does.") != 1 || !strings.HasSuffix(got, "wren wrote this comment ("+url(0)+"):\n\nNot with -w.\n") {
		t.Errorf("handed on %q", got)
	}
}

// Scenario: A long discussion (spec agent-sandbox).
func TestALongDiscussion(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Author: "ada"}
	for i := range 101 {
		issue.Comments = append(issue.Comments, say("wren", fmt.Sprintf("remark %d.", i), 1))
	}
	j, kms := onDiscussion(t, asking, commitFiles, issue, nil)
	got := string(open(t, kms, j, "issue.md.sealed"))
	if n := strings.Count(got, "wren wrote this comment ("); j.code != 0 || n != 101 || !strings.Contains(got, "remark 100.") {
		t.Errorf("exit code %d, %d comments handed on; want 101", j.code, n)
	}
}

// Scenario: Nobody has written anything (spec agent-sandbox).
func TestNobodyHasWrittenAnything(t *testing.T) {
	j, kms := onDiscussion(t, asking, commitFiles, githubtest.Issue{Title: "Count words", Author: "ada"}, nil)
	got := string(open(t, kms, j, "issue.md.sealed"))
	if j.code != 0 || !strings.Contains(got, "there are no comments") {
		t.Errorf("exit code %d, handed on %q; want it to say there are none", j.code, got)
	}
}

// Scenario: What was written last (spec agent-sandbox), with the text and with the title changed after the comments.
func TestWhatWasWrittenLast(t *testing.T) {
	edited := say("wren", "Not with -w.", 1)
	edited.Editor, edited.EditedAt = "ada", "2026-12-03T05:00:00Z"
	for name, issue := range map[string]githubtest.Issue{
		"text":  {Title: "Count words", Author: "ada", EditedOn: "2026-12-04", Editor: "ada"},
		"title": {Title: "Count words", Author: "ada", RenamedOn: "2026-12-04", Renamer: "ada"},
	} {
		t.Run(name, func(t *testing.T) {
			issue.InLoom = true
			issue.Comments = []githubtest.Text{edited, say("github-actions[bot]", factoryText, 2)}
			j, kms := discussOn(t, "tunnel49/loom", commitFiles, issue)
			got := string(open(t, kms, j, "issue.md.sealed"))
			for _, want := range []string{"were last written 2026-12-04T12:00:00Z.", "[2026-12-03T05:00:00Z] ada wrote this comment", "[2026-12-03T02:00:00Z] The factory wrote this answer"} {
				if !strings.Contains(got, want) {
					t.Errorf("exit code %d, %q is missing in:\n%s", j.code, want, got)
				}
			}
		})
	}
}

// Scenario: Someone without Write (spec agent-sandbox).
func TestACommentFromSomeoneWithoutWrite(t *testing.T) {
	edited := say("wren", "Edited TEXT-D.", 4)
	edited.Editor, edited.EditedAt = "eve", "2026-12-03T05:00:00Z"
	issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{
		say("wren", "Kept TEXT-A.", 1), say("eve", "Dropped TEXT-B.", 2), say("tunnel49-bot[bot]", "Dropped TEXT-C.", 3), edited}}
	j, kms := onDiscussion(t, asking, commitFiles, issue, nil)
	got := string(open(t, kms, j, "issue.md.sealed"))
	if j.code != 0 || !strings.Contains(got, "Kept TEXT-A.") || strings.Contains(got, "Dropped") || strings.Contains(got, "TEXT-D") {
		t.Errorf("exit code %d, handed on %q; want the first comment alone", j.code, got)
	}
	for _, who := range []string{"eve, who lacks Write", "tunnel49-bot[bot], who lacks Write"} {
		if !strings.Contains(j.log, who) {
			t.Errorf("the log lacks %q:\n%s", who, j.log)
		}
	}
	if strings.Contains(j.log, "TEXT-") {
		t.Errorf("the log holds a comment's text:\n%s", j.log)
	}
}

// Scenario: A discussion that can't be read (spec agent-sandbox).
func TestADiscussionThatCantBeRead(t *testing.T) {
	t.Run("the comments", func(t *testing.T) {
		issue := githubtest.Issue{Title: "Count words", Author: "ada", CommentsRefusal: "Resource not accessible by integration"}
		j, _ := onDiscussion(t, asking, commitFiles, issue, nil)
		wantRefused(t, j, "Resource not accessible by integration")
	})
	t.Run("a role", func(t *testing.T) {
		issue := githubtest.Issue{Title: "Count words", Author: "ada", Comments: []githubtest.Text{say("nobody", "Hi.", 1)}}
		j, _ := onDiscussion(t, asking, commitFiles, issue, nil)
		wantRefused(t, j, "nobody is not a user")
	})
}

// Scenario: No issue to read (spec agent-sandbox).
func TestNoIssueToReadTheDiscussionOn(t *testing.T) {
	j, _ := onDiscussion(t, asking, commitFiles, githubtest.Issue{Author: "ada"}, map[string]string{"ISSUE": ""})
	wantRefused(t, j, "no issue")
}

// Scenario: The two reviewers' definitions (spec review-step).
func TestTheTwoReviewersDefinitions(t *testing.T) {
	read := func(step string) string {
		data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", step+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	plain, history := read("review"), read("review-with-history")
	field := func(def, name string) string {
		for line := range strings.Lines(def) {
			if strings.HasPrefix(line, name+":") {
				return strings.TrimSpace(line)
			}
		}
		return ""
	}
	for _, name := range []string{"model", "effort", "result"} {
		if field(plain, name) == "" || field(plain, name) != field(history, name) {
			t.Errorf("%s: %q and %q differ", name, field(plain, name), field(history, name))
		}
	}
	if field(plain, "discussion") != "" || field(history, "discussion") != "discussion: true" {
		t.Errorf("discussion: review has %q, review-with-history %q", field(plain, "discussion"), field(history, "discussion"))
	}
	if strings.Contains(plain, "discussion") && strings.Contains(plain, "Last below") {
		t.Error("review mentions the discussion")
	}
	_, perms, _ := strings.Cut(plain, "permissions:")
	if !strings.Contains(history, "permissions:"+perms) {
		t.Error("the files differ")
	}
	instructions := func(def string) string {
		_, rest, _ := strings.Cut(def, "instructions: |\n")
		body, _, _ := strings.Cut(rest, "\nmodel:")
		return body
	}
	for p := range strings.SplitSeq(instructions(plain), "\n\n") {
		if !strings.Contains(instructions(history), p) {
			t.Errorf("review's paragraph is not in the second's: %q", p)
		}
	}
}

// Scenario: The same commit, with and without the history (spec review-step).
func TestTheSameCommitWithAndWithoutTheHistory(t *testing.T) {
	issue := naming("count-words")
	issue.Comments = []githubtest.Text{say("wren", "Not with -w.", 1)}
	issue.Compare = &githubtest.Compare{MergeBase: func(commit string) string { return commit }} // the commit is on main
	checkout := t.TempDir()
	gittest.Commit(t, checkout, nil)
	gittest.Commit(t, checkout, countWords)
	at := map[string]string{"COMMIT_DIR": checkout}
	plain, kms := onDiscussion(t, stepsFile+"result: findings\n", nil, issue, at)
	with, _ := onDiscussion(t, asking+"result: findings\n", nil, issue, at)
	if plain.code != 0 || with.code != 0 {
		t.Fatalf("exit codes %d and %d:\n%s%s", plain.code, with.code, plain.log, with.log)
	}
	a, b := string(open(t, kms, plain, "issue.md.sealed")), string(open(t, kms, with, "issue.md.sealed"))
	if !strings.HasPrefix(b, a) || strings.Contains(a, "Not with -w.") || !strings.Contains(b, "Not with -w.") {
		t.Errorf("what the two are told:\n%q\n%q", a, b)
	}
	if !strings.Contains(a, "count-words/proposal.md") {
		t.Errorf("the plain reviewer isn't told the change: %q", a)
	}
}
